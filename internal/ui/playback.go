package ui

import (
	"time"

	"fyne.io/fyne/v2"

	"mvplayer/internal/player"
)

// doAsync runs fn on the Fyne goroutine. Every widget update made from the
// playback goroutines goes through it; it is a variable so tests can observe the
// hand-off and prove that nothing bypasses it.
var doAsync = fyne.Do

// renderPane is one pane the playback loop may draw. It is published under mu as
// an immutable snapshot, so the render/tick goroutines never read the fields the
// UI thread writes (Path, pl) — that read was the race behind the crash when a
// file was added or removed while the 5s history write was running.
type renderPane struct {
	pane *Pane
	pl   player.Player
	path string
}

// publishPanes refreshes the snapshot the playback goroutines work from. Called
// by the UI thread whenever the set of open panes changes.
func (a *App) publishPanes() {
	list := make([]renderPane, 0, len(a.panes))
	for _, p := range a.panes {
		if p.Path != "" && p.pl != nil {
			list = append(list, renderPane{pane: p, pl: p.pl, path: p.Path})
		}
	}
	a.mu.Lock()
	a.active = list
	a.mu.Unlock()
}

func (a *App) activePanes() []renderPane {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]renderPane(nil), a.active...)
}

// paneSnapshot is the playback state the HUD needs, read off the UI thread.
type paneSnapshot struct {
	pane   *Pane
	pos    int64
	dur    int64
	paused bool
	ended  bool
}

// snapshot reads every pane's player state. All calls go through the player
// (which is mutex protected); no Fyne object is touched here.
func (a *App) snapshot() []paneSnapshot {
	active := a.activePanes()
	out := make([]paneSnapshot, 0, len(active))
	for _, rp := range active {
		out = append(out, paneSnapshot{
			pane:   rp.pane,
			pos:    rp.pl.Position(),
			dur:    rp.pl.Duration(),
			paused: rp.pl.Paused(),
			ended:  rp.pl.Ended(),
		})
	}
	return out
}

// applyHUD is the only place the playback loop touches widgets. It must run on
// the Fyne goroutine (doAsync), because Fyne widgets are not thread safe.
func (a *App) applyHUD(snap []paneSnapshot) {
	for _, s := range snap {
		s.pane.SetProgress(s.pos, s.dur)
		s.pane.SetPlaying(!s.paused && !s.ended)
	}
	a.refreshStatus()
}

// renderOnce decodes one frame per open pane and hands each frame to the Fyne
// goroutine. Separated from the ticker so tests can drive a single pass.
//
// The handoff is gated per pane: the renderer only runs while that pane has no
// frame in flight, so the engine buffer the canvas is copying can never be
// rewritten under it. A pane whose previous frame has not reached the canvas
// yet is skipped for this tick — dropping a frame is harmless, reading a buffer
// mid-decode delivered transparent frames and made the picture vanish.
func (a *App) renderOnce() {
	for _, rp := range a.activePanes() {
		vr, ok := rp.pl.(player.VideoRenderer)
		if !ok {
			continue
		}
		w, h := rp.pane.FramePixelSize()
		if w < 32 || h < 32 {
			continue
		}
		pane := rp.pane
		// Sample the generation before the slot is claimed and before decoding:
		// an unload or a new file that lands anywhere from here until the canvas
		// side runs must invalidate this frame. Sampling after beginHandoff left
		// the window between the claim and the load open.
		epoch := pane.frameEpoch.Load()
		if !pane.beginHandoff() {
			continue
		}
		img, ok := vr.RenderFrame(w, h)
		if !ok || img == nil {
			pane.endHandoff()
			continue
		}
		doAsync(func() {
			defer pane.endHandoff()
			if pane.frameEpoch.Load() != epoch {
				// The pane was unloaded or reused while this frame was in flight.
				// The frame is a Go slice that survives Close, so this cannot read
				// freed memory; dropping it only avoids showing the file the pane
				// no longer holds for one frame.
				return
			}
			pane.SetFrame(img)
		})
	}
}

// renderLoop decodes one frame per pane at ~30fps.
func (a *App) renderLoop() {
	t := time.NewTicker(33 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-t.C:
			a.renderOnce()
		}
	}
}

func (a *App) tick() {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-t.C:
			a.stepOnce()
		}
	}
}

// stepOnce is the 5 Hz HUD/status pass; separated so tests can drive it.
// Player calls happen here (they are mutex protected); every widget update is
// handed to the Fyne goroutine.
func (a *App) stepOnce() {
	for _, rp := range a.activePanes() {
		pos := rp.pane.takePendingSeek()
		if pos <= 0 {
			continue
		}
		if rp.pl.Duration() > 0 {
			_ = rp.pl.SeekTo(pos)
		} else {
			rp.pane.SetPendingSeek(pos)
		}
	}
	snap := a.snapshot()
	doAsync(func() { a.applyHUD(snap) })
	a.saveHistoryIfDue(time.Now())
}
