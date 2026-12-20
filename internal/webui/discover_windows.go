package webui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ammarnabileg/nvr/internal/discovery"
)

type scanRow struct {
	discovery.Device
	Recorder bool
	AddedAs  string // name of the device already in the app with this IP or serial
}

const rangesKey = "scan.ranges"

func (a *App) scanRanges() string {
	if a.HealthStore == nil {
		return ""
	}
	return a.HealthStore.Setting(rangesKey, "")
}

// scanNetwork finds devices on this PC's own network segment (SADP + ONVIF
// multicast) and, for other VLANs, checks every address of the given ranges
// directly. The ranges are saved for the next scan. Devices already added
// are marked by IP or serial number.
func (a *App) scanNetwork(user, ranges string) ([]scanRow, error) {
	ips, err := discovery.ParseRanges(ranges)
	if err != nil {
		return nil, fmt.Errorf("%s %w", tr("نطاقات IP:", "IP ranges:"), err)
	}
	if a.HealthStore != nil {
		_ = a.HealthStore.SetSetting(rangesKey, strings.TrimSpace(ranges))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var local, remote []discovery.Device
	var localErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		local, localErr = discovery.Scan(ctx, 4*time.Second)
	}()
	if len(ips) > 0 {
		remote = discovery.ScanHosts(ctx, ips, 800*time.Millisecond)
	}
	<-done
	if localErr != nil && len(ips) == 0 {
		return nil, localErr
	}
	ds := discovery.Combine(local, remote)
	devs, _ := a.Cat.Devices()
	byHost, bySerial := map[string]string{}, map[string]string{}
	for _, d := range devs {
		byHost[strings.ToLower(strings.TrimSpace(d.Host))] = d.Name
		if s := strings.TrimSpace(d.Serial); s != "" {
			bySerial[strings.ToUpper(s)] = d.Name
		}
	}
	out := make([]scanRow, 0, len(ds))
	recorders := 0
	for _, d := range ds {
		r := scanRow{Device: d, Recorder: d.Recorder(), AddedAs: byHost[d.IP]}
		if r.AddedAs == "" && d.Serial != "" {
			r.AddedAs = bySerial[strings.ToUpper(d.Serial)]
		}
		if r.Recorder {
			recorders++
		}
		out = append(out, r)
	}
	if a.Auth != nil {
		_ = a.Auth.Audit(user, "network.scan", fmt.Sprintf("found=%d recorders=%d rangeAddresses=%d", len(out), recorders, len(ips)))
	}
	return out, nil
}
