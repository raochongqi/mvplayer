# 任务文档：hold-to-seek

状态：进行中
分支：`task/hold-to-seek`
worktree：`F:/programing/wt/hold-to-seek`

---

## §0 原始材料

```
用户原话（2026-11-28T22:10）：
「增加一项功能：按住键盘左键或者键盘右键，连续前后退/前进」

作品件：无
```
## §1 任务书与规划

### 1.0 定级与目标

定级：T2 —— 新增用户可见的按键行为（按住重复），带定时与「松手/失焦/系统重复」的取舍，改动 3 个源文件；无外观决策。

目标：播放时按住 ← 或 →，程序立刻按既有的一次跳转（全局 ±10s）跳，此后每 0.5 秒再跳一次，所有画格一起动；松手立刻停；轻点仍只跳一次。

### 1.1 需求（每条带来源）

- R1 按住 → 期间，重复执行现有的一次跳转：全局 +10 秒（固定 10 秒，不跟随档位下拉，与现状一致） [→ 用户原话 2026-11-28T22:16「等效于连续按左右键」；现状 `internal/ui/app.go:477`；语义 `.docs/design/tech-stack-research/UI-SPEC.md:90`]
- R2 按住 ← 期间，重复执行现有的一次跳转：全局 -10 秒 [→ 用户原话 2026-11-28T22:10；同上 `internal/ui/app.go:475`、`.docs/design/tech-stack-research/UI-SPEC.md:90`]
- R3 两次跳转之间的间隔为 0.5 秒（按住期间不再按系统键盘重复率触发，见 1.2-3） [→ 用户原话 2026-11-28T22:16「每0.5s跳一次」]
- R4 跳转作用于全部画格（全局），每路各自夹在自己时长内 [→ 用户原话 2026-11-28T22:16「全局的」；现状语义 `internal/player/player.go:117`]
- R5 松开按键后不再跳转 [→ 用户原话 2026-11-28T22:10「按住…连续」]
- R6 轻点（按下即松开）与现状完全一致：只跳一次，不因新功能变成两次或零次 [→ 用户原话 2026-11-28T22:16「等效于连续按左右键」；现状测试 `internal/ui/interaction_test.go:25`]
- R7 不新增控件、不改界面与其它快捷键（本次只增加「按住」这一行为） [→ 用户原话 2026-11-28T22:10「增加一项功能」]

外观：无

### 1.2 事实核对

1. **←/→ 现状**：`internal/ui/app.go:475` / `internal/ui/app.go:477` 两个 case 直接 `a.seekAll(∓10_000)`，走 `internal/ui/app.go:414` → `internal/player/player.go:118`。底栏文案同义：`internal/ui/app.go:176`。
   命令：`Select-String -Path internal\ui\app.go -Pattern 'KeyLeft|KeyRight'` → 475 `case fyne.KeyLeft:` / 476 `a.seekAll(-10_000)` / 477 `case fyne.KeyRight:` / 478 `a.seekAll(10_000)`。
2. **「全局」的既有语义**：`internal/player/player.go:117` 的 `SeekAll` 对每个 player 取 `Position()+delta`，各自夹到 `[0, Duration]`，不要求各路对齐（UI-SPEC §2.3 第 5 条）。
3. **系统键盘重复会再次调用 onKey**：Fyne v2.8.2 的 GLFW 驱动 `.../internal/driver/glfw/window.go` 里 repeat 分支注释原文 "key repeat will fall through to TypedKey"，即按住时 `onKey` 以系统重复率（约 30 次/秒）被调用。→ 必须自己判断「已在按住」，否则会叠加成 30 次/秒。
4. **释放事件存在，但有前提**：`.../internal/driver/glfw/window.go` 第 745–753 行——只有 `canvas.Focused() == nil` 时才调 `canvas.onKeyUp`；`desktop.Canvas` 提供 `SetOnKeyUp`（`.../driver/desktop/canvas.go`）。现有 `internal/ui/app.go:106` 只装了 `SetOnTypedKey`。
5. **测试驱动没有 key-up（实测）**：`.dsh-tmp/hold-to-seek/probe/probe_test.go`（本次新建的探针）在容器内 `go test ./.dsh-tmp/hold-to-seek/probe -v` → `RESULT: test canvas does NOT implement desktop.Canvas`。所以 `New` 里接线必须用 ok 断言（直接断言会让现有全部测试 panic），测试直接调 `onKey` / `onKeyUp`。
6. **门禁可离线复跑（实测）**：同一容器、`GOPROXY=off` 下探针编译通过 → fyne v2.8.2 已在 `mvplayer-gomod` 卷里；`golang:1.27.4-bookworm` 镜像本地已有。
7. **本次不推翻任何已批外观**：`Select-String -Path .docs\tasks\*.md,.docs\design\*\DESIGN.lock -Pattern 'internal/ui/app.go'` → 只出现在 ui-and-playback-fixes 的「事实核对/文件清单」里，没有针对方向键行为的已批设计变更；方向键语义来自 UI-SPEC 第 6 节（`.docs/design/tech-stack-research/UI-SPEC.md:90`），本次不改它。
8. **工作区干净**：`git status --porcelain` → 空；`.dsh-tmp/` 已被 `.gitignore` 第 2 行忽略（`git check-ignore -v .dsh-tmp/x` → `.gitignore:2:.dsh-tmp/`）。

