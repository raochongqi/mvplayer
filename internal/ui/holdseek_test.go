package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// holdApp returns an app with the given number of placeholder files loaded and
// the hold repeat sped up: holdDelay is 15ms instead of 500ms so the tests do
// not sleep for real key-hold durations. holdEnabled is true because the Fyne
// test canvas cannot report key release; the tests drive onKeyUp themselves.
//
// The returned channel delivers one snapshot of every pane position per repeat,
// taken on the Fyne goroutine right after the jump. Reading positions there
// keeps the test off the repeat goroutine's back (reading player state directly
// would race with the next tick).
func holdApp(t *testing.T, files int) (*App, <-chan []int64) {
	t.Helper()
	app, _ := newTestApp(t)
	for _, f := range testFiles()[:files] {
		app.AddFile(f)
	}
	app.holdEnabled = true
	app.holdDelay = 15 * time.Millisecond
	ticks := make(chan []int64, 64)
	app.onRepeat = func(int64) {
		snap := make([]int64, len(app.players))
		for i := range app.players {
			snap[i] = app.players[i].Position()
		}
		ticks <- snap
	}
	return app, ticks
}

// expectTick waits for the next repeat and returns the positions it produced.
func expectTick(t *testing.T, ticks <-chan []int64) []int64 {
	t.Helper()
	select {
	case snap := <-ticks:
		return snap
	case <-time.After(3 * time.Second):
		t.Fatal("repeat did not fire")
		return nil
	}
}

// expectNoTick asserts no repeat happens within d.
func expectNoTick(t *testing.T, ticks <-chan []int64, d time.Duration, msg string) {
	t.Helper()
	select {
	case <-ticks:
		t.Fatal(msg)
	case <-time.After(d):
	}
}

func expectPos(t *testing.T, snap []int64, want ...int64) {
	t.Helper()
	if len(snap) != len(want) {
		t.Fatalf("snapshot has %d panes, want %d", len(snap), len(want))
	}
	for i := range want {
		if snap[i] != want[i] {
			t.Fatalf("pane %d pos=%d, want %d (all: %v)", i, snap[i], want[i], snap)
		}
	}
}

func posOf(app *App, i int) int64 { return app.players[i].Position() }

func TestHoldRightRepeatsAfterDelay(t *testing.T) {
	app, ticks := holdApp(t, 2)
	for i := 0; i < 2; i++ {
		_ = app.players[i].SeekTo(20_000)
	}

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	start := time.Now()
	snap := expectTick(t, ticks)
	if wait := time.Since(start); wait < app.holdDelay {
		t.Fatalf("first repeat came after %v, want at least holdDelay %v", wait, app.holdDelay)
	}
	expectPos(t, snap, 30_000, 30_000)

	snap = expectTick(t, ticks)
	expectPos(t, snap, 40_000, 40_000)
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyRight})
}

func TestHoldLeftRepeatsBackwards(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(100_000)

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	expectPos(t, expectTick(t, ticks), 90_000)
	expectPos(t, expectTick(t, ticks), 80_000)
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyLeft})
}

func TestReleaseStopsTheRepeat(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(20_000)

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	expectPos(t, expectTick(t, ticks), 30_000)
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyRight})

	expectNoTick(t, ticks, 4*app.holdDelay, "repeat continued after key-up")
	if got := posOf(app, 0); got != 30_000 {
		t.Fatalf("pos=%d after release, want 30000 (no jump on release once a repeat fired)", got)
	}
}

func TestTapJumpsOnce(t *testing.T) {
	app, ticks := holdApp(t, 1)
	// 足够长的间隔：轻点必须在第一次重复之前结束。
	app.holdDelay = 2 * time.Second
	_ = app.players[0].SeekTo(20_000)

	// 轻点：按下不跳，松手补一次，保持「一次按键 = 一次跳转」。
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := posOf(app, 0); got != 20_000 {
		t.Fatalf("pos=%d on press, want 20000", got)
	}
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := posOf(app, 0); got != 30_000 {
		t.Fatalf("pos=%d after tap, want 30000", got)
	}

	expectNoTick(t, ticks, 50*time.Millisecond, "a tap must not start a repeat")
	if got := posOf(app, 0); got != 30_000 {
		t.Fatalf("pos=%d after the wait, want 30000", got)
	}
}

func TestAutoRepeatKeydownWhileHeldIsIgnored(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(20_000)

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	// 系统键盘重复会在按住期间反复投递按下事件：既不能各跳一次，也不能把已经
	// 起跳的节奏清零。
	for i := 0; i < 30; i++ {
		app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}
	expectPos(t, expectTick(t, ticks), 30_000)

	// 紧接一次系统重复就松手：已经跳过的次数必须记着，不能再补一次。
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := posOf(app, 0); got != 30_000 {
		t.Fatalf("pos=%d after release, want 30000 (a repeat must not reset the tick count)", got)
	}
}

func TestHoldKeepsCadenceWhileOSRepeatsArrive(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(20_000)

	// 按住期间每隔三分之一间隔就来一次系统重复；节奏必须照样按 holdDelay 走，
	// 而不是被每次都推后（推后的结果是按住期间几乎不跳）。
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(app.holdDelay / 3):
				app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
			}
		}
	}()

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	expectPos(t, expectTick(t, ticks), 30_000)
	expectPos(t, expectTick(t, ticks), 40_000)
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyRight})
}

func TestHoldClampsAtPaneEnd(t *testing.T) {
	app, ticks := holdApp(t, 2)
	_ = app.players[0].SeekTo(595_000)
	_ = app.players[1].SeekTo(20_000)

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	expectPos(t, expectTick(t, ticks), 600_000, 30_000)
	expectPos(t, expectTick(t, ticks), 600_000, 40_000)
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyRight})
}

func TestHoldSwitchesDirection(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(100_000)

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	expectPos(t, expectTick(t, ticks), 110_000)

	// 换方向后旧节奏必须停，只按新方向跳。
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	expectPos(t, expectTick(t, ticks), 100_000)
	expectPos(t, expectTick(t, ticks), 90_000)
	app.onKeyUp(&fyne.KeyEvent{Name: fyne.KeyLeft})
}

func TestOtherKeyStopsHold(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(20_000)

	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	expectPos(t, expectTick(t, ticks), 30_000)
	app.onKey(&fyne.KeyEvent{Name: fyne.KeySpace})

	expectNoTick(t, ticks, 4*app.holdDelay, "another key must end the repeat")
	if got := posOf(app, 0); got != 30_000 {
		t.Fatalf("pos=%d after another key, want 30000", got)
	}
}

func TestFocusMoveStopsHold(t *testing.T) {
	app, ticks := holdApp(t, 1)
	_ = app.players[0].SeekTo(20_000)

	// 有控件拿着键盘焦点时，松手事件不会送到画布，重复必须自己停。
	app.win.Canvas().Focus(app.stepSel)
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})

	expectNoTick(t, ticks, 4*app.holdDelay, "repeat must stop while a widget holds the keyboard focus")
	if got := posOf(app, 0); got != 20_000 {
		t.Fatalf("pos=%d while focused, want 20000", got)
	}
}

func TestHoldFallsBackWithoutKeyUp(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	_ = app.players[0].SeekTo(20_000)

	// 驱动无法上报松开（测试驱动）时保持现状：一次按下 = 一次跳转，不启动重复。
	if app.holdEnabled {
		t.Fatal("the test canvas must not enable held repeats")
	}
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := posOf(app, 0); got != 30_000 {
		t.Fatalf("pos=%d on fallback press, want 30000", got)
	}
}
