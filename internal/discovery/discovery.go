// Package discovery finds NVRs/DVRs (and cameras) on the local network so
// they can be added without typing addresses:
//
//   - SADP: Hikvision's own discovery (UDP multicast 239.255.255.250:37020).
//     Gives model, serial number, IP, MAC, ports, channel counts, activation.
//   - ONVIF WS-Discovery (UDP multicast 239.255.255.250:3702): catches devices
//     with SADP disabled and other brands. Gives IP and model from scopes.
//
// Only "inquiry"/"Probe" messages are sent: nothing is changed on any device,
// no password is sent or tried. Multicast does not cross routers, so only
// devices on the same network segment (VLAN) as this PC are found.
package discovery

import (
	"context"
	"crypto/rand"
	"encoding/xml"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Kind string

const (
	KindNVR     Kind = "nvr"
	KindDVR     Kind = "dvr" // analog/hybrid recorder (DVR, XVR)
	KindCamera  Kind = "camera"
	KindUnknown Kind = "unknown"
)

type Device struct {
	IP, MAC, Serial, Model string
	Firmware               string
	Kind                   Kind
	HTTPPort, SDKPort      int
	DigitalCh, AnalogCh    int
	Activated              *bool // nil = not reported (ONVIF only)
	DHCP                   bool
	Mask, Gateway          string
	Sources                []string // "SADP", "ONVIF", "TCP"
	ONVIFAddr              string
	Vendor                 string // "Hikvision" when the answer or web server says so
	OpenPorts              []int  // from the IP-range scan
}

// Recorder is true for NVRs and DVRs (what this app connects to).
func (d Device) Recorder() bool { return d.Kind == KindNVR || d.Kind == KindDVR }

const (
	group     = "239.255.255.250"
	sadpPort  = 37020
	onvifPort = 3702
)

// ---- SADP ----

func sadpProbe() []byte {
	return []byte(`<?xml version="1.0" encoding="utf-8"?><Probe><Uuid>` + strings.ToUpper(uuid()) + `</Uuid><Types>inquiry</Types></Probe>`)
}

type sadpMatch struct {
	XMLName     xml.Name `xml:"ProbeMatch"`
	Types       string   `xml:"Types"`
	Description string   `xml:"DeviceDescription"`
	SN          string   `xml:"DeviceSN"`
	CommandPort string   `xml:"CommandPort"`
	HTTPPort    string   `xml:"HttpPort"`
	MAC         string   `xml:"MAC"`
	IPv4        string   `xml:"IPv4Address"`
	Mask        string   `xml:"IPv4SubnetMask"`
	Gateway     string   `xml:"IPv4Gateway"`
	DHCP        string   `xml:"DHCP"`
	Analog      string   `xml:"AnalogChannelNum"`
	Digital     string   `xml:"DigitalChannelNum"`
	Software    string   `xml:"SoftwareVersion"`
	Activated   string   `xml:"Activated"`
}

// parseSADP returns ok=false for anything that is not a device's answer
// (e.g. another PC's probe seen on the multicast group).
func parseSADP(b []byte) (Device, bool) {
	var m sadpMatch
	if err := xml.Unmarshal(b, &m); err != nil || net.ParseIP(strings.TrimSpace(m.IPv4)) == nil {
		return Device{}, false
	}
	d := Device{IP: strings.TrimSpace(m.IPv4), MAC: normMAC(m.MAC), Model: strings.TrimSpace(m.Description),
		Firmware: strings.TrimSpace(m.Software), HTTPPort: atoi(m.HTTPPort), SDKPort: atoi(m.CommandPort),
		DigitalCh: atoi(m.Digital), AnalogCh: atoi(m.Analog), DHCP: strings.EqualFold(strings.TrimSpace(m.DHCP), "true"),
		Mask: strings.TrimSpace(m.Mask), Gateway: strings.TrimSpace(m.Gateway), Sources: []string{"SADP"}, Vendor: "Hikvision"}
	// DeviceSN is the model followed by the serial, e.g. "DS-7608NI-K20820190101CCRRC12345678WCVU";
	// the NVR's own web page shows the same full string as "Serial No.".
	d.Serial = strings.TrimSpace(m.SN)
	if a := strings.TrimSpace(m.Activated); a != "" {
		v := strings.EqualFold(a, "true")
		d.Activated = &v
	}
	d.Kind = classify(d.Model, d.DigitalCh, d.AnalogCh)
	return d, true
}

// ---- ONVIF WS-Discovery ----

func onvifProbe() []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>` +
		`<e:Envelope xmlns:e="http://www.w3.org/2003/05/soap-envelope" xmlns:w="http://schemas.xmlsoap.org/ws/2004/08/addressing" xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery">` +
		`<e:Header><w:MessageID>uuid:` + uuid() + `</w:MessageID><w:To e:mustUnderstand="true">urn:schemas-xmlsoap-org:ws:2005:04:discovery</w:To>` +
		`<w:Action e:mustUnderstand="true">http://schemas.xmlsoap.org/ws/2005/04/discovery/Probe</w:Action></e:Header>` +
		`<e:Body><d:Probe/></e:Body></e:Envelope>`)
}

