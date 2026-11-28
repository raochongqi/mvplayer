package ui

import (
	"image/color"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"mvplayer/internal/history"
	"mvplayer/internal/player"
)

// newTestAppAt builds the app on top of an explicit history path so a test can
// look at what actually reached the disk.
func newTestAppAt(t *testing.T, histPath string) (*App, fyne.Window) {
	t.Helper()
	a := test.NewApp()
	a.Settings().SetTheme(NewTheme())
	w := test.NewWindow(nil)
	w.Resize(fyne.NewSize(1440, 900))
	app := New(a, w, histPath)
	app.SetFactory(func() (player.Player, error) {
		return &fakeVideo{base: color.NRGBA{R: 40, G: 90, B: 160, A: 255}}, nil
	})
	t.Cleanup(app.Stop)
	return app, w
}

// ---------------------------------------------------------------- AC1 toolbar

// Every toolbar item must share one horizontal centre line, and the bar must be
// 49px tall with its 1px rule on the last row (approved.png).
func TestToolbarCentresEveryItem(t *testing.T) {
	items := []fyne.CanvasObject{
		newChip("＋ 打开视频", nil),
		newChip("≡ 历史 3", nil),
		widget.NewLabel("全局"),
		newChip("«", nil),
		newChip("»", nil),
		widget.NewLabel("叠加"),
		newChip("＋0.00×", nil),
	}
	tb := NewToolbar(items[:3], items[3:6], items[6:])
	r := tb.CreateRenderer().(*toolbarRenderer)
	r.Layout(fyne.NewSize(1440, 49))

	want := (float32(49) - 1) / 2 // centre of the row above the rule
	for i, o := range items {
		cy := o.Position().Y + o.Size().Height/2
		if math.Abs(float64(cy-want)) > 0.01 {
			t.Fatalf("item %d centre Y=%.1f want %.1f", i, cy, want)
		}
		if o.Position().X < 0 || o.Position().X+o.Size().Width > 1440 {
			t.Fatalf("item %d out of the bar: x=%.0f w=%.0f", i, o.Position().X, o.Size().Width)
		}
	}
	rule, ok := r.objects[1].(*canvas.Rectangle)
	if !ok {
		t.Fatal("toolbar renderer lost its rule")
	}
	if rule.Position().Y != 48 || rule.Size().Height != 1 {
		t.Fatalf("rule at y=%.0f h=%.0f, want y=48 h=1", rule.Position().Y, rule.Size().Height)
	}
}

