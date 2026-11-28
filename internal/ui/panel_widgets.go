package ui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"mvplayer/internal/history"
)

// ---------------------------------------------------------------- file rows

// newFileHeader is the column caption row of the browser.
func newFileHeader() *fileRow {
	r := newFileRow("名称", "大小", "修改时间", false, false, nil)
	r.header = true
	r.nameTxt.TextSize = 11
	r.sizeTxt.TextSize = 11
	r.modTxt.TextSize = 11
	r.nameTxt.Color = ColorMuted
	return r
}

// fileRow is one line of the video browser: tick box, name, size, modified.
type fileRow struct {
	widget.BaseWidget

	name   string
	size   string
	mod    string
	dir    bool
	header bool
	picked bool
	hover  bool
	onTap  func()

	bg      *canvas.Rectangle
	accent  *canvas.Rectangle
	box     *canvas.Rectangle
	check   *canvas.Rectangle
	tri     *canvas.Text
	nameTxt *canvas.Text
	sizeTxt *canvas.Text
	modTxt  *canvas.Text
}

func newFileRow(name, size, mod string, dir, picked bool, onTap func()) *fileRow {
	r := &fileRow{name: name, size: size, mod: mod, dir: dir, picked: picked, onTap: onTap}
	r.bg = canvas.NewRectangle(color.Transparent)
	r.accent = canvas.NewRectangle(ColorAccent)
	r.accent.Hide()
	r.box = canvas.NewRectangle(color.Transparent)
	r.box.StrokeColor = color.NRGBA{R: 0x3a, G: 0x3f, B: 0x45, A: 0xff}
	r.box.StrokeWidth = 1
	r.check = canvas.NewRectangle(ColorAccent)
	r.check.Hide()
	r.tri = txt("▸", 12, ColorMuted)
	r.tri.Hide()
	r.nameTxt = txt(name, 12, ColorText)
	r.sizeTxt = txt(size, 11, ColorMuted)
	r.sizeTxt.Alignment = fyne.TextAlignTrailing
	r.modTxt = txt(mod, 11, ColorMuted)
	r.modTxt.Alignment = fyne.TextAlignTrailing
	if dir {
		r.nameTxt.Color = ColorMuted
		r.tri.Show()
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *fileRow) Tapped(*fyne.PointEvent) {
	if r.onTap != nil {
		r.onTap()
	}
}
func (r *fileRow) MouseIn(*fyne.PointEvent) { r.hover = true; r.Refresh() }
func (r *fileRow) MouseOut()               { r.hover = false; r.Refresh() }

func (r *fileRow) CreateRenderer() fyne.WidgetRenderer {
	return &fileRowRenderer{r: r, objects: []fyne.CanvasObject{
		r.bg, r.accent, r.box, r.check, r.tri, r.nameTxt, r.sizeTxt, r.modTxt,
	}}
}

type fileRowRenderer struct {
	r       *fileRow
	objects []fyne.CanvasObject
}

func (rr *fileRowRenderer) Layout(size fyne.Size) {
	row := rr.r
	row.bg.Resize(size)
	row.accent.Move(fyne.NewPos(0, 0))
	row.accent.Resize(fyne.NewSize(2, size.Height))
	const box, gap = 13, 9
	boxY := (size.Height - box) / 2
	row.box.Move(fyne.NewPos(panelPad, boxY))
	row.box.Resize(fyne.NewSize(box, box))
	row.check.Move(fyne.NewPos(panelPad+3, boxY+3))
	row.check.Resize(fyne.NewSize(box-6, box-6))
	row.tri.Move(fyne.NewPos(panelPad+2, (size.Height-14)/2))
	row.tri.Resize(fyne.NewSize(10, 14))

	nameX := panelPad + box + gap
	rightW := float32(92)
	sizeW := float32(74)
	row.modTxt.Move(fyne.NewPos(size.Width-panelPad-rightW, (size.Height-14)/2))
	row.modTxt.Resize(fyne.NewSize(rightW, 14))
	row.sizeTxt.Move(fyne.NewPos(size.Width-panelPad-rightW-sizeW-12, (size.Height-14)/2))
	row.sizeTxt.Resize(fyne.NewSize(sizeW, 14))
	nameW := size.Width - nameX - (rightW + sizeW + 2*panelPad + 12)
	if nameW < 20 {
		nameW = 20
	}
	row.nameTxt.Move(fyne.NewPos(nameX, (size.Height-16)/2))
	row.nameTxt.Resize(fyne.NewSize(nameW, 16))
}

func (rr *fileRowRenderer) MinSize() fyne.Size { return fyne.NewSize(240, 32) }

func (rr *fileRowRenderer) Refresh() {
	row := rr.r
	switch {
	case row.picked:
		row.bg.FillColor = ColorAccentWeak
		row.accent.Show()
	case row.hover:
		row.bg.FillColor = color.NRGBA{R: 0x23, G: 0x26, B: 0x2a, A: 0xff}
		row.accent.Hide()
	default:
		row.bg.FillColor = color.Transparent
		row.accent.Hide()
	}
	switch {
	case row.header:
		row.box.Hide()
		row.check.Hide()
		row.tri.Hide()
	case row.dir:
		row.box.Hide()
		row.check.Hide()
	case row.picked:
		row.box.Show()
		row.box.StrokeColor = ColorAccent
		row.check.Show()
	default:
		row.box.Show()
		row.box.StrokeColor = color.NRGBA{R: 0x3a, G: 0x3f, B: 0x45, A: 0xff}
		row.check.Hide()
	}
	row.bg.Refresh()
	row.accent.Refresh()
	row.box.Refresh()
	row.check.Refresh()
	row.tri.Refresh()
	row.nameTxt.Refresh()
	row.sizeTxt.Refresh()
	row.modTxt.Refresh()
}

func (rr *fileRowRenderer) Objects() []fyne.CanvasObject { return rr.objects }
func (rr *fileRowRenderer) Destroy()                     {}

// ---------------------------------------------------------------- history row

// historyRow is one remembered file: name, position, time and a 继续 button.
type historyRow struct {
	widget.BaseWidget

	entry   history.Entry
	hover   bool
	current bool
	onOpen  func()

	bg      *canvas.Rectangle
	accent  *canvas.Rectangle
	rule    *canvas.Rectangle
	nameTxt *canvas.Text
	subTxt  *canvas.Text
	goBtn   *chipButton
}

func newHistoryRow(e history.Entry, onOpen func()) *historyRow {
	r := &historyRow{entry: e, onOpen: onOpen}
	r.bg = canvas.NewRectangle(color.Transparent)
	r.accent = canvas.NewRectangle(ColorAccent)
	r.accent.Hide()
	r.rule = canvas.NewRectangle(ColorLine)
	r.nameTxt = txt(shortName(e.Path), 12, ColorText)
	r.subTxt = txt(historySubtitle(e), 11, ColorMuted)
	r.goBtn = newChip("继续", func() {
		if r.onOpen != nil {
			r.onOpen()
		}
	})
	r.ExtendBaseWidget(r)
	return r
}

func historySubtitle(e history.Entry) string {
	pos := clock(e.PositionMs)
	if e.DurationMs > 0 {
		pos += " / " + clock(e.DurationMs)
	}
	return fmt.Sprintf("上次看到 %s · %s", pos, relativeTime(e.UpdatedAt))
}

// relativeTime renders a timestamp the way the mock does: 今天/昨天 for recent
// entries, M-D for older ones.
func relativeTime(unix int64) string {
	if unix <= 0 {
		return "—"
	}
	t := time.Unix(unix, 0)
	now := time.Now()
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	switch {
	case !t.Before(today):
		return "今天 " + t.Format("15:04")
	case !t.Before(today.AddDate(0, 0, -1)):
		return "昨天 " + t.Format("15:04")
	default:
		return t.Format("01-02 15:04")
	}
}

// SetCurrent marks the row whose file is open in a pane.
func (r *historyRow) SetCurrent(on bool) {
	r.current = on
	r.Refresh()
}

func (r *historyRow) Tapped(*fyne.PointEvent) {
	if r.onOpen != nil {
		r.onOpen()
	}
}
func (r *historyRow) MouseIn(*fyne.PointEvent) { r.hover = true; r.Refresh() }
func (r *historyRow) MouseOut()               { r.hover = false; r.Refresh() }

func (r *historyRow) CreateRenderer() fyne.WidgetRenderer {
	return &historyRowRenderer{r: r, objects: []fyne.CanvasObject{r.bg, r.rule, r.accent, r.nameTxt, r.subTxt, r.goBtn}}
}

type historyRowRenderer struct {
	r       *historyRow
	objects []fyne.CanvasObject
}

func (rr *historyRowRenderer) Layout(size fyne.Size) {
	row := rr.r
	row.bg.Resize(size)
	row.accent.Resize(fyne.NewSize(2, size.Height))
	btnW := row.goBtn.MinSize().Width
	row.goBtn.Move(fyne.NewPos(size.Width-panelPad-btnW, (size.Height-26)/2))
	row.goBtn.Resize(fyne.NewSize(btnW, 26))
	row.rule.Move(fyne.NewPos(0, size.Height-1))
	row.rule.Resize(fyne.NewSize(size.Width, 1))
	row.nameTxt.Move(fyne.NewPos(1+panelPad, 11))
	row.nameTxt.Resize(fyne.NewSize(size.Width-2*panelPad-btnW-8, 16))
	row.subTxt.Move(fyne.NewPos(1+panelPad, 31))
	row.subTxt.Resize(fyne.NewSize(size.Width-2*panelPad-btnW-8, 14))
}

func (rr *historyRowRenderer) MinSize() fyne.Size { return fyne.NewSize(320, 56) }

func (rr *historyRowRenderer) Refresh() {
	row := rr.r
	switch {
	case row.current:
		row.bg.FillColor = ColorAccentWeak
		row.accent.Show()
		row.goBtn.SetPrimary(true)
	case row.hover:
		row.bg.FillColor = color.NRGBA{R: 0x23, G: 0x26, B: 0x2a, A: 0xff}
		row.accent.Hide()
		row.goBtn.SetPrimary(false)
	default:
		row.bg.FillColor = color.Transparent
		row.accent.Hide()
		row.goBtn.SetPrimary(false)
	}
	row.bg.Refresh()
	row.rule.Refresh()
	row.accent.Refresh()
	row.nameTxt.Refresh()
	row.subTxt.Refresh()
}

func (rr *historyRowRenderer) Objects() []fyne.CanvasObject { return rr.objects }
func (rr *historyRowRenderer) Destroy()                     {}

// ---------------------------------------------------------------- toggle

// toggleSwitch is the on/off control of the settings sheet (Fyne has no switch).
type toggleSwitch struct {
	widget.BaseWidget
	on       bool
	onChange func(bool)
}

func newToggleSwitch(on bool, onChange func(bool)) *toggleSwitch {
	t := &toggleSwitch{on: on, onChange: onChange}
	t.ExtendBaseWidget(t)
	return t
}

func (t *toggleSwitch) Tapped(*fyne.PointEvent) {
	t.on = !t.on
	t.Refresh()
	if t.onChange != nil {
		t.onChange(t.on)
	}
}

func (t *toggleSwitch) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(ColorAccent)
	track.CornerRadius = 10
	knob := canvas.NewRectangle(color.NRGBA{R: 0x0f, G: 0x10, B: 0x12, A: 0xff})
	knob.CornerRadius = 8
	return &toggleRenderer{t: t, track: track, knob: knob, objects: []fyne.CanvasObject{track, knob}}
}

type toggleRenderer struct {
	t       *toggleSwitch
	track   *canvas.Rectangle
	knob    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *toggleRenderer) Layout(size fyne.Size) {
	// The switch keeps its 36x20 shape no matter what box it is placed in.
	const w, h = float32(36), float32(20)
	ox := (size.Width - w) / 2
	oy := (size.Height - h) / 2
	r.track.Move(fyne.NewPos(ox, oy))
	r.track.Resize(fyne.NewSize(w, h))
	r.knob.Resize(fyne.NewSize(h-4, h-4))
	x := ox + 2
	if r.t.on {
		x = ox + w - h + 2
	}
	r.knob.Move(fyne.NewPos(x, oy+2))
}

func (r *toggleRenderer) MinSize() fyne.Size { return fyne.NewSize(36, 20) }

func (r *toggleRenderer) Refresh() {
	if r.t.on {
		r.track.FillColor = ColorAccent
	} else {
		r.track.FillColor = color.NRGBA{R: 0x3a, G: 0x3f, B: 0x45, A: 0xff}
	}
	r.track.Refresh()
	r.knob.Refresh()
}

func (r *toggleRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *toggleRenderer) Destroy()                     {}

