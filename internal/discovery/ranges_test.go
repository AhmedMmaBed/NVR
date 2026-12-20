package discovery

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestParseRanges(t *testing.T) {
	ips, err := ParseRanges("192.168.20.0/30\n10.0.5.250-252 # comment\n10.0.5.251, 172.16.0.10;10.1.1.254-10.1.2.1\n\n# only a comment")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, ip := range ips {
		got = append(got, ip.String())
	}
	want := "192.168.20.1 192.168.20.2 10.0.5.250 10.0.5.251 10.0.5.252 172.16.0.10 10.1.1.254 10.1.1.255 10.1.2.0 10.1.2.1"
	if strings.Join(got, " ") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, " "), want)
	}
	if ips, _ := ParseRanges("10.0.0.0/24"); len(ips) != 254 {
		t.Fatalf("/24 = %d hosts", len(ips))
	}
	for _, bad := range []string{"10.0.0.0/16", "10.0.0.0/19", "abc", "10.0.0.9-10.0.0.1", "10.0.0.1-x", "::1", "10.0.0.0/20,10.0.16.0/20,10.0.32.0/24"} {
		if _, err := ParseRanges(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
	if ips, err := ParseRanges("10.0.0.0/20"); err != nil || len(ips) != 4094 {
		t.Fatalf("/20: %d %v", len(ips), err)
	}
}

func TestIsHikServer(t *testing.T) {
	for s, want := range map[string]bool{"App-webs/": true, "DNVRS-Webs": true, "Hikvision-Webs": true, "GoAhead-Webs": false, "nginx": false, "": false} {
		if isHikServer(s) != want {
			t.Errorf("%q", s)
		}
	}
}

// fake devices on loopback addresses: 127.0.0.5 = Hikvision NVR (SDK port
// 8000 + RTSP, answers unicast SADP), 127.0.0.6 = PC with only a web port.
func TestScanHostsLoopback(t *testing.T) {
	listen := func(addr string) net.Listener {
		l, err := net.Listen("tcp4", addr)
		if err != nil {
			t.Skip("cannot listen on", addr, err)
		}
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				c.Close()
			}
		}()
		return l
	}
	for _, a := range []string{"127.0.0.5:8000", "127.0.0.5:554", "127.0.0.6:443"} {
		defer listen(a).Close()
	}
	u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.5"), Port: sadpPort})
	if err != nil {
		t.Skip("cannot listen udp:", err)
	}
	defer u.Close()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := u.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if strings.Contains(string(buf[:n]), "<Probe>") {
				_, _ = u.WriteToUDP([]byte(strings.Replace(sadpReply, "192.168.1.64", "127.0.0.5", 1)), from)
			}
		}
	}()
	ips, _ := ParseRanges("127.0.0.4-7")
	ds := ScanHosts(context.Background(), ips, 300*time.Millisecond)
	if len(ds) != 1 {
		t.Fatalf("want only the NVR, got %+v", ds)
	}
	d := ds[0]
	if d.IP != "127.0.0.5" || d.Model != "DS-7616NI-K2" || d.Kind != KindNVR || d.Vendor != "Hikvision" ||
		!has(d.OpenPorts, 8000) || !has(d.OpenPorts, 554) || strings.Join(d.Sources, ",") != "SADP,TCP" {
		t.Fatalf("%+v", d)
	}
}
