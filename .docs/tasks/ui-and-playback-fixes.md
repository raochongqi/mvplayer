# 任务文档：ui-and-playback-fixes

状态：进行中
分支：`task/ui-and-playback-fixes`
worktree：`F:/programing/wt/ui-and-playback-fixes`

---

## §0 原始材料

```
用户原话（2026-11-28T18:11）：
「好了，编译问题到此为止，后续推送听我指令，避免出一堆ci。现在要对应用程序修复bug和改进ui，按skill走。我已经清理了一下00-STATUS.md，下一步任务：1.顶部栏的“+打开视频”"历史“和”<<“">>"没有完全居中对齐，这看起来很怪；2.两个视频时，左右布局正常，上下布局却出现闪烁，3.播放完视频不能重放或回托，必须全关掉再打开，很不方便，4.打开视频、历史、设置这些内页看起来十分简陋，完全赶不上主程序，5.使用下拉修改叠加倍速之后，后面的叠加值不会变，但使用+-修改叠加倍速又会触发改变，6.历史没有实际记录」

作品件：`.docs/design/tech-stack-research/approved.png`、`.docs/design/tech-stack-research/UI-SPEC.md`、
`.docs/design/tech-stack-research/DESIGN.lock`（既有已批设计，路径照抄，内容由 owner 自己看）

约束（用户原话，2026-11-28T18:11）：「后续推送听我指令，避免出一堆ci」
```

## §1 任务书与规划

### 1.0 定级与目标

定级：**T3 —— 分两期走 T2**。理由：跨 `internal/ui` 与 `internal/player` 两层；预计触及 12–14 个文件（>8）；含一处未决外观（内页样张）。按 T3 先出决策记录（`.docs/investigations/ui-and-playback-fixes.md`），再分两期各自过 T2 闸：
- **P1 修复**：问题 1 / 2 / 3 / 5 / 6（工具栏贴齐与对齐、上下布局不闪、播完可重放回拖、叠加值随改随显、历史真正落盘）。
- **P2 内页**：问题 4（打开视频 / 历史 / 设置改成同一套面板），以本节的样张为设计锁。

目标：用户能（a）一眼看出工具栏是齐的、叠加值跟着每次调整立刻变；（b）一部片播到结尾后按播放就从头放、拖回任意位置也不用手动重开；（c）两路上下布局不再闪；（d）关掉再开、甚至强杀重开，历史里都真有上次的位置，点一下就接着看；（e）打开视频、历史、设置三个内页看起来是主程序的一部分。

### 1.1 需求（每条带来源）

- R1 工具栏贴齐窗口顶端，整条栏高 49px、底部 1px 分隔线；栏内「＋ 打开视频」「≡ 历史」「«」「»」与其它控件共用同一水平中线（±1px）[→ 用户原话 2026-11-28T18:11；设计稿 `.docs/design/tech-stack-research/approved.png`（栏自 y=0 起、y≈49 处 1px 线）]
- R2 「≡ 历史」右侧显示可恢复条目数，形如「≡ 历史 3」[→ 设计稿 `.docs/design/tech-stack-research/UI-SPEC.md` §2.1]
- R3 两路视频切到上下布局后连续播放不出现画面抖动/闪烁（真机验收；用户 2026-11-28T18:58 确认现象是「画面抖动/闪烁」，不是布局跳动），且 30fps 渲染与 5Hz HUD 的所有界面更新都在 Fyne 主线程执行 [→ 用户原话 2026-11-28T18:58；事实见 1.2 第 4 条]
- R4 视频播到结尾后：按该路播放键从未尾重新开始；把进度条拖回或按返回键能继续播放；不需要关闭再打开 [→ 用户原话 2026-11-28T18:11]
- R5 打开视频、历史、设置三个内页改为工作区浮层（居中浮层，遮罩只盖舞台），形态以 `.docs/design/ui-and-playback-fixes/variant-a-modal.html` 为准 [→ 用户原话 2026-11-28T18:58「1使用A吧」；设计稿 `variant-a-modal.html`]
- R6 叠加倍速组里，「步长下拉」与「当前叠加值」在视觉上分开且各自标注；任何一次全局倍速/叠加/单路倍速变化后，该行数字与各画格的倍速下拉立刻同步 [→ 用户原话 2026-11-28T18:11；设计稿 `.docs/design/tech-stack-research/UI-SPEC.md` §2.4]
- R7 播放历史在会话内就落盘：打开文件即入内存、每 5 秒写一次、暂停/移除/关闭时各写一次；强杀进程后重开仍能恢复到最后写入的位置 [→ 设计稿 `.docs/design/tech-stack-research/UI-SPEC.md` §5 写入时机]
- R8 历史内页每条显示文件名、上次位置/总时长、时间；点击以该位置重新打开；底部「清除历史」清空并落盘 [→ 设计稿 `.docs/design/tech-stack-research/UI-SPEC.md` §2.1、§5]
- R9 用户约束：本任务不推送远端、不触发 CI（提交只留在本分支） [→ 用户原话 2026-11-28T18:11「后续推送听我指令，避免出一堆ci」]

外观：有 .docs/design/ui-and-playback-fixes/variant-a-modal.html

`yaml
design: .docs/design/ui-and-playback-fixes/variant-a-modal.html
sha256: 1bc5f60bc544171dab355162629cc7a21dca8b557ca34de0447dd3aa61fb8841
viewport: 1440x900
dpr: 1
theme: dark-neutral (#17181A bg / #1A1C1F chrome / #1E2023 pane / #2A2D31 line / #D7D9DD text / #8A8F98 muted / #5B8CFF accent)
font: system-ui / Noto Sans CJK SC
fixture: 4-up stage behind the panel; files 8 行（2 目录 + 6 视频）、history 5 条、settings 3 项
coverage: 只覆盖「打开视频 / 历史 / 设置」三个面板（居中浮层）、工具栏（含「叠加 − 步长 + 当前值」组与「≡ 历史 3」）与舞台背景；画格 HUD 与画面为背景示意；未覆盖 hover / 键盘焦点 / 空历史态 / 打开视频的禁用态（实现按 UI-SPEC §2.1/§2.2 的既有条款处理）
approved_at: 2026-11-28T18:58
approved_by: 用户
approved_quote: 「1使用A吧」
`

### 1.2 事实核对

1. **窗口四周有 4px 深色留白，工具栏因此不是贴顶的一条**：`internal/ui/app.go:92` 用 `container.NewBorder(...)` 组装根容器，Fyne 的 border layout 按 `theme.Padding()` 内缩。实测截图（1440×900）：`#17181A` 占 y0–3 / y48–51 / x0–3 / x1436–1439，`#1A1C1F` 工具栏只在 y4–47、x4–1435。已批设计件同尺寸实测：工具栏 `#1A1C1F` 覆盖 y0–48，y49 是 1px `#2A2D31`，画面从 y50 起。
   ```
   $ (测像素) 实现: chrome y4..47 / x4..1435；设计: chrome y0..48, line y49
   ```
2. **控件本身的垂直居中没问题**：截图上芯片框 y13–38（中线 25.5）= 工具栏中线 (4+47)/2=25.5；设计件芯片 y11–38（中线 24.5）= 栏中线 24.5。差异来自栏被内缩，不是逐个控件跑偏——所以 R1 的修法在根容器与栏高，不在给控件逐个加偏移。
3. **上下/左右布局的几何数学一致**：`internal/layout/layout.go:99-133` 的 `Compute` 只有分割方向不同；`internal/ui/stage.go:137-151` 的 `hasV/hasH` 决定画哪条分割线；两路时 `EmptyCell` 返回 false（`internal/layout/layout.go:137-147`）。
4. **帧循环稳定但线程契约被破坏**：用 fyne test driver 跑真实的 `New()`（30fps `renderLoop` + 5Hz `tick`），在 `2h`/`2v` 各拍两帧（间隔 300ms）采样像素差 **0.00%**、画格几何不变 → 闪烁不来自本仓库的布局或循环结构。但 `internal/ui/app.go:622-650` 的 `tick → stepOnce` 在 **ticker goroutine** 里直接调 `SetText/SetFraction/SetPlaying`，全仓只有一处 `fyne.Do`（`internal/ui/app.go:616`）；Fyne 明确要求后台协程改界面必须经 `DoAndWait/Do`（`io.github.mvplayer 依赖 fyne.io/fyne/v2@v2.8.2 的 thread.go 中 Do/DoAndWait`）。
5. **播放帧的尺寸与指针每帧都在变**：`internal/ui/app.go:582-620` 每帧按 `p.Root.Size()*canvas.Scale()` 取图；`internal/player/engine_mpv.go:242-265` 每次返回**新的** `*image.RGBA`（两个后备缓冲轮换），暂停时也照传。`internal/ui/pane.go:264-273` 直接替换 `canvas.Image.Image` 并 `Refresh()`。
6. **播完必须重开是 libmpv 的默认行为**：`internal/player/engine_mpv.go:96-127` 没有设 `keep-open`；默认 `keep-open=no` 时到 EOF 即卸载文件、进入 idle，随后 `SeekTo`（`internal/player/engine_mpv.go:191-207`）与 `Play()`（`:172-176`）作用在空播放列表上。
7. **叠加值那一行文案自相矛盾**：初始化是「基线 1.00×　叠加 +0.00」（`internal/ui/app.go:128`），刷新函数只写「叠加 %+.2f×」（`internal/ui/app.go:404-408`）；`setAllRates` 只改基线（`:374-382`），各画格下拉（`internal/ui/pane.go:160-168`）不会跟着变。
8. **历史只在关闭时落一次盘**：`internal/ui/app.go:96-99` 的 `SetCloseIntercept` 调 `persistHistory`，`persistHistory`（`:423-447`）只在那一刻运行；会话内不写、打开文件时不入内存。宿主机实测 `%AppData%\mvPlayer\history.json` = `{"version":1,"entries":{}}`（35 字节，2026-11-28 16:44）。
9. **三个内页都是原生 dialog**：`internal/ui/app.go:497-529`（`dialog.NewCustom` + `widget.NewList`）、`internal/ui/app.go:449-483`（`dialog.ShowCustomConfirm` + `widget.NewForm`）、`internal/ui/picker.go:83-96`（`dialog.NewCustomConfirm`）。
10. **测试与门禁可跑**：宿主无 Go 工具链，用 docker `golang:1.27.4-bookworm` + `GOPROXY=https://goproxy.cn,direct`（直连 proxy.golang.org 超时）。
    ```
    $ go test ./internal/...            → ok history / layout / player / ui，exit 0
    $ (容器挂 C:\Windows\Fonts, FYNE_FONT=/fonts/NotoSansSC-VF.ttf) → 截图中文字形正常
    ```

### 1.3 范围

