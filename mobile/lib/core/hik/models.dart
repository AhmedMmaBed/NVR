/// Vendor-neutral models used by the UI. Passwords never live here: they
/// are read from secure storage only when a request is made.
class Device {
  Device({
    required this.id,
    required this.name,
    required this.host,
    this.httpPort = 80,
    this.rtspPort = 554,
    this.https = false,
    required this.username,
    this.vendor = 'hikvision',
    this.model = '',
    this.serial = '',
    this.firmware = '',
    this.lastError = '',
    this.certSha256 = '',
  });

  final String id;
  String name, host, username, vendor, model, serial, firmware, lastError;

  /// TLS pin (trust on first use) when [https] is on; not a secret.
  String certSha256;
  int httpPort, rtspPort;
  bool https;

  Map<String, dynamic> toJson() => {
        'id': id, 'name': name, 'host': host, 'httpPort': httpPort, 'rtspPort': rtspPort, 'https': https,
        'username': username, 'vendor': vendor, 'model': model, 'serial': serial, 'firmware': firmware,
        'lastError': lastError, 'certSha256': certSha256,
      };

  factory Device.fromJson(Map<String, dynamic> j) => Device(
        id: j['id'] as String,
        name: j['name'] as String? ?? '',
        host: j['host'] as String? ?? '',
        httpPort: j['httpPort'] as int? ?? 80,
        rtspPort: j['rtspPort'] as int? ?? 554,
        https: j['https'] as bool? ?? false,
        username: j['username'] as String? ?? 'admin',
        vendor: j['vendor'] as String? ?? 'hikvision',
        model: j['model'] as String? ?? '',
        serial: j['serial'] as String? ?? '',
        firmware: j['firmware'] as String? ?? '',
        lastError: j['lastError'] as String? ?? '',
        certSha256: j['certSha256'] as String? ?? '',
      );
}

class DeviceInfo {
  const DeviceInfo({this.name = '', this.model = '', this.serial = '', this.firmware = '', this.type = ''});
  final String name, model, serial, firmware, type;
}

/// A camera channel on an NVR. [mainStream]/[subStream] are the device's
/// streaming ids (e.g. 101 / 102); [track] is the recording track.
class Camera {
  const Camera({
    required this.deviceId,
    required this.channelId,
    required this.name,
    required this.online,
    required this.mainStream,
    this.subStream,
    required this.track,
    this.ip = '',
    this.model = '',
  });

  final String deviceId, channelId, name, mainStream, track, ip, model;
  final String? subStream;
  final bool online;

  String get key => '$deviceId/$channelId';

  Map<String, dynamic> toJson() => {
        'deviceId': deviceId, 'channelId': channelId, 'name': name, 'online': online, 'main': mainStream,
        'sub': subStream, 'track': track, 'ip': ip, 'model': model,
      };

  factory Camera.fromJson(Map<String, dynamic> j) => Camera(
        deviceId: j['deviceId'] as String,
        channelId: j['channelId'] as String,
        name: j['name'] as String? ?? '',
        online: j['online'] as bool? ?? true,
        mainStream: j['main'] as String,
        subStream: j['sub'] as String?,
        track: j['track'] as String? ?? j['main'] as String,
        ip: j['ip'] as String? ?? '',
        model: j['model'] as String? ?? '',
      );
}

/// A recorded span, in UTC, [start, end).
class Segment {
  const Segment(this.start, this.end);
  final DateTime start, end;
}

enum HikErrorKind { offline, auth, permission, notSupported, other }

class HikError implements Exception {
  HikError(this.kind, this.message);
  final HikErrorKind kind;
  final String message;
  @override
  String toString() => message;
}
