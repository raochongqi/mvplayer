# 任务文档：single-pane-flicker

状态：进行中
分支：`task/single-pane-flicker`
worktree：`F:/programing/mvplayer_wt/single-pane-flicker`

---

## §0 原始材料

```
用户原话（2026-11-29T09:30）：
「不过我又注意到一个bug：播放单个视频的时候，画面会偶尔出现闪烁/黑闪。播放2/3/4个视频则没有问题」

作品件：无
```

---

## §1 任务书与规划

### 1.0 定级与目标

定级：**T2** —— 修一个跨协程的帧交接竞态，要动 2 个源文件 + 新增回归测试，还要真机复测；
但不改公开接口、不改外观、不引入新依赖。

目标：单路播放时画面不再偶尔整块「黑一下」；无论 1 路还是 4 路，画格里的画面都连续可见。

### 1.1 需求（每条带来源）

- **R1** 播放单个视频时，画格画面不再出现偶发的整块闪烁/黑闪。 [→ 用户原话 2026-11-29T09:30]
- **R2** 2/3/4 路同时播放的现有表现不得回退。 [→ 用户原话 2026-11-29T09:30「播放2/3/4个视频则没有问题」]

外观：无

（改的是帧交接与缓冲区，不加控件、不改颜色/布局/交互外观。）

### 1.2 事实核对

调研独立成文：`.docs/investigations/single-pane-flicker.md`（结论 + 8 条证据 + 测量方法）。

摘要（全部实测，判据为「应用自己上屏的帧」，不是屏幕抓图）：

- Fyne 纹理 shader 对 `alpha < 0.01` 的像素 `discard` → 透明帧 = 画格底色 `#1E2023` 透出 = 用户看到的黑闪。
- 真机单路 1080p 连播：1964 次视频纹理上传中 **35 次整帧透明（1.8%）、56 次部分透明（2.9%）**。
- 应用前缓冲（swap 后 `glReadPixels`）读到过一帧视频区 = `32.33`（`#1E2023` 亮度 31.7），
  同帧纹理 `alpha0=2073600/2073600` → 应用确实上屏过没有画面的帧。
- 竞态点：`internal/ui/playback.go:94-98` 把引擎自己的 `image.RGBA` 交给 `doAsync` 稍后拷，
  而 `internal/player/engine_mpv.go:283-299` 每 2 个 tick 就重写同一块缓冲，中间无握手；
  `internal/ui/pane.go:355` 的 `draw.Draw` 正是那次迟到的读。
- 与纹理尺寸无关：解码上限临时降到 960×540 重测，同类异常照旧。
- 屏幕 BitBlt 判据会误报（75s 报 23 次，其中 22 次应用缓冲里其实有画面）——取证只认应用内读数。

### 1.3 范围

- 文件所有权：
  - `internal/ui/playback.go`（`renderOnce` 的交接处）
  - `internal/ui/pane.go`（握手门字段 + `SetFrame` 的 alpha 兜底）
  - `internal/ui/handoff_test.go`（新增测试）
  - `.docs/tasks/single-pane-flicker.md`、`.docs/investigations/single-pane-flicker.md`
- 禁止触碰：`internal/player/**`（热区，尤其 `engine_mpv.go`）、`internal/layout/**`、
  `internal/ui/stage.go`、`scripts/**`、`.github/**`。
- 预计时长：2 小时（含 2 次容器门禁约 12 分钟、真机复测约 8 分钟）。
- 影响面：不改任何导出符号；`Pane` 只新增 2 个包内方法 + 1 个字段；
  `playback.go`/`pane.go` 净增约 30 行，不触发重构阈值。

### 1.4 结构动作（宏观）

选中：**已有接口吸收** —— `player.VideoRenderer` / `player.Player` 一个字都不改，
只把现有交接调用的**时序**固定下来。

**三件必答**：

1. **缝在哪**：`internal/ui/playback.go` 的 `renderOnce`（渲染 → 交接）与
   `internal/ui/pane.go` 的 `SetFrame`（拷贝 → 刷新）。下次同类问题（帧撕裂、丢帧、冻结）
   都落在这两处，不需要再碰引擎。
2. **公开符号怎么变**：不变。新增的 `Pane.beginHandoff()/endHandoff()` 都是包内小写方法；
   `handoff atomic.Bool` 是包内字段。审核者可以去数 `git diff` 里的导出符号：应为 0。
3. **不选「不建」的理由**：这是一次竞态修复，不是症状补丁；如果只加 alpha 兜底而不修握手，
   撕裂帧仍会以「半张画面颜色不对」的形式出现，等于把问题换个样子留着。

### 1.5 实现步骤（微观）

| # | 做什么（单元） | 动哪里 | 依赖 |
|---|---|---|---|
| 1 | `Pane` 新增 `handoff atomic.Bool` 与 `beginHandoff()/endHandoff()`（单槽门：同一时刻只允许一帧在交接） | `internal/ui/pane.go`（`pendingSeek` 附近） | — |
| 2 | `renderOnce`：进渲染前 `beginHandoff()`，失败则跳过该格本 tick；`RenderFrame` 失败/nil 时立即 `endHandoff()`；交接闭包里 `defer endHandoff()` | `internal/ui/playback.go:84-99` | 1 |
| 3 | `SetFrame`：拷完后把 `p.frame` 的 alpha 统一置 `0xff`（视频不透明；mpv `rgb0` 的填充位不携带画面信息） | `internal/ui/pane.go:341-360` | 1 |
| 4 | 新增测试：握手串行化（fake 渲染器记录「拷贝未完成就再次渲染」= 0）+ 透明源兜底 | `internal/ui/handoff_test.go` | 2、3 |
| 5 | 真机复测：借 `.dsh-tmp` 里的探针版 Fyne 跑同一套采样，确认纹理 alpha 异常与应用上屏空白帧都归零 | `.dsh-tmp/single-pane-flicker/`（不进 git） | 1–3 |

### 1.6 容易错忘漏的地方（≥3）

- **门必须每条路径都释放**：`RenderFrame` 返回 false、`img == nil`、`doAsync` 闭包因为退出流程没跑，
  任一漏掉该画格就永久停更（表现为「某一格卡住」）。闭包里用 `defer`，同步失败路径立刻释放。
- **不能在渲染协程里写 `p.frame`**：把拷贝挪到渲染协程会让渲染侧与 Fyne 的纹理上传抢同一块内存，
  比现在更危险。拷贝必须留在 `SetFrame`（Fyne 主线程），只把「什么时候可以渲染」管住。
- **不要在持有 engine 互斥锁时调 `fyne.Do`**：`RenderFrame` 自己加锁/解锁，外层不要再套锁，
  否则主线程排队时会把渲染循环和界面互相卡死。
- **丢帧要能恢复**：主线程慢时跳过渲染是预期行为，但主线程一旦追上，下一 tick 必须立刻恢复正常出画；
  测试里要覆盖「连续跳过两次后仍能出帧」。
- **多路互不阻塞**：门是每格独立的；4 路同播时某一格丢帧不能让其它格停。
- **alpha 兜底只改 alpha**：`draw.Draw` 已经拷完 RGB，不要再动 RGB（否则 4K/宽画格会多一次全量写）。

### 1.7 验收标准 → 测试

| AC | 测试名 / 取证 |
|---|---|
| AC1 单路 1080p 连播时不再出现透明/半透明视频帧 | 真机探针：`trace.log` 中 `PIX … alpha0>0` 计数 = 0（75s，≥1500 次上传） |
| AC2 应用上屏的帧里画格区不再出现底色 | 真机探针：`FB`/`FRONT` 采样中视频区 < 60（底色）的帧数 = 0 |
| AC3 渲染循环不会在上一帧尚未拷进画布时重写缓冲 | `TestRenderSkipsWhileHandoffOutstanding` |
| AC4 源帧 alpha 缺失时画格仍显示画面 | `TestSetFrameForcesOpaqueAlpha` |
| AC5 跳过若干帧后能恢复出画；4 路互不阻塞 | `TestHandoffResumesAfterSkip`、`TestHandoffPerPaneIndependent` |

### 1.8 参考与交付

- 参考文档：`.docs/investigations/single-pane-flicker.md`（证据与测量方法）、
  本仓既有教训 `.docs/00-STATUS.md`「帧缓冲复用不能跨尺寸」一条。
- 交付物：代码（2 文件）、测试（`handoff_test.go`）、本任务文档 §2–§4；
  真机证据留在 `.dsh-tmp/single-pane-flicker/`，不进 git。

---

## §2 编写结果

### 2.1 改动清单

