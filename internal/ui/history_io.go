package ui

import (
	"fmt"
	"sort"
	"time"

	"mvplayer/internal/history"
)

// historySaveInterval is how often the play position is written while playing
// (UI-SPEC §5: every 5 seconds, on pause, on remove and on close).
const historySaveInterval = 5 * time.Second

func (a *App) historyEnabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings.History
}

// resumable reports whether a remembered position is worth restoring: a file
// that was left within the last few seconds of its end should start over instead
// of opening on a frozen last frame.
func resumable(e history.Entry) bool {
	if e.PositionMs <= 0 {
		return false
	}
	if e.DurationMs > 0 && e.PositionMs >= e.DurationMs-5000 {
		return false
	}
	return true
}

// recordPane stores one pane's current position. It is for the UI thread, where
// the pane's own fields are owned; the playback goroutines use recordHistory.
func (a *App) recordPane(p *Pane) {
	if !a.historyEnabled() || p.Path == "" || p.pl == nil {
		return
	}
	st, err := fileStat(p.Path)
	if err != nil {
		return
	}
	a.mu.Lock()
	a.hist.Put(history.Entry{
		Path:       p.Path,
		Size:       st.size,
		ModTime:    st.mtime,
		PositionMs: p.pl.Position(),
		DurationMs: p.pl.Duration(),
		UpdatedAt:  history.Now(),
	})
	a.mu.Unlock()
}

// recordHistory refreshes the in-memory store from the published pane snapshot.
// It runs on the tick goroutine, so it never reads Path/pl off a Pane: those are
// written by the UI thread (the race the review reproduced).
func (a *App) recordHistory() {
	if !a.historyEnabled() {
		return
	}
	active := a.activePanes()
	entries := make([]history.Entry, 0, len(active))
	for _, rp := range active {
		st, err := fileStat(rp.path)
		if err != nil {
			continue
		}
		entries = append(entries, history.Entry{
			Path:       rp.path,
			Size:       st.size,
			ModTime:    st.mtime,
			PositionMs: rp.pl.Position(),
			DurationMs: rp.pl.Duration(),
			UpdatedAt:  history.Now(),
		})
	}
	if len(entries) == 0 {
		return
	}
	a.mu.Lock()
	for _, e := range entries {
		a.hist.Put(e)
	}
	a.mu.Unlock()
}

// saveHistory writes the store to disk (pruning old entries).
func (a *App) saveHistory() {
	if !a.historyEnabled() {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.hist.Prune(200)
	_ = a.hist.Save(a.histPath)
}

// persistHistory is the close path: record everything, then write once.
func (a *App) persistHistory() {
	a.recordHistory()
	a.saveHistory()
}

// saveHistoryIfDue is the 5s write behind the playback loop.
func (a *App) saveHistoryIfDue(now time.Time) {
	if !a.historyEnabled() {
		return
	}
	if now.Sub(a.lastHistSave) < historySaveInterval {
		return
	}
	a.lastHistSave = now
	a.recordHistory()
	a.saveHistory()
}

func (a *App) refreshHistoryChip() {
	if a.histBtn == nil {
		return
	}
	a.mu.RLock()
	n := len(a.hist.Entries)
	a.mu.RUnlock()
	text := "≡ 历史"
	if n > 0 {
		text = fmt.Sprintf("≡ 历史 %d", n)
	}
	a.histBtn.SetText(text)
}

// clearHistory is the "清除历史" action: drop every entry and write it out.
func (a *App) clearHistory() {
	a.mu.Lock()
	a.hist.Clear()
	a.mu.Unlock()
	a.saveHistory()
	a.refreshHistoryChip()
}

// sortedHistory returns the remembered entries, most recent first.
func (a *App) sortedHistory() []history.Entry {
	a.mu.RLock()
	entries := make([]history.Entry, 0, len(a.hist.Entries))
	for _, e := range a.hist.Entries {
		entries = append(entries, e)
	}
	a.mu.RUnlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].UpdatedAt > entries[j].UpdatedAt })
	return entries
}
