package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"mvplayer/internal/history"
	"mvplayer/internal/layout"
	"mvplayer/internal/player"
)

// App wires the window, controls and players together.
type App struct {
	fyneApp fyne.App
	win     fyne.Window
	stage   *Stage
	ctrl    *player.Controller
	panes   []*Pane
	players []player.Player

	hist     *history.Store
	histPath string

	overlay     float64
	overlayStep float64
	globalStep  int
	layoutBtns  map[layout.Layout]*layoutButton
	layoutBox   *fyne.Container
	pauseBtn    *chipButton
	histBtn     *chipButton
	speedSel    *widget.Select
	stepSel     *widget.Select
	overlaySel  *widget.Select
	valueChip   *chipButton
	panel       *panelHost
	root        *fyne.Container
	statusLbl   *widget.Label
	factory     func() (player.Player, error)
	settings    Settings
	settingsPath string
	lastHistSave time.Time
	stop        chan struct{}
	stopOnce    sync.Once

	// mu guards everything the playback goroutines read: the published pane
	// list, the settings snapshot and the history store.
	mu     sync.RWMutex
	active []renderPane

	// holdMu guards the held-arrow repeat: dir is -1 for ← and +1 for →, ticks
	// counts the jumps issued by the current hold, stop closes the repeat loop.
	// holdDelay is holdEvery in production; tests shorten it. holdEnabled is
	// false when the driver cannot report key-up (Fyne's test canvas).
	holdMu      sync.Mutex
	holdDir     int64
	holdTicks   int
	holdStop    chan struct{}
	holdDelay   time.Duration
	holdEnabled bool
	// onRepeat, when set, runs after every repeat jump. Tests use it to count
	// the cadence without reading player state from another goroutine.
	onRepeat func(dir int64)
}

func New(a fyne.App, w fyne.Window, histPath string) *App {
	app := &App{
		fyneApp:     a,
		win:         w,
		stage:       NewStage(),
		ctrl:        player.NewController(),
		hist:        history.New(),
		histPath:    histPath,
		overlay:     0,
		overlayStep: 0.25,
		globalStep:  10,
		layoutBtns:  map[layout.Layout]*layoutButton{},
		stop:        make(chan struct{}),
		factory:     player.NewDefault,
		holdDelay:   holdEvery,
	}
	if s, err := history.Load(histPath); err == nil {
		app.hist = s
	}
	app.settingsPath = filepath.Join(filepath.Dir(histPath), "settings.json")
	app.settings = LoadSettings(app.settingsPath)
	for i := 0; i < 4; i++ {
		pane := NewPane(i, PaneOptions{
			OnRemove: app.removePane,
			OnRate:   app.setPaneRate,
			OnStep:   func(p *Pane, n int) {},
			OnToggle: app.togglePane,
			OnNudge:  app.nudgePane,
		})
		pane.SetSeekHandler(app.seekPaneAbsolute)
		pane.SetRateChoices(app.settings.rateChoices())
		pane.SetStepChoices(app.settings.stepChoices())
		app.panes = append(app.panes, pane)
	}
	app.stage.SetPanes(app.panes)
	app.stage.SetLayout(layout.One)
	app.panel = newPanelHost(app, app.stage)
	app.lastHistSave = time.Now()

	// Fyne insets window content by theme.Padding() unless the window says
	// otherwise; the approved design has the bar and panes flush with the edge.
	w.SetPadded(false)
	app.root = newRootLayout(app.buildToolbar(), app.buildFooter(), app.panel.root)
	w.SetContent(app.root)
	w.SetOnDropped(app.onDropped)
	w.Canvas().SetOnTypedKey(app.onKey)
	if c, ok := w.Canvas().(desktop.Canvas); ok {
		c.SetOnKeyUp(app.onKeyUp)
		app.holdEnabled = true
	}
	a.Lifecycle().SetOnExitedForeground(app.stopHold)
	w.SetCloseIntercept(func() {
		app.persistHistory()
		w.Close()
	})
	app.refreshHistoryChip()
	return app
}

