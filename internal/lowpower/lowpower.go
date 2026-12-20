// Package lowpower decides whether the weak-machine mode is on and what it
// limits. Pure logic (no Windows calls) so it is tested on any OS.
package lowpower

// Setting values stored under SettingKey.
const (
	Auto = "auto"
	On   = "on"
	Off  = "off"

	SettingKey = "perf.lowpower"
)

// Cap is the most live tiles decoded at once while the mode is on. 16 sub
// streams decode in software on a 4-core CPU; 25-64 do not.
const Cap = 16

// Thresholds for Auto. Kept low on purpose: a 4-core i3/i5 with an
// integrated GPU decodes 16-36 sub streams in hardware and must not be
// slowed down; only machines that are clearly weak switch on by themselves.
const (
	MinRAMMB = 6 * 1024 // "4 GB" machines report about 3.8-3.9 GB usable
	MinCPUs  = 2        // logical processors; 2 or fewer = dual-core without HT
)

// Reason codes (translated by the UI).
const (
	ReasonUser      = "user"      // turned on by the user
	ReasonOff       = "off"       // turned off by the user
	ReasonSoftware  = "software"  // no hardware decoding on this PC
	ReasonRAM       = "ram"       // little memory
	ReasonCPU       = "cpu"       // few processors
	ReasonNotNeeded = "notNeeded" // auto, machine is fine
)

// Machine is what Decide needs to know about the PC.
type Machine struct {
	CPUs     int
	RAMMB    uint64
	Software bool // a stream already fell back to software decoding
}

// Normalize maps unknown or empty values to Auto.
func Normalize(mode string) string {
	switch mode {
	case On, Off:
		return mode
	}
	return Auto
}

// Decide returns whether the mode is effectively on and why.
func Decide(mode string, m Machine) (bool, string) {
	switch Normalize(mode) {
	case On:
		return true, ReasonUser
	case Off:
		return false, ReasonOff
	}
	switch {
	case m.Software:
		return true, ReasonSoftware
	case m.RAMMB > 0 && m.RAMMB < MinRAMMB:
		return true, ReasonRAM
	case m.CPUs > 0 && m.CPUs <= MinCPUs:
		return true, ReasonCPU
	}
	return false, ReasonNotNeeded
}

// Decoded returns how many of a grid's tiles get a decoder.
func Decoded(grid int, on bool) int {
	if on && grid > Cap {
		return Cap
	}
	return grid
}
