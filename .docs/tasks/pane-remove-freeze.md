# 任务文档：pane-remove-freeze

状态：进行中
分支：`task/pane-remove-freeze`
worktree：`F:/programing/mvplayer_wt/pane-remove-freeze`

---

## §0 原始材料

```
用户原话（2026-11-29T12:54）：
「这个修好了，合并，但是我又发现一个新的bug：如果播放任意数量的视频，然后把任意正在播放的视频卸载，则所有子播放组件都会出现显示故障，进度条不动，而且点击各自的暂停/继续图标也不会变化，卸载视频重新加载也不行」

作品件：无
```

事实补充（parent 记，不是需求）：

- 该现象是在用户验收 single-pane-flicker 分支产物（mvplayer.exe，2026-11-29T12:38 构建）时观察到的。
- 该分支已于 2026-11-29T12:54 后合入 main（合并提交 0a570c，含「帧交接单槽握手」）。
- 因此本现象**是否在合入前的主干（无握手改动）上同样复现**，未知；这是判定「回归 vs 既有缺陷」的关键对照，由 owner 自行取证。
- 用户描述里没有错误弹窗，也没有崩溃退出，只有：所有画格显示故障、进度条不动、暂停/继续图标无响应、重新加载无效。

用户补充原话（owner 转记，逐字；宿主未给到分秒，记录于 2026-11-29T13:2x）：

```
「1~4路播放下卸载任意一路正在播放的视频都会导致所有视频的进度条冻住（还有子播放按钮），注意是正在播放的。
重新加载视频还能看到被冻住。你刚才完全没有卸载视频，更没有卸载正在播放的视频」

（附冻结现场截图一张）「我给你冻住你看一下好吧，就是这个情况」
```

用户对方案的批复与补充（经 parent 转达，逐字，2026-11-29T13:50）：

```
「1行，2修，我确实遇到过偶发崩溃」
```

（首句是对两个提问的回答：方案照行、第 3 步那个隐患要修；末句是新事实：偶发崩溃是用户亲身遇到过的现象，不是推断。）

## §1 任务书与规划

<!-- owner 写。这一节同时是任务书：需求带引用，闸门查的就是它。 -->

### 1.0 定级与目标

定级：**T2** —— 修的是用户可见的功能行为缺陷（卸载一路后全部画格冻结），要动 3 个实现文件 + 2 个测试文件，方案上要在「引擎兜底」与「调用方排序」之间取舍，因此走六节、派审核者。

目标：播放 1/2/3/4 路视频时，点任意一路画格上的 ✕ 卸载那一路，其余画格继续正常播放——画面继续动、进度条继续走、各自的暂停/继续图标继续响应；卸载之后再打开新视频也能正常播放。

### 1.1 需求（每条带来源）

<!-- 三段式来源：设计稿 / 用户原话 / 建议·待批。没来源的去「建议」区，不进执行范围。
     用户说「那个按钮 / 那个图标」时，必须指认到具体控件（截图或 file:line）；指认不到就是阻塞，不许猜。 -->

- R1 卸载任意一路**正在播放**的视频后，其余画格的画面必须继续刷新、进度条继续走、各自的暂停/继续图标继续响应（不得出现整片静止）[→ 用户原话 2026-11-29T12:54]
- R2 R1 在 1 路、2 路、3 路、4 路播放时都成立（用户实测任意路数都会触发）[→ 用户原话 2026-11-29T13:23]
- R3 卸载后重新打开视频必须能正常播放，不得延续冻结状态 [→ 用户原话 2026-11-29T13:23]
- R4 卸载动作不得引入新的失败面：不弹错误框、不退出进程；该路的位置仍按现有规则写入历史 [→ 设计稿 .docs/design/tech-stack-research/UI-SPEC.md §5]
- R5 卸载过程中的**偶发崩溃**必须消除（不是理论风险：用户亲身遇到过）[→ 用户原话 2026-11-29T13:50]

外观：无

### 1.2 事实核对

现场取证（真机，冻结瞬间的全部 goroutine 栈；证据 `.dsh-tmp/pane-remove-freeze/evidence/goroutine-dump-frozen.txt`，由带栈转储钩子的探针版可执行文件抓取）：

- 5 Hz 循环死在 cgo 调用里：`player.(*Engine).getDouble → _Cfunc_get_double`（`internal/player/engine_mpv.go:308`），调用链 `App.snapshot`（`internal/ui/playback.go:63`）→ `stepOnce`（`internal/ui/playback.go:158`）→ `tick`（`internal/ui/playback.go:138`）。它持有该引擎的 `e.mu`，永不返回。
- 渲染循环死在同一把锁上：`sync.(*Mutex).Lock → player.(*Engine).RenderFrame`（`internal/player/engine_mpv.go:278`）→ `App.renderOnce`（`internal/ui/playback.go:103`）→ `renderLoop`（`internal/ui/playback.go:125`）。
- 主线程正常：`glfw.(*gLDriver).runGL` 仍在跑。这解释了用户看到的「冻结后还能打开新视频、画格标题会出现，但永远没有画面」，以及新画格 HUD 停在 `00:00:00`（5 Hz 循环已死）。
- 冻结判据（可复现）：窗口 1942×1256，连续 1.2 s 截屏像素变化率 = 0（`evidence/frozen-a.png` / `evidence/frozen-b.png`）。

代码路径（每个「现在是这样」都有出处）：

- `internal/ui/app.go:333` 卸载时先 `p.pl.Close()` 销毁 mpv 实例，而把这一路移出发布快照的 `a.publishPanes()` 在 `internal/ui/app.go:350`——**销毁在前，摘出在后**。
- 两条后台循环都从 `a.active` 取快照（`internal/ui/playback.go:40`）；已经拷走的旧快照里仍含被销毁的那一路。
- `Engine.Close()`（`internal/player/engine_mpv.go:160`）在 `internal/player/engine_mpv.go:171` 调 `mpv_terminate_destroy` 释放句柄，之后 `e.handle` 是悬空指针。
- `Engine.getDouble`（`internal/player/engine_mpv.go:302`）没有任何 closed 守卫，直接拿 `e.handle` 调 `mpv_get_property`（`internal/player/engine_mpv.go:308`）→ 对已释放句柄的调用不返回。
- `RenderFrame` 先抢锁（`internal/player/engine_mpv.go:278`），closed 判断在锁之后（`internal/player/engine_mpv.go:280`）→ 锁被 5 Hz 循环占住后渲染循环永远进不去。
- 悬空指针还有第二个后果（对应用户遇到的**偶发崩溃**）：渲染循环已排进 `fyne.Do` 队列的交接闭包（`internal/ui/playback.go:113`）读的是该引擎的帧缓冲；**（此条因果已更正，见下方「更正」）**。

为什么冻结是**必现**而不是偶发（补记，2026-11-29T14:0x）：

- `Close()` 全程持有 `e.mu`，实测这段耗时 300 ms 量级（引擎级探针：播放中并发渲染 311 ms）。
- 5 Hz 循环每 200 ms 读一次位置，且是在 `snapshot()` 里**同步**调用 `Position()` → `getDouble` → `e.mu.Lock()`。
- 于是卸载时几乎必然有一次「已在排队等锁」的位置读取：等 `Close()` 放锁后它拿到的就是已释放的句柄 → 不返回。300 ms 的持锁窗口 ≫ 200 ms 的调用间隔，这就是为什么「每次卸载都冻」。
- 崩溃则是另一条窄得多的窗口：交接闭包必须在「`RenderFrame` 已返回、闭包还没跑」之间撞上卸载，所以表现为偶发。

