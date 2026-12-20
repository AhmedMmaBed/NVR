import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:xml/xml.dart';

import 'digest.dart';
import 'models.dart';
import 'timefmt.dart';

/// Hikvision ISAPI client: the same endpoints and rules as the desktop's
/// Go connector (internal/provider/hikvision). Talks directly to the NVR
/// over the LAN / VPN / public address the user configured.
///
/// HTTPS uses trust-on-first-use pinning: the first certificate seen is
/// reported through [onNewCertificate]; afterwards only a certificate with
/// the pinned SHA-256 fingerprint is accepted.
class IsapiClient {
  IsapiClient({
    required this.host,
    required this.port,
    required this.https,
    required String username,
    required String password,
    this.pinnedSha256,
    this.timeout = const Duration(seconds: 8),
    HttpClient? httpClient,
  }) : _auth = DigestAuth(username, password),
       _http = httpClient ?? HttpClient() {
    _http.connectionTimeout = timeout;
    _http.badCertificateCallback = (cert, host, port) {
      final fp = sha256.convert(cert.der).toString();
      if (pinnedSha256 == null || pinnedSha256!.isEmpty) {
        seenSha256 = fp;
        return true; // first use; caller stores it
      }
      return fp == pinnedSha256;
    };
  }

  final String host;
  final int port;
  final bool https;
  final String? pinnedSha256;
  final Duration timeout;
  final DigestAuth _auth;
  final HttpClient _http;

  /// Fingerprint of a self-signed certificate accepted on first use.
  String? seenSha256;

  void close() => _http.close(force: true);

  Uri _uri(String path) => Uri(scheme: https ? 'https' : 'http', host: host, port: port, path: path.split('?').first,
      query: path.contains('?') ? path.substring(path.indexOf('?') + 1) : null);

  Future<XmlDocument> _xml(String method, String path, {String? body}) async {
    final text = await request(method, path, body: body);
    try {
      return XmlDocument.parse(text);
    } on XmlException {
      throw HikError(HikErrorKind.other, 'malformed response from device');
    }
  }

  /// One request with digest auth (one 401 round-trip at most).
  Future<String> request(String method, String path, {String? body}) async {
    for (var attempt = 0; attempt < 2; attempt++) {
      final HttpClientResponse res;
      try {
        final req = await _http.openUrl(method, _uri(path)).timeout(timeout);
        req.headers.set(HttpHeaders.acceptHeader, 'application/xml');
        if (_auth.hasChallenge) req.headers.set(HttpHeaders.authorizationHeader, _auth.authorization(method, path));
        if (body != null) {
          req.headers.contentType = ContentType('application', 'xml', charset: 'utf-8');
          req.write(body);
        }
        res = await req.close().timeout(timeout);
      } on HandshakeException {
        throw HikError(HikErrorKind.other, 'TLS certificate changed or rejected');
      } on TimeoutException {
        throw HikError(HikErrorKind.offline, 'device did not answer');
      } on SocketException catch (e) {
        throw HikError(HikErrorKind.offline, 'cannot reach device (${e.osError?.message ?? e.message})');
      }
      final text = await res.transform(utf8.decoder).join().timeout(timeout, onTimeout: () => '');
      if (res.statusCode == 401) {
        final ch = res.headers[HttpHeaders.wwwAuthenticateHeader]?.firstWhere(
            (h) => h.toLowerCase().startsWith('digest'), orElse: () => '');
        // First 401: (new) challenge, retry once. A second 401 means the
        // credentials themselves are wrong; never loop on them.
        if (attempt == 0 && ch != null && _auth.challenge(ch)) continue;
        throw HikError(HikErrorKind.auth, 'wrong username or password');
      }
      if (res.statusCode == 403) throw HikError(HikErrorKind.permission, 'user has no permission for this');
      if (res.statusCode == 404 || res.statusCode == 405 || res.statusCode == 501) {
        throw HikError(HikErrorKind.notSupported, 'not supported by this device');
      }
      if (res.statusCode >= 400) throw HikError(HikErrorKind.other, 'device error HTTP ${res.statusCode}');
      return text;
    }
    throw HikError(HikErrorKind.auth, 'wrong username or password');
  }

  static String _t(XmlElement e, String name) =>
      e.descendants.whereType<XmlElement>().firstWhere((x) => x.localName == name, orElse: () => XmlElement(XmlName('x'))).innerText.trim();

  /// Direct child text (not a nested element with the same name).
  static String _child(XmlElement e, String name) =>
      e.childElements.where((x) => x.localName == name).firstOrNull?.innerText.trim() ?? '';

  static Iterable<XmlElement> _all(XmlNode e, String name) =>
      e.descendants.whereType<XmlElement>().where((x) => x.localName == name);

