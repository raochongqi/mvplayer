package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
)

func TestShortcutSpacePausesAll(t *testing.T) {
	app, _ := newTestApp(t)
	for _, f := range testFiles()[:2] {
		app.AddFile(f)
	}
	app.onKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if !app.ctrl.Paused() {
		t.Fatal("space must pause all panes")
	}
	app.onKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if app.ctrl.Paused() {
		t.Fatal("second space must resume all panes")
	}
}

func TestShortcutArrowsSeekTenSeconds(t *testing.T) {
	app, _ := newTestApp(t)
	app.AddFile(testFiles()[0])
	pl := app.players[0]
	_ = pl.SeekTo(20_000)
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := pl.Position(); got < 29_500 || got > 30_500 {
		t.Fatalf("right arrow pos=%d want ~30000", got)
	}
	app.onKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if got := pl.Position(); got < 19_500 || got > 20_500 {
		t.Fatalf("left arrow pos=%d want ~20000", got)
	}
}

func TestPickerListsVideos(t *testing.T) {
	m := newPickerModel()
	if err := m.navigate(storage.NewFileURI(mediaDirPath())); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	if n := m.videoCount(); n < 4 {
		t.Fatalf("picker listed %d videos, want >=4", n)
	}
	for _, e := range m.entries {
		if isDir(e) && e.Name() == "" {
			t.Fatal("empty dir name")
		}
	}
	// ticking and unticking updates the selection set, and chosen() stays sorted
	m.toggle(testFiles()[1])
	m.toggle(testFiles()[0])
	got := m.chosen()
	if len(got) != 2 || got[0] > got[1] {
		t.Fatalf("chosen=%v want two sorted paths", got)
	}
	m.toggle(testFiles()[0])
	if got := m.chosen(); len(got) != 1 {
		t.Fatalf("chosen after untick=%v want 1", got)
	}
}
