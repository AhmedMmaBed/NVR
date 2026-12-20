# Manufacturer integration — access and licence requirements

No manufacturer SDK, OpenAPI credential or developer agreement is
available to this project yet. Nothing here has been verified against the
vendors' current terms; every item must be confirmed with the vendor
before implementation. No endpoints, package names or keys are invented
in the code.

## Hikvision (phase 3a)
| Channel | What is needed | Status |
|---|---|---|
| ISAPI over IP | Device account; integration over the documented HTTP API | In use (LAN/IP/VPN) |
| Hik-Partner Pro OpenAPI / Hik-Connect OpenAPI | Developer/partner registration and approval, app key/secret held on a server (never in the mobile app) | ⛔ owner to apply |
| HPNetSDK / native SDKs (Windows, Android, iOS) | SDK download under Hikvision's licence; check redistribution and regional availability | ⛔ owner to obtain |
| Trademark | Integration allowed; using the name/logo in the product name or marketing is not | Respected ("Onz") |

## Dahua (phase 3b)
| Channel | What is needed | Status |
|---|---|---|
| DoLynk developer platform / official cloud | Developer registration and approval | ⛔ owner to apply |
| Official NetSDK | SDK licence, redistribution terms | ⛔ |
| ONVIF | Standard; no agreement | ⬜ planned as ONVIF adapter |

## Others (phase 3c)
Uniview, Tiandy, Hanwha Vision, Axis, Reolink, Vivotek, Bosch: start with
ONVIF / documented HTTP APIs; vendor clouds only with an official
programme.

## Rules applied in code
- No reverse-engineered protocols, no bypassing limits or subscriptions.
- A QR code is treated as an identifier, never as authentication.
- Manufacturer P2P transport stays `pending` until an official
  integration is configured.
