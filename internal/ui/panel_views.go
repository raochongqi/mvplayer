package ui

import (
	"fmt"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// ---------------------------------------------------------------- 打开视频

func (h *panelHost) showFiles() { h.showFilesAt(nil) }

// showFilesAt opens the browser at dir (nil = user home). Tests pass a fixture
// directory so the selected state can be captured deterministically.
func (h *panelHost) showFilesAt(dir fyne.URI) {
	a := h.app
	m := newPickerModel()
	if dir != nil {
		_ = m.navigate(dir)
	}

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
		var total int64
		for _, path := range m.chosen() {
			total += pathSizeBytes(path)
		}
		selTxt.Text = fmt.Sprintf("已选 %d 个 · 合计 %s", n, humanSize(total))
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
	h.files = &filesPanelState{model: m, rebuild: rebuild, openBtn: openBtn, footer: selTxt}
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
		open := map[string]bool{}
		for _, p := range a.panes {
			if p.Path != "" {
				open[p.Path] = true
			}
		}
		sub.Text = fmt.Sprintf("共 %d 条", len(entries))
		sub.Refresh()
		if len(entries) == 0 {
			empty := txt("还没有播放记录", 12, ColorMuted)
			list.Add(container.NewCenter(container.NewPadded(empty)))
		}
		for _, e := range entries {
			entry := e
			row := newHistoryRow(entry, func() {
				a.AddFile(entry.Path)
				h.hide()
			})
			if open[entry.Path] {
				row.SetCurrent(true)
			}
			list.Add(row)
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

// settingsField is one row of the settings sheet: an 84px label column, the
// control on the right and the hint under the control (mock: .fitem flex row,
// .k width 84px).
func settingsField(key string, val fyne.CanvasObject, hint string, rule bool) fyne.CanvasObject {
	keyTxt := txt(key, 12, ColorMuted)
	label := fixedW(container.NewVBox(fixedH(inset(keyTxt, 0, 0, 2, 0), 22), layout.NewSpacer()), 84)
	right := container.NewVBox(fixedH(val, 28), txt(hint, 11, ColorMuted))
	row := container.NewBorder(nil, nil, label, nil, right)
	inner := inset(row, panelPad, panelPad, 10, 10)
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

// pathSizeBytes is the file size in bytes (0 when unknown or a directory).
func pathSizeBytes(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return 0
	}
	return fi.Size()
}

// humanSize renders a byte count as "2.1 GB".
func humanSize(size int64) string {
	const unit = 1024
	v := float64(size)
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for v >= unit && i < len(units)-1 {
		v /= unit
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f %s", v, units[i])
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}

// pathSizeLabel renders a human file size ("2.1 GB") or "—" when unknown.
func pathSizeLabel(path string) string {
	if pathSizeBytes(path) == 0 {
		return "—"
	}
	return humanSize(pathSizeBytes(path))
}

// pathModLabel renders the mtime as "01-02 15:04".
func pathModLabel(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return "—"
	}
	return fi.ModTime().Format("01-02 15:04")
}
