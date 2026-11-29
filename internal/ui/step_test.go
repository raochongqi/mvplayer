package ui

import (
	"testing"

	"fyne.io/fyne/v2"
)

// frozenAt parks a pane at pos and pauses it, so the assertions read exact
// milliseconds: newTestApp injects the fake video from frames_test.go, whose
// Position() only moves on SeekTo and ignores the pause flag (the panel's own
// play state is not what these tests check). The pause is kept so this helper
// also stays deterministic if a test swaps in an engine that advances while
// playing.
func frozenAt(t *testing.T, p *Pane, pos int64) {
	t.Helper()
	if err := p.pl.Pause(); err != nil {
		t.Fatalf("pause pane %d: %v", p.Index, err)
	}
	if err := p.pl.SeekTo(pos); err != nil {
		t.Fatalf("seek pane %d to %d: %v", p.Index, pos, err)
	}
}

// tapChip fires a HUD chip the way a single click does (the chip only checks
// its enabled flag and calls the callback).
func tapChip(c *chipButton) { c.Tapped(&fyne.PointEvent{}) }

// TestPaneMinusJumpsBackOneStep pins the HUD "−" chip: one click moves that
// pane back by its own step (10s by default), and no other pane moves.
func TestPaneMinusJumpsBackOneStep(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	app.AddFile(testFiles()[1])
	pane, other := app.panes[0], app.panes[1]
	frozenAt(t, pane, 20_000)
	frozenAt(t, other, 50_000)

	tapChip(pane.minusBtn)

	if got := pane.pl.Position(); got != 10_000 {
		t.Fatalf("pane minus pos=%d want 10000 (one 10s step)", got)
	}
	if got := other.pl.Position(); got != 50_000 {
		t.Fatalf("other pane pos=%d want 50000 (must not move)", got)
	}
}

// TestPanePlusJumpsForwardOneStep is the "+" mirror of the minus case.
func TestPanePlusJumpsForwardOneStep(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	pane := app.panes[0]
	frozenAt(t, pane, 20_000)

	tapChip(pane.plusBtn)

	if got := pane.pl.Position(); got != 30_000 {
		t.Fatalf("pane plus pos=%d want 30000 (one 10s step)", got)
	}
}

// TestPaneStepFollowsItsOwnDropdown pins that each pane steps by the value its
// own dropdown shows, and that the two panes keep their steps independent.
func TestPaneStepFollowsItsOwnDropdown(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	app.AddFile(testFiles()[1])
	pane, other := app.panes[0], app.panes[1]
	pane.stepSel.SetSelected("60s") // the user changes this pane's step
	frozenAt(t, pane, 20_000)
	frozenAt(t, other, 20_000)

	tapChip(pane.plusBtn)

	if got := pane.pl.Position(); got != 80_000 {
		t.Fatalf("pane with 60s step pos=%d want 80000", got)
	}
	if got := other.pl.Position(); got != 20_000 {
		t.Fatalf("other pane pos=%d want 20000 (its own step only moves when clicked)", got)
	}
	tapChip(other.plusBtn)
	if got := other.pl.Position(); got != 30_000 {
		t.Fatalf("other pane pos=%d want 30000 (still on its default 10s step)", got)
	}
}

// TestPaneStepClampsAtEnds pins that one step never seeks past the file: the
// targets stay inside [0, duration] instead of going negative or wrapping.
func TestPaneStepClampsAtEnds(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	pane := app.panes[0]

	frozenAt(t, pane, 2_000)
	tapChip(pane.minusBtn)
	if got := pane.pl.Position(); got != 0 {
		t.Fatalf("pos=%d want 0 (clamped at the start)", got)
	}

	frozenAt(t, pane, 595_000)
	tapChip(pane.plusBtn)
	if got := pane.pl.Position(); got != 600_000 {
		t.Fatalf("pos=%d want 600000 (clamped at the end)", got)
	}
}

// TestGlobalStepUsesGlobalDropdown pins the toolbar «/» pair: it steps every
// pane by the global dropdown, and the global dropdown does not rewrite a
// pane's own step (each pane keeps its own).
func TestGlobalStepUsesGlobalDropdown(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	app.AddFile(testFiles()[1])
	app.stepSel.SetSelected("30s")
	pane, other := app.panes[0], app.panes[1]
	frozenAt(t, pane, 20_000)
	frozenAt(t, other, 20_000)

	app.stepAll(1)

	for i, p := range []*Pane{pane, other} {
		if got := p.pl.Position(); got != 50_000 {
			t.Fatalf("pane %d pos=%d want 50000 (global 30s step)", i, got)
		}
	}
	// the panes' own steps are untouched by the global dropdown
	tapChip(pane.plusBtn)
	if got := pane.pl.Position(); got != 60_000 {
		t.Fatalf("pane pos=%d want 60000 (own 10s step, not the global 30s)", got)
	}
}
