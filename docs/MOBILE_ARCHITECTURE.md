# Onz View mobile — architecture

Flutter app in `mobile/` (Android + iOS). Phase 2 MVP: a real VMS
client in **local mode**, talking directly to recorders. No Onz account,
no cloud, no desktop needed.

## Decisions

| Topic | Choice | Why |
|---|---|---|
| Name / brand | Onz View, same palette and fonts as the desktop | DECISIONS.md |
| State | Riverpod 3 (`lib/core/providers.dart`) | spec |
| Navigation | go_router, bottom tabs in a `StatefulShellRoute` | spec |
| NVR protocol | Dart port of the Go Hikvision connector (`lib/core/hik/`) | see "Go reuse" |
| Video | media_kit (libmpv) native player, one per tile | RTSP H.264/H.265 on Android + iOS, same engine as the desktop |
| Secrets | flutter_secure_storage (Android Keystore / iOS Keychain) | passwords never in prefs |
| Settings, device list, views | shared_preferences | non-secret |
| Fonts | Inter + IBM Plex Sans Arabic bundled in `assets/fonts` | offline, RTL |

### Go reuse
The desktop core is Go. Reusing it on mobile (gomobile / FFI) was weighed
against a Dart port for this phase:

- What mobile needs now is small: digest HTTP, five ISAPI calls, XML
  parsing, time conversion, RTSP URLs (~500 lines).
- gomobile adds a native library per ABI (+ size), a second build
  toolchain in CI and on macOS, and a bridge for every call.
- The SCM, health and capability engine are not needed until the phone
  has more than one route per device.

So the ISAPI rules were ported, not bound: same endpoints, the device's
stream mapping (`dynVideoInputChannelID`), device-time offset, paged
search with the recordType fallback, `TypeForHost` classification. The
fake-NVR tests reuse the desktop test data. Gomobile is reconsidered with
Phase 4/5 (gateway, P2P), where shared logic grows.

## Layout

```
lib/
  main.dart                 init media_kit, prefs, portrait
  app/  app.dart router.dart theme.dart
  core/
    hik/  digest.dart isapi.dart models.dart timefmt.dart
    storage/device_store.dart   devices, cached cameras, favourites; SecretStore
    providers.dart  settings.dart  net.dart  l10n.dart
  features/
    dashboard/ devices/ live_view/ playback/ settings/
  widgets/  camera_video.dart camera_picker.dart common.dart
test/       fake_nvr.dart isapi_test.dart core_test.dart app_test.dart
```

## Video lifecycle
`CameraVideo` owns one player and releases it:
- when the tile is disposed (layout/page change),
- when the app goes to the background (`paused`/`hidden`) — reopened on
  resume,
- when its tab is not visible (`activeTabProvider`) or a full-screen
  view covers it (`coveredProvider`),
so only what is on screen is decoded. Live tiles reconnect with backoff
2→30 s; a live stream that stops advancing for 12 s counts as dropped.
Grids use the sub stream; one camera uses the main stream (Wi-Fi /
mobile-data quality settings override). `maxStreams` (4/9/16) caps the
layout. Frames are dropped under load (`framedrop`), RTSP over TCP, low
latency profile, small buffers.

## Security
- Passwords: secure storage only; read just before a request or opening
  a player. RTSP URLs carry them in memory only; `RtspUrls.redact` for
  any display. Nothing is logged.
- HTTPS to an NVR: trust on first use. The first certificate's SHA-256 is
  saved with the device; afterwards only that certificate is accepted.
- Plain HTTP/RTSP is allowed (Android `usesCleartextTraffic`, iOS ATS
  exception) because LAN recorders rarely have valid HTTPS. The add form
  offers HTTPS; this is listed in KNOWN_LIMITATIONS.
- No UPnP, no port forwarding, no proxying, no recording on the phone.
  Snapshots are saved only when the user taps the button (app documents
  folder).

## Not in this phase
Discovery on the phone, desktop pairing / sync (needs the desktop network
API with single-use QR tokens), manufacturer P2P, gateway/relay, PTZ,
export, events and push, synchronized multi-camera playback, playback
speed. The UI says so where a user would look for them (PTZ button,
playback speed note).