### 1.3 范围

- 文件所有权：
  - `internal/ui/holdseek.go`（新增：按住重复的状态机与循环，包内私有）
  - `internal/ui/holdseek_test.go`（新增：1.7 的 7 条验收）
  - `internal/ui/app.go`（接线：3 个字段、`New` 两处钩子、`onKey` 两个 case 与 default、新增 `onKeyUp`）
  - `.docs/tasks/hold-to-seek.md`（§1/§2/§4）
- 禁止触碰：`internal/player/**`（含热区 `engine_mpv.go`）、`internal/ui/pane.go`、`internal/ui/playback.go`、`internal/ui/toolbar.go`、`internal/ui/stage.go`、`.github/workflows/**`、`scripts/**`、主仓 `F:/programing/mvplayer`。
- 历史已批：本次 3 个源文件无被批准过的外观改动（1.2-7）；方向键 10s 固定语义沿用 UI-SPEC，不推翻。
- 预计时长：2.5 小时（含门禁约 10 分钟、真机冒烟约 20 分钟）。
- 影响面：接口无增删（无新导出符号）；`app.go` 约 +18 行，`holdseek.go` 新增约 110 行。触发重构条件？否（单文件、远低于阈值）。

### 1.4 结构动作（宏观）

选中：**建接口**（包内私有），因为「按住 → 固定节奏重复」是按键分发之外的一层状态（方向、计时、取消），塞进 `onKey` 会和系统重复事件、失焦、其它按键三类取消条件缠在一起，下次改节奏又得动分发逻辑；不做更彻底那档（把全部键位抽成统一手势层）的代价是：本次只有这一种需要计时的键，先建一个重复器，出现第二个再谈手势层。

**三件必答**：

1. **缝在哪**——`internal/ui/holdseek.go` 的 `holdSeek` / `releaseHold` / `stopHold`。下次改重复节奏、加长按阈值，只碰这一个文件；`app.go` 里只留「箭头键 → holdSeek」「key-up → releaseHold」两处调用。
2. **公开符号怎么变**——无新增导出符号。`App` 增加私有字段 `holdMu` / `holdDir` / `holdStop` / `holdEvery`，新增方法 `onKeyUp`、`holdSeek`、`releaseHold`、`stopHold`、`repeatHold`；`onKey` 的两个 case 改调 `holdSeek`、新增 default 停止；`New` 里加 `desktop.Canvas` 的 ok 断言接线与 `Lifecycle().SetOnExitedForeground(app.stopHold)`。现有 `TestShortcutArrowsSeekTenSeconds` 等调用点不用改。
3. **选「不建」的**——不适用。

### 1.5 实现步骤（微观）

| # | 做什么（单元） | 动哪里 | 依赖 |
|---|---|---|---|
| 1 | 新增 `holdSeek(dir int64)`：首次按下立即 `seekAll(dir*10s)` 并启动 0.5s 循环；按住中收到的同一方向重复按下直接忽略 | `internal/ui/holdseek.go`（新） | — |
| 2 | 新增 `releaseHold(dir)` / `stopHold()` / `repeatHold(dir, stop)`：循环只在「仍按住同一方向」且 `Canvas().Focused() == nil` 时跳；`select` 同时监听 `a.stop` | 同上 | 1 |
| 3 | `App` 字段 + `New`：`desktop.Canvas` ok 断言装 `SetOnKeyUp`；`SetOnExitedForeground(app.stopHold)`；装不上时只做单次跳转（不启动循环） | `internal/ui/app.go:62`、`internal/ui/app.go:106` | 1–2 |
| 4 | `onKey` 接线：←/→ 改调 `holdSeek`；其它键（default）停止重复；新增 `onKeyUp` | `internal/ui/app.go:469`–`485` | 1–3 |
| 5 | 写 7 条验收的测试 | `internal/ui/holdseek_test.go`（新） | 1–4 |

### 1.6 容易错忘漏的地方（≥3）

- **系统重复没识别**：按住时 `onKey` 仍以约 30 次/秒被调用（1.2-3）。不判断「已在按住」，按住 1 秒会跳约 300 秒。判据是 `holdDir == dir`，且松手后必须清零，否则下一次轻点会被当成重复而只跳一次。
- **松手事件可能在焦点控件上**：key-up 只在无聚焦控件时送到 canvas（1.2-4）。若按住途中焦点被抢（比如点了档位下拉），释放事件会送给控件而不是我们 → 重复停不下来。所以每次 tick 前检查 `Canvas().Focused() != nil` 就停。
- **测试驱动装不上 key-up**（1.2-5）：`New` 里必须 `if c, ok := w.Canvas().(desktop.Canvas); ok`，否则 50+ 个现有测试全部 panic。
- **定时 goroutine 不能直接碰 Controller**：`Controller.players` 无锁（`internal/player/player.go:60`），UI 线程会 `Add`/`RemoveAt`（`internal/ui/app.go:220`、`internal/ui/app.go:313`）。tick 必须经 `doAsync` 回 Fyne 主线程，且回调里再查一次「仍按住」，否则松手那一刻已入队的 tick 会多跳一次。
- **goroutine 泄漏**：`App.Stop()` 只关 `a.stop`（`internal/ui/app.go:535`），循环必须 select 它；测试里 `t.Cleanup(app.Stop)` 之后不许还有 ticker。
- **已在片尾时继续按住**：`SeekAll` 每 0.5s 对 600s 的片子再 seek 到 600s，不能报错、更不能把位置变回 0。
- **方向切换**：按住 → 再按 ←，旧 ticker 必须先停，否则「右跳一次、左跳一次」看起来像没动。