  Future<DeviceInfo> deviceInfo() async => parseDeviceInfo(await _xml('GET', '/ISAPI/System/deviceInfo'));

  static DeviceInfo parseDeviceInfo(XmlDocument d) {
    final r = d.rootElement;
    return DeviceInfo(
      name: _t(r, 'deviceName'),
      model: _t(r, 'model'),
      serial: _t(r, 'serialNumber'),
      firmware: [_t(r, 'firmwareVersion'), _t(r, 'firmwareReleasedDate')].where((s) => s.isNotEmpty).join(' '),
      type: _t(r, 'deviceType'),
    );
  }

  Future<Duration> timeOffset() async {
    try {
      final d = await _xml('GET', '/ISAPI/System/time');
      return parseDeviceOffset(localTime: _t(d.rootElement, 'localTime'), timeZone: _t(d.rootElement, 'timeZone'));
    } on HikError catch (e) {
      if (e.kind == HikErrorKind.auth) rethrow;
      return Duration.zero;
    }
  }

  /// Cameras of an NVR (InputProxy) with their stream ids. Falls back to
  /// the device's own channels for a standalone camera / DVR.
  Future<List<Camera>> cameras(String deviceId) async {
    XmlDocument? channels;
    try {
      channels = await _xml('GET', '/ISAPI/ContentMgmt/InputProxy/channels');
    } on HikError catch (e) {
      if (e.kind != HikErrorKind.notSupported) rethrow;
    }
    if (channels == null) {
      return parseStandalone(deviceId, await _xml('GET', '/ISAPI/Streaming/channels'));
    }
    XmlDocument? status, streams;
    try {
      status = await _xml('GET', '/ISAPI/ContentMgmt/InputProxy/channels/status');
    } on HikError catch (e) {
      if (e.kind == HikErrorKind.auth) rethrow;
    }
    try {
      streams = await _xml('GET', '/ISAPI/ContentMgmt/StreamingProxy/channels');
    } on HikError catch (e) {
      if (e.kind == HikErrorKind.auth) rethrow;
    }
    return parseCameras(deviceId, channels, status, streams);
  }

  static List<Camera> parseCameras(String deviceId, XmlDocument channels, XmlDocument? status, XmlDocument? streams) {
    final online = <String, bool>{};
    if (status != null) {
      for (final s in _all(status, 'InputProxyChannelStatus')) {
        online[_child(s, 'id')] = _child(s, 'online').toLowerCase() == 'true';
      }
    }
    // Stream ids per input channel as the device maps them
    // (Video/dynVideoInputChannelID, else videoInputChannelID), the same
    // rule as the desktop connector. Ids are not always n*100+1.
    final ids = <String, List<int>>{};
    if (streams != null) {
      for (final s in _all(streams, 'StreamingChannel')) {
        final id = int.tryParse(_t(s, 'id'));
        final video = s.childElements.where((x) => x.localName == 'Video').firstOrNull;
        if (id == null || video == null) continue;
        var input = _child(video, 'dynVideoInputChannelID');
        if (input.isEmpty) input = _child(video, 'videoInputChannelID');
        if (input.isEmpty) continue;
        ids.putIfAbsent(input, () => []).add(id);
      }
    }
    final out = <Camera>[];
    for (final c in _all(channels, 'InputProxyChannel')) {
      final idStr = _child(c, 'id');
      final n = int.tryParse(idStr);
      if (n == null) continue;
      final list = (ids[idStr] ?? [])..sort();
      final main = list.isNotEmpty ? list[0] : n * 100 + 1;
      final sub = list.isNotEmpty ? (list.length > 1 ? list[1] : null) : n * 100 + 2;
      final src = c.descendants.whereType<XmlElement>().where((x) => x.localName == 'sourceInputPortDescriptor').firstOrNull;
      out.add(Camera(
        deviceId: deviceId,
        channelId: idStr,
        name: _child(c, 'name').isEmpty ? 'Camera $idStr' : _child(c, 'name'),
        online: online[idStr] ?? true,
        mainStream: '$main',
        subStream: sub?.toString(),
        track: '$main',
        ip: src == null ? '' : _t(src, 'ipAddress'),
        model: src == null ? '' : _t(src, 'model'),
      ));
    }
    out.sort((a, b) => (int.tryParse(a.channelId) ?? 0).compareTo(int.tryParse(b.channelId) ?? 0));
    return out;
  }

  static List<Camera> parseStandalone(String deviceId, XmlDocument streams) {
    final byCh = <int, List<int>>{};
    final names = <int, String>{};
    for (final s in _all(streams, 'StreamingChannel')) {
      final id = int.tryParse(_t(s, 'id'));
      if (id == null) continue;
      byCh.putIfAbsent(id ~/ 100, () => []).add(id);
      names.putIfAbsent(id ~/ 100, () => _t(s, 'channelName'));
    }
    final keys = byCh.keys.toList()..sort();
    return [
      for (final ch in keys)
        Camera(
          deviceId: deviceId,
          channelId: '$ch',
          name: (names[ch] ?? '').isEmpty ? 'Camera $ch' : names[ch]!,
          online: true,
          mainStream: '${(byCh[ch]!..sort()).first}',
          subStream: byCh[ch]!.length > 1 ? '${byCh[ch]![1]}' : null,
          track: '${byCh[ch]!.first}',
        ),
    ];
  }

