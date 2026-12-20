package webui

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ammarnabileg/nvr/internal/lowpower"
	"github.com/ammarnabileg/nvr/internal/media"
)

// Weak-machine mode: decides on/off from the user's setting and this PC,
// and pushes the result to the video engine.

func (a *App) machine() lowpower.Machine {
	var ms memStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	procGlobalMemEx.Call(uintptr(unsafe.Pointer(&ms)))
	return lowpower.Machine{CPUs: runtime.NumCPU(), RAMMB: ms.TotalPhys >> 20, Software: media.SoftwareOnly()}
}

func (a *App) lowPowerMode() string {
	if a.HealthStore == nil {
		return lowpower.Auto
	}
	return lowpower.Normalize(a.HealthStore.Setting(lowpower.SettingKey, lowpower.Auto))
}

// lowPower evaluates the mode and updates the engine flag (new live loads
// pick it up).
func (a *App) lowPower() (bool, string) {
	on, why := lowpower.Decide(a.lowPowerMode(), a.machine())
	media.LowPower.Store(on)
	return on, why
}

func (a *App) lowPowerInfo() map[string]any {
	on, why := a.lowPower()
	m := a.machine()
	return map[string]any{"mode": a.lowPowerMode(), "on": on, "reason": why, "cap": lowpower.Cap,
		"cpus": m.CPUs, "ramMB": m.RAMMB, "software": m.Software}
}

func (a *App) setLowPower(user, mode string) (any, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != lowpower.Auto && mode != lowpower.On && mode != lowpower.Off {
		return nil, fmt.Errorf("invalid mode %q", mode)
	}
	if err := a.HealthStore.SetSetting(lowpower.SettingKey, mode); err != nil {
		return nil, err
	}
	a.Auth.Audit(user, "settings.lowpower", mode)
	a.live.reapply() // new cap / decoder options take effect now
	return a.lowPowerInfo(), nil
}

// onMinimized stops live decoding while the window is minimized, only in
// low-power mode (on restore the picture returns at the next key frame,
// about 1-2 s).
func (a *App) onMinimized(min bool) {
	if !media.LowPower.Load() && min {
		return
	}
	for k, p := range a.video.players() {
		if !strings.HasPrefix(k, "live:") {
			continue
		}
		if s, ok := p.(media.VideoSwitch); ok {
			_ = s.SetVideo(!min)
		}
	}
}
