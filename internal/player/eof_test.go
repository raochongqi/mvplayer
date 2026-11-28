//go:build !mpv

package player

import "testing"

// The in-memory engine is what non-mpv builds and the UI tests run on, so its
// end-of-file contract is the one the UI relies on: reaching the end must not
// require reopening the file, and Play() at the end means "replay from 0".

func newStub(t *testing.T) *stub {
	t.Helper()
	s := &stub{}
	if err := s.Open("sample.mkv"); err != nil {
		t.Fatalf("open: %v", err)
	}
	return s
}

func TestStubEndIsReachedAtDuration(t *testing.T) {
	s := newStub(t)
	if s.Ended() {
		t.Fatal("a fresh player must not report the end")
	}
	if err := s.SeekTo(stubDuration); err != nil {
		t.Fatal(err)
	}
	if !s.Ended() {
		t.Fatalf("position %d of %d must count as ended", s.Position(), s.Duration())
	}
}

func TestStubPlayAfterEndRestarts(t *testing.T) {
	s := newStub(t)
	if err := s.SeekTo(stubDuration); err != nil {
		t.Fatal(err)
	}
	_ = s.Pause()
	if err := s.Play(); err != nil {
		t.Fatal(err)
	}
	if s.Paused() {
		t.Fatal("play at the end must leave the player playing")
	}
	if got := s.Position(); got > 500 {
		t.Fatalf("play at the end must restart at 0, position=%d", got)
	}
	if s.Ended() {
		t.Fatal("after replay the player must not still report the end")
	}
}

func TestStubSeekBackAfterEndKeepsPlayingFromThere(t *testing.T) {
	s := newStub(t)
	if err := s.SeekTo(stubDuration); err != nil {
		t.Fatal(err)
	}
	if err := s.SeekTo(5_000); err != nil {
		t.Fatal(err)
	}
	if s.Ended() {
		t.Fatal("seeking back must clear the ended state")
	}
	if err := s.Play(); err != nil {
		t.Fatal(err)
	}
	if got := s.Position(); got < 5_000 || got > 6_000 {
		t.Fatalf("seek back then play must continue from ~5000ms, got %d", got)
	}
}

func TestStubPositionClampsToDuration(t *testing.T) {
	s := newStub(t)
	_ = s.SeekTo(stubDuration * 3)
	if got := s.Position(); got != stubDuration {
		t.Fatalf("position=%d want clamped %d", got, stubDuration)
	}
}

// The controller must not restart panes that are not at their end when the user
// replays one pane.
func TestControllerPlayAllKeepsFinishedPanesReplayable(t *testing.T) {
	c := NewController()
	finished := newStub(t)
	_ = finished.SeekTo(stubDuration)
	_ = finished.Pause()
	other := newStub(t)
	_ = other.SeekTo(10_000)
	_ = other.Pause()
	c.Add(finished)
	c.Add(other)
	if err := c.PlayAll(); err != nil {
		t.Fatal(err)
	}
	if got := finished.Position(); got > 500 {
		t.Fatalf("finished pane must restart at 0, got %d", got)
	}
	if got := other.Position(); got < 10_000 || got > 11_000 {
		t.Fatalf("other pane must continue from its own position, got %d", got)
	}
}
