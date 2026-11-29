//go:build cgo && mpv

package player

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeWav writes a short mono PCM WAV so Open() has a real container to demux.
// A generated file keeps the repository free of media binaries.
func writeWav(t *testing.T) string {
	t.Helper()
	const (
		rate    = 8000
		samples = rate / 2 // 0.5 s
	)
	data := make([]byte, samples*2)
	header := make([]byte, 44)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(36+len(data)))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16)
	binary.LittleEndian.PutUint16(header[20:22], 1)          // PCM
	binary.LittleEndian.PutUint16(header[22:24], 1)          // mono
	binary.LittleEndian.PutUint32(header[24:28], rate)       // sample rate
	binary.LittleEndian.PutUint32(header[28:32], rate*2)     // byte rate
	binary.LittleEndian.PutUint16(header[32:34], 2)          // block align
	binary.LittleEndian.PutUint16(header[34:36], 16)         // bits per sample
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], uint32(len(data)))

	path := filepath.Join(t.TempDir(), "tone.wav")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create wav: %v", err)
	}
	defer f.Close()
	if _, err := f.Write(header); err != nil {
		t.Fatalf("write header: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		t.Fatalf("write data: %v", err)
	}
	return path
}

// TestEngineMethodsAfterCloseReturn pins the invariant both playback loops depend
// on: a stale pane snapshot may call into a player that has already been closed,
// and that call must return instead of touching the destroyed mpv handle.
//
// Without the closed guard, mpv_get_property() on the freed handle held the
// engine mutex forever; the render loop then blocked on the same mutex and every
// pane stopped. The test fails by timeout rather than by a wrong value.
func TestEngineMethodsAfterCloseReturn(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	// Open + play so Close tears down a handle that has been driven, and honour
	// MVPLAYER_SAMPLE when a real container is available. The generated tone is
	// not something mpv reports a duration for, so the default path does not wait
	// for a load it would never see (that would just burn gate time silently).
	file := writeWav(t)
	if sample := os.Getenv("MVPLAYER_SAMPLE"); sample != "" {
		file = sample
	}
	if err := e.Open(file); err != nil {
		t.Fatalf("open: %v", err)
	}
	_ = e.Play()
	_, _ = e.RenderFrame(64, 64)
	if os.Getenv("MVPLAYER_SAMPLE") != "" {
		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) && e.Duration() <= 0 {
			time.Sleep(20 * time.Millisecond)
		}
		if e.Duration() <= 0 {
			t.Fatalf("MVPLAYER_SAMPLE %q never loaded", file)
		}
	}

	if err := e.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		if got := e.Position(); got != 0 {
			t.Errorf("Position after Close = %d, want 0", got)
		}
		if got := e.Duration(); got != 0 {
			t.Errorf("Duration after Close = %d, want 0", got)
		}
		if e.Paused() {
			t.Error("Paused after Close = true, want the zero value")
		}
		if e.Ended() {
			t.Error("Ended after Close = true, want the zero value")
		}
		if got := e.Rate(); got != 0 {
			t.Errorf("Rate after Close = %v, want 0", got)
		}
		if err := e.SeekTo(1000); err != nil {
			t.Errorf("SeekTo after Close = %v, want nil", err)
		}
		if err := e.SetRate(2); err != nil {
			t.Errorf("SetRate after Close = %v, want nil", err)
		}
		if err := e.Play(); err != nil {
			t.Errorf("Play after Close = %v, want nil", err)
		}
		if err := e.Pause(); err != nil {
			t.Errorf("Pause after Close = %v, want nil", err)
		}
		if img, ok := e.RenderFrame(64, 64); ok || img != nil {
			t.Errorf("RenderFrame after Close = (%v, %v), want (nil, false)", img, ok)
		}
		if err := e.Close(); err != nil {
			t.Errorf("second Close = %v, want nil", err)
		}
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a call after Close did not return: the engine touched a destroyed mpv handle and blocked, which is what freezes every pane")
	}
}