type onvifEnv struct {
	Matches []struct {
		Types  string `xml:"Types"`
		Scopes string `xml:"Scopes"`
		XAddrs string `xml:"XAddrs"`
	} `xml:"Body>ProbeMatches>ProbeMatch"`
}

func parseONVIF(b []byte, from net.IP) []Device {
	var env onvifEnv
	if xml.Unmarshal(b, &env) != nil {
		return nil
	}
	var out []Device
	for _, m := range env.Matches {
		d := Device{Sources: []string{"ONVIF"}, HTTPPort: 80}
		for _, a := range strings.Fields(m.XAddrs) {
			u, err := url.Parse(a)
			if err != nil || net.ParseIP(u.Hostname()).To4() == nil {
				continue
			}
			d.IP, d.ONVIFAddr = u.Hostname(), a
			if p := atoi(u.Port()); p > 0 {
				d.HTTPPort = p
			}
			break
		}
		if d.IP == "" && from != nil {
			d.IP = from.String()
		}
		if d.IP == "" {
			continue
		}
		var name, mfr string
		for _, s := range strings.Fields(m.Scopes) {
			s, _ = url.PathUnescape(s)
			switch {
			case strings.HasPrefix(s, "onvif://www.onvif.org/hardware/"):
				d.Model = strings.TrimPrefix(s, "onvif://www.onvif.org/hardware/")
			case strings.HasPrefix(s, "onvif://www.onvif.org/name/"):
				name = strings.TrimPrefix(s, "onvif://www.onvif.org/name/")
			case strings.HasPrefix(s, "onvif://www.onvif.org/MAC/"):
				d.MAC = normMAC(strings.TrimPrefix(s, "onvif://www.onvif.org/MAC/"))
			case strings.HasPrefix(s, "onvif://www.onvif.org/mfr/"):
				mfr = strings.TrimPrefix(s, "onvif://www.onvif.org/mfr/")
			}
		}
		if d.Model == "" {
			d.Model = strings.TrimSpace(strings.TrimSpace(mfr + " " + name))
		}
		if strings.Contains(strings.ToUpper(mfr+" "+name+" "+d.Model), "HIKVISION") {
			d.Vendor = "Hikvision"
		}
		d.Kind = classify(d.Model, 0, 0)
		if d.Kind == KindUnknown && strings.Contains(m.Types, "NetworkVideoTransmitter") && !strings.Contains(m.Types, "Device") {
			d.Kind = KindCamera
		}
		out = append(out, d)
	}
	return out
}

// ---- classification ----

// classify judges the device type from the model name (Hikvision naming:
// DS-2… cameras; DS-7…/DS-8…/DS-9…/iDS-7… recorders) and channel counts.
func classify(model string, digital, analog int) Kind {
	m := strings.ToUpper(strings.TrimSpace(model))
	m = strings.TrimPrefix(m, "HIKVISION ")
	switch {
	case strings.HasPrefix(m, "DS-2"), strings.HasPrefix(m, "IDS-2"):
		return KindCamera
	case strings.HasPrefix(m, "DS-7"), strings.HasPrefix(m, "DS-8"), strings.HasPrefix(m, "DS-9"),
		strings.HasPrefix(m, "IDS-7"), strings.HasPrefix(m, "IDS-9"):
		if analog > 0 || strings.Contains(m, "HQHI") || strings.Contains(m, "HUHI") || strings.Contains(m, "HGHI") {
			return KindDVR
		}
		return KindNVR
	case analog > 0:
		return KindDVR
	case digital > 1:
		return KindNVR
	case strings.Contains(m, "NVR"):
		return KindNVR
	case strings.Contains(m, "DVR"), strings.Contains(m, "XVR"):
		return KindDVR
	}
	return KindUnknown
}

// ---- scan ----

