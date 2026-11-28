package ui

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"mvplayer/internal/history"
)

// The three inner pages ("打开视频", "历史", "设置") are one centred sheet drawn
// over the video area: no OS dialogs, the same palette, type sizes and controls
// as the toolbar. See .docs/design/ui-and-playback-fixes/variant-a-modal.html.

const (
	panelPad    float32 = 14
	panelHeader float32 = 44
	panelFooter float32 = 44
)

// panelHost owns the overlay: the dimmed scrim, the centred sheet and its
// lifecycle. It sits between the toolbar and the footer, so the scrim covers
// exactly the video area.
type panelHost struct {
	app    *App
	root   *fyne.Container
	scrim  *scrimWidget
	center *fyne.Container
	open   bool
}

func newPanelHost(app *App, stage fyne.CanvasObject) *panelHost {
	h := &panelHost{app: app}
	h.scrim = newScrim(h.hide)
	h.scrim.Hide()
	h.center = container.NewCenter()
	h.root = container.NewStack(stage, h.scrim, h.center)
	return h
}

func (h *panelHost) hide() {
	if !h.open {
		return
	}
	h.center.RemoveAll()
	h.center.Refresh()
	h.scrim.Hide()
	h.open = false
}

func (h *panelHost) show(shell fyne.CanvasObject, w, ht float32) {
	h.center.RemoveAll()
	h.center.Add(container.NewGridWrap(fyne.NewSize(w, ht), shell))
	h.center.Refresh()
	h.scrim.Show()
	h.open = true
}

// scrimWidget dims the video area and closes the sheet when tapped.
type scrimWidget struct {
	widget.BaseWidget
	rect  *canvas.Rectangle
	onTap func()
}

func newScrim(onTap func()) *scrimWidget {
	s := &scrimWidget{onTap: onTap}
	s.rect = canvas.NewRectangle(color.NRGBA{R: 0x0a, G: 0x0b, B: 0x0d, A: 0x99})
	s.ExtendBaseWidget(s)
	return s
}

func (s *scrimWidget) Tapped(*fyne.PointEvent) {
	if s.onTap != nil {
		s.onTap()
	}
}

func (s *scrimWidget) CreateRenderer() fyne.WidgetRenderer {
	return &scrimRenderer{s: s, objects: []fyne.CanvasObject{s.rect}}
}

type scrimRenderer struct {
	s       *scrimWidget
	objects []fyne.CanvasObject
}

func (r *scrimRenderer) Layout(size fyne.Size) { r.s.rect.Resize(size) }
func (r *scrimRenderer) MinSize() fyne.Size   { return fyne.NewSize(0, 0) }
func (r *scrimRenderer) Refresh()             { r.s.rect.Refresh() }
func (r *scrimRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}
func (r *scrimRenderer) Destroy() {}

// ---------------------------------------------------------------- shell helpers

func txt(s string, size float32, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	return t
}

// vcenter centres a control vertically inside a bar.
func vcenter(obj fyne.CanvasObject) *fyne.Container { return container.NewCenter(obj) }

// fixedHeight pins a block to an exact height (and passes the width through).
type fixedHeight struct{ h float32 }

func (f fixedHeight) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w := float32(0)
	if len(objs) > 0 {
		w = objs[0].MinSize().Width
	}
	return fyne.NewSize(w, f.h)
}

func (f fixedHeight) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(size.Width, size.Height))
	}
}

func fixedH(obj fyne.CanvasObject, h float32) *fyne.Container {
	return fyne.NewContainerWithLayout(fixedHeight{h: h}, obj)
}

// inset pads one object by explicit pixels (theme padding is 4, we need 14).
type insetLayout struct{ l, r, t, b float32 }

func (in insetLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.NewSize(0, 0)
	}
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+in.l+in.r, m.Height+in.t+in.b)
}

func (in insetLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(in.l, in.t))
		o.Resize(fyne.NewSize(size.Width-in.l-in.r, size.Height-in.t-in.b))
	}
}

func inset(obj fyne.CanvasObject, l, r, t, b float32) *fyne.Container {
	return fyne.NewContainerWithLayout(insetLayout{l: l, r: r, t: t, b: b}, obj)
}

