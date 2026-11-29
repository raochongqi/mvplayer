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
| `internal/ui/handoff_test.go:1-167` | 新增 5 条回归测试（见 2.2） |

净变化：`+28`（pane.go）、`+18/-3`（playback.go）、`+167`（新测试）。无导出符号变化，无新依赖。

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestRenderSkipsWhileHandoffOutstanding` | 一帧还在飞的时候渲染器不得再跑；队列里的帧落地后必须立刻恢复出画（calls 1→1→2） | M1a 整段删掉门判断 → 红 `handoff_test.go:68 handoff released before the canvas copied the frame`；M1b 保留 `beginHandoff()` 但忽略返回值 → 红 `:74 decoder ran while a frame was still in flight: calls=2 want 1`；M3 闭包去掉 `defer` → 红 `:81 handoff still held after the frame reached the canvas` |
| `TestHandoffReleasedOnDecodeFailure` | 渲染失败也必须放门，否则该格永久停更 | M2 失败路径不 `endHandoff` → 红 `:97 handoff left held after a failed decode` |
| `TestHandoffPerPaneIndependent` | 门是每格独立的：**四路**全开，第 1 格在交接，其余 3 格同一 tick 照常出画（断言 0 / 1 / 1 / 1） | M5 `beginHandoff` 恒真 → 红 `:118 first pane decoded while its frame was in flight: calls=1` |
| `TestSetFrameForcesOpaqueAlpha` | 源帧 alpha=0 时画格仍不透明，且 RGB 不被改动 | M4 删掉 alpha 兜底 → 红 `:140 alpha at pixel 0 = 0, want 255` |
| `TestRenderLoopReleasesHandoffOnRealPath` | 用测试驱动真实的 `fyne.Do`（同步执行）连跑 3 轮：门每轮都释放、每轮都出帧 | M3 → 红 `:158 pass 0 left the handoff held` |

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

- **单路**：41 次整帧透明 + 36 次部分透明 → 全部归零；上屏空白帧从 75 次降到 0 次。
  修复前 77 次 alpha 异常里有 **75 次当帧的 FB 采样就是画格底色**，这就是用户看到的黑闪的直接因果对。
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
  repro: 按 §2.2 的 M1「去掉门判断」实跑，先红的是 handoff_test.go:68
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

---

## §4 修复记录

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|
| F1(P1) | 把探针与采样做成可复现脚本并保留原始读数：`probe-fyne.ps1`（重建打过点的 Fyne 2.8.2 + `go.mod` replace，脚本里写明每行日志含义与四个采样点）、`measure.ps1`（每阶段用探针日志**验证文件真的开进画格**再采样，点击被吞会自动重试）、`analyze-trace.ps1`（稳态窗口汇总）。采样点从「25/75% × 35/70%」改到「30/70% × 25/60%」（原坐标在四路布局里落在画格 HUD 上，会把 HUD 的暗色误算成空白）；判据从 FRONT 改为 FB（本驱动前缓冲读回会偶发返回 0）。四份原始 `trace-{pre,post}-{single,four}.log` + `scan-*.csv` 留在 `.dsh-tmp/single-pane-flicker/evidence/`，调研文档补「复现工具与留存证据」一节（含三条重跑命令）。 | AC1/AC2：§2.3 四阶段对照（单路 alpha 异常 77→0、上屏空白 75→0；四路 0→0，开画格阶段 15→0） | 不适用（证据类） |
| F2(P2) | §2.2 显式记一句测试名替换：AC5 的 `TestHandoffResumesAfterSkip` 由 `TestRenderSkipsWhileHandoffOutstanding`（跳过→恢复）+ `TestHandoffPerPaneIndependent` 覆盖；后者从 2 路扩到 **4 路**，逐格断言 0/1/1/1。§1.7 未改（按审核者建议）。 | `TestHandoffPerPaneIndependent`、`TestRenderSkipsWhileHandoffOutstanding` | M5（`beginHandoff` 恒真）→ 4 路版红在 `:118`；把断言循环改回 2 路则 M5 仍红，说明扩到 4 路没有削弱它 |
| F3(P2) | 补修复后多路真机复核：四路 90s 稳态 2968 帧 / 2905 次上传 / **0 异常 / 0 空白帧**；修复前四路稳态同为 0，但开画格阶段 15 次异常 / 14 帧空白，修复后整轮 0。同时给出「只有单路闪」的机制解释（竞态要主线程落后一帧才触发，单路整窗 1080p 是最大的一次拷贝+上传）。 | AC2 四路段（§2.3） | 不适用（真机证据） |
| F4(P3) | §2.2 的 M1 拆成两种写法并各引真实报错：M1a「整段删掉门判断」→ 首红 `handoff_test.go:68 handoff released before the canvas copied the frame`；M1b「保留 `beginHandoff()` 但忽略返回值」→ 红 `:74 decoder ran while a frame was still in flight: calls=2 want 1`。两条都实跑过。 | —（文档修正） | M1a/M1b 各自实跑 |

没有需要向用户申报的偏离：修法与 §1 批准的一致，未改公开接口、未动热区。

---
## §5 收尾

<!-- parent 写。 -->

- 闸口记录：
- 裁定：
- 合并：
- 合并后门禁：
- 清理：
- 遗留：

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：
已批：
未做：
勿动：
文档：.docs/tasks/single-pane-flicker.md §0–§5
```

