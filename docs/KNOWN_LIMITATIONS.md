# Known limitations

- Only Hikvision is integrated; Dahua/ONVIF/RTSP adapters do not exist yet.
- No real-hardware validation in this environment: performance targets
  (64 live, 8 playback, 1,500 cameras) are untested on real NVRs/PCs.
- SCM selects among IP-based methods only; manufacturer P2P, gateway,
  Onz P2P and relay are declared but pending. All alternative routes use
  the device's own password. Failover is verified only with simulated
  networks.
- The desktop API is in-process: no remote clients, no mobile app yet.
- No Flutter/Android toolchain here; iOS needs macOS/Xcode (owner).
- Reverse playback is not possible over RTSP with the current player.
- libmpv/FFmpeg licence and H.265 patents need legal review before sale
  (PRODUCT_PLAN.md).
