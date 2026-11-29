package ui

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"mvplayer/internal/player"
)

// SeekBar is the thin draggable progress bar drawn above the pane HUD.
type SeekBar struct {
	widget.BaseWidget
	fraction float32
	onSeek   func(float32)
}

// NewSeekBar creates a bar at 0.
func NewSeekBar(onSeek func(float32)) *SeekBar {
	s := &SeekBar{onSeek: onSeek}
	s.ExtendBaseWidget(s)
	return s
}

// SetFraction moves the fill without firing onSeek.
func (s *SeekBar) SetFraction(f float32) {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	if s.fraction == f {
		return
	}
	s.fraction = f
	s.Refresh()
}

// Dragged maps the pointer to an absolute fraction.
func (s *SeekBar) Dragged(e *fyne.DragEvent) {
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(s)
	if w := s.Size().Width; w > 0 {
		s.SetFraction((e.Position.X - pos.X) / w)
	}
}

// DragEnd commits the seek.
func (s *SeekBar) DragEnd() {
	if s.onSeek != nil {
		s.onSeek(s.fraction)
	}
}

// Tapped also seeks (single click).
func (s *SeekBar) Tapped(e *fyne.PointEvent) {
	if w := s.Size().Width; w > 0 {
		s.SetFraction(e.Position.X / w)
	}
	if s.onSeek != nil {
		s.onSeek(s.fraction)
	}
}

func (s *SeekBar) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(ColorLine)
	fill := canvas.NewRectangle(ColorAccent)
	return &seekBarRenderer{s: s, track: track, fill: fill, objects: []fyne.CanvasObject{track, fill}}
}

type seekBarRenderer struct {
	s       *SeekBar
	track   *canvas.Rectangle
	fill    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *seekBarRenderer) Layout(size fyne.Size) {
	const h float32 = 3
	y := (size.Height - h) / 2
	r.track.Move(fyne.NewPos(0, y))
	r.track.Resize(fyne.NewSize(size.Width, h))
	r.fill.Move(fyne.NewPos(0, y))
	r.fill.Resize(fyne.NewSize(size.Width*r.s.fraction, h))
}

func (r *seekBarRenderer) MinSize() fyne.Size { return fyne.NewSize(40, 14) }
func (r *seekBarRenderer) Refresh() {
	r.fill.Resize(fyne.NewSize(r.s.Size().Width*r.s.fraction, 3))
	r.track.Refresh()
	r.fill.Refresh()
}
func (r *seekBarRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *seekBarRenderer) Destroy()                     {}

// Pane is one video cell: surface, file name, rate badge and HUD.
// It deliberately does not embed the container: Fyne renders embedded
// containers as opaque objects, so the stage positions Root instead.
type Pane struct {
	Root *fyne.Container

	Index int
	Path  string

	title    *widget.Label
	badge    *widget.Label
	timeLbl  *widget.Label
	seek     *SeekBar
	rateSel  *widget.Select
	stepSel  *widget.Select
	playBtn  *chipButton
	minusBtn *chipButton
	plusBtn  *chipButton
	surface  *canvas.Rectangle
	image    *canvas.Image
	onRemove func(*Pane)
	onRate   func(*Pane, float64)
	onStep   func(*Pane, int)
	onToggle func(*Pane)
	onNudge  func(*Pane, int64) // delta in milliseconds
	onSeekAt func(*Pane, float32)

	stepSeconds int
	baseRate    float64
	pendingSeek atomic.Int64
	pl          player.Player
	playing     bool

	// frame is the single pixel buffer this pane hands to Fyne. Reusing one
	// *image.RGBA (same pointer, same size) keeps the canvas from rebuilding its
	// texture for every video frame; a fresh image per frame is what made wide
	// panes flicker.
	frame       *image.RGBA
	rateSyncing bool

	// handoff is the single-slot gate between the render loop and the canvas.
	// It is held from "a decode is about to fill the engine buffer" until "the
	// canvas has copied that frame", so the decoder can never rewrite a buffer
	// while the copy is reading it. Without it a delayed copy read mpv's raw
	// rgb0 output (alpha byte 0) and handed the canvas a fully transparent
	// frame; the painter discards transparent pixels, which left the pane
	// background on screen — the reported single-video black flash.
	handoff atomic.Bool

	// frameEpoch counts how often this pane's content was replaced (Clear or
	// SetFile). The render loop samples it before decoding and the canvas side
	// re-reads it before copying, so a frame that was decoded for a file this
	// pane no longer holds is dropped instead of painted — one stale frame, and
	// the pane never shows the previous file once it has been unloaded. (The
	// decoded pixels themselves are a Go slice, so this is about showing the
	// right file, not about a read of freed memory.)
	frameEpoch atomic.Uint64

	// frameW/frameH is the pixel size the renderer must produce for this pane:
	// pane size × canvas scale, capped at 1080p (the GPU upscales the rest). It
	// is written from the UI thread (stage layout) and read by the render loop.
	frameW, frameH atomic.Int32
}

