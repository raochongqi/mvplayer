package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"mvplayer/internal/layout"
)

// AC3: every widget update made by the playback goroutines must be handed to the
// Fyne goroutine. The recorder swallows the closures, so if the code mutated a
// widget directly the HUD would show the new position and this test fails.
func TestTickRoutesWidgetUpdatesThroughDoAsync(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	app.stepOnce()
	before := app.panes[0].timeLbl.Text

	var calls int32
	orig := doAsync
	doAsync = func(fn func()) { atomic.AddInt32(&calls, 1) }
	defer func() { doAsync = orig }()

	_ = app.players[0].SeekTo(5_000)
	done := make(chan struct{})
	go func() {
		defer close(done)
		app.stepOnce()
	}()
	<-done

	if atomic.LoadInt32(&calls) == 0 {
		t.Fatal("the playback loop updated widgets without going through doAsync")
	}
	if after := app.panes[0].timeLbl.Text; after != before {
		t.Fatalf("widget mutated outside doAsync: time label %q -> %q", before, after)
	}
}

// F2 regression net: the 5s history write runs on the tick goroutine while the
// UI thread adds/removes panes. This must be race free (run under -race) and the
// worker must never read the widget-owned pane fields.
func TestHistoryWriteIsRaceFreeWhileEditingPanes(t *testing.T) {
	app, _ := newTestApp(t)
	files := testFiles()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			app.recordHistory()
			app.saveHistory()
		}
	}()
	for i := 0; i < 40; i++ {
		app.AddFile(files[i%len(files)])
		app.showHistory()
		app.panel.hide()
		app.removePane(app.panes[0])
	}
	<-done
	if got, want := len(app.activePanes()), len(app.visiblePanes()); got != want {
		t.Fatalf("published %d panes, %d visible", got, want)
	}
}

// F5: the selected state of the browser must match the mock (2 ticked files and
// the primary open button carrying the count).
func TestFilesPanelSelectedState(t *testing.T) {
	app, w := newTestApp(t)
	app.panel.showFilesAt(storage.NewFileURI(mediaDirPath()))
	if app.panel.files == nil {
		t.Fatal("browser sheet did not expose its state")
	}
	for _, f := range testFiles()[:2] {
		app.panel.files.model.toggle(f)
	}
	app.panel.files.rebuild()
	if got := app.panel.files.openBtn.text; got != "打开选中 (2)" {
		t.Fatalf("open button = %q want 打开选中 (2)", got)
	}
	if got := app.panel.files.footer.Text; !strings.Contains(got, "已选 2 个 · 合计 ") {
		t.Fatalf("footer = %q want 已选 2 个 · 合计 …", got)
	}
	savePanelShot(t, w, "after-files-selected.png")
}

// TestCapturePanels writes the design-comparison evidence: same 1440×900
// viewport as DESIGN.lock, DPR 1 (test driver), no downscaling.
func TestCapturePanels(t *testing.T) {
	app, w := newTestApp(t)
	for _, f := range testFiles()[:2] {
		app.AddFile(f)
	}
	app.stage.SetLayout(layout.TwoV)

	app.panel.showFiles()
	savePanelShot(t, w, "after-files.png")

	app.showHistory()
	savePanelShot(t, w, "after-history.png")

	app.showSettings()
	savePanelShot(t, w, "after-settings.png")
}

func savePanelShot(t *testing.T, w fyne.Window, name string) {
	t.Helper()
	dir := evidenceDir(t)
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}

// The render path must hand frames to the Fyne goroutine too: with doAsync
// swallowed, a direct SetFrame would put pixels on the pane.
func TestRenderHandsFramesToFyneGoroutine(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])

	var calls int32
	orig := doAsync
	doAsync = func(fn func()) { atomic.AddInt32(&calls, 1) }
	defer func() { doAsync = orig }()

	done := make(chan struct{})
	go func() {
		defer close(done)
		app.renderOnce()
	}()
	<-done

	if atomic.LoadInt32(&calls) == 0 {
		t.Fatal("renderOnce did not hand the frame to doAsync")
	}
	if app.panes[0].image.Image != nil {
		t.Fatal("frame was applied outside doAsync")
	}
}
