package catalog

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ammarnabileg/nvr/internal/credentials"
	"github.com/ammarnabileg/nvr/internal/provider"
	"github.com/ammarnabileg/nvr/internal/scm"
	"github.com/ammarnabileg/nvr/internal/store"
)

func TestConfigRoutesThroughConnectionManager(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db, credentials.NewMemory())
	d := Device{Name: "NVR", Host: "192.168.1.10", HTTPPort: 80, RTSPPort: 554, Username: "admin"}
	if err := s.SaveDevice(&d, "pw"); err != nil {
		t.Fatal(err)
	}
	s.Conn = s.NewConnector()
	probes := 0
	down := map[string]bool{}
	s.Conn.Mgr.Probe = func(_ context.Context, p scm.Profile) (time.Duration, error) {
		probes++
		if down[p.Host] {
			return 0, provider.Errorf(provider.KindOffline, nil, "down")
		}
		return time.Millisecond, nil
	}

	// one profile: the device's own address, no probing (unchanged behaviour)
	cfg, err := s.Config(d)
	if err != nil || cfg.Host != "192.168.1.10" || cfg.Password != "pw" || probes != 0 {
		t.Fatalf("single profile: %+v %v probes=%d", cfg, err, probes)
	}

	// add a VPN route; LAN down -> VPN, then cached
	vpn := scm.Profile{DeviceID: d.ID, Type: scm.VPN, Host: "10.8.0.10", HTTPPort: 8080, Enabled: true}
	if err := s.Conn.Repo.Save(&vpn); err != nil {
		t.Fatal(err)
	}
	s.Conn.Forget(d.ID)
	down["192.168.1.10"] = true
	cfg, err = s.ConfigFor(d, scm.OpLive)
	if err != nil || cfg.Host != "10.8.0.10" || cfg.HTTPPort != 8080 || cfg.RTSPPort != 554 {
		t.Fatalf("failover: %+v %v", cfg, err)
	}
	n := probes
	s.ConfigFor(d, scm.OpLive)
	if probes != n {
		t.Fatal("choice must be cached")
	}
	if ps, _ := s.Conn.Repo.Profiles(d.ID); ps[0].LastFailure == "" || ps[1].LastOK.IsZero() {
		t.Fatalf("results must be persisted: %+v", ps)
	}

	// the stream over VPN drops while LAN is back: re-plan at once instead
	// of reusing the cached VPN choice
	down["192.168.1.10"] = false
	s.Conn.Mgr.Health.ResetAuth(mustOrigin(t, s, d.ID)) // LAN's backoff over
	s.Conn.ReportFailure(d.ID, scm.OpLive, provider.Errorf(provider.KindOffline, nil, "stream lost"))
	cfg, _ = s.ConfigFor(d, scm.OpLive)
	if cfg.Host != "192.168.1.10" {
		t.Fatalf("after a dropped stream the route must be re-planned: %s", cfg.Host)
	}

	// local-only policy refuses the VPN route; with LAN backing off it
	// still hands LAN to the connector rather than refusing
	if err := s.Conn.Repo.SetDevicePolicy(d.ID, scm.PolicyConfig{Mode: scm.ModeLocalOnly}); err != nil {
		t.Fatal(err)
	}
	s.Conn.Forget(d.ID)
	cfg, err = s.ConfigFor(d, scm.OpLive)
	if err != nil || cfg.Host != "192.168.1.10" {
		t.Fatalf("local only: %+v %v", cfg, err)
	}

	// VPN only with the VPN profile disabled: no route, classified error
	vpn.Enabled = false
	s.Conn.Repo.Save(&vpn)
	s.Conn.Repo.SetDevicePolicy(d.ID, scm.PolicyConfig{Mode: scm.ModeVPNOnly})
	s.Conn.Forget(d.ID)
	_, err = s.ConfigFor(d, scm.OpLive)
	if !errors.Is(err, scm.ErrNoRoute) || provider.KindOf(err) != provider.KindNotSupported {
		t.Fatalf("want no route, got %v", err)
	}

	// deleting a pinned profile falls back to automatic
	vpn.Enabled = true
	s.Conn.Repo.Save(&vpn)
	s.Conn.Repo.SetDevicePolicy(d.ID, scm.PolicyConfig{Mode: scm.ModeManual, Pinned: vpn.ID})
	s.Conn.Repo.Delete(vpn.ID)
	if c, _ := s.Conn.Repo.DevicePolicyConfig(d.ID); c.Mode != "" || c.Pinned != "" {
		t.Fatalf("pinned policy must reset: %+v", c)
	}
}

func mustOrigin(t *testing.T, s *Service, dev string) string {
	for id := range s.Conn.Repo.Origins(dev) {
		return id
	}
	t.Fatal("no origin profile")
	return ""
}