- 文件所有权（本支只动这些）：
  - `internal/ui/app.go`、`toolbar.go`、`pane.go`、`picker.go`、`chip.go`、`stage.go`、`theme.go`
  - 新增 `internal/ui/panel.go`（浮层壳 + 三个内容视图）、`internal/ui/root.go`（零内边距根布局）、`internal/ui/rates.go`（倍速显示文本）
  - 新增测试：`internal/ui/toolbar_geometry_test.go`、`panel_test.go`、`history_live_test.go`、`rates_test.go`
  - `internal/player/player.go`、`engine_mpv.go`、`engine_stub.go`、新增 `internal/player/eof_test.go`
  - `internal/history/history.go`（仅当需要 Clear）
  - 文档：`.docs/tasks/ui-and-playback-fixes.md`、`.docs/design/ui-and-playback-fixes/*`、`.docs/investigations/ui-and-playback-fixes.md`、`.docs/00-STATUS.md`
- 禁止触碰：`cmd/**`、`packaging/**`、`scripts/**`、`.github/**`（本任务不碰构建与 CI）；不推送远端。
- 历史已批设计：`.docs/design/tech-stack-research/{approved.png,UI-SPEC.md,DESIGN.lock}`（tech-stack-research 任务，`approved_at 2026-11-20T17:04`）。本次**沿用**其 token 与工具栏/舞台规格；内页属该任务未覆盖部分，需新样张（见外观行）。
- 预计时长：P1 5 小时、P2 4 小时（不含审核往返）。
- 影响面：新增公开符号 `player.Player.Ended()`（3 个实现）；新增 `ui.App` 内方法（非导出为主）；不新增依赖；不新增落盘格式（`history.json`、`settings.json` 字段不变）。`internal/ui/app.go` 现 664 行已超 600 阈值，本次**按 1.4 拆分**（面板与倍速显示各自成文件）后再动，不越阈值。

### 1.4 结构动作（宏观）

| 由谁吸收 | 什么时候 | 必须写出来 |
|---|---|---|
| **建接口** | 三个内页共用同一套壳（标题/内容/底栏/遮罩） | 新 `internal/ui/panel.go`：`panelHost`（挂在 stage 之上、管遮罩与开合）+ `panelShell`（头部 44、底栏 44、1px 边、4px 圆角）+ 三个内容视图 `filesView/historyView/settingsView`；收进来的旧实现：`app.go:showHistory`、`app.go:showSettings`、`internal/ui/picker.go:83-96` 的 dialog 壳（目录扫描逻辑留在 picker.go） |
| **扩接口** | 需要知道「播到结尾了没有」才能重放 | `player.Player` 增 `Ended() bool`；`internal/player/engine_mpv.go` 用 `eof-reached` 实现、`engine_stub.go` 用 `pos>=dur` 实现、测试 fake 同步实现；调用方只新增 `App` 一处 |
| **迁接口** | 根容器的 4px 内缩是 Fyne `borderLayout` 的固定行为，没有参数可调 | 新 `internal/ui/root.go`：`rootLayout`（zero-padding 的 border 布局，工具栏/舞台/底栏三段），`internal/ui/app.go:92` 的 `container.NewBorder` 改为它；数据流方向不变 |
| **已有接口吸收** | 工具栏 49px + 底 1px 线、倍速行重排、帧缓冲复用、历史定时写 | 分别落在 `toolbar.go` 的 `Layout/MinSize`、`rates.go`（新）、`pane.go:SetFrame`+`app.go:renderLoop`、`app.go:tick`（拆 `snapshot`/`applyHUD`）；调用方不变 |

选中：**建接口 + 扩接口 + 迁接口**，因为这次是「三个内页无壳可复用」「播放器没有结尾状态可问」「根布局没有零内边距可用」三件事，逐处打补丁会让 app.go 继续膨胀（已 664 行）；不做更彻底那档（把三内页做成独立页面栈）的代价是多一层路由与返回栈，与本应用的「工作区浮层」交互不符。

**三件必答**：

1. **缝在哪**——内页以后再变，落在 `internal/ui/panel.go` 的 `panelShell`（壳）与对应 `*View`（内容）；播放器结尾语义落在 `player.Ended()`；根布局落在 `internal/ui/root.go:rootLayout`。
2. **公开符号怎么变**——新增 `player.Player.Ended() bool`（实现：`Engine`、`stub`、测试 `fake`/`fakeVideo`）；新增 `ui.NewPanelHost`（只被 `App` 调用）；`container.NewBorder` 调用点 1 处删除。
3. **不建的情形**：`picker.go` 的目录扫描、`settings.go` 的读写、`history` 包都不新建抽象——它们各自只有一个使用者，属于「只有一个使用者、字段少的内部对象」。

**红线自检**：`references/modules.md`「何时该重构」命中两条（`app.go` 超 600 行且同时承担工具栏/内页/历史/倍速四类职责；实现内页要改 >8 文件且一半是加视图）→ 本次必须建接口，不选「不建」。

### 1.5 实现步骤（微观）

| # | 做什么（单元） | 动哪里 | 依赖 |
|---|---|---|---|
| P1-1 | 新增 `rootLayout`（零 padding 三段布局），`New()` 改用它 | `internal/ui/root.go`（新）、`internal/ui/app.go:92` | — |
| P1-2 | 工具栏：高 49、底 1px 线、芯片高 26、文案基线统一；「≡ 历史 N」计数 | `internal/ui/toolbar.go:33-114`、`app.go:buildToolbar`、`chip.go`（如需） | P1-1 |
| P1-3 | 新增 `Ended()`：`Player` 接口 + mpv（`keep-open=yes` + EOF 时 `Play` 先 seek 0）+ stub 逼近 EOF 语义 | `internal/player/player.go:37-50`、`internal/player/engine_mpv.go:96-127,172-207`、`engine_stub.go` | — |
| P1-4 | 画格帧缓冲：每格固定一块 `*image.RGBA`（指针不变、原地写），暂停/尺寸未变不重传；`renderLoop` 只在主线程改界面 | `internal/ui/pane.go:264-273`、`internal/ui/app.go:582-620` | P1-3 |
| P1-5 | `tick` 拆成 `snapshot()`（纯读玩家状态）+ `applyHUD()`（只改控件，经 `fyne.Do`）；顺带修正 EOF 后播放键语义 | `internal/ui/app.go:622-650` | P1-4 |
| P1-6 | 新增 `rates.go`：「基线 … · 叠加 +x.xx× → 生效 …」文本由玩家状态生成，`setAllRates/nudgeAllRates/setPaneRate/AddFile/removePane` 都调它；同步各画格下拉；「叠加」组按 `叠加 − 步长[0.25▾] + 当前[+0.00×]` 排 | `internal/ui/rates.go`（新）、`app.go`、`toolbar.go`、`internal/ui/pane.go:206-216` | P1-2 |
| P1-7 | 历史：打开即入内存；`tick` 每 5s（`lastSave` 计时）、暂停、移除、关闭各写一次；`history.Store` 增 `Clear()`；「≡ 历史 N」随条目数刷新 | `internal/ui/app.go`、`internal/history/history.go`、`toolbar.go` | P1-2 |
| P2-1 | 新增 `panel.go`：`panelHost`（遮罩 + 开合 + Esc/点击遮罩关闭）、`panelShell`（头部/内容/底栏），先用它承载“设置”验证壳 | `internal/ui/panel.go`（新）、`app.go:showSettings` | P1-7 |
| P2-2 | `filesView`：目录浏览 + 多选 + 已选计数 + 剩余位提示 + 打开选中 | `internal/ui/panel.go`、`picker.go`（改为 model） | P2-1 |
| P2-3 | `historyView`：条目（文件名/位置/总时长/时间）+ 继续 + 清除历史 + 空态 | `internal/ui/panel.go`、`app.go:showHistory` | P2-1、P1-7 |
| P2-4 | `settingsView`：倍速列表/跳转档位/历史开关（沿用现字段），保存/恢复默认/取消 | `internal/ui/panel.go`、`settings.go` | P2-1 |

**拆的规矩**：每步 `go build ./...` 可编译；P1-1→P1-2→P1-6→P1-7 串行（都碰工具栏/状态），P1-3/P1-4/P1-5 串行（播放语义），P2-1→P2-2/3/4 中三个视图可并行；P2 全部在 P1 之后（共用 `rates`/`history` 状态）。

### 1.6 容易错忘漏的地方

- **`SetSelected` 会触发 `OnChanged`**：P1-6 同步各画格下拉时必须加「正在同步」标志，否则会递归把全局基线再写一遍、或把叠加值冲掉（`internal/ui/pane.go:160-168` 的 `OnChanged` 直连 `onRate`）。
- **`fyne.Do` 是异步的**（`同上 thread.go`：`Do` 不等待、`DoAndWait` 等），P1-5 每 200ms 排一批闭包，闭包里只能读快照、不能再读引擎（引擎被渲染协程锁着会卡主线程）。快照值在 tick 里取好再传进去。
- **EOF 之后 `time-pos` 语义**：`keep-open=yes` 时位置停在片尾、`pause` 置真；`Play()` 里必须先算「是否在结尾」再 seek 0，直接用 `Position()>=Duration()` 判断会因浮点/取整在最后一帧抖动，改用 `eof-reached` 属性。
- **帧缓冲复用不能跨尺寸**：窗口/分割线变化后 `w×h` 变了，必须换一块新 RGBA 并**先建好再交给 canvas.Image**，否则帧线程与绘制线程会读到半张图（这正是 #2 要排除的抖动来源）。
- **历史键含 mtime**：`history.Entry.Key()` 用「路径+大小+时间」，写盘前必须重新 `fileStat`；文件被替换后旧条目应失效，不能因为「按路径查不到就新建」而覆盖旧键（`internal/history/history.go:26-28,77-83`）。
- **画格移除后 `a.players` 与 `a.panes` 的下标会错位**：P1-7 的定时写盘要按 `pane.pl` 取位置，不能按下标取（`internal/ui/app.go:278-303` 已有 `playerIndex`）。
- **测试里 1440×900 的工具栏像素断言要跟着主题色走**：断言用 `ColorChrome/ColorBG/ColorLine` 常量而不是写死 RGB，否则改主题就假红。

### 1.7 验收标准 → 测试