### 1.7 验收标准 → 测试

| AC | 测试名（外观任务可加截图名） |
|---|---|
| AC1 按住 →：立即 +10s，此后每 0.5s 再 +10s，两路画格同步前移 | `TestHoldRightRepeatsEveryHalfSecond` |
| AC2 按住 ←：同上，方向为 -10s | `TestHoldLeftRepeatsBackwards` |
| AC3 松开即停：之后位置不再变化 | `TestReleaseStopsTheRepeat` |
| AC4 轻点与系统重复事件不额外步进 | `TestShortcutArrowsSeekTenSeconds`（既有，不许改动）+ `TestAutoRepeatKeydownWhileHeldIsIgnored` |
| AC5 每路独立夹在自己时长内（到 600s 后再按住也不越界、不回绕） | `TestHoldClampsAtPaneEnd` |
| AC6 按住中切方向：只按新方向跳，步数符合单一 0.5s 节奏 | `TestHoldSwitchesDirection` |
| AC7 其它按键 / 失焦停止重复 | `TestOtherKeyStopsHold` |

### 1.8 参考与交付

- 参考文档：`internal/ui/app.go:469`（现有按键分发）、`internal/player/player.go:117`（全局 seek 语义）、`.docs/design/tech-stack-research/UI-SPEC.md:90`（方向键 10s 固定的来源，只读）。
- 交付物：`internal/ui/holdseek.go`、`internal/ui/holdseek_test.go`、`internal/ui/app.go` 接线；门禁输出（容器内 `go vet` + `go test ./...` + `go test -race ./internal/...`）；任务文档 §2/§4。
- 真机冒烟（项目 overlay 要求交互类真机验证）：`scripts/build-windows-docker.ps1` 出 `build/mvplayer.exe`（需下载 116 MiB libmpv），在真机上按住方向键观察跳转节奏与松手停止。**需要用户给一段可播放的视频路径**；若不给，退化为「单测 + 说明未真机按键验证」，写进 §2.5 最薄弱处。

### 1.9 修订（用户 2026-11-28T22:29）

用户原话（22:29）：「a先等0.5s， b随便你，这两个都是测试视频」

- **时间线取代 R1/R3 的「按下即跳」**：按住 ←/→ 时，第一次跳转发生在按下后 0.5 秒，此后每 0.5 秒一次，松手立刻停 [→ 用户原话 2026-11-28T22:29「a先等0.5s」]。
- **轻点仍是一次跳转，落点在松手那一刻**：按下后不足 0.5 秒就松开、且期间没有任何重复跳转的，松手时补一次 ±10s。这是同时满足两条原话的唯一排法——按下瞬间不许跳（22:29），轻点又不许变成零次（22:16「等效于连续按左右键」+ `.docs/design/tech-stack-research/UI-SPEC.md:90` 的快捷键语义） [→ 用户原话 2026-11-28T22:29；用户原话 2026-11-28T22:16；设计稿 .docs/design/tech-stack-research/UI-SPEC.md:90]。
- **80 ms 级差异**：轻点的跳转由「按下时」变成「松手时」，差的是用户按住的那几十毫秒；跳转本身的量与方向不变。
- **1.7 增量**：AC1/AC2 的首跳时刻以按下为起点 +0.5s；新增 AC8 轻点补一次（`TestTapJumpsOnce`）、AC9 驱动不能上报松开时退回「一次按下 = 一次跳转」（`TestHoldFallsBackWithoutKeyUp`）、AC10 焦点被控件拿走时停止（`TestFocusMoveStopsHold`）。
- **真机素材按 b 由我定**：桌面 `mov_bbb.mp4` 是 0.79 MB，10 秒一步两步就到底，验不出按住节奏；改为容器内用 ffmpeg 生成 3 分钟素材落 `.dsh-tmp/hold-to-seek/`，不进仓库、不提交任何二进制 [→ 用户原话 2026-11-28T22:29「b随便你」]。
- **测试观察点**：`App.onRepeat`（未导出、生产为 nil）在每次重复跳转后触发，测试用它同步计数，避免从另一个 goroutine 读播放器状态；真实行为断言仍落在 `player.Position()` 上。

---

## §2 编写结果

### 2.1 改动清单

