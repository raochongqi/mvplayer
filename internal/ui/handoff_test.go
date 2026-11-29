package ui

import (
	"image"
	"image/color"
	"testing"

	"mvplayer/internal/player"
)

// countingRenderer counts decode calls and returns a tiny opaque frame, so the
// handoff tests stay cheap (no 1080p buffers) and can assert exactly when the
// decoder was allowed to run.
type countingRenderer struct {
	*fakeVideo
	calls int
	fail  bool
}

func (c *countingRenderer) RenderFrame(w, h int) (image.Image, bool) {
	c.calls++
	if c.fail {
		return nil, false
	}
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 0xff
	}
	return img, true
}

// newHandoffApp wires one counting renderer per opened file.
func newHandoffApp(t *testing.T, files int) (*App, []*countingRenderer) {
	t.Helper()
	app, _ := newTestApp(t)
	var rs []*countingRenderer
	app.SetFactory(func() (player.Player, error) {
		r := &countingRenderer{fakeVideo: &fakeVideo{}}
		rs = append(rs, r)
		return r, nil
	})
	for _, f := range testFiles()[:files] {
		app.AddFile(f)
	}
	for _, p := range app.panes {
		p.SetFramePixelSize(64, 64)
	}
	return app, rs
}

// TestRenderSkipsWhileHandoffOutstanding pins the handoff contract: the decoder
// must not run again until the canvas has copied the previous frame, because
// the buffer it would write is the one being copied.
func TestRenderSkipsWhileHandoffOutstanding(t *testing.T) {
	app, rs := newHandoffApp(t, 1)
	p := app.panes[0]

	var queued []func()
	old := doAsync
	doAsync = func(f func()) { queued = append(queued, f) }
	defer func() { doAsync = old }()

	app.renderOnce()
	if rs[0].calls != 1 {
		t.Fatalf("first pass decoded %d frames, want 1", rs[0].calls)
	}
	if !p.handoff.Load() {
		t.Fatal("handoff released before the canvas copied the frame")
	}

	// The queued copy has not run: this tick must not decode into that buffer.
	app.renderOnce()
	if rs[0].calls != 1 {
		t.Fatalf("decoder ran while a frame was still in flight: calls=%d want 1", rs[0].calls)
	}

	for _, f := range queued {
		f()
	}
	if p.handoff.Load() {
		t.Fatal("handoff still held after the frame reached the canvas")
	}

	app.renderOnce()
	if rs[0].calls != 2 {
		t.Fatalf("decoder did not resume after the handoff: calls=%d want 2", rs[0].calls)
	}
}

// TestHandoffReleasedOnDecodeFailure keeps a failed decode from freezing the
// pane forever: the slot is released even though no frame is produced.
func TestHandoffReleasedOnDecodeFailure(t *testing.T) {
	app, rs := newHandoffApp(t, 1)
	rs[0].fail = true
	app.renderOnce()
	if app.panes[0].handoff.Load() {
		t.Fatal("handoff left held after a failed decode")
	}
	rs[0].fail = false
	app.renderOnce()
	if rs[0].calls != 2 {
		t.Fatalf("pane did not recover after a failed decode: calls=%d want 2", rs[0].calls)
	}
}

// TestHandoffPerPaneIndependent keeps one slow pane from stalling the others:
// all four panes are open, one of them has a frame in flight, and the other
// three must keep decoding in the same tick.
func TestHandoffPerPaneIndependent(t *testing.T) {
	app, rs := newHandoffApp(t, 4)
	if !app.panes[0].beginHandoff() {
		t.Fatal("could not hold the first pane's slot")
	}
	defer app.panes[0].endHandoff()

	app.renderOnce()
	if rs[0].calls != 0 {
		t.Fatalf("first pane decoded while its frame was in flight: calls=%d", rs[0].calls)
	}
	for i := 1; i < 4; i++ {
		if rs[i].calls != 1 {
			t.Fatalf("pane %d did not decode independently: calls=%d want 1", i+1, rs[i].calls)
		}
	}
}

// TestSetFrameForcesOpaqueAlpha pins the safety net: mpv's rgb0 padding byte
// reaches us as alpha 0, and the canvas discards transparent pixels, so a frame
// copied that way would blank the pane. RGB must survive untouched.
func TestSetFrameForcesOpaqueAlpha(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	p := app.panes[0]

	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	src.SetRGBA(1, 2, color.RGBA{R: 10, G: 20, B: 30, A: 0})
	p.SetFrame(src)

	if p.frame == nil {
		t.Fatal("no frame buffer after SetFrame")
	}
	for i := 3; i < len(p.frame.Pix); i += 4 {
		if p.frame.Pix[i] != 0xff {
			t.Fatalf("alpha at pixel %d = %d, want 255", (i-3)/4, p.frame.Pix[i])
		}
	}
	if got := p.frame.RGBAAt(1, 2); got.R != 10 || got.G != 20 || got.B != 30 {
		t.Fatalf("RGB changed while forcing alpha: %v", got)
	}
	if !p.image.Visible() {
		t.Fatal("image hidden after the first frame")
	}
}

// TestRenderLoopReleasesHandoffOnRealPath drives the production seam (fyne.Do
// running inline, as the test driver does) so the gate cannot be left held.
func TestRenderLoopReleasesHandoffOnRealPath(t *testing.T) {
	app, rs := newHandoffApp(t, 1)
	for i := 0; i < 3; i++ {
		app.renderOnce()
		if app.panes[0].handoff.Load() {
			t.Fatalf("pass %d left the handoff held", i)
		}
	}
	if rs[0].calls != 3 {
		t.Fatalf("decoded %d frames over three passes, want 3", rs[0].calls)
	}
	if app.panes[0].frame == nil {
		t.Fatal("no frame reached the canvas")
	}
}
