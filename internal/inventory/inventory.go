// Package inventory builds the NVR and camera inventory report: for every NVR
// its model, serial number and IP, and for every camera behind it the IP,
// model and serial number the NVR reports. The data is what the last sync
// stored in the catalog; nothing is read from the devices here, and no
// password or stream URL is ever part of the report.
package inventory

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ammarnabileg/nvr/internal/catalog"
)

type Camera struct {
	Channel, Name           string
	IP, Port, Protocol, MAC string
	Model, Serial, Firmware string
	Online, Available       bool
}

type NVR struct {
	Name, Host              string
	Model, Serial, Firmware string
	LastSync, LastError     string
	Cameras                 []Camera
}

type Report struct {
	GeneratedAt time.Time
	NVRs        []NVR
	// totals over cameras that still exist on their NVR
	Cameras, WithIP, WithModel, WithSerial int
}

// Build groups cameras under their NVR, in NVR name order and numeric channel
// order (2 before 10). Cameras removed from their NVR are left out.
func Build(devs []catalog.Device, cams []catalog.Camera, now time.Time) Report {
	r := Report{GeneratedAt: now}
	idx := map[string]int{}
	for _, d := range devs {
		idx[d.ID] = len(r.NVRs)
		r.NVRs = append(r.NVRs, NVR{Name: d.Name, Host: d.Host, Model: d.Model, Serial: d.Serial, Firmware: d.Firmware,
			LastSync: d.LastSync, LastError: d.LastError})
	}
	for _, c := range cams {
		if !c.Available {
			continue
		}
		i, ok := idx[c.DeviceID]
		if !ok {
			continue
		}
		x := Camera{Channel: c.ChannelKey, Name: c.Label(), IP: c.Refs["cam.ip"], Port: c.Refs["cam.port"],
			Protocol: c.Refs["cam.protocol"], MAC: c.Refs["cam.mac"], Model: strings.TrimSpace(c.Refs["cam.model"]),
			Serial: strings.TrimSpace(c.Refs["cam.serial"]), Firmware: c.Refs["cam.firmware"], Online: c.Online, Available: c.Available}
		r.NVRs[i].Cameras = append(r.NVRs[i].Cameras, x)
		r.Cameras++
		if x.IP != "" {
			r.WithIP++
		}
		if x.Model != "" {
			r.WithModel++
		}
		if x.Serial != "" {
			r.WithSerial++
		}
	}
	sort.SliceStable(r.NVRs, func(i, j int) bool { return strings.ToLower(r.NVRs[i].Name) < strings.ToLower(r.NVRs[j].Name) })
	for _, n := range r.NVRs {
		sort.SliceStable(n.Cameras, func(i, j int) bool { return chanLess(n.Cameras[i].Channel, n.Cameras[j].Channel) })
	}
	return r
}

func chanLess(a, b string) bool {
	x, e1 := strconv.Atoi(a)
	y, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return x < y
	}
	return a < b
}

// T translates a fixed label: ar and en text.
type T func(ar, en string) string

// CSV is one row per camera with its NVR's columns repeated, so it can be
// filtered and sorted in Excel. NVRs without cameras get one row. It starts
// with a UTF-8 BOM so Excel shows Arabic names correctly.
func CSV(r Report, tr T) []byte {
	var b bytes.Buffer
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	_ = w.Write([]string{tr("الجهاز (NVR)", "NVR"), tr("IP الجهاز", "NVR IP"), tr("موديل الجهاز", "NVR model"), tr("سيريال الجهاز", "NVR serial"),
		tr("Firmware الجهاز", "NVR firmware"), tr("القناة", "Channel"), tr("الكاميرا", "Camera"), tr("IP الكاميرا", "Camera IP"), tr("المنفذ", "Port"),
		tr("موديل الكاميرا", "Camera model"), tr("سيريال الكاميرا", "Camera serial"), tr("Firmware الكاميرا", "Camera firmware"), "MAC", tr("الحالة", "Status")})
	for _, n := range r.NVRs {
		head := []string{n.Name, n.Host, n.Model, n.Serial, n.Firmware}
		if len(n.Cameras) == 0 {
			_ = w.Write(append(head, "", "", "", "", "", "", "", "", ""))
			continue
		}
		for _, c := range n.Cameras {
			_ = w.Write(append(append([]string{}, head...), c.Channel, c.Name, c.IP, c.Port, c.Model, c.Serial, c.Firmware, c.MAC, status(c, tr)))
		}
	}
	w.Flush()
	return b.Bytes()
}

func status(c Camera, tr T) string {
	if c.Online {
		return tr("متصلة", "online")
	}
	return tr("غير متصلة", "offline")
}