  /// Recorded spans of [track] in [fromUtc, toUtc), paging until done.
  Future<List<Segment>> search(String track, DateTime fromUtc, DateTime toUtc, Duration offset) async {
    final out = <Segment>[];
    final searchId = _uuid();
    var pos = 0;
    var withType = true;
    for (var page = 0; page < 50; page++) {
      final body = searchBody(searchId, track, fromUtc, toUtc, offset, pos, withRecordType: withType);
      XmlDocument d;
      try {
        d = await _xml('POST', '/ISAPI/ContentMgmt/search', body: body);
      } on HikError catch (e) {
        if (withType && e.kind != HikErrorKind.auth && e.kind != HikErrorKind.offline) {
          withType = false; // some firmware rejects the metadata filter
          continue;
        }
        rethrow;
      }
      final (segs, more) = parseSearch(d, offset);
      out.addAll(segs);
      pos += segs.length;
      if (!more || segs.isEmpty) break;
    }
    out.sort((a, b) => a.start.compareTo(b.start));
    return mergeSegments(out);
  }

  static String searchBody(String id, String track, DateTime from, DateTime to, Duration off, int pos,
      {bool withRecordType = true}) {
    final b = XmlBuilder();
    b.processing('xml', 'version="1.0" encoding="UTF-8"');
    b.element('CMSearchDescription', nest: () {
      b.element('searchID', nest: id);
      b.element('trackList', nest: () => b.element('trackID', nest: track));
      b.element('timeSpanList', nest: () {
        b.element('timeSpan', nest: () {
          b.element('startTime', nest: isapiTime(from, off));
          b.element('endTime', nest: isapiTime(to, off));
        });
      });
      b.element('maxResults', nest: '40');
      b.element('searchResultPostion', nest: '$pos');
      if (withRecordType) {
        b.element('metadataList', nest: () => b.element('metadataDescriptor', nest: '//recordType.meta.std-cgi.com'));
      }
    });
    return b.buildDocument().toXmlString();
  }

  static (List<Segment>, bool) parseSearch(XmlDocument d, Duration offset) {
    final more = _t(d.rootElement, 'responseStatusStrg').toUpperCase() == 'MORE';
    final segs = <Segment>[];
    for (final m in _all(d, 'searchMatchItem')) {
      final s = parseIsapiTime(_t(m, 'startTime'), offset);
      final e = parseIsapiTime(_t(m, 'endTime'), offset);
      if (s != null && e != null && e.isAfter(s)) segs.add(Segment(s, e));
    }
    return (segs, more);
  }

  static List<Segment> mergeSegments(List<Segment> sorted) {
    final out = <Segment>[];
    for (final s in sorted) {
      if (out.isNotEmpty && !s.start.isAfter(out.last.end.add(const Duration(seconds: 2)))) {
        if (s.end.isAfter(out.last.end)) out[out.length - 1] = Segment(out.last.start, s.end);
      } else {
        out.add(s);
      }
    }
    return out;
  }

  static String _uuid() {
    final rnd = Random.secure();
    final h = List.generate(16, (_) => rnd.nextInt(256).toRadixString(16).padLeft(2, '0')).join();
    return '${h.substring(0, 8)}-${h.substring(8, 12)}-4${h.substring(13, 16)}-a${h.substring(17, 20)}-${h.substring(20, 32)}';
  }
}

/// RTSP URLs. They carry the password, so they are built in memory just
/// before opening a player and must never be logged or stored.
class RtspUrls {
  static String _cred(String u, String p) => '${Uri.encodeComponent(u)}:${Uri.encodeComponent(p)}@';
  static String _host(String h) => h.contains(':') && !h.startsWith('[') ? '[$h]' : h;

  static String live(Device d, String password, String streamId) =>
      'rtsp://${_cred(d.username, password)}${_host(d.host)}:${d.rtspPort}/Streaming/Channels/$streamId';

  static String playback(Device d, String password, String track, DateTime startUtc, Duration offset) =>
      'rtsp://${_cred(d.username, password)}${_host(d.host)}:${d.rtspPort}/Streaming/tracks/$track?starttime=${rtspTime(startUtc, offset)}';

  /// Same URL with the credentials removed, for display and diagnostics.
  static String redact(String url) => url.replaceFirst(RegExp(r'//[^@/]*@'), '//***@');
}