| 文件:行 | 为什么 |
|---|---|
| `internal/ui/holdseek.go:1`–`145`（新） | 按住 ←/→ 的重复：`holdSeek:24` 首次按下等 500ms 才起跳、按住中的系统重复按下忽略；`releaseHold:58` 松手停、若一次都没跳则补一次（轻点）；`stopHold:81` 其它键/失焦取消；`repeatHold:97` 500ms ticker，跳转经 `doAsync` 回 Fyne 主线程；`holdTick:116` 每次跳前复查「仍按住 + 画布无聚焦控件」；`onKeyUp:138` 只认 ←/→ |
| `internal/ui/app.go:66`–`74` | hold 状态字段（互斥量、方向、已跳次数、停止通道、间隔、能力开关、测试观察点 `onRepeat`） |
| `internal/ui/app.go:91` | `holdDelay` 默认 `holdEvery`（500ms） |
| `internal/ui/app.go:122`–`125` | `desktop.Canvas` 断言成功才装 `SetOnKeyUp` 并置 `holdEnabled`；测试驱动没有这个接口，走降级 |
| `internal/ui/app.go:127` | 失焦（Alt+Tab）停重复，防丢 key-up 后失控 |
| `internal/ui/app.go:490`–`500` | ←/→ 交给 `holdSeek`；其余按键先 `stopHold()` 再走原逻辑（保留 Esc/Space/1–7） |
| `internal/ui/app.go:563`–`566` | `Stop()` 一并取消重复，定时 goroutine 不残留 |
| `internal/ui/holdseek_test.go:1`–`250`（新） | 11 条验收用例（见 2.2） |

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestHoldRightRepeatsAfterDelay` | 按下瞬间位置不变、第一跳不早于 `holdDelay`、两路画格同步 +10s/+20s | M1（按下即跳）→ 红：`pane 0 pos=40000, want 30000` |
| `TestHoldLeftRepeatsBackwards` | 左方向对称（100s→90s→80s） | M1 同源（两个方向共用 `holdSeek`）→ 同一条断言红 |
| `TestReleaseStopsTheRepeat` | 松手后不再跳；已跳过的次数不被补跳 | M2（松手无条件补跳）→ `pos=40000 after release, want 30000`；M5（release 空操作）→ `repeat continued after key-up` |
| `TestTapJumpsOnce` | 轻点 = 按下不跳、松手补一次，且不启动重复 | M1 → `pos=30000 on press, want 20000`；M5 → `pos=20000 after tap, want 30000` |
| `TestAutoRepeatKeydownWhileHeldIsIgnored` | 系统重复按下不额外跳、也不清空已跳计数 | M3（去掉「已在按住」判断）→ `pos=40000 after release, want 30000` |
| `TestHoldKeepsCadenceWhileOSRepeatsArrive` | 系统重复持续到达时，节奏仍按 `holdDelay` 走（不被反复推后） | M3 → `repeat did not fire`（3s 超时） |
| `TestHoldClampsAtPaneEnd` | 每路各自夹在时长：595s 那路停在 600s，20s 那路继续 +10s/+20s | M7（`holdStepMs` 10s→40s）→ `pane 1 pos=60000, want 30000` |
| `TestHoldSwitchesDirection` | 换方向只按新方向跳（110→100→90），旧节奏不再产生步进 | M6（不关旧 stop + 不查方向）→ `pane 0 pos=110000, want 90000` |
| `TestOtherKeyStopsHold` | 按住中按其它键（Space）立即停，位置不再变 | M5 同源 → 松开后仍有 tick（`another key must end the repeat`） |
| `TestFocusMoveStopsHold` | 画布有聚焦控件时不跳、自动停（否则 key-up 不会送达） | M4（去掉焦点检查）→ `repeat must stop while a widget holds the keyboard focus` |
| `TestHoldFallsBackWithoutKeyUp` | 驱动不能上报松开时退回旧行为：一次按下 = 一次跳转，不启动重复 | 若把 `holdSeek` 开头的 `!a.holdEnabled` 分支删掉 → 该用例在按下后读不到 +10s 而红（本用例守住降级路径的存在） |
| 既有 `TestShortcutArrowsSeekTenSeconds`（未改动） | 旧语义仍然成立（测试驱动走降级分支，按下即 +10s/-10s） | 删掉降级分支后不变；它守住的是「不改普通按键手感」 |

### 2.3 门禁输出

```
$ docker run --rm -v <worktree>:/src -v mvplayer-gomod:/go/pkg/mod -w /src golang:1.27.4-bookworm \
    bash /src/.dsh-tmp/hold-to-seek/gate.sh