// HTML is a printable, self-contained page: summary, then one section per NVR.
func HTML(r Report, en bool, tr T) []byte {
	e := html.EscapeString
	dash := func(s string) string {
		if strings.TrimSpace(s) == "" {
			return `<span class="na">—</span>`
		}
		return e(s)
	}
	dir, lang := "rtl", "ar"
	if en {
		dir, lang = "ltr", "en"
	}
	title := tr("تقرير الأجهزة والكاميرات", "NVR and camera inventory")
	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html><html lang="%s" dir="%s"><head><meta charset="utf-8"><title>%s</title><style>
body{font-family:Segoe UI,Tahoma,sans-serif;margin:32px;color:#111}h1{margin:0 0 4px}h2{margin:28px 0 6px;font-size:18px}
table{border-collapse:collapse;width:100%%;margin:6px 0 12px;font-size:13px}th,td{border:1px solid #ccc;padding:5px 8px;text-align:start}th{background:#f2f2f2}
td.mono{font-family:Consolas,monospace;direction:ltr;unicode-bidi:embed}.na{color:#aaa}.off{color:#b00020}.err{color:#b00020;font-size:12px}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin-top:16px}.card{border:1px solid #ccc;border-radius:8px;padding:10px 14px;min-width:120px}.card b{font-size:22px;display:block}
.dev{border:1px solid #ccc;border-radius:8px;padding:8px 12px;display:flex;gap:28px;flex-wrap:wrap;background:#fafafa}.dev span{color:#666}
small{color:#666}@media print{h2{break-after:avoid}tr{break-inside:avoid}}</style></head><body>`, lang, dir, e(title))
	fmt.Fprintf(&b, `<h1>%s</h1><small>%s %s</small>`, e(title), e(tr("تاريخ التقرير:", "Generated:")), r.GeneratedAt.Format("2006-01-02 15:04"))
	b.WriteString(`<div class="cards">`)
	for _, k := range []struct {
		v      int
		ar, en string
	}{{len(r.NVRs), "أجهزة NVR", "NVRs"}, {r.Cameras, "كاميرات", "cameras"}, {r.WithIP, "كاميرات معروف الـIP", "cameras with IP"},
		{r.WithModel, "معروف الموديل", "with model"}, {r.WithSerial, "معروف السيريال", "with serial"}} {
		fmt.Fprintf(&b, `<div class="card"><b>%d</b>%s</div>`, k.v, e(tr(k.ar, k.en)))
	}
	b.WriteString(`</div>`)

	// overview of the NVRs
	fmt.Fprintf(&b, `<h2>%s</h2><table><tr><th>%s</th><th>IP</th><th>%s</th><th>%s</th><th>Firmware</th><th>%s</th><th>%s</th></tr>`,
		e(tr("الأجهزة", "NVRs")), e(tr("الجهاز", "NVR")), e(tr("الموديل", "Model")), e(tr("السيريال", "Serial number")),
		e(tr("الكاميرات", "Cameras")), e(tr("آخر مزامنة", "Last sync")))
	for _, n := range r.NVRs {
		fmt.Fprintf(&b, `<tr><td>%s</td><td class="mono">%s</td><td>%s</td><td class="mono">%s</td><td>%s</td><td>%d</td><td>%s</td></tr>`,
			e(n.Name), dash(n.Host), dash(n.Model), dash(n.Serial), dash(n.Firmware), len(n.Cameras), dash(n.LastSync))
	}
	b.WriteString(`</table>`)

	for _, n := range r.NVRs {
		fmt.Fprintf(&b, `<h2>%s</h2><div class="dev"><div><span>IP:</span> <b>%s</b></div><div><span>%s</span> <b>%s</b></div><div><span>%s</span> <b>%s</b></div><div><span>Firmware:</span> %s</div><div><span>%s</span> %d</div></div>`,
			e(n.Name), dash(n.Host), e(tr("الموديل:", "Model:")), dash(n.Model), e(tr("السيريال:", "Serial:")), dash(n.Serial), dash(n.Firmware),
			e(tr("الكاميرات:", "Cameras:")), len(n.Cameras))
		if n.LastError != "" {
			fmt.Fprintf(&b, `<div class="err">%s %s</div>`, e(tr("آخر خطأ:", "Last error:")), e(n.LastError))
		}
		if len(n.Cameras) == 0 {
			fmt.Fprintf(&b, `<p><small>%s</small></p>`, e(tr("لا توجد كاميرات (لم تتم المزامنة بعد؟)", "No cameras (not synced yet?)")))
			continue
		}
		fmt.Fprintf(&b, `<table><tr><th>%s</th><th>%s</th><th>IP</th><th>%s</th><th>%s</th><th>%s</th><th>Firmware</th><th>MAC</th><th>%s</th></tr>`,
			e(tr("القناة", "Ch.")), e(tr("الكاميرا", "Camera")), e(tr("المنفذ", "Port")), e(tr("الموديل", "Model")), e(tr("السيريال", "Serial number")),
			e(tr("الحالة", "Status")))
		for _, c := range n.Cameras {
			cls := ""
			if !c.Online {
				cls = ` class="off"`
			}
			fmt.Fprintf(&b, `<tr><td>%s</td><td>%s</td><td class="mono">%s</td><td>%s</td><td>%s</td><td class="mono">%s</td><td>%s</td><td class="mono">%s</td><td%s>%s</td></tr>`,
				e(c.Channel), dash(c.Name), dash(c.IP), dash(c.Port), dash(c.Model), dash(c.Serial), dash(c.Firmware), dash(c.MAC), cls, e(status(c, tr)))
		}
		b.WriteString(`</table>`)
	}
	fmt.Fprintf(&b, `<p><small>%s</small></p></body></html>`, e(tr(
		"البيانات كما يسجّلها كل NVR وقت آخر مزامنة. «—» تعني أن الجهاز لم يرسل القيمة (تختلف حسب الـFirmware ونوع الكاميرا). لا يحتوي التقرير على كلمات مرور.",
		"Data as each NVR reported it at the last sync. \"—\" means the NVR did not send the value (depends on firmware and camera type). The report contains no passwords.")))
	return []byte(b.String())
}