// newPanelShell builds the framed sheet: 1px outline, 4px radius, header with
// title + subtitle + close, 1px rules, content and a footer.
func newPanelShell(title string, sub *canvas.Text, body, footer fyne.CanvasObject, onClose func()) fyne.CanvasObject {
	bg := canvas.NewRectangle(ColorPane)
	bg.CornerRadius = 4
	border := canvas.NewRectangle(color.Transparent)
	border.CornerRadius = 4
	border.StrokeColor = ColorLine
	border.StrokeWidth = 1

	titleText := txt(title, 13, ColorText)
	headLeft := container.NewCenter(container.NewHBox(titleText, sub))
	closeChip := newChip("✕", onClose)
	headerRow := container.NewBorder(nil, nil, headLeft, vcenter(closeChip), nil)
	ruleTop := canvas.NewRectangle(ColorLine)
	ruleBot := canvas.NewRectangle(ColorLine)
	header := container.NewBorder(nil, ruleTop, nil, nil,
		fixedH(inset(headerRow, panelPad, panelPad, 0, 10), panelHeader))
	foot := container.NewBorder(ruleBot, nil, nil, nil,
		fixedH(inset(footer, panelPad, panelPad, 10, 0), panelFooter))
	content := container.NewBorder(header, foot, nil, nil, body)
	return container.NewStack(bg, border, content)
}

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

	entry  history.Entry
	hover  bool
	onOpen func()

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
	when := "—"
	if e.UpdatedAt > 0 {
		when = time.Unix(e.UpdatedAt, 0).Format("01-02 15:04")
	}
	return fmt.Sprintf("上次看到 %s · %s", pos, when)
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
	if row.hover {
		row.bg.FillColor = color.NRGBA{R: 0x23, G: 0x26, B: 0x2a, A: 0xff}
	} else {
		row.bg.FillColor = color.Transparent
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

// ---------------------------------------------------------------- 打开视频

func (h *panelHost) showFiles() {
	a := h.app
	m := newPickerModel()

	sub := txt("", 11, ColorMuted)
	pathTxt := txt("", 12, ColorText)
	hintTxt := txt("只显示视频文件（.mkv .mp4 .webm .mov .avi）· 点名称勾选，点文件夹进入", 11, ColorMuted)
	selTxt := txt("", 11, ColorMuted)

	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	var openBtn *chipButton
	updateSummary := func() {
		free := 0
		for _, p := range a.panes {
			if p.Path == "" {
				free++
			}
		}
		n := len(m.chosen())
		sub.Text = fmt.Sprintf("已选 %d 个 · 还能放 %d 路", n, free)
		sub.Refresh()
		selTxt.Text = fmt.Sprintf("已选 %d 个", n)
		selTxt.Refresh()
		if openBtn != nil {
			if n > 0 {
				openBtn.SetText(fmt.Sprintf("打开选中 (%d)", n))
			} else {
				openBtn.SetText("打开选中")
			}
		}
	}
	var rebuild func()
	rebuild = func() {
		pathTxt.Text = breadcrumb(m.dir.Path())
		pathTxt.Refresh()
		list.RemoveAll()
		for _, e := range m.entries {
			entry := e
			if isDir(entry) {
				list.Add(newFileRow(entry.Name(), "—", pathModLabel(entry.Path()), true, false, func() {
					if m.navigate(entry) == nil {
						rebuild()
					}
				}))
				continue
			}
			picked := m.selected[entry.Path()]
			list.Add(newFileRow(shortName(entry.Path()), pathSizeLabel(entry.Path()), pathModLabel(entry.Path()), false, picked, func() {
				m.toggle(entry.Path())
				rebuild()
			}))
		}
		list.Refresh()
		updateSummary()
	}
	rebuild()

	upBtn := newChip("↑ 上一级", func() {
		if m.up() {
			rebuild()
		}
	})
	pathRow := container.NewBorder(nil, nil, vcenter(pathTxt), vcenter(upBtn), nil)
	pathBlock := container.NewBorder(nil, canvas.NewRectangle(ColorLine), nil, nil,
		fixedH(inset(pathRow, panelPad, panelPad, 8, 8), 34))
	header := newFileHeader()
	body := container.NewBorder(
		container.NewVBox(pathBlock, header),
		fixedH(inset(hintTxt, panelPad, panelPad, 6, 6), 26),
		nil, nil, scroll)

	cancel := newChip("取消", h.hide)
	openBtn = newChip("打开选中", func() {
		paths := m.chosen()
		if len(paths) == 0 {
			return
		}
		h.hide()
		for _, p := range paths {
			a.AddFile(p)
		}
	})
	openBtn.SetPrimary(true)
	footer := container.NewBorder(nil, nil, vcenter(selTxt), vcenter(container.NewHBox(cancel, openBtn)), nil)

	h.show(newPanelShell("打开视频", sub, body, footer, h.hide), 760, 480)
	updateSummary()
}

// ---------------------------------------------------------------- 历史

func (h *panelHost) showHistory() {
	a := h.app
	sub := txt("", 11, ColorMuted)

	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	var rebuild func()
	rebuild = func() {
		list.RemoveAll()
		entries := a.sortedHistory()
		sub.Text = fmt.Sprintf("共 %d 条", len(entries))
		sub.Refresh()
		if len(entries) == 0 {
			empty := txt("还没有播放记录", 12, ColorMuted)
			list.Add(container.NewCenter(container.NewPadded(empty)))
		}
		for _, e := range entries {
			entry := e
			list.Add(newHistoryRow(entry, func() {
				a.AddFile(entry.Path)
				h.hide()
			}))
		}
		list.Refresh()
	}
	rebuild()

	clearBtn := newChip("清除历史", func() {
		a.clearHistory()
		rebuild()
	})
	closeBtn := newChip("关闭", h.hide)
	footer := container.NewBorder(nil, nil, vcenter(clearBtn), vcenter(closeBtn), nil)

	h.show(newPanelShell("播放历史", sub, scroll, footer, h.hide), 620, 420)
}

// ---------------------------------------------------------------- 设置

func (h *panelHost) showSettings() {
	a := h.app
	sub := txt("改动立即生效", 11, ColorMuted)

	rates := widget.NewEntry()
	rates.SetText(joinList(a.settings.Rates))
	steps := widget.NewEntry()
	steps.SetText(joinList(a.settings.Steps))
	histSwitch := newToggleSwitch(a.settings.History, nil)

	form := container.NewVBox(
		settingsField("倍速列表", rates, "逗号分隔；出现在全局倍速与每路倍速下拉里", true),
		settingsField("跳转档位", steps, "逗号分隔；每路 HUD 的档位下拉与 ± 用它", true),
		settingsField("播放历史", container.NewHBox(histSwitch), "记录每个文件的播放位置，重开时从上次位置继续", false),
	)

	reset := newChip("恢复默认", func() {
		rates.SetText(joinList(defaultSettings.Rates))
		steps.SetText(joinList(defaultSettings.Steps))
		histSwitch.on = defaultSettings.History
		histSwitch.Refresh()
	})
	cancel := newChip("取消", h.hide)
	save := newChip("保存", func() {
		a.applySettings(Settings{
			Rates:   splitList(rates.Text),
			Steps:   splitList(steps.Text),
			History: histSwitch.on,
		})
		h.hide()
	})
	save.SetPrimary(true)
	footer := container.NewBorder(nil, nil, vcenter(reset), vcenter(container.NewHBox(cancel, save)), nil)

	h.show(newPanelShell("设置", sub, container.NewVScroll(form), footer, h.hide), 560, 380)
}

// settingsField is one labelled row of the settings sheet: key, control, hint.
func settingsField(key string, val fyne.CanvasObject, hint string, rule bool) fyne.CanvasObject {
	keyTxt := txt(key, 12, ColorMuted)
	block := container.NewVBox(
		keyTxt,
		fixedH(val, 28),
		txt(hint, 11, ColorMuted),
	)
	inner := inset(block, panelPad, panelPad, 8, 8)
	if !rule {
		return inner
	}
	return container.NewBorder(nil, canvas.NewRectangle(ColorLine), nil, nil, inner)
}

// ---------------------------------------------------------------- small helpers

func joinList(list []string) string {
	out := ""
	for i, s := range list {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

// breadcrumb turns a filesystem path into the sheet's "a › b › c" form.
func breadcrumb(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	parts := strings.Split(path, "/")
	out := parts[0]
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		out += " › " + p
	}
	return out
}

// pathSizeLabel renders a human file size ("2.1 GB") or "—" when unknown.
func pathSizeLabel(path string) string {
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return "—"
	}
	const unit = 1024
	size := float64(fi.Size())
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for size >= unit && i < len(units)-1 {
		size /= unit
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f %s", size, units[i])
	}
	return fmt.Sprintf("%.1f %s", size, units[i])
}

// pathModLabel renders the mtime as "01-02 15:04".
func pathModLabel(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return "—"
	}
	return fi.ModTime().Format("01-02 15:04")
}