| AC | 测试名（外观任务可加截图名） |
|---|---|
| AC1 工具栏贴顶且三组控件共用中线（±1px）、高 49px、底部有 1px 线 | `TestToolbarIsFlushAndCentred`（截图量像素，用主题常量判定） |
| AC2 「≡ 历史」显示条目数并在条目变化后更新 | `TestHistoryChipShowsCount` |
| AC3 30fps/5Hz 的界面更新全部经 Fyne 主线程；`go test -race ./internal/ui` 无竞态报告 | `TestTickRunsOnMainThread`（注入探针记录 goroutine）+ `-race` 门禁 |
| AC4 播到结尾后 `Play()` 从头开始；结尾后 `SeekTo` 回拖可继续 | `internal/player`：`TestPlayAfterEndRestarts`、`TestSeekBackAfterEnd`（stub 语义）；`engine_mpv` 的 `keep-open` 由 `MVPLAYER_SAMPLE` 端到端测试覆盖（本机跳过） |
| AC5 倍速行：改全局倍速后立刻显示「基线 x」；加减叠加后立刻显示「叠加 +y → 生效 z」；各画格下拉同步 | `TestRateLineTracksEveryChange` |
| AC6 打开文件即出现在历史内页；播过 5s 后 `history.json` 已有该条；重开恢复位置 | `TestHistoryWrittenDuringPlayback`、`TestHistoryReloadsPosition` |
| AC7 历史内页：条目字段齐全、点「继续」以记录位置打开、清除历史落盘 | `TestHistoryPanelReopenAndClear` + 截图 `after-history.png` |
| AC8 面板壳：打开/关闭（✕、遮罩、Esc）、三个内容互斥 | `TestPanelHostOpenClose` + 截图 `after-files.png`、`after-settings.png` |
| AC9 视觉与样张一致（D1）：工具栏、舞台、三个内页逐项 | 截图三态 + 看图助手表 + 审核者 D1 |

### 1.8 参考与交付

- 参考：`.docs/design/tech-stack-research/UI-SPEC.md`（token、工具栏分组、历史写入时机）、`approved.png`（工具栏/舞台）、`.docs/investigations/ui-and-playback-fixes.md`（#2/#3/#5 的结论与 mpv 语义）、`references/modules.md`（1.4 的重构红线）。
- 交付：P1（代码 + 4 个新测试文件 + 门禁）、P2（面板代码 + 3 张实现截图 + 设计比对表）、任务文档 §2–§4、`.docs/00-STATUS.md` 一行进展。截图落 `.dsh-tmp/ui-and-playback-fixes/evidence/`，不进 git。

### 1.9 建议·待批 / 偏离申报

**裁定结果（用户 2026-11-28T21:08「这俩都批准了，问题不大」）**：下面两条偏离均**已批准**，按批准实现保留。

**偏离 1（已批准）**：历史续播忽略「距结尾 ≤5s」的位置，从 0 开始。
原文依据是 UI-SPEC.md §5「打开文件命中则 seek 到记录位置」；实现里这是真机会撞到的问题——播完的记录会让用户一打开就停在最后一帧（真机验证时命中过）。
代价：极少数「只差几秒看完」的续播会从 0 开始。若用户不接受，改回无条件 seek 即可（一处判断）。

**偏离 2（已批准）**：「打开视频」底栏的合计用**文件总大小**（「已选 2 个 · 合计 3.9 GB」），不是样张里的**时长**（「合计 03:12:44」）。
理由是选片阶段不打开文件、拿不到时长（要先 loadfile 才能取 duration，一次选 4 个就是 4 次解码初始化）。若用户要时长，可改成选中即后台探测。

**建议·待批（不进本次执行范围）**：

- `设置` 面板补「默认布局」与「打开时自动恢复上次进度」两个开关（`UI-SPEC.md` §2.5 有，但本次用户只点名内页外观）[→ 建议·待批]
- 工具栏最左补 `mvPlayer` 文字标（`approved.png` 有，当前实现没有）[→ 建议·待批]
- 键位 `Delete`（移除当前画格）与 `Ctrl+O`（打开视频）目前未实现（`UI-SPEC.md` §6 有）[→ 建议·待批]
- 内页做成「独立页面栈 + 返回」而不是浮层（本次选浮层，理由见 1.4）[→ 建议·待批]

---

## §2 编写结果

> 本节已按第 2 轮复审后的代码更新（拆分后的文件、直出证据、更正过的结论）；原稿里指向 `app.go:640` 那批行号、以及「设置上边差 19px」「grep 为 0」两处结论已作废，见 §4.3 与 §4.6。

### 2.1 改动清单

| 文件（含关键符号） | 为什么 |
|---|---|
| `internal/ui/root.go`（新，`rootLayout`/`newRootLayout`） | 零内边距根布局，替掉 `container.NewBorder` 的 4px 内缩 |
| `internal/ui/app.go`（`New`/`buildToolbar`/`AddFile`/`removePane`/`applyRate`/`applySettings`/`onKey`/`refreshStatus`） | 根容器换 `rootLayout` + `w.SetPadded(false)`；工具栏分组重排；打开即入历史（受开关约束）；键位与状态栏 |
| `internal/ui/playback.go`（新，`doAsync`/`renderPane`/`publishPanes`/`snapshot`/`applyHUD`/`renderOnce`/`renderLoop`/`tick`/`stepOnce`） | 渲染与 HUD 的跨线程边界：只读发布快照，所有控件更新经 `doAsync`（`fyne.Do` 的替身） |
| `internal/ui/history_io.go`（新，`historyEnabled`/`resumable`/`recordPane`/`recordHistory`/`saveHistory`/`persistHistory`/`saveHistoryIfDue`/`refreshHistoryChip`/`clearHistory`/`sortedHistory`） | 历史四个写入时机 + 关闭历史不记录 + 近结尾不续播；所有 `hist` 访问同锁 |
| `internal/ui/rates.go`（新，`overlayLabel`/`rateLine`/`refreshRateUI`/`setOverlay`/`effectiveRate`） | 叠加值文本（带符号）、状态行、各画格下拉同步的唯一来源 |
| `internal/ui/toolbar.go` | 49px 栏高、底部 1px 线、所有控件共用一条中线 |
| `internal/ui/chip.go` | `accentFill` 值胶囊 |
| `internal/ui/pane.go` | 固定 `*image.RGBA` 帧缓冲、`ScaleMode=Fastest`、原子帧尺寸/`pendingSeek`、倍速下拉同步与去重刷新 |
| `internal/ui/stage.go` | 按「画格矩形 × canvas scale」给出解码尺寸（≤1080p） |
| `internal/ui/panel.go`（新，`panelHost`/`scrimWidget`/`panelShell`/`fixedH`/`fixedW`/`inset`） | 浮层宿主与外壳（遮罩 + 居中 + 头部/底栏/1px 线） |
| `internal/ui/panel_widgets.go`（新，`fileRow`/`historyRow`/`toggleSwitch`） | 三张表里的行控件与开关 |
| `internal/ui/panel_views.go`（新，`showFiles(At)`/`showHistory`/`showSettings`/`settingsField`） | 三个内页视图；设置两列（84px 标签列 + 说明在控件下） |
| `internal/ui/picker.go` | 去掉 dialog，只留目录/多选模型（`pickerModel`） |
| `internal/player/player.go` | `Player` 增 `Ended()` |
| `internal/player/engine_mpv.go` | `keep-open=yes`；`Play()` 在结尾先 seek 0；`Ended()` 读 `eof-reached`；加锁版本 helper |
| `internal/player/engine_stub.go` | stub 模拟结尾/重放语义，位置钳制到时长 |
| `internal/history/history.go` | `Store.Clear()` |
| 测试 | 新增 `internal/ui/ui_fixes_test.go`、`internal/ui/review_fixes_test.go`、`internal/player/eof_test.go`；更新 `interaction_test.go`、`frames_test.go`、`player_test.go` |

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestToolbarCentresEveryItem` | 栏内每个控件中线 = 24px，底边线在 y=48 | `centreY` 的 `(h-1-h)/2` 改成 `(h-h)/2` → **FAIL**（偏 0.5px 即红） |
| `TestShellHasNoPadding` | 窗口四角是工具栏/底栏色，y=48 是 1px 线 | 删掉 `w.SetPadded(false)` → **FAIL** |
| `TestHistoryChipCountsEntries` | 「≡ 历史 N」随条目数变化，移除画格后仍保留记录 | 不调用 `refreshHistoryChip` → 文本停在「≡ 历史」 |
| `TestRateChipTracksOverlayAndSyncsPanes` | 下拉改基线不动叠加值、各画格下拉跟随；± 改叠加值时三处同时变；负叠加显示 `−0.25×`；换步长生效 | 固定 `＋` 前缀 → **FAIL**（负值断言）；`overlayLabel` 返回空串 → **FAIL** |
| `TestHistoryWrittenDuringPlayback` | 打开即入内存；首个 5s 窗口前不写盘；写盘后磁盘有该条且位置=42s | 去掉 `saveHistoryIfDue` 里的写入 → 断言磁盘无条目 |
| `TestHistoryClearWipesDisk` | 清除历史写回磁盘、计数徽标复位 | 不调用 `saveHistory` → 磁盘仍有条目 |
| `TestRemovePaneRecordsPosition` | 移除画格前记录该格位置 | 删掉 `removePane` 里的 `a.recordPane(p)` → **FAIL** |
| `TestResumeIgnoresNearEndPositions` / `TestResumeKeepsMiddlePositions` | 距结尾 ≤5s 的记录从 0 开始；中间位置照常续播 | `resumable` 恒真 → **FAIL** |
| `TestHistoryDisabledRecordsNothing` | 关掉历史后，打开/暂停/移除三条路径都不记录 | 去掉 `recordPane` 的开关判断 → **FAIL** |
| `TestHistoryWriteIsRaceFreeWhileEditingPanes` | 5s 落盘与主线程增删画格并发时无竞态（`-race`） | `recordHistory` 改回遍历 `a.panes` → **4 条 DATA RACE** |
| `TestTickRoutesWidgetUpdatesThroughDoAsync` | 5Hz 的控件更新必须经 `doAsync` | 把 `stepOnce` 的 `doAsync(...)` 改成直接 `applyHUD` → **FAIL**（时间标签被改） |
| `TestRenderHandsFramesToFyneGoroutine` | 30fps 的帧提交也必须经 `doAsync` | 把 `renderOnce` 的 `doAsync` 换成直接 `SetFrame` → **FAIL** |
| `TestFilesPanelSelectedState` | 已选 2 个时按钮文案「打开选中 (2)」、底栏「已选 2 个 · 合计 …」 | 不更新按钮计数 → **FAIL**；删掉底栏合计 → **FAIL** |
| `TestPanelOpensAndCloses` | 三个内页都能开、Esc 能关、宿主只挂一个 sheet | 删掉 `onKey` 的 Escape 分支 → Esc 关不掉 |
| `TestHistoryRowReopensAtPosition` | 历史条目以记录位置重新打开 | 不读写 `pendingSeek` → 位置停在 0 |
| `TestApplySettingsPersistsAndSyncsPanes` | 设置落盘并且下拉选项/历史开关即时生效 | 去掉 `p.SetRateChoices` → 选项数断言红 |
| `TestCapturePanels` | 三个内页按 1440×900 @DPR1 直出证据 | —（D1 用） |
| `internal/player`：`TestStubPlayAfterEndRestarts` 等 5 条 | 结尾后可重放/回拖、位置钳制、控制器不误伤其它画格 | stub 的结尾重启改成恒假 → **FAIL** |

### 2.3 门禁输出

```
$ (容器内) go build ./internal/...                                   → OK
$ (容器内) go vet ./internal/...                                     → OK
$ (容器内) go test ./internal/...                                    → history/layout/player/ui 四包全绿
$ (容器内) go test -race ./internal/...                              → 四包全绿，无 DATA RACE
$ (交叉编译) CGO_ENABLED=1 GOOS=windows ... go build -tags mpv ...   → OK，exe 25MB
$ wc -l internal/ui/{app,playback,history_io,panel,panel_widgets,panel_views}.go
        553  146  152  209  366  291        （阈值 600；工作区与 HEAD blob 一致）
