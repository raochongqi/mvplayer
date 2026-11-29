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

净变化：`+28`（pane.go）、`+21/-4`（playback.go）、`+167`（新测试）。无导出符号变化，无新依赖。

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestRenderSkipsWhileHandoffOutstanding` | 一帧还在飞的时候，渲染器不得再次运行（否则它写的就是正在被拷的那块缓冲） | M1 去掉门判断 → 红（`decoder ran while a frame was still in flight: calls=2 want 1`）；M3 闭包不 `defer` 放门 → 红（`handoff still held after the frame reached the canvas`）；M5 `beginHandoff` 恒返回 true → 红 |
| `TestHandoffReleasedOnDecodeFailure` | 渲染失败也必须放门，否则该格永久停更 | M2 失败路径不 `endHandoff` → 红（`handoff left held after a failed decode`） |
| `TestHandoffPerPaneIndependent` | 门是每格独立的：一格在交接，另一格照常出画 | M1 去掉门判断 / M5 门恒真 → 两条都红（`first pane decoded while its frame was in flight`） |
| `TestSetFrameForcesOpaqueAlpha` | 源帧 alpha=0 时画格仍是不透明的，且 RGB 不被改动 | M4 删掉 alpha 兜底 → 红（`alpha at pixel 0 = 0, want 255`） |
| `TestRenderLoopReleasesHandoffOnRealPath` | 用测试驱动的真实 `fyne.Do`（同步执行）连跑 3 轮：门每轮都释放、每轮都真的出了帧 | M3 闭包不 `defer` 放门 → 红（`pass 0 left the handoff held`） |

5 条变异全部实跑（M1–M5），还原后 `git diff` 逐项核对；还原后再跑一遍全绿。

### 2.3 门禁输出

```
$ pwsh -NoProfile -File scripts/build-windows-docker.ps1
==> go vet (both tag sets) + unit tests
?   	mvplayer/cmd/mvplayer	[no test files]
ok  	mvplayer/internal/history	(cached)
ok  	mvplayer/internal/layout	(cached)
ok  	mvplayer/internal/player	(cached)
ok  	mvplayer/internal/ui	2.270s
==> artefacts
libmpv-2.dll 116.10 MiB   mvplayer.exe 24.50 MiB（PE magic 77,90）
exit 0
```

容器：`golang:1.27.4-bookworm`，`--rm`；本机没有 Go 工具链，所有 Go 命令都在容器里跑。

真机复测（**同一套探针**：本地打点的 Fyne 副本 + 采样脚本，产物全在 `.dsh-tmp/single-pane-flicker/`）：

| 指标 | 修复前（75s） | 修复后（90s） |
|---|---|---|
| 视频纹理上传次数 | 1964 | 2764 |
| 整帧透明（`alpha0 == n`） | 35（1.8%） | **0** |
| 部分透明（撕裂） | 56（2.9%） | **0** |
| 应用上屏帧里画格区为底色 | 抓到 1 次 | **0** |
| 屏幕抓图「暗帧」事件 | 9 ~ 23 | **0** |

（修复后的探针读数：`max alpha0 on any video upload = 0`；播放期间前缓冲采样全部 ≥ 111；
51 个暗帧读数都在 10:48:20–10:48:29，即打开视频之前的空画格，与播放无关。）

### 2.4 设计一致性（有设计稿时）

不适用：`外观：无`（§1.1）。`git diff` 不含任何 widget/theme/布局改动；
探针只用于测量，未进入提交（`third_party/fyne` 已删除，`go.mod` 已还原）。

### 2.5 自审（T2/T3 七条；T1 只做 1/4/5）

> 级别：T2　跳过：无（I0 调研在 §1.2 与 `.docs/investigations/single-pane-flicker.md`；外观批准不适用）

1. **变异**：M1 去掉门判断 → 两条握手测试红；M2 失败路径不放门 → 失败恢复测试红；
   M3 闭包不 `defer` 放门 → 两条红；M4 删 alpha 兜底 → alpha 测试红；
   M5 `beginHandoff` 恒真 → 两条红。五条都实跑，还原后核对过 `git diff`。
2. **接线**：`internal/ui/playback.go:100` 的 `if !rp.pane.beginHandoff() { continue }` 是生产唯一闸口，
   删掉它 M1 直接红，说明测的是这条路径；`internal/ui/playback.go:110` 的 `defer pane.endHandoff()`
   同理（M3 红）。`renderLoop`（33ms ticker）→ `renderOnce` 这条调用链只在真机上跑，
   单测覆盖的是 `renderOnce` 这个缝；真机证据在 2.3。
3. **用例名 vs 断言**：`SkipsWhileHandoffOutstanding` 断言的是「第二次 `renderOnce` 期间
   `RenderFrame` 调用数不增长」，不是「没有 panic」；`PerPaneIndependent` 断言的是
   「第一格 0 次、第二格 1 次」两组数；`ForcesOpaqueAlpha` 逐字节检查 alpha 且同时断言 RGB 不变；
   `ReleasesHandoffOnRealPath` 断言 3 轮都是「门已释放 + 出了帧」。
4. **注释 vs 事实**：`Pane.handoff` 注释里的因果（「迟到的拷贝读到 mpv 的 rgb0 原始输出（alpha=0）
   → 画布丢弃透明像素 → 画格只剩底色」）与调研文档的证据 1/2/3 一一对应；
   `SetFrame` 新注释「canvas shader discards pixels whose alpha is near zero」对应
   `shaders/simple.frag` 的 `if(texColor.a < 0.01) discard;`（本机 Fyne 2.8.2 源码）。
   代码注释里没有写任何未实测的数字。
5. **静默路径**：主线程忙时该格丢一帧，下一 tick 继续（用户看到的是帧率略降，不是黑闪）；
   `RenderFrame` 失败时保留上一帧并立刻放门（画面停住但不冻结）；
   `doAsync` 在退出流程里可能不再执行闭包——那种情况下门会一直占着，但进程随即结束，
   不是可恢复状态；`removePane`/`Clear` 之后若还有一次迟到的 `SetFrame`，它只会写进已隐藏的画格
   （与修改前行为一致），门照样释放。
6. **最薄弱的一处**：门的正确性依赖「`doAsync` 最终一定执行闭包」这一条。Fyne 只在退出流程里
   可能丢队列，正常运行时 `fyne.Do` 一定会跑；但这是契约而不是编译期保证，单测用「替换 `doAsync`」
   模拟了延迟执行，模拟不了「永远不执行」。其次是 `SetFrame` 里那趟 alpha 全量写：
   1080p 是 207 万次字节写，实测没有影响出画（修复后 2764 帧全部正常上屏），但没有单独量它的耗时。
7. **边界**：无新依赖、无新导出符号（`beginHandoff/endHandoff/handoff` 全在包内，`git diff`
   的导出符号数量为 0）；改动落在 §1.3 声明的 2 个源文件 + 1 个新测试文件 + 两份 `.docs`；
   未触发重构阈值；`gofmt` 对新增测试文件干净（`pane.go` 的双空行是既有基线问题，未顺手改，
   避免把无关 diff 混进这一支）；越界申报：无。

### 2.6 顺带发现（不在本支修）

- 屏幕 BitBlt 抓图在这类问题上有很高的误报率（修复前 75s 报 23 次，其中 22 次应用缓冲里其实有画面）；
  修复后同一判据 0 次。取证结论只认应用内前/后缓冲读数，已写进
  `.docs/investigations/single-pane-flicker.md`「未解决 / 留给后续」。
- 用户没回答的「22 次抓图报警是否为探针噪声」按 owner 判断处理：**不另开任务**；
  本修法已把可测的根因（透明帧）清零，剩余风险由用户真机验收——若届时仍肉眼可见闪，
  再按新线索开任务（用户 2026-11-29T10:47 批准）。
- 本轮还发现 `engine_mpv.go` 里「帧缓冲复用不能跨尺寸」那条旧注释对应的历史缺陷与本轮同源
  （都是交接时序），但那处已经是正确实现，未改动。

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

### 3.1 第 1 轮

---

## §4 修复记录

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|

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

