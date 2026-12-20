package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/ammarnabileg/nvr/internal/auth"
	"github.com/ammarnabileg/nvr/internal/scm"
)

// Connection center: profiles, policies and live state of the Smart
// Connection Manager. Passwords never pass through here; profiles only
// hold a credential reference (empty = the device's own credential).

func (a *App) scmRepo() scm.Repo { return scm.Repo{DB: a.DB} }

func (a *App) scmAudit(action, detail string) {
	if u := a.currentUser(); u != nil {
		_ = a.Auth.Audit(u.Username, action, detail)
	}
}

func (a *App) scmForget(deviceID string) {
	if a.Cat.Conn != nil {
		a.Cat.Conn.Forget(deviceID)
	}
}

type profileView struct {
	scm.Profile
	Transport scm.TransportInfo `json:"transport"`
	State     scm.State         `json:"state"`
	Rank      int               `json:"rank"`
	Rejected  string            `json:"rejected"`
	Origin    bool              `json:"origin"` // follows the device's own address
	TimeoutMs int64             `json:"timeoutMs"`
	LatencyMs int64             `json:"latencyMs"`
}

func (a *App) scmDevice(deviceID string) (map[string]any, error) {
	d, err := a.Cat.Device(deviceID)
	if err != nil {
		return nil, err
	}
	r := a.scmRepo()
	if err := r.SyncDevice(d.ID); err != nil {
		return nil, err
	}
	ps, err := r.Profiles(d.ID)
	if err != nil {
		return nil, err
	}
	pol := r.Policy(d.ID)
	var h *scm.Health
	if a.Cat.Conn != nil {
		h = a.Cat.Conn.Mgr.Health
	}
	plan := scm.Select(ps, pol, scm.OpLive, h)
	origin := r.Origins(d.ID)
	views := []profileView{}
	for _, dec := range plan.Decisions {
		v := profileView{Profile: dec.Profile, Transport: scm.Transports[dec.Profile.Type], Rank: dec.Rank,
			Rejected: dec.Rejected, Origin: origin[dec.Profile.ID], TimeoutMs: dec.Profile.Timeout.Milliseconds()}
		if h != nil {
			v.State = h.Snapshot(dec.Profile.ID)
		}
		lat := v.State.Latency
		if lat == 0 {
			lat = dec.Profile.AvgLatency
		}
		v.LatencyMs = lat.Milliseconds()
		views = append(views, v)
	}
	allowed := func(op scm.Op) bool {
		u := a.currentUser()
		if u == nil {
			return false
		}
		switch op {
		case scm.OpLive, scm.OpPTZ:
			return u.Role.Can(auth.PermLive)
		case scm.OpPlayback, scm.OpSearch:
			return u.Role.Can(auth.PermPlayback)
		case scm.OpExport, scm.OpSnapshot:
			return u.Role.Can(auth.PermExport)
		}
		return u.Role.Can(auth.PermDevices)
	}
	caps := scm.Capabilities(scm.CapInput{Vendor: d.Vendor, Profiles: ps, Policy: pol, Allowed: allowed})
	capList := []map[string]string{}
	for _, c := range scm.AllCapabilities {
		capList = append(capList, map[string]string{"cap": string(c), "status": string(caps[c])})
	}
	dc, _ := r.DevicePolicyConfig(d.ID)
	active := ""
	if a.Cat.Conn != nil {
		active = a.Cat.Conn.Mgr.Active(d.ID, scm.OpLive)
	}
	return map[string]any{"device": map[string]any{"id": d.ID, "name": d.Name}, "profiles": views,
		"policy": dc, "effective": map[string]any{"mode": pol.Mode, "pinned": pol.Pinned,
			"requireEncryption": pol.RequireEncryption, "allowRelay": pol.AllowRelay},
		"active": active, "why": plan.Why(), "capabilities": capList}, nil
}

func validHost(t scm.Type, h string) error {
	h = strings.TrimSpace(h)
	if h == "" {
		return errors.New(tr("العنوان مطلوب", "Address is required"))
	}
	if strings.ContainsAny(h, "/ @?#") {
		return errors.New(tr("اكتب العنوان فقط، من غير http:// أو مسار", "Enter only the address, without http:// or a path"))
	}
	if t == scm.DirectIP && net.ParseIP(strings.Trim(h, "[]")) == nil {
		return errors.New(tr("IP مباشر يحتاج عنوان IP", "Direct IP needs an IP address"))
	}
	return nil
}