| 文件:行 | 为什么 |
|---|---|
| `internal/ui/pane.go:143-150` | `Pane.handoff atomic.Bool`：单槽握手门（同一时刻只允许一帧在交接） |
| `internal/ui/pane.go:344-353` | `beginHandoff()`（CAS 占位，占不到就本 tick 跳过该格）/ `endHandoff()`（释放） |
| `internal/ui/pane.go:375-384` | `SetFrame` 拷完把 `p.frame` 的 alpha 统一置 `0xff`：视频不透明，mpv `rgb0` 的填充位不该决定这一帧看不看得见 |
| `internal/ui/playback.go:84-116` | `renderOnce` 改成「先占门再渲染」：占不到就跳过；渲染失败立刻放门；交接闭包里 `defer` 放门 |
| `internal/ui/handoff_test.go:1-171` | 新增 5 条回归测试（见 2.2） |

净变化：`+28`（pane.go）、`+18/-3`（playback.go）、`+171`（新测试）。无导出符号变化，无新依赖。

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestRenderSkipsWhileHandoffOutstanding` | 一帧还在飞的时候渲染器不得再跑；队列里的帧落地后必须立刻恢复出画（calls 1→1→2） | M1a 整段删掉门判断 → 红 `internal/ui/handoff_test.go:68 handoff released before the canvas copied the frame`；M1b 保留 `beginHandoff()` 但忽略返回值 → 红 `:74 decoder ran while a frame was still in flight: calls=2 want 1`；M3 闭包去掉 `defer` → 红 `:81 handoff still held after the frame reached the canvas` |
| `TestHandoffReleasedOnDecodeFailure` | 渲染失败也必须放门，否则该格永久停更 | M2 失败路径不 `endHandoff` → 红 `:97 handoff left held after a failed decode` |
| `TestHandoffPerPaneIndependent` | 门是每格独立的：**四路**全开，第 1 格在交接，其余 3 格同一 tick 照常出画（断言 0 / 1 / 1 / 1） | M5 `beginHandoff` 恒真 → 红 `:118 first pane decoded while its frame was in flight: calls=1` |
| `TestSetFrameForcesOpaqueAlpha` | 源帧 alpha=0 时画格仍不透明，且 RGB 不被改动 | M4 删掉 alpha 兜底 → 红 `:144 alpha at pixel 0 = 0, want 255` |
| `TestRenderLoopReleasesHandoffOnRealPath` | 用测试驱动真实的 `fyne.Do`（同步执行）连跑 3 轮：门每轮都释放、每轮都出帧 | M3 → 红 `:162 pass 0 left the handoff held` |

**测试名替换（复审 F2，按审核者要求记在 §2 而不是改 §1）**：§1.7 的 AC5 原名 `TestHandoffResumesAfterSkip`，
实现里没有这个用例；该行为由 `TestRenderSkipsWhileHandoffOutstanding` 的 calls 1→1→2 覆盖。
「4 路互不阻塞」原来只起了 2 路，现改为 4 路（`newHandoffApp(t, 4)`，逐格断言），口径与 §1.7 一致。

5 条变异全部实跑（M1a/M1b、M2、M3、M4、M5），还原后 `git diff` 逐项核对；还原后再跑一遍全绿。

### 2.3 门禁输出

```
$ pwsh -NoProfile -File scripts/build-windows-docker.ps1
==> go vet (both tag sets) + unit tests
?   	mvplayer/cmd/mvplayer	[no test files]
ok  	mvplayer/internal/history	(cached)
ok  	mvplayer/internal/layout	(cached)
ok  	mvplayer/internal/player	(cached)
ok  	mvplayer/internal/ui	2.351s
==> artefacts
libmpv-2.dll 116.10 MiB   mvplayer.exe 24.50 MiB（PE magic 77,90）
exit 0
```

（复审后另跑：`go test -race ./internal/ui/` 由审核者执行 → `ok 22.7s`。）

真机复测：同一套探针、同一台机器、同一素材（`%USERPROFILE%\Desktop\mov_bbb.mp4`，10.03s，单路 1280×722 画格、
解码目标 1920×1080；四路为 637×357 画格）。每阶段 90s，只统计**稳态**帧（最后一个画格出现 1s 之后，
排除「刚打开文件、新画格还没出第一帧」的过渡帧）。工具与留存文件见 `.docs/investigations/single-pane-flicker.md`。

| 阶段 | 稳态帧 | 纹理上传 | alpha 异常 | 上屏空白帧 | FB 最小 |
|---|---|---|---|---|---|
| 修复前 · 单路 | 2271 | 2105 | **77（3.7%）** | **75（3.3%）** | 32.33 |
| 修复后 · 单路 | 2679 | 2527 | **0** | **0** | 68.74 |
| 修复前 · 四路 | 3009 | 2960 | 0 | 0 | 84.96 |
| 修复后 · 四路 | 2968 | 2905 | **0** | **0** | 84.96 |

- **单路**：稳态 2105 次上传里 77 次 alpha 异常 = 30 次整帧透明（1.4%）+ 47 次部分透明（2.2%）→ 全部归零；上屏空白帧从 75 次降到 0 次。
  修复前稳态 77 次 alpha 异常里有 **74 次当帧的 FB 采样就是画格底色**（整轮 78 次里 75 次），这就是用户看到的黑闪的直接因果对。
> **与 §1.2 的口径差异**：§1.2 记的「1964 次上传 / 35 次整帧透明 / 56 次部分透明」来自首版探针那一次运行，
> 那份 `trace.log` 在提交前被清理掉了（复审 F1、F5）。本表与调研文档改用仍留存的四份 trace，
> 口径是「稳态窗口 + 背缓冲（FB）判据」。§1 按审核要求不动。

- **四路**：修复前后稳态都是 0（与用户「2/3/4 路没问题」一致），但**开画格阶段**（1→2→3→4 的过渡）
  修复前有 15 次 alpha 异常 / 14 帧空白，修复后整轮 0 次。
- 「为什么只有单路闪」也有解释：这个竞态要主线程落后一帧才触发，单路整窗 1080p 是一帧里最大的拷贝 + 上传，
  只有它能稳定把主线程拖到那个窗口里。

### 2.4 设计一致性（有设计稿时）

不适用：`外观：无`（§1.1）。`git diff` 不含任何 widget/theme/布局改动；
探针只用于测量，未进入提交（`third_party/fyne` 已删除，`go.mod` 已还原）。

### 2.5 自审（T2/T3 七条；T1 只做 1/4/5）

> 级别：T2　跳过：无（I0 调研在 §1.2 与 `.docs/investigations/single-pane-flicker.md`；外观批准不适用）

1. **变异**：M1a 整段删门判断 → `:68` 红；M1b 忽略占位结果 → `:74` 红；M2 失败路径不放门 → `:97` 红；
   M3 闭包不 `defer` 放门 → `:81`、`:158` 红；M4 删 alpha 兜底 → `:140` 红；M5 门恒真 → `:118` 红。
   六条都实跑，还原后核对过 `git diff`。
2. **接线**：`internal/ui/playback.go:100` 的 `if !rp.pane.beginHandoff() { continue }` 是生产唯一闸口，
   整段删掉或忽略返回值都立刻红（M1a/M1b）；`internal/ui/playback.go:110` 的 `defer pane.endHandoff()`
   由 M3 钉住。`renderLoop`（33ms ticker）→ `renderOnce` 这条调用链只在真机上跑，单测覆盖的是 `renderOnce`
   这个缝；真机证据在 2.3，且判据是应用内 FB 读数，不是屏幕抓图。
3. **用例名 vs 断言**：`SkipsWhileHandoffOutstanding` 断言「第二次 `renderOnce` 期间 `RenderFrame` 调用数不增长」
   且「放行后增长」，不是「没有 panic」；`PerPaneIndependent` 断言四格 0/1/1/1；`ForcesOpaqueAlpha` 逐字节检查
   alpha 且同时断言 RGB 不变；`ReleasesHandoffOnRealPath` 断言 3 轮都是「门已释放 + 出了帧」。
4. **注释 vs 事实**：`Pane.handoff` 注释的因果链与调研文档证据 1/2/3 对应；`SetFrame` 新注释
   「canvas shader discards pixels whose alpha is near zero」对应 `shaders/simple.frag` 的
   `if(texColor.a < 0.01) discard;`（Fyne 2.8.2 源码）。代码注释里没有未实测的数字。
5. **静默路径**：主线程忙时该格丢一帧、下一 tick 恢复（calls 1→1→2 钉住）；`RenderFrame` 失败保留上一帧并立即放门；
   `doAsync` 若因退出流程不再执行闭包，门会一直占着，但进程随即结束，不是可恢复状态；
   `removePane`/`Clear` 之后迟到的 `SetFrame` 只会写进已隐藏的画格（与修改前一致），门照样释放。
6. **最薄弱的一处**：门的正确性依赖「`doAsync` 最终一定执行闭包」这一条契约（正常运行时成立；单测用替换
   `doAsync` 模拟延迟，模拟不了「永不执行」）。其次是 `SetFrame` 里那趟 alpha 全量写（1080p 207 万次字节写）：
   真机 4 阶段共 24.6 秒稳态、约 11 900 次上传没有出现丢帧或卡顿，但没有单独量它的耗时；
   四路同播时每格各跑一趟，代价按画格像素数线性下降（637×357 只有 1080p 的 11%）。
7. **边界**：无新依赖、无新导出符号（`beginHandoff/endHandoff/handoff` 全在包内；`git diff` 导出符号增 0）；
   改动落在 §1.3 声明的 2 个源文件 + 1 个新测试文件 + 两份 `.docs`；未触发重构阈值；
   `gofmt` 对新增测试文件干净（`pane.go` 的双空行是既有基线问题，未顺手改）；
   越界申报：无。

### 2.6 顺带发现（不在本支修）

- **屏幕 BitBlt 抓图在这类问题上有很高误报率**（修复前 75s 报 23 次，其中 22 次应用缓冲里其实有画面；
  修复后同一判据 0 次）。取证结论只认应用内读数；本驱动上**前缓冲**读回还会偶发返回 0
  （`front-reads-zero=5..6`），所以判据用 swap 前的背缓冲（FB）。已写进调研文档。
- 用户没回答的「22 次抓图报警是否为探针噪声」按 owner 判断处理：**不另开任务**；
  本修法已把可测的根因（透明帧）清零，剩余风险由用户真机验收——若届时仍肉眼可见闪，
  再按新线索开任务（用户 2026-11-29T10:47 批准）。
- `engine_mpv.go` 里「帧缓冲复用不能跨尺寸」那条旧注释对应的历史缺陷与本轮同源（都是交接时序），
  但那处已经是正确实现，未改动。
- 四路稳态在修复前也不触发（0 异常 / 0 空白），说明这个竞态对「一帧多大」敏感；
  若以后把解码目标放大（例如去掉 1080p 上限、支持 4K），四路也会进入同样的窗口，本修法那时仍然是闸。

### 2.7 收尾证据

```
$ Get-Process mvplayer -ErrorAction SilentlyContinue | Select-Object Id
（无输出：真机测试用 WM_CLOSE 正常退出）

