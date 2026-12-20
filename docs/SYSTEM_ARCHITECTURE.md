# System architecture — current state (audit)

Audit date: 2026-12-20. Product name in the build: **Onz View** (the
specification calls the ecosystem "Onz Live"; see "Open decisions").

## What exists today

One Windows desktop program, written in Go (1.26, pure Go, no cgo), built
by GitHub Actions on `windows-latest` and released as a zip
(`OnzView.exe`, `OnzView-debug.exe`, `nvrprobe.exe`, `libmpv-2.dll`).

```
┌─────────────── OnzView.exe (one process) ───────────────┐
│ WebView2 UI  internal/webui/index.html (embedded, ~300KB)│
│   │ window.__api(method,args) ⇄ JSON                     │
│ Go core                                                 │
│   webui      API dispatch, permissions (methodPerm),    │
│              audit, live/playback/export orchestration  │
│   auth       local accounts (bcrypt), roles, audit log  │
│   catalog    devices, cameras, groups, layouts (SQLite) │
│   scm        Smart Connection Manager (new, phase 1)    │
│   provider   vendor-neutral contracts + registry        │
│     hikvision  ISAPI over HTTP(S) + RTSP URLs, TLS pin  │
│     fake       test connector                           │
│   live / playback  tile & lane state machines (64 / 8)  │
│   health, events, inventory, discovery, backup, diag,   │
│   lowpower, credentials (Windows Credential Manager)    │
│ media        libmpv in child HWNDs (hardware decoding)  │
└─────────────────────────────────────────────────────────┘
           │ ISAPI (HTTP/HTTPS) · RTSP
           ▼
      Hikvision NVRs on the LAN / reachable by IP
```

| Area | Where | Notes |
|---|---|---|
| UI | `internal/webui/index.html` | Single file, vanilla JS, Arabic/English, RTL/LTR. Video is NOT in the DOM. |
| Bridge | `internal/webui/api_windows.go` | One `switch` on method names; every method has a permission in `session_windows.go`. |
| Video | `internal/media/mpv_windows.go` | libmpv renders into native child windows positioned from DOM rects. `hwdec` auto, low-power mode. |
| Database | `internal/store/store.go` | SQLite (modernc, pure Go), forward-only migrations, v7 adds connection profiles. |
| Secrets | `internal/credentials` | Windows Credential Manager; SQLite holds only references. |
| Device integration | `internal/provider` | `Provider` (device, live, playback) + optional interfaces checked by type assertion. Errors are classified (`ErrKind`). |
| Hikvision | `internal/provider/hikvision` | ISAPI: device info, channels, search, health, schedules, events, rename, manual record. RTSP for live/playback. |
| Auth | `internal/auth` | Local users, roles → permission sets, audit table. No network login. |
| Discovery | `internal/discovery` | SADP + ONVIF WS-Discovery multicast, unicast range scan for other VLANs. |
| Build/release | `.github/workflows/release.yml`, `build/windows` | Tests + build + release on every push to the two `claude/*` branches. |

## Reusable for the roadmap

- **provider contracts**: already the "device adapter" layer of the spec
  (Hikvision implemented; Dahua/ONVIF/RTSP slot in as new providers).
- **error classification** (`provider.ErrKind`) drives SCM failure classes.
- **discovery, inventory, health, catalog, auth, scm**: pure Go, no
  Windows dependency → candidates for the mobile core (gomobile) and the
  gateway.
- **Not reusable on mobile**: `media` (libmpv + HWND), `webui`, `ui`,
  `credentials/wincred` — all Windows-specific.

## Gaps against the specification

| Spec item | State |
|---|---|
| Multiple connection methods per device | Started: `internal/scm` + profiles table (phase 1). Not yet used by live/playback. |
| Vendors other than Hikvision | Missing (interface ready). |
| Capability model per op/connection | Partial: `provider.Capabilities` (tri-state, few items). |
| Organizations / branches | Missing: flat device list. |
| Network API / server mode | Missing: the API is in-process only. |
| Mobile app | Missing. No Flutter/Android SDK in the build environment. |
| Gateway, P2P, relay, cloud | Missing. |
| PTZ, two-way audio | Missing (audio playback of live exists). |

## Decisions taken (2026-12-20)

1. **Name**: the product stays **Onz View** (logo and releases already use
   it). "Onz" names the ecosystem: Onz View (desktop and mobile),
   Onz Gateway, Onz Relay. Trademark search still to do before sale.
2. **Arabic font**: IBM Plex Sans Arabic (clearer than Cairo at the 12–13px
   sizes of tables and trees), with Inter for Latin and numbers.
3. **Status colours**: three levels, each with an icon or word as well —
   green `#22C55E` online, orange `#F97316` warning, red `#EF4444`
   error/offline/motion. "High" shares the warning colour; amber
   `#F59E0B` is only for selection and primary actions.
