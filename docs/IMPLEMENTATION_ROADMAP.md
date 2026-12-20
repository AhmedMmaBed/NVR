# Implementation roadmap — Onz ecosystem

Status: ⬜ not started · 🟨 in progress · ✅ done (how verified) · ⛔ blocked (by what).
Rule: every phase keeps the Windows build green and existing features
working; database migrations only add.

## Phase 0 — Audit and planning ✅
- ✅ Architecture audit: SYSTEM_ARCHITECTURE.md
- ✅ Reusable modules and gaps identified (same file)
- ✅ Capability matrix: DEVICE_CAPABILITY_MATRIX.md
- ✅ Manufacturer access requirements: MANUFACTURER_LICENSE_REQUIREMENTS.md
- ✅ Known limitations: KNOWN_LIMITATIONS.md

## Phase 1 — Desktop Smart Connection Manager 🟨
- ✅ Transport/profile/policy model, selection, failover, health
  (`internal/scm`, unit tests, simulated)
- ✅ `connection_profiles` table (migration v7) + automatic profile for
  every existing device, kept in step with device edits (tests)
- ✅ Live/playback/export/sync/health/events go through the connection
  manager (`catalog.Connector`; tests with a fake probe)
- ✅ Policy storage (global + per device) and connection modes (tests)
- ✅ Desktop "Connections" dialog and global policy (checked in a browser
  with mock data; not yet on Windows)
- ⬜ Connection history and background health probing
- ✅ Capability model: 19 capabilities × 6 statuses per device, resolved
  from the adapter, device verification, the connections the policy
  allows and the operator's role (`scm.Capabilities`, tests); shown in the
  Connections dialog. Device-level verification is not recorded yet, so
  implemented features show "unverified".
- ✅ Playback failover re-resolves the route and keeps camera + timestamp
  (code path; needs a real NVR to verify)
- ⬜ Regression on real NVRs (needs site access)

## Phase 2 — Flutter mobile MVP 🟨
Decision: the first mobile release is a standalone **local-mode** client
that talks to NVRs directly (same ISAPI/RTSP rules as the desktop), so it
needs no desktop network API and no Onz cloud. See MOBILE_ARCHITECTURE.md.
- ✅ Flutter app in `mobile/` (Riverpod, GoRouter, secure storage,
  Arabic/English with RTL, Onz theme with bundled Inter + IBM Plex Sans Arabic)
- ✅ Dart ISAPI client ported from the Go connector: digest auth,
  deviceInfo, cameras with the device's stream mapping, device time offset,
  paged recording search (with the recordType fallback); HTTPS with
  trust-on-first-use certificate pinning
- ✅ Devices: add/edit by IP, domain or VPN address (tested before
  saving), virtualized camera list with search, favourites, cached list
  when the NVR is unreachable
- ✅ Live 1/4/9/16 (capped by setting) with media_kit (libmpv): sub stream
  in grids, main stream full screen, pinch zoom, sound, snapshot, status
  overlay (resolution, connection type, reconnecting), backoff reconnect,
  players released in background / hidden tabs / under full screen
- ✅ Playback: day picker, ISAPI search, 24 h timeline, seek, ±30 s,
  pause; recordings stay on the NVR
- ✅ Settings: language, Wi-Fi / mobile-data quality, max streams,
  hardware decoding, privacy, about
- ✅ Tests: 21 (digest RFC vector, fake NVR with real digest, parsing,
  time conversion, storage, paging, widget smoke test in Arabic RTL)
- ✅ CI: `.github/workflows/mobile.yml` builds a debug APK and attaches it
  to a `mobile-v0.1.N` pre-release
- ⬜ Real-phone + real-NVR validation (H.265 decode, 16 tiles, battery)
- ⬜ Network discovery on the phone (SADP/ONVIF multicast; needs the
  Android multicast lock and the iOS multicast entitlement)
- ⬜ Desktop↔mobile QR pairing and shared views: need the desktop network
  API (short-lived single-use token), still to build
- ⬜ Multi-camera synchronized playback, export, PTZ, events/push
- ⬜ Release APK/AAB: needs a signing key in repository secrets (owner)
- ⛔ iOS build: requires macOS + Xcode + Apple developer account (owner)

## Phase 3 — Manufacturer P2P ⛔
Blocked by official developer access (Hik-Partner Pro / Hik-Connect
OpenAPI, HPNetSDK; Dahua DoLynk). Until then: adapter interface, mock,
capability structure, configuration UI marked "pending".

## Phase 4 — Onz Gateway ⬜
Integrated (Windows service) and standalone (Windows/Linux/Docker/ARM64)
Go service, outbound-only, allowlisted devices and operations, on-demand
streams, no recording, signed updates.

## Phase 5 — Onz P2P and relay ⬜
Pion WebRTC + ICE/STUN, coturn TURN as last resort, signalling and auth
servers, short-lived credentials, quotas. H.265 over WebRTC is not
universally supported: forward when the client supports it, otherwise
controlled transcoding on capable hardware only.

## Phase 6 — Enterprise hardening ⬜
Organisations/branches, multi-tenant isolation, camera-level permissions,
security audit, performance report on real hardware, distribution.

## Required documents
Done: SYSTEM_ARCHITECTURE, SMART_CONNECTION_MANAGER, CONNECTION_FLOW,
DEVICE_CAPABILITY_MATRIX, MANUFACTURER_LICENSE_REQUIREMENTS,
DATABASE_MIGRATIONS, KNOWN_LIMITATIONS, IMPLEMENTATION_ROADMAP,
SECURITY_MODEL, MOBILE_ARCHITECTURE, MOBILE_BUILD_GUIDE.
Written with their phase: MANUFACTURER_SDK_INTEGRATION (3),
GATEWAY_DEPLOYMENT (4),
P2P_INFRASTRUCTURE (5), PERFORMANCE_TEST_REPORT (needs real hardware).
