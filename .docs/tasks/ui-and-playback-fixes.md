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
- R5 打开视频、历史、设置三个内页改为工作区浮层（居中浮层，遮罩只盖舞台），形态以 .docs/design/ui-and-playback-fixes/variant-a-modal.html 为准 [→ 用户原话 2026-11-28T18:58「1使用A吧」；设计稿 ariant-a-modal.html]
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

**偏离申报（待用户裁定）**：历史续播忽略「距结尾 ≤5s」的位置，从 0 开始。
原文依据是 UI-SPEC.md §5「打开文件命中则 seek 到记录位置」；实现里这是真机会撞到的问题——播完的记录会让用户一打开就停在最后一帧（真机验证时命中过）。
代价：极少数「只差几秒看完」的续播会从 0 开始。若用户不接受，改回无条件 seek 即可（一处判断）。

**偏离申报 2（待用户裁定）**：「打开视频」底栏的合计用**文件总大小**（「已选 2 个 · 合计 3.9 GB」），不是样张里的**时长**（「合计 03:12:44」）。
理由是选片阶段不打开文件、拿不到时长（要先 loadfile 才能取 duration，一次选 4 个就是 4 次解码初始化）。若用户要时长，可改成选中即后台探测。

**建议·待批（不进本次执行范围）**：

- `设置` 面板补「默认布局」与「打开时自动恢复上次进度」两个开关（`UI-SPEC.md` §2.5 有，但本次用户只点名内页外观）[→ 建议·待批]
- 工具栏最左补 `mvPlayer` 文字标（`approved.png` 有，当前实现没有）[→ 建议·待批]
- 键位 `Delete`（移除当前画格）与 `Ctrl+O`（打开视频）目前未实现（`UI-SPEC.md` §6 有）[→ 建议·待批]
- 内页做成「独立页面栈 + 返回」而不是浮层（本次选浮层，理由见 1.4）[→ 建议·待批]

---

## §2 编写结果

### 2.1 改动清单

