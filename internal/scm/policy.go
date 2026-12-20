package scm

import (
	"database/sql"
	"encoding/json"
	"errors"
)

// PolicyConfig is the stored form of a policy level. Empty fields inherit
// from the level above (device → global → DefaultPolicy).
type PolicyConfig struct {
	Mode              Mode   `json:"mode,omitempty"`
	Pinned            string `json:"pinned,omitempty"`
	Order             []Type `json:"order,omitempty"`
	RequireEncryption *bool  `json:"requireEncryption,omitempty"`
	AllowRelay        *bool  `json:"allowRelay,omitempty"`
}

const (
	settingGlobal = "scm.policy"
	settingDevice = "scm.policy.device."
)

func validMode(m Mode) bool {
	switch m {
	case "", ModeAuto, ModeManual, ModePreferred, ModeLocalOnly, ModeRemoteOnly, ModeP2POnly, ModeVPNOnly, ModeNoRelay:
		return true
	}
	return false
}

// Validate rejects unknown modes/types and manual modes without a profile.
func (c PolicyConfig) Validate() error {
	if !validMode(c.Mode) {
		return errors.New("unknown connection mode")
	}
	if (c.Mode == ModeManual || c.Mode == ModePreferred) && c.Pinned == "" {
		return errors.New("manual and preferred modes need a connection profile")
	}
	for _, t := range c.Order {
		if _, ok := Transports[t]; !ok {
			return errors.New("unknown connection type " + string(t))
		}
	}
	return nil
}

// Apply overlays a level on a policy (set fields win).
func (c PolicyConfig) Apply(p Policy) Policy {
	if c.Mode != "" {
		p.Mode, p.Pinned = c.Mode, c.Pinned
	}
	if len(c.Order) > 0 {
		p.Order = c.Order
	}
	if c.RequireEncryption != nil {
		p.RequireEncryption = *c.RequireEncryption
	}
	if c.AllowRelay != nil {
		p.AllowRelay = *c.AllowRelay
	}
	return p
}

func (r Repo) loadSetting(k string) (PolicyConfig, error) {
	var v string
	var c PolicyConfig
	err := r.DB.QueryRow(`SELECT v FROM settings WHERE k=?`, k).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal([]byte(v), &c)
}

func (r Repo) saveSetting(k string, c PolicyConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	b, _ := json.Marshal(c)
	_, err := r.DB.Exec(`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, k, string(b))
	return err
}

// GlobalPolicy / DevicePolicyConfig read the stored levels.
func (r Repo) GlobalPolicy() (PolicyConfig, error) { return r.loadSetting(settingGlobal) }
func (r Repo) DevicePolicyConfig(deviceID string) (PolicyConfig, error) {
	return r.loadSetting(settingDevice + deviceID)
}

// SetGlobalPolicy / SetDevicePolicy store a level.
func (r Repo) SetGlobalPolicy(c PolicyConfig) error { return r.saveSetting(settingGlobal, c) }
func (r Repo) SetDevicePolicy(deviceID string, c PolicyConfig) error {
	return r.saveSetting(settingDevice+deviceID, c)
}

// Policy is the effective policy for a device: default ← global ← device.
// (Organisation and branch levels slot in between when they exist.)
func (r Repo) Policy(deviceID string) Policy {
	p := DefaultPolicy()
	if g, err := r.GlobalPolicy(); err == nil {
		p = g.Apply(p)
	}
	if d, err := r.DevicePolicyConfig(deviceID); err == nil {
		p = d.Apply(p)
	}
	return p
}