$ docker ps --format '{{.ID}} {{.Image}}'
（无输出：构建与测试容器都是 --rm）

$ git status --porcelain
（提交后应为空）
```

---
## §3 审查意见

<!-- owner 写标题：`## §3 审查意见（审核者 <标识>）`，合并提交的 Review: 从这里抄。 -->

### 3.1 第 1 轮（审核者 owner4/reviewer-flicker，2026-11-29）

区间 `b575c3c0..030d28f`。核对基线：工作区 `git status --porcelain` 为空；`mut/pane.go.bak`、`mut/playback.go.bak`
与 HEAD 逐字节一致。

```
判定：需修
P0：0   P1：1   P2：2   P3：1（不打回）
```

**已测**

- **C1 验收对账** — **不过**。AC3/AC4/AC5 的行为有测试且我实跑过；**AC1/AC2 的唯一原始读数 `trace.log`
  与产生它的 Fyne 探针都已删除，仓库里没有任何可复核或可重跑的落点**（F1）。
- **C2 变异抽查**（4 条，含 1 条自加）— 全红，且每次 `git checkout -- <file>` 后 `git status --porcelain` 为空：
  M1 删门判断 → 红（`handoff released before the canvas copied the frame` /`first pane decoded while its frame was in flight`）；
  M2 失败路径不放门 → 红（`handoff left held after a failed decode`）；
  M3 闭包去掉 `defer pane.endHandoff()` → 红（`handoff still held after the frame reached the canvas`、`pass 0 left the handoff held`）；
  M4 删 alpha 兜底 → 红（`alpha at pixel 0 = 0, want 255`）。
- **C3 接线** — `internal/ui/playback.go:100`（`if !rp.pane.beginHandoff() { continue }`）与 `:110`（`defer pane.endHandoff()`）
  就是生产闸口：删/改任一处都有测试红（M1/M3），不是「测了别的路径」。**通过**。
- **C4 静默路径** — 主线程落后时该格丢一帧、下一 tick 恢复（`TestRenderSkipsWhileHandoffOutstanding` 的 calls 1→1→2 钉住）；
  解码失败保留上一帧并立即放门。没有新增需要提示用户的失败态。**通过**。
- **C5 话术核对** — 「无导出符号变化」：diff 新增符号只有包内小写 `beginHandoff/endHandoff`，**通过**；
  「`third_party/fyne` 已删除、`go.mod` 已还原」：`git ls-tree HEAD third_party` 空、`git diff b575c3c..HEAD -- go.mod go.sum` 空，**通过**；
  「`gofmt` 对新增测试干净、`pane.go` 双空行是既有基线」：`gofmt -l` 只报 `pane.go`，其 `gofmt -d` 指向的空行在 base 版本同样存在，**通过**；
  §2.2 的 M1 报错引文与实际变异不符（F4，P3）。
- **C6 复跑门禁** — 容器 `golang:1.27.4-bookworm`（卷挂载仓库 + 既有 gomod/gobuild 缓存）：
  `go test ./internal/... -count=1` → history/layout/player/ui 四包 `ok`（ui 2.2s）；
  `go vet ./... && go vet -tags mpv ./...` → 无输出 exit 0；
  `go test -race ./internal/ui/` → `ok 22.7s`。**通过**。
- **C7 真机截图** — 有：`.dsh-tmp/single-pane-flicker/evidence/final-smoke.png`（1942×1256，1 路播放 00:04/00:10，
  画面、标题、进度条、状态栏都在）。能证明「能出画」，不能证明「不再偶发闪」。
- **D1 设计一致** — N/A：§1.1 写 `外观：无`，diff 不含任何 widget/theme/布局改动。
- **C8 模块边界与抽象** — 无层依赖门禁（本仓 overlay 该项为「无」）；无新增跨模块 import（唯一 import 变化在新测试里，
  `mvplayer/internal/player`）；签名无 `any`、无位置参数堆叠；按 §1.4「已有接口吸收」对账：导出符号增 0、
  旧调用点全保留、缝落在声明的 `renderOnce`/`SetFrame`。**通过**。

**Findings**

```
F1(P1) C1 验收对账 | .dsh-tmp/single-pane-flicker/evidence/trace.log（AC1/AC2 的唯一判据）不存在
  repro: Test-Path .dsh-tmp/single-pane-flicker/evidence/trace.log → False；
         git grep -n MVPLAYER_TRACE → 只命中 .docs/investigations/single-pane-flicker.md:45
         （探针补丁 third_party/fyne + trace_diag.go 已随清理删除，patch.ps1/patch2.ps1 只补 drive.ps1）
  expectations: AC1（0 次透明/半透明上传）、AC2（FB/FRONT 无底色帧）能被一条测试、一张同视口图或一条可复现命令钉住
  actual: 只剩 §2.3 的转述数字；留存的 scan-fixed.csv 是屏幕级 BitBlt 判据（1980 样本 0 暗帧），
          而调研文档「未解决」自己写该判据误报率 22/23，不能用它替代 AC2 的 FB/FRONT 判据
  impact: 合并后无法复核用户报的黑闪是否真的消失；若修复没生效，只能等用户再撞见

F2(P2) C1/C5 | .docs/tasks/single-pane-flicker.md:113
  repro: git grep -n '^func Test' HEAD -- internal/ui/handoff_test.go → 5 条，无 TestHandoffResumesAfterSkip；
         TestHandoffPerPaneIndependent 用 newHandoffApp(t, 2)，只起 2 个画格
  expectations: AC 表指向真实存在的测试；「4 路互不阻塞」被 4 路验证
  actual: 名字查不到（该行为实际由 TestRenderSkipsWhileHandoffOutstanding 的 calls 1→1→2 覆盖），
          4 路只测了 2 路，§2 也没申报这处替换
  impact: 合并提交里会抄进一条查不到的测试名；用户原话 R2 的 4 路分支在文档中没有落点

F3(P2) C1/R2 | §2.3 真机复测只有单路
  repro: .dsh-tmp/single-pane-flicker/evidence 下修复后（>10:45）证据只有单路：scan-fixed.csv（10:48–10:50）、
         final-smoke.png（10:53）；两份多路图 rm-08-twopane.png(10:23) 都在修复前
  expectations: 对 R2 做一次修复后 2/3/4 路同播的真机复核（60s+ 读数或截图）
  actual: 只有 2 个 fake 渲染器的单测，不涉真实拷贝、GL 上传、主线程排队
  impact: 本次改动的核心是「主线程落后就丢帧」，4 路同播正是该策略压力最大的场景，
          而用户在 §0 明确要求 2/3/4 路表现不得回退

F4(P3，不打回) C5 | .docs/tasks/single-pane-flicker.md:142
  repro: 按 §2.2 的 M1「去掉门判断」实跑，先红的是 internal/ui/handoff_test.go:68
         `handoff released before the canvas copied the frame`，不是引文里的
         `decoder ran while a frame was still in flight: calls=2 want 1`（后者对应「调 beginHandoff 但忽略返回值」）
  expectations: 变异描述与引用的报错一致
  actual: 描述与证据差一个变异
  impact: 不影响行为，只是 §2 的变异记录不能逐字复现
```