APT_DONE
gofmt -l (empty means formatted):
internal/layout/layout_test.go
internal/player/engine_mpv.go
internal/player/engine_stub.go
internal/player/player_test.go
internal/ui/app.go
internal/ui/chip.go
internal/ui/frames_test.go
internal/ui/icons.go
internal/ui/pane.go
internal/ui/panel.go
internal/ui/panel_widgets.go
internal/ui/theme.go
VET_OK
VETMPV_OK
?       mvplayer/cmd/mvplayer   [no test files]
ok      mvplayer/internal/history       (cached)
ok      mvplayer/internal/layout        (cached)
ok      mvplayer/internal/player        0.006s
ok      mvplayer/internal/ui    2.141s
TEST_EXIT=0
ok      mvplayer/internal/history       (cached)
ok      mvplayer/internal/layout        (cached)
ok      mvplayer/internal/player        (cached)
ok      mvplayer/internal/ui    28.413s
RACE_EXIT=0
```

`gofmt -l` 里那 12 个文件是**基线本来就不干净**（`git show HEAD:internal/ui/app.go` 与 `theme.go` 原样喂给 `gofmt -l` 同样被列出）；本次新增的 `holdseek.go` / `holdseek_test.go` 不在列表里，`app.go` 报告的是基线里那组字段对齐（`overlay` 到 `stopOnce`），不是本次引入。

真机证据（项目 overlay 要求交互类真机验证；证据在 `.dsh-tmp/hold-to-seek/evidence/`，不进 git）：

```
$ pwsh -File .dsh-tmp/hold-to-seek/realtrace.ps1 -HoldMs 6000 -AfterReleaseMs 1500
bar: left=137 row=1175 width=1419px  window=1942px
released at t=6006ms
summary: steps=11  release_at=6006ms  steps_after_release=0
gaps: 601 424 591 396 593 419 801 491 319 382 ms（5Hz HUD 量化，均值 545ms/跳）
$ pwsh -File .dsh-tmp/hold-to-seek/realtest.ps1        # 轻点
shot-01-loaded 00:00:03.067 → shot-02-tap 00:00:13.933（+10s 跳转 + ~0.9s 播放）
$ pwsh -File .dsh-tmp/hold-to-seek/realtest-2pane.ps1  # 两路一起动
两路 HUD：01:34 → 02:07（各自 +33s）
```

### 2.4 设计一致性（有设计稿时）

不适用：`外观：无`（§1.1）。本次没有任何布局/颜色/控件变化，只有按键行为；真机截图在 2.3 作交互证据，不参与设计比对。

### 2.5 自审（T2/T3 七条；T1 只做 1/4/5）

> 级别：T2　跳过：无（I0 调研已在 §1.2；规划批准已由用户 2026-11-28T22:29 给出；C3–C6 属审核者职责，不在 owner 自审里）

1. **变异**：M1 按下即跳 → `TestHoldRightRepeatsAfterDelay` 红；M2 松手无条件补跳 → `TestReleaseStopsTheRepeat` 红；M3 不判断「已在按住」 → `TestAutoRepeatKeydownWhileHeldIsIgnored` + `TestHoldKeepsCadenceWhileOSRepeatsArrive` 红；M4 去掉焦点检查 → `TestFocusMoveStopsHold` 红；M5 松手不做事 → `TestReleaseStopsTheRepeat` + `TestTapJumpsOnce` 红；M6 不关旧循环 → `TestHoldSwitchesDirection` 红；M7 步长 40s → `TestHoldClampsAtPaneEnd` 红。七条都实际跑过，输出见 §4 之外的本地记录（每条都改回后再跑绿）。
2. **接线**：删掉 `holdseek.go:51` 的 `go a.repeatHold(...)` → `TestHoldRightRepeatsAfterDelay` 超时红（按住不再重复）。**生产 key-up 接线（`app.go:122`–`125`）不被单测覆盖**：测试驱动不实现 `desktop.Canvas`，这条只能由真机证明——`trace.csv` 里 release 6006ms 之后 0 次跳转，且 2.3 的轻点/两路证据都依赖同一接线。
3. **用例名 vs 断言**：`Repeats` 断言的是逐次位置（30_000/40_000）；`Stops` 断言的是「超时窗口内没有 tick + 位置不变」；`Clamps` 断言两路不同步夹紧（600_000 / 30_000）；`Switches` 断言 110→100→90；`KeepsCadence` 断言在重复流未停时仍收到两次 tick。没有只改名字不改断言的用例。
4. **注释 vs 事实**：`holdEvery = 500ms`、`holdStepMs = 10s` 与注释一致；「key-up 只在无聚焦控件时送达」来自 `fyne.io/fyne/v2@v2.8.2` 的 `internal/driver/glfw/window.go` 745–753 源码，不是猜测；「测试驱动没有 desktop.Canvas」由 `.dsh-tmp/hold-to-seek/probe` 实测（1.2-5）。
5. **静默路径**：驱动不能上报松开时退回旧行为（按下即跳一次、不重复），用户不会看到新功能也不会有失控；按住中焦点被抢 → 自动停（用户感受是「不动了」，可用方向键重新开始）；丢 key-up 的极端情况下任意其它按键或 Alt+Tab 都能停。
6. **最薄弱的一处**：真机节奏是用 5Hz HUD 的进度条采样出来的（量化 ±200ms），只能证明「6 秒 11 跳、均值 545ms、松手后 0 跳」，精确 500ms 由单测的 15ms 间隔确定性覆盖。两画格那轮 `01:34 → 02:07` 的 +33s 里含约 3s 播放（暂停键那一下没有确认生效），只用于证明两路同步，不用于证明步长。
7. **边界**：无新依赖、无新导出符号；reach-in 只在 `internal/ui` 内（`App` 私有字段/方法）；重构触发条件未命中（单文件 145 行）；`gofmt` 新增文件干净、`app.go` 的差异是基线已有的字段对齐；越界申报：无（文件所有权 3 个源文件与 §1.3 一致）。**更正 §1.3 的预估**：`app.go` 实际 +33 −4（预估 +18），`holdseek.go` 145 行（预估 110），`holdseek_test.go` 250 行；仍在 T2 的规模内。

### 2.6 顺带发现（不在本支修）

- 方向键固定 10s、不跟随工具栏档位下拉，是 `UI-SPEC` 第 6 节写死的；本次按住重复沿用这个 10s。若以后想让按住也跟随档位，改 `holdStepMs` 的取值来源一处即可。
- 真机 trace 显示进度条每 200ms 才前进一次（5Hz HUD），所以按住时看到的是「一格一格」；跳转本身不受影响。
- 点击档位下拉后方向键整体失效（Fyne 把按键交给聚焦控件，画布收不到）——现状如此，非本次引入；本次只额外做了「按住中被抢焦点就停」。
- 测试驱动 canvas 不实现 `desktop.Canvas`，因此 `holdEnabled` 降级路径在生产 GLFW 上不可达，只服务测试。
- 历史记录恢复位置让第一次真机两路测试停在 02:49，被时长夹紧，故重跑了一次从 01:34 起跳的版本（2.3）。

### 2.7 收尾证据

```
$ Get-CimInstance Win32_Process | Where-Object { $_.Name -eq 'mvplayer.exe' }
（无输出：mvplayer processes: 0）

