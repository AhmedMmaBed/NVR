import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:onz_view/core/hik/models.dart';
import 'package:onz_view/core/hik/timefmt.dart';
import 'package:onz_view/core/net.dart';
import 'package:onz_view/core/providers.dart';
import 'package:onz_view/core/settings.dart';
import 'package:onz_view/core/storage/device_store.dart';
import 'package:onz_view/features/playback/timeline.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  group('device time', () {
    test('offset from localTime and POSIX timeZone', () {
      expect(parseDeviceOffset(localTime: '2026-01-01T10:00:00+03:00'), const Duration(hours: 3));
      expect(parseDeviceOffset(localTime: '2026-01-01T10:00:00-0530'), -const Duration(hours: 5, minutes: 30));
      expect(parseDeviceOffset(timeZone: 'CST-2:00:00'), const Duration(hours: 2));
      expect(parseDeviceOffset(timeZone: 'EST+5'), -const Duration(hours: 5));
      expect(parseDeviceOffset(), Duration.zero);
    });
    test('wire formats round-trip', () {
      final t = DateTime.utc(2026, 3, 9, 22, 15, 7);
      const off = Duration(hours: 2);
      expect(isapiTime(t, off), '2026-03-10T00:15:07Z');
      expect(rtspTime(t, off), '20260310T001507Z');
      expect(parseIsapiTime('2026-03-10T00:15:07Z', off), t);
      expect(parseIsapiTime('2026-03-10T00:15:07+02:00', Duration.zero), t);
      expect(parseIsapiTime('garbage', off), isNull);
    });
  });

  test('host classification matches the desktop SCM', () {
    expect(classifyHost('192.168.1.64'), 'LOCAL_LAN');
    expect(classifyHost('10.0.0.5'), 'LOCAL_LAN');
    expect(classifyHost('172.20.1.1'), 'LOCAL_LAN');
    expect(classifyHost('172.32.1.1'), 'DIRECT_IP');
    expect(classifyHost('41.33.10.2'), 'DIRECT_IP');
    expect(classifyHost('nvr.example.com'), 'DOMAIN_DDNS');
    expect(classifyHost('nvr.local'), 'LOCAL_LAN');
    expect(classifyHost('nvr'), 'LOCAL_LAN');
    expect(classifyHost('[fd00::1]'), 'LOCAL_LAN');
    expect(classifyHost('2001:db8::1'), 'DIRECT_IP');
  });

  test('stream choice: sub in grids, main alone, user override', () {
    const s = AppSettings();
    expect(s.useMain(tiles: 1, cellular: false), isTrue);
    expect(s.useMain(tiles: 4, cellular: false), isFalse);
    expect(s.useMain(tiles: 1, cellular: true), isFalse);
    expect(s.copyWith(wifiQuality: StreamQuality.main).useMain(tiles: 16, cellular: false), isTrue);
  });

  test('timeline snaps a gap to the next recording', () {
    final a = Segment(DateTime.utc(2026, 1, 1, 1), DateTime.utc(2026, 1, 1, 2));
    final b = Segment(DateTime.utc(2026, 1, 1, 5), DateTime.utc(2026, 1, 1, 6));
    expect(snapToRecording([a, b], DateTime.utc(2026, 1, 1, 1, 30)), DateTime.utc(2026, 1, 1, 1, 30));
    expect(snapToRecording([a, b], DateTime.utc(2026, 1, 1, 3)), b.start);
    expect(snapToRecording([a, b], DateTime.utc(2026, 1, 1, 7)), isNull);
  });

  group('storage', () {
    late SharedPreferences prefs;
    late MemorySecretStore secrets;
    setUp(() async {
      SharedPreferences.setMockInitialValues({});
      prefs = await SharedPreferences.getInstance();
      secrets = MemorySecretStore();
    });

    test('passwords go to the secret store only', () async {
      final st = DeviceStore(prefs, secrets);
      await st.save(Device(id: 'a', name: 'NVR', host: '10.0.0.2', username: 'admin'), password: 'TopSecret1');
      expect(await st.password('a'), 'TopSecret1');
      for (final k in prefs.getKeys()) {
        expect('${prefs.get(k)}', isNot(contains('TopSecret1')), reason: k);
      }
      await st.toggleFavorite('a/1');
      await st.delete('a');
      expect(st.devices(), isEmpty);
      expect(await st.password('a'), '');
      expect(st.favorites(), isEmpty);
    });

    test('live view paging and slots', () async {
      final c = ProviderContainer(overrides: [prefsProvider.overrideWithValue(prefs), secretsProvider.overrideWithValue(secrets)]);
      addTearDown(c.dispose);
      final n = c.read(liveViewProvider.notifier);
      n.show(List.generate(11, (i) => 'd/$i'));
      expect(c.read(liveViewProvider).tiles, 9);
      expect(c.read(liveViewProvider).pages, 2);
      n.setPage(1);
      expect(c.read(liveViewProvider).visible.whereType<String>().take(2), ['d/9', 'd/10']);
      n.setTiles(4);
      n.removeAt(0);
      expect(c.read(liveViewProvider).visible.first, '');
      n.put(0, 'x/1');
      expect(c.read(liveViewProvider).keys.first, 'x/1');
      final c2 = ProviderContainer(overrides: [prefsProvider.overrideWithValue(prefs), secretsProvider.overrideWithValue(secrets)]);
      addTearDown(c2.dispose);
      expect(c2.read(liveViewProvider).tiles, 4);
      expect(c2.read(liveViewProvider).keys.first, 'x/1');
    });
  });
}
