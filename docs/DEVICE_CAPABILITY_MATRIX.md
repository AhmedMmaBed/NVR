# Device capability matrix

Statuses: ✅ supported (verified on a device) · 🟦 implemented, not yet
verified on real hardware · ❌ unsupported · ⬜ not implemented ·
🔒 needs licence/approval.

Nothing below is "verified": the connectors have only been tested against
recorded device answers and fakes. Real-hardware status comes from
FIELD_TEST.md runs.

## By vendor (device adapter)

| Capability | Hikvision (ISAPI/RTSP) | Dahua | ONVIF | Generic RTSP |
|---|---|---|---|---|
| Device info / channels | 🟦 | ⬜ | ⬜ | ⬜ |
| Live main / sub stream | 🟦 | ⬜ | ⬜ | ⬜ |
| Playback / recording search | 🟦 | ⬜ | ⬜ | ❌ (no search in RTSP) |
| Playback speed | ⬜ | ⬜ | ⬜ | ❌ |
| Reverse playback | ❌ (not over RTSP+mpv) | ⬜ | ⬜ | ❌ |
| Synchronised playback | 🟦 app-side (shared clock, up to 8) | ⬜ | ⬜ | ❌ |
| Video export | 🟦 (remux, no transcode) | ⬜ | ⬜ | ⬜ |
| Snapshot | 🟦 (from the player) | ⬜ | ⬜ | ⬜ |
| PTZ | ⬜ | ⬜ | ⬜ | ❌ |
| Audio playback | 🟦 | ⬜ | ⬜ | ⬜ |
| Two-way audio | ⬜ | ⬜ | ⬜ | ❌ |
| Events / motion | 🟦 (alertStream) | ⬜ | ⬜ | ❌ |
| Device / disk health | 🟦 | ⬜ | ⬜ | ❌ |
| Remote configuration | 🟦 partial (rename, schedule, manual record) | ⬜ | ⬜ | ❌ |
| Firmware update | ⬜ (deliberately not planned) | ⬜ | ⬜ | ❌ |

## By connection method

| Operation | LAN / VPN / IP / Domain | Manufacturer P2P | Onz Gateway | Onz P2P / Relay |
|---|---|---|---|---|
| Everything the adapter supports | same as adapter | 🔒 pending | ⬜ | ⬜ |

The SCM refuses an operation on a profile that marks it unsupported, so
the UI can route playback over LAN while live uses another method.