// SetFramePixelSize records the pixel size the next decoded frame must have.
func (p *Pane) SetFramePixelSize(w, h int) {
	p.frameW.Store(int32(w))
	p.frameH.Store(int32(h))
}

// FramePixelSize returns the pixel size the renderer must produce.
func (p *Pane) FramePixelSize() (int, int) {
	return int(p.frameW.Load()), int(p.frameH.Load())
}

// PaneOptions wires pane callbacks.
type PaneOptions struct {
	OnRemove func(*Pane)
	OnRate   func(*Pane, float64)
	OnStep   func(*Pane, int)
	OnToggle func(*Pane)
	OnNudge  func(*Pane, int64) // delta in milliseconds
}

// NewPane builds an empty pane.
func NewPane(index int, opts PaneOptions) *Pane {
	p := &Pane{
		Index:       index,
		stepSeconds: 10,
		baseRate:    1,
		onRemove:    opts.OnRemove,
		onRate:      opts.OnRate,
		onStep:      opts.OnStep,
		onToggle:    opts.OnToggle,
		onNudge:     opts.OnNudge,
	}
	p.title = widget.NewLabel("空位 · 拖入视频")
	p.title.TextStyle = fyne.TextStyle{Bold: false}
	p.badge = widget.NewLabel("1.0×")
	p.badge.TextStyle = fyne.TextStyle{Bold: true}
	p.timeLbl = widget.NewLabel("00:00:00 / 00:00:00")
	p.seek = NewSeekBar(func(f float32) { p.seekTo(f) })

	p.rateSel = widget.NewSelect(presetRates(), func(string) {})
	p.rateSel.SetSelected("1.0×")
	p.rateSel.OnChanged = func(s string) {
		if p.rateSyncing {
			return
		}
		if p.onRate != nil {
			if r, ok := parseRate(s); ok {
				p.onRate(p, r)
			}
		}
	}
	p.stepSel = widget.NewSelect([]string{"10s", "30s", "60s", "120s"}, func(s string) {
		if n, ok := parseStep(s); ok {
			p.stepSeconds = n
			if p.onStep != nil {
				p.onStep(p, n)
			}
		}
	})
	p.stepSel.SetSelected("10s")

	p.playBtn = newChip("Ⅱ", func() { p.toggle() })
	p.minusBtn = newChip("−", func() { p.nudge(-1) })
	p.plusBtn = newChip("＋", func() { p.nudge(1) })
	closeBtn := newChip("✕", func() {
		if p.onRemove != nil {
			p.onRemove(p)
		}
	})

	p.surface = canvas.NewRectangle(ColorPane)
	p.image = canvas.NewImageFromResource(nil)
	p.image.FillMode = canvas.ImageFillContain
	// The decoded frame is capped at 1080p; let the GPU stretch it to the pane
	// instead of having Fyne rescale it on the CPU for every paint.
	p.image.ScaleMode = canvas.ImageScaleFastest
	p.image.Hide()

	p.badge.TextStyle = fyne.TextStyle{Bold: true}

	topRow := container.NewHBox(chip(p.title, ColorChipBG), layoutSpacer(), chip(p.badge, ColorAccentWeak))
	stepBox := container.NewGridWrap(fyne.NewSize(56, 26), p.stepSel)
	rateBox := container.NewGridWrap(fyne.NewSize(62, 26), p.rateSel)
	hudRight := container.NewHBox(stepBox, p.minusBtn, p.playBtn, p.plusBtn, rateBox, closeBtn)
	hud := container.NewBorder(nil, nil, container.NewCenter(p.timeLbl), hudRight, p.seek)
	hudBox := container.NewStack(canvas.NewRectangle(ColorHUD), container.NewPadded(hud))
	overlay := container.NewBorder(topRow, hudBox, nil, nil, nil)
	p.Root = container.NewStack(p.surface, p.image, overlay)
	return p
}

