package scm

// Capability is one thing a device can do over a connection.
type Capability string

const (
	CapLiveView       Capability = "LIVE_VIEW"
	CapSubStream      Capability = "SUB_STREAM"
	CapMainStream     Capability = "MAIN_STREAM"
	CapPlayback       Capability = "PLAYBACK"
	CapRecordSearch   Capability = "RECORDING_SEARCH"
	CapPlaybackSpeed  Capability = "PLAYBACK_SPEED"
	CapReverse        Capability = "REVERSE_PLAYBACK"
	CapSyncPlayback   Capability = "SYNCHRONIZED_PLAYBACK"
	CapDownload       Capability = "VIDEO_DOWNLOAD"
	CapSnapshot       Capability = "SNAPSHOT"
	CapPTZ            Capability = "PTZ"
	CapTwoWayAudio    Capability = "TWO_WAY_AUDIO"
	CapAudioPlayback  Capability = "AUDIO_PLAYBACK"
	CapEvents         Capability = "EVENT_SUBSCRIPTION"
	CapMotion         Capability = "MOTION_EVENTS"
	CapDeviceHealth   Capability = "DEVICE_HEALTH"
	CapDiskHealth     Capability = "DISK_HEALTH"
	CapRemoteConfig   Capability = "REMOTE_CONFIGURATION"
	CapFirmwareUpdate Capability = "FIRMWARE_UPDATE"
)

// AllCapabilities in display order.
var AllCapabilities = []Capability{CapLiveView, CapSubStream, CapMainStream, CapPlayback, CapRecordSearch,
	CapPlaybackSpeed, CapReverse, CapSyncPlayback, CapDownload, CapSnapshot, CapPTZ, CapTwoWayAudio,
	CapAudioPlayback, CapEvents, CapMotion, CapDeviceHealth, CapDiskHealth, CapRemoteConfig, CapFirmwareUpdate}

// CapStatus of a capability.
type CapStatus string

const (
	CapSupported          CapStatus = "supported"   // verified on this device
	CapUnsupported        CapStatus = "unsupported" // not possible (adapter or device)
	CapRestricted         CapStatus = "restricted"  // possible, but not over this connection
	CapRequiresLicense    CapStatus = "requires_license"
	CapRequiresPermission CapStatus = "requires_permission" // the operator's role may not
	CapUnverified         CapStatus = "unverified"          // implemented, not verified on this device
)

// capOp is the operation that carries a capability over a connection.
var capOp = map[Capability]Op{
	CapLiveView: OpLive, CapSubStream: OpLive, CapMainStream: OpLive, CapAudioPlayback: OpLive,
	CapPlayback: OpPlayback, CapRecordSearch: OpSearch, CapPlaybackSpeed: OpPlayback, CapReverse: OpPlayback,
	CapSyncPlayback: OpPlayback, CapDownload: OpExport, CapSnapshot: OpSnapshot, CapPTZ: OpPTZ,
	CapTwoWayAudio: OpLive, CapEvents: OpEvents, CapMotion: OpEvents, CapDeviceHealth: OpConfig,
	CapDiskHealth: OpConfig, CapRemoteConfig: OpConfig, CapFirmwareUpdate: OpConfig,
}

// OpFor is the operation a capability travels over.
func OpFor(c Capability) Op { return capOp[c] }

// AdapterCapabilities is what a device adapter implements, before any
// device has confirmed it. Nothing is "supported" here: that status only
// comes from a check against a real device.
var AdapterCapabilities = map[string]map[Capability]CapStatus{
	"hikvision": {
		CapLiveView: CapUnverified, CapSubStream: CapUnverified, CapMainStream: CapUnverified,
		CapPlayback: CapUnverified, CapRecordSearch: CapUnverified, CapPlaybackSpeed: CapUnsupported,
		CapReverse: CapUnsupported, CapSyncPlayback: CapUnverified, CapDownload: CapUnverified,
		CapSnapshot: CapUnverified, CapPTZ: CapUnsupported, CapTwoWayAudio: CapUnsupported,
		CapAudioPlayback: CapUnverified, CapEvents: CapUnverified, CapMotion: CapUnverified,
		CapDeviceHealth: CapUnverified, CapDiskHealth: CapUnverified, CapRemoteConfig: CapUnverified,
		CapFirmwareUpdate: CapUnsupported,
	},
}

// CapInput is everything a capability verdict depends on.
type CapInput struct {
	Vendor   string
	Verified map[Capability]bool // confirmed on this device (e.g. a successful live/playback)
	Profiles []Profile           // the device's connection profiles
	Policy   Policy
	Health   *Health
	Allowed  func(Op) bool // operator role check; nil = allowed
}

// Capabilities resolves each capability for one device: adapter first,
// then device verification, then whether ANY connection allowed by the
// policy can carry it (a device may play back over LAN but not over a
// cloud method), then the operator's permission.
func Capabilities(in CapInput) map[Capability]CapStatus {
	base := AdapterCapabilities[in.Vendor]
	out := map[Capability]CapStatus{}
	for _, c := range AllCapabilities {
		st, ok := base[c]
		if !ok {
			st = CapUnsupported
		}
		if st == CapUnverified && in.Verified[c] {
			st = CapSupported
		}
		if st == CapSupported || st == CapUnverified {
			op := capOp[c]
			if len(in.Profiles) > 0 && len(Select(in.Profiles, in.Policy, op, nil).Try) == 0 {
				st = CapRestricted
				// only licence missing on every route?
				licensed := in.Policy
				licensed.Entitlements = map[string]bool{}
				for _, p := range in.Profiles {
					if p.Entitlement != "" {
						licensed.Entitlements[p.Entitlement] = true
					}
				}
				if len(Select(in.Profiles, licensed, op, nil).Try) > 0 {
					st = CapRequiresLicense
				}
			} else if in.Allowed != nil && !in.Allowed(op) {
				st = CapRequiresPermission
			}
		}
		out[c] = st
	}
	return out
}
