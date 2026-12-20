# Known limitations

- Only Hikvision is integrated; Dahua/ONVIF/RTSP adapters do not exist yet.
- No real-hardware validation in this environment: performance targets
  (64 live, 8 playback, 1,500 cameras) are untested on real NVRs/PCs.
- SCM selects among IP-based methods only; manufacturer P2P, gateway,
  Onz P2P and relay are declared but pending. All alternative routes use
  the device's own password. Failover is verified only with simulated
  networks.
- The desktop API is in-process: no remote clients. The mobile app is a
  separate local-mode client (direct to NVRs) and does not sync with the
  desktop yet.
- Mobile: tested only with unit tests, a simulated NVR and a widget test;
  never run on a physical phone against a real NVR. Android APK is a debug
  build from CI; iOS is not built (needs macOS/Xcode, owner).
- Mobile: no network discovery, no PTZ, no export, no events/push, no
  synchronized multi-camera playback, no playback speed.
- Mobile: plain HTTP/RTSP to NVRs is allowed (Android cleartext, iOS ATS
  exception) because recorders on a LAN rarely have HTTPS; RTSP carries the
  password in the URL (in memory only, never logged).
- Reverse playback is not possible over RTSP with the current player.
- libmpv/FFmpeg licence and H.265 patents need legal review before sale
  (PRODUCT_PLAN.md).
