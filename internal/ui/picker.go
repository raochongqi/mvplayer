package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
)

// pickerModel is the state behind the "打开视频" panel: which directory is open,
// which entries it holds and which files are ticked. It intentionally has no
// widgets in it, so the browser logic stays testable without a canvas.
type pickerModel struct {
	dir      fyne.URI
	entries  []fyne.URI
	selected map[string]bool
}

var videoExts = map[string]bool{".mkv": true, ".mp4": true, ".webm": true, ".mov": true, ".avi": true}

// newPickerModel starts in the user's home directory.
func newPickerModel() *pickerModel {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	m := &pickerModel{dir: storage.NewFileURI(home), selected: map[string]bool{}}
	_ = m.navigate(m.dir)
	return m
}

// navigate lists dir (directories first, then video files, both by name).
func (m *pickerModel) navigate(dir fyne.URI) error {
	lister, err := storage.ListerForURI(dir)
	if err != nil {
		return err
	}
	items, err := lister.List()
	if err != nil {
		return err
	}
	var dirs, files []fyne.URI
	for _, it := range items {
		if strings.HasPrefix(it.Name(), ".") {
			continue
		}
		if isDir(it) {
			dirs = append(dirs, it)
			continue
		}
		if videoExts[strings.ToLower(filepath.Ext(it.Name()))] {
			files = append(files, it)
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].Name() < dirs[j].Name() })
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	m.entries = append(dirs, files...)
	m.dir = dir
	return nil
}

// up navigates to the parent directory, if there is one.
func (m *pickerModel) up() bool {
	parent, err := storage.Parent(m.dir)
	if err != nil || parent == nil {
		return false
	}
	return m.navigate(parent) == nil
}

// toggle flips the tick on one file.
func (m *pickerModel) toggle(path string) { m.selected[path] = !m.selected[path] }

// chosen returns the ticked paths in a stable order.
func (m *pickerModel) chosen() []string {
	out := make([]string, 0, len(m.selected))
	for p, on := range m.selected {
		if on {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// videoCount counts the video files in the current directory.
func (m *pickerModel) videoCount() int {
	n := 0
	for _, e := range m.entries {
		if !isDir(e) {
			n++
		}
	}
	return n
}

func isDir(u fyne.URI) bool {
	return u.Scheme() == "file" && u.Extension() == "" && dirExists(u.Path())
}

func dirExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
