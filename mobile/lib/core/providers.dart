import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'hik/isapi.dart';
import 'hik/models.dart';
import 'net.dart';
import 'settings.dart';
import 'storage/device_store.dart';

/// Overridden in main() with the loaded instance.
final prefsProvider = Provider<SharedPreferences>((ref) => throw UnimplementedError('prefs not loaded'));
final secretsProvider = Provider<SecretStore>((ref) => const PlatformSecretStore());
final storeProvider = Provider<DeviceStore>((ref) => DeviceStore(ref.watch(prefsProvider), ref.watch(secretsProvider)));

class SettingsNotifier extends Notifier<AppSettings> {
  @override
  AppSettings build() => AppSettings.load(ref.watch(prefsProvider));
  Future<void> set(AppSettings s) async {
    state = s;
    await s.save(ref.read(prefsProvider));
  }
}

final settingsProvider = NotifierProvider<SettingsNotifier, AppSettings>(SettingsNotifier.new);

class DevicesNotifier extends Notifier<List<Device>> {
  @override
  List<Device> build() => ref.watch(storeProvider).devices();

  Future<void> save(Device d, {String? password}) async {
    await ref.read(storeProvider).save(d, password: password);
    state = ref.read(storeProvider).devices();
    ref.invalidate(camerasProvider(d.id));
    ref.invalidate(offsetProvider(d.id));
  }

  Future<void> delete(String id) async {
    await ref.read(storeProvider).delete(id);
    state = ref.read(storeProvider).devices();
    ref.invalidate(favoritesProvider);
  }
}

final devicesProvider = NotifierProvider<DevicesNotifier, List<Device>>(DevicesNotifier.new);

Device? deviceById(List<Device> ds, String id) => ds.where((d) => d.id == id).firstOrNull;

/// Opens a client for a device with its stored password and TLS pin.
Future<IsapiClient> openClient(DeviceStore store, Device d) async => IsapiClient(
      host: d.host,
      port: d.httpPort,
      https: d.https,
      username: d.username,
      password: await store.password(d.id),
      pinnedSha256: d.certSha256,
    );

class CameraList {
  const CameraList(this.cameras, {this.error, this.fromCache = false});
  final List<Camera> cameras;
  final HikError? error;
  final bool fromCache;
}

/// Live camera list from the device; on failure the last saved list, so
/// the app stays usable offline.
final camerasProvider = FutureProvider.family<CameraList, String>((ref, id) async {
  final store = ref.read(storeProvider);
  final d = deviceById(ref.read(devicesProvider), id);
  if (d == null) return const CameraList([]);
  final c = await openClient(store, d);
  try {
    final cams = await c.cameras(id);
    await store.cacheCameras(id, cams);
    return CameraList(cams);
  } on HikError catch (e) {
    return CameraList(store.cachedCameras(id), error: e, fromCache: true);
  } finally {
    c.close();
  }
});

final offsetProvider = FutureProvider.family<Duration, String>((ref, id) async {
  final store = ref.read(storeProvider);
  final d = deviceById(ref.read(devicesProvider), id);
  if (d == null) return Duration.zero;
  final c = await openClient(store, d);
  try {
    return await c.timeOffset();
  } finally {
    c.close();
  }
});

/// Every camera the app knows, from the saved lists (no network). Used by
/// pickers and the dashboard so 1,500 cameras cost no requests.
final allCamerasProvider = Provider<List<Camera>>((ref) {
  final store = ref.watch(storeProvider);
  final ds = ref.watch(devicesProvider);
  final out = <Camera>[];
  for (final d in ds) {
    final live = ref.watch(camerasProvider(d.id)).value;
    out.addAll(live?.cameras ?? store.cachedCameras(d.id));
  }
  return out;
});

class FavoritesNotifier extends Notifier<Set<String>> {
  @override
  Set<String> build() => ref.watch(storeProvider).favorites();
  Future<void> toggle(String key) async {
    await ref.read(storeProvider).toggleFavorite(key);
    state = ref.read(storeProvider).favorites();
  }
}

final favoritesProvider = NotifierProvider<FavoritesNotifier, Set<String>>(FavoritesNotifier.new);

