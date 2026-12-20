package webui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ammarnabileg/nvr/internal/inventory"
)

// exportInventory writes the NVR and camera inventory (model, serial number,
// IP) to the Desktop as a printable HTML page and a CSV for Excel, from the
// data of the last sync. It returns the HTML path.
func (a *App) exportInventory(user string) (string, error) {
	devs, err := a.Cat.Devices()
	if err != nil {
		return "", err
	}
	cams, err := a.Cat.Search("", 0)
	if err != nil {
		return "", err
	}
	now := time.Now()
	r := inventory.Build(devs, cams, now)
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, "Desktop", "NVR-inventory-"+now.Format("20060102-1504"))
	if err := os.WriteFile(base+".html", inventory.HTML(r, uiLang() == "en", tr), 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(base+".csv", inventory.CSV(r, tr), 0o644); err != nil {
		return "", err
	}
	if a.Auth != nil {
		_ = a.Auth.Audit(user, "inventory.export", fmt.Sprintf("nvrs=%d cameras=%d file=%s", len(r.NVRs), r.Cameras, filepath.Base(base)))
	}
	return base + ".html", nil
}