**最重的一条**：修复本身站得住——机制（单槽门 + 每格独立，`fyne.Do` 在 2.8.2 确为不等待的 `DoFromGoroutine(fn,false)`，
门确实生效）、接线、变异、`-race` 我都核过，没发现代码缺陷；但 AC1/AC2 的原始读数与产生它的探针都已删除，
R1 目前只剩 owner 的转述，这一条我不能背书。

**修完回看**：F1（重新落一份可复核的 trace，或就「以屏幕级证据替代根因级 AC」按 §1 的偏离格式写清原文/理由/代价/
影响哪条验收，交用户裁定）、F3（补一次修复后多路真机复核）。F2 的修法建议在 §2 显式记一句测试名替换与 2 路/4 路的口径，
不要改 §1。F1/F3 之外的代码不用动。

### 3.2 第 2 轮（审核者 owner4/reviewer-flicker2，2026-11-29）

区间 `b575c3c0..f3b2ff4`；增量 `030d28f..f3b2ff4` 只动 `handoff_test.go` 与两份文档，生产码与第 1 轮逐字节一致。
基线：`git status --porcelain` 为空；四次变异后都用 `git checkout --` 还原并复核为空。

```
判定：需修
P0：0   P1：0   P2：1   P3：2（不打回）
```

**上一轮 findings 复核**

- **F1 已修**。按 `analyze-trace.ps1` 重算四份 `evidence/trace-{pre,post}-{single,four}.log`，
  §2.3 表里 12 个数字**逐个**对上（pre-single 2271/2105/77/75/32.33；post-single 2679/2527/0/0/68.74；
  pre-four 3009/2960/0/0/84.96；post-four 2968/2905/0/0/84.96），四路开画格阶段 pre 15 异常/14 配对空白、post 0。
  证据真实性两条旁证：① `probe-fyne.ps1` 的 9 处补丁锚点在本机
  `%USERPROFILE%\go\pkg\mod\fyne.io\fyne\v2@v2.8.2` 上全部各命中 1 次（脚本遇不到锚点会 throw），
  说明这套仪器现在真的能重建；② pre 日志里有 31 条 `alpha0=2073600/2073600`，这在带 alpha 兜底的构建里不可能出现，
  所以 pre/pos 两组确实是「无兜底 / 有兜底」两个二进制跑出来的。
- **F2 已修**：`TestHandoffPerPaneIndependent` 现为 4 路、逐格断言；§2.2 补了测试名替换说明，§1.7 未改（符合上轮建议）。
- **F3 已修**：四路修复后 90s 稳态 2968 帧 / 2905 上传 / 0 异常 / 0 空白（我刚重算过，一致）。
- **F4 已修**：按 M1a「整段删门判断」实跑，首红确实是 `internal/ui/handoff_test.go:68 handoff released before the canvas copied the frame`，与 §2.2 引文一致。

**已测**

- **C1 验收对账** — 过（但见 F5）。AC3/AC4/AC5 有测试且我实跑；AC1/AC2 现有「四份原始 trace + 三条重跑命令 + 分析脚本」，
  我在本机复算过全部分析数字。
- **C2 变异抽查**（4 条，含 1 条新变异）— 全红，还原后 `git status --porcelain` 为空：
  M5 `beginHandoff` 恒真 → `:68`、`:118`；M4 删 alpha 兜底 → `:144 alpha at pixel 0 = 0, want 255`；
  M3 闭包去掉 `defer endHandoff` → `:81`、`:162`；M1a 删门判断 → `:68`。
- **C3 接线** — `internal/ui/playback.go:100`（占门失败 `continue`）与 `:110`（`defer pane.endHandoff()`）
  就是生产闸口：M5/M1a 打的是第一处，M3 打的是第二处，都有测试红。通过。
- **C4 静默路径** — 主线程落后时该格本 tick 丢帧、下一 tick 恢复（`calls 1→1→2`）；解码失败立即放门、保留上一帧；
  `doAsync` 因退出流程不执行时门一直占着但进程随即结束（§2.5-5 已申报）。没有需要提示用户的新失败态。通过。
- **C5 话术核对** — 除 F5 外通过。「无导出符号变化」：`git diff b575c3c..HEAD -- internal/` 里新增的
  `countingRenderer/newHandoffApp/Test*` 全在 `_test.go`，生产码导出符号 +0；
  「`third_party/fyne` 已删除、`go.mod` 已还原」：`third_party/` 下只剩 `mpv`，`go.mod` 无 `replace`，
  `git diff b575c3c..HEAD -- go.mod go.sum` 为空；「gofmt 对新增测试干净」：`gofmt -l internal/ui/` 报 8 个既有文件，
  不含 `handoff_test.go`。§2.2 的行号引文有两处过期 → F6。
- **C6 复跑门禁** — 容器 `golang:1.27.4-bookworm`（同一组 gomod/gobuild 卷）：
  `go test ./internal/ui/ -run 'Handoff|SetFrame' -count=1 -v` → 5 条全 PASS；
  `go test ./internal/ui/ -count=1` → `ok 2.201s`；`go test -race ./internal/ui/ -run 'Handoff|SetFrame'` → `ok 1.515s`；
  `go vet ./... && go vet -tags mpv ./...` → 无输出 exit 0。全量与跨包由 parent 合并后在主干跑，未重复。
- **C7 真机截图** — 有：`evidence/final-smoke.png`（1942×1256，单路 00:04/00:10，画面/标题/进度条/状态栏齐全）。
  它只能证明「能出画」，「不再偶发闪」由 2.3 的真机 trace 承担。
- **D1 设计一致** — N/A：§1.1 写 `外观：无`，diff 无任何 widget/theme/布局改动。
- **C8 模块边界与抽象** — 无层依赖门禁（overlay 该项为「无」）；唯一 import 变化在新测试（`mvplayer/internal/player`，同层）；
  无 `any`、无位置参数堆叠；按 §1.4「已有接口吸收」对账：导出符号增 0、旧调用点全保留、
  缝在声明的 `renderOnce` / `SetFrame`。通过。

**Findings**

```
F5(P2) C1/C5 证据引用自相矛盾 | .docs/investigations/single-pane-flicker.md:30-31
  repro: 在 .dsh-tmp/single-pane-flicker/evidence 下跑
           (Select-String -Path trace.log -Pattern 'alpha0=2073600/2073600').Count   → 0
           (Select-String -Path trace.log -Pattern '^10:33:46').Count                → 0
           (Get-Content trace.log -TotalCount 1)                                     → 11:39:43.457324 …
           (Get-FileHash trace.log).Hash -eq (Get-FileHash trace-post-four.log).Hash → True
  expectations: 第 30-31 行「`trace.log`（最后一次真机运行）：alpha0=2073600/2073600 共 35 条、0<alpha0<n 共 56 条」
                「trace.log 10:33:46.701 帧 FB=32.33」能被指到的文件支持
  actual: 该文件现在是 11:39:43–11:42:03 的**修复后四路**运行（与 trace-post-four.log 同一份）：
          全透明上传 0 条、无 10:33 时间戳；里面确实有 474 条 `FB min=32.33`，但全是开画格过渡帧，
          不是那次竞态的证据。§1.2 引用的 1964/35/56 也因此没有可指的文件（原始 campaign 的 trace 已在第 1 轮前删除）
  impact: 这是 F1 要消灭的东西换了个位置：以后按 §1.2/证据表 2-3 复核的人会读到与引文相反的读数
          （1.8% 全透明 → 0 次），要么怀疑数字是编的，要么去追一个已删除的 campaign；
          而 §1.2 的 1.8% 与 §2.3 的 3.7% 是两次不同 campaign，文档没写它们为什么不同
  修法建议: 把 30-31 行改指向本次留存的 trace-pre-single.log 读数（上传 2133、全透明 31、部分 47、
          与 alpha 异常同帧、FB<60（anomaly-blank）共 75 帧；契约见 analyze-trace.ps1），或加一句
          「原始 10:33 那次 trace.log 已删除，本节数字由下方「复现工具与留存证据」取代」。
          §1 按 F2 的做法不动，在 §2 记一句即可
```