$ (真机) 1700×950 / 上下布局 / 连续运动素材，屏幕 125Hz 采样
          修前 build/mvplayer-baseline.exe → 7.5 更新/秒
          修后 build/mvplayer-verify.exe   → 29.8 更新/秒（≈30fps 上限）
$ (真机 libmpv) 5 秒片播完：
          at end: pos=4967/5000 paused=true ended=true visible=true
          after play: pos=1500 paused=false ended=false
          after seek 1s: pos=1732 paused=false ended=false
          seek to end again: pos=4967 paused=true ended=true
```

### 2.4 设计一致性（有设计稿时）

> 设计件：`.docs/design/ui-and-playback-fixes/variant-a-modal.html`（sha256 `1bc5f60b…`，1440×900 @DPR1）。
> 本会话前半段无法派「看图助手」子代理，这张表由 owner 本人按截图与像素测量填写；审核者两轮 D1 均自行看图复核。
> 证据为 1440×900 @DPR1 **直出**（`TestCapturePanels`，测试驱动画布），与样张同视口、未缩放。

| 项 | 设计件 | 实现 | 状态 |
|---|---|---|---|
| 打开视频 sheet 尺寸/位置 | 760×480，居中舞台（内区 x355–1089，y223–691） | 760×480（内区 x349–1090，y226–693） | 一致（≤7px，来自 1px 边框与取整） |
| 历史 sheet | 620×420（内区 x423–1024，y251–661） | 620×420（x417–1022，y256–663） | 一致（≤6px） |
| 设置 sheet | 560×380（内区 x445–994，y274–645） | 560×380（x447–993，y273–647） | 一致（≤3px） |
| 设置两列：标签 vs 输入框垂直对齐 | 标签中心 346 / 输入 347（差 1px） | 三行实测 +2.0 / +2.0 / −1.5px | 一致（±2px 内） |
| 面板底/边/圆角 | `#1E2023` / `#2A2D31` 1px / 4px | `ColorPane` / `ColorLine` / 4 | 一致 |
| 遮罩 | rgba(10,11,13,.60)，只盖舞台 | `0x0a0b0d99`，只盖舞台 | 一致 |
| 头部/底栏 | 44px + 1px 线 | 44px + 1px 线 | 一致 |
| 列表列 / 目录三角 / 已选勾与强调条 | 有 | 有（`after-files-selected.png`） | 一致 |
| 历史当前行（强调底 + 2px 条 + 强调「继续」） | 有 | 有（`after-history.png`） | 一致 |
| 设置开关 | 36×20 圆角 | 实测 35.3×19.3（53×29 物理 ÷1.5） | 一致（亚像素） |
| 字号层级 | 标题 13 / 正文 12 / 辅助 11 | 同 | 一致 |
| 关闭键 ✕（U+2715） | ✕ | 代码用 ✕（与画格 HUD 一致） | 一致；**证据图里显示为菱形**——测试驱动字体（NotoSansSC-VF）不含 U+2715，真机有系统字体回退（见 `panel-*.png` 真机截图），属截图字体限制，非产品差异 |
| hover / 键盘焦点 / 空历史 / 禁用态 | 未覆盖 | 实现按 UI-SPEC §2.1/§2.2 既有条款（hover `#23262A`、空历史「还没有播放记录」） | 未覆盖（lock coverage 已声明） |

截图（同一 1440×900 视口，均直出）：
- 设计件渲染：`.dsh-tmp/ui-and-playback-fixes/evidence/design-{files,history,settings}.png`
- 实现：`.dsh-tmp/ui-and-playback-fixes/evidence/after-{files,history,settings}.png`、`after-files-selected.png`
- 真机（GL，1.5 DPR，仅供渲染确认）：`.dsh-tmp/ui-and-playback-fixes/panel-{files,history,settings}.png`

### 2.5 自审（T2/T3 七条）

> 级别：T3（按 T2 全量闸执行）　跳过：无（用户裁定一次完成，I0 决策记录见 `.docs/investigations/`）

1. **变异**：6 条实测（`w.SetPadded(false)`、`centreY` 半像素、`resumable` 恒真、stub 结尾重启、`overlayLabel` 固定符号、`recordPane` 开关），外加 2 条并发/线程变异（`recordHistory` 回退遍历 panes → `-race` 红；`stepOnce`/`renderOnce` 绕过 `doAsync` → 两条用例红）。
2. **接线**：`doAsync` 是 tick/render 两条路径改写控件的唯一出口（两条 recorder 用例钉住）；`publishPanes()` 删掉则 HUD/渲染无数据。
3. **用例名 vs 断言**：`TestResumeIgnoresNearEndPositions` 断言「2 秒内」而非「未发生 SeekTo」（seek 到 0 也合法）；`TestRateChip…` 同时断言值胶囊/画格徽标/状态行三处。
4. **注释 vs 事实**：`grep -rn "maxFrameEdge" internal/` → 无输出；`stage.go` 注释已改为 `maxFrameW/maxFrameH`；`AddFile` 的「不覆盖已有条目」注释与实现一致。
5. **静默路径**：`history.Save` 失败仍静默（§2.6 已申报）；打开/创建失败走 `AddFile` 的 dialog。
6. **最薄弱的一处**：真机只验了 2h/2v 各一次 3 秒采样 + 一次 5 秒片结尾重放；4 路同播、拖分割线时连续改尺寸、长片（>1h）历史手感未实测。另有已回购的 P3：`Engine.Close` 后 `Position/Paused/Ended` 没有 `closed` 守卫，快照可能在关闭后多调一次（建议单独立项）。
7. **边界**：无新增跨包 reach-in；`app.go` 已按 1.4 拆到 553 行，新增三个 `panel*.go` 均 <600；落盘格式未变。

### 2.6 顺带发现（不在本支修）

- `history.Save` 与 `settings.Save` 的错误被丢弃（磁盘满/权限问题时用户无感知）。
- 设置面板仍只有三项（倍速列表/跳转档位/播放历史）；UI-SPEC §2.5 的「默认布局」「打开时自动恢复上次进度」未做（§1.9 建议）。
- 键位 `Delete`（移除当前画格）、`Ctrl+O`（打开视频）未实现（UI-SPEC §6）。
- **引擎关闭后的调用**：`Engine.Close` 销毁 handle 但不置空，`Position/Paused/Ended/RenderFrame` 没有 `closed` 守卫；建议给这几个方法加零值返回（独立小任务）。
- UI-SPEC §5 的「已从 12:34 继续」3 秒提示未实现。
- `cmd/mvplayer` 在 `CGO_ENABLED=0` 下不可构建（Fyne glfw 需要 cgo），`go test ./...` 该包 setup failed 属既有约束。
- 真机验证在用户机器上跑过 exe，测试条目（`.dsh-tmp` 路径）已从 `%AppData%\mvPlayer\history.json` 清理。

### 2.7 收尾证据

```
$ Get-Process | ? ProcessName -like 'mvplayer*'          → 空（验证进程全部已停）
$ docker ps --filter name=mvplayer-dev                   → 仍在（构建/复审用；任务收尾时删除）
$ git status --porcelain                                 → 干净（提交后）
$ ls .dsh-tmp/ui-and-playback-fixes                      → media/ captures*/ evidence/ variants/ *.ps1 *.sh（随 worktree 删除）
```

---

## §3 审查意见（审核者 4fcba16e-d400-4d6c-b4d1-2350e544a7ce）

<!-- 合并提交的 `Review:` 抄这个 uuid（审核者的会话 id），不是审核提交号。
     审阅区间：760c9ca..901201a（含文档提交 742f547）。设计锁 sha256 已复核 = 1bc5f60b…（一致）。 -->

### 3.1 第 1 轮（2026-11-28，首轮）

F1(P0) internal/ui/panel.go:675-687（`settingsField`） | repro: 分别打开 `.dsh-tmp/ui-and-playback-fixes/evidence/design-settings.png` 与 `after-settings.png`（同为 1440×900） | 期望: 设置每行是「左 84px 标签列 + 右输入框（设计件 x≈555–979）+ 说明文字在输入框下方」的两列结构（variant-a-modal.html:137-139 `.fitem{display:flex}` / `.k{width:84px}`） | 实际: 标签独占一行、输入框通栏（x453–984）、说明整行铺开，三段堆叠 | 影响: 用户批的是两列表单，拿到的是另一种排版——正是用户 #4 要求重做的「设置」内页；§2.4 未申报此差异

F2(P0) internal/ui/app.go:497（`recordPane`），由 app.go:769 在 tick 协程里调用 | repro: 见下「F2 复现命令」，`go test -race` 报 `read app.go:497` vs `write pane.go:252`，随后 `panic: nil pointer dereference at app.go:509` | 期望: 写盘/渲染协程读到的 pane 字段（`Path`/`pl`）必须是主线程快照或同一把锁下的副本；`a.hist` 的读写也必须同锁 | 实际: `p.Path`/`p.pl` 无锁跨协程读；主线程 `AddFile`（app.go:261）与 `removePane`（app.go:350 `p.pl = nil`）在写；`a.hist` 也被主线程无锁读写（app.go:265/270/561/596-597），而 tick 协程在锁内写并遍历它 | 影响: 播放中打开或移除一路，恰逢 5 秒落盘就崩（concurrent map iteration/write 或空指针）；改动前历史只在关闭时由主线程写，这是本次新引入的

F3(P1) .docs/tasks/ui-and-playback-fixes.md:146（AC3） | repro: `grep -rn "MainThread\|fyne.Do\|goroutine" internal/ui/*_test.go internal/player/*_test.go` → 0 命中，`TestTickRunsOnMainThread` 不存在 | 期望: 一条能证明「renderLoop/tick 里的控件更新都经 fyne.Do」的测试（§1.7 自己写了「注入探针记录 goroutine」） | 实际: 没有任何测试跑 tick 协程；把 app.go:768 的 `fyne.Do` 去掉也全绿，`-race` 同样不会红 | 影响: #2 闪烁的根因（线程契约）没有回归网，以后谁把 SetText 挪回后台协程不会被发现