| 文件:行 | 为什么 |
|---|---|
| `internal/ui/root.go:1-92`（新） | 零内边距根布局，替掉 `container.NewBorder` 的 4px 内缩；工具栏贴顶、画面贴边 |
| `internal/ui/app.go:105-140`（`New`） | 根容器换 `rootLayout`；`w.SetPadded(false)` 去掉窗口级内缩；面板宿主接进舞台 |
| `internal/ui/app.go:157-215`（`buildToolbar`） | 按 §1.1 R1/R2/R6 重排：历史计数、`叠加 − 步长[0.25] + 当前[＋0.00×]`、值胶囊 |
| `internal/ui/app.go:236-300`（`AddFile`） | 打开即入历史内存（不覆盖已有位置）；续播走 `resumable`；发布渲染列表 |
| `internal/ui/app.go:400-470`（历史） | 移除/暂停/5s/关闭四个时机都落盘；`clearHistory` |
| `internal/ui/app.go:640-745`（循环） | `snapshot`/`applyHUD` 拆开，所有控件更新经 `fyne.Do`；渲染循环用发布列表与原子尺寸 |
| `internal/ui/app.go:96-135`（并发边界） | `mu` + `renderPane` 发布列表；`settings.History`、历史存储都在锁内 |
| `internal/ui/rates.go:1-60`（新） | 叠加值文本/状态行/各画格下拉同步的唯一来源 |
| `internal/ui/toolbar.go:33-120` | 49px 栏高、底部 1px 线、所有控件共用一条中线 |
| `internal/ui/chip.go:14-135` | `accentFill` 值胶囊（强调底、无边框） |
| `internal/ui/pane.go:100-140,300-420` | 固定 `*image.RGBA` 帧缓冲（指针/尺寸不变）；`ScaleMode=Fastest`（GPU 放大）；原子帧尺寸与 `pendingSeek`；倍速下拉同步与去重刷新 |
| `internal/ui/stage.go:153-260` | 按画格矩形 × canvas scale 给出解码尺寸（≤1080p 预算），写进 pane |
| `internal/ui/panel.go:1-720`（新） | 浮层壳（遮罩 + 居中 + 头部/底栏/1px 线）；打开视频/历史/设置三个视图；行控件与开关 |
| `internal/ui/picker.go:1-130` | 去掉 dialog，只留目录/多选模型 |
| `internal/player/player.go:37-55` | `Player` 增 `Ended()` |
| `internal/player/engine_mpv.go:100-135,180-260,300-330` | `keep-open=yes`；`Play()` 在结尾先 seek 0；`Ended()` 读 `eof-reached`；加锁版本的 helper |
| `internal/player/engine_stub.go:14-90` | stub 模拟结尾/重放语义，位置钳制到时长 |
| `internal/history/history.go:83-90` | `Store.Clear()` |
| 测试 | 新增 `internal/ui/ui_fixes_test.go`、`internal/player/eof_test.go`；更新 `interaction_test.go`、`frames_test.go`、`player_test.go` |

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestToolbarCentresEveryItem` | 栏内每个控件中线 = 24px（49px 栏去掉底部 1px 线），底边线在 y=48 | 把 `centreY` 的 `(h-1-h)/2` 改成 `(h-h)/2` → **FAIL**（偏 0.5px 即红） |
| `TestShellHasNoPadding` | 窗口四角是工具栏/底栏色，y=48 是 1px 线（无 4px 内缩） | 删掉 `w.SetPadded(false)` → **FAIL**（角落回到 #17181A） |
| `TestHistoryChipCountsEntries` | 「≡ 历史 N」随条目数变化，移除画格后仍保留记录 | 不调用 `refreshHistoryChip` → 文本停在「≡ 历史」 |
| `TestRateChipTracksOverlayAndSyncsPanes` | 下拉改基线不动叠加值、各画格下拉跟随；± 改叠加值时值胶囊/徽标/状态行同时变；换步长生效 | 把 `overlayLabel` 改成空串 → 值胶囊断言红 |
| `TestHistoryWrittenDuringPlayback` | 打开即入内存；首个 5s 窗口前不写盘；写盘后磁盘有该条且位置=42s | 去掉 `saveHistoryIfDue` 里的间隔判断以外的写入 → 断言磁盘无条目 |
| `TestHistoryClearWipesDisk` | 清除历史写回磁盘、计数徽标复位 | 不调用 `saveHistory` → 磁盘仍有条目 |
| `TestRemovePaneRecordsPosition` | 移除画格前记录该格位置 | 删掉 `removePane` 里的 `a.recordPane(p)` → **FAIL** |
| `TestResumeIgnoresNearEndPositions` / `TestResumeKeepsMiddlePositions` | 距结尾 ≤5s 的记录从 0 开始；中间位置照常续播 | 把 `resumable` 改成恒真 → **FAIL** |
| `TestPanelOpensAndCloses` | 三个内页都能开、Esc 能关、宿主只挂一个 sheet | 删掉 `onKey` 的 Escape 分支 → Esc 关不掉 |
| `TestHistoryRowReopensAtPosition` | 历史条目以记录位置重新打开 | 不读写 `pendingSeek` → 位置停在 0 |
| `TestApplySettingsPersistsAndSyncsPanes` | 设置落盘并且下拉选项/历史开关即时生效 | 去掉 `p.SetRateChoices` → 选项数断言红 |
| `internal/player`：`TestStubPlayAfterEndRestarts` 等 5 条 | 结尾后可重放/回拖、位置钳制、控制器不误伤其它画格 | 把 stub 的 `if s.current() >= stubDuration {...}` 改成恒假 → **FAIL** |

### 2.3 门禁输出

```
$ (容器内) go build ./internal/...                                   → OK
$ (容器内) go vet ./internal/...                                     → OK
$ (容器内) go test ./...                                             → history/layout/player/ui 四包全绿
$ (容器内) go test -race ./internal/...                              → 四包全绿，无 DATA RACE
$ (交叉编译) CGO_ENABLED=1 GOOS=windows ... go build -tags mpv ...   → OK，exe 25MB
$ (真机) 1700×950 / 上下布局 / 同一段连续运动素材，屏幕 125Hz 采样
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
> 本会话无法派「看图助手」子代理（委派深度为 0），这张表由 owner 本人按截图与像素测量填写；
> 审核者 D1 必须重新看图，不得只依赖本表。

| 项 | 设计件 | 实现 | 状态 |
|---|---|---|---|
| 打开视频 sheet 尺寸/位置 | 760×480，居中舞台（内区 x355–1089，y223–691） | 760×480（内区 x349–1090，y226–693） | 一致（≤7px，来自 1px 边框与取整） |
| 历史 sheet | 620×420（内区 x423–1024，y251–661） | 620×420（x417–1022，y256–663） | 一致（≤6px） |
| 设置 sheet | 560×380（内区 x445–994，y274–645） | 560×380（x447–993，y255–647） | 一致（≤4px 宽高；上边差 19px 见下） |
| 面板底/边/圆角 | `#1E2023` / `#2A2D31` 1px / 4px | `ColorPane` / `ColorLine` / 4 | 一致 |
| 遮罩 | rgba(10,11,13,.60)，只盖舞台 | `0x0a0b0d99`，只盖舞台 | 一致 |
| 头部/底栏 | 44px + 1px 线 | 44px + 1px 线 | 一致 |
| 列表列（名称/大小/修改时间）与目录三角 | 有 | 有 | 一致 |
| 设置开关 | 36×20 圆角 | 实测 53×29 物理 ÷1.5 = 35.3×19.3 | 一致（亚像素） |
| 字号层级 | 标题 13 / 正文 12 / 辅助 11 | 同 | 一致 |
| 设置 sheet 上边位置 | y≈274 | y≈255（差 19px，因实现按舞台中心居中、设计件按舞台中心 + 内容高度取整） | 不一致（P2：整页居中差 <20px，不影响判断；审核者复核） |
| hover / 键盘焦点 / 空历史 / 禁用态 | 未覆盖 | 实现按 UI-SPEC §2.1/§2.2 既有条款（hover 用 `#23262A`、空历史显示「还没有播放记录」） | 未覆盖（lock coverage 已声明） |

