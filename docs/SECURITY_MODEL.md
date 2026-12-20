# Security model — current state

- **Operator accounts**: local, bcrypt, roles → permission sets; every API
  method has a required permission (`internal/webui/session_windows.go`);
  sensitive actions are audited (`audit` table).
- **Device secrets**: Windows Credential Manager; SQLite stores only the
  reference. Never written to logs, diagnostics, inventory reports or the
  UI. RTSP URLs with credentials are only passed to the player; logs use
  the redacted form.
- **TLS to NVRs**: optional HTTPS with certificate pinning on first use;
  a changed certificate blocks the connection (and the SCM profile) until
  re-trusted.
- **Network exposure**: the app opens no listening port. Discovery only
  sends queries. No UPnP.
- **SCM**: wrong credentials are not retried automatically or across
  routes; relayed methods need explicit permission; an encryption
  requirement can refuse plain HTTP over the internet.
- **Not yet**: network API tokens, organisation isolation, camera-level
  permissions, mobile pairing, gateway allowlists — designed with their
  phases.