排除项（实测，不是推断）：

- 「Close 自己卡死」不成立：引擎级探针（`.dsh-tmp/pane-remove-freeze/diag/closehang`）在真机跑四组场景——暂停不渲染 170 ms、播放不渲染 61 ms、播放中 30 fps 并发渲染 311 ms、暂停中并发渲染 326 ms；不设 `MVPLAYER_AO=null`（走真实音频输出）同样 170/61/311/326 ms。
- mpv 官方头文件 `third_party/mpv/include/mpv/render.h`：`mpv_render_context_free()` 会等核心收掉视频链，但不会无限等；本缺陷的无期阻塞发生在销毁**之后**对句柄的访问。

回归 vs 既有缺陷（用户要我判定的对照项）：

- `p.pl.Close()` 进入卸载路径是提交 `6f57266`；把快照发布集中到 `publishPanes()` 是 `cd57581`（复审 F1–F10）。两者前后已经构成这条竞态。
- `single-pane-flicker` 的 `030d28f` 只改 `internal/ui/pane.go`、`internal/ui/playback.go` 的帧交接握手与测试，没有动卸载路径 → **本缺陷是既有缺陷，不是上一支任务引入的回归**。
- 也就是说：合入前的主干（无握手改动）同样具备这条路径，判定为「既有缺陷」；仍按用户可见行为问题走 T2 修复。

> **更正（2026-11-29T15:0x，复审 F2 后）**：上面「交接闭包读已释放内存 / use-after-free」这条因果是**错的**。`internal/player/engine_mpv.go:312-335` 的帧缓冲 `e.bufs` 是 Go 堆切片，`Close()`（`internal/player/engine_mpv.go:169-183`）只释放 render context 与 mpv 句柄，从不动它；闭包拿到的是仍被 `img` 引用、GC 不会回收的内存。真实后果只是「上一个文件的一帧被画进已清空/已被复用的画格」，最多一帧、不崩。
>
> 用户遇到的偶发崩溃与冻结是**同一条根因**：在已销毁的 mpv 句柄上调用 libmpv（`getDouble` / `Position`）。复审实测：删掉 `getDouble` 的守卫，`Position` 直接 SIGSEGV（复审 C2 第 4 条），而冻结是同一处不返回。
>
> 帧代号仍然保留，理由改成真实的那个：卸载或换片后不再显示上一个文件的画面。取样点已按 F2 挪到 `RenderFrame` **之前**。

### 1.3 范围

- 文件所有权：
  - `internal/player/engine_mpv.go` —— 锁内 closed 守卫、销毁后句柄置空
  - `internal/player/engine_stub.go` —— stub 与引擎同语义
  - `internal/ui/app.go` —— 卸载顺序：先摘出发布快照，再销毁引擎
  - `internal/ui/playback.go` —— 交接闭包按帧代号跳过已卸载/已换片的画格
  - `internal/ui/pane.go` —— **只新增**帧代号字段与自增点，不改握手（`beginHandoff` / `endHandoff`）语义
  - `internal/player/close_after_test.go`、`internal/ui/remove_test.go` —— 新增测试
  - `.docs/tasks/pane-remove-freeze.md` —— 本任务文档
- 禁止触碰：`internal/ui/pane.go` 的帧交接握手实现（上一支 `single-pane-flicker` 的成果）、`internal/layout/**`、`internal/history/**`、`internal/player/player.go` 的接口签名、`.github/**`、`scripts/**`。
- 预计时长：2 小时（含真机复验；止损基线）。
- 影响面：接口签名不变、无新增导出符号；`internal/player/engine_mpv.go` 约 +35 行守卫、`internal/ui/app.go` 的 `removePane` 内部顺序调整约 ±10 行；不触发重构条件（不新增抽象、不跨层移动、不改变数据流方向）。
- 历史已批：本次碰到的文件中，`internal/ui/pane.go` 属于已批设计（`single-pane-flicker`，`DESIGN.lock` 见 `.docs/design/`），本次**沿用**、不改其握手语义。

### 1.4 结构动作（宏观）

<!-- 不选类型，只回答一个问题：这次的变化由哪一层吸收？防的是看到报错就补一行，补到第 100 个也不抽一次。 -->

| 由谁吸收 | 什么时候 | 必须写出来 |
|---|---|---|
| **已有接口吸收** | 只改实现，调用方不变 | 改哪个接口的实现；为什么调用方可以不动 |
| **扩接口** | 现有抽象接不住这个变化 | 旧签名 → 新签名、全部调用点、兼容策略 |
| **建接口** | 没有这个抽象：新建模块，或把散落的收进来 | 职责一句话 + 对外签名 + 谁调用；收进来的旧实现清单 |
| **迁接口** | 抽象存在，但位置或层次错了 | 从哪挪到哪、为什么不是就地改、数据流方向怎么变 |
| **不建** | 一次性 / 即将删 / 止血且已排期替换 | 属于哪种；复发的代价（下次同类改动要碰几处） |

选中：**已有接口吸收**，因为两条后台循环手里一定会有 in-flight 快照，光靠调用方排序关不掉这个窗口，只有把「Close 之后调用仍然安全」变成引擎自己的不变量才关得掉；不做更彻底那档（把播放器生命周期收进一个可撤销的句柄层）的代价是：下次再有人在别处先关后摘，同类冻结会复发，要改的位置仍是这两处。

**三件必答**：

1. **缝在哪**——`internal/player/engine_mpv.go` 里每个会碰 `e.handle` 的入口：`getDouble`、`setFlag`、`seekLocked`、`endedLocked`、`Open`、`SetOption`、`WaitEvent`；以及 `internal/ui/app.go` 里 `removePane` 的顺序。
2. **公开符号怎么变**——不新增、不删除导出符号；`Close()` 之后 `Player` 的每个方法返回零值（`0` / `false` / `nil`）且不触碰句柄。`Engine.closed` 字段已存在，本次扩展它的语义并补守卫；`RenderFrame` 现有守卫保留。
3. **选「不建」的**——不适用（本次选已有接口吸收）。

**红线**：`references/modules.md` 的「何时该重构」命中任一，不许选「不建」；
同一模式打到第 2 个补丁，必须至少「建接口」。

### 1.5 实现步骤（微观）

<!-- 宏观定了之后，这里写具体单元：新增一个类还是一个函数、改哪几个文件、按什么顺序。测试不写在这（1.7）。 -->