func (a *App) buildToolbar() fyne.CanvasObject {
	openBtn := newChip("＋ 打开视频", a.openDialog)
	openBtn.SetPrimary(true)
	a.histBtn = newChip("≡ 历史", a.showHistory)

	a.layoutBox = container.NewHBox()
	for _, l := range layout.All {
		l := l
		b := newLayoutButton(l, func() { a.setLayout(l) })
		a.layoutBtns[l] = b
		a.layoutBox.Add(b)
	}

	prevBtn := newChip("«", func() { a.stepAll(-1) })
	nextBtn := newChip("»", func() { a.stepAll(1) })
	a.stepSel = widget.NewSelect([]string{"10s", "30s", "60s", "120s"}, func(s string) {
		if n, ok := parseStep(s); ok {
			a.globalStep = n
		}
	})
	a.stepSel.SetSelected("10s")
	a.pauseBtn = newChip("Ⅱ 全部暂停", a.toggleAll)

	a.speedSel = widget.NewSelect(presetRates(), func(s string) {
		if r, ok := parseRate(s); ok {
			a.setAllRates(r)
		}
	})
	a.speedSel.SetSelected("1.0×")

	minusBtn := newChip("−", func() { a.nudgeAllRates(-a.overlayStep) })
	plusBtn := newChip("＋", func() { a.nudgeAllRates(a.overlayStep) })
	a.overlaySel = widget.NewSelect([]string{"0.1", "0.25", "0.5", "1.0"}, func(s string) {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			a.overlayStep = v
		}
	})
	a.overlaySel.SetSelected("0.25")
	a.valueChip = newChip(overlayLabel(a.overlay), nil)
	a.valueChip.SetAccentFill(true)

	settingsBtn := newChip("⚙", a.showSettings)

	sep := canvas.NewRectangle(ColorLine)
	sep.SetMinSize(fyne.NewSize(1, 22))
	leftItems := []fyne.CanvasObject{openBtn, a.histBtn, sep, a.layoutBox}
	midItems := []fyne.CanvasObject{
		widget.NewLabel("全局"), prevBtn,
		container.NewGridWrap(fyne.NewSize(58, 26), a.stepSel), nextBtn, a.pauseBtn,
	}
	rightItems := []fyne.CanvasObject{
		widget.NewLabel("全局倍速"), container.NewGridWrap(fyne.NewSize(66, 26), a.speedSel),
		widget.NewLabel("叠加"), minusBtn,
		container.NewGridWrap(fyne.NewSize(54, 26), a.overlaySel), plusBtn,
		a.valueChip, settingsBtn,
	}
	return NewToolbar(leftItems, midItems, rightItems)
}

func (a *App) buildFooter() fyne.CanvasObject {
	a.statusLbl = widget.NewLabel("0 路 · 叠加 +0.00×")
	hint := widget.NewLabel("空格 全局暂停　←/→ 全局 ±10s　拖动中缝调整布局")
	row := container.NewBorder(nil, nil, a.statusLbl, hint)
	return container.NewStack(canvas.NewRectangle(ColorChrome), container.NewPadded(row))
}

// Start restores the window size, starts the playback loops and shows the window.
//
// The loops live here rather than in New() so tests can drive the app
// synchronously: Fyne's test driver runs fyne.Do inline on the calling goroutine,
// which would make an early render loop race with the test itself.
func (a *App) Start() {
	a.refreshLayoutButtons()
	go a.tick()
	go a.renderLoop()
	a.win.ShowAndRun()
}

func (a *App) openDialog() {
	a.panel.showFiles()
}

// AddFile adds one video to the first empty pane.
func (a *App) AddFile(path string) {
	idx := -1
	for i, p := range a.panes {
		if p.Path == "" {
			idx = i
			break
		}
	}
	if idx < 0 {
		dialog.ShowInformation("已是 4 路", "请先移除一路再打开新文件。", a.win)
		return
	}
	eng, err := a.factory()
	if err != nil {
		dialog.ShowError(fmt.Errorf("创建播放器失败：%w", err), a.win)
		return
	}
	if err := eng.Open(path); err != nil {
		dialog.ShowError(fmt.Errorf("打开失败：%w", err), a.win)
		return
	}
	a.players = append(a.players, eng)
	a.ctrl.Add(eng)
	pane := a.panes[idx]
	pane.pl = eng
	pane.SetFile(path)
	pane.SetPlaying(true)
	a.applyRate(pane)
	if st, err := fileStat(path); err == nil {
		a.mu.RLock()
		e, known := a.hist.Get(path, st.size, st.mtime)
		a.mu.RUnlock()
		switch {
		case known && resumable(e):
			pane.SetPendingSeek(e.PositionMs)
		case known:
			// A file that was left at its end starts over instead of opening on
			// the last frame; the entry itself is left untouched.
		case a.historyEnabled():
			// List a never-seen file in the history panel right away.
			a.mu.Lock()
			a.hist.Put(history.Entry{
				Path:       path,
				Size:       st.size,
				ModTime:    st.mtime,
				DurationMs: eng.Duration(),
				UpdatedAt:  history.Now(),
			})
			a.mu.Unlock()
		}
	}
	_ = eng.Play()
	a.stage.SetPanes(a.visiblePanes())
	a.relayoutForCount()
	a.refreshLayoutButtons()
	a.refreshHistoryChip()
	a.refreshRateUI()
	a.publishPanes()
}