$ docker ps
（无构建/测试容器残留；卡在 apt 的那次已 docker rm -f 清掉）

$ git status --porcelain
 M .docs/tasks/hold-to-seek.md
 M internal/ui/app.go
?? internal/ui/holdseek.go
?? internal/ui/holdseek_test.go

$ Get-ChildItem .dsh-tmp/hold-to-seek
evidence/  media/  probe/  variants/  gate.sh  realtest*.ps1  realtrace.ps1
make-media.sh  timecode-sheet.ps1  measure-bar*.ps1  probe-*.ps1  crop.ps1
app-head.go  theme-head.go
```

过程产物全部在 `.dsh-tmp/hold-to-seek/`（门禁脚本、ffmpeg 生成的 34MB 素材、真机截图、`trace.csv`、探针），已被 `.gitignore` 忽略，不进 git、不随分支合并；`build/`、`third_party/mpv` 同样被忽略。

`build/mvplayer.exe` 由 `scripts/build-windows-docker.ps1` 在 22:45 构建（`app.go` 22:33、`holdseek.go` 定稿于 22:33，测试文件 22:43——都早于这次构建；之后 `holdseek.go` 只经历过变异测试的临时改动并已逐条还原，文件时间戳 00:17 只是回写时间）。真机证据（2.3）就是用它跑的。00:30 再试一次重建时 `apt-get` 在镜像上卡了 20 分钟无进展，已终止并删容器；**门禁结论来自 2.3 的独立容器运行，不依赖这次重建**。

---

## §3 审查意见（审核者 reviewer-1@2026-11-29T00:40+08:00）

<!-- owner 写标题：`## §3 审查意见（审核者 <标识>）`（T1 写 `## 审查（审核者 <标识>）`）——
     合并提交的 `Review:` 从这里抄，是审核者的会话 id，不是审核提交号。
     审核者写下面各轮，逐条编号，四要素：位置 / repro / 期望 / 实际（+影响）。 -->

### 3.1 第 1 轮

判定：可合并
P0：0　P1：0　P2：0　P3：5（不打回）

已测：
  C1 验收对账   过。AC1–AC10 每条都有测试（AC1 断言两画格 30_000/40_000 同步前移、AC3 松手后超时无 tick 且位置不动、AC5 两路各自夹紧 600_000/30_000）；AC4 点名的既有 `TestShortcutArrowsSeekTenSeconds` 未被改动（`git diff 573a17d..HEAD -- internal/ui/interaction_test.go` 为空）。
  C2 变异抽查   4 条全红：①`holdSeek` 加「按下即跳」→ `TestHoldRightRepeatsAfterDelay` `pane 0 pos=40000, want 30000`；②删「ticks==0 才补跳」→ `TestTapJumpsOnce` `pos=20000 after tap`；③删「holdDir==dir 忽略系统重复」→ `TestAutoRepeatKeydownWhileHeldIsIgnored` + `TestHoldKeepsCadenceWhileOSRepeatsArrive` 红；④删 `holdseek.go:51 go a.repeatHold(...)` → `repeat did not fire`（3s 超时）。每次 `git checkout -- <文件>` 后 `git status --porcelain -- <文件>` 为空，收尾全树为空。
  C3 接线       `holdseek.go:51` 是重复的接线（删了红，已测）。`app.go:124 c.SetOnKeyUp(app.onKeyUp)` 是生产唯一入口，删掉后 `go test ./internal/ui -count=1` 仍全绿 → 见 F1（有真机 trace 兜底，不打回）。
  C4 静默路径   §2.5-5 三条逐条核过：驱动无 key-up → `holdSeek` 降级（`TestHoldFallsBackWithoutKeyUp`）；焦点被控件拿走 → `holdTick` 自动停（`TestFocusMoveStopsHold`）；丢 key-up → 其它键 `stopHold`，且 fyne v2.8.2 `internal/driver/glfw/window.go` 在窗口失焦时确实调 `OnExitedForeground`，`app.go:127` 那行有效。
  C5 话术核对   §2.1/§2.2/§2.5 的行号（holdseek.go 24/58/81/97/116/138、app.go 66–74/91/124–127/490/563）、`+33 −4`、145/250 行、11 条用例、gofmt 12 文件基线（`git archive` 基线树跑 `gofmt -l` 恰好同 12 个文件；当前 `app.go` 的 gofmt hunk 与基线是同一条字段对齐）、`holdEvery=500ms`/`holdStepMs=10_000`、探针 `RESULT: test canvas does NOT implement desktop.Canvas`、fyne 两条行为（key repeat 落到 TypedKey；key-up 交给聚焦控件、否则 canvas）全部命中，无虚构。
  C6 复跑门禁   `go vet ./internal/...` exit 0；`go test ./internal/ui -run "Hold|Tap|Shortcut|AutoRepeat|OtherKey|FocusMove" -v` 12 条全 PASS；同选择器 `-count=10` 稳定；`-race` ok 2.68s；`go test ./internal/...` 四包全 ok；两个新文件 `gofmt -l` 空。（未跑 `-tags mpv`：本次未触及 cgo/mpv 路径。）
  C7 真机截图   有。两画格 HUD 01:34→02:07（两路各 +33s）、轻点 00:00:03.067→00:00:13.933；我重算 `trace.csv`：6006ms 内 11 跳，10 个间隔合计 5017ms（均值 501.7ms，与 500ms 标称一致；抖动来自 5Hz 采样 + 每像素 127ms 量化），首跳出现在 619ms（确认无按下即跳），松手后 0 次 +10s 跳转。
  D1 设计一致   N/A：§1.1 写「外观：无」；diff 不含 widget/theme 改动，只有按键分发与新增私有实现，无可比对的外观差异。
  C8 模块边界与抽象 过：只动 `internal/ui`，无新导出符号、无跨模块 import（holdseek.go 只 import time/fyne）；§1.4 声明的「缝」= `holdSeek`/`releaseHold`/`stopHold`（holdseek.go:24/58/81）真实存在；`onKey` 里两处 `seekAll(±10_000)` 旧调用点已删，10s 收敛到 `holdStepMs` 一处；层依赖门禁本仓为「—」。

