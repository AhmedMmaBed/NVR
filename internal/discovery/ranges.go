package discovery

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MaxHosts limits one IP-range scan (16 × /24).
const MaxHosts = 4096

// ParseRanges reads IP ranges for networks multicast cannot reach (other
// VLANs/subnets behind a router). One entry per line or comma:
//
//	192.168.20.0/24   10.0.5.1-254   10.0.5.1-10.0.6.254   172.16.0.10
//
// Lines starting with # are comments. Network and broadcast addresses of a
// CIDR are skipped. More than MaxHosts addresses is an error.
func ParseRanges(s string) ([]net.IP, error) {
	var out []net.IP
	seen := map[uint32]bool{}
	addRange := func(a, b uint32) error {
		if b < a {
			return fmt.Errorf("range end before start")
		}
		if int(b-a)+1+len(out) > MaxHosts {
			return fmt.Errorf("too many addresses (more than %d); split the scan or use smaller ranges", MaxHosts)
		}
		for x := a; ; x++ {
			if !seen[x] {
				seen[x] = true
				out = append(out, u2ip(x))
			}
			if x == b {
				break
			}
		}
		return nil
	}
	for _, line := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == ',' || r == ';' || r == '\r' }) {
		e := strings.TrimSpace(line)
		if i := strings.Index(e, "#"); i >= 0 {
			e = strings.TrimSpace(e[:i])
		}
		if e == "" {
			continue
		}
		var err error
		switch {
		case strings.Contains(e, "/"):
			_, n, perr := net.ParseCIDR(e)
			if perr != nil || n.IP.To4() == nil {
				return nil, fmt.Errorf("%q: not an IPv4 network like 192.168.20.0/24", e)
			}
			ones, _ := n.Mask.Size()
			if ones < 20 {
				return nil, fmt.Errorf("%q: network too large (use /20 or smaller)", e)
			}
			first := ip2u(n.IP.To4())
			last := first | ^binary.BigEndian.Uint32(net.IP(n.Mask).To4())
			if ones <= 30 {
				first, last = first+1, last-1
			}
			err = addRange(first, last)
		case strings.Contains(e, "-"):
			p := strings.SplitN(e, "-", 2)
			a := net.ParseIP(strings.TrimSpace(p[0])).To4()
			if a == nil {
				return nil, fmt.Errorf("%q: bad start address", e)
			}
			endS := strings.TrimSpace(p[1])
			var b net.IP
			if n, nerr := strconv.Atoi(endS); nerr == nil && n >= 0 && n <= 255 { // 10.0.5.1-254
				b = net.IPv4(a[0], a[1], a[2], byte(n)).To4()
			} else if b = net.ParseIP(endS).To4(); b == nil {
				return nil, fmt.Errorf("%q: bad end address", e)
			}
			err = addRange(ip2u(a), ip2u(b))
		default:
			a := net.ParseIP(e).To4()
			if a == nil {
				return nil, fmt.Errorf("%q: not an IPv4 address", e)
			}
			err = addRange(ip2u(a), ip2u(a))
		}
		if err != nil {
			return nil, fmt.Errorf("%q: %w", e, err)
		}
	}
	return out, nil
}

func ip2u(ip net.IP) uint32 { return binary.BigEndian.Uint32(ip.To4()) }
func u2ip(x uint32) net.IP {
	b := make(net.IP, 4)
	binary.BigEndian.PutUint32(b, x)
	return b
}

// scanPorts are checked on every address: web (ISAPI), Hikvision SDK, RTSP, HTTPS.
var scanPorts = []int{80, 8000, 554, 443}

