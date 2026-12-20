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

## Not done yet (next steps of phase 1)

- Live, playback, export, sync and health still use the device row
  directly; they must call `Manager.Do` with the profile's endpoint.
- Policy storage (global + device) and the desktop "Connections" UI.
- Persisting `Health` results to the profile row (`Repo.RecordResult`).
- Playback failover that keeps camera + timestamp.
