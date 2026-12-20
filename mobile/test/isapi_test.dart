import 'package:flutter_test/flutter_test.dart';
import 'package:onz_view/core/hik/digest.dart';
import 'package:onz_view/core/hik/isapi.dart';
import 'package:onz_view/core/hik/models.dart';

import 'fake_nvr.dart';

void main() {
  group('digest', () {
    test('RFC 2617 example', () {
      final a = DigestAuth('Mufasa', 'Circle Of Life');
      expect(a.challenge('Digest realm="testrealm@host.com", qop="auth,auth-int", nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093", opaque="5ccc069c403ebaf9f0171e9517f40e41"'), isTrue);
      final h = a.authorization('GET', '/dir/index.html', cnonce: '0a4f113b');
      expect(h, contains('response="6629fae49393a05397450978507c4ef1"'));
      expect(h, contains('nc=00000001'));
      expect(a.authorization('GET', '/dir/index.html', cnonce: '0a4f113b'), contains('nc=00000002'));
    });

    test('rejects non-digest challenges', () {
      expect(DigestAuth('u', 'p').challenge('Basic realm="x"'), isFalse);
    });

    test('parses quoted values with commas', () {
      final p = DigestAuth.parseParams('realm="a, b", nonce=xyz, qop="auth"');
      expect(p['realm'], 'a, b');
      expect(p['nonce'], 'xyz');
    });
  });

  group('ISAPI against a fake NVR (simulated)', () {
    late FakeNvr nvr;
    setUp(() async => nvr = await FakeNvr.start());
    tearDown(() => nvr.close());

    IsapiClient client({String pw = 'secret'}) =>
        IsapiClient(host: '127.0.0.1', port: nvr.port, https: false, username: 'admin', password: pw);

    test('deviceInfo with digest auth', () async {
      final c = client();
      final i = await c.deviceInfo();
      expect(i.model, 'DS-9664NI-I16');
      expect(i.serial, 'DS-9664NI-I160000AAWR123');
      expect(i.name, 'Main NVR');
      await c.deviceInfo();
      expect(nvr.paths.where((p) => p.endsWith('deviceInfo')).length, 2);
      c.close();
    });

    test('wrong password is reported as auth and not retried forever', () async {
      final c = client(pw: 'nope');
      await expectLater(c.deviceInfo(), throwsA(isA<HikError>().having((e) => e.kind, 'kind', HikErrorKind.auth)));
      c.close();
    });

    test('offline device', () async {
      final port = nvr.port;
      await nvr.close();
      final c = IsapiClient(host: '127.0.0.1', port: port, https: false, username: 'admin', password: 'secret', timeout: const Duration(seconds: 2));
      await expectLater(c.deviceInfo(), throwsA(isA<HikError>().having((e) => e.kind, 'kind', HikErrorKind.offline)));
      c.close();
      nvr = await FakeNvr.start();
    });

    test('cameras use the device stream mapping, sorted by channel', () async {
      final c = client();
      final cams = await c.cameras('d1');
      expect(cams.map((x) => x.channelId), ['1', '2', '10']);
      expect(cams[0].mainStream, '3301');
      expect(cams[0].subStream, '3302');
      expect(cams[0].track, '3301');
      expect(cams[0].ip, '192.168.254.2');
      expect(cams[0].model, 'DS-2CD2143G2');
      expect(cams[1].name, 'Camera 2');
      expect(cams[1].mainStream, '201');
      expect(cams[1].subStream, '202');
      expect(cams[2].online, isFalse);
      c.close();
    });

    test('standalone device falls back to its own streaming channels', () async {
      nvr.standalone = true;
      final c = client();
      final cams = await c.cameras('cam');
      expect(cams.single.name, 'Lobby');
      expect(cams.single.mainStream, '101');
      expect(cams.single.subStream, '102');
      c.close();
    });

    test('time offset and paged search in device time', () async {
      final c = client();
      final off = await c.timeOffset();
      expect(off, const Duration(hours: 3));
      final from = DateTime.utc(2026, 1, 1, 20);
      final segs = await c.search('3301', from, from.add(const Duration(hours: 12)), off);
      expect(nvr.searches.length, 2);
      expect(nvr.searches.first, contains('<trackID>3301</trackID>'));
      expect(nvr.searches.first, contains('<startTime>2026-01-01T23:00:00Z</startTime>'));
      expect(nvr.searches.last, contains('<searchResultPostion>1</searchResultPostion>'));
      expect(segs.length, 2);
      expect(segs[0].start, DateTime.utc(2026, 1, 1, 20, 50));
      expect(segs[0].end, DateTime.utc(2026, 1, 1, 21, 30));
      expect(segs[1].start, DateTime.utc(2026, 1, 1, 23));
      c.close();
    });

    test('search retries without the recordType filter when rejected', () async {
      nvr.rejectRecordType = true;
      final c = client();
      final segs = await c.search('3301', DateTime.utc(2026, 1, 1), DateTime.utc(2026, 1, 2), Duration.zero);
      expect(segs, isNotEmpty);
      expect(nvr.searches.first, contains('metadataDescriptor'));
      expect(nvr.searches[1], isNot(contains('metadataDescriptor')));
      c.close();
    });
  });

  group('RTSP urls', () {
    final d = Device(id: 'd', name: 'n', host: 'nvr.example.com', rtspPort: 554, username: 'ad min');
    test('live and playback, credentials encoded', () {
      expect(RtspUrls.live(d, 'p@ss:/', '3302'), 'rtsp://ad%20min:p%40ss%3A%2F@nvr.example.com:554/Streaming/Channels/3302');
      expect(RtspUrls.playback(d, 'x', '3301', DateTime.utc(2026, 1, 1, 20, 50), const Duration(hours: 3)),
          'rtsp://ad%20min:x@nvr.example.com:554/Streaming/tracks/3301?starttime=20260101T235000Z');
    });
    test('IPv6 hosts are bracketed', () {
      final v6 = Device(id: 'd', name: 'n', host: 'fd00::5', username: 'a');
      expect(RtspUrls.live(v6, 'p', '101'), 'rtsp://a:p@[fd00::5]:554/Streaming/Channels/101');
    });
    test('redact removes the password', () {
      expect(RtspUrls.redact(RtspUrls.live(d, 'secret', '1')), 'rtsp://***@nvr.example.com:554/Streaming/Channels/1');
    });
  });
}
