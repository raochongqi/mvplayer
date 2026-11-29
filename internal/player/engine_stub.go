//go:build !mpv

package player

import (
	"sync"
	"time"
)

// NewDefault returns the libmpv engine when built with `-tags mpv`, otherwise
// an in-memory stub so the UI can be built and tested without libmpv.
func NewDefault() (Player, error) { return &stub{}, nil }

type stub struct {
	mu      sync.Mutex
	path    string
	paused  bool
	rate    float64
	pos     int64
	started time.Time
	base    int64
	// closed mirrors the libmpv engine: after Close every method is a no-op
	// returning zero values, because a playback loop can still hold a pane
	// snapshot that names this player.
	closed bool
}

func (s *stub) Open(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.path, s.pos, s.base, s.paused, s.rate = path, 0, 0, false, 1
	s.started = time.Now()
	return nil
}
func (s *stub) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

// Play starts playback; when the stub already played to its end it restarts from
// 0, mirroring what the libmpv engine does with keep-open.
func (s *stub) Play() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	if s.current() >= stubDuration {
		s.pos, s.base = 0, 0
	}
	s.paused = false
	s.started = time.Now()
	return nil
}
func (s *stub) Pause() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	if !s.paused {
		s.pos = s.current()
		s.base = s.pos
	}
	s.paused = true
	return nil
}
func (s *stub) Paused() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	return s.paused
}

// Ended reports that the stub played to its (synthetic) duration.
func (s *stub) Ended() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	return s.current() >= stubDuration
}

func (s *stub) current() int64 {
	v := s.pos
	if !s.paused {
		v = s.base + int64(time.Since(s.started).Seconds()*1000*s.rate)
	}
	if v > stubDuration {
		v = stubDuration
	}
	if v < 0 {
		v = 0
	}
	return v
}
func (s *stub) SeekTo(ms int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	if ms < 0 {
		ms = 0
	}
	s.pos, s.base, s.started = ms, ms, time.Now()
	return nil
}
func (s *stub) Position() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0
	}
	return s.current()
}
func (s *stub) Duration() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0
	}
	return stubDuration
}

// stubDuration is the synthetic length of the in-memory engine (10 minutes).
const stubDuration int64 = 600_000

func (s *stub) SetRate(r float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.pos, s.base, s.started = s.current(), s.current(), time.Now()
	s.rate = ClampRate(r)
	return nil
}
func (s *stub) Rate() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0
	}
	return s.rate
}
