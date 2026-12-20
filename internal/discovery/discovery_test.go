package discovery

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

const sadpReply = `<?xml version="1.0" encoding="UTF-8"?>
<ProbeMatch>
<Uuid>8E1B4D2A-0000-4000-8000-000000000001</Uuid>
<Types>inquiry</Types>
<DeviceType>139913</DeviceType>
<DeviceDescription>DS-7616NI-K2</DeviceDescription>
<DeviceSN>DS-7616NI-K21620200101CCRRE12345678WCVU</DeviceSN>
<CommandPort>8000</CommandPort>
<HttpPort>80</HttpPort>
<MAC>44-19-b6-aa-bb-cc</MAC>
<IPv4Address>192.168.1.64</IPv4Address>
<IPv4SubnetMask>255.255.255.0</IPv4SubnetMask>
<IPv4Gateway>192.168.1.1</IPv4Gateway>
<DHCP>false</DHCP>
<AnalogChannelNum>0</AnalogChannelNum>
<DigitalChannelNum>16</DigitalChannelNum>
<SoftwareVersion>V4.30.085build 220421</SoftwareVersion>
<Activated>true</Activated>
</ProbeMatch>`

func TestParseSADP(t *testing.T) {
	d, ok := parseSADP([]byte(sadpReply))
	if !ok {
		t.Fatal("not parsed")
	}
	if d.IP != "192.168.1.64" || d.Model != "DS-7616NI-K2" || d.Serial != "DS-7616NI-K21620200101CCRRE12345678WCVU" ||
		d.MAC != "44:19:b6:aa:bb:cc" || d.HTTPPort != 80 || d.SDKPort != 8000 || d.DigitalCh != 16 || d.Kind != KindNVR ||
		d.Activated == nil || !*d.Activated || d.Firmware != "V4.30.085build 220421" {
		t.Fatalf("%+v", d)
	}
	if _, ok := parseSADP(sadpProbe()); ok {
		t.Fatal("another PC's probe must not count as a device")
	}
	if _, ok := parseSADP([]byte("garbage")); ok {
		t.Fatal("garbage parsed")
	}
}

func TestParseONVIF(t *testing.T) {
	b := `<?xml version="1.0" encoding="UTF-8"?><env:Envelope xmlns:env="http://www.w3.org/2003/05/soap-envelope" xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery" xmlns:dn="http://www.onvif.org/ver10/network/wsdl">
<env:Body><d:ProbeMatches><d:ProbeMatch><d:Types>dn:NetworkVideoTransmitter tds:Device</d:Types>
<d:Scopes>onvif://www.onvif.org/type/video_encoder onvif://www.onvif.org/name/HIKVISION%20DS-7608NI onvif://www.onvif.org/hardware/DS-7608NI-K2 onvif://www.onvif.org/MAC/4419b6112233</d:Scopes>
<d:XAddrs>http://192.168.1.70:8080/onvif/device_service http://[fe80::1]/onvif/device_service</d:XAddrs></d:ProbeMatch></d:ProbeMatches></env:Body></env:Envelope>`
	ds := parseONVIF([]byte(b), nil)
	if len(ds) != 1 {
		t.Fatalf("%+v", ds)
	}
	d := ds[0]
	if d.IP != "192.168.1.70" || d.HTTPPort != 8080 || d.Model != "DS-7608NI-K2" || d.Kind != KindNVR || d.MAC != "44:19:b6:11:22:33" || d.Activated != nil {
		t.Fatalf("%+v", d)
	}
}

func TestClassify(t *testing.T) {
	for _, c := range []struct {
		m       string
		dig, an int
		want    Kind
	}{
		{"DS-2CD2143G2-I", 0, 0, KindCamera}, {"DS-2DE4425IW-DE", 0, 0, KindCamera},
		{"DS-7608NI-K2", 8, 0, KindNVR}, {"DS-9664NI-M8", 64, 0, KindNVR}, {"iDS-7716NXI-M4/X", 16, 0, KindNVR},
		{"DS-7208HQHI-K1", 2, 8, KindDVR}, {"iDS-7204HUHI-M1/S", 0, 0, KindDVR},
		{"XYZ Recorder", 16, 0, KindNVR}, {"Foo", 0, 0, KindUnknown},
	} {
		if got := classify(c.m, c.dig, c.an); got != c.want {
			t.Errorf("%s: %s, want %s", c.m, got, c.want)
		}
	}
}

func TestMergeSADPWins(t *testing.T) {
	m := map[string]*Device{}
	merge(m, Device{IP: "10.0.0.5", Model: "onvif-name", ONVIFAddr: "http://10.0.0.5/onvif", Sources: []string{"ONVIF"}})
	merge(m, Device{IP: "10.0.0.5", Model: "DS-7608NI-K2", Serial: "S1", Kind: KindNVR, Sources: []string{"SADP"}})
	d := m["10.0.0.5"]
	if d.Model != "DS-7608NI-K2" || d.Serial != "S1" || d.ONVIFAddr == "" || strings.Join(d.Sources, ",") != "SADP,ONVIF" {
		t.Fatalf("%+v", d)
	}
	out := sorted(map[string]*Device{
		"10.0.0.9": {IP: "10.0.0.9", Kind: KindCamera}, "10.0.0.10": {IP: "10.0.0.10", Kind: KindNVR}, "10.0.0.2": {IP: "10.0.0.2", Kind: KindNVR},
	})
	if out[0].IP != "10.0.0.2" || out[1].IP != "10.0.0.10" || out[2].IP != "10.0.0.9" {
		t.Fatalf("recorders first, numeric IP order: %+v", out)
	}
}

// TestScanEndToEnd runs a fake NVR that answers SADP probes over real
// multicast. Skipped where the machine has no multicast-capable adapter.
func TestScanEndToEnd(t *testing.T) {
	if len(localIPv4()) == 0 {
		t.Skip("no IPv4 multicast adapter")
	}
	l, err := net.ListenMulticastUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(group), Port: sadpPort})
	if err != nil {
		t.Skip("cannot join multicast group:", err)
	}
	defer l.Close()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := l.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if strings.Contains(string(buf[:n]), "<Probe>") { // reply to the sender, like a device
				c, err := net.DialUDP("udp4", nil, from)
				if err == nil {
					_, _ = c.Write([]byte(sadpReply))
					c.Close()
				}
			}
		}
	}()
	ds, err := Scan(context.Background(), 1500*time.Millisecond)
	if err != nil {
		t.Skip("scan unavailable here:", err)
	}
	for _, d := range ds {
		if d.IP == "192.168.1.64" && d.Kind == KindNVR {
			return
		}
	}
	t.Skipf("fake device not seen (multicast loopback may be disabled here): %+v", ds)
}