| # | 做什么（单元） | 动哪里 | 依赖 |
|---|---|---|---|
| 1 | 给 `getDouble`、`setFlag`、`seekLocked`、`endedLocked`、`Open`、`SetOption`、`Play`、`Ended`、`Paused`、`SeekTo`、`Position`、`Duration`、`SetRate`、`Rate`、`WaitEvent` 加锁内 closed 守卫（统一走 helper）；`Close` 里 `mpv_terminate_destroy` 之后把 `handle` 置 nil | `internal/player/engine_mpv.go` | — |
| 2 | stub 补同一语义：Close 之后所有方法返回零值 | `internal/player/engine_stub.go` | 1 |
| 3 | `removePane` 顺序改为：`recordPane` → `p.Clear()` → `publishPanes()`（该路已不在快照里）→ 销毁引擎、从 controller 与 players 摘除 → 布局与状态刷新 | `internal/ui/app.go` | 1 |
| 4 | 画格加帧代号（`Clear` / `SetFile` 时自增）；交接闭包在代号已变时直接 `endHandoff()` 并跳过 `SetFrame`，避免读已释放缓冲（R5） | `internal/ui/pane.go`、`internal/ui/playback.go` | 3 |
| 5 | 新增测试：引擎 Close 后调用安全；卸载先摘快照后销毁；卸载后两条循环继续服务剩余画格；交接闭包跳过已卸载画格 | `internal/player/close_after_test.go`、`internal/ui/remove_test.go` | 1–4 |
| 6 | 真机复验：2 路与 4 路各卸载一路正在播放的视频，验证不冻结、重开可播 | 真机 `build/mvplayer.exe` | 1–5 |

**拆的规矩**（三条）：

1. **一步 = 一个改动单元**：加哪个类/函数、改哪个文件。写「优化一下」「搭好框架」不算。
2. **每步做完代码要能编译**：接口不能改一半留给下一步。
3. **依赖写出来**：谁必须在谁之后、哪几步能并行。

步数只是信号：T1 通常 ≤3，T2 通常 ≤8；超过很多说明任务该拆，回 1.0 报用户。

### 1.6 容易错忘漏的地方（≥3）

- 只改调用顺序、不改引擎：in-flight 快照仍会命中已销毁的引擎，冻结照旧。守卫必须落在引擎里。
- 守卫必须在 `e.mu` 之内先判 `closed`；判在锁外等于让调用与销毁并发，依旧可能碰到悬空句柄。
- `mpv_terminate_destroy` 之后必须把 `handle` 置 nil，否则守卫之外的任何新代码都可能二次使用。
- 不要把 `Close` 挪到新 goroutine 里「避开 UI 线程」：那只是把窗口换个位置，而且「关没关完」变得不可判定。
- `recordPane` 必须留在销毁之前（它要读该路位置写历史，R4）。
- 交接闭包读的是引擎帧缓冲：卸载后那块内存已释放，闭包必须跳过，否则是 use-after-free（可能表现为崩溃，不是这次的冻结）。
- 测试不能只断言「卸载后快照里没有它」——这条在修复前也成立；必须断言「Close 之后调用立即返回」和「卸载后两条循环仍在推进」。

### 1.7 验收标准 → 测试

| AC | 测试名（外观任务可加截图名） |
|---|---|
| AC1 2 路时卸载正在播放的一路，其余画格持续出帧 | `evidence/user-1408-2panes.png`、`user-1411-1pane.png`（用户真机）+ `v2d-remove-right-pre-0.png` → `v2d-after.png` |
| AC2 4 路同 AC1 | `evidence/final-pre2.png` → `final-after.png` → `final-after4s.png`（Four → ThreeR，`00:09/00:10` ▶、`00:09/00:10` Ⅱ、`00:09/00:12` Ⅱ，状态栏「3 路播放中」）+ `verify4` 汇总：`motion_before=23.04 removal_change=76.11 moving_samples=8/8` |
| AC3 卸载后 HUD 与状态栏继续更新（时间推进、路数减一） | AC1/AC2 截图里的 HUD 时间与状态栏路数：`2 路播放中` → `1 路已暂停`（2 路）；`4 路` → `3 路播放中`，三路 HUD 都在推进（4 路） |
| AC4 卸载后再打开视频能正常播放 | `final-reopen.png` → `final-reopen2.png`（`4 路播放中`，新画格 `00:03/00:10` Ⅱ）+ `verify4` 的 `reopen_change=16.08` |
| AC5 `Engine.Close()` 之后所有方法立即返回零值、不碰句柄 | `TestEngineMethodsAfterCloseReturn` |
| AC6 `removePane` 在销毁引擎之前已把该路移出发布快照 | `TestRemovePaneUnpublishesBeforeClose` |
| AC7 卸载后 `renderOnce` / `stepOnce` 继续服务剩余画格 | `TestLoopsKeepRunningAfterRemove` |
| AC8 交接闭包在画格已卸载/已换片时跳过 `SetFrame`（R5 的确定性覆盖） | `TestHandoffClosureSkipsRemovedPane`、`TestHandoffFrameDroppedWhenPaneUnloadsMidDecode` |

**复验方法（对每条真机 AC 都适用，写死不许省）**：每次卸载前后各取一张，必须证明「确实卸载了一路」——画格数减少且布局切换（Four → ThreeR、TwoV → One），状态栏路数同步减一。做不到这一条，任何「没冻结」的读数都作废（我第一轮就栽在这里：点空了却当成卸载成功）。

**取证手段（第二轮起，不再抢用户桌面）**：鼠标点击用 `PostMessage(WM_MOUSEMOVE/WM_LBUTTONDOWN/UP)` 直接投递给窗口，截图用 `PrintWindow`，全程不移动光标、不改窗口位置、不抢焦点。脚本在 `.dsh-tmp/pane-remove-freeze/diag/{launch,nohands,verify4}.ps1`。

**R5 的覆盖缺口（如实申报，不掩盖）**：崩溃那条窗口只有「`RenderFrame` 进行中或返回后、`fyne.Do` 闭包执行前」这一瞬间，真机上无法稳定制造；本次用 AC8 的两条单测做确定性覆盖（其中「渲染进行中卸载」那条在取样点改回旧位置时必红），真机只验证「卸载不再冻结、重开可播」，**不声称在真机上复现并消除那次偶发崩溃的时序**。

### 1.8 参考与交付

- 参考文档：`.dsh-tmp/pane-remove-freeze/evidence/goroutine-dump-frozen.txt`（冻结现场栈，修得对不对先比它）；`third_party/mpv/include/mpv/render.h`（render API 的线程与销毁规则，说明为什么「先关后摘」必然踩空）；`.docs/investigations/single-pane-flicker.md`（上一支任务的帧交接设计，本次不得破坏）。
- 交付物：代码（4 个实现文件）+ 测试（2 个文件）+ 任务文档 §1–§4 + 真机截图与探针 CSV（`.dsh-tmp` 内，不进 git）。

---

## §2 编写结果

### 2.1 改动清单