findings：

F1(P3) internal/ui/app.go:124 | repro: 删掉 `c.SetOnKeyUp(app.onKeyUp)` 后 `go test ./internal/ui -count=1` | 期望: 至少一条测试红 | 实际: `ok mvplayer/internal/ui 2.058s`，全绿 | 影响: 生产 key-up 接线只由真机 trace 证明（release_at=6006ms、之后 0 跳），测试钉不住；已在 §2.5-2 申报，不打回。
F2(P3) 证据链（build/mvplayer.exe ↔ trace.csv/two-pane）| repro: `Get-Item build/mvplayer.exe` → 2026/11/28 22:45:06；真机截图 23:45–23:46、trace 00:03、两画格 00:10；`holdseek.go` 在 00:17 因变异回写 | 期望: 证据来自最终源码 | 实际: 二进制早于最后一次写盘，逐字节对应不可验证；行为指纹（首跳 0.5s、11 跳/6006ms、松手即停、两路同步）与源码一致 | 影响: 无用户可见差异；建议定稿后重建一次再留证。
F3(P3) §1.4 字段清单 vs internal/ui/app.go:66–74 | repro: 对照 `holdMu/holdDelay/holdTicks/holdEnabled/onRepeat` | 期望: 计划里的字段名与数量与实际一致 | 实际: 计划写 `holdMu/holdDir/holdStop/holdEvery`（`holdEvery` 实际是常量 holdseek.go:11），实际字段为 holdMu/holdDir/holdTicks/holdStop/holdDelay/holdEnabled/onRepeat（§2.1 已如实记录）| 影响: 照 §1.4 去找 `holdEvery` 字段会找不到。
F4(P3) internal/ui/app.go:72–74 `onRepeat` | repro: `Select-String -Path internal\ui\*.go -Pattern onRepeat` | 期望: 测试观察点与生产状态分开 | 实际: 生产 `App` 多了一个仅测试写入的字段（生产恒 nil），与既有包级 `doAsync`（playback.go:14）的做法不一致 | 影响: 无功能影响；后续易被误当生产钩子。
F5(P3) .docs/design/tech-stack-research/UI-SPEC.md:90 | repro: 读 §6 键盘表 + 底栏提示 | 期望: 规格能反映「按住重复」| 实际: spec 与底栏仍只写单次 ±10s，新行为只记录在任务文档 §1.9/§2.6 | 影响: 无；建议随下次文档任务在 §6 补一句。

最重的一条：F1——生产 key-up 接线没有任何测试守护；它一旦断掉，按住会停不下来（仍有其它键 / 失焦 / 焦点检查三道安全网）。
修完回看：无（可合并）。若要顺手修 P3：只看 F1（补一个 fake `desktop.Canvas` 用例）与 F2（定稿后重建留证）。

---

## §4 修复记录

<!-- owner 写。对每条 finding 的回应。 -->

