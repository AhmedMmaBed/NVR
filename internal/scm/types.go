// Package scm is the Smart Connection Manager: it decides HOW the app
// reaches a device (LAN, VPN, public address, manufacturer cloud, Onz
// gateway/relay) independently of WHAT the device is (the provider
// package: Hikvision ISAPI, later Dahua, ONVIF...).
//
// A device has one or more connection profiles. For each request (live,
// playback, export...) the manager ranks the profiles by policy, skips the
// ones that are unavailable, unhealthy, forbidden or unable to do the
// operation, and returns the best one with the reasons for every decision.
//
// Only transports that really work are marked available. Manufacturer P2P
// and the Onz gateway/P2P/relay are declared but report "pending" until an
// official integration or the gateway exists: they are never selected.
package scm

import "time"

// Type is a connection method.
type Type string

const (
	LocalLAN        Type = "LOCAL_LAN"
	DirectIP        Type = "DIRECT_IP"
	DomainDDNS      Type = "DOMAIN_DDNS"
	VPN             Type = "VPN"
	ManufacturerP2P Type = "MANUFACTURER_P2P"
	OnzGateway      Type = "ONZ_GATEWAY"
	OnzP2PDirect    Type = "ONZ_P2P_DIRECT"
	OnzRelay        Type = "ONZ_RELAY"
)

// AllTypes in default priority order (lower index = preferred).
var AllTypes = []Type{LocalLAN, VPN, DirectIP, DomainDDNS, ManufacturerP2P, OnzGateway, OnzP2PDirect, OnzRelay}

// Availability of a transport in this build.
type Availability string

const (
	Available    Availability = "available"
	Experimental Availability = "experimental"
	Pending      Availability = "pending" // declared, no working implementation
)

// TransportInfo describes a transport adapter as this build ships it.
type TransportInfo struct {
	Type         Type         `json:"type"`
	Availability Availability `json:"availability"`
	// Remote: traffic leaves the local network (counts for "Local only").
	Remote bool `json:"remote"`
	// Relayed: media passes through a third-party server.
	Relayed bool `json:"relayed"`
	// Encrypted: the transport itself encrypts (VPN tunnel, DTLS...).
	// Plain TCP to an NVR is only encrypted if the profile uses HTTPS.
	Encrypted bool   `json:"encrypted"`
	Note      string `json:"note"`
}

// Transports is the registry of what this build can do. The IP-based
// methods share one implementation (TCP to host:port, the existing
// ISAPI/RTSP connector); they differ in policy (local or remote, trusted
// tunnel or public internet), not in protocol.
var Transports = map[Type]TransportInfo{
	LocalLAN:        {LocalLAN, Available, false, false, false, "direct TCP on the local network"},
	VPN:             {VPN, Available, true, false, true, "TCP through a VPN the operating system already provides"},
	DirectIP:        {DirectIP, Available, true, false, false, "TCP to a public IP (port forwarding on the site router)"},
	DomainDDNS:      {DomainDDNS, Available, true, false, false, "TCP to a domain / DDNS name"},
	ManufacturerP2P: {ManufacturerP2P, Pending, true, true, true, "needs an official manufacturer SDK/OpenAPI agreement; see docs/MANUFACTURER_LICENSE_REQUIREMENTS.md"},
	OnzGateway:      {OnzGateway, Pending, true, false, true, "Onz Gateway not built yet (roadmap phase 4)"},
	OnzP2PDirect:    {OnzP2PDirect, Pending, true, false, true, "Onz P2P not built yet (roadmap phase 5)"},
	OnzRelay:        {OnzRelay, Pending, true, true, true, "Onz Relay not built yet (roadmap phase 5)"},
}

// Op is what the caller wants to do over the connection.
type Op string

const (
	OpLive     Op = "live"
	OpPlayback Op = "playback"
	OpSearch   Op = "search"
	OpExport   Op = "export"
	OpSnapshot Op = "snapshot"
	OpPTZ      Op = "ptz"
	OpConfig   Op = "config" // device management: sync, rename, schedule, health
	OpEvents   Op = "events"
)

// Mode is the connection mode chosen by an administrator.
type Mode string

const (
	ModeAuto       Mode = "auto"
	ModeManual     Mode = "manual"    // only Policy.Pinned
	ModePreferred  Mode = "preferred" // Policy.Pinned first, then automatic
	ModeLocalOnly  Mode = "local_only"
	ModeRemoteOnly Mode = "remote_only"
	ModeP2POnly    Mode = "p2p_only"
	ModeVPNOnly    Mode = "vpn_only"
	ModeNoRelay    Mode = "relay_disabled"
)

// Profile is one way of reaching one device. Secrets are never here:
// CredRef points into the credential store.
type Profile struct {
	ID       string `json:"id"`
	DeviceID string `json:"deviceId"`
	Type     Type   `json:"type"`
	Vendor   string `json:"vendor"`
	Host     string `json:"host"` // IP or domain; empty for cloud methods
	HTTPPort int    `json:"httpPort"`
	RTSPPort int    `json:"rtspPort"`
	HTTPS    bool   `json:"https"`
	Serial   string `json:"serial"`   // manufacturer P2P identity
	CloudRef string `json:"cloudRef"` // manufacturer/Onz account reference
	CredRef  string `json:"credRef"`  // credential store reference (empty = device's own)
	Priority int    `json:"priority"` // lower = preferred; 0 = default for the type
	Enabled  bool   `json:"enabled"`
	// Timeout for establishing the connection; 0 = default.
	Timeout time.Duration `json:"timeout"`
	// MaxSessions the method allows at once; 0 = unknown/unlimited.
	MaxSessions int `json:"maxSessions"`
	// Ops this profile is known NOT to support (e.g. a cloud method that
	// cannot play back). Empty = not restricted.
	Unsupported []Op `json:"unsupported"`
	// Entitlement this profile needs (license feature key); empty = free.
	Entitlement string `json:"entitlement"`

	// Measured state, persisted so the choice survives restarts.
	LastOK      time.Time     `json:"lastOk"`
	LastFailure string        `json:"lastFailure"`
	AvgLatency  time.Duration `json:"avgLatency"`
}

// Policy is the effective connection policy for one device: global,
// organization, branch and device levels merged by the caller (most
// specific wins).
type Policy struct {
	Mode   Mode
	Pinned string // profile ID for manual / preferred
	// Order overrides the default type priority (AllTypes) when set.
	Order []Type
	// RequireEncryption rejects methods that are neither HTTPS nor an
	// encrypted transport when the traffic leaves the local network.
	RequireEncryption bool
	// AllowRelay: relayed methods are a last resort and cost money; they
	// are only used when explicitly allowed.
	AllowRelay bool
	// Entitlements the installation holds (license feature keys).
	Entitlements map[string]bool
}

// DefaultPolicy: automatic, no relay, no encryption requirement (existing
// installations reach NVRs over plain HTTP on the LAN).
func DefaultPolicy() Policy { return Policy{Mode: ModeAuto} }