func (a *App) scmCall(method string, raw json.RawMessage) (any, error) {
	r := a.scmRepo()
	switch method {
	case "scm.transports":
		out := []scm.TransportInfo{}
		for _, t := range scm.AllTypes {
			out = append(out, scm.Transports[t])
		}
		return out, nil

	case "scm.device":
		var in struct{ ID string }
		_ = json.Unmarshal(raw, &in)
		return a.scmDevice(in.ID)

	case "scm.overview":
		ds, err := a.Cat.Devices()
		if err != nil {
			return nil, err
		}
		out := []map[string]any{}
		for _, d := range ds {
			v, err := a.scmDevice(d.ID)
			if err != nil {
				continue
			}
			out = append(out, v)
		}
		g, _ := r.GlobalPolicy()
		return map[string]any{"devices": out, "global": g}, nil

	case "scm.save":
		var in struct {
			scm.Profile
			TimeoutMs int64
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		p := in.Profile
		if _, err := a.Cat.Device(p.DeviceID); err != nil {
			return nil, err
		}
		tr0, ok := scm.Transports[p.Type]
		if !ok {
			return nil, errors.New("unknown connection type")
		}
		if p.ID != "" {
			old, err := r.Profile(p.ID)
			if err != nil || old.DeviceID != p.DeviceID {
				return nil, errors.New("profile not found")
			}
			if r.Origins(p.DeviceID)[p.ID] && (old.Host != p.Host || old.HTTPPort != p.HTTPPort || old.HTTPS != p.HTTPS || old.Type != p.Type) {
				return nil, errors.New(tr("عنوان الجهاز الأساسي يتعدل من «تعديل» الجهاز", "The device's own address is edited with “Edit” on the device"))
			}
		}
		if tr0.Availability != scm.Pending {
			if err := validHost(p.Type, p.Host); err != nil {
				return nil, err
			}
		}
		if p.HTTPPort < 0 || p.HTTPPort > 65535 || p.RTSPPort < 0 || p.RTSPPort > 65535 || p.Priority < 0 || in.TimeoutMs < 0 || in.TimeoutMs > 60000 {
			return nil, errors.New(tr("قيمة غير صالحة", "Invalid value"))
		}
		p.Host = strings.TrimSpace(p.Host)
		p.Timeout = time.Duration(in.TimeoutMs) * time.Millisecond
		p.CredRef = "" // device credential only, until per-profile credentials exist
		if err := r.Save(&p); err != nil {
			return nil, err
		}
		a.scmForget(p.DeviceID)
		a.scmAudit("connection.save", fmt.Sprintf("%s %s %s:%d", p.DeviceID, p.Type, p.Host, p.HTTPPort))
		return p.ID, nil

	case "scm.delete":
		var in struct{ ID string }
		_ = json.Unmarshal(raw, &in)
		p, err := r.Profile(in.ID)
		if err != nil {
			return nil, err
		}
		if r.Origins(p.DeviceID)[p.ID] {
			return nil, errors.New(tr("لا يمكن حذف عنوان الجهاز الأساسي", "The device's own address cannot be deleted"))
		}
		if err := r.Delete(in.ID); err != nil {
			return nil, err
		}
		a.scmForget(p.DeviceID)
		a.scmAudit("connection.delete", fmt.Sprintf("%s %s %s", p.DeviceID, p.Type, p.Host))
		return nil, nil

	case "scm.test":
		var in struct{ ID string }
		_ = json.Unmarshal(raw, &in)
		p, err := r.Profile(in.ID)
		if err != nil {
			return nil, err
		}
		if scm.Transports[p.Type].Availability == scm.Pending {
			return nil, errors.New(tr("طريقة الاتصال دي لسه مش متاحة في النسخة دي", "This connection method is not available in this version"))
		}
		if a.Cat.Conn == nil {
			return nil, errors.New("connection manager not running")
		}
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		lat, err := a.Cat.Conn.Mgr.Test(c, p)
		if err != nil {
			r.RecordResult(p.ID, false, 0, string(scm.Classify(err))+": "+err.Error())
			return map[string]any{"ok": false, "error": err.Error()}, nil
		}
		r.RecordResult(p.ID, true, lat, "")
		a.scmForget(p.DeviceID)
		return map[string]any{"ok": true, "latencyMs": lat.Milliseconds()}, nil

	case "scm.policy":
		var in struct {
			DeviceID string
			Policy   *scm.PolicyConfig
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if in.Policy == nil { // read
			if in.DeviceID == "" {
				return r.GlobalPolicy()
			}
			return r.DevicePolicyConfig(in.DeviceID)
		}
		var err error
		if in.DeviceID == "" {
			err = r.SetGlobalPolicy(*in.Policy)
		} else {
			if _, e := a.Cat.Device(in.DeviceID); e != nil {
				return nil, e
			}
			if in.Policy.Pinned != "" {
				if p, e := r.Profile(in.Policy.Pinned); e != nil || p.DeviceID != in.DeviceID {
					return nil, errors.New("profile not found")
				}
			}
			err = r.SetDevicePolicy(in.DeviceID, *in.Policy)
		}
		if err != nil {
			return nil, err
		}
		if in.DeviceID == "" {
			if a.Cat.Conn != nil {
				a.Cat.Conn.ForgetAll()
			}
		} else {
			a.scmForget(in.DeviceID)
		}
		b, _ := json.Marshal(in.Policy)
		a.scmAudit("connection.policy", strings.TrimSpace(in.DeviceID+" "+string(b)))
		return nil, nil
	}
	return nil, fmt.Errorf("unknown method %s", method)
}
