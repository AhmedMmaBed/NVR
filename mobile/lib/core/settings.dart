import 'package:shared_preferences/shared_preferences.dart';

enum StreamQuality { auto, sub, main }

/// User preferences. Defaults favour low data and battery use.
class AppSettings {
  const AppSettings({
    this.language = '',
    this.wifiQuality = StreamQuality.auto,
    this.cellularQuality = StreamQuality.sub,
    this.maxStreams = 9,
    this.hwDecode = true,
  });

  /// '' = follow the phone, 'ar' or 'en'.
  final String language;
  final StreamQuality wifiQuality, cellularQuality;

  /// Upper bound on simultaneous live players (4, 9 or 16).
  final int maxStreams;
  final bool hwDecode;

  AppSettings copyWith({String? language, StreamQuality? wifiQuality, StreamQuality? cellularQuality, int? maxStreams, bool? hwDecode}) =>
      AppSettings(
        language: language ?? this.language,
        wifiQuality: wifiQuality ?? this.wifiQuality,
        cellularQuality: cellularQuality ?? this.cellularQuality,
        maxStreams: maxStreams ?? this.maxStreams,
        hwDecode: hwDecode ?? this.hwDecode,
      );

  static AppSettings load(SharedPreferences p) => AppSettings(
        language: p.getString('set.lang') ?? '',
        wifiQuality: StreamQuality.values.asNameMap()[p.getString('set.wifiQ')] ?? StreamQuality.auto,
        cellularQuality: StreamQuality.values.asNameMap()[p.getString('set.cellQ')] ?? StreamQuality.sub,
        maxStreams: p.getInt('set.maxStreams') ?? 9,
        hwDecode: p.getBool('set.hw') ?? true,
      );

  Future<void> save(SharedPreferences p) async {
    await p.setString('set.lang', language);
    await p.setString('set.wifiQ', wifiQuality.name);
    await p.setString('set.cellQ', cellularQuality.name);
    await p.setInt('set.maxStreams', maxStreams);
    await p.setBool('set.hw', hwDecode);
  }

  /// Which stream a tile uses: sub-stream in a grid, main when alone,
  /// unless the user forced one.
  bool useMain({required int tiles, required bool cellular}) {
    final q = cellular ? cellularQuality : wifiQuality;
    return switch (q) {
      StreamQuality.main => true,
      StreamQuality.sub => false,
      StreamQuality.auto => tiles == 1,
    };
  }
}