```
F6(P3，不打回) C5 | .docs/tasks/single-pane-flicker.md:145-146（§2.2 变异表）
  repro: M4 删 alpha 兜底实跑 → 红在 internal/ui/handoff_test.go:144（§2.2 写的是 :140）；
         M3 去 defer 实跑 → 红在 internal/ui/handoff_test.go:162（§2.2 写的是 :158）
  expectations: 引文里的行号与当前文件一致
  actual: f3b2ff4 给 handoff_test.go 前面的用例加了 4 行（注释 2 行 + 4 路循环），后面的行号整体 +4，
          消息文本都对、只有行号过期
  impact: 不影响行为；复核者按行号跳会落错 4 行
```

```
F7(P3，不打回) C1/F1 复现链的生命周期 | .docs/investigations/single-pane-flicker.md:104-118
  repro: 该节写「工具都在 .dsh-tmp/single-pane-flicker/，随 worktree 消失；要复核就按下面三条命令重跑」，
         而下面四条命令的路由参数都指向 `.dsh-tmp/single-pane-flicker/{probe-fyne,measure,analyze-trace}.ps1`
  expectations: 「可重跑」的命令在合并、worktree 清理之后仍然可执行
  actual: 合并后 parent 会 `git worktree remove`，.dsh-tmp 与三个脚本一起消失，剩下的 .docs 里只有命令、
          没有仪器；且正文写「三条命令」，实际列了四条
  impact: 本轮 F1 的证据在分支存续期内可复核（我复核了），合并后只剩 §2.3 的转述→又会退回第 1 轮的状态；
          想要合后仍可复核，需把三份脚本（纯文本）放进 .docs/investigations/ 或把补丁锚点与判据写成可粘贴的 md
```

**最重的一条**：代码这次没得挑——四个变异（M5/M4/M3/M1a）都按声明红在声明的断言行，`-race` 与两套 `go vet` 干净，
F1/F2/F3/F4 全部落实；唯一卡住的是证据引用：调研文档仍拿 `trace.log` 当「35 次整帧透明 / 32.33 那帧」的出处，
而那个文件现在正是修复后的四路 log（0 条全透明、无 10:33 帧），引文与所指文件相反。

**修完回看**：F5（改 30-31 行的指向或加一句取代说明；§1 不动，在 §2 记一句）——这条不清掉，
F1 的「可复核」就只成立在纸面上。F6/F7 顺手改即可，不单独排一轮；代码、测试、`go.mod`/`third_party` 状态都不用动。

### 3.3 第 3 轮（审核者 owner4/reviewer-flicker2，2026-11-29）

区间 `b575c3c0..f682052`；增量 `f3b2ff4..f682052` 只动 `.docs`（两份文档 + kit 四个 `.ps1`），
`git diff --stat f3b2ff4..HEAD -- internal/ go.mod go.sum scripts/` 为空，生产码与测试同第 2 轮逐字节一致。
基线 `git status --porcelain` 为空；变异还原后复核为空。

```
判定：需修
P0：0   P1：1   P2：1   P3：1（不打回）
```

**上一轮 findings 复核**

- **F5 已修**：证据表 30-31 行改指留存的 `trace-pre-single.log`，并加「引文口径（复审 F5 后订正）」；
  §2.3 加了「与 §1.2 的口径差异」。旧引文「trace.log（最后一次真机运行）」已不存在（搜 0 命中）。改写带进 3 处数字问题 → F9。
- **F6 已修**：`:140/:158` → `:144/:162`，与文件一致（这两处我连续两轮都实跑过变异）；
  §2.1 的 `internal/ui/handoff_test.go:1-171` / `+171` 与 `git diff --numstat b575c3c..HEAD -- internal/ui/handoff_test.go`（`171 0`）一致。
- **F7 部分修**：kit 四脚本已入库（纯文本；`Parser::ParseFile` 4/4 报 0 错；`analyze-trace.ps1` 与产生读数的那份 **SHA 相同**），
  但驱动侧漏改一处 → F8，文档里那条命令链仍然跑不通。
- 「机械修正」（给裸文件名补 `internal/ui/` 前缀）已申报；我核过，F5/F6/F7 与 §3.1 的文字、结论都没被改。
  前缀实际动了 5 处（§3.1 一处、§3.2 三处、§4 的 F4 行一处），§4:456 只写了「§3.2 里 3 处」→ F10。

**已测**

- **C1 验收对账** — 过，但 AC1/AC2 的**重测**入口坏着 → F8。用 `analyze-trace.ps1` 重算 `trace-pre-single.log`：
  稳态 2271 帧 / 2105 上传 / 77 异常 / 75 空白 / FB 最小 32.33，与 §2.3 表一致；整轮 78 异常、75 配对、76 空白。
- **C2 变异抽查**（1 条，本轮无代码可新变异）— M5 `beginHandoff` 恒真 → 红 `:68`、`:118`，`git checkout --` 后 status 为空。
  代码与第 2 轮逐字节一致，故沿用的是同一批测试。
- **C3 接线** — 未变（`internal/ui/playback.go:100/110`）；M5 仍然红在门判断上。通过。
- **C4 静默路径** — 未变（丢帧→下一 tick 恢复、解码失败立即放门）。通过。
- **C5 话术核对** — F8/F9/F10 不过，其余通过：
  `check-alignment.ps1 .docs/tasks/single-pane-flicker.md -VerifyRefs` 实跑 → `✓ 引用完整：2 条要求全部可追溯 /
  ✓ 引用目标都存在`，exit 0；kit 四脚本 parser 0 错；`analyze-trace.ps1` 与原版同 hash；
  `probe-fyne.ps1` 相对原版只多 `Find-Repo`，9 处补丁锚点逐字未变（本机 Fyne 2.8.2 上全部命中）；
  「不会往 .docs 里写东西」被 F8 推翻。
- **C6 复跑门禁** — 容器内 `go test ./internal/ui/ -run 'Handoff|SetFrame' -count=1` → ok；
  `go test ./internal/ui/ -count=1` → `ok 2.441s`。本轮零代码改动，未重复 `-race`/两套 `vet`（上轮已绿，代码未变）。
- **C7 真机截图** — 本轮无 UI 改动，沿用 `evidence/final-smoke.png`（第 2 轮已看：单路 00:04/00:10 有画面）。
- **D1 设计一致** — N/A：`外观：无`，本轮零 UI 改动。
- **C8 模块边界与抽象** — 本轮零代码改动，生产码导出符号仍 +0；kit 是 `.docs` 纯文本，不进任何包。

**Findings**

```
F8(P1) C1/F7 复现链跑不通：探针日志写 .docs，measure 却读 .dsh-tmp——文档说的「能跑」不成立
  file: .docs/investigations/single-pane-flicker-kit/drive.ps1:243（与 measure.ps1:48/71 配合）
  repro: drive.ps1:243 `$trace = Join-Path $here 'trace.log'`（$here = kit 自己的目录），
         measure.ps1:48 `$log = Join-Path $evidence 'trace.log'`（$evidence = <repo>/.dsh-tmp/single-pane-flicker/evidence），
         而 measure.ps1:71 的 `Drive -Action launch` 没有传 -WorkDir（drive 的 -WorkDir 只接管 state.json / appdata）。
         路径算术（本仓实测）：
           (Join-Path (Resolve-Path .docs/investigations/single-pane-flicker-kit) 'trace.log')
             → F:\...\.docs\investigations\single-pane-flicker-kit\trace.log   ← drive 让探针写这里
           (Join-Path (Get-Location) '.dsh-tmp/single-pane-flicker/evidence/trace.log')
             → F:\...\.dsh-tmp\single-pane-flicker\evidence\trace.log           ← measure 读这里
         两种后果都实测可推：
         (a) 本仓现状（evidence/trace.log 是上次四路那份）：把 measure 的 PaneCount 逻辑套上去 → 4，
             于是 `-Files 1` 一次都不点，scan 完把这份**四路旧日志**复制成 trace-my-single.log，
             并打印 `phase my-single : panes=4` —— 静默假绿；
         (b) 干净 worktree：PaneCount 恒 0 → 5 次重试后抛 `could not open file #1 (panes=0)`，
             且 mvplayer.exe 留在运行状态（throw 路径没有 close）
  expectations: 文档写「复现脚本已随本文件提交…（worktree 清理后仍能跑）」「状态与证据固定写
                <repo>/.dsh-tmp/single-pane-flicker/evidence（不会往 .docs 里写东西）」
  actual: 探针日志固定写到脚本同目录（`.docs/…/trace.log`，被 `*.log` 挡住不会提交，但确实是往 .docs 写运行产物），
          measure 永远读不到它；文档第 3 步的命令链跑不出任何新读数
  impact: F7 的目标（合并、worktree 清理后仍能复核 AC1/AC2）没有达成——留下的「可重跑」仪器要么报错、
          要么在有旧日志的环境里把旧数据当新阶段证据；这正是 F1/F7 要消灭的假绿
  修法: drive.ps1:243 改 `$trace = Join-Path $WorkDir 'trace.log'`（一行）；顺手把 drive.ps1:9 头注释
        「state.json next to this script」改成 WorkDir；改完按调研文档第 3 步实跑一次 `-Files 1` 验活
