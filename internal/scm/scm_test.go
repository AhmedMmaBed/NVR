package scm

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/ammarnabileg/nvr/internal/provider"
	"github.com/ammarnabileg/nvr/internal/store"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func testHealth(c *clock) *Health {
	h := NewHealth(DefaultTuning())
	h.now, h.rnd = c.now, func() float64 { return 0.5 } // no jitter
	return h
}

func prof(id string, t Type) Profile {
	return Profile{ID: id, DeviceID: "d1", Type: t, Host: "10.0.0.1", Enabled: true}
}

var errOffline = provider.Errorf(provider.KindOffline, nil, "no route")
var errAuth = provider.Errorf(provider.KindAuth, nil, "401")

func ids(ps []Profile) (s []string) {
	for _, p := range ps {
		s = append(s, p.ID)
	}
	return
}

func TestDefaultOrderLANFirstRelayNeverWithoutPermission(t *testing.T) {
	ps := []Profile{prof("relay", OnzRelay), prof("ddns", DomainDDNS), prof("vpn", VPN), prof("lan", LocalLAN), prof("p2p", ManufacturerP2P)}
	plan := Select(ps, DefaultPolicy(), OpLive, nil)
	if got := ids(plan.Try); len(got) != 3 || got[0] != "lan" || got[1] != "vpn" || got[2] != "ddns" {
		t.Fatalf("order = %v", got)
	}
	for _, d := range plan.Decisions {
		if d.Profile.ID == "p2p" && d.Rejected != "not available in this version" {
			t.Fatalf("pending P2P must be reported unavailable, got %q", d.Rejected)
		}
	}
}

func TestLatencyDoesNotBeatPolicy(t *testing.T) {
	c := &clock{time.Unix(1e9, 0)}
	h := testHealth(c)
	lan, ddns := prof("lan", LocalLAN), prof("ddns", DomainDDNS)
	h.Success("lan", 300*time.Millisecond)
	h.Success("ddns", 5*time.Millisecond)
	if got := ids(Select([]Profile{ddns, lan}, DefaultPolicy(), OpLive, h).Try); got[0] != "lan" {
		t.Fatalf("faster remote route won over LAN: %v", got)
	}
	// same type: latency breaks the tie
	a, b := prof("a", DomainDDNS), prof("b", DomainDDNS)
	h.Success("a", 90*time.Millisecond)
	h.Success("b", 20*time.Millisecond)
	if got := ids(Select([]Profile{a, b}, DefaultPolicy(), OpLive, h).Try); got[0] != "b" {
		t.Fatalf("tie not broken by latency: %v", got)
	}
}

func TestModesAndSecurity(t *testing.T) {
	lan, vpn, ip := prof("lan", LocalLAN), prof("vpn", VPN), prof("ip", DirectIP)
	all := []Profile{lan, vpn, ip}
	cases := []struct {
		pol  Policy
		want []string
	}{
		{Policy{Mode: ModeLocalOnly}, []string{"lan"}},
		{Policy{Mode: ModeRemoteOnly}, []string{"vpn", "ip"}},
		{Policy{Mode: ModeVPNOnly}, []string{"vpn"}},
		{Policy{Mode: ModeManual, Pinned: "ip"}, []string{"ip"}},
		{Policy{Mode: ModePreferred, Pinned: "ip"}, []string{"ip", "lan", "vpn"}},
		{Policy{Mode: ModeAuto, RequireEncryption: true}, []string{"lan", "vpn"}}, // plain HTTP over internet refused
		{Policy{Mode: ModeAuto, Order: []Type{DirectIP, LocalLAN, VPN}}, []string{"ip", "lan", "vpn"}},
	}
	for _, c := range cases {
		got := ids(Select(all, c.pol, OpLive, nil).Try)
		if len(got) != len(c.want) {
			t.Fatalf("%+v: got %v want %v", c.pol, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%+v: got %v want %v", c.pol, got, c.want)
			}
		}
	}
	https := ip
	https.HTTPS = true
	if got := Select([]Profile{https}, Policy{RequireEncryption: true}, OpLive, nil).Try; len(got) != 1 {
		t.Fatal("HTTPS over the internet must satisfy the encryption requirement")
	}
}

func TestOperationAndLicenceRestrictions(t *testing.T) {
	p := prof("x", DirectIP)
	p.Unsupported = []Op{OpPlayback}
	p.Entitlement = "remote"
	pol := Policy{Entitlements: map[string]bool{"remote": true}}
	if len(Select([]Profile{p}, pol, OpLive, nil).Try) != 1 {
		t.Fatal("live should be allowed")
	}
	if len(Select([]Profile{p}, pol, OpPlayback, nil).Try) != 0 {
		t.Fatal("playback must be refused on a profile that cannot play back")
	}
	if len(Select([]Profile{p}, DefaultPolicy(), OpLive, nil).Try) != 0 {
		t.Fatal("unlicensed profile must be refused")
	}
}