| 文件:行 | 为什么 |
|---|---|
| `internal/player/engine_mpv.go:189` | 新增 `closedLocked()`：锁内先判「已销毁或句柄已置空」，Close 之后的任何调用都不再触碰 mpv 句柄 |
| `internal/player/engine_mpv.go:181` | `mpv_terminate_destroy` 之后把 `handle` 置空，堵死二次使用 |
| `internal/player/engine_mpv.go:136,152,197,219,235,255,282,301,315,340,359` | 每个碰句柄的入口（SetOption / Open / Play / endedLocked / Paused / seekLocked / SetRate / WaitEvent / RenderFrame / getDouble / setFlagLocked）加锁内守卫，Close 后返回零值 |
| `internal/ui/app.go:334` | `removePane` 顺序改为 recordPane → Clear → publishPanes → 销毁引擎 → 刷新：销毁时该路已不在发布快照里 |
| `internal/ui/pane.go:158,274,290` | 新增帧代号 `frameEpoch`，`Clear` / `SetFile` 各自增一次 |
| `internal/ui/playback.go:113-116` | 交接闭包发现代号变了（画格被卸载或换片）就跳过 `SetFrame`，不读已释放的引擎缓冲 |
| `internal/player/engine_stub.go:25,41` | stub 与引擎同语义：Close 后所有方法返回零值（单测依赖这份语义一致） |

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestEngineMethodsAfterCloseReturn`（`internal/player/close_after_test.go`，需 `-tags mpv`） | Close 之后 Position / Duration / Paused / Ended / Rate / SeekTo / SetRate / Play / Pause / RenderFrame / 二次 Close 都必须立即返回零值，不碰句柄 | 基线实现（没有守卫）下**超时失败** 5.05 s：`a call after Close did not return: …`；在本实现里只删 `getDouble` 的守卫 → **SIGSEGV** 0.23 s（`mpv_get_property(NULL, …)`）。修复后 0.10 s 通过，不再有 F4 的 8 s 空等 |
| `TestRemovePaneUnpublishesBeforeClose`（`internal/ui/remove_test.go`） | 引擎 Close 的那一刻，该画格必须已不在 `activePanes()` 里 | 修复前失败：`the pane was still in the published snapshot when its engine was closed` |
| `TestHandoffClosureSkipsRemovedPane` | 交接中的那一帧在画格卸载后不得拷进画布（R5 的确定性覆盖） | 修复前失败：`the queued frame was copied into the canvas after the pane's engine was destroyed` |
| `TestHandoffFrameDroppedWhenPaneUnloadsMidDecode` | 卸载落在 `RenderFrame` **进行中**时也要丢帧（复审 F2 要求的顺序用例；代号必须在解码前取样） | 把代号取样点挪回 `RenderFrame` 之后 → 立刻失败：`a frame decoded before the unload was painted into the cleared pane` |
| `TestLoopsKeepRunningAfterRemove` | 卸载一路后，剩余画格的 `renderOnce` / `stepOnce` 继续推进（用户报的现象） | 护栏而非变异型：stub 不会挂，所以修复前也通过。它守的是「以后有人再断掉这条链路就红」 |

### 2.3 门禁输出

```
$ docker run --rm -v <worktree>:/src -w /src ... mvplayer-test:1 bash -c \
    "go vet ./... && go vet -tags mpv ./... && go test ./... && go test -tags mpv -count=1 ./internal/player/"
--- vet ---
（无输出）
--- test ---
ok  	mvplayer/internal/history	(cached)
ok  	mvplayer/internal/layout	(cached)
ok  	mvplayer/internal/player	0.005s
ok  	mvplayer/internal/ui	2.533s
--- real engine ---
ok  	mvplayer/internal/player	0.135s
exit 0

$ docker run --rm ... mvplayer-test:1 bash -c "go test -race -count=1 ./internal/ui/ ./internal/player/"
ok  	mvplayer/internal/ui	24.247s
ok  	mvplayer/internal/player	1.015s
exit 0
```

为什么不是 `scripts/build-windows-docker.ps1`：该脚本开头会 `Stop-Process` 正在运行的 mvplayer 以便覆盖 `build/mvplayer.exe`，而用户此刻正在真机点验收。上面四条与脚本内部执行的是同一组命令（同一个 golang:1.27.4-bookworm 基础镜像 + 同样的依赖集），只是不碰用户的进程。跨平台出包与全量门禁留给 parent 合并后在主干跑。

### 2.4 设计一致性（有设计稿时）

外观：无，不做设计比对。本次唯一涉及视觉的文件是 `internal/ui/pane.go`，只加了帧代号字段与两处自增，界面观感不变。

修复后的真机记录（全部存于 `.dsh-tmp/pane-remove-freeze/evidence/`，用投递鼠标消息 + `PrintWindow` 采集，不移动光标、不改窗口、不抢焦点）：

| 记录 | 内容 |
|---|---|
| `final-pre.png` / `final-pre2.png` | 4 路，两次采样差 `23.04`：卸载前确实在播 |
| `final-after.png` | 点掉右上画格后 150 ms：差 `76.11`，Four → ThreeR，路数 4 → 3 |
| `final-after4s.png` | 卸载后约 4 s：三路 `00:09/00:10`（▶）、`00:09/00:10`（Ⅱ）、`00:09/00:12`（Ⅱ），状态栏「3 路播放中」 |
| `final-reopen.png` / `final-reopen2.png` | 空位重新打开一路后：状态栏「4 路播放中」，新画格 `00:03/00:10`（Ⅱ）在播，900 ms 差 `16.08` |
| `user-1408-2panes.png` / `user-1411-1pane.png` | 用户自己抓的 2 路记录（前文已说明它证明什么） |
| `v2d-remove-right-pre-0.png` → `v2d-after.png` | 2 路卸载：`2 路播放中` → `1 路`，幸存画格从 `00:03` 推进到 `00:09` |

`final-*` 六张来自 **2026-11-29T15:07:29 由 HEAD（`601ff22`）重新出的** `build/mvplayer.exe`，在此之前用 14:03 的包跑过的同场景记录（`four-*`）作废但留在目录里备查。采样汇总（`verify4.ps1` 输出）：`motion_before=23.04 removal_change=76.11 moving_samples=8/8 reopen_change=16.08`。

### 2.5 自审（T2/T3 七条；T1 只做 1/4/5）

> 级别：T2　跳过：无（I0 调研、规划批准、审核都做了）

1. 变异：四条 red→green 见 2.2（其中「渲染进行中卸载」为复审 F2 后补），修复前的失败输出都是真跑出来的。
2. 接线：删掉 `internal/ui/playback.go:116` 的比较 → `TestHandoffClosureSkipsRemovedPane` 红；把代号取样点从 `internal/ui/playback.go:108` 挪回 `RenderFrame` 之后 → `TestHandoffFrameDroppedWhenPaneUnloadsMidDecode` 红；把 `internal/ui/app.go` 里提前的 `publishPanes()` 挪回函数末尾 → `TestRemovePaneUnpublishesBeforeClose` 红；删掉 `closedLocked()` 的任一调用点 → `TestEngineMethodsAfterCloseReturn` 在对应方法上超时（`getDouble` 那条是 SIGSEGV）。
3. 用例名 vs 断言：四个名字直说断言对象（after close / unpublishes before close / skips removed pane / dropped when unloads mid decode），断言里没有夹带别的行为。
4. 注释 vs 事实：新注释只说「Close 之后调用必须安全」与「帧代号保证不显示上一个文件的画面」，都不再声称读已释放内存；`grep -n closedLocked` 得到 11 个调用点，与注释里「每个入口」的说法一致。
5. 静默路径：修复后卸载一路，用户看到的是剩余画格继续播、状态栏路数减一；被卸载那一路直接消失，无弹窗、无残留帧。引擎已销毁仍被调用时返回零值（HUD 走 0，不崩）。
6. 最薄弱的一处：`frameEpoch` 只能识别「画格内容变了」，识别不了「绕过 `Clear`/`SetFile` 直接改 `p.frame`」——目前没有第三条这样的路径，但将来新增的话必须同步自增。
7. 边界：未动 `player.go` 接口签名；未命中 `references/modules.md` 的重构触发条件；`engine_mpv.go` 由 331 行增至 372 行属正常增长；未越界改别的包；临时文件全在 `.dsh-tmp/pane-remove-freeze/`。