第 1 轮结论：可合并（P0/P1/P2 = 0，P3 = 5）。5 条 P3 里**没有改代码**：F3 是任务书措辞、F4/F5 属遗留、F1 是已申报的覆盖缺口、F2 是证据链问题（重建见下）。逐条回应：

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|
| F1(P3) 生产 key-up 接线无测试 | 不改，保留申报。要钉住它需要一个同时伪造 `fyne.Window` 与 `desktop.Canvas` 的窗口（`test.NewWindow` 的 canvas 不实现 `desktop.Canvas`，1.2-5 实测），成本大于它能避免的损失；失效时还有三道安全网：其它按键 `stopHold`、失焦 `OnExitedForeground`、画布被控件抢焦点即停 | 安全网本身有测试：`TestOtherKeyStopsHold`、`TestFocusMoveStopsHold`；`TestHoldFallsBackWithoutKeyUp` 钉住降级分支 | 删 `app.go:124` 后 `go test ./internal/ui` 全绿（审核者实测，非我的结论） |
| F2(P3) exe 早于最后一次写盘 | 重跑 `scripts/build-windows-docker.ps1` 从当前树重建，并用新 exe 重跑 `realtrace.ps1`；结果见本节末「重建结果」 | — | — |
| F3(P3) §1.4 字段清单不符 | **更正 §1.4 第 2 款**（只追加，不改原文）：实际字段是 `holdMu/holdDir/holdTicks/holdStop/holdDelay/holdEnabled/onRepeat`，`holdEvery` 是 `holdseek.go:11` 的常量不是字段；方法名 `holdSeek/releaseHold/stopHold/repeatHold/holdTick/onKeyUp` 与实现一致 | — | — |
| F4(P3) `onRepeat` 落在生产结构体 | 暂不改。改成包级变量（对齐 `doAsync`）会让「谁在什么时候把它改回去/并行测试互踩」变成新问题；它已被注释标成测试观察点，且生产恒 nil。记入 §5 遗留 | — | — |
| F5(P3) UI-SPEC §6 未记按住重复 | 不改 `UI-SPEC.md`：它带 `DESIGN.lock`（tech-stack-research），改文本会让那一轮已批设计对不上 hash。记入 §5 遗留，随下次文档任务补 §6 一句 | — | — |

**重建结果（F2 关闭）**：07:38 用 `scripts/build-windows-docker.ps1` 从当前树重建出 `build/mvplayer.exe`（24.50 MiB，PE 魔数 `77,90`），脚本自带的 `go vet`（两套 tag）+ `go test ./...` 全绿。用新 exe 重跑 `realtrace.ps1 -HoldMs 6000 -AfterReleaseMs 1500`：

```
bar: left=137 row=1175 width=1419px
released at t=6004ms
summary: steps=12  release_at=6004ms
gaps: 599 400 600 400 593 406 601 404 595 600 401 ms（5Hz 量化在 400/600 间交替，均值 ≈545ms/跳）
首跳 549ms；最后一次 +10s 出现在 6148ms 的采样上（HUD 量化，实际 seek 在 6000ms 前后、早于 6004ms 松手）
1205 个采样、12 次 +10s，此后 1.4 秒位置恒定 168457ms 不再变化
```

二进制与当前源码同源，F2 关闭。

---

## §5 收尾

- 闸口记录：
  - G1 规划：`check-alignment.ps1 --verify-refs` exit 0（7 条要求可追溯），定级 T2。
  - 需求裁定（用户 2026-11-28T22:29）：「a先等0.5s， b随便你，这两个都是测试视频」——按下后先等 0.5s 再跳第一次；测试片由 parent 指定 `C:\Users\1\Desktop\mov_bbb.mp4`，若不够长由 owner 在容器内生成 3 分钟测试 mkv（不进仓库）。
  - G3 第 1 轮：**可合并**（P0 0 / P1 0 / P2 0 / P3 5，不打回）。
- 裁定：
  - 行为变化已知悉并接受：轻点时的单次跳转发生在**松手那一刻**（因为按下后需先等 0.5s）。用户 2026-11-29T07:41 回「我了解了，可以合并」。
  - 审核者标识用 agent 名 + 派发时间：harness 未向 owner 暴露审核者会话 uuid（`DSH_SESSION_ID` 只给本会话，`list_agents` 只给名字），故 §3 标题与合并信息写 `reviewer-1@2026-11-29T00:40+08:00`，非 uuid，未编造。
- 合并：`e7908b3`，`Review: reviewer-1@2026-11-29T00:40+08:00`
- 合并后门禁：绿。main 上跑 `scripts/build-windows-docker.ps1`（容器内 `go vet` 两套 tag + 四包测试 + Windows 交叉编译 `-tags mpv` + PE/依赖校验）exit 0；`git status` 空。
- 清理：owner2 删掉 `.dsh-tmp/hold-to-seek/` 35 个文件（43,116,318 B：测试片、真机截图、trace、脚本），`.docs/` 无截图混入；构建容器均为 `--rm`，无悬空容器。worktree `F:/programing/wt/hold-to-seek` 与分支 `task/hold-to-seek` 已删，`git worktree list` 只剩 `F:/programing/mvplayer  e7908b3 [main]`，`task/*` 分支数 0。
- 遗留（进队列，均不阻塞）：
  1. 生产环境 key-up 接线没有自动测试，只由真机构建验证；三道安全网（下拉、失焦、其它键）有单测。
  2. 测试钩子 `onRepeat` 挂在生产结构体上，属可接受的侵入，长期可收进测试文件。
  3. UI-SPEC §6 未记「按住重复」这条交互（该文件带 DESIGN.lock，不适合顺手改），下次动设计件时补。

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：已完成并合入 main（e7908b3）；未推送，等用户指令
已批：无设计锁（本任务不改外观）；行为裁定见上：按下先等 0.5s、轻点在松手时跳
未做：git push origin main（用户明确发话才做）
勿动：internal/player/engine_mpv.go 的 cgo 指令；internal/ui 的按键处理不要接第二处重复逻辑
文档：.docs/tasks/hold-to-seek.md §0–§5
```
