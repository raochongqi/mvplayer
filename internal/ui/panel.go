package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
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
	// files is set while the browser sheet is open, so tests (and the view
	// itself) can drive the model without reaching into widget internals.
	files *filesPanelState
}

// filesPanelState is the browser sheet's live state.
type filesPanelState struct {
	model   *pickerModel
	rebuild func()
	openBtn *chipButton
	footer  *canvas.Text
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
	h.files = nil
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

// fixedWidth pins a block to an exact width (the settings label column).
type fixedWidth struct{ w float32 }

func (f fixedWidth) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := float32(0)
	if len(objs) > 0 {
		h = objs[0].MinSize().Height
	}
	return fyne.NewSize(f.w, h)
}

func (f fixedWidth) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(size.Width, size.Height))
	}
}

func fixedW(obj fyne.CanvasObject, w float32) *fyne.Container {
	return fyne.NewContainerWithLayout(fixedWidth{w: w}, obj)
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

