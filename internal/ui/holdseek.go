package ui

import (
	"time"

	"fyne.io/fyne/v2"
)

// holdEvery is the delay before the first repeat and the gap between repeats
// while ← or → stays down.
const holdEvery = 500 * time.Millisecond

// holdStepMs is one ←/→ jump: 10 seconds, fixed, not the toolbar step
// dropdown (UI-SPEC §6 键盘).
const holdStepMs int64 = 10_000

// holdSeek starts the held-key repeat for dir (-1 = ←, +1 = →).
//
// The first jump is not issued here: it arrives after holdDelay, and a release
// before that first repeat issues the single jump instead (see releaseHold), so
// a tap keeps the old "one press = one jump" semantics. Presses that the OS
// repeats while the key is down are ignored, otherwise the cadence would be the
// OS repeat rate instead of holdDelay.
func (a *App) holdSeek(dir int64) {
	if dir == 0 {
		return
	}
	if !a.holdEnabled {
		// The driver cannot report key release (the Fyne test driver), so a
		// repeat could never stop: keep one jump per press.
		a.seekAll(dir * holdStepMs)
		return
	}

	a.holdMu.Lock()
	if a.holdDir == dir {
		a.holdMu.Unlock()
		return
	}
	prev := a.holdStop
	stop := make(chan struct{})
	delay := a.holdDelay
	a.holdDir = dir
	a.holdStop = stop
	a.holdTicks = 0
	a.holdMu.Unlock()

	if prev != nil {
		close(prev)
	}
	go a.repeatHold(dir, delay, stop)
}

// releaseHold handles key-up for dir. When the key is let go before the first
// repeat fired it still performs one jump, which is what a plain tap means.
// Key-up for a direction that is not the held one is ignored, so releasing both
// arrows at once cannot jump twice.
func (a *App) releaseHold(dir int64) {
	a.holdMu.Lock()
	if a.holdDir != dir {
		a.holdMu.Unlock()
		return
	}
	stop := a.holdStop
	ticks := a.holdTicks
	a.holdDir = 0
	a.holdStop = nil
	a.holdTicks = 0
	a.holdMu.Unlock()

	if stop != nil {
		close(stop)
	}
	if ticks == 0 {
		a.seekAll(dir * holdStepMs)
	}
}

// stopHold cancels a running repeat without issuing a jump. Used when another
// key is pressed and when the whole app leaves the foreground.
func (a *App) stopHold() {
	a.holdMu.Lock()
	stop := a.holdStop
	a.holdDir = 0
	a.holdStop = nil
	a.holdTicks = 0
	a.holdMu.Unlock()

	if stop != nil {
		close(stop)
	}
}

// repeatHold issues one jump every delay until stop closes, the app stops or
// the key is released. The jump itself is handed to the Fyne goroutine:
// Controller.Add/RemoveAt run there and the controller has no lock of its own.
func (a *App) repeatHold(dir int64, delay time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(delay)
	defer t.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-stop:
			return
		case <-t.C:
			doAsync(func() { a.holdTick(dir) })
		}
	}
}

// holdTick performs one repeat of dir and counts it. A tick that arrives after
// the key was released is dropped; a tick that arrives while a widget holds the
// keyboard focus also stops the repeat, because the matching key-up would be
// delivered to that widget and never reach the canvas.
func (a *App) holdTick(dir int64) {
	a.holdMu.Lock()
	active := a.holdDir == dir
	if active {
		a.holdTicks++
	}
	a.holdMu.Unlock()
	if !active {
		return
	}
	if a.win != nil && a.win.Canvas() != nil && a.win.Canvas().Focused() != nil {
		a.stopHold()
		return
	}
	a.seekAll(dir * holdStepMs)
	if a.onRepeat != nil {
		a.onRepeat(dir)
	}
}

// onKeyUp ends the held-key repeat. Fyne delivers key-up on the canvas only
// while no widget has focus, which is the same condition as onKey.
func (a *App) onKeyUp(ev *fyne.KeyEvent) {
	switch ev.Name {
	case fyne.KeyLeft:
		a.releaseHold(-1)
	case fyne.KeyRight:
		a.releaseHold(1)
	}
}
