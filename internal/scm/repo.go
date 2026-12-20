package scm

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net"
	"strings"
	"time"
)

// Repo stores connection profiles in the app database.
type Repo struct{ DB *sql.DB }

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "cp_" + hex.EncodeToString(b)
}

// TypeForHost guesses the method for an address: private, loopback and
// link-local IPs are LAN; other IPs are a direct public IP; names are
// domain/DDNS. VPN cannot be told apart from LAN by address alone, so it
// is only set by the operator.
func TypeForHost(host string) Type {
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		if strings.HasSuffix(strings.ToLower(host), ".local") || !strings.Contains(host, ".") {
			return LocalLAN
		}
		return DomainDDNS
	}
	if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return LocalLAN
	}
	return DirectIP
}

const cols = `id, device_id, type, host, http_port, rtsp_port, https, serial, cloud_ref, cred_ref,
	priority, enabled, timeout_ms, max_sessions, unsupported, entitlement, last_ok, last_failure, avg_latency_ms`

func scanProfile(r interface{ Scan(...any) error }) (Profile, error) {
	var p Profile
	var https, enabled int
	var tms, lat int64
	var uns, lastOK string
	err := r.Scan(&p.ID, &p.DeviceID, &p.Type, &p.Host, &p.HTTPPort, &p.RTSPPort, &https, &p.Serial,
		&p.CloudRef, &p.CredRef, &p.Priority, &enabled, &tms, &p.MaxSessions, &uns, &p.Entitlement,
		&lastOK, &p.LastFailure, &lat)
	if err != nil {
		return p, err
	}
	p.HTTPS, p.Enabled = https != 0, enabled != 0
	p.Timeout, p.AvgLatency = time.Duration(tms)*time.Millisecond, time.Duration(lat)*time.Millisecond
	for _, o := range strings.Split(uns, ",") {
		if o != "" {
			p.Unsupported = append(p.Unsupported, Op(o))
		}
	}
	if lastOK != "" {
		p.LastOK, _ = time.Parse(time.RFC3339, lastOK)
	}
	return p, nil
}