func TestBackoffCircuitAndRecovery(t *testing.T) {
	c := &clock{time.Unix(1e9, 0)}
	h := testHealth(c)
	h.Failure("a", errOffline)
	if ok, _ := h.usable("a"); ok {
		t.Fatal("must back off after a failure")
	}
	c.add(2 * time.Second)
	if ok, _ := h.usable("a"); !ok {
		t.Fatal("retry after base backoff")
	}
	h.Failure("a", errOffline) // 2nd: 4s
	if s := h.Snapshot("a"); s.RetryAt.Sub(c.t) != 4*time.Second {
		t.Fatalf("exponential backoff: %v", s.RetryAt.Sub(c.t))
	}
	c.add(4 * time.Second)
	h.Failure("a", errOffline) // 3rd trips the circuit
	c.add(10 * time.Second)
	if ok, why := h.usable("a"); ok || why != "circuit open after repeated failures" {
		t.Fatalf("circuit should be open: %v %q", ok, why)
	}
	c.add(60 * time.Second)
	if ok, _ := h.usable("a"); !ok {
		t.Fatal("half-open after OpenFor")
	}
	h.Success("a", time.Millisecond)
	if s := h.Snapshot("a"); s.Consecutive != 0 || !s.OpenUntil.IsZero() {
		t.Fatal("success must close the circuit")
	}
}

func TestInvalidCredentialsAreNotRetried(t *testing.T) {
	c := &clock{time.Unix(1e9, 0)}
	h := testHealth(c)
	h.Failure("a", errAuth)
	c.add(24 * time.Hour)
	if ok, _ := h.usable("a"); ok {
		t.Fatal("wrong password must not be retried automatically")
	}
	h.ResetAuth("a")
	if ok, _ := h.usable("a"); !ok {
		t.Fatal("new password unblocks")
	}
}

func TestDoFallsBackAndStopsOnAuth(t *testing.T) {
	m := NewManager()
	ps := []Profile{prof("lan", LocalLAN), prof("vpn", VPN), prof("ddns", DomainDDNS)}
	var tried []string
	got, tries, err := m.Do(context.Background(), ps, DefaultPolicy(), OpLive, func(_ context.Context, p Profile) error {
		tried = append(tried, p.ID)
		if p.ID == "lan" {
			return errOffline
		}
		return nil
	})
	if err != nil || got.ID != "vpn" || len(tries) != 2 || tries[0].Class != FailUnreachable {
		t.Fatalf("fallback: got %v tries %+v err %v", got.ID, tries, err)
	}
	if m.Active("d1", OpLive) != "vpn" {
		t.Fatal("last-known-working cache")
	}
	// next request skips the failed LAN while it backs off
	tried = nil
	m.Do(context.Background(), ps, DefaultPolicy(), OpLive, func(_ context.Context, p Profile) error { tried = append(tried, p.ID); return nil })
	if tried[0] != "vpn" {
		t.Fatalf("failed profile retried during backoff: %v", tried)
	}

	m2 := NewManager()
	tried = nil
	_, _, err = m2.Do(context.Background(), ps, DefaultPolicy(), OpLive, func(_ context.Context, p Profile) error {
		tried = append(tried, p.ID)
		return errAuth
	})
	if len(tried) != 1 || provider.KindOf(err) != provider.KindAuth {
		t.Fatalf("auth failure must not be sprayed over every route: %v", tried)
	}

	_, _, err = NewManager().Do(context.Background(), []Profile{prof("r", OnzRelay)}, DefaultPolicy(), OpLive, nil)
	if !errors.Is(err, ErrNoRoute) {
		t.Fatalf("want ErrNoRoute, got %v", err)
	}
}

func TestShouldSwitchKeepsHealthySession(t *testing.T) {
	c := &clock{time.Unix(1e9, 0)}
	h := testHealth(c)
	lan, vpn := prof("lan", LocalLAN), prof("vpn", VPN)
	h.Success("vpn", time.Millisecond)
	plan := Select([]Profile{lan, vpn}, DefaultPolicy(), OpLive, h)
	h.Success("lan", time.Millisecond) // LAN just came back
	if _, sw := ShouldSwitch(vpn, true, plan, h); sw {
		t.Fatal("must not move a healthy session to a link that just recovered")
	}
	c.add(3 * time.Minute)
	if p, sw := ShouldSwitch(vpn, true, plan, h); !sw || p.ID != "lan" {
		t.Fatal("move back once the preferred link has been stable")
	}
	if p, sw := ShouldSwitch(vpn, false, plan, h); !sw || p.ID != "lan" {
		t.Fatal("broken session moves immediately")
	}
}