// Scan probes every IPv4 interface and collects answers until ctx is done or
// wait passes. Results are merged by IP (SADP details win) and sorted with
// recorders first.
func Scan(ctx context.Context, wait time.Duration) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	ifaces := localIPv4()
	if len(ifaces) == 0 {
		return nil, fmt.Errorf("no active IPv4 network adapter")
	}
	var mu sync.Mutex
	found := map[string]*Device{}
	add := func(d Device) {
		mu.Lock()
		defer mu.Unlock()
		merge(found, d)
	}
	var conns []net.PacketConn
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	var wg sync.WaitGroup
	read := func(c net.PacketConn, onvif bool) {
		defer wg.Done()
		buf := make([]byte, 64<<10)
		for {
			n, from, err := c.ReadFrom(buf)
			if err != nil {
				return
			}
			var ip net.IP
			if ua, ok := from.(*net.UDPAddr); ok {
				ip = ua.IP
			}
			if onvif {
				for _, d := range parseONVIF(buf[:n], ip) {
					add(d)
				}
			} else if d, ok := parseSADP(buf[:n]); ok {
				add(d)
			}
		}
	}
	// SADP answers go to the multicast group: listen there (port shared).
	if mc, err := net.ListenMulticastUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(group), Port: sadpPort}); err == nil {
		conns = append(conns, mc)
		wg.Add(1)
		go read(mc, false)
	}
	sadpTo := &net.UDPAddr{IP: net.ParseIP(group), Port: sadpPort}
	onvifTo := &net.UDPAddr{IP: net.ParseIP(group), Port: onvifPort}
	type probeConn struct {
		c     *net.UDPConn
		onvif bool
	}
	var probes []probeConn
	send := func(p probeConn) error {
		if p.onvif {
			_, err := p.c.WriteTo(onvifProbe(), onvifTo)
			return err
		}
		_, err := p.c.WriteTo(sadpProbe(), sadpTo)
		return err
	}
	sent := 0
	for _, ip := range ifaces {
		// one socket per adapter and protocol, bound to the adapter's address,
		// so the probe leaves on that adapter; unicast answers come back here.
		for _, onvif := range []bool{false, true} {
			c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
			if err != nil {
				continue
			}
			conns = append(conns, c)
			wg.Add(1)
			go read(c, onvif)
			p := probeConn{c, onvif}
			probes = append(probes, p)
			if send(p) == nil {
				sent++
			}
		}
	}
	if sent == 0 {
		return nil, fmt.Errorf("could not send discovery probes on any adapter")
	}
	// repeat once: UDP can be lost and some devices answer slowly
	go func() {
		select {
		case <-time.After(wait / 3):
			for _, p := range probes {
				_ = send(p)
			}
		case <-ctx.Done():
		}
	}()
	<-ctx.Done()
	for _, c := range conns {
		c.Close()
	}
	wg.Wait()
	return sorted(found), nil
}

func merge(found map[string]*Device, d Device) {
	o := found[d.IP]
	if o == nil {
		found[d.IP] = &d
		return
	}
	sadp := len(d.Sources) > 0 && d.Sources[0] == "SADP"
	if sadp { // SADP is the richer answer: take it, keep what ONVIF added
		onvifAddr, srcs, ports, vendor := o.ONVIFAddr, o.Sources, o.OpenPorts, o.Vendor
		*o = d
		o.ONVIFAddr, o.Sources, o.OpenPorts = onvifAddr, srcs, ports
		if o.Vendor == "" {
			o.Vendor = vendor
		}
	} else {
		if o.ONVIFAddr == "" {
			o.ONVIFAddr = d.ONVIFAddr
		}
		if o.Model == "" {
			o.Model, o.Kind = d.Model, d.Kind
		}
		if o.MAC == "" {
			o.MAC = d.MAC
		}
		if o.Vendor == "" {
			o.Vendor = d.Vendor
		}
		if len(o.OpenPorts) == 0 {
			o.OpenPorts = d.OpenPorts
		}
		if o.HTTPPort == 0 {
			o.HTTPPort = d.HTTPPort
		}
	}
	for _, s := range d.Sources {
		if !contains(o.Sources, s) {
			o.Sources = append(o.Sources, s)
		}
	}
	sort.Slice(o.Sources, func(i, j int) bool { return srcRank(o.Sources[i]) < srcRank(o.Sources[j]) })
}

func srcRank(s string) int {
	switch s {
	case "SADP":
		return 0
	case "ONVIF":
		return 1
	}
	return 2
}

func sorted(m map[string]*Device) []Device {
	out := make([]Device, 0, len(m))
	for _, d := range m {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Recorder() != out[j].Recorder() {
			return out[i].Recorder()
		}
		return ipLess(out[i].IP, out[j].IP)
	})
	return out
}

func localIPv4() []net.IP {
	var out []net.IP
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || ifc.Flags&net.FlagMulticast == 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if ip := n.IP.To4(); ip != nil && !ip.IsLinkLocalUnicast() {
					out = append(out, ip)
				}
			}
		}
	}
	return out
}

// ---- helpers ----

func atoi(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }

func normMAC(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("-", ":", ".", "").Replace(s)
	if len(s) == 12 && !strings.Contains(s, ":") {
		var b strings.Builder
		for i := 0; i < 12; i += 2 {
			if i > 0 {
				b.WriteByte(':')
			}
			b.WriteString(s[i : i+2])
		}
		return b.String()
	}
	return s
}

func ipLess(a, b string) bool {
	x, y := net.ParseIP(a).To4(), net.ParseIP(b).To4()
	if x == nil || y == nil {
		return a < b
	}
	for i := range 4 {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func uuid() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Combine merges results of several scans (same rules as within one scan).
func Combine(lists ...[]Device) []Device {
	m := map[string]*Device{}
	for _, l := range lists {
		for _, d := range l {
			merge(m, d)
		}
	}
	return sorted(m)
}