```

```
F9(P2) C1/C5 证据表数值口径 | .docs/investigations/single-pane-flicker.md:30-31；.docs/tasks/single-pane-flicker.md:182-183
  repro: 用 analyze-trace.ps1 同一套解析逐帧重算 trace-pre-single.log（稳态窗口 = 最后一次画格数变化 +30 帧）：
           稳态 frames=2271 uploads=2105 整帧透明=30 部分=47 异常=77 空白=75 anomaly-blank=74
           整轮 frames=2301 uploads=2133 整帧透明=31 部分=47 异常=78 anomaly-blank=75 空白=76
  expectations: 结论句里的百分比与计数同口径，且能由留存日志复算
  actual: (a) `:30` 结论「3.7% 整帧透明、部分透明同类」——3.7% 是 77/2105 的**异常合计率**
              （整帧透明只有 30/2105=1.4%，部分 47/2105=2.2%），读成「3.7% 整帧透明」把频率夸大约 2.6 倍，
              且与同一行的 31/47 自相矛盾；「完全透明 0 条的补集 2055 条」不成句（2055=2133-78，是不透明数）
          (b) `:31`「77 次 alpha 异常里 75 次当帧 FB min<60」——稳态实测 74；75 是**整轮** 78 次里的配对数
          (c) `§2.3:182-183` 同样把稳态 77 与整轮 75 配在一起
  impact: 证据表是 AC1 的去处；口径混用会让复核者按错数复算（我第一遍就被 75 带偏，得逐帧重算才对齐）。
          结论不变：异常率 3.7%，且绝大多数当帧就看到画格底色
  修法: `:30` 改「整帧透明 1.4%、部分透明 2.2%（合计 3.7%）」，把「完全透明 0 条的补集 2055 条」改成
        「不透明 2055 条」；`:31` 与 `§2.3:183` 改「稳态 77 次里 74 次（整轮 78 次里 75 次）」
```

```
F10(P3，不打回) C5 附注级不一致
  - `drive.ps1:9` 头注释仍写「state.json next to this script」，实际已改成 <repo>/.dsh-tmp/...（随 F8 一起改）；
  - `probe-fyne.ps1:27` 仍写「(see remove-probe.ps1)」，仓库里没有这个脚本（还原步骤只在调研文档里有一句）；
  - `§4:456`「§3.2 里 3 处」实际是全文件 5 处（§3.1 一处、§3.2 三处、§4 的 F4 行一处）。
  影响：只是文档检索会落空，不改行为，不单独排一轮。
```

**最重的一条**：F7 的修复只把仪器搬进了仓库，没把驱动接上——`drive.ps1:243` 仍把探针日志写在自己旁边（`.docs/`），
而 `measure.ps1:48` 读的是 `.dsh-tmp/.../evidence/trace.log`，文档那条 5 步命令链在干净 worktree 上抛 `panes=0`、
在有旧日志的环境里把四路旧日志当单路证据复制（假绿）。

**修完回看**：F8（一行改 `$WorkDir` + 按文档第 3 步实跑一次 `-Files 1`，确认 `trace-my-single.log` 是真新日志、
`panes=1`）与 F9（三处口径）。F10 顺手；代码、测试、`go.mod`/`third_party` 都不用动。

### 3.4 第 4 轮（审核者 owner4/reviewer-flicker2，2026-11-29）

区间 `b575c3c0..63db3c4`；增量 `f682052..63db3c4` 只动 `.docs`（kit 两个脚本 + 两份文档），
`git diff f682052..63db3c4 -- internal/ go.mod go.sum scripts/` 为空，生产码与测试仍与 `f3b2ff4` 逐字节一致。
基线 `git status --porcelain` 为空；本轮变异在容器里改、宿主 `git checkout --` 还原，还原后复核为空。

```
判定：需修
P0：0   P1：0   P2：1   P3：1（不打回）
```

**上一轮 findings 复核**

- **F8 已修，这次有真机链路证据**：`drive.ps1:245` 现为 `$trace = Join-Path $WorkDir 'trace.log'`，
  `-WorkDir` 默认 `<repo>/.dsh-tmp/single-pane-flicker/evidence`，与 `measure.ps1:48` 读的路径同一个；
  证据侧也对上了：`evidence/trace.log` 已换成 **12:22:32–12:23:34、1.95 MB 的新日志**（与 `trace-kit-e2e.log`
  同 hash，旧四路日志 `trace-post-four.log` 停在 11:42:03 没被覆盖），kit 目录里没有 `trace.log`（`Test-Path` → False）。
  我用**入库的** `analyze-trace.ps1`（不是 `.dsh-tmp` 里那份）复算 `trace-kit-e2e.log`：
  `frames=1495 uploads=1395`，稳态 `1465 / 1369 / 0 / 0`、`fb-min=68.74`、`last-frame-panes=1`，
  与调研文档引用的每个数字一致——文档第 3 步现在真的能跑，且跑出来的仪器与当初那版等价。
- **F9 已修（数据部分）**：row2 的 31（1.4%）、47（2.2%）、2055（96.3%）、稳态 77（3.7%），row3 的
  「稳态 77 里 74（整轮 78 里 75）、最小 32.33」，我都用逐帧重算对过；§2.3:182-183 同步。结论句还有一处口径混用 → F11。
- **F10 已修**：`drive.ps1` 头注释改成 WorkDir；`probe-fyne.ps1` 指向不存在的 `remove-probe.ps1` 换成两条显式还原命令；
  §4 的「全文件 7 处」（`handoff_test.go` 5 处行号 + `1-171` 行区间 + `internal/ui/playback.go:100/110`）与 grep 结果一致。
  剩一处行号账 → F12。
- 「机械修正」补充说明与上次一致：只补仓库相对路径，未改文字/结论（我逐段比对过 §2.2/§2.5/§2.3）。

**已测**

- **C1 验收对账** — 过。AC1/AC2 的重测入口现在真的能跑（上面那次复算走的是入库 kit），留存日志 + 入库 analyzer 两组证据都成立。
- **C2 变异抽查**（1 条；本轮无代码可新变异）— M5 `beginHandoff` 恒真 → 红 `:68`、`:118`，还原后 status 为空。
- **C3 接线** — 未变（`internal/ui/playback.go:100/110`），M5 仍红在门判断上。通过。
- **C4 静默路径** — 未变。通过。
- **C5 话术核对** — F11/F12 不过，其余通过：
  `check-alignment.ps1 … -VerifyRefs` 实跑 → `✓ 引用完整：2 条要求全部可追溯 / ✓ 引用目标都存在`，exit 0；
  kit 四脚本 `Parser::ParseFile` 0 错；`analyze-trace.ps1` 与产生读数的那份 SHA 相同；
  `probe-fyne.ps1` 仍只多 `Find-Repo`（9 处补丁锚点未变）；e2e 引用的帧数/上传数/字节数/时间戳逐项与文件相符。
- **C6 复跑门禁** — 容器内 `go test ./internal/ui/ -run 'Handoff|SetFrame' -count=1` → ok；
  `go test ./internal/ui/ -count=1` → `ok 2.479s`。本轮零代码改动，未重复 `-race`/两套 `vet`（代码与 `f3b2ff4` 逐字节相同）。
- **C7 真机截图** — 本轮无 UI 改动，沿用 `evidence/final-smoke.png`（第 2 轮已看：单路 00:04/00:10 有画面）。
- **D1 设计一致** — N/A：`外观：无`，本轮零 UI 改动。
- **C8 模块边界与抽象** — 本轮零代码改动，生产码导出符号仍 +0；kit 是 `.docs` 纯文本（目录里只剩 4 个 `.ps1`，无运行产物）。

**Findings**

```
F11(P2) C1/C5 结论句用了另一个 campaign 的比率 | .docs/investigations/single-pane-flicker.md:30
  repro: 本轮数据：整轮 2133 次上传 / 78 次异常 = 1/27.3；稳态 2105/77 = 1/27.3（3.7%）。
         而「约每 20 次」≈4.6%，正好是**首版 campaign** 的 1964 次上传 / 91 次异常（35+56）= 1/21.6。
  expectations: 同一行的结论句与它自己的证据格同口径
  actual: 结论写「约每 20 次纹理上传就有 1 次 alpha 被写坏」，本行证据是 3.7%（约每 27 次）；
          20 来自已被 §3.3-F9 判定为不可复算的那次首版运行
  impact: 这是 F9 同一类「口径混用」的残留：读者只摘结论句会把坏帧频率高估 35%（4.6% vs 3.7%），
          而本行数据是对的，两者打架
  修法: 结论句改「约每 27 次纹理上传就有 1 次 alpha 被写坏（3.7%）」，或直接写「3.7% 的上传 alpha 被写坏」
