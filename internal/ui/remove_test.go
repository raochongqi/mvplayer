package ui

import (
	"image"
	"sync/atomic"
	"testing"

	"mvplayer/internal/player"
)

// trackedVideo is a fake engine that can observe the app at the exact moment it
// is destroyed. The removal bug was an ordering bug: the engine was closed while
// the published pane snapshot still pointed at it, so the 5 Hz loop could call
// into a destroyed player. A test has to look at that instant, not afterwards.
type trackedVideo struct {
	*fakeVideo
	closed  atomic.Bool
	onClose func()
}

func (v *trackedVideo) Close() error {
	if v.closed.Swap(true) {
		return nil
	}
	if v.onClose != nil {
		v.onClose()
	}
	return nil
}

func newTrackedApp(t *testing.T, files int) (*App, []*trackedVideo) {
	t.Helper()
	app, _ := newTestApp(t)
	var tracked []*trackedVideo
	app.SetFactory(func() (player.Player, error) {
		v := &trackedVideo{fakeVideo: &fakeVideo{}}
		tracked = append(tracked, v)
		return v, nil
	})
	for _, f := range testFiles()[:files] {
		app.AddFile(f)
	}
	return app, tracked
}

// TestRemovePaneUnpublishesBeforeClose pins the removal ordering: by the time the
// engine is destroyed, the pane must already be gone from the snapshot the
// playback goroutines read. Closing first is what let the tick loop call
// Position() on a freed mpv handle and froze every pane.
func TestRemovePaneUnpublishesBeforeClose(t *testing.T) {
	app, tracked := newTrackedApp(t, 3)
	victim := app.panes[1]
	engine := tracked[1]

	var stillPublished atomic.Bool
	engine.onClose = func() {
		for _, rp := range app.activePanes() {
			if rp.pane == victim {
				stillPublished.Store(true)
			}
		}
	}

	app.removePane(victim)

	if stillPublished.Load() {
		t.Fatal("the pane was still in the published snapshot when its engine was closed: the playback loops can reach a destroyed player")
	}
	if victim.pl != nil {
		t.Fatal("removed pane still holds its player")
	}
	if app.countPanes() != 2 {
		t.Fatalf("countPanes=%d want 2", app.countPanes())
	}
}

// unloadDuringRender removes a pane from inside its own decode, which is where a
// real click can land: the frame is already being produced while the pane goes
// away.
type unloadDuringRender struct {
	*fakeVideo
	onRender func()
}

func (u *unloadDuringRender) RenderFrame(w, h int) (image.Image, bool) {
	if u.onRender != nil {
		fn := u.onRender
		u.onRender = nil
		fn()
	}
	return u.fakeVideo.RenderFrame(w, h)
}

// TestHandoffFrameDroppedWhenPaneUnloadsMidDecode pins the sampling point: the
// generation is read before decoding, so an unload that happens *during*
// RenderFrame invalidates the frame. Sampling afterwards left a window where the
// queued frame carried the new generation and slipped through.
func TestHandoffFrameDroppedWhenPaneUnloadsMidDecode(t *testing.T) {
	app, _ := newTestApp(t)
	var renderer *unloadDuringRender
	app.SetFactory(func() (player.Player, error) {
		renderer = &unloadDuringRender{fakeVideo: &fakeVideo{}}
		return renderer, nil
	})
	app.AddFile(testFiles()[0])
	p := app.panes[0]
	p.SetFramePixelSize(64, 64)

	var queued []func()
	old := doAsync
	doAsync = func(f func()) { queued = append(queued, f) }
	defer func() { doAsync = old }()

	renderer.onRender = func() { app.removePane(p) }

	app.renderOnce()
	for _, f := range queued {
		f()
	}
	if p.handoff.Load() {
		t.Fatal("handoff left held by a pane that was unloaded mid-decode")
	}
	if p.frame != nil {
		t.Fatal("a frame decoded before the unload was painted into the cleared pane")
	}
	if p.Path != "" {
		t.Fatalf("pane still holds a file after the unload: %q", p.Path)
	}
}

// TestLoopsKeepRunningAfterRemove is the reported symptom: after one pane is
// unloaded, every other pane stopped decoding and its HUD stopped moving.
func TestLoopsKeepRunningAfterRemove(t *testing.T) {
	app, _ := newTestApp(t)
	var renderers []*countingRenderer
	app.SetFactory(func() (player.Player, error) {
		r := &countingRenderer{fakeVideo: &fakeVideo{}}
		renderers = append(renderers, r)
		return r, nil
	})
	for _, f := range testFiles()[:3] {
		app.AddFile(f)
	}
	for _, p := range app.panes {
		p.SetFramePixelSize(64, 64)
	}

	app.removePane(app.panes[0])

	before := []int{renderers[1].calls, renderers[2].calls}
	for i := 0; i < 3; i++ {
		app.renderOnce()
		app.stepOnce()
	}
	for i := 1; i <= 2; i++ {
		if renderers[i].calls <= before[i-1] {
			t.Fatalf("pane %d stopped decoding after another pane was removed (calls %d -> %d)",
				i+1, before[i-1], renderers[i].calls)
		}
	}
	if snap := app.snapshot(); len(snap) != 2 {
		t.Fatalf("snapshot has %d panes after the removal, want 2", len(snap))
	}
}

// TestHandoffClosureSkipsRemovedPane pins the use-after-free guard: the frame
// handed to fyne.Do points into the engine's buffer, so a frame still in flight
// when the pane is unloaded must not be copied into the canvas.
func TestHandoffClosureSkipsRemovedPane(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	p := app.panes[0]
	p.SetFramePixelSize(64, 64)

	var queued []func()
	old := doAsync
	doAsync = func(f func()) { queued = append(queued, f) }
	defer func() { doAsync = old }()

	app.renderOnce()
	if len(queued) != 1 {
		t.Fatalf("renderOnce queued %d handoffs, want 1", len(queued))
	}
	if !p.handoff.Load() {
		t.Fatal("handoff was not claimed before the queued copy")
	}

	// The pane is unloaded while its frame is still on its way to the canvas.
	app.removePane(p)
	for _, f := range queued {
		f()
	}

	if p.handoff.Load() {
		t.Fatal("handoff still held after the queued frame ran: that pane can never render again")
	}
	if p.frame != nil {
		t.Fatal("the queued frame was copied into the canvas after the pane's engine was destroyed")
	}
}