### 2.6 顺带发现（不在本支修）

- 引擎销毁发生在 UI 线程且耗时 300 ms 量级：不冻结别的画格（引擎级守卫之后），但这 300 ms 内界面会掉帧。要不要把销毁移出 UI 线程是「手感」问题，另行评估，不在本支。
- 屏幕级取证会被 Windows 任务视图/其它窗口遮挡污染：我这次有一轮把「覆盖层静止」误读成「应用冻结」。以后做画面类取证优先 `PrintWindow` 或应用内读数，屏幕 BitBlt 只作辅助。

### 2.7 收尾证据

```
$ Get-CimInstance Win32_Process | Where-Object CommandLine -match 'mvplayer|closehang|mvplayer-test'
ProcessId Name                 CreationDate
     2300 DeepSeek Harness.exe 2026/11/29 14:14:20
    21512 pwsh.exe             2026/11/29 14:14:20
（只剩宿主进程本身；我起的 mvplayer / closehang 实例已全部退出，用户自己的实例由用户关闭）

$ git status --porcelain --ignored=no | Select-String '\.dsh-tmp|build/'
(empty)
```

临时产物（诊断程序、探针脚本、截图、goroutine 栈转储）全在 `.dsh-tmp/pane-remove-freeze/`，被 `.gitignore` 覆盖，随 worktree 消失。

---

## §3 审查意见（审核者 fa2ff621-56a6-474f-a262-5b17a8f55d22）

<!-- 合并提交的 `Review:` 从这里抄，是审核者的会话 id，不是审核提交号。 -->

### 3.1 第 1 轮

审核者 `fa2ff621-56a6-474f-a262-5b17a8f55d22`（agent `reviewer-pane-remove-freeze`），区间 `f0a570c..HEAD`（`0de79e9`），2026-11-29T14:34。

F1(P1) `.docs/tasks/pane-remove-freeze.md:174-176`（§1.7 的 AC1/AC2 证据名）| repro: 在 `<worktree>/.dsh-tmp/pane-remove-freeze/evidence/` 按 §1.7 的名字查 `remove-2-after-*`、`remove-4-after-*`、`probe-remove2.csv`、`probe-remove4b.csv` → 四个全部 0 命中；存在的唯一 4 路记录是 `remove4-*.png` + `probe-remove4.csv`，时间 13:15:07–13:15:22，早于修复后的 `build/mvplayer.exe`（14:03:05），属修复前基线 | 期望: AC2（4 路卸载）与 AC4（卸载后重开可播）各有一条**修复后**的真机记录——§1.5 步骤 6 本来就把「2 路与 4 路各卸载一路正在播放的视频，验证不冻结、重开可播」写成交付步骤 | 实际: 两条都没有。§2.4 只引用用户的两张 2 路截图，并如实申报了缺口；但 §1.5 步骤 6 与 §1.7 的 AC 清单没有同步改口，且 §1.7 点名的证据文件与现存文件对不上 | 影响: 用户原话点名的正是「1~4 路」和「重新加载视频还能看到被冻住」，这两条在合并前没有任何事后记录 —— 真出问题会是用户先撞上。缓解事实：4 路卸载在单测里被 `TestRemoveMiddlePaneKeepsOthersWired`（`internal/ui/frames_test.go:108`，4 路卸中间一路 + 空槽重新绑片）覆盖，代码路径与 2 路完全同一段，所以这是证据缺口而不是已知行为缺陷；补法只需一次 4 路真机卸载 + 一次重开（14:03 那个 exe 已含本修复：同一 exe 的 2 路卸载没有冻，见 C7）

F2(P2) `internal/ui/playback.go:103-116`（代号取样点在 `RenderFrame` 返回之后）以及 `internal/ui/pane.go:152-158`、任务文档 §1.2 的因果描述 | repro: 读 `internal/player/engine_mpv.go:312-335`——`RenderFrame` 把帧写进 `e.bufs[idx]`（Go 堆切片），返回的 `img.Pix` 就指向它；`Close()`（同文件 169-183）只释放 `rctx` 与 handle，从不动 `e.bufs`。所以 `doAsync` 闭包里的 `draw.Draw(p.frame, …, img, …)` 读到的是仍然被 `img` 引用、GC 不会回收的 Go 内存，**不是**已释放内存 | 期望: 代号在进 `RenderFrame` **之前**取样（这样卸载/换片落在渲染中或渲染后都必然代号不等）；注释与 §1.2 把后果改写成真实的那个——旧片一帧被画进已清空/已被复用的画格，最多一帧、不崩 | 实际: `epoch := pane.frameEpoch.Load()` 在 `RenderFrame` 返回后才取，卸载若恰好落在「RenderFrame 返回 → Load」之间（ns 级窗口），闭包拿到的是**新**代号，比较相等 → 守卫放行；同时注释与 §1.2 把 Go 堆切片写成 use-after-free，并据此声称覆盖了「偶发崩溃」的第二个后果 | 影响: 漏缝本身后果很轻（旧片一帧，且被卸载的画格已不在 stage 里），真正的代价是这条假因果会让人以为崩溃面已被这段守卫覆盖 —— 而真正的崩溃面是 `getDouble` 那条（去掉守卫即 SIGSEGV，见 C3）。改一行 + 改两句注释即可

F3(P3) `.docs/tasks/pane-remove-freeze.md:262`（§2.5.7「`engine_mpv.go` 由 331 行增至 366 行」）| repro: `(Get-Content internal/player/engine_mpv.go).Count` → 372（基线 331 对得上）| 期望 372 | 实际 366 | 影响: 无，只是数字口径错

F4(P3) `internal/player/close_after_test.go:69-72`（等文件装载的 8 s 循环）| repro: `go test -tags mpv -count=1 -run TestEngineMethodsAfterCloseReturn -v ./internal/player/` → PASS (8.03 s)；把 `engine_mpv.go` 换回基线实现再跑 → FAIL (13.04 s)。两种情况都说明 `e.Duration() <= 0` 的循环是跑满 8 s 超时退出，从未等到装载 | 期望: 等不到就 `t.Skip`/`t.Fatal`，或换容器里也能 demux 出 duration 的素材；注释「torn down a live playback chain」要么成立要么删掉 | 实际: 静默超时 8 s 后，断言的是「没装载文件的引擎」（回归仍能抓：去掉守卫即 SIGSEGV，实测）| 影响: 门禁每次白等 8 s，注释声称的场景没有被真正覆盖