// SetRateChoices replaces the speed dropdown entries.
func (p *Pane) SetRateChoices(list []string) {
	p.rateSel.Options = list
	p.rateSel.Refresh()
}

// SetStepChoices replaces the seek-step dropdown entries.
func (p *Pane) SetStepChoices(list []string) {
	p.stepSel.Options = list
	p.stepSel.Refresh()
}

// SetFile shows a file in this pane.
func (p *Pane) SetFile(path string) {
	p.Path = path
	p.title.SetText(shortName(path))
	p.title.Refresh()
	p.frameEpoch.Add(1)
}

// Clear empties the pane.
func (p *Pane) Clear() {
	p.Path = ""
	p.title.SetText("空位 · 拖入视频")
	p.badge.SetText("1.0×")
	p.timeLbl.SetText("00:00:00 / 00:00:00")
	p.seek.SetFraction(0)
	p.image.Hide()
	p.playing = false
	p.baseRate = 1
	p.pendingSeek.Store(0)
	p.playBtn.SetText("▶")
	p.SetBaseRateDisplay(1)
	p.frameEpoch.Add(1)
}

// SetProgress updates HUD time and bar (pos/dur in ms).
func (p *Pane) SetProgress(pos, dur int64) {
	text := fmt.Sprintf("%s / %s", clock(pos), clock(dur))
	if p.timeLbl.Text != text {
		p.timeLbl.SetText(text)
	}
	if dur > 0 {
		p.seek.SetFraction(float32(pos) / float32(dur))
	}
}

// SetRateBadge mirrors the effective rate.
func (p *Pane) SetRateBadge(r float64) {
	text := fmt.Sprintf("%.2f×", r)
	if p.badge.Text != text {
		p.badge.SetText(text)
	}
}

// SetPendingSeek asks the 5Hz loop to seek to pos as soon as the duration is
// known (history restore). Written from the UI thread, consumed by the ticker.
func (p *Pane) SetPendingSeek(pos int64) { p.pendingSeek.Store(pos) }

// takePendingSeek returns and clears the pending position.
func (p *Pane) takePendingSeek() int64 { return p.pendingSeek.Swap(0) }

// SetBaseRateDisplay reflects the pane's base rate in its own dropdown. It is
// called when the global speed changes, so the two controls cannot disagree.
// The option string is used as-is (the list is user editable), matched by value.
func (p *Pane) SetBaseRateDisplay(r float64) {
	for _, opt := range p.rateSel.Options {
		v, ok := parseRate(opt)
		if !ok || math.Abs(v-r) > 0.0001 {
			continue
		}
		if p.rateSel.Selected == opt {
			return
		}
		p.rateSyncing = true
		p.rateSel.SetSelected(opt)
		p.rateSyncing = false
		return
	}
}

// SetPlaying updates the play glyph.
func (p *Pane) SetPlaying(playing bool) {
	if p.playing == playing {
		return
	}
	p.playing = playing
	if playing {
		p.playBtn.SetText("Ⅱ")
	} else {
		p.playBtn.SetText("▶")
	}
}

// Image exposes the frame surface for the renderer.
func (p *Pane) Image() *canvas.Image { return p.image }

