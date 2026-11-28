package ui

import "fyne.io/fyne/v2"

// rootLayout is container.NewBorder without the theme padding.
//
// The approved design has the toolbar flush against the window edge (bar from
// y=0, 49px tall, 1px rule at the bottom) and the panes touching the window on
// the left, right and bottom. Fyne's border layout always insets its content by
// theme.Padding(), which pushed the whole shell in by 4px on every side and made
// the toolbar look like it floated.
type rootLayout struct {
	top    fyne.CanvasObject
	bottom fyne.CanvasObject
	center fyne.CanvasObject
}

func newRootLayout(top, bottom, center fyne.CanvasObject) *fyne.Container {
	return fyne.NewContainerWithLayout(&rootLayout{top: top, bottom: bottom, center: center},
		top, bottom, center)
}

func (l *rootLayout) bars() (topH, bottomH float32) {
	if l.top != nil {
		topH = l.top.MinSize().Height
	}
	if l.bottom != nil {
		bottomH = l.bottom.MinSize().Height
	}
	return topH, bottomH
}

func (l *rootLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	topH, bottomH := l.bars()
	min := fyne.NewSize(320, topH+bottomH)
	if l.center != nil {
		c := l.center.MinSize()
		if c.Width > min.Width {
			min.Width = c.Width
		}
		min.Height += c.Height
	}
	return min
}

func (l *rootLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	topH, bottomH := l.bars()
	if l.top != nil {
		l.top.Move(fyne.NewPos(0, 0))
		l.top.Resize(fyne.NewSize(size.Width, topH))
	}
	if l.bottom != nil {
		l.bottom.Move(fyne.NewPos(0, size.Height-bottomH))
		l.bottom.Resize(fyne.NewSize(size.Width, bottomH))
	}
	if l.center != nil {
		l.center.Move(fyne.NewPos(0, topH))
		l.center.Resize(fyne.NewSize(size.Width, size.Height-topH-bottomH))
	}
}