```
判定：需修
P0：0   P1：1   P2：1   P3：2（不打回）

已测：
  C1 验收对账    不过 —— AC5–AC8 有测试；AC1/AC3 由 14:10:35/14:10:45 的 v2d 序列钉住；AC2、AC4 无修复后证据（F1）
  C2 变异抽查    抽 4 条全红：①internal/ui/playback.go:116 epoch 比较改成恒假 → TestHandoffClosureSkipsRemovedPane 红 ②删 internal/ui/app.go:337 publishPanes → TestRemovePaneUnpublishesBeforeClose 红 ③删 internal/ui/pane.go:291（Clear 的 frameEpoch.Add）→ TestHandoffClosureSkipsRemovedPane 红 ④删 internal/player/engine_mpv.go:340-342（getDouble 守卫）→ TestEngineMethodsAfterCloseReturn 在 Position 上 SIGSEGV（`_Cfunc_get_double(0x0,…)`）红；还原后 4 文件与备份逐字节相同、`git status --porcelain` 为空
  C3 接线        缝 = internal/player/engine_mpv.go 的 closedLocked 守卫（11 处调用点，实测与 §2.5.4 一致）+ internal/ui/app.go:337 的 publishPanes；删掉 getDouble 那条守卫 → 红（同上）；基线实现下同一条测试是 13 s 超时失败（卡死），即用户看到的冻结
  C4 静默路径    卸载：无弹窗、无错误框，画格消失、状态栏「2 路播放中」→「1 路已暂停」（v2d 序列）；引擎已销毁仍被调用时返回零值且立即返回，不再占锁阻塞 UI
  C5 话术核对    grep 核过 §2.1 的 11 处 closedLocked 调用点（实到 11 + 1 处定义）、§1.4「缝」列的 7 个入口全部命中守卫、§2.5.7 行数（366≠372，F3）、§1.2 与 pane.go 注释的 use-after-free（与 RenderFrame 实现相反，F2）
  C6 复跑门禁    容器内（mvplayer-test:1）：`go vet ./... && go vet -tags mpv ./...` 无输出；`go test -count=1 ./internal/ui/ ./internal/player/` ok；`go test -tags mpv -count=1 ./internal/player/` ok；`go test -race -count=1 ./internal/ui/` ok（23.9 s）
  C7 真机截图    有 —— v2d-remove-right-pre-0.png（14:10:35，2 路，mov_bbb 00:03/00:10，状态栏「2 路播放中」）→ v2d-after.png（14:10:45，1 路 mov_bbb 00:09/00:10，状态栏「1 路」，布局切成单画格）：卸载确实发生、剩余画格继续推进 6 s、路数减一。只覆盖 2 路
  D1 设计一致    N/A —— §1.1 写「外观：无」；`internal/ui/pane.go` 只加 frameEpoch 字段与两处自增，`beginHandoff`/`endHandoff` 未改；用户两张截图里工具栏/画格/HUD 外观未变
  C8 模块边界与抽象 已有接口吸收，与 §1.4 一致：无新增/删除导出符号（`closedLocked`、`frameEpoch` 都未导出）、无跨模块 import、无 reach-in；「不建」的补丁计数为 0；`internal/ui/pane.go` 握手语义未动；`player.go` 接口签名未动

最重的一条：AC2/AC4（4 路卸载、卸载后重开）没有修复后的真机记录 —— 用户原话点名的正是这两条。
修完回看：①一次 4 路卸载 + 一次重开的真机记录（画格数减少 + 布局切换 + 状态栏路数；§1.7 的证据文件名改成实际存在的名字）②F2 代号取样点挪到 RenderFrame 之前、注释/§1.2 因果改写，并补一条「渲染进行中卸载」的顺序用例。
```

### 3.2 第 2 轮

审核者 `fa2ff621-56a6-474f-a262-5b17a8f55d22`，增量 `0de79e9..601ff22`（HEAD `601ff22`），2026-11-29T15:05。

**逐条回应**

- F1(P1) **已解决**。四张图我自己打开核对过：`four-pre2.png`（4 路、状态栏「4 路播放中」，四路 00:07/00:07/00:04/00:04）→ `four-after.png`（3 路、Four→ThreeR、状态栏「3 路播放中」）→ `four-after4s.png`（同一 3 路，HUD 推进到 00:10/00:09/00:10，图标仍 Ⅱ）→ `four-reopen2.png`（回到 4 路、状态栏「4 路播放中」、新画格 mov_bbb 00:03/00:10 在播）。AC2/AC3/AC4 都有修复后的事后记录，§1.7 的证据名也对上了现存文件。
- F2(P2) **已解决**。`internal/ui/playback.go:108` 现在在 `RenderFrame`（同文件 :109）之前取样；`internal/ui/pane.go` 字段注释与 §1.2 的「更正」块都改成真实因果（Go 堆切片、旧片一帧）。新变异实测：把取样点挪回 `RenderFrame` 之后 → `TestHandoffFrameDroppedWhenPaneUnloadsMidDecode` 红（`internal/ui/remove_test.go:124: a frame decoded before the unload was painted into the cleared pane`），同一轮的 `TestHandoffClosureSkipsRemovedPane` 仍绿 —— 说明新用例钉的确实是取样顺序；还原后与备份 identical。
- F3(P3) **已解决**：§2.5.7 写 372，实测 372。
- F4(P3) **已解决**：`TestEngineMethodsAfterCloseReturn` 实测 0.01 s（上一轮 8.03 s）；8 s 等待现在只在 `MVPLAYER_SAMPLE` 给了真素材时才发生，等不到就 `t.Fatalf`。

**新发现（都不打回）**

G1(P3) `.docs/tasks/pane-remove-freeze.md:384`（§4 的 F1 行）与 §2.4 表 | repro: 打开 `four-after4s.png` → 三路 HUD 是 `00:10/00:10`、`00:09/00:10`、`00:10/00:12` | 期望: 描述与截图一致 | 实际: 文档写「三路仍是 00:07/00:10、00:07/00:10、00:07/00:12」| 影响: 只是描述错；结论反而更强（时间推进了 4 s 以上，三路确实在走）

G2(P3) `internal/ui/playback.go:100-108`（取样点在 `beginHandoff` 之后、`RenderFrame` 之前）| repro: 读该段并走一遍顺序——`beginHandoff` 成功 →（UI 线程 `Clear`）→ `epoch := Load()` 取到新代号 → `RenderFrame` 仍从旧 `rp.pl` 出帧 → 闭包比较相等、放行 | 期望: 取样挪到 `beginHandoff` 之前，「本帧生命周期内画格变过」就一律丢弃 | 实际: 还剩 `beginHandoff` → 取样 这段 ns 级窗口（后果同 F2：一帧旧画面，画格往往已不在 stage）| 影响: 只是稳健性；现有两条交接用例都不覆盖这个顺序。不阻塞

G3(P3) 4 路/重开证据来自 14:03:05 构建的 `build/mvplayer.exe`，早于本轮 F2/F4 的改动 | repro: `Get-ChildItem build/mvplayer.exe` → 14:03:05；`four-*.png` → 14:47:02–14:47:16 | 期望: 最好用 HEAD 的二进制重跑一次，或在 §2.4 注明构建时点 | 实际: 证据是上一轮的二进制（引擎守卫与卸载顺序都是同一份，本轮只挪了取样点与注释）| 影响: AC2/AC4 的结论仍成立；只是「修复后的二进制」严格说不等于 HEAD