```

```
F12(P3，不打回) C5 | .docs/tasks/single-pane-flicker.md §4 的 F8 行
  repro: 该行写「drive.ps1:245 原来把探针日志写到 $here/trace.log」；修复前那行在 243
         （`git show f682052:.docs/investigations/single-pane-flicker-kit/drive.ps1` 第 243 行），
         245 是修复后（含 +2 行头注释）的行号。
  expectations: 描述「原来」的代码时给旧行号
  actual: 新旧行号混用
  impact: 照 245 去旧版本里找会落空两行；不改行为，顺手改即可
```

**最重的一条**：F8 这回有实物证据（新 trace 落在 `.dsh-tmp`、hash 与 kit-e2e 日志相同、旧四路日志没被覆盖、
入库 analyzer 复算数字全对），代码/测试自第 2 轮起未变、这轮也没被碰；唯一还挡门的是结论句里那个「每 20 次」——
它用的是首版 campaign 的比率，与同一行的 3.7% 打架。

**修完回看**：F11（一个数字：20 → 27，或直接写 3.7%）。F12 顺手。代码、测试、`go.mod`/`third_party`、
kit 的脚本行为都不用再动。

### 3.5 第 5 轮（审核者 owner4/reviewer-flicker2，2026-11-29）

区间 `b575c3c0..3b32cb5`；增量 `63db3c4..3b32cb5` 只动两份 `.docs`（77 行）：
`git diff 63db3c4..3b32cb5 -- internal/ go.mod go.sum scripts/ .docs/investigations/single-pane-flicker-kit/` 全空，
且 `git diff f3b2ff4..HEAD -- internal/` 仍为空——生产码与测试自第 2 轮起逐字节未变。基线 `git status --porcelain` 为空。

```
判定：可合并
P0：0   P1：0   P2：0   P3：0
```

**上一轮 findings 复核**

- **F11 已修**：调研文档 `:30` 结论改为「3.7% 的纹理上传 alpha 被写坏（约每 27 次 1 次）」，
  与同行证据 `2133 / 78 = 27.3`、`3.7%` 一致；首版 campaign 的 `1/21.6` 不再出现（`每 20` 搜 0 命中）。
- **F12 已修**：§4 的 F8 行改成「`drive.ps1:243` 原来…（修复后是 `:245`，因为头注释多了两行）」，
  与 `git show f682052:…/drive.ps1` 的 243 行一致。
- 附带：§4「机械修正」的计数随 §3.4 新增的一处 `playback.go` 引用从 7 改 8，与实际 grep（5 行号 + 1 行区间 + 2 处 playback）一致。

**已测**

- **C1 验收对账** — 过。AC1/AC2：留存四份 trace + 入库 kit + 一次实跑 e2e（第 4 轮我用**入库的** `analyze-trace.ps1`
  复算 `trace-kit-e2e.log` → 1495 帧 / 1395 上传、稳态 1465 / 1369 / 0 / 0、panes=1）。
  AC3/AC4/AC5：5 条测试，本轮重跑全 PASS。
- **C2 变异抽查** — 本轮与上一轮代码逐字节相同（`f3b2ff4..HEAD` 的 `internal/` 为空）；同一份字节上
  M5（`beginHandoff` 恒真）在第 3、4 轮各红一次（`:68`、`:118`），还原后 `git status` 为空。
  本轮不再重复变异——没有新字节可变。
- **C3 接线** — 未变（`internal/ui/playback.go:100` 占门、`:110` `defer pane.endHandoff()`）。通过。
- **C4 静默路径** — 未变（丢一帧→下一 tick 恢复；解码失败立即放门）。通过。
- **C5 话术核对** — 通过。本轮改的两处文本与数据/旧文件行号一致；
  `check-alignment.ps1 … -VerifyRefs` 实跑 → `✓ 引用完整：2 条要求全部可追溯 / ✓ 引用目标都存在`，exit 0；
  「机械修正 8 处」与实际相符。
- **C6 复跑门禁** — 容器 `golang:1.27.4-bookworm`：`go test ./internal/ui/ -run 'Handoff|SetFrame' -v` → 5 条全 PASS；
  `go test ./internal/ui/ -count=1` → `ok 2.559s`；`go vet ./internal/ui/` 干净。全量留给 parent 在主干跑。
- **C7 真机截图** — 沿用 `evidence/final-smoke.png`（本轮无 UI 改动；单路 00:04/00:10 有画面）。
- **D1 设计一致** — N/A：`外观：无`，本轮零 UI 改动。
- **C8 模块边界与抽象** — 本轮零代码改动，生产码导出符号仍 +0；kit 是 `.docs` 纯文本，目录里只剩 4 个 `.ps1`、无运行产物。

**最重的一条**：没有。文档账全部结清，代码/测试自第 2 轮起未动且第 2–5 轮验证一致；这条分支可以进主干。

**修完回看**：无需再修。合并提交的 `Review:` 段抄本节判定即可；`§5 收尾` 由 parent 写。
合并前请确认 `.dsh-tmp/single-pane-flicker/` 仍是未提交状态（`git status` 应为空）；
AC1/AC2 的原始 trace 随 worktree 清理消失，之后要复核按调研文档「测量方法（可复现）」用入库 kit 重跑。

---

## §4 修复记录

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|
| F1(P1) | 把探针与采样做成可复现脚本并保留原始读数：`probe-fyne.ps1`（重建打过点的 Fyne 2.8.2 + `go.mod` replace，脚本里写明每行日志含义与四个采样点）、`measure.ps1`（每阶段用探针日志**验证文件真的开进画格**再采样，点击被吞会自动重试）、`analyze-trace.ps1`（稳态窗口汇总）。采样点从「25/75% × 35/70%」改到「30/70% × 25/60%」（原坐标在四路布局里落在画格 HUD 上，会把 HUD 的暗色误算成空白）；判据从 FRONT 改为 FB（本驱动前缓冲读回会偶发返回 0）。四份原始 `trace-{pre,post}-{single,four}.log` + `scan-*.csv` 留在 `.dsh-tmp/single-pane-flicker/evidence/`，调研文档补「复现工具与留存证据」一节（含三条重跑命令）。 | AC1/AC2：§2.3 四阶段对照（单路 alpha 异常 77→0、上屏空白 75→0；四路 0→0，开画格阶段 15→0） | 不适用（证据类） |
| F2(P2) | §2.2 显式记一句测试名替换：AC5 的 `TestHandoffResumesAfterSkip` 由 `TestRenderSkipsWhileHandoffOutstanding`（跳过→恢复）+ `TestHandoffPerPaneIndependent` 覆盖；后者从 2 路扩到 **4 路**，逐格断言 0/1/1/1。§1.7 未改（按审核者建议）。 | `TestHandoffPerPaneIndependent`、`TestRenderSkipsWhileHandoffOutstanding` | M5（`beginHandoff` 恒真）→ 4 路版红在 `:118`；把断言循环改回 2 路则 M5 仍红，说明扩到 4 路没有削弱它 |
| F3(P2) | 补修复后多路真机复核：四路 90s 稳态 2968 帧 / 2905 次上传 / **0 异常 / 0 空白帧**；修复前四路稳态同为 0，但开画格阶段 15 次异常 / 14 帧空白，修复后整轮 0。同时给出「只有单路闪」的机制解释（竞态要主线程落后一帧才触发，单路整窗 1080p 是最大的一次拷贝+上传）。 | AC2 四路段（§2.3） | 不适用（真机证据） |
| F4(P3) | §2.2 的 M1 拆成两种写法并各引真实报错：M1a「整段删掉门判断」→ 首红 `internal/ui/handoff_test.go:68 handoff released before the canvas copied the frame`；M1b「保留 `beginHandoff()` 但忽略返回值」→ 红 `:74 decoder ran while a frame was still in flight: calls=2 want 1`。两条都实跑过。 | —（文档修正） | M1a/M1b 各自实跑 |
| F5(P2) | 调研文档证据表第 2/3 行原来指向已被清理的 `trace.log`（现在那文件是同名覆盖后的修复后四路日志）。改成指向**仍留存的** `trace-pre-single.log`（上传 2133、整帧透明 31、部分透明 47、稳态 30+47=77）与「77 次异常里 75 次当帧 FB<60、最小 32.33」；并加一段「引文口径」说明最初 10:33 那份 trace 已删除、由复现节取代。任务文档 §2.3 加一句「与 §1.2 的口径差异」，§1 不动。 | —（文档修正；读数由 `analyze-trace.ps1` 重算） | 复算两遍，与 §2.3 表一致 |
| F6(P3) | 测试文件在 f3b2ff4 长到 171 行，§2.2/§2.5 的行号从 `:140`/`:158` 改为 `:144`/`:162`；§2.1 的行数区间与净增行数同步改成 `1-171` / `+171`。 | —（文档修正） | `git diff --numstat b575c3c` 与 `Select-String` 行号核对 |
| F7(P3) | 重跑命令原来依赖 `.dsh-tmp` 里的脚本，worktree 清理后无处可跑。把同一套仪器泛化后**提交**到 `.docs/investigations/single-pane-flicker-kit/`（`probe-fyne.ps1` / `measure.ps1` / `analyze-trace.ps1` / `drive.ps1`，纯文本）；路径改为按 `go.mod` 找仓库根、状态与证据固定写 `.dsh-tmp/single-pane-flicker/evidence`（不会往 `.docs` 里写东西），四个脚本 `Parser::ParseFile` 均 0 错。调研文档的命令块改成 kit 路径。 | —（可复现性） | 四个脚本语法检查 0 错；探针 9 处锚点由第 2 轮审核者在本机 Fyne 2.8.2 上复核全部命中 |
| 自查 | §2.3 里「41 次整帧透明 + 36 次部分透明」与实测不符：稳态是 **30 + 47 = 77**。已改正，并重算了 `trace-pre-single.log` 的稳态分布。 | — | 重算命令与 `analyze-trace.ps1` 同源 |
| F8(P1) | kit 的复现链断在路径上：`drive.ps1:243` 原来把探针日志写到（修复后是 `:245`，因为头注释多了两行） `$here/trace.log`（= `.docs/.../kit/`），而 `measure.ps1:48` 读 `.dsh-tmp/.../evidence/trace.log`，干净 worktree 上会 5 次重试后抛 `could not open file #1`，本仓现状下还会把旧的四路日志当成新日志（静默假绿）。改成 `$WorkDir`（默认 `.dsh-tmp/single-pane-flicker/evidence`），并把「state.json / 隔离 APPDATA / 探针日志都落在 WorkDir」写进头注释。 | —（可复现性） | 按调研文档第 1–4 步实跑一次：`probe-fyne.ps1` → 出包 → `measure.ps1 -Name kit-e2e -Files 1 -Seconds 45` → `phase kit-e2e : panes=1`、新日志 `trace-kit-e2e.log`（1.95 MB，12:23:34，旧 trace.log 停在 11:42:03）；`analyze-trace.ps1` → 1465 帧 / 1369 上传 / 0 异常 / 0 空白 |
| F9(P2) | 证据口径三处：① 调研文档把「3.7% 整帧透明」改成「整轮 2133 次上传里整帧透明 31（1.4%）、部分透明 47（2.2%）、不透明 2055（96.3%），稳态 77 次（3.7%）」；② 删掉不成句的「完全透明 0 条的补集」；③「77 次里 75 次当帧 FB<60」改为「稳态 77 次里 74 次（整轮 78 次里 75 次）」，任务文档 §2.3 同步。 | —（文档口径） | 重新统计 `trace-pre-single.log`：整轮 78 异常 / 75 当帧 / 76 空白帧；稳态 77 / 74 / 75 |
| F10(P3) | `drive.ps1` 头注释补上 WorkDir 与 trace；`probe-fyne.ps1` 里指向不存在的 `remove-probe.ps1` 改成两条显式还原命令；§4「§3.2 里 3 处」改为「全文件 5 处（§3.1 一、§3.2 三、§4 F4 行一）」。 | —（文档修正） | 全文检索 `handoff_test.go:` 前缀 = 5 处 |
| 机械修正 | 闸门脚本（`check-alignment --verify-refs`）把裸文件名当仓库相对路径查存在性，全文件 8 处裸路径补成仓库相对路径：`handoff_test.go` 的 5 处行号、它的 `1-171` 行区间、`internal/ui/playback.go` 的 100/110 行（两处，§3.3 与 §3.4 各一）；只为让闸门能找到文件，文字与结论未改。 | — | 闸门 exit 0 |

