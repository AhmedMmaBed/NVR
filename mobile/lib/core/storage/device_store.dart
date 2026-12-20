import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../hik/models.dart';

/// Abstract key/value for secrets so tests can run without platform code.
abstract class SecretStore {
  Future<String?> read(String key);
  Future<void> write(String key, String value);
  Future<void> delete(String key);
}

/// Android Keystore / iOS Keychain via flutter_secure_storage.
class PlatformSecretStore implements SecretStore {
  const PlatformSecretStore();
  static const _s = FlutterSecureStorage();
  @override
  Future<String?> read(String key) => _s.read(key: key);
  @override
  Future<void> write(String key, String value) => _s.write(key: key, value: value);
  @override
  Future<void> delete(String key) => _s.delete(key: key);
}

class MemorySecretStore implements SecretStore {
  final Map<String, String> m = {};
  @override
  Future<String?> read(String key) async => m[key];
  @override
  Future<void> write(String key, String value) async => m[key] = value;
  @override
  Future<void> delete(String key) async => m.remove(key);
}

/// Devices and cached camera lists in shared preferences; passwords only
/// in the platform secret store, never in preferences, logs or backups.
class DeviceStore {
  DeviceStore(this.prefs, this.secrets);
  final SharedPreferences prefs;
  final SecretStore secrets;

  static const _kDevices = 'devices.v1';
  static const _kFav = 'favorites.v1';
  static String _kCams(String id) => 'cameras.v1.$id';
  static String _kPw(String id) => 'pw.$id';

  List<Device> devices() {
    final raw = prefs.getString(_kDevices);
    if (raw == null) return [];
    return (jsonDecode(raw) as List).map((e) => Device.fromJson(e as Map<String, dynamic>)).toList();
  }

  Future<void> _put(List<Device> ds) => prefs.setString(_kDevices, jsonEncode(ds.map((d) => d.toJson()).toList()));

  Future<void> save(Device d, {String? password}) async {
    final ds = devices();
    final i = ds.indexWhere((x) => x.id == d.id);
    if (i >= 0) {
      ds[i] = d;
    } else {
      ds.add(d);
    }
    await _put(ds);
    if (password != null) await secrets.write(_kPw(d.id), password);
  }

  Future<void> delete(String id) async {
    await _put(devices()..removeWhere((d) => d.id == id));
    await prefs.remove(_kCams(id));
    await secrets.delete(_kPw(id));
    final fav = favorites()..removeWhere((k) => k.startsWith('$id/'));
    await prefs.setStringList(_kFav, fav.toList());
  }

  Future<String> password(String id) async => await secrets.read(_kPw(id)) ?? '';

  List<Camera> cachedCameras(String id) {
    final raw = prefs.getString(_kCams(id));
    if (raw == null) return [];
    return (jsonDecode(raw) as List).map((e) => Camera.fromJson(e as Map<String, dynamic>)).toList();
  }

  Future<void> cacheCameras(String id, List<Camera> cams) =>
      prefs.setString(_kCams(id), jsonEncode(cams.map((c) => c.toJson()).toList()));

  Set<String> favorites() => (prefs.getStringList(_kFav) ?? []).toSet();

  Future<void> toggleFavorite(String key) async {
    final f = favorites();
    if (!f.remove(key)) f.add(key);
    await prefs.setStringList(_kFav, f.toList());
  }
}