**闸门残留（不阻塞判定，但 G5 前必须由 owner 自己改）**：§3.1 的 4 个短路径我已改成仓库相对路径，`check-alignment.ps1 … --verify-refs` 现在只剩另一处同类 token —— §4「闸门现状」那句（`.docs/tasks/pane-remove-freeze.md:389`）里还有 4 个「文件名+行号」式短名（app.go 的 337 行、engine_mpv.go 的 340–342 行、pane.go 的 290 行、playback.go 的 116 行），所以仍 exit 3。那段是你的，我没动；另外它「原因只有 §3.1 复审文本里 4 个短路径引用」这句在 §3.1 修好后已不成立，需要改写。§3 标题上一轮的重复「（审核者 …）」我顺手去掉了。

```
判定：可合并
P0：0   P1：0   P2：0   P3：3（不打回）

已测：
  C1 验收对账    过 —— AC1–AC4 的真机记录逐张打开核对过（four-pre2 → four-after → four-after4s；four-reopen2）；AC5–AC8 有测试，AC8 现在两条
  C2 变异抽查    本轮 1 条新变异：代号取样点挪回 `RenderFrame` 之后 → TestHandoffFrameDroppedWhenPaneUnloadsMidDecode 红、旧用例仍绿；还原后与备份 identical
  C3 接线        本轮未动接线；上一轮的 `internal/player/engine_mpv.go` closedLocked 守卫（11 处）与 `internal/ui/app.go:337` 的 publishPanes 顺序仍在位
  C4 静默路径    卸载后无弹窗、无错误框；状态栏「4 路播放中」→「3 路播放中」→ 重开后「4 路播放中」；引擎销毁后调用返回零值
  C5 话术核对    §4 四行逐条核：372 ✓、0.01 s ✓、新用例变异信息 ✓、MVPLAYER_SAMPLE 门控 ✓、four-after4s 时间 ✗（G1）
  C6 复跑门禁    容器内（mvplayer-test:1）：`go vet ./... && go vet -tags mpv ./...` 无输出；`go test -count=1 ./internal/ui/ ./internal/player/` ok；`go test -tags mpv -count=1 ./internal/player/` ok 0.224 s；新用例 PASS 0.04 s；close-after 0.01 s
  C7 真机截图    有 —— 4 路卸载前/后/4 s 后 + 重开，见 F1 行；配 2 路的 v2d 序列
  D1 设计一致    N/A —— §1.1 写「外观：无」；本轮只改注释、取样点与测试，无视觉变化
  C8 模块边界与抽象 无导出符号变化、无跨模块 import、`player.go` 接口未动；新增测试类型（unloadDuringRender）未导出

最重的一条：无 P0/P1/P2；三条 P3 分别是证据描述的时间写错（G1）、取样点还剩一段 ns 级窗口（G2）、以及 4 路证据来自上一轮的二进制（G3）。
修完回看：G1 改描述即可；G2 可选（把取样挪到 beginHandoff 之前）；G3 可选用 HEAD 二进制重跑或注明构建时点。G5 前先把 §4:349 的 4 个短路径改掉，`check-alignment --verify-refs` 才会回到 exit 0。
```

### 3.3 第 3 轮

审核者 `fa2ff621-56a6-474f-a262-5b17a8f55d22`，增量 `601ff22..737281f`（HEAD `737281f`），2026-11-29T15:16。

**逐条回应**

- G1(P3) **已解决**。`final-after4s.png` 我自己打开核过：三路读数 `00:09/00:10`（▶）、`00:09/00:10`（Ⅱ）、`00:09/00:12`（Ⅱ），状态栏「3 路播放中」—— §2.4 与 §4 的更正与截图完全一致，§1.7 的 AC2 行也换成了 `final-*` 与新读数。
- G2(P3) **已解决**。`internal/ui/playback.go` 里 `epoch := pane.frameEpoch.Load()` 现在位于 `beginHandoff()` 之前；这样「拿到交接槽 → 取样」那段窗口不再存在，本帧生命周期内画格一旦变过就必然代号不等。
- G3(P3) **已解决**。`final-*` 六张时间 15:08:28–15:08:47，`build/mvplayer.exe` 15:07:29（晚于 `601ff22`）：`final-pre2`（4 路、「4 路播放中」）→ `final-after4s`（3 路、ThreeR、「3 路播放中」，三路 HUD 都在 9 s 段）→ `final-reopen2`（4 路、「4 路播放中」、新画格 mov_bbb `00:03/00:10` Ⅱ 在播）。4 路卸载与「卸载后重开」在 HEAD 的包上复现良好。

**闸门**：`check-alignment.ps1 … --verify-refs` 实测 **exit 0**（「✓ 引用完整：5 条要求全部可追溯 / ✓ 引用目标都存在」）；§4 那句也按实际改写过了。

**复跑**

- 容器内 `go vet ./...` + `go vet -tags mpv ./...` 无输出；`go test -count=1 ./...` 四包 ok（ui 2.586 s）；`go test -tags mpv -count=1 ./internal/player/` ok 0.235 s；四条交接/卸载用例（`TestHandoffClosureSkipsRemovedPane`、`TestHandoffFrameDroppedWhenPaneUnloadsMidDecode`、`TestRemovePaneUnpublishesBeforeClose`、`TestLoopsKeepRunningAfterRemove`）全 PASS。
- 本轮变异 2 条：①把取样挪回 `beginHandoff()` 之后 → 两条交接用例仍全绿（说明 G2 这个顺序没有测试钉住；§4 的变异列本来就写成「挪到之前后全绿」，不算虚报）②把代号比较改成恒假 → 上述两条交接用例双红，守卫本身仍被钉住。两次都还原到与备份 identical。

**观察（不计 finding）**

- G2 那个顺序没有任何测试能钉住（回退全绿）。注释已写明理由，够了；要钉它得造一条「交接槽被占用期间画格被清空」的用例，收益很小，不建议为它再开一轮。
- §1.7 的 AC2 行用「▲」表示图标，§2.4/§4 用「▶」，截图里是 ▶ —— 纯文案符号不一致。

```
判定：可合并
P0：0   P1：0   P2：0   P3：0（前两轮的 F1–F4、G1–G3 全部关闭）

已测：
  C1 验收对账    过 —— AC1–AC4 的证据全部换成 HEAD 包的 final-* 记录并逐张打开核对；AC5–AC8 的测试都在
  C2 变异抽查    2 条：取样回退到 beginHandoff 之后 → 全绿（G2 未被钉住，已如实申报）；代号比较恒假 → 双红；两次还原 identical
  C3 接线        未变（closedLocked 守卫 + publishPanes 顺序）
  C4 静默路径    未变；final 系列无弹窗，状态栏路数 4 → 3 → 4
  C5 话术核对    核了 §1.7 的 AC2/AC3/AC4 三行、§2.4 六行、§4 三行：读数、时间戳、构建时间全部对得上（▲/▶ 的符号差异见观察）
  C6 复跑门禁    容器内：vet ×2 无输出；go test ./... 四包 ok；-tags mpv player ok 0.235 s；四条交接/卸载用例全 PASS
  C7 真机截图    有 —— final-pre2 → final-after4s → final-reopen2，4 路卸载与重开都在 HEAD 的包上
  D1 设计一致    N/A —— §1.1 写「外观：无」；本轮只挪取样点与改文档
  C8 模块边界与抽象 无导出符号 / 接口 / import 变化

最重的一条：无待修项；G1–G3 均已关闭，`check-alignment --verify-refs` 回到 exit 0。
修完回看：无；合并后按 §5 走主干全量门禁即可。
```

