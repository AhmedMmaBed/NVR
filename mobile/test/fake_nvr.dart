import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:onz_view/core/hik/digest.dart';

/// A local HTTP server that speaks enough ISAPI for the client tests and
/// enforces real digest authentication (qop=auth). Simulation only: it
/// proves the client's protocol handling, not compatibility with a real
/// NVR.
class FakeNvr {
  FakeNvr._(this.server);
  final HttpServer server;
  String user = 'admin', password = 'secret';
  final searches = <String>[];
  final paths = <String>[];
  bool standalone = false;
  bool rejectRecordType = false;

  int get port => server.port;

  static Future<FakeNvr> start() async {
    final s = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final f = FakeNvr._(s);
    s.listen(f._handle);
    return f;
  }

  Future<void> close() => server.close(force: true);

  static String _md5(String s) => md5.convert(utf8.encode(s)).toString();

  bool _authorized(HttpRequest r) {
    final h = r.headers.value(HttpHeaders.authorizationHeader) ?? '';
    if (!h.startsWith('Digest ')) return false;
    final p = DigestAuth.parseParams(h.substring(7));
    if (p['username'] != user || p['nonce'] != 'n0nce') return false;
    final ha1 = _md5('$user:fake-realm:$password');
    final ha2 = _md5('${r.method}:${p['uri']}');
    final want = _md5('$ha1:n0nce:${p['nc']}:${p['cnonce']}:${p['qop']}:$ha2');
    return p['response'] == want && p['uri'] == r.uri.toString();
  }

  Future<void> _handle(HttpRequest r) async {
    final body = await utf8.decoder.bind(r).join();
    final res = r.response;
    if (!_authorized(r)) {
      res.statusCode = 401;
      res.headers.set(HttpHeaders.wwwAuthenticateHeader, 'Digest realm="fake-realm", qop="auth", nonce="n0nce", opaque="0p"');
      await res.close();
      return;
    }
    paths.add('${r.method} ${r.uri.path}');
    res.headers.contentType = ContentType('application', 'xml');
    switch (r.uri.path) {
      case '/ISAPI/System/deviceInfo':
        res.write('<DeviceInfo xmlns="http://www.hikvision.com/ver20/XMLSchema"><deviceName>Main NVR</deviceName>'
            '<model>DS-9664NI-I16</model><serialNumber>DS-9664NI-I160000AAWR123</serialNumber>'
            '<firmwareVersion>V4.61.025</firmwareVersion><firmwareReleasedDate>build 230101</firmwareReleasedDate><deviceType>NVR</deviceType></DeviceInfo>');
      case '/ISAPI/System/time':
        res.write('<Time><localTime>2026-01-01T10:00:00+03:00</localTime><timeZone>CST-3:00:00</timeZone></Time>');
      case '/ISAPI/ContentMgmt/InputProxy/channels':
        if (standalone) {
          res.statusCode = 404;
          break;
        }
        res.write('<InputProxyChannelList xmlns="http://www.hikvision.com/ver20/XMLSchema">'
            '<InputProxyChannel><id>1</id><name>Gate A</name><sourceInputPortDescriptor><ipAddress>192.168.254.2</ipAddress><model>DS-2CD2143G2</model></sourceInputPortDescriptor></InputProxyChannel>'
            '<InputProxyChannel><id>10</id><name>Gate B</name></InputProxyChannel>'
            '<InputProxyChannel><id>2</id><name></name></InputProxyChannel></InputProxyChannelList>');
      case '/ISAPI/ContentMgmt/InputProxy/channels/status':
        res.write('<InputProxyChannelStatusList><InputProxyChannelStatus><id>1</id><online>true</online></InputProxyChannelStatus>'
            '<InputProxyChannelStatus><id>10</id><online>false</online></InputProxyChannelStatus>'
            '<InputProxyChannelStatus><id>2</id><online>true</online></InputProxyChannelStatus></InputProxyChannelStatusList>');
      case '/ISAPI/ContentMgmt/StreamingProxy/channels':
        // channel 1 has non-conventional ids (as in the desktop test).
        res.write('<StreamingChannelList><StreamingChannel><id>3302</id><Video><dynVideoInputChannelID>1</dynVideoInputChannelID></Video></StreamingChannel>'
            '<StreamingChannel><id>3301</id><Video><dynVideoInputChannelID>1</dynVideoInputChannelID></Video></StreamingChannel></StreamingChannelList>');
      case '/ISAPI/Streaming/channels':
        res.write('<StreamingChannelList><StreamingChannel><id>101</id><channelName>Lobby</channelName></StreamingChannel>'
            '<StreamingChannel><id>102</id><channelName>Lobby</channelName></StreamingChannel></StreamingChannelList>');
      case '/ISAPI/ContentMgmt/search':
        searches.add(body);
        if (rejectRecordType && body.contains('metadataDescriptor')) {
          res.statusCode = 400;
          break;
        }
        if (body.contains('<searchResultPostion>0<')) {
          res.write('<CMSearchResult><responseStatusStrg>MORE</responseStatusStrg><matchList>'
              '<searchMatchItem><timeSpan><startTime>2026-01-01T23:50:00Z</startTime><endTime>2026-01-02T00:05:00Z</endTime></timeSpan></searchMatchItem>'
              '</matchList></CMSearchResult>');
        } else {
          res.write('<CMSearchResult><responseStatusStrg>OK</responseStatusStrg><matchList>'
              '<searchMatchItem><timeSpan><startTime>2026-01-02T00:05:00Z</startTime><endTime>2026-01-02T00:30:00Z</endTime></timeSpan></searchMatchItem>'
              '<searchMatchItem><timeSpan><startTime>2026-01-02T02:00:00Z</startTime><endTime>2026-01-02T02:10:00Z</endTime></timeSpan></searchMatchItem>'
              '</matchList></CMSearchResult>');
        }
      default:
        res.statusCode = 404;
    }
    await res.close();
  }
}