// visiblePanes returns the filled panes in display order. The stage must only
// receive those: slicing a.panes[:n] would drop later filled panes whenever an
// earlier slot was emptied.
func (a *App) visiblePanes() []*Pane {
	out := make([]*Pane, 0, 4)
	for _, p := range a.panes {
		if p.Path != "" {
			out = append(out, p)
		}
	}
	return out
}

func (a *App) countPanes() int {
	n := 0
	for _, p := range a.panes {
		if p.Path != "" {
			n++
		}
	}
	if n < 1 {
		n = 1
	}
	return n
}

func (a *App) relayoutForCount() {
	n := a.countPanes()
	if !layout.ValidFor(a.stage.Layout(), n) {
		a.stage.SetLayout(layout.DefaultFor(n))
		a.refreshLayoutButtons()
	}
}

func (a *App) setLayout(l layout.Layout) {
	if !layout.ValidFor(l, a.countPanes()) {
		return
	}
	a.stage.SetLayout(l)
	a.refreshLayoutButtons()
}

func (a *App) refreshLayoutButtons() {
	n := a.countPanes()
	cur := a.stage.Layout()
	for l, b := range a.layoutBtns {
		b.SetEnabled(layout.ValidFor(l, n))
		b.SetActive(l == cur)
	}
}

// removePane unloads one pane. The pane leaves the published snapshot *before*
// its engine is destroyed: the playback loops work from a copy of that snapshot
// and call into every player in it, and a call that lands after Close must not
// reach a destroyed mpv handle — that is what froze every pane.
func (a *App) removePane(p *Pane) {
	a.recordPane(p)
	p.Clear()
	a.publishPanes()
	if p.pl != nil {
		pl := p.pl
		p.pl = nil
		a.ctrl.RemoveAt(a.playerIndex(pl))
		for i, q := range a.players {
			if q == pl {
				a.players = append(a.players[:i], a.players[i+1:]...)
				break
			}
		}
		_ = pl.Close()
	}
	a.stage.SetPanes(a.visiblePanes())
	a.relayoutForCount()
	a.refreshLayoutButtons()
	a.saveHistory()
	a.refreshHistoryChip()
	a.refreshRateUI()
}

func (a *App) playerIndex(pl player.Player) int {
	for i, q := range a.players {
		if q == pl {
			return i
		}
	}
	return -1
}

func (a *App) setPaneRate(p *Pane, rate float64) {
	p.baseRate = rate
	a.applyRate(p)
	a.refreshRateUI()
}

// applyRate pushes clamp(base+overlay) to the engine and the badge.
func (a *App) applyRate(p *Pane) {
	p.SetBaseRateDisplay(p.baseRate)
	if p.pl == nil {
		return
	}
	eff := effectiveRate(p.baseRate, a.overlay)
	_ = p.pl.SetRate(eff)
	p.SetRateBadge(eff)
}

func (a *App) togglePane(p *Pane) {
	if p.pl == nil {
		return
	}
	if p.pl.Paused() {
		_ = p.pl.Play()
	} else {
		_ = p.pl.Pause()
		a.recordPane(p)
		a.saveHistory()
	}
}

func (a *App) nudgePane(p *Pane, deltaMs int64) {
	if p.pl == nil {
		return
	}
	target := p.pl.Position() + deltaMs
	if target < 0 {
		target = 0
	}
	if d := p.pl.Duration(); d > 0 && target > d {
		target = d
	}
	_ = p.pl.SeekTo(target)
}

func (a *App) seekPaneAbsolute(p *Pane, f float32) {
	if p.pl == nil {
		return
	}
	if d := p.pl.Duration(); d > 0 {
		_ = p.pl.SeekTo(int64(float32(d) * f))
	}
}

func (a *App) indexOf(p *Pane) int {
	for i, q := range a.panes {
		if q == p {
			return i
		}
	}
	return -1
}