F4(P1) internal/ui/app.go（783 行）、internal/ui/panel.go（743 行）；声明见任务文档 §1.3:91 | repro: `wc -l internal/ui/app.go internal/ui/panel.go` → 783 / 743 | 期望: §1.3 写「按 1.4 拆分…不越阈值（600）」，结果应 <600，超了就按 §1.9 申报 | 实际: app.go 从 664 涨到 783，仍同时承担工具栏、历史落盘、设置应用、状态栏、键位、快照/HUD 六类职责；新建的 panel.go 本身 743 行也越阈值 | 影响: 文档与事实相反，modules.md 命中的「超行数阈值 + 多职责」红线并未解除（按 review-verdict 模板「超出阈值未申报 ⇒ P0」；此处记 P1，因为 §2.5 申报了重构本身，只漏了结果行数）

F5(P1) 证据缺口：「打开视频」内页的已选态 | repro: 只有 `evidence/after-files.png`（当前目录全是文件夹、已选 0 个）；没有「勾选 2 个 → 打开选中 (2)」的截图；§2.4 也未申报该态未覆盖 | 期望: 一张已选态截图（设计件 fixture 就是 2 个视频勾选） | 实际: 无；勾选框实现（panel.go:306-321 用 7×7 强调色方块）与样张的 ✓ 勾无法比对 | 影响: 用户抱怨的「打开视频」内页最核心的交互，没有被证明与样张一致

F6(P1) internal/ui/panel.go:371-432（`historyRow`，只有 hover 态） | repro: 对比 `evidence/design-history.png` 与 `after-history.png` 的第一条 | 期望: 当前打开的那条 = accent-weak 底 + 左侧 2px 强调条 + 「继续」按钮强调色（variant-a-modal.html:130-131 `.hrow.on`） | 实际: 所有行同一底色，「继续」一律 muted，代码里没有 current/on 状态 | 影响: 用户在历史里看不出哪条正在播；与样张一侧明显不同，且未申报

F7(P2) internal/ui/rates.go:10-12（`overlayLabel`） | repro: 工具栏点一次「−」（overlay 0 → −0.25；clampOverlay 允许到 −0.5，app.go:460-468） | 期望: 值胶囊显示 `−0.25×` | 实际: `fmt.Sprintf("＋%.2f×", …)` 固定前缀 → `＋-0.25×` | 影响: 用户看到「＋-0.25×」这种怪字符串

F8(P2) internal/ui/app.go:264-276（`AddFile` 无条件 `hist.Put`）、app.go:496（`recordPane` 不看 `historyEnabled`） | repro: 设置里关掉「播放历史」→ 打开文件 → 工具栏「≡ 历史 1」且历史内页出现条目 | 期望: 关闭历史后不记录（UI-SPEC §2.5 该开关语义） | 实际: 内存照记、条目照列，只是不落盘 | 影响: 关掉历史后重启前仍能看到条目，与开关语义相反

F9(P2) internal/ui/panel.go:589-591（footer 只写 selTxt「已选 N 个」） | repro: 打开「打开视频」内页看底栏 | 期望: 「已选 N 个 · 合计 hh:mm:ss」（variant-a-modal.html:229） | 实际: 只有「已选 N 个」 | 影响: 与样张不符且未申报（应进 §1.9 偏离申报）

F10(P2) internal/ui/stage.go:214 注释、internal/ui/app.go:268-269 注释、任务文档 §2.5:266 | repro: `grep -rn "maxFrameEdge" internal/` → stage.go:214 命中（§2.5 称「为 0」）；`AddFile` 注释称「an existing remembered position is never overwritten with 0 here」，而近结尾条目恰恰被写成 `PositionMs` 0 | 期望: 注释与实现一致，§2.5 的核对结论可复现 | 实际: 注释引用不存在的常量名（实际是 `maxFrameW/maxFrameH`）；grep 结论不成立 | 影响: 后续维护者被误导，§2.5 的核对结论不可信

P3（不打回，记录在案）：
- 历史时间用绝对日期「11-28 19:55」，样张用相对时间「今天 15:02」。
- §2.4 的「设置 sheet 上边差 19px」实测不成立：设计面板 y270–648、实现 y273–647（差 3px，属 1–4px 级）。
- §1.4 写三个视图叫 `filesView/historyView/settingsView`，实现是 `panelHost` 上的三个方法（缝在，命名不符）。
- UI-SPEC §5 的「已从 12:34 继续」3 秒提示仍未实现（范围外旧债，随 #4 一并看是否要补）。

判定：**需修**（P0 2 / P1 4 / P2 4 / P3 4）

已测：
  C1 验收对账    AC1/AC2/AC4/AC5/AC6/AC7/AC8 均有测试或截图；AC3 无测试 → 不过（F3）
  C2 变异抽查    3 条全红：centreY 去掉那 1px（TestToolbarCentresEveryItem）、删 `w.SetPadded(false)`（TestShellHasNoPadding）、`resumable` 恒真（TestResumeIgnoresNearEndPositions）；另加 1 条接线变异：删 `AddFile` 里的 `publishPanes()` → TestHistoryRowReopensAtPosition / TestResumeKeepsMiddlePositions 红
  C3 接线        `publishPanes`（app.go:293）删掉即红（同上），过
  C4 静默路径    打开/创建/解码失败都有 dialog；`history.Save` 失败仍静默（§2.6 已申报，不重复计）
  C5 话术核对    §2.5 的 grep 结论不成立（F10）；§1.3「不越阈值」不成立（F4）
  C6 复跑门禁    go build ./internal/... + go vet ./internal/... + go test ./internal/... + go test -race ./internal/... 四包全绿（容器 mvplayer-dev，挂载 /src；`PATH=/usr/local/go/bin:$PATH`）
  C7 真机截图    面板三态有截图；「打开视频」已选态无证据（F5）；R4 结尾重放有 `endtest.txt` 实机输出（pos=4967/5000 paused ended=true → 重放 1500 → 回拖 1732）
  D1 设计一致    分别打开 design-{files,history,settings}.png 与 after-{files,history,settings}.png（另做 3 处放大裁切）；差异 3 条（F1/F6/F9）+ 1 处未覆盖态（F5）+ 2 条 P3；§2.4 漏报 F1/F6/F9
  C8 模块边界    无新增跨包 reach-in（只经 `player.Player`/`history.Store` 既有接口）；`Ended()` 三实现齐、调用点已更新；`rootLayout` 替换 1 处 `container.NewBorder`；行数阈值未收敛（F4）

最重的一条：tick 协程读 pane 字段与历史 map、主线程无锁并发写 → 播放中打开或移除画格时可能崩溃（F2）。

修完回看：1) F2 的跨协程边界——修完必须有 `-race` 用例钉住，且不能靠「只在 UI 线程调 recordHistory」绕过；2) F1 设置表单改回两列后重拍 `after-settings.png` 对比 design-settings.png。

**F2 复现命令**（本期跑过；探针文件已删，工作区 `git status --porcelain` 为空）：

```
$ cat > internal/ui/zz_probe_test.go <<'EOF'
package ui

import "testing"

func TestProbeHistoryRace(t *testing.T) {
	app, _ := newTestApp(t)
	files := testFiles()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 500; i++ {
			app.recordHistory()
			app.saveHistory()
		}
	}()
	for i := 0; i < 200; i++ {
		app.AddFile(files[i%len(files)])
		app.showHistory()
		app.panel.hide()
		app.removePane(app.panes[0])
	}
	<-done
}
EOF
$ (容器) go test -race -count=1 -run TestProbeHistoryRace ./internal/ui
  WARNING: DATA RACE
    Read at … by goroutine 26:  recordPane()  /src/internal/ui/app.go:497
    Previous write at … by goroutine 25:  (*Pane).SetFile()  /src/internal/ui/pane.go:252
  panic: runtime error: invalid memory address or nil pointer dereference
    recordPane(…)  /src/internal/ui/app.go:509
```
（`recordHistory`/`saveHistory` 就是 `stepOnce → saveHistoryIfDue` 在 tick 协程里每 5 秒做的那两件事；探针只是把频率拉高到能稳定命中的程度。）

### 3.2 第 2 轮（2026-11-28，复审 901201a..cd57581）

先说修好了的：F2 用我上一轮那条探针复跑已无 DATA RACE、也不再 panic；F4 拆分到位（app 553 / playback 141 / history_io 152 / panel 208 / panel_widgets 366 / panel_views 290，全 <600）；F5/F6/F7/F8/F10 都有真改真测；F1 的两列结构对了。剩下三条是这一轮的残留/新增。

G1(P1) internal/ui/panel_views.go:211-216（`settingsField`，label 交给 `container.NewBorder` 的左侧） | repro: 量 `design-settings.png` 与 `after-settings.png`（同 1440×900）的文字行 | 期望: 标签与它那一行的输入框同一水平线（设计件：标签文字 y341–351、输入框文字 y342–352，中心 346 vs 347，差 1px） | 实际: Border 把标签在整行（含说明行）里垂直居中，比输入框低 15px（实现第一行：标签 y355–365 中心 360、输入框文字 y340–350 中心 345；第二行 434 vs 419，同样差 15px） | 影响: 三行标签都偏到说明行那一侧，和批准的样张不是同一种排版；改法是让标签顶部对齐（左列加 6px 上内边距或用固定高度 VBox），别再靠 Border 居中

G2(P1) .docs/tasks/ui-and-playback-fixes.md §2（未随第 2 轮重构更新，且与 §4.3 自相矛盾） | repro: §2.1 写的 `internal/ui/app.go:640-745`（循环）、`app.go:400-470`（历史）、`panel.go:1-720` 在现树里都不存在（app.go 553 行、panel.go 208 行，代码在 playback.go / history_io.go / panel_views.go / panel_widgets.go）；§2.4 仍写「设置 y≈255，差 19px」，而 §4.3 已把它更正为 ≤3px；§2.5 第 4 条仍写 `grep -rn "maxFrameEdge\|exact pixel size" internal/` 为 0，而 §4.3 说这条已改成可复现命令；§2.4 还写「实现截图为 2160×1350 物理…已归一」，新证据已是 1440×900 直出 | 期望: §2 与当前代码一致，且不与 §4.3 的更正互相打脸 | 实际: 行号指向不存在的位置，§2.2 测试表没有 5 个新用例，两处结论已被作废却留在原位 | 影响: parent 合并、用户验收都会拿 §2 当索引，照它核代码会找不到；同一份文档两处互相矛盾

G3(P2) internal/ui/panel.go:197（`newChip("×", …)`） | repro: 对比 design-settings.png 的关闭键与真机 `end-state.png` 里画格 HUD 的 ✕（我放大看过，✕ 在有系统字体的真机渲染正常） | 期望: 面板关闭键用样张的 ✕，并且同一个窗口里两处关闭图标一致 | 实际: 面板改成 ×（U+00D7），画格 HUD 仍是 ✕（pane.go:211） | 影响: 为了让测试驱动字体不出豆腐块而改产品文案，结果同一应用两个关闭图标不同、也与样张不同；更稳的做法是给测试容器装字体，或在证据里注明豆腐块