没有需要向用户申报的偏离：修法与 §1 批准的一致，未改公开接口、未动热区。

---
## §5 收尾

- 闸口记录：
  - G1 规划：`check-alignment --verify-refs` exit 0，定级 T2；根因实测（非推断）：单路 1080p 连播里 1.8% 的纹理上传整帧 alpha=0，Fyne shader 直接丢弃 → 画格深色底透出。
  - 需求批准（用户 2026-11-29T10:47「行，开工吧」）：单槽握手 + alpha 兜底；`外观：无`，未动 `internal/player/**`。
  - G3 共 5 轮：第 1 轮需修（F1–F4）、第 2 轮需修（F5–F7）、第 3 轮需修（F8–F10）、第 4 轮需修（F11–F12，纯文档）、第 5 轮 **可合并**（P0/P1/P2/P3 全 0）。
- 裁定：
  - 用户对「22 次抓图报警是否为噪声」未单独回答：按 owner 判断**不在本支处理**，记入 §2.6；修完由用户真机验收，若仍肉眼可见再另开任务。
  - 复现脚本入库（`.docs/investigations/single-pane-flicker-kit/`，4 个 `.ps1`，879 行纯文本）：用户未表态，**parent 默认保留**；理由是该 kit 已被审核者用入库版复算验证（1495 帧 / 1395 上传 / 稳态 1465 / 1369 / 0 / 0），且 F7 的意见就是"重跑命令不能依赖会被清掉的临时脚本"。
  - 流程偏离（owner 自报并已纠正）：`send_message` 用裸名字 `reviewer-flicker` 导致两次 `unavailable`，误判"审核者失联"而每轮换人，违反"一个任务一个审核者、跨轮复用"；纠正为全路径 `owner4/reviewer-flicker2` 续接，误派的第三人已叫停且未写 §3.3。
  - 审核者标识：§3 各轮写的是 `owner4/reviewer-flicker[2]`（agent 全路径），非会话 uuid；harness 未向 owner 暴露子代理 uuid，未编造。
- 合并：`f0a570c`，`Review: owner4/reviewer-flicker2`
- 合并后门禁：绿。main 上 `scripts/build-windows-docker.ps1` exit 0（容器内 `go vet` 两套 tag + 四包测试 + Windows 交叉编译 + PE/依赖校验）；`git status` 空。
- 清理：owner4 删掉 `.dsh-tmp/single-pane-flicker/` 121 个文件 / 119.9 MiB（四份原始 trace、扫描 CSV、spike 截图、隔离 APPDATA、`go.mod.bak`、变异备份、960×540 实验素材、27 MB 测试片）；`.docs` 留存件完整（任务文档、调研文档、入库 kit）；探针副本 `third_party/fyne` 已删、`go.mod` 已还原；无悬空容器。worktree `F:/programing/mvplayer_wt/single-pane-flicker` 与分支 `task/single-pane-flicker` 已删。
- 遗留（进队列，均不阻塞）：
  1. AC1/AC2 的原始 trace 随 `.dsh-tmp` 清理消失；复核只能按调研文档「测量方法（可复现）」用入库 kit 重跑。
  2. 用户仍报**卸载任意正在播的画格后所有画格冻结**——已另开任务 `pane-remove-freeze`（本支合并当日发现，是否与本支握手改动有关由该任务判定）。

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：已完成并合入 main（f0a570c）；未推送，等用户指令
已批：无设计锁（外观：无）；修法=单槽握手 + alpha=255 兜底
未做：git push origin main（用户明确发话才做）
勿动：internal/player/** 热区；handoff 门的释放路径（beginHandoff/endHandoff 必须成对）
文档：.docs/tasks/single-pane-flicker.md §0–§5
```

