package ui

import (
	"fmt"

	"mvplayer/internal/player"
)

// overlayLabel is the toolbar's current-overlay chip ("＋0.25×" / "−0.25×").
// The sign is part of the text: the overlay can go negative (UI-SPEC §2.4 lets
// ± step it), so a fixed "＋" prefix would render "＋-0.25×".
func overlayLabel(overlay float64) string {
	if overlay < 0 {
		return fmt.Sprintf("−%.2f×", -overlay)
	}
	return fmt.Sprintf("＋%.2f×", overlay)
}

// rateLine is the status-bar summary: the base and effective rate of every pane.
func (a *App) rateLine() string {
	bases, effs := a.rateLists()
	if bases == "" {
		return ""
	}
	return fmt.Sprintf("基线 %s · 叠加后 %s", bases, effs)
}

// refreshRateUI redraws everything that shows a rate. It is the single place
// that derives the display from pane.baseRate + overlay, so a change made by the
// global dropdown, the overlay stepper or a pane dropdown can never leave a
// stale number behind.
func (a *App) refreshRateUI() {
	if a.valueChip != nil {
		a.valueChip.SetText(overlayLabel(a.overlay))
	}
	for _, p := range a.panes {
		if p.Path != "" {
			p.SetBaseRateDisplay(p.baseRate)
		}
	}
	a.refreshStatus()
}

// setOverlay changes the global overlay and pushes the effective rate to every
// pane.
func (a *App) setOverlay(v float64) {
	a.overlay = clampOverlay(v)
	for _, p := range a.panes {
		if p.Path != "" {
			a.applyRate(p)
		}
	}
	a.refreshRateUI()
}

// effectiveRate is the rate the engine actually runs at for a pane.
func effectiveRate(base, overlay float64) float64 { return player.ClampRate(base + overlay) }