// beginHandoff claims this pane's frame handoff slot. It reports false while
// the previous frame is still on its way into the canvas: the render loop must
// then skip the pane for that tick instead of overwriting the buffer the copy
// is reading.
func (p *Pane) beginHandoff() bool { return p.handoff.CompareAndSwap(false, true) }

// endHandoff releases the slot: the frame either reached the canvas or the
// render attempt failed. Every path that claims the slot must release it, or
// that pane stops updating.
func (p *Pane) endHandoff() { p.handoff.Store(false) }

// SetFrame paints one decoded video frame.
//
// The frame is copied into a per-pane buffer that never changes address or size
// (until the pane itself is resized): Fyne uploads the pixels on every Refresh,
// and a brand-new image object each frame made the texture churn, which showed
// up as flicker on wide panes.
//
// Video pixels are always opaque. mpv's rgb0 output leaves the fourth byte at 0
// and that byte is not picture information; the canvas shader discards pixels
// whose alpha is near zero, so a transparent frame would blank the whole pane.
// Forcing alpha here means a torn copy can only ever look wrong, never vanish.
func (p *Pane) SetFrame(img image.Image) {
	if img == nil {
		return
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return
	}
	if p.frame == nil || p.frame.Rect.Dx() != b.Dx() || p.frame.Rect.Dy() != b.Dy() {
		p.frame = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	}
	if p.image.Image != p.frame {
		p.image.Image = p.frame
	}
	draw.Draw(p.frame, p.frame.Rect, img, b.Min, draw.Src)
	for i := 3; i < len(p.frame.Pix); i += 4 {
		p.frame.Pix[i] = 0xff
	}
	if !p.image.Visible() {
		p.image.Show()
	}
	p.image.Refresh()
}

func (p *Pane) toggle() {
	if p.onToggle != nil {
		p.onToggle(p)
	}
}

// nudge asks the app to step this pane by one of its own steps: dir is -1 for
// the "−" chip and +1 for "＋", and the delta is converted to milliseconds here
// so the receiving side never has to know the dropdown's unit.
func (p *Pane) nudge(dir int) {
	if p.onNudge != nil {
		p.onNudge(p, int64(dir)*stepMs(p.stepSeconds))
	}
}

func (p *Pane) seekTo(f float32) {
	if p.onSeekAt != nil {
		p.onSeekAt(p, f)
	}
}

// OnSeekAt is set by the app to perform an absolute seek.
func (p *Pane) SetSeekHandler(fn func(*Pane, float32)) { p.onSeekAt = fn }


// emptySlot is the dashed placeholder shown for a spare cell or an empty app.
type emptySlot struct {
	widget.BaseWidget
	label *widget.Label
	box   *canvas.Rectangle
}

func newEmptySlot() *emptySlot {
	e := &emptySlot{label: widget.NewLabel("空位 · 拖入视频")}
	e.label.Alignment = fyne.TextAlignCenter
	e.label.TextStyle = fyne.TextStyle{Italic: true}
	e.label.Importance = widget.LowImportance
	e.box = canvas.NewRectangle(ColorPane)
	e.box.StrokeColor = ColorLine
	e.box.StrokeWidth = 1
	e.box.CornerRadius = 4
	e.ExtendBaseWidget(e)
	return e
}

func (e *emptySlot) CreateRenderer() fyne.WidgetRenderer {
	return &emptyRenderer{e: e, objects: []fyne.CanvasObject{e.box, e.label}}
}

type emptyRenderer struct {
	e       *emptySlot
	objects []fyne.CanvasObject
}

func (r *emptyRenderer) Layout(size fyne.Size) {
	r.e.box.Resize(size)
	r.e.label.Resize(size)
	r.e.label.Move(fyne.NewPos(0, size.Height/2-8))
}
func (r *emptyRenderer) MinSize() fyne.Size { return fyne.NewSize(120, 80) }
func (r *emptyRenderer) Refresh() {
	r.e.box.FillColor = ColorPane
	r.e.box.Refresh()
	r.e.label.Refresh()
}
func (r *emptyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *emptyRenderer) Destroy()                     {}
