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
- 悬空指针还有第二个后果（对应用户遇到的**偶发崩溃**）：渲染循环已排进 `fyne.Do` 队列的交接闭包（`internal/ui/playback.go:111`）读的是该引擎的帧缓冲，卸载后那块内存已释放，`draw.Draw`（`internal/ui/pane.go:380`）读它属于 use-after-free。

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
| AC1 2 路时卸载正在播放的一路，其余画格持续出帧（3 秒内像素差远大于 0） | 真机 `evidence/remove-2-after-*.png` 序列 + `probe-remove2.csv` |
| AC2 4 路同 AC1 | 真机 `evidence/remove-4-after-*.png` 序列 + `probe-remove4b.csv` |
| AC3 卸载后 HUD 与状态栏继续更新（时间推进、路数减一） | AC1/AC2 截图序列的 HUD 与状态栏条带差异 |
| AC4 卸载后再打开视频能正常播放 | 真机重开一次 + 截图 |
| AC5 `Engine.Close()` 之后所有方法立即返回零值、不碰句柄 | `TestEngineMethodsAfterCloseReturn` |
| AC6 `removePane` 在销毁引擎之前已把该路移出发布快照 | `TestRemovePaneUnpublishesBeforeClose` |
| AC7 卸载后 `renderOnce` / `stepOnce` 继续服务剩余画格 | `TestLoopsKeepRunningAfterRemove` |
| AC8 交接闭包在画格已卸载/已换片时跳过 `SetFrame`（R5 的确定性覆盖） | `TestHandoffClosureSkipsRemovedPane` |

**复验方法（对每条真机 AC 都适用，写死不许省）**：每次自动化点击卸载前，先取一张截图；点击后取一张，必须证明「确实卸载了一路」——画格数减少且布局切换（例如 3 路 ThreeR → 2 路 TwoV、2 路 TwoV → 1 路 One），状态栏路数同步减一。做不到这一条，任何「没冻结」的读数都作废（我第一轮就是栽在这里：点空了却当成卸载成功）。

**R5 的覆盖缺口（如实申报，不掩盖）**：崩溃那条窗口只有「`RenderFrame` 返回后、`fyne.Do` 闭包执行前」这一瞬间，真机上无法稳定制造；本次用 AC8 的单测做确定性覆盖，真机只验证「反复卸载不再冻结、不再出现新增崩溃」，**不声称能在真机上复现并消除那次偶发崩溃的时序**。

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
| `TestEngineMethodsAfterCloseReturn`（`internal/player/close_after_test.go`，需 `-tags mpv`） | Close 之后 Position / Duration / Paused / Ended / Rate / SeekTo / SetRate / Play / Pause / RenderFrame / 二次 Close 都必须立即返回零值，不碰句柄 | 修复前**超时失败**（5.05 s）：`a call after Close did not return: the engine touched a destroyed mpv handle and blocked`；修复后 0.24 s 通过 |
| `TestRemovePaneUnpublishesBeforeClose`（`internal/ui/remove_test.go`） | 引擎 Close 的那一刻，该画格必须已不在 `activePanes()` 里 | 修复前失败：`the pane was still in the published snapshot when its engine was closed` |
| `TestHandoffClosureSkipsRemovedPane` | 交接中的那一帧在画格卸载后不得拷进画布（R5 的确定性覆盖） | 修复前失败：`the queued frame was copied into the canvas after the pane's engine was destroyed` |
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

真机截图（用户自己抓的两张，存于 `.dsh-tmp/pane-remove-freeze/evidence/`）：

- `user-1408-2panes.png`：2 路，右 `00:03`、图标 Ⅱ，左 `00:00` —— HUD 有真实时间，5 Hz 链路活着。
- `user-1411-1pane.png`：卸载后剩 1 路，停在 `00:10`（播到结尾）—— 「播到结尾」是时间证据：卸载之后那一路仍在继续跑。

**覆盖缺口（如实记）**：用户这两张只覆盖「2 路卸载后仍在跑」，没有 4 路、也没有「卸载后重新打开视频」的对照。我不把它们写成 AC1–AC4 全部通过。

### 2.5 自审（T2/T3 七条；T1 只做 1/4/5）

> 级别：T2　跳过：无（I0 调研、规划批准、审核都做了）

1. 变异：三条 red→green 见 2.2，修复前的失败输出是真跑出来的，不是贴上去的。
2. 接线：删掉 `internal/ui/playback.go:116` 的比较 → `TestHandoffClosureSkipsRemovedPane` 红；把 `internal/ui/app.go` 里提前的 `publishPanes()` 挪回函数末尾 → `TestRemovePaneUnpublishesBeforeClose` 红；删掉 `closedLocked()` 的任一调用点 → `TestEngineMethodsAfterCloseReturn` 在对应方法上超时。
3. 用例名 vs 断言：三个名字直说断言对象（after close / unpublishes before close / skips removed pane），断言里没有夹带别的行为。
4. 注释 vs 事实：新注释只说「Close 之后调用必须安全」与「帧代号防读已释放缓冲」，都紧贴对应的守卫；`grep -n closedLocked` 得到 11 个调用点，与注释里「每个入口」的说法一致。
5. 静默路径：修复后卸载一路，用户看到的是剩余画格继续播、状态栏路数减一；被卸载那一路直接消失，无弹窗、无残留帧。引擎已销毁仍被调用时返回零值（HUD 走 0，不崩）。
6. 最薄弱的一处：`frameEpoch` 只能识别「画格内容变了」，识别不了「绕过 `Clear`/`SetFile` 直接改 `p.frame`」——目前没有第三条这样的路径，但将来新增的话必须同步自增。
7. 边界：未动 `player.go` 接口签名；未命中 `references/modules.md` 的重构触发条件；`engine_mpv.go` 由 331 行增至 366 行属正常增长；未越界改别的包；临时文件全在 `.dsh-tmp/pane-remove-freeze/`。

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

## §3 审查意见

<!-- owner 写标题：`## §3 审查意见（审核者 <标识>）`（T1 写 `## 审查（审核者 <标识>）`）——
     合并提交的 `Review:` 从这里抄，是审核者的会话 id，不是审核提交号。
     审核者写下面各轮，逐条编号，四要素：位置 / repro / 期望 / 实际（+影响）。 -->

### 3.1 第 1 轮

```
F1(P0) <file:line> | repro: <命令/测试> | 期望: <…> | 实际: <…> | 影响: <用户会怎样>
```

没有 finding 就写「无」。判定：<可合并 / 需修>（不要预填一个结论；预填的 finding 和结论会被当成真的读）

---

## §4 修复记录

<!-- owner 写。对每条 finding 的回应。 -->

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|

---

## §5 收尾

<!-- parent 写。 -->

- 闸口记录：<G1 通过 … G3 第 n 轮可合并>
- 裁定：<偏离申报 / 越界 / 无>
- 合并：`<commit>`，`Review: <审核者标识，从 §3 标题抄：优先会话 id，否则 名字@时间>`
- 合并后门禁：<绿 / 红 + 处置>
- 清理：<worktree / 分支 已删，附 list 输出>
- 遗留：<进队列的编号 + 去向>

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：<G2 第 3 步 / G3 待复审>
已批：<设计锁 hash 与批准时间>
未做：<下一步动作，一条命令>
勿动：<本任务禁区>
文档：.docs/tasks/pane-remove-freeze.md §0–§5
```