P3（不打回）：
- 快照里的 player 在 `removePane` 关闭后仍可能被 render/tick 协程再调一次：`Engine.Close` 销毁 handle 但不置空，`Position/Paused/Ended` 没有 `closed` 守卫。这是 760c9ca 就有的形态（当时直接遍历 `a.panes`），本轮没让它更糟；建议单独立项（engine 方法在 closed 时返回零值）。
- F9 的「合计用文件大小而不是时长」已在 §1.9 申报，按申报处理，等用户裁定。
- §4.1 说 F9 由 `TestFilesPanelSelectedState` 钉住，但该用例只断言 `openBtn.text`；底栏「合计 26 B」只有截图、没有断言（我按截图验收，但钉住的说法偏宽）。

判定：**需修**（P0 0 / P1 2 / P2 1 / P3 3）

已测：
  C1 验收对账    AC1/AC2/AC4–AC9 有测试或截图；AC3 按 §1.7 只承诺一条探针测试，已交付 `TestTickRoutesWidgetUpdatesThroughDoAsync`，判过（渲染分支的覆盖写进 P3 建议）
  C2 变异抽查    旧 1 条 + 新 1 条：把 `recordHistory` 改回遍历 `a.panes` 读 `p.Path/p.pl` → `TestHistoryWriteIsRaceFreeWhileEditingPanes` 报 DATA RACE（回归网有效，F2 真修）；把 `renderLoop` 的 `doAsync` 换成直接 `SetFrame` → 全绿
  C3 接线        `doAsync` 是 tick 路径唯一出口；recorder 测试命中
  C4 静默路径    与上轮同（`history.Save` 失败静默，§2.6 已申报）
  C5 话术核对    F4 数字实测为真、`grep -rn maxFrameEdge internal/` 现为 0 命中；但 §2 整节没跟上（G2）
  C6 复跑门禁    build + vet + `go test ./internal/...` + `go test -race ./internal/...` 四包全绿（本轮重跑，ui 包 24.7s）
  C7 真机截图    `after-files-selected.png`（勾 2 个、打开选中(2)、合计 26 B）、`after-history.png`（两条在播行都高亮）、`after-settings.png` 均已重拍，与样张同视口
  D1 设计一致    只重看受影响的三个态：F1 结构已对、残留标签低 15px（G1）；F6 当前行 = accent 底 + 2px 条 + 强调「继续」，与样张一致；F9 按申报处理；关闭键 ✕→×（G3）
  C8 模块边界    拆分后无单文件超 600；无新增跨包 reach-in；`filesPanelState` 为测试暴露 `openBtn` 属可接受的小口子

最重的一条：设置内页的标签列比输入框低 15px（G1）——两列结构已经对了，但和批准样张的垂直对齐还差一截。

修完回看：1) 标签顶部对齐后重拍 `after-settings.png`，量一次「标签中心 ≈ 输入框中心 ±2px」；2) §2.1 行号改成拆分后的文件、§2.4/§2.5 按 §4.3 的更正改口（或把作废结论直接替换掉）。

### 3.3 第 3 轮（2026-11-28，复审 cd57581..d91e7cf）

G1/G2/G3 和三条 P3 都处置到位，逐项核过：

- **G1 已解**：三行「标签中心 vs 控件中心」实测 行1 +2.0 / 行2 +2.0 / 行3 −0.5px（设计件 −1 / −1 / −0.5px），落在判据 ±2px 内；`container.NewVBox(fixedH(…22), layout.NewSpacer())` 的顶部对齐在 1440×900 直出图上成立，不再靠 Border 垂直居中。
- **G2 已解**：§2 按现树重写——§2.1 改「文件 + 符号」不再写会漂的行号；§2.2 补了 5 条新用例（含 `TestRenderHandsFramesToFyneGoroutine`）；§2.4 设置位置更正为 ≤3px、证据改直出、新增「设置两列 标签 ±2px」「关闭键 ✕（证据里是菱形，测试字体缺 U+2715）」两行；§2.5 #4 改成可复现 grep。与 §4.3 不再自相矛盾。
- **G3 已解**：`panel.go` 的关闭键回退为 ✕；真机 `panel-settings.png`（2160×1350）放大后字形正常；证据图里的菱形已在 §2.4 注明是截图字体限制。
- **P3 三条**：`renderOnce()` 已抽出并配 `TestRenderHandsFramesToFyneGoroutine`——我自己把 `renderOnce` 里的 `doAsync` 换成直接 `SetFrame`，该用例红（`renderOnce did not hand the frame to doAsync`），上轮同一位置是全绿；`TestFilesPanelSelectedState` 已断言底栏「已选 2 个 · 合计 …」；引擎关闭后调用的旧债记进 §2.6。

H1(P2) `.docs/tasks/ui-and-playback-fixes.md:482,485-488`（§4.6 处置表）+ §2.3 的 wc 数字 | repro: 扫该文件的控制字符 → 行 482 有 0x07（`after-settings.png` 变成 `fter-settings.png`）、行 488 有 0x0C（`filesPanelState` 变成 `ilesPanelState`）、行 485–487 中间夹着裸 CR（`renderOnce` 变成 `enderOnce`，两行表格被拆成四段）；另：`wc -l internal/ui/{app,playback,history_io,panel,panel_widgets,panel_views}.go` 实测 `553 141 152 208 366 290`，§2.3 抄的是 `553 152 152 208 366 290`（playback 应为 141） | 期望: §4.6 的处置表可读、引用的证据文件名真实存在；§2.3 的数与实跑一致 | 实际: 三个字头被控制字符替换、两行表格被拆开、证据文件名少一个字母；wc 的 playback 数重复成 152 | 影响: §4.6 正是合并前用来核对「G1–G3 真的改了没有」的那张表，文件名对不上就核不到；写错的行数会让复跑的人以为不一致

P3（不打回）：
- 证据图里的 ✕ 显示为菱形（测试驱动字体 NotoSansSC-VF 缺 U+2715），已申报且有真机图作证；想让证据自洽，可给测试容器挂一个含该字形的字体。
- §1.2 仍留着改动前的行号（`app.go:622-650` 等），那是基线事实记录，不改也合理。

判定：**需修**（P0 0 / P1 0 / P2 1 / P3 2）

已测：
  C1 验收对账    AC1–AC9 都有测试或截图；AC3 的 tick 与渲染两条路径现在都有替身断言
  C2 变异抽查    1 条新变异：`renderOnce` 的 `doAsync` 改直接 `SetFrame` → TestRenderHandsFramesToFyneGoroutine **FAIL**（上轮同位置全绿）
  C3 接线        `doAsync` 是 HUD 与渲染两个出口的唯一通道
  C4 静默路径    与上轮同（`history.Save` 失败静默，§2.6 已申报）
  C5 话术核对    §2.1/§2.4/§2.5 已与代码一致；只剩 §2.3 的一个 wc 数字（H1）
  C6 复跑门禁    build + vet + `go test ./internal/...` + `go test -race ./internal/...` 四包全绿（本轮重跑，ui 包 22.9s）
  C7 真机截图    设置三行标签在 1440×900 直出图上量过；真机 `panel-settings.png` 的 ✕ 正常
  D1 设计一致    只重看 settings（受影响）：两列结构、标签对齐 ±2px、关闭键 ✕ 都对齐样张；不再有影响判断的差异
  C8 模块边界    拆分稳定（无文件 >600）；`renderOnce` 抽出未引入新状态

最重的一条：只剩文档层面的一处成品损坏——§4.6 处置表有三个字头被控制字符替换、两行表格被拆开，外加 §2.3 一个 wc 数字写错；不需要动代码。

修完回看：§4.6 的三处字头（`after-settings.png` / `renderOnce` / `filesPanelState`）与 §2.3 的 wc 行（playback 141），改完重跑一次 `go test ./internal/...` 即可。

### 3.4 第 4 轮（2026-11-28，复审 d91e7cf..4f4d855）

H1 已修。**先更正我上一轮的一个数**：§3.3 写的「实测 553 141 152 208 366 290」是我把第 2 轮（cd57581）的计数抄过来了，没有重新量；d91e7cf 抽出 `renderOnce` 之后 playback.go 是 146 行、panel.go 209、panel_views.go 291。所以旧 §2.3 唯一真正的错是把 playback 写成 152（应为 146），owner 现在写的 `553 146 152 209 366 291` 才是对的，比我报的准。

本轮核过的：

- **控制字符**：独立扫全文（`[\x00-\x08\x0B\x0C\x0E-\x1F]` 与孤立 CR）→ **0 个**；§4.6 六行表格全部单行完整，`after-settings.png` / `renderOnce()` / `filesPanelState.footer` 字头齐全；引用的证据文件在 `.dsh-tmp/ui-and-playback-fixes/evidence/` 里都存在。
- **§2.3 的 wc 数**：用 host `git show HEAD:internal/ui/*.go` 逐个数 → `553 146 152 209 366 291`，与工作区一致，「工作区与 HEAD blob 一致」这句话成立。
- **R5 引用行的 `variant-a-modal.html`**（§1.1:37）也恢复了——那处是同一根因吃掉的字头，我前几轮没审出来，owner 这次顺带修对了。

P3（不打回）：
- §4.8 校验列写「容器内 `wc -l` 与 `git show HEAD:…` 双跑一致」：容器里 git 用不了（`/src/.git` 指向 Windows 绝对路径，`git show` 报 `fatal: not a git repository`）。数字本身对，表述应改成「host 上 `git show` + 容器内 `wc -l`」。
- §1.1 的设计锁围栏写成 `` `yaml `` / `` ` ``（各一个反引号），那段 yaml 不会渲染成代码块；内容无误，属旧账。
- 证据图里 ✕ 显示为菱形（测试字体缺 U+2715，已申报且有真机图作证）。

判定：**可合并**（P0 0 / P1 0 / P2 0 / P3 3）

已测：
  C1 验收对账    AC1–AC9 均有测试或截图（前几轮逐条核过；本轮无代码变化，不重复判定）
  C2 变异抽查    本轮 diff 只有 `.docs/tasks/ui-and-playback-fixes.md`，无代码可变异；改为重跑全量 + `-race`
  C3 接线        无代码变化，沿用第 3 轮结论（`doAsync` 为 HUD/渲染两出口的唯一通道，变异已验红）
  C4 静默路径    与第 3 轮同（`history.Save` 失败静默，§2.6 已申报）
  C5 话术核对    H1 两条按上表复核通过；§2.3 现存数字与 HEAD 一致
  C6 复跑门禁    build + vet + `go test ./internal/...` + `go test -race ./internal/ui` 全绿（本轮重跑，ui 1.9s / race 24.2s）
  C7 真机截图    无新外观改动，证据集不变（`after-{files,history,settings,selected}.png` + 真机 `panel-*.png` + `endtest.txt`）
  D1 设计一致    本轮无外观改动；第 3 轮的 settings 比对结论继续有效（标签 ±2px、✕ 一致）
  C8 模块边界    六个文件 553/146/152/209/366/291，全 <600；无新增跨包 reach-in