// ScanHosts checks each address directly (works across routers): a unicast
// SADP and ONVIF query, and a TCP connect to scanPorts. A host is reported
// when it answered a query, or looks like a video device (RTSP or the
// Hikvision SDK port open, or a Hikvision web server). Plain PCs/printers
// with only a web port are left out.
func ScanHosts(ctx context.Context, ips []net.IP, dialTimeout time.Duration) []Device {
	var mu sync.Mutex
	found := map[string]*Device{}
	add := func(d Device) {
		mu.Lock()
		merge(found, d)
		mu.Unlock()
	}

	// unicast UDP queries from one socket per protocol
	var udp []*net.UDPConn
	var rwg sync.WaitGroup
	for _, onvif := range []bool{false, true} {
		c, err := net.ListenUDP("udp4", nil)
		if err != nil {
			continue
		}
		udp = append(udp, c)
		rwg.Add(1)
		go func(c *net.UDPConn, onvif bool) {
			defer rwg.Done()
			buf := make([]byte, 64<<10)
			for {
				n, from, err := c.ReadFromUDP(buf)
				if err != nil {
					return
				}
				if onvif {
					for _, d := range parseONVIF(buf[:n], from.IP) {
						add(d)
					}
				} else if d, ok := parseSADP(buf[:n]); ok {
					add(d)
				}
			}
		}(c, onvif)
		go func(c *net.UDPConn, onvif bool) {
			port, probe := sadpPort, sadpProbe()
			if onvif {
				port, probe = onvifPort, onvifProbe()
			}
			for _, ip := range ips {
				if ctx.Err() != nil {
					return
				}
				_, _ = c.WriteToUDP(probe, &net.UDPAddr{IP: ip, Port: port})
				time.Sleep(200 * time.Microsecond) // do not flood switches/firewalls
			}
		}(c, onvif)
	}

	// TCP: many hosts in parallel, the ports of one host in parallel
	sem := make(chan struct{}, 256)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, ip := range ips {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(ip net.IP) {
			defer func() { <-sem; wg.Done() }()
			open := openPorts(ctx, ip, dialTimeout)
			if len(open) == 0 {
				return
			}
			d := Device{IP: ip.String(), OpenPorts: open, Sources: []string{"TCP"}, Kind: KindUnknown}
			if has(open, 80) {
				d.HTTPPort = 80
				if srv := serverHeader(ctx, client, "http://"+ip.String()+"/"); isHikServer(srv) {
					d.Vendor = "Hikvision"
				}
			}
			if has(open, 8000) {
				d.Vendor = "Hikvision" // the Hikvision SDK port
			}
			if d.Vendor == "" && !has(open, 554) {
				return // not a video device
			}
			add(d)
		}(ip)
	}
	wg.Wait()
	// late UDP answers
	select {
	case <-time.After(1500 * time.Millisecond):
	case <-ctx.Done():
	}
	for _, c := range udp {
		c.Close()
	}
	rwg.Wait()

	// answers to the unicast queries can come from addresses outside the list
	// (e.g. a device answering for its other NIC): keep only scanned ones
	want := map[string]bool{}
	for _, ip := range ips {
		want[ip.String()] = true
	}
	for k := range found {
		if !want[k] {
			delete(found, k)
		}
	}
	return sorted(found)
}

func openPorts(ctx context.Context, ip net.IP, timeout time.Duration) []int {
	var mu sync.Mutex
	var open []int
	var wg sync.WaitGroup
	d := net.Dialer{Timeout: timeout}
	for _, p := range scanPorts {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			c, err := d.DialContext(ctx, "tcp4", net.JoinHostPort(ip.String(), strconv.Itoa(p)))
			if err != nil {
				return
			}
			c.Close()
			mu.Lock()
			open = append(open, p)
			mu.Unlock()
		}(p)
	}
	wg.Wait()
	// keep scanPorts order
	var out []int
	for _, p := range scanPorts {
		if has(open, p) {
			out = append(out, p)
		}
	}
	return out
}

func serverHeader(ctx context.Context, c *http.Client, u string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return ""
	}
	r, err := c.Do(req)
	if err != nil {
		return ""
	}
	r.Body.Close()
	return r.Header.Get("Server")
}

// isHikServer: web server names used by Hikvision firmware.
func isHikServer(s string) bool {
	s = strings.ToLower(s)
	for _, k := range []string{"app-webs", "dnvrs-webs", "hikvision", "dvrdvs-webs"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func has(xs []int, x int) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