func TestTCPProbe(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	p := prof("x", LocalLAN)
	p.Host, p.HTTPPort = "127.0.0.1", l.Addr().(*net.TCPAddr).Port
	m := NewManager()
	if _, err := m.Test(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	p.HTTPPort = 1
	if _, err := m.Test(context.Background(), p); err == nil {
		t.Fatal("closed port must fail")
	}
}

func TestRepoMigrationAndBackfill(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, d := range [][3]string{{"a", "192.168.1.10", "0"}, {"b", "nvr.example.com", "1"}, {"c", "41.33.1.2", "0"}} {
		if _, err := db.Exec(`INSERT INTO devices(id,name,vendor,host,http_port,rtsp_port,https,username,secret_ref) VALUES(?,?,?,?,80,554,?,'admin','ref')`,
			d[0], d[0], "hikvision", d[1], d[2]); err != nil {
			t.Fatal(err)
		}
	}
	r := Repo{db}
	n, err := r.EnsureDefaults()
	if err != nil || n != 3 {
		t.Fatalf("backfill %d %v", n, err)
	}
	if n, _ := r.EnsureDefaults(); n != 0 {
		t.Fatal("backfill must be idempotent")
	}
	want := map[string]Type{"a": LocalLAN, "b": DomainDDNS, "c": DirectIP}
	for id, ty := range want {
		ps, err := r.Profiles(id)
		if err != nil || len(ps) != 1 || ps[0].Type != ty || ps[0].Vendor != "hikvision" || !ps[0].Enabled {
			t.Fatalf("%s: %+v %v", id, ps, err)
		}
	}
	ps, _ := r.Profiles("b")
	if !ps[0].HTTPS || ps[0].HTTPPort != 80 {
		t.Fatal("backfill must keep the device's ports and HTTPS")
	}
	p := Profile{DeviceID: "a", Type: VPN, Host: "10.8.0.5", Enabled: true, Priority: 2, Unsupported: []Op{OpExport}, Timeout: 3 * time.Second}
	if err := r.Save(&p); err != nil {
		t.Fatal(err)
	}
	r.RecordResult(p.ID, true, 42*time.Millisecond, "")
	ps, _ = r.Profiles("a")
	if len(ps) != 2 || ps[1].Type != VPN || ps[1].Unsupported[0] != OpExport || ps[1].Timeout != 3*time.Second || ps[1].AvgLatency != 42*time.Millisecond || ps[1].LastOK.IsZero() {
		t.Fatalf("round trip: %+v", ps)
	}
	db.Exec(`UPDATE devices SET host='nvr.branch.net', https=1 WHERE id='a'`)
	if err := r.SyncDevice("a"); err != nil {
		t.Fatal(err)
	}
	ps, _ = r.Profiles("a")
	if ps[0].Host != "nvr.branch.net" || ps[0].Type != DomainDDNS || !ps[0].HTTPS || ps[1].Host != "10.8.0.5" {
		t.Fatalf("own-address profile must follow the device, operator profile must not: %+v", ps)
	}
	db.Exec(`DELETE FROM devices WHERE id='a'`)
	if ps, _ := r.Profiles("a"); len(ps) != 0 {
		t.Fatal("profiles must go with their device")
	}
}

func TestCapabilities(t *testing.T) {
	lan := prof("lan", LocalLAN)
	cloud := prof("cloud", DirectIP)
	cloud.Unsupported = []Op{OpPlayback, OpSearch}
	in := CapInput{Vendor: "hikvision", Profiles: []Profile{cloud}, Policy: DefaultPolicy(),
		Verified: map[Capability]bool{CapLiveView: true}}
	c := Capabilities(in)
	if c[CapLiveView] != CapSupported || c[CapMainStream] != CapUnverified {
		t.Fatalf("verification: %v %v", c[CapLiveView], c[CapMainStream])
	}
	if c[CapPlayback] != CapRestricted {
		t.Fatalf("playback impossible over the only route must be restricted, got %v", c[CapPlayback])
	}
	if c[CapPTZ] != CapUnsupported || c[CapReverse] != CapUnsupported {
		t.Fatal("unimplemented features must never look available")
	}
	in.Profiles = []Profile{cloud, lan}
	if Capabilities(in)[CapPlayback] != CapUnverified {
		t.Fatal("playback possible over LAN")
	}
	lic := prof("lic", DirectIP)
	lic.Entitlement = "pro"
	in.Profiles = []Profile{lic}
	if Capabilities(in)[CapLiveView] != CapRequiresLicense {
		t.Fatal("licence-only route")
	}
	in.Profiles = []Profile{lan}
	in.Allowed = func(o Op) bool { return o == OpLive }
	if c := Capabilities(in); c[CapPlayback] != CapRequiresPermission || c[CapLiveView] != CapSupported {
		t.Fatalf("permission: %v", c)
	}
	if Capabilities(CapInput{Vendor: "unknown"})[CapLiveView] != CapUnsupported {
		t.Fatal("unknown vendor supports nothing")
	}
}
