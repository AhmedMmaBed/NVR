# Smart Connection Manager (SCM)

Package: `internal/scm`. Tests: `internal/scm/scm_test.go` (simulated; no
real network except a loopback TCP probe).

## Model

- **Transport** (`Type`): how packets reach the device —
  `LOCAL_LAN, VPN, DIRECT_IP, DOMAIN_DDNS, MANUFACTURER_P2P, ONZ_GATEWAY,
  ONZ_P2P_DIRECT, ONZ_RELAY`.
- **Device adapter** (`internal/provider`): what is spoken once connected
  (Hikvision ISAPI/RTSP today). The two are independent.
- **Profile**: one way to reach one device (address, ports, HTTPS,
  serial/cloud reference, credential reference, priority, timeout,
  max sessions, operations it cannot do, licence entitlement, measured
  latency / last success / last failure). Table `connection_profiles`.
- **Policy**: mode, pinned profile, type order, encryption requirement,
  relay permission, entitlements. Merging global → organisation → branch →
  device is the caller's job (organisations/branches do not exist yet).

## Transport availability in this build

| Type | Status | Implementation |
|---|---|---|
| LOCAL_LAN | available | TCP to host:port via the existing connector |
| VPN | available | same, over a VPN the OS already provides (WireGuard/OpenVPN/IPsec client) |
| DIRECT_IP | available | same, to a public IP |
| DOMAIN_DDNS | available | same, to a DNS name |
| MANUFACTURER_P2P | pending | needs official SDK/OpenAPI access — see MANUFACTURER_LICENSE_REQUIREMENTS.md |
| ONZ_GATEWAY | pending | phase 4 |
| ONZ_P2P_DIRECT | pending | phase 5 |
| ONZ_RELAY | pending | phase 5 |

Pending types can be stored but are never selected; the plan reports
"not available in this version".

## Selection (`Select`)

1. Reject: unknown/disabled/pending; outside the mode (local only, remote
   only, VPN only, P2P only, manual); relayed without permission; plain
   HTTP over the internet when encryption is required; missing licence;
   operation marked unsupported; profile blocked by health (backoff,
   open circuit, wrong credentials, changed certificate).
2. Rank the rest: pinned profile (preferred mode) → explicit priority →
   type order (default LAN, VPN, IP, Domain, manufacturer P2P, gateway,
   Onz P2P, relay) → measured latency → most recent success.
   Latency only breaks ties: a faster method never overrides policy.
3. Every rejection is kept with its reason for the connection center.

## Failover (`Manager.Do`, `Health`)

- Timeout per profile (default 6 s).
- Network failures: exponential backoff 2 s → 2 min with ±20 % jitter;
  3 in a row open the circuit for 60 s; success closes it.
- Wrong credentials or changed TLS certificate: the profile is blocked
  until the operator changes the password / re-trusts (`ResetAuth`); the
  fallback loop stops too, so a wrong password is not sprayed over every
  route (NVRs lock accounts).
- Permission / unsupported: no backoff (a property of the request).
- Last-known-working profile per device and operation (`Active`).
- `ShouldSwitch`: a healthy session is never moved; it moves back to a
  preferred profile only after that profile has been healthy for 2 min
  (no flapping). A broken session moves at once.

## Backward compatibility

Migration v7 only adds a table. On start and on every device save, each
device gets an `origin='device'` profile copied from its row (same host,
ports, HTTPS), typed LAN / IP / domain from the address. That profile
follows later edits of the device; operator-added profiles are never
touched. Older builds ignore the table.

## Wiring in the desktop app (phase 1, step 2)

- `catalog.Service.Conn` (`internal/catalog/connect.go`) routes every
  `Config` / `ConfigFor(device, op)` call: live (`OpLive`), playback
  (`OpPlayback`), export (`OpExport`), and the operation-neutral calls of
  sync, health, events and management. One profile → used as is, no
  probe (identical to the old behaviour). Several → the first that
  answers a TCP probe in policy order; the choice is cached 10 s.
- When every profile is backing off, the best policy-allowed one is still
  handed to the connector so it reports the real error; when the policy
  allows none, the request fails with "no usable connection" and the
  reasons.
- A dropped live stream (tile "retrying") or playback stream reports the
  failure: the route backs off and the next attempt re-plans. Playback
  re-resolves the camera and reopens at the current cursor, so the camera
  and timestamp are kept.
- Saving a device (password/address) or re-trusting its certificate
  unblocks its profiles.
- Policies are stored in `settings` (`scm.policy` global,
  `scm.policy.device.<id>`), merged default ← global ← device.

## Capabilities

`scm.Capabilities` resolves each of the 19 capabilities of the
specification for a device: adapter (`AdapterCapabilities`; nothing is
"supported" until confirmed on the device) → verified on the device →
restricted if no connection allowed by the policy can carry its
operation, or "requires licence" if only an unlicensed one can → "requires
permission" if the operator's role may not. Shown as chips in the
Connections dialog.

## Desktop UI

- Devices → device → **Connections**: policy (mode, chosen method,
  encryption), methods in the order they will be tried with latency, last
  success, state or rejection reason, Test / Edit / Delete, add method.
  The device's own address is shown first and is edited with the device.
- Devices → **Connection policy**: global mode, encryption, relay
  permission.
- API: `scm.transports, scm.device, scm.overview, scm.save, scm.delete,
  scm.test, scm.policy` — all need the `devices` permission; saves,
  deletes and policy changes are audited.

## Not done yet

- Health is measured when a route is chosen and when a stream drops; there
  is no background probing of idle profiles yet.
- Live sessions are re-planned when they drop, not moved proactively
  (`ShouldSwitch` is ready but not driven by a monitor).
- Per-profile credentials (all profiles use the device's password).
- Recording which capabilities a device has actually confirmed (all
  implemented ones show "unverified" until then).
- Connection history (only last success/failure is kept).
- Verification on real NVRs over VPN / public IP / DDNS.
