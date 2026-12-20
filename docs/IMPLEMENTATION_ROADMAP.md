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

## Phase 2 — Flutter mobile MVP ⬜ (⛔ partially)
Needs a network API first: the desktop API is in-process only.
- ⬜ Network API in Go (HTTPS, token auth, same permissions/audit) —
  the "central server + clients" step discussed earlier
- ⬜ Flutter app skeleton (Riverpod, GoRouter, secure storage, l10n, RTL)
- ⬜ Local mode: direct to NVRs on the LAN (ISAPI/RTSP from Dart/Go core)
- ⬜ Player: evaluate media_kit (libmpv) / platform players for RTSP
  H.264/H.265 on Android and iOS
- ⛔ Android build: no Flutter/Android SDK in this environment — CI job on
  GitHub Actions instead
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
SECURITY_MODEL.
Written with their phase: MANUFACTURER_SDK_INTEGRATION (3),
MOBILE_ARCHITECTURE and MOBILE_BUILD_GUIDE (2), GATEWAY_DEPLOYMENT (4),
P2P_INFRASTRUCTURE (5), PERFORMANCE_TEST_REPORT (needs real hardware).