// Profiles of one device, in stored priority order. Vendor is filled from
// the device row.
func (r Repo) Profiles(deviceID string) ([]Profile, error) {
	rows, err := r.DB.Query(`SELECT `+cols+` FROM connection_profiles WHERE device_id=? ORDER BY CASE priority WHEN 0 THEN 1000 ELSE priority END, rowid`, deviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Profile
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var vendor string
	r.DB.QueryRow(`SELECT vendor FROM devices WHERE id=?`, deviceID).Scan(&vendor)
	for i := range out {
		out[i].Vendor = vendor
	}
	return out, nil
}

// Save inserts or updates a profile (ID assigned when empty).
func (r Repo) Save(p *Profile) error {
	if p.ID == "" {
		p.ID = newID()
	}
	var uns []string
	for _, o := range p.Unsupported {
		uns = append(uns, string(o))
	}
	b := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	lastOK := ""
	if !p.LastOK.IsZero() {
		lastOK = p.LastOK.UTC().Format(time.RFC3339)
	}
	_, err := r.DB.Exec(`INSERT INTO connection_profiles(`+cols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET type=excluded.type, host=excluded.host, http_port=excluded.http_port,
		rtsp_port=excluded.rtsp_port, https=excluded.https, serial=excluded.serial, cloud_ref=excluded.cloud_ref,
		cred_ref=excluded.cred_ref, priority=excluded.priority, enabled=excluded.enabled, timeout_ms=excluded.timeout_ms,
		max_sessions=excluded.max_sessions, unsupported=excluded.unsupported, entitlement=excluded.entitlement`,
		p.ID, p.DeviceID, string(p.Type), p.Host, p.HTTPPort, p.RTSPPort, b(p.HTTPS), p.Serial, p.CloudRef, p.CredRef,
		p.Priority, b(p.Enabled), p.Timeout.Milliseconds(), p.MaxSessions, strings.Join(uns, ","), p.Entitlement,
		lastOK, p.LastFailure, p.AvgLatency.Milliseconds())
	return err
}

// Delete removes a profile. A device policy pinned to it falls back to
// automatic, so the device is never left without a route.
func (r Repo) Delete(id string) error {
	var dev string
	r.DB.QueryRow(`SELECT device_id FROM connection_profiles WHERE id=?`, id).Scan(&dev)
	if _, err := r.DB.Exec(`DELETE FROM connection_profiles WHERE id=?`, id); err != nil {
		return err
	}
	if dev != "" {
		if c, err := r.DevicePolicyConfig(dev); err == nil && c.Pinned == id {
			c.Mode, c.Pinned = "", ""
			return r.SetDevicePolicy(dev, c)
		}
	}
	return nil
}

// RecordResult persists the measured state of a profile.
func (r Repo) RecordResult(id string, ok bool, latency time.Duration, failure string) error {
	if ok {
		_, err := r.DB.Exec(`UPDATE connection_profiles SET last_ok=?, last_failure='', avg_latency_ms=? WHERE id=?`,
			time.Now().UTC().Format(time.RFC3339), latency.Milliseconds(), id)
		return err
	}
	_, err := r.DB.Exec(`UPDATE connection_profiles SET last_failure=? WHERE id=?`, failure, id)
	return err
}

// OriginDevice marks the profile built from the device's own address: it
// is kept in step with the device row when the operator edits it.
const OriginDevice = "device"

// EnsureDefaults gives every device without a profile one profile that
// reproduces exactly how the app reached it before profiles existed
// (same host, ports and HTTPS). Idempotent; returns how many were added.
func (r Repo) EnsureDefaults() (int, error) {
	rows, err := r.DB.Query(`SELECT d.id, d.host, d.http_port, d.rtsp_port, d.https, d.serial FROM devices d
		WHERE NOT EXISTS (SELECT 1 FROM connection_profiles c WHERE c.device_id=d.id)`)
	if err != nil {
		return 0, err
	}
	var todo []Profile
	for rows.Next() {
		var p Profile
		var https int
		if err := rows.Scan(&p.DeviceID, &p.Host, &p.HTTPPort, &p.RTSPPort, &https, &p.Serial); err != nil {
			rows.Close()
			return 0, err
		}
		p.HTTPS, p.Enabled, p.Priority, p.Type = https != 0, true, 1, TypeForHost(p.Host)
		todo = append(todo, p)
	}
	rows.Close()
	for i := range todo {
		if err := r.Save(&todo[i]); err != nil {
			return i, err
		}
		if _, err := r.DB.Exec(`UPDATE connection_profiles SET origin=? WHERE id=?`, OriginDevice, todo[i].ID); err != nil {
			return i, err
		}
	}
	return len(todo), nil
}

// SyncDevice keeps a device's own-address profile in step with the device
// row after an edit, and creates it for a new device. Profiles the operator
// added are not touched.
func (r Repo) SyncDevice(deviceID string) error {
	if _, err := r.EnsureDefaults(); err != nil {
		return err
	}
	var host, serial string
	var hp, rp, https int
	if err := r.DB.QueryRow(`SELECT host, http_port, rtsp_port, https, serial FROM devices WHERE id=?`, deviceID).
		Scan(&host, &hp, &rp, &https, &serial); err != nil {
		return err
	}
	_, err := r.DB.Exec(`UPDATE connection_profiles SET type=?, host=?, http_port=?, rtsp_port=?, https=?, serial=?
		WHERE device_id=? AND origin=? AND (host<>? OR http_port<>? OR rtsp_port<>? OR https<>? OR serial<>?)`,
		string(TypeForHost(host)), host, hp, rp, https, serial, deviceID, OriginDevice, host, hp, rp, https, serial)
	return err
}

// Profile loads one profile by ID.
func (r Repo) Profile(id string) (Profile, error) {
	p, err := scanProfile(r.DB.QueryRow(`SELECT `+cols+` FROM connection_profiles WHERE id=?`, id))
	if err != nil {
		return p, err
	}
	r.DB.QueryRow(`SELECT vendor FROM devices WHERE id=?`, p.DeviceID).Scan(&p.Vendor)
	return p, nil
}

// Origins reports which of a device's profiles follow the device row.
func (r Repo) Origins(deviceID string) map[string]bool {
	out := map[string]bool{}
	rows, err := r.DB.Query(`SELECT id FROM connection_profiles WHERE device_id=? AND origin=?`, deviceID, OriginDevice)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			out[id] = true
		}
	}
	return out
}