func (a *App) toggleAll() {
	paused, _ := a.ctrl.ToggleAll()
	if paused {
		a.pauseBtn.SetText("▶ 全部播放")
		a.recordHistory()
		a.saveHistory()
	} else {
		a.pauseBtn.SetText("Ⅱ 全部暂停")
	}
}

func (a *App) seekAll(ms int64) { _ = a.ctrl.SeekAll(ms) }

// stepAll moves every pane by one step of the global dropdown: dir is -1 for
// « and +1 for ». The step is converted to milliseconds by stepMs, the same
// conversion the per-pane chips use.
func (a *App) stepAll(dir int) { a.seekAll(int64(dir) * stepMs(a.globalStep)) }

func (a *App) setAllRates(r float64) {
	for _, p := range a.panes {
		if p.Path != "" {
			p.baseRate = r
			a.applyRate(p)
		}
	}
	a.refreshRateUI()
}

func (a *App) nudgeAllRates(delta float64) {
	a.setOverlay(a.overlay + delta)
}

func clampOverlay(v float64) float64 {
	if v > 7.5 {
		return 7.5
	}
	if v < -0.5 {
		return -0.5
	}
	return v
}

// rateLists renders the base and effective rate lists for the status bar.
func (a *App) rateLists() (string, string) {
	var bases, effs []string
	for _, p := range a.panes {
		if p.Path == "" {
			continue
		}
		bases = append(bases, fmt.Sprintf("%.2f×", p.baseRate))
		effs = append(effs, fmt.Sprintf("%.2f×", effectiveRate(p.baseRate, a.overlay)))
	}
	return strings.Join(bases, " / "), strings.Join(effs, " / ")
}

func (a *App) showSettings() { a.panel.showSettings() }

func splitList(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '，' || r == ' ' })
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

func (a *App) showHistory() { a.panel.showHistory() }

func (a *App) onKey(ev *fyne.KeyEvent) {
	switch ev.Name {
	case fyne.KeyLeft:
		a.holdSeek(-1)
		return
	case fyne.KeyRight:
		a.holdSeek(1)
		return
	}
	// Any other key ends a held-arrow repeat; it is the user's way out when a
	// lost key-up left the repeat running.
	a.stopHold()
	switch ev.Name {
	case fyne.KeyEscape:
		a.panel.hide()
	case fyne.KeySpace:
		a.toggleAll()
	case fyne.Key1, fyne.Key2, fyne.Key3, fyne.Key4, fyne.Key5, fyne.Key6, fyne.Key7:
		idx := int(ev.Name[len(ev.Name)-1] - '1')
		if idx >= 0 && idx < len(layout.All) {
			a.setLayout(layout.All[idx])
		}
	}
}

func (a *App) onDropped(_ fyne.Position, uris []fyne.URI) {
	for _, u := range uris {
		a.AddFile(u.Path())
	}
}

func (a *App) refreshStatus() {
	if a.statusLbl == nil {
		return
	}
	n := 0
	for _, p := range a.panes {
		if p.Path != "" {
			n++
		}
	}
	state := "播放中"
	if a.ctrl.Paused() && n > 0 {
		state = "已暂停"
	}
	text := fmt.Sprintf("%d 路%s", n, state)
	if extra := a.rateLine(); extra != "" {
		text += " · " + extra
	}
	a.statusLbl.SetText(text)
}

// applySettings stores and applies the settings sheet's values: persisted to
// disk and pushed into every pane's dropdowns.
func (a *App) applySettings(next Settings) {
	if len(next.Rates) == 0 {
		next.Rates = defaultSettings.Rates
	}
	if len(next.Steps) == 0 {
		next.Steps = defaultSettings.Steps
	}
	a.mu.Lock()
	a.settings = next
	a.mu.Unlock()
	_ = next.Save(a.settingsPath)
	for _, p := range a.panes {
		p.SetRateChoices(next.rateChoices())
		p.SetStepChoices(next.stepChoices())
		p.SetBaseRateDisplay(p.baseRate)
	}
	a.refreshStatus()
}

func (a *App) Stop() {
	a.stopHold()
	a.stopOnce.Do(func() { close(a.stop) })
}

// SetFactory replaces the player constructor (tests inject fake renderers).
func (a *App) SetFactory(f func() (player.Player, error)) { a.factory = f }

type stat struct {
	size  int64
	mtime int64
}

func fileStat(path string) (stat, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return stat{}, err
	}
	return stat{size: fi.Size(), mtime: fi.ModTime().Unix()}, nil
}