/// What the live grid shows: camera keys in slot order and the layout.
class LiveView {
  const LiveView({this.keys = const [], this.tiles = 4, this.page = 0});
  final List<String> keys;
  final int tiles, page;
  LiveView copyWith({List<String>? keys, int? tiles, int? page}) =>
      LiveView(keys: keys ?? this.keys, tiles: tiles ?? this.tiles, page: page ?? this.page);
  int get pages => keys.isEmpty ? 1 : (keys.length + tiles - 1) ~/ tiles;
  List<String?> get visible => List.generate(tiles, (i) {
        final j = page * tiles + i;
        return j < keys.length ? keys[j] : null;
      });
}

class LiveViewNotifier extends Notifier<LiveView> {
  static const _k = 'live.v1';
  @override
  LiveView build() {
    final p = ref.watch(prefsProvider);
    return LiveView(keys: p.getStringList('$_k.keys') ?? const [], tiles: p.getInt('$_k.tiles') ?? 4);
  }

  void _save() {
    final p = ref.read(prefsProvider);
    p.setStringList('$_k.keys', state.keys);
    p.setInt('$_k.tiles', state.tiles);
  }

  void show(List<String> keys, {int? tiles}) {
    final max = ref.read(settingsProvider).maxStreams;
    var t = tiles ?? (keys.length <= 1 ? 1 : keys.length <= 4 ? 4 : keys.length <= 9 ? 9 : 16);
    if (t > max) t = max;
    state = LiveView(keys: keys, tiles: t);
    _save();
  }

  void setTiles(int t) {
    state = state.copyWith(tiles: t, page: 0);
    _save();
  }

  void setPage(int p) => state = state.copyWith(page: p.clamp(0, state.pages - 1));

  void put(int slot, String key) {
    final ks = [...state.keys]..remove(key);
    final j = state.page * state.tiles + slot;
    while (ks.length < j) {
      ks.add('');
    }
    if (j < ks.length) {
      ks[j] = key;
    } else {
      ks.add(key);
    }
    state = state.copyWith(keys: ks);
    _save();
  }

  void removeAt(int slot) {
    final ks = [...state.keys];
    final j = state.page * state.tiles + slot;
    if (j < ks.length) ks[j] = '';
    while (ks.isNotEmpty && ks.last.isEmpty) {
      ks.removeLast();
    }
    state = state.copyWith(keys: ks);
    _save();
  }
}

final liveViewProvider = NotifierProvider<LiveViewNotifier, LiveView>(LiveViewNotifier.new);

/// True on mobile data, so the cellular quality setting applies.
final cellularProvider = StreamProvider<bool>((ref) =>
    Connectivity().onConnectivityChanged.map((r) => r.contains(ConnectivityResult.mobile) && !r.contains(ConnectivityResult.wifi)));

/// Recently opened camera keys, newest first.
class RecentNotifier extends Notifier<List<String>> {
  @override
  List<String> build() => ref.watch(prefsProvider).getStringList('recent.v1') ?? const [];
  void touch(String key) {
    state = [key, ...state.where((k) => k != key)].take(12).toList();
    ref.read(prefsProvider).setStringList('recent.v1', state);
  }
}

final recentProvider = NotifierProvider<RecentNotifier, List<String>>(RecentNotifier.new);

String connectionType(String host) => classifyHost(host);

/// Index of the visible bottom tab. The shell keeps tabs alive offstage,
/// so video screens check this and release their players when hidden.
class ActiveTab extends Notifier<int> {
  @override
  int build() => 0;
  void set(int i) => state = i;
}

final activeTabProvider = NotifierProvider<ActiveTab, int>(ActiveTab.new);

/// A camera together with its recorder.
typedef CamRef = ({Device device, Camera camera});

final camRefProvider = Provider.family<CamRef?, String>((ref, key) {
  final cams = ref.watch(allCamerasProvider);
  final cam = cams.where((c) => c.key == key).firstOrNull;
  if (cam == null) return null;
  final d = deviceById(ref.watch(devicesProvider), cam.deviceId);
  return d == null ? null : (device: d, camera: cam);
});

/// Number of full-screen video pages open above the tabs. While one is
/// open the grid underneath releases its players.
class Covered extends Notifier<int> {
  @override
  int build() => 0;
  void push() => state++;
  void pop() => state = state > 0 ? state - 1 : 0;
}

final coveredProvider = NotifierProvider<Covered, int>(Covered.new);
