# Connection flow

Current (phase 1, IP transports):

1. User opens live/playback/export → operation `Op`.
2. Load the device's profiles (`scm.Repo.Profiles`) and effective policy.
3. `scm.Select` → ordered plan + rejected profiles with reasons.
4. `Manager.Do` tries the first profile within its timeout through the
   device adapter (Hikvision connector with the profile's host/ports).
5. Success → record latency, remember as last-known-working.
   Network failure → backoff/circuit, try the next profile.
   Credentials/certificate/permission failure → stop, show the reason.
6. While a session runs, health is monitored; `ShouldSwitch` decides
   whether to move (only when broken, or back to a preferred link that has
   been stable for 2 minutes).

Steps 4–6 are not wired into the live/playback managers yet (see
SMART_CONNECTION_MANAGER.md, "Not done yet").

Planned (phase 4–5): gateway lookup → signalling → ICE (direct) →
TURN relay only if allowed → stream request → health → teardown. See
IMPLEMENTATION_ROADMAP.md.