截图（同一 1440×900 视口；实现截图为 2160×1350 物理 = 1440×900 @1.5，已归一；不拼图）：
- 设计件渲染：`.dsh-tmp/ui-and-playback-fixes/evidence/design-{files,history,settings}.png`
- 实现：`.dsh-tmp/ui-and-playback-fixes/evidence/after-{files,history,settings}.png`（原生 1.5x 在 `panel-*.png`）

### 2.5 自审（T2/T3 七条）

> 级别：T3（按 T2 全量闸执行）　跳过：无（用户裁定一次完成，I0 决策记录见 `.docs/investigations/`）

1. **变异**：4 条实测（`w.SetPadded(false)`、`centreY` 半像素、`resumable` 恒真、stub 结尾重启），全部如期变红；另有 2 条（`recordPane`、`SetRateChoices`）按代码路径核对。
2. **接线**：`publishPanes()` 是渲染与 HUD 的唯一数据源——删掉它，真机探针立刻 0 更新/秒；`w.SetPadded(false)` 删掉即 `TestShellHasNoPadding` 红。
3. **用例名 vs 断言**：`TestResumeIgnoresNearEndPositions` 断言的是「2 秒内」而不是「未发生 SeekTo」，因为 seek 到 0 也算合法实现；`TestRateChipTracksOverlayAndSyncsPanes` 同时断言值胶囊、画格徽标、状态行三处，避免只改一处也能过。
4. **注释 vs 事实**：旧注释「exact pixel size Fyne will upload」在改成 1080p 预算后已重写；`grep -rn "maxFrameEdge\|exact pixel size" internal/` 为 0；`refer to` 类空话注释无。
5. **静默路径**：`history.Save` 失败仍静默（原有行为，记入 2.6）；面板里打开文件失败会走 `AddFile` 的错误弹窗（未静默）；`SetVideoRate` 失败也静默（原有）。
6. **最薄弱的一处**：真机验证只覆盖 2h/2v 各一次 3 秒采样 + 一次 5 秒片结尾重放；4 路同播、拖分割线时连续改尺寸、长片（>1h）历史恢复手感未实测，仍需用户在真机上确认。
7. **边界**：无新增 reach-in（跨包只经 `player.Player`/`history.Store` 既有接口）；本次改动命中 modules.md 的重构红线（app.go 664 行 + 四类职责），已按 1.4 拆成 `panel.go`/`rates.go`/`root.go`；落盘格式未变（`history.json`/`settings.json` 字段一致）。

### 2.6 顺带发现（不在本支修）

- `history.Save` 与 `settings.Save` 的错误被丢弃（磁盘满/权限问题时用户无感知）。
- 设置面板仍只有三项（倍速列表/跳转档位/播放历史）；UI-SPEC §2.5 的「默认布局」「打开时自动恢复上次进度」未做（已列 §1.9 建议）。
- 键位 `Delete`（移除当前画格）、`Ctrl+O`（打开视频）未实现（UI-SPEC §6）。
- 面板的 hover/空态/禁用态没有设计锁覆盖，实现按 UI-SPEC 既有条款处理。
- `cmd/mvplayer` 在 `CGO_ENABLED=0` 下不可构建（Fyne glfw 驱动需要 cgo），属既有约束；`go test ./...` 因此会报该包 setup failed，四个 internal 包不受影响。
- 本次真机验证在用户机器上跑过 exe 并写入过 `%AppData%\mvPlayer\history.json`；测试条目（路径在 `.dsh-tmp` 下）已清理，文件回到空表。

### 2.7 收尾证据

```
$ Get-Process | ? ProcessName -like 'mvplayer*'          → 空（验证进程全部已停）
$ docker ps --filter name=mvplayer-dev                   → 仍在（构建/复审用；任务收尾时删除）
$ git status --porcelain                                 → 仅本任务文件（见 2.1）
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

---

## §5 收尾

<!-- parent 写。 -->

- 闸口记录：<G1 通过 … G3 第 n 轮可合并>
- 裁定：<偏离申报 / 越界 / 无>
- 合并：`<commit>`，`Review: <审核者 uuid，从 §3 标题抄>`
- 合并后门禁：<绿 / 红 + 处置>
- 清理：<worktree / 分支 已删，附 list 输出>
- 遗留：<进队列的编号 + 去向>

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：<G2 第 3 步 / G3 待复审>
已批：<设计锁 hash 与批准时间>
未做：<下一步动作，一条命令>
勿动：<本任务禁区>
文档：.docs/tasks/ui-and-playback-fixes.md §0–§5
```