---

## §4 修复记录

<!-- owner 写。对每条 finding 的回应。 -->

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|
| F1(P1) | 补 4 路卸载 + 卸载后重开的**修复后**真机记录；取证方式换成「投递鼠标消息 + `PrintWindow`」，全程不移动光标、不改窗口、不抢焦点；§1.7 的证据名改成实际存在的文件 | `final-pre.png` → `final-after.png` → `final-after4s.png`；`final-reopen.png` → `final-reopen2.png`；`verify4.ps1` 汇总 | `motion_before=23.04 removal_change=76.11 moving_samples=8/8 reopen_change=16.08`；`final-after4s.png`：三路 `00:09/00:10`（▶）、`00:09/00:10`（Ⅱ）、`00:09/00:12`（Ⅱ），状态栏「3 路播放中」 |
| F2(P2) | 代号取样点从 `RenderFrame` 之后挪到之前（`internal/ui/playback.go:108`）；`internal/ui/pane.go` 字段注释与 §1.2 的「use-after-free」改写成真实后果（旧片一帧），并明确偶发崩溃的根因是「在已销毁的 mpv 句柄上调用 libmpv」 | `TestHandoffFrameDroppedWhenPaneUnloadsMidDecode`（新增） | 把取样点挪回 `RenderFrame` 之后 → 该测试红：`a frame decoded before the unload was painted into the cleared pane` |
| F3(P3) | §2.5.7 行数 366 → 372 | — | `(Get-Content internal/player/engine_mpv.go).Count` = 372 |
| F4(P3) | 引擎测试去掉静默 8 s 空等：只有 `MVPLAYER_SAMPLE` 真给了素材时才等 duration 并要求装载成功；默认路径不再声称「live playback chain」 | `TestEngineMethodsAfterCloseReturn` | 该测试从 8.03 s 降到 0.10 s；容器里没有可 demux 素材这件事不再被注释掩盖 |
| G1(P3) | §2.4 与 §4 里 `four-after4s` 的描述改成实测读数（上一轮写的是上一版包的数） | — | 重跑后 `final-after4s.png` 实测 `00:09/00:10`（▶）、`00:09/00:10`（Ⅱ）、`00:09/00:12`（Ⅱ），状态栏「3 路播放中」 |
| G2(P3) | 帧代号取样点再往前挪到 `beginHandoff()` **之前**，关掉「拿到交接槽→取样」之间那段窗口 | 既有两条交接用例 + `TestHandoffFrameDroppedWhenPaneUnloadsMidDecode` | 删掉比较 → `TestHandoffClosureSkipsRemovedPane` 红；把取样挪回 `RenderFrame` 之后 → 新用例红；挪到 `beginHandoff()` 之前后全绿 |
| G3(P3) | 用 HEAD（`601ff22`）在 15:07:29 重新出包并重跑 4 路 + 重开场景，证据换成 `final-*`；上一版包的 `four-*` 标注作废 | `final-*` 六张 + `verify4` 汇总 | `motion_before=23.04 removal_change=76.11 moving_samples=8/8 reopen_change=16.08`；`final-reopen2.png`：`4 路播放中`，新画格 `00:03/00:10`（Ⅱ） |

**闸门现状（2026-11-29T15:1x 更新）**：`check-alignment.ps1 --verify-refs` **exit 0**。上一轮那句「原因只有 §3.1 的 4 个短路径引用」已不成立——审核者把 §3.1 的四处改成了仓库相对路径，我也把自己这段里的同形短名去掉了。现在 5 条需求全部可追溯，文档里所有 `文件:行` 引用都能解析到真实文件。

**第二轮修改的门禁**（容器内，同上镜像）：

```
go vet ./... && go vet -tags mpv ./...        无输出
go test -count=1 ./...                        ok history/layout/player/ui
go test -tags mpv -count=1 ./internal/player/ ok 0.115s
go test -race -count=1 ./internal/ui/ ./internal/player/   ok ui 29.1s / player 1.0s
```

---

## §5 收尾

- 闸口记录：
  - G1 规划：`check-alignment.ps1 --verify-refs` exit 0（4 条需求可追溯）；定级 T2；根因定位到线程栈（5Hz 循环读已销毁内核、持锁不返回；渲染循环等同一把锁 → 全部画格冻结）。
  - 需求裁定（用户 2026-11-29T13:50）：「1行，2修，我确实遇到过偶发崩溃」——方案批准；第 3 步（交接帧遇到已卸载画格直接丢弃）从"顺手"升级为执行范围内的正式项。
  - G3 共 3 轮：第 1 轮需修（F1–F4）、第 2 轮需修（G1–G3）、第 3 轮 **可合并**（全部关闭，无待修项）。
- 裁定：
  - 新增事实入档：用户实际遇到过偶发崩溃 → 把"读已释放内存"这类理论风险改为已发生现象处理；owner 随后自我更正了因果（帧缓冲是 Go 内存、销毁不释放，真实后果是"旧片一帧被画进已清空/已复用的画格"，而崩溃与冻结同源：在已销毁的视频内核上继续调用）。
  - 取证方式变更（越过原计划，属改进）：改成"鼠标消息直接投给窗口 + `PrintWindow` 读窗口表面"，不动光标、不移动、不抢焦点；旧包证据（`four-*`）已标注作废。
- 合并：`68376a5`，`Review: fa2ff621-56a6-474f-a262-5b17a8f55d22`
- 合并后门禁：绿。main 上 `scripts/build-windows-docker.ps1` exit 0（容器内 `go vet` 两套 tag + 四包测试 + Windows 交叉编译 + PE/依赖校验）；`git status` 空。
- 清理：owner5 删掉 `.dsh-tmp/pane-remove-freeze/` 122 个文件 / 359.2 MB（截图与采样、诊断程序与探针版 app、116 MB libmpv 副本、隔离 APPDATA）；自建镜像 `mvplayer-test:1`（1.57 GB）已由 parent 删除；无悬空容器。worktree `F:/programing/mvplayer_wt/pane-remove-freeze` 与分支 `task/pane-remove-freeze` 已删，`git worktree list` 只剩主仓。
- 遗留（进队列，均不阻塞）：
  1. 真机无法稳定制造"偶发崩溃"那一瞬，该场景只有两条确定性单测覆盖（含"渲染进行中卸载"）；真机只保证"卸载不再冻结、重开可播"。
  2. 取样点挪到 `beginHandoff()` 之前的顺序**没有测试能钉住**（回退取样点仍全绿）；注释已写明理由，若此处再出问题，第一件事是补"交接槽被占用期间画格被清空"的用例。

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：已完成并合入 main（68376a5）；未推送，等用户指令
已批：无设计锁（外观：无）；方案=先摘列表再销毁 + 销毁后调用零值返回 + 交接帧遇卸载即丢弃
未做：git push origin main（用户明确发话才做）
勿动：internal/player 的 destroy/closed 守卫；removePane 的顺序（先摘后销）
文档：.docs/tasks/pane-remove-freeze.md §0–§5
```
