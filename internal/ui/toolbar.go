package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// toolbar lays its three groups out on one strict horizontal line: every item
// is centred vertically, the left group hugs the left edge, the right group the
// right edge and the middle group is centred on the window. Fyne's HBox
// top-aligns children, which is what made the toolbar look crooked.
//
// The bar is 49px tall and ends with a 1px rule, exactly as in the approved
// design (approved.png: bar from y=0, rule at y≈49, panes from y=50).
type toolbar struct {
	widget.BaseWidget

	left  []fyne.CanvasObject
	mid   []fyne.CanvasObject
	right []fyne.CanvasObject

	bg   *canvas.Rectangle
	rule *canvas.Rectangle
}

// NewToolbar builds the bar; items keep their own MinSize, so wrap fixed-width
// widgets (selects) in a GridWrap before passing them in.
func NewToolbar(left, mid, right []fyne.CanvasObject) *toolbar {
	t := &toolbar{left: left, mid: mid, right: right}
	t.bg = canvas.NewRectangle(ColorChrome)
	t.rule = canvas.NewRectangle(ColorLine)
	t.ExtendBaseWidget(t)
	return t
}

const (
	toolbarHeight float32 = 49
	toolbarPad    float32 = 12
	toolbarGap    float32 = 8
)

func (t *toolbar) CreateRenderer() fyne.WidgetRenderer {
	objs := []fyne.CanvasObject{t.bg, t.rule}
	objs = append(objs, t.left...)
	objs = append(objs, t.mid...)
	objs = append(objs, t.right...)
	return &toolbarRenderer{t: t, objects: objs}
}

type toolbarRenderer struct {
	t       *toolbar
	objects []fyne.CanvasObject
}

func groupWidth(items []fyne.CanvasObject) (w, h float32) {
	for i, o := range items {
		m := o.MinSize()
		if i > 0 {
			w += toolbarGap
		}
		w += m.Width
		if m.Height > h {
			h = m.Height
		}
	}
	return w, h
}

// centreY is the shared vertical centre of every item: the row above the 1px
// rule. Deriving it once is what keeps the text baselines of chips, labels and
// selects on the same line.
func centreY(size fyne.Size, h float32) float32 {
	return (size.Height - 1 - h) / 2
}

func (r *toolbarRenderer) Layout(size fyne.Size) {
	r.t.bg.Resize(size)
	r.t.rule.Move(fyne.NewPos(0, size.Height-1))
	r.t.rule.Resize(fyne.NewSize(size.Width, 1))

	midW, _ := groupWidth(r.t.mid)
	// middle group centred on the window
	x := (size.Width - midW) / 2
	for i, o := range r.t.mid {
		m := o.MinSize()
		if i > 0 {
			x += toolbarGap
		}
		o.Resize(fyne.NewSize(m.Width, m.Height))
		o.Move(fyne.NewPos(x, centreY(size, m.Height)))
		x += m.Width
	}
	// left group
	x = toolbarPad
	for i, o := range r.t.left {
		m := o.MinSize()
		if i > 0 {
			x += toolbarGap
		}
		o.Resize(fyne.NewSize(m.Width, m.Height))
		o.Move(fyne.NewPos(x, centreY(size, m.Height)))
		x += m.Width
	}
	// right group, laid out right-to-left
	x = size.Width - toolbarPad
	for i := len(r.t.right) - 1; i >= 0; i-- {
		o := r.t.right[i]
		m := o.MinSize()
		x -= m.Width
		o.Resize(fyne.NewSize(m.Width, m.Height))
		o.Move(fyne.NewPos(x, centreY(size, m.Height)))
		x -= toolbarGap
	}
}

func (r *toolbarRenderer) MinSize() fyne.Size { return fyne.NewSize(320, toolbarHeight) }

func (r *toolbarRenderer) Refresh() {
	r.t.bg.FillColor = ColorChrome
	r.t.bg.Refresh()
	r.t.rule.FillColor = ColorLine
	r.t.rule.Refresh()
	for _, o := range r.objects {
		o.Refresh()
	}
}

func (r *toolbarRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *toolbarRenderer) Destroy()                     {}
