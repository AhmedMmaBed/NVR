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

// scanNetwork finds devices on the local network (SADP + ONVIF) and marks
// the ones already added, by IP or serial number.
func (a *App) scanNetwork(user string) ([]scanRow, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ds, err := discovery.Scan(ctx, 4*time.Second)
	if err != nil {
		return nil, err
	}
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
		_ = a.Auth.Audit(user, "network.scan", fmt.Sprintf("found=%d recorders=%d", len(out), recorders))
	}
	return out, nil
}