最重的一条：没有可打回的问题——本轮只动文档，代码、测试、证据都停在第 3 轮已验证的状态。

合并前提醒（parent）：§5 的「裁定」行照抄 §4.7（用户 2026-11-28T21:08 批准两条偏离：历史续播忽略距结尾 ≤5s 的位置、打开视频底栏合计用文件大小），`Review:` 用 §3 标题里的 uuid `4fcba16e-d400-4d6c-b4d1-2350e544a7ce`；分支未推送远端（`git status -sb` 无 upstream），符合 R9。

### 3.5 第 5 轮（2026-11-28，复审 4f4d855..e510496，含文档 90fcb0a）

本轮只有两处：文档记录（90fcb0a 落盘第 4 轮结论）+ `eof_test.go` 加 `//go:build !mpv`（e510496）。先回答 owner 点名的问题。

**问：`eof_test.go` 加 `!mpv` 之后，`-tags mpv` 构建下播放器结尾/重放还有没有测试覆盖？**
**答：没有自动测试。** 逐条核过：

- `internal/player` 里断言 `Ended()` 与结尾重放的**只有** `eof_test.go`（`TestStubEndIsReachedAtDuration` / `TestStubPlayAfterEndRestarts` / `TestStubSeekBackAfterEndKeepsPlayingFromThere` / `TestStubPositionClampsToDuration` / `TestControllerPlayAllKeepsFinishedPanesReplayable`），它现在是 `!mpv`。
- `player_test.go` 里的 `fake.Ended()` 只是实现接口，**没有任何用例断言它**；`render_test.go`（`cgo && mpv`）只测 RenderFrame。
- `internal/ui/realmpv_test.go`（`cgo && mpv`）要 `MVPLAYER_SAMPLE` 才跑，且只验「帧进了画格」，不碰 Ended / Play-at-end。
- 所以生产路径（mpv `Engine` 的 `keep-open` / `eof-reached` / 结尾 seek 0）现在只靠**真机手测**：`evidence/endtest.txt`（pos=4967/5000 paused ended=true → 重放 1500 → 回拖 1732）。`engine_mpv.go` 自 901201a 起零改动（`git diff --stat 901201a..HEAD -- internal/player/` 只有 eof_test.go 两行），那份手测证据仍对应当前代码。

**属于「覆盖被缩小」还是「本来就不存在」？**
**本来就不存在；而且比「不存在」更糟——改动前 `-tags mpv` 下的测试包根本编不过。** 实跑证据：

```
# 把 eof_test.go 的 tag 去掉（= 4f4d855 的状态），用真 mpv 头文件做 Windows 交叉 vet：
$ CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  CGO_CFLAGS="-I/src/third_party/mpv/include" CGO_LDFLAGS="-L/src/third_party/mpv -lmpv" \
  go vet -tags mpv ./internal/player
  vet: internal/player/eof_test.go:9:29: undefined: stub
# 同一状态的更轻复现（CGO 关掉即可，不必等 libmpv）：
$ CGO_ENABLED=0 go vet -tags mpv ./internal/player   → vet: … undefined: stub
$ CGO_ENABLED=0 go test -tags mpv ./internal/player  → build failed（undefined: stubDuration ×6）
# 加回 tag（= HEAD）：
$ (同上 Windows 交叉) go vet -tags mpv ./internal/...            → rc=0
$ CGO_ENABLED=0 go vet -tags mpv ./internal/player               → rc=0
$ CGO_ENABLED=0 go vet ./internal/...                            → rc=0
```

原因在构建约束上：`engine_stub.go` 是 `!mpv`，mpv 构建里连 `stub` 类型都不存在，所以 `eof_test.go` 断言的对象在 mpv 下**不可能被测**——把它排除不是把覆盖变小，而是把「mpv 下整个 player 测试包 build failed」改成「能编、能跑」；被排除的用例测的是 stub 引擎，本来就不属于 mpv 实现。

**合并判定里怎么记账**：
- **不算回归、不算「覆盖被缩小」，不改变判定**：e510496 让项目门禁（`ci.yml:30`、`scripts/docker/build-windows.sh:101-103` 的 `go vet ./... && go vet -tags mpv ./...`）从红转绿，是修复而不是风险动作。
- 记 **P3 + 进 §5 遗留**：生产 mpv 引擎的结尾/重放没有自动测试。建议后续加一条 `cgo && mpv` + `MVPLAYER_SAMPLE` 门控的结尾用例（照 `realmpv_test.go` 的样子），或明确把「真机 `endtest.txt`」写成合并后的必验收项。
- **同时记我自己的漏**：第 1–4 轮我只跑了默认 tag 集的 `go vet`/`go test`，没跑 `-tags mpv` 那套——项目门禁本来就是两套 tag（`ci.yml:30`）。这次是打包脚本先发现的；本轮我已把 `-tags mpv` 的 Windows 交叉 vet 补跑过（`./internal/...` rc=0）。

另外核过（本轮 delta）：
- `90fcb0a` 只把我 §3.4 落盘，内容无改动；全文控制字符再扫 = 0，孤立 CR = 0。
- §4.9 的「只动测试文件构建标签，产品代码零改动」属实：`git diff 4f4d855..HEAD -- internal/` 只有那两行。
- `build/mvplayer.exe`、`third_party/mpv/*` 未被 git 跟踪（`git ls-files build third_party` 为空），符合「仓库只提交文本」。
- 默认 tag 集门禁重跑：`go test ./internal/...` 四包全绿。

判定：**可合并**（P0 0 / P1 0 / P2 0；新增 P3 1，沿用 P3 3）

最重的一条：mpv 引擎的结尾/重放没有自动测试——这是既有缺口，不是本轮造成的；本轮改动只是让 `-tags mpv` 下的测试包重新可编可跑。

合并前提醒（parent）：§5「遗留」请加两行——① mpv 引擎 EOF/重放补 `MVPLAYER_SAMPLE` 门控用例，或把真机 `endtest.txt` 写成必验收项；② 证据图里 ✕ 菱形（第 4 轮 P3）。裁定照抄 §4.7；`Review: 4fcba16e-d400-4d6c-b4d1-2350e544a7ce`。

---

## §4 修复记录

### 4.1 第 1 轮 findings 的处置（2026-11-28）

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|
| F1(P0) 设置两列 | `panel_views.go:settingsField` 改为「84px 标签列 + 右侧控件 + 说明在控件下方」；`after-settings.png` 重拍 | —（D1 截图） | — |
| F2(P0) 跨协程崩溃 | `playback.go` 发布 `renderPane{pane,pl,path}` 不可变快照；`history_io.go:recordHistory` 只读快照、锁内写 map；`hist` 的所有访问（`AddFile`/`refreshHistoryChip`/`sortedHistory`/`clearHistory`/`recordPane`）都进 `a.mu` | `TestHistoryWriteIsRaceFreeWhileEditingPanes`（`-race`） | 把 `recordHistory` 改回遍历 `a.panes` 读 `p.Path/p.pl` → 该用例报 4 条 `DATA RACE (recordHistory)`；恢复后全绿 |
| F3(P1) AC3 无测试 | 新增 `doAsync` 变量（`fyne.Do` 的替身）；`TestTickRoutesWidgetUpdatesThroughDoAsync` 把 `doAsync` 换成只计数并吞掉闭包，断言 HUD 文本不变 | 同左 | 把 `stepOnce` 里的 `doAsync(...)` 改成直接 `applyHUD(...)` → 该用例红（时间标签被改） |
| F4(P1) 行数超阈值 | `app.go` 拆出 `playback.go`(140) 与 `history_io.go`(152)；`panel.go` 拆成 `panel.go`(208)/`panel_widgets.go`(366)/`panel_views.go`(290) | `wc -l`（见 4.2） | — |
| F5(P1) 已选态缺证据 | `panelHost.showFilesAt` + `filesPanelState{model,rebuild,openBtn}`；`TestFilesPanelSelectedState` 勾选 2 个文件并落 `after-files-selected.png` | `TestFilesPanelSelectedState` | 不改 `openBtn` 计数文案 → 该用例红 |
| F6(P1) 历史当前行 | `historyRow.SetCurrent`：正在播的文件行 = accent-weak 底 + 2px 强调条 + 强调色「继续」；`after-history.png` 重拍 | `TestCapturePanels` + D1 | — |
| F7(P2) 负叠加显示 | `rates.go:overlayLabel` 按符号输出（`−0.25×` / `＋0.25×`） | `TestRateChipTracksOverlayAndSyncsPanes`（新增负值断言） | 改回固定 `＋` 前缀 → 该用例红 |
| F8(P2) 关历史仍记录 | `AddFile` 只在「未见过 + 开关开」时写新条目；`recordPane` 先查开关 | `TestHistoryDisabledRecordsNothing`（含暂停、移除两条路径） | 去掉 `recordPane` 的开关判断 → 该用例红 |
| F9(P2) 底栏合计 | 底栏改为「已选 N 个 · 合计 X.X GB」；选片前不打开文件拿不到时长，改用文件总大小 → §1.9 偏离申报（待用户裁定） | `TestFilesPanelSelectedState` | — |
| F10(P2) 注释与自检 | `stage.go` 注释改为 `maxFrameW/maxFrameH`；`AddFile` 注释与实现一致（已存在条目不再被 0 覆盖）；§2.5 的 grep 结论改为可复现命令（4.2） | `grep -rn "maxFrameEdge" internal/` → 无输出 | — |

### 4.2 复跑门禁（提交前，容器 `mvplayer-dev`）

```
$ go build ./internal/...            → OK
$ go vet ./internal/...              → OK
$ go test ./internal/...             → 四包全绿（含 5 个新用例）
$ go test -race ./internal/...       → 四包全绿，无 DATA RACE
$ wc -l internal/ui/{app,playback,history_io,panel,panel_widgets,panel_views}.go
        553  140  152  208  366  290      （阈值 600）
$ grep -rn "maxFrameEdge" internal/  → （无输出）
$ CGO_ENABLED=1 GOOS=windows ... go build -tags mpv ... → OK
$ (真机) 1700×950 上下布局连续运动素材 → 29.8 更新/秒（首轮同为 29.8，未回退）
```

### 4.3 P3 与措辞更正

