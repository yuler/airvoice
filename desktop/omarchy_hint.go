package main

import (
	"os"

	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
)

const omarchyShareDir = "/usr/share/omarchy"

// statOmarchyShare reports whether the Omarchy install tree is present.
// Tests replace it so the hint does not depend on the machine running them.
var statOmarchyShare = os.Stat

func omarchyDesktopPresent() bool {
	info, err := statOmarchyShare(omarchyShareDir)
	return err == nil && info.IsDir()
}

// ShowOmarchyTrayHint is true once, on an Omarchy desktop, until the user
// dismisses the pin hint.
func (a *App) ShowOmarchyTrayHint() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return omarchyDesktopPresent() && !a.omarchyTrayHintDismissed
}

// DismissOmarchyTrayHint hides the hint and remembers that on this machine.
func (a *App) DismissOmarchyTrayHint() error {
	a.mu.Lock()
	path := a.settingsPath
	already := a.omarchyTrayHintDismissed
	a.omarchyTrayHintDismissed = true
	a.mu.Unlock()
	if already {
		a.notifyUI()
		return nil
	}

	disk, err := config.Load(path)
	if err != nil {
		a.revertOmarchyTrayHint()
		return err
	}
	disk.OmarchyTrayHintDismissed = true
	if err := config.Save(path, disk); err != nil {
		a.revertOmarchyTrayHint()
		return err
	}
	a.notifyUI()
	return nil
}

func (a *App) revertOmarchyTrayHint() {
	a.mu.Lock()
	a.omarchyTrayHintDismissed = false
	a.mu.Unlock()
}

func (v *DesktopView) renderOmarchyTrayHint(c *ui.Context, pal palette, str uiStrings) {
	if !v.app.ShowOmarchyTrayHint() {
		return
	}
	ui.Column(c).Margin(8, 16, 0, 16).Padding(10, 12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(8).Children(func() {
		ui.Text(c, str.TrayPinHint).FontSize(12).TextColor(pal.PrimaryText)
		ui.Row(c).Gap(8).Children(func() {
			if v.button(c, pal, str.TrayPinDismiss, "normal") {
				if err := v.app.DismissOmarchyTrayHint(); err != nil {
					v.ShowToast(err.Error(), "error")
				}
			}
		})
	})
}
