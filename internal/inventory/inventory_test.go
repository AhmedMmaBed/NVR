package inventory

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/ammarnabileg/nvr/internal/catalog"
)

func en(_, e string) string { return e }

func sample() Report {
	devs := []catalog.Device{
		{ID: "d2", Name: "Branch B", Host: "10.0.0.2", Model: "DS-7732NI", Serial: "SERB"},
		{ID: "d1", Name: "Branch A", Host: "10.0.0.1", Model: "DS-9664NI", Serial: "SERA", Firmware: "V4.1"},
		{ID: "d3", Name: "Empty", Host: "10.0.0.3"},
	}
	cams := []catalog.Camera{
		{DeviceID: "d1", ChannelKey: "10", NameFromDev: "Gate <1>", Online: true, Available: true,
			Refs: map[string]string{"cam.ip": "192.168.1.10", "cam.model": "DS-2CD2143", "cam.serial": "C10"}},
		{DeviceID: "d1", ChannelKey: "2", NameFromDev: "Lobby", Available: true,
			Refs: map[string]string{"cam.ip": "192.168.1.2"}},
		{DeviceID: "d1", ChannelKey: "3", NameFromDev: "Removed", Available: false, Refs: map[string]string{"cam.ip": "x"}},
		{DeviceID: "d2", ChannelKey: "1", NameFromDev: "Yard", DisplayName: "Back yard", Online: true, Available: true,
			Refs: map[string]string{"cam.serial": "Y1"}},
	}
	return Build(devs, cams, time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
}

func TestBuildGroupsAndSorts(t *testing.T) {
	r := sample()
	if len(r.NVRs) != 3 || r.NVRs[0].Name != "Branch A" || r.NVRs[1].Name != "Branch B" {
		t.Fatalf("NVR order: %+v", r.NVRs)
	}
	a := r.NVRs[0]
	if len(a.Cameras) != 2 || a.Cameras[0].Channel != "2" || a.Cameras[1].Channel != "10" {
		t.Fatalf("channels must be numeric order and removed camera skipped: %+v", a.Cameras)
	}
	if r.NVRs[1].Cameras[0].Name != "Back yard" {
		t.Fatalf("display name should win: %+v", r.NVRs[1].Cameras[0])
	}
	if r.Cameras != 3 || r.WithIP != 2 || r.WithModel != 1 || r.WithSerial != 2 {
		t.Fatalf("totals: %+v", r)
	}
}

func TestCSV(t *testing.T) {
	b := CSV(sample(), en)
	if !strings.HasPrefix(string(b), "\uFEFF") {
		t.Fatal("missing BOM for Excel")
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\uFEFF"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+3+1 { // header + 3 cameras + empty NVR
		t.Fatalf("rows: %d", len(rows))
	}
	got := rows[2] // Branch A channel 10
	if got[0] != "Branch A" || got[1] != "10.0.0.1" || got[3] != "SERA" || got[7] != "192.168.1.10" || got[9] != "DS-2CD2143" || got[10] != "C10" || got[13] != "online" {
		t.Fatalf("row: %q", got)
	}
}

func TestHTMLEscapesAndShowsData(t *testing.T) {
	h := string(HTML(sample(), true, en))
	for _, want := range []string{"SERA", "DS-9664NI", "10.0.0.1", "192.168.1.10", "C10", "Gate &lt;1&gt;", `dir="ltr"`, "not synced yet"} {
		if !strings.Contains(h, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	if strings.Contains(h, "Gate <1>") {
		t.Error("camera name not escaped")
	}
}