// The whole shell must be flush with the window: no 4px theme padding frame.
func TestShellHasNoPadding(t *testing.T) {
	app, w := newTestApp(t)
	for _, f := range testFiles() {
		app.AddFile(f)
	}
	img := w.Canvas().Capture()
	near := func(x, y int, want color.Color, what string) {
		r, g, b, _ := img.At(x, y).RGBA()
		wr, wg, wb, _ := want.RGBA()
		if absInt(int(r>>8)-int(wr>>8)) > 2 ||
			absInt(int(g>>8)-int(wg>>8)) > 2 ||
			absInt(int(b>>8)-int(wb>>8)) > 2 {
			t.Fatalf("%s at %d,%d = (%d,%d,%d) want (%d,%d,%d)",
				what, x, y, r>>8, g>>8, b>>8, wr>>8, wg>>8, wb>>8)
		}
	}
	near(0, 0, ColorChrome, "top-left corner")
	near(1439, 0, ColorChrome, "top-right corner")
	near(720, 48, ColorLine, "toolbar bottom rule")
	near(0, 899, ColorChrome, "bottom-left corner")
	near(1439, 899, ColorChrome, "bottom-right corner")
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// ---------------------------------------------------------------- AC2 history chip

func TestHistoryChipCountsEntries(t *testing.T) {
	app, _ := newTestApp(t)
	if got := app.histBtn.text; got != "≡ 历史" {
		t.Fatalf("empty history chip = %q", got)
	}
	app.AddFile(testFiles()[0])
	if got := app.histBtn.text; got != "≡ 历史 1" {
		t.Fatalf("chip after one file = %q want ≡ 历史 1", got)
	}
	app.AddFile(testFiles()[1])
	if got := app.histBtn.text; got != "≡ 历史 2" {
		t.Fatalf("chip after two files = %q want ≡ 历史 2", got)
	}
	app.removePane(app.panes[0])
	if got := app.histBtn.text; got != "≡ 历史 2" {
		t.Fatalf("chip must keep entries after removing a pane, got %q", got)
	}
}

// ---------------------------------------------------------------- AC5 rates

func TestRateChipTracksOverlayAndSyncsPanes(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	if got := app.valueChip.text; got != "＋0.00×" {
		t.Fatalf("initial value chip %q", got)
	}
	// The global speed dropdown changes the base, not the overlay.
	app.speedSel.SetSelected("2.0×")
	if got := app.valueChip.text; got != "＋0.00×" {
		t.Fatalf("global speed must not touch the overlay chip, got %q", got)
	}
	if got := app.panes[0].rateSel.Selected; got != "2.0×" {
		t.Fatalf("pane dropdown = %q want 2.0× (must follow the global speed)", got)
	}
	if !strings.Contains(app.statusLbl.Text, "基线 2.00×") {
		t.Fatalf("status = %q want 基线 2.00×", app.statusLbl.Text)
	}
	// The overlay stepper changes the overlay, the effective rate and the chip.
	app.nudgeAllRates(0.25)
	if got := app.valueChip.text; got != "＋0.25×" {
		t.Fatalf("value chip after + = %q want ＋0.25×", got)
	}
	if got := app.panes[0].badge.Text; got != "2.25×" {
		t.Fatalf("pane badge = %q want 2.25×", got)
	}
	if !strings.Contains(app.statusLbl.Text, "叠加后 2.25×") {
		t.Fatalf("status = %q want 叠加后 2.25×", app.statusLbl.Text)
	}
	// Negative overlays keep their sign instead of rendering "＋-0.25×".
	app.nudgeAllRates(-0.5)
	if got := app.valueChip.text; got != "−0.25×" {
		t.Fatalf("negative overlay chip = %q want −0.25×", got)
	}
	app.nudgeAllRates(0.5)

	// A different step is honoured on the next nudge.
	app.overlaySel.SetSelected("0.5")
	app.nudgeAllRates(app.overlayStep)
	if got := app.valueChip.text; got != "＋0.75×" {
		t.Fatalf("value chip after step 0.5 = %q want ＋0.75×", got)
	}
	// The per-pane dropdown still edits that pane's base without touching overlay.
	app.panes[0].rateSel.SetSelected("1.5×")
	if got := app.panes[0].baseRate; got != 1.5 {
		t.Fatalf("pane base=%v want 1.5", got)
	}
	if got := app.valueChip.text; got != "＋0.75×" {
		t.Fatalf("pane dropdown must not change the overlay chip, got %q", got)
	}
}

// ---------------------------------------------------------------- AC6 history

func TestHistoryWrittenDuringPlayback(t *testing.T) {
	histPath := filepath.Join(t.TempDir(), "history.json")
	app, _ := newTestAppAt(t, histPath)
	file := testFiles()[0]
	app.AddFile(file)
	if len(app.hist.Entries) != 1 {
		t.Fatalf("opening a file must list it immediately, entries=%d", len(app.hist.Entries))
	}
	if has, _ := fileExists(histPath); has {
		t.Fatal("nothing may be written before the first save window")
	}
	_ = app.players[0].SeekTo(42_000)
	app.lastHistSave = time.Now().Add(-historySaveInterval - time.Second)
	app.stepOnce()

	st, err := fileStat(file)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := history.Load(histPath)
	if err != nil {
		t.Fatalf("history file not written: %v", err)
	}
	e, ok := saved.Get(file, st.size, st.mtime)
	if !ok {
		t.Fatal("saved history lost the entry")
	}
	if e.PositionMs != 42_000 {
		t.Fatalf("saved position=%d want 42000", e.PositionMs)
	}
}

func fileExists(path string) (bool, error) {
	if _, err := fileStat(path); err != nil {
		return false, nil
	}
	return true, nil
}

func TestHistoryClearWipesDisk(t *testing.T) {
	histPath := filepath.Join(t.TempDir(), "history.json")
	app, _ := newTestAppAt(t, histPath)
	app.AddFile(testFiles()[0])
	app.AddFile(testFiles()[1])
	app.saveHistory()
	app.clearHistory()

	saved, err := history.Load(histPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Entries) != 0 {
		t.Fatalf("clear left %d entries on disk", len(saved.Entries))
	}
	if got := app.histBtn.text; got != "≡ 历史" {
		t.Fatalf("chip after clear = %q", got)
	}
}

// Removing a pane records its position before closing the engine.
func TestRemovePaneRecordsPosition(t *testing.T) {
	histPath := filepath.Join(t.TempDir(), "history.json")
	app, _ := newTestAppAt(t, histPath)
	file := testFiles()[0]
	app.AddFile(file)
	_ = app.players[0].SeekTo(31_000)
	app.removePane(app.panes[0])

	st, _ := fileStat(file)
	e, ok := app.hist.Get(file, st.size, st.mtime)
	if !ok || e.PositionMs != 31_000 {
		t.Fatalf("removed pane position=%d ok=%v want 31000", e.PositionMs, ok)
	}
}

// ---------------------------------------------------------------- AC7 panel

func TestPanelOpensAndCloses(t *testing.T) {
	app, _ := newTestApp(t)
	if app.panel.open {
		t.Fatal("panel starts closed")
	}
	app.showHistory()
	if !app.panel.open {
		t.Fatal("history panel did not open")
	}
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if app.panel.open {
		t.Fatal("escape did not close the panel")
	}
	app.showSettings()
	if !app.panel.open {
		t.Fatal("settings panel did not open")
	}
	app.panel.showFiles()
	if !app.panel.open {
		t.Fatal("files panel did not open")
	}
	if n := len(app.panel.center.Objects); n != 1 {
		t.Fatalf("panel host holds %d sheets want 1", n)
	}
	app.panel.hide()
	if app.panel.open {
		t.Fatal("hide did not close the panel")
	}
}

// A history row reopens the file at the remembered position.
func TestHistoryRowReopensAtPosition(t *testing.T) {
	app, _ := newTestApp(t)
	file := testFiles()[1]
	st, err := fileStat(file)
	if err != nil {
		t.Fatal(err)
	}
	e := historyEntry(file, st.size, st.mtime, 120_000)
	app.hist.Put(e)
	app.AddFile(e.Path)
	app.stepOnce()
	if got := app.players[0].Position(); got < 119_000 || got > 121_000 {
		t.Fatalf("reopened at %d want ~120000", got)
	}
}

func TestApplySettingsPersistsAndSyncsPanes(t *testing.T) {
	app, _ := newTestApp(t)
	app.applySettings(Settings{
		Rates:   []string{"1.0×", "2.5×"},
		Steps:   []string{"15s", "45s"},
		History: false,
	})
	if got := len(app.panes[0].rateSel.Options); got != 2 {
		t.Fatalf("pane rate options=%d want 2", got)
	}
	if got := len(app.panes[0].stepSel.Options); got != 2 {
		t.Fatalf("pane step options=%d want 2", got)
	}
	saved := LoadSettings(app.settingsPath)
	if len(saved.Rates) != 2 || saved.Rates[1] != "2.5×" || saved.History {
		t.Fatalf("settings not persisted: %+v", saved)
	}
	if app.settings.History {
		t.Fatal("applySettings did not store the history flag")
	}
}

// A file that was left at (or within a few seconds of) its end must start over
// instead of opening on a frozen last frame.
func TestResumeIgnoresNearEndPositions(t *testing.T) {
	app, _ := newTestApp(t)
	file := testFiles()[0]
	st, err := fileStat(file)
	if err != nil {
		t.Fatal(err)
	}
	app.hist.Put(history.Entry{
		Path: file, Size: st.size, ModTime: st.mtime,
		PositionMs: 595_000, DurationMs: 600_000, UpdatedAt: history.Now(),
	})
	app.AddFile(file)
	app.stepOnce()
	if got := app.players[0].Position(); got > 2_000 {
		t.Fatalf("resumed at %dms; a file left at its end must start from 0", got)
	}
}

// A position in the middle of the file is still restored.
func TestResumeKeepsMiddlePositions(t *testing.T) {
	app, _ := newTestApp(t)
	file := testFiles()[0]
	st, err := fileStat(file)
	if err != nil {
		t.Fatal(err)
	}
	app.hist.Put(history.Entry{
		Path: file, Size: st.size, ModTime: st.mtime,
		PositionMs: 300_000, DurationMs: 600_000, UpdatedAt: history.Now(),
	})
	app.AddFile(file)
	app.stepOnce()
	if got := app.players[0].Position(); got < 299_000 || got > 301_000 {
		t.Fatalf("resumed at %d, want ~300000", got)
	}
}

// F8: with the history switch off, opening a file must not add an entry.
func TestHistoryDisabledRecordsNothing(t *testing.T) {
	app, _ := newTestApp(t)
	app.applySettings(Settings{Rates: defaultSettings.Rates, Steps: defaultSettings.Steps, History: false})
	app.AddFile(testFiles()[0])
	app.recordHistory()
	app.saveHistory()
	// the pause and remove paths record through recordPane: same switch applies
	app.toggleAll()
	app.removePane(app.panes[0])
	if n := len(app.hist.Entries); n != 0 {
		t.Fatalf("history off but %d entries recorded", n)
	}
	if got := app.histBtn.text; got != "≡ 历史" {
		t.Fatalf("chip = %q want ≡ 历史", got)
	}
}
