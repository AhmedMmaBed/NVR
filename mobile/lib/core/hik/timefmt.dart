// Device-time helpers. Hikvision NVRs keep recordings in their own local
// time; ISAPI search and RTSP playback both speak that "wire" time with a
// trailing Z that does NOT mean UTC. The app keeps everything in UTC and
// converts at the edge with the device's UTC offset.

/// Offset from `/ISAPI/System/time`: prefers the numeric offset in
/// `localTime` (e.g. `2026-12-20T10:00:00+02:00`), falls back to the POSIX
/// `timeZone` (e.g. `CST-2:00:00`, sign inverted: -2 means UTC+2).
Duration parseDeviceOffset({String? localTime, String? timeZone}) {
  final lt = (localTime ?? '').trim();
  final m = RegExp(r'([+-])(\d{2}):?(\d{2})$').firstMatch(lt);
  if (m != null) {
    final d = Duration(hours: int.parse(m.group(2)!), minutes: int.parse(m.group(3)!));
    return m.group(1) == '-' ? -d : d;
  }
  final tz = (timeZone ?? '').trim();
  final p = RegExp(r'^[A-Za-z]+([+-]?)(\d{1,2})(?::(\d{2}))?').firstMatch(tz);
  if (p != null) {
    final d = Duration(hours: int.parse(p.group(2)!), minutes: int.parse(p.group(3) ?? '0'));
    return p.group(1) == '-' ? d : -d; // POSIX: west is positive
  }
  return Duration.zero;
}

String _two(int n) => n.toString().padLeft(2, '0');

/// UTC instant → ISAPI wire string `2006-01-02T15:04:05Z` in device time.
String isapiTime(DateTime utc, Duration offset) {
  final t = utc.toUtc().add(offset);
  return '${t.year.toString().padLeft(4, '0')}-${_two(t.month)}-${_two(t.day)}T${_two(t.hour)}:${_two(t.minute)}:${_two(t.second)}Z';
}

/// UTC instant → RTSP playback `starttime=20060102T150405Z` in device time.
String rtspTime(DateTime utc, Duration offset) {
  final t = utc.toUtc().add(offset);
  return '${t.year.toString().padLeft(4, '0')}${_two(t.month)}${_two(t.day)}T${_two(t.hour)}${_two(t.minute)}${_two(t.second)}Z';
}

/// ISAPI wire string → UTC. Accepts a trailing Z (device time) or an
/// explicit offset (then the offset is honoured and [offset] ignored).
DateTime? parseIsapiTime(String s, Duration offset) {
  s = s.trim();
  final m = RegExp(r'^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.\d+)?(Z|[+-]\d{2}:?\d{2})?$').firstMatch(s);
  if (m == null) return null;
  final wall = DateTime.utc(int.parse(m.group(1)!), int.parse(m.group(2)!), int.parse(m.group(3)!),
      int.parse(m.group(4)!), int.parse(m.group(5)!), int.parse(m.group(6)!));
  final z = m.group(7);
  if (z == null || z == 'Z') return wall.subtract(offset);
  return wall.subtract(parseDeviceOffset(localTime: z));
}
