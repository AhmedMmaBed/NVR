import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';

/// HTTP Digest authentication (RFC 7616, MD5 / MD5-sess, qop=auth), as
/// Hikvision ISAPI requires. One instance per device keeps the server
/// nonce and the request counter, so later requests skip the 401
/// round-trip.
class DigestAuth {
  DigestAuth(this.username, this.password, {Random? random}) : _rnd = random ?? Random.secure();

  final String username;
  final String password;
  final Random _rnd;

  String? _realm, _nonce, _opaque, _qop, _algorithm;
  int _nc = 0;

  bool get hasChallenge => _nonce != null;

  /// Parses a `WWW-Authenticate: Digest ...` header. Returns false when it
  /// is not a digest challenge.
  bool challenge(String header) {
    final h = header.trim();
    if (!h.toLowerCase().startsWith('digest ')) return false;
    final p = parseParams(h.substring(7));
    if (p['nonce'] == null || p['realm'] == null) return false;
    final stale = (p['stale'] ?? '').toLowerCase() == 'true';
    if (!stale || _nonce != p['nonce']) _nc = 0;
    _realm = p['realm'];
    _nonce = p['nonce'];
    _opaque = p['opaque'];
    _algorithm = p['algorithm'];
    final qops = (p['qop'] ?? '').split(',').map((s) => s.trim()).toList();
    _qop = qops.contains('auth') ? 'auth' : (qops.first.isEmpty ? null : qops.first);
    return true;
  }

  /// Authorization header for a request (uri = path + query).
  String authorization(String method, String uri, {String? cnonce}) {
    if (_nonce == null) throw StateError('no digest challenge yet');
    _nc++;
    final nc = _nc.toRadixString(16).padLeft(8, '0');
    final cn = cnonce ?? _hex(16);
    String md5s(String s) => md5.convert(utf8.encode(s)).toString();
    var ha1 = md5s('$username:$_realm:$password');
    if ((_algorithm ?? '').toUpperCase() == 'MD5-SESS') ha1 = md5s('$ha1:$_nonce:$cn');
    final ha2 = md5s('$method:$uri');
    final response = _qop == null ? md5s('$ha1:$_nonce:$ha2') : md5s('$ha1:$_nonce:$nc:$cn:$_qop:$ha2');
    final parts = <String>[
      'username="${_q(username)}"',
      'realm="${_q(_realm!)}"',
      'nonce="${_q(_nonce!)}"',
      'uri="${_q(uri)}"',
      if (_algorithm != null) 'algorithm=$_algorithm',
      'response="$response"',
      if (_opaque != null) 'opaque="${_q(_opaque!)}"',
      if (_qop != null) ...['qop=$_qop', 'nc=$nc', 'cnonce="$cn"'],
    ];
    return 'Digest ${parts.join(', ')}';
  }

  String _hex(int n) => List.generate(n, (_) => _rnd.nextInt(256).toRadixString(16).padLeft(2, '0')).join();
  static String _q(String s) => s.replaceAll('\\', '\\\\').replaceAll('"', '\\"');

  /// key="value", key=token pairs; tolerates commas inside quotes.
  static Map<String, String> parseParams(String s) {
    final out = <String, String>{};
    final re = RegExp(r'(\w+)\s*=\s*(?:"((?:[^"\\]|\\.)*)"|([^,\s]*))');
    for (final m in re.allMatches(s)) {
      out[m.group(1)!.toLowerCase()] = (m.group(2) ?? m.group(3) ?? '').replaceAll(RegExp(r'\\(.)'), r'$1');
    }
    return out;
  }
}