- 历史时间改为「今天 / 昨天 / M-D HH:MM」（`relativeTime`），对齐样张。
- **更正 §2.4 的「设置 sheet 上边差 19px」**：设计件内区 y274–645、实现 y273–647，**差 ≤3px**。原结论来自一次被工具栏控件污染的全图 bbox，作废。
- **更正 §1.4 的视图命名**：实现是 `panelHost` 上的 `showFiles/showHistory/showSettings` 三个方法（代码在 `panel_views.go`），不是 `filesView/historyView/settingsView` 三个类型。
- **更正 §1.7 的 AC3 测试名**：实际是 `TestTickRoutesWidgetUpdatesThroughDoAsync`（不是 `TestTickRunsOnMainThread`）。
- **更正 §2.5 第 4 条的 grep 结论**：改为可复现的 `grep -rn "maxFrameEdge" internal/`（无输出）。
- 面板关闭按钮的 `✕` 改成 `×`（U+00D7）：测试驱动字体缺 U+2715，证据图里会渲染成菱形；`×` 各字体都有，12px 下与样张一致。
- UI-SPEC §5 的「已从 12:34 继续」3 秒提示仍未做（既有旧债，不在本轮 6 条内）→ §5 遗留。

### 4.4 证据（全部在 `.dsh-tmp/ui-and-playback-fixes/evidence/`）

- `design-{files,history,settings}.png`（1440×900，样张渲染）
- `after-{files,history,settings}.png`（1440×900 @DPR1，测试驱动canvas；与样张同视口，未缩放）
- `after-files-selected.png`（勾选 2 个的已选态）
- `endtest.txt`（真机 libmpv 结尾重放输出）

### 4.6 第 2 轮 findings 的处置（G1–G3 + P3）

| 编号 | 改了什么 | 钉住 / 证据 | 变异证据 |
|---|---|---|---|
| G1(P1) 标签列低 15px | `settingsField` 的标签列改为「22px 高块 + 顶部 2px 内边距」的 VBox + spacer（不再交给 Border 垂直居中）；重测三行：+2.0 / +2.0 / −1.5px（判据 ±2px） | `after-settings.png` 像素测量（见 §2.4 行） | — |
| G2(P1) §2 过期 | §2 整节按现树重写：改动清单改成「文件 + 符号」（不再写会漂移的行号）；§2.2 补第 2 轮 5 条用例；§2.4 更正设置位置 ≤3px、证据改直出、补 ✕ 字体说明；§2.5 第 4 条改成可复现 grep | §2 与 §4.3 不再互相矛盾 | — |
| G3(P2) 关闭键 × | 回退为 `✕`（与画格 HUD、与样张一致）；证据图里的菱形在 §2.4 注明是测试字体缺 U+2715（真机有系统字体回退，见 `panel-settings.png`） | `design-settings.png` / 真机 `panel-settings.png` | — |
| P3 renderLoop 无覆盖 | 抽出 `renderOnce()` + `TestRenderHandsFramesToFyneGoroutine`（吞掉 `doAsync` 后断言画格未被写像素） | 该用例 | `renderOnce` 里的 `doAsync` 换成直接 `SetFrame` → **FAIL** |
| P3 合计无断言 | `filesPanelState.footer` + `TestFilesPanelSelectedState` 断言「已选 2 个 · 合计 …」 | 该用例 | 删掉底栏合计 → **FAIL** |
| P3 引擎关闭后调用 | 不改代码；记入 §2.6 遗留（建议独立小任务给 `Position/Paused/Ended/RenderFrame` 加 `closed` 零值返回） | — | — |

### 4.7 用户裁定（2026-11-28T21:08）

「这俩都批准了，问题不大」——§1.9 的两条偏离均**批准**：
① 历史续播忽略「距结尾 ≤5s」的位置，从 0 开始；
② 「打开视频」底栏合计用**文件总大小**，不做时长探测。
两条已从「待裁定」改成「已批准」，实现按批准保留，不再挂起。

---

### 4.8 第 3 轮 H1 的处置（纯文档，2026-11-28）

| 项 | 修复 | 校验 |
|---|---|---|
| §4.6 三处字头被控制字符替换 | 整块 §4.6 用干净文本重写（`after-settings.png` / `renderOnce` / `filesPanelState` 均完整） | 全文扫 `0x00/0x07/0x08/0x0B/0x0C/0x0E/0x1B` → 0 个；§4.6 表格 6 行完整；四处文件名在证据目录里都存在 |
| §2.3 的 wc 数字 | 改为实跑值 `553 146 152 209 366 291`，并注明「工作区与 HEAD blob 一致」 | 容器内 `wc -l` 与 `git show HEAD:…` 双跑一致 |
| 顺带：R5 引用行的行内代码标记丢失 | 恢复 `variant-a-modal.html` 的反引号 | 全文反引号奇偶校验通过（只有代码围栏行为奇数） |

根因：有几处文档是「PowerShell 双引号 here-string → python」直接写进去的，PowerShell 把反引号当转义符（`` `a ``→BEL、`` `f ``→FF、`` `v ``→VT、`` `r ``→CR），于是以反引号开头的标识符被吃掉了字头。此后写文档一律先落文件再拼接，不再从 here-string 直接传内容。

---

### 4.9 收尾前的打包修复（2026-11-28，第 4 轮判「可合并」之后）

按 parent 要求用 `scripts/build-windows-docker.ps1`（默认带 `go vet` 两套 tag + 单测）出 Windows 包时，脚本在 `go vet -tags mpv ./...` 处失败：
`internal/player/eof_test.go` 引用的是只在 `!mpv` 下编译的 `stub` 类型。

- 改法：给 `eof_test.go` 加 `//go:build !mpv`（**只动测试文件的构建标签，产品代码零改动**）。
- 复跑：`go vet ./internal/...` OK；`go vet -tags mpv ./internal/player/` OK；打包脚本 exit 0，容器内 `go vet`（两套 tag）+ `go test ./...` 四包全绿。
- 产物：`build/mvplayer.exe`（24.5 MiB）+ `build/libmpv-2.dll`（116.1 MiB），PE 魔数 `MZ`；真机冒烟启动 6 秒：进程存活、窗口句柄非 0、退出干净。
- 说明：这一处是复审区间（`4f4d855`）之外的新改动，仅影响测试在 `-tags mpv` 下的可见性，供 parent 判断是否需要追加复审。

---

### 4.10 第 5 轮结论的记账（2026-11-28）

| 项 | 记账方式 |
|---|---|
| `eof_test.go` 加 `//go:build !mpv`（`e510496`） | **不算回归、不算「测试覆盖被缩小」**：mpv 构建下 `stub` 类型本就不存在，被排除的 5 条用例断言的是 stub 引擎；这处改动把 `-tags mpv` 下「整个 player 测试包编不过」变成「能编能跑」，项目门禁（`ci.yml` 的两套 tag）由红转绿 |
| 生产 mpv 引擎的结尾/重放**没有自动测试** | 记 **P3 + §5 遗留，不阻塞合并**：后续补一条 `cgo && mpv` + `MVPLAYER_SAMPLE` 门控的结尾用例（照 `internal/ui/realmpv_test.go` 的写法），或把真机 `evidence/endtest.txt` 写成合并后的**必验收项**。本轮按用户指示不补测试 |
| 证据图里 ✕ 显示为菱形 | 沿用 P3：测试驱动字体（NotoSansSC-VF）缺 U+2715，§2.4 已注明；真机 GL 渲染正常 |
| 用户裁定 | 照抄 §4.7（近结尾从 0 开始；合计用文件总大小），合并时由 parent 落进 §5 |

> 本轮没有代码改动；`engine_mpv.go` 自 `901201a` 起零改动，真机 `endtest.txt` 的证据仍对应当前代码。

---

## §5 收尾

- 闸口记录：
  - G1 规划：`check-alignment --verify-refs` exit 0（9 条需求可追溯）；用户 2026-11-28T18:58 选定样张 A，`DESIGN.lock` sha256 `1bc5f60b…`。
  - G3 第 1 轮 需修（P0 2 / P1 4 / P2 4 / P3 4）→ 第 2 轮 需修（0 / 2 / 1 / 3）→ 第 3 轮 需修（0 / 0 / 1 / 2，纯文档）→ 第 4 轮 **可合并**（0 / 0 / 0 / 3）→ 第 5 轮 delta 复审 **可合并**。
- 裁定：
  - 偏离申报 2 条，用户 2026-11-28T21:08「这俩都批准了，问题不大」：①历史续播忽略「距结尾 ≤5s」从 0 开始；②「打开视频」底栏合计用文件总大小（不做时长探测）。
  - 越界申报 1 处：`e510496`（`internal/player/eof_test.go` 加 `//go:build !mpv`，产品代码零改动）落在第 4 轮复审区间之外，已补第 5 轮 delta 复审，结论「不是覆盖缩小，是把 `-tags mpv` 下编不过的测试包变成能编能跑」。
- 合并：`e7c4034`，`Review: 4fcba16e-d400-4d6c-b4d1-2350e544a7ce`
- 合并后门禁：绿。main 上跑 `scripts/build-windows-docker.ps1`（容器内 `go vet` 两套 tag + 四包测试 + Windows 交叉编译 `-tags mpv` + PE/依赖校验）exit 0；`git status` 空。
- 清理：worktree `F:/programing/wt/ui-and-playback-fixes` 与分支 `task/ui-and-playback-fixes` 已删；owner 先清掉 `.dsh-tmp/ui-and-playback-fixes/` 下 136.6 MiB 过程产物并 `docker rm -f mvplayer-dev`，`.docs/` 留存件全部保留。
  清理后 `git worktree list` 只有 `F:/programing/mvplayer  e7c4034 [main]`。
- 遗留（进队列，均不阻塞）：
  1. 生产 mpv 引擎的结尾/重放**没有自动测试**（P3）——补一条 `cgo && mpv` + `MVPLAYER_SAMPLE` 门控用例，或把真机结尾重放列为合并后必验收项。
  2. 引擎 `Close` 后无 `closed` 守卫，快照里的 player 可能被再调一次（`760c9ca` 既有形态）——建议独立小任务给 `Position/Paused/Ended/RenderFrame` 加零值返回。
  3. 证据图里 `✕` 显示为菱形：测试驱动字体 NotoSansSC-VF 缺 U+2715，真机正常，无需修。
  4. UI-SPEC §5 的「已从 12:34 继续」3 秒提示未做（既有旧债，不在本轮 6 条内）。

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：已完成并合入 main（e7c4034）；未推送，等用户指令
已批：DESIGN.lock sha256 1bc5f60b…（2026-11-28T18:58，样张 A 居中浮层）
未做：git push origin main（用户明确发话才做）
勿动：internal/player/engine_mpv.go 的 cgo 指令（#cgo !windows pkg-config: mpv）
文档：.docs/tasks/ui-and-playback-fixes.md §0–§5
```
