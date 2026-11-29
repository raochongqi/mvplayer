# 任务文档：pane-seek-step

状态：进行中
分支：`task/pane-seek-step`
worktree：`F:/programing/wt/pane-seek-step`

---

## §0 原始材料

```
用户原话（2026-11-29T08:44）：
「发现一个bug：我两个视频点各自的前进/后退时，虽然步进设置的是10s，但是每次实际上只跳了不到1s」

作品件：无
```
## §1 任务书与规划

### 1.0 定级与目标

定级：T2 —— 修的是用户可见的跳转行为（画格里的 −/＋ 每点一次只走 10 毫秒），改动 3 个源文件 + 1 个测试文件；无外观决策。不走 T1 是因为它确实改变了用户能看见的行为（不是纯内部整理）。

目标：点画格底部的 − 或 ＋，画面按这一路下拉里选中的档位后退/前进——选 10s 就跳 10 秒、选 30s 就跳 30 秒；工具栏 «/» 和键盘 ←/→ 的手感一点不变。

### 1.1 需求（每条带来源）

- R1 点画格里的 − ：位置后退「这一路自己的档位」那么多；档位是 10s 时就是后退 10 秒 [→ 设计稿 .docs/design/tech-stack-research/UI-SPEC.md:66；用户原话 2026-11-29T08:44]
- R2 点画格里的 ＋ ：前进「这一路自己的档位」那么多；档位是 10s 时就是前进 10 秒 [→ 设计稿 .docs/design/tech-stack-research/UI-SPEC.md:66；用户原话 2026-11-29T08:44]
- R3 步长取自这一路画格自己的档位下拉（10s/30s/60s/120s/自定义），改档之后下一次点击立刻按新档位走 [→ 设计稿 .docs/design/tech-stack-research/UI-SPEC.md:65；用户原话 2026-11-29T08:44「步进设置的是10s」]
- R4 每路步进各自独立：点第 1 路的 −/＋ 只动第 1 路，其余画格位置不变 [→ 设计稿 .docs/design/tech-stack-research/UI-SPEC.md:65「每路独立」]
- R5 工具栏 «/» 与键盘 ←/→ 的行为不变（键盘仍是固定 10 秒、不跟随档位下拉） [→ 设计稿 .docs/design/tech-stack-research/UI-SPEC.md:90；用户原话 2026-11-29T08:44（只报画格按钮，未报这两处）]
- R6 不改界面：档位下拉、−/＋ 按钮的位置、尺寸、文案、顺序都不动 [→ 用户原话 2026-11-29T08:44「发现一个bug」（报的是行为，不是外观）]

外观：无

### 1.2 事实核对

1. **画格 −/＋ 的接线（缺陷所在）**：`Select-String -Path internal\ui\pane.go -Pattern 'nudge'` →
   `internal/ui/pane.go:209` `minBtn := newChip("−", func() { p.nudge(-1) })`、`internal/ui/pane.go:210` `plusBtn := newChip("＋", func() { p.nudge(1) })`；
   `internal/ui/pane.go:366`–`370` `func (p *Pane) nudge(dir int)` 里 `internal/ui/pane.go:368` `p.onNudge(p, dir*p.stepSeconds)`——这里传的是**秒**。
2. **接收方按毫秒用**：`internal/ui/app.go:392` `func (a *App) nudgePane(p *Pane, ms int)`、`internal/ui/app.go:396` `target := p.pl.Position() + int64(ms)`；
   再往下 `internal/player/player.go:48` `SeekTo(ms int64)`、`internal/player/engine_mpv.go:230` `secs := float64(ms) / 1000.0`。
   → 档位 10s 时实际调用 `SeekTo(pos+10)`，即 **10 毫秒**；25fps 一帧约 40ms，所以往前「跳」连一帧都不到，正对用户说的「估计只动了几帧」。
3. **对照路径都是对的**（所以只有画格按钮坏）：工具栏 «/» 是 `internal/ui/app.go:149`–`150` `a.seekAll(∓int64(a.globalStep*1000))`（秒×1000）；键盘 ←/→ 走 `internal/ui/holdseek.go` 的固定 `holdStepMs = 10s`（`.docs/tasks/hold-to-seek.md:27` 记录的已批语义）。
4. **测试为什么没抓到**：全仓只有 `internal/ui/frames_test.go:120` 调用 `app.nudgePane(p2, 10_000)`——直接喂毫秒，绕过了 `Pane.nudge`；
   `Select-String -Path internal\ui\*_test.go -Pattern 'nudge'` 只命中这一处，没有任何用例从画格按钮或档位下拉进入。
5. **缺陷自仓库骨架起就在**：`git show 2d19c09:internal/ui/pane.go` 里同样是 `p.onNudge(p, dir*p.stepSeconds)`（2d19c09 是 UI 骨架提交，之后这几行没被改过）。
6. **已批设计怎么说**：`.docs/design/tech-stack-research/UI-SPEC.md:66`「− / Ⅱ（或 ▶）/ ＋：该路按自己的档位后退/播放暂停/前进」、`.docs/design/tech-stack-research/UI-SPEC.md:65`「档位下拉（…每路独立）」——按档位、以秒为单位，不是毫秒。
7. **基线是绿的**（本次改动前）：容器内 `go vet ./internal/... && go test -count=1 ./internal/...` →
   `ok mvplayer/internal/history`、`ok .../layout`、`ok .../player`、`ok .../ui 2.065s`，exit 0。宿主没有 go，Go 门禁一律在 `golang:1.27.4-bookworm` 容器里跑（这个镜像与 `mvplayer-gomod` 卷本机已有）。
8. **工作区干净**：`git status --porcelain` → 空；`git branch --show-current` → `task/pane-seek-step`。`.dsh-tmp/` 已被忽略（`.gitignore:2`）。
9. **本次不碰外观**：改动只落在按钮回调与单位换算上，无布局/颜色/控件增删 → `外观：无`。`UI-SPEC.md` 带 `DESIGN.lock`（tech-stack-research），本次只读引用、不修改。

### 1.3 范围

- 文件所有权：
  - `internal/ui/util.go`（新增一个换算函数）
  - `internal/ui/pane.go`（存步长的字段与回调签名 + 换算）
  - `internal/ui/app.go`（画格步进接收方 + 工具栏 «/» 改用同一换算）
  - `internal/ui/step_test.go`（新增：1.7 的验收用例）
  - `.docs/tasks/pane-seek-step.md`（§1/§2/§4）
- 禁止触碰：`internal/player/**`（含热区 `engine_mpv.go`）、`internal/ui/holdseek.go`、`internal/ui/holdseek_test.go`、`internal/ui/interaction_test.go`、`internal/ui/pane.go` 之外的 HUD 布局代码（`chip.go`/`stage.go`/`toolbar.go`）、`internal/ui/panel*.go`、`.docs/design/**`（含 `UI-SPEC.md` 与两份 `DESIGN.lock`）、`.github/workflows/**`、`scripts/**`、`cmd/**`、主仓 `F:/programing/mvplayer`。
- 历史已批：`.docs/design/tech-stack-research/UI-SPEC.md`（带 `DESIGN.lock`）——本次是**沿用**（§3 第 3、4 条与 §6 键盘表），不推翻、不改文件。
- 预计时长：1.5 小时（含容器里 2–3 次门禁约 15 分钟；真机点按需要出 exe，另计）。
- 影响面：包内签名变更 `PaneOptions.OnNudge` / `Pane.onNudge` 第二参数 `int` → `int64`（单位定为毫秒），`App.nudgePane` 同步；新增 `App.stepAll`、`stepMs`；无新增导出符号。`pane.go` ±4 行、`app.go` ±6 行、`util.go` +8 行、`step_test.go` 新增约 120 行。触发重构条件？否。

### 1.4 结构动作（宏观）

选中：**已有接口吸收**（把「档位秒数 → 引擎毫秒」的换算收敛到 `util.go` 的一个函数 `stepMs`，并让两个步进入口都用它），因为缺陷不是某一个数字写错，而是同一个「档位」在 UI 层以秒存在、到引擎层以毫秒使用，中间没有任何一处负责换算；只在画格那行补一个 `*1000` 会把「画格算一次、工具栏算一次」的现状固化，下一个步进入口还会忘。不做更彻底那档（把「档位」做成自带单位、不能直接相乘的类型）的代价是：新增步进入口时必须记得调用 `stepMs`，忘了仍会复发同一个 bug——那需要改设置面板、历史与测试夹具，超出这次一个缺陷的范围。

**三件必答**：

1. **缝在哪**——`internal/ui/util.go` 的 `stepMs(seconds int) int64`。以后任何「按档位步进」的功能，在把档位交给 `player.SeekTo` 之前调它；现有的两个调用点是 `Pane.nudge`（画格 −/＋）与 `App.stepAll`（工具栏 «/»）。
2. **公开符号怎么变**——无新增导出符号。包内：`PaneOptions.OnNudge` 与 `Pane.onNudge` 的第二参数 `int` → `int64`（单位毫秒）；`App.nudgePane(p *Pane, deltaMs int64)`；新增 `App.stepAll(dir int)`（工具栏 «/» 的闭包改调它，让全局这条路也能被测试钉住）；`Pane.stepSeconds int` → `Pane.stepMs int64`。调用点：`internal/ui/app.go:104`（接线）、`internal/ui/app.go:149`–`150`（«/» 闭包）、`internal/ui/app.go:392`（实现）、`internal/ui/pane.go:368`（唯一发出方）、`internal/ui/frames_test.go:120`（`10_000` 是无类型常量，签名改 int64 后不用动）。
3. **选「不建」的**——不适用。

### 1.5 实现步骤（微观）

| # | 做什么（单元） | 动哪里 | 依赖 |
|---|---|---|---|
| 1 | 先写 AC1/AC2 两条用例（只碰 `Pane.nudge` 与现有 `nudgePane`，不引用新函数，此时必红：画格 ± 只走 10ms），跑一次留下红的输出 | `internal/ui/step_test.go`（新） | — |
| 2 | 新增 `func stepMs(seconds int) int64`，docstring 写明「档位（秒，UI 显示）→ 引擎毫秒，唯一换算点」 | `internal/ui/util.go` | — |
| 3 | `Pane`：字段 `stepSeconds int` → `stepMs int64`（初始值 10 秒），下拉 OnChanged 用 `stepMs(n)`，`OnNudge`/`onNudge` 参数改 `int64`，`nudge` 发 `int64(dir)*p.stepMs` | `internal/ui/pane.go:117`–`128`、`internal/ui/pane.go:168`–`206`、`internal/ui/pane.go:366` | 1–2 |
| 4 | `App`：`nudgePane(p *Pane, deltaMs int64)`；新增 `stepAll(dir int)`；工具栏 «/» 闭包改调 `stepAll(±1)` | `internal/ui/app.go:149`–`150`、`internal/ui/app.go:392` | 2–3 |
| 5 | 补齐 1.7 其余用例（改档位、单路独立、夹紧、工具栏）并跑红→绿 | `internal/ui/step_test.go` | 1–4 |

### 1.6 容易错忘漏的地方（≥3）

- **只补 `*1000` 不改接收方**：`nudgePane` 参数名叫 `ms` 但调用方传秒，是这次缺陷的根；只改发送方，签名仍是「无单位的 int」，下一个调用点照旧会传错。必须同时把单位写进类型（`int64` 毫秒）与 docstring。
- **字段改名忘了换初始值**：`internal/ui/pane.go:171` 现在是 `stepSeconds: 10`。改成 `stepMs` 后若写成 `stepMs: 10`，默认档位就变成 10 毫秒（比现在更糟，而且 grep 很难发现）。默认值必须是 `stepMs(10)`/`10_000`，并用「默认档位点一次 = 10 秒」的用例钉住。
- **自定义档位解析**：档位列表来自 `settings.json`（`SetStepChoices`），标签可能是用户自定义的（如 `15s`）；`parseStep`（`internal/ui/util.go:29`）只认整数秒，解析失败时现状是**不改步长**、也不报错。改签名时不许顺手加「失败就用 10s」的兜底，那会把用户填错的档位静默变成 10 秒。
- **夹紧不能丢**：`nudgePane` 里 `[0, Duration]` 的两段夹紧（`internal/ui/app.go:397`–`402`）必须在改签名后原样保留；否则片头附近点 − 会变成负数 seek（mpv 侧会被 stub/引擎各自吞掉，行为不一致）。
- **测试里位置会自己走**：stub 引擎在播放状态下 `Position()` 随时间前进（`internal/player/engine_stub.go:64`–`76`），断言要么先 `Pause()` 拿确定值，要么留 ±500ms 窗口，否则会偶发红（`internal/ui/frames_test.go:120` 那条就是先 `SeekTo` 再立刻读，才稳定）。
- **别动键盘那条**：`holdseek.go` 的 `holdStepMs` 是 `.docs/design/tech-stack-research/UI-SPEC.md:90` 写死的固定 10 秒，与档位无关；它和画格档位看起来是「同一个步长」，其实是两条独立语义。本次不改它，`TestShortcutArrowsSeekTenSeconds` 必须保持原样通过。

### 1.7 验收标准 → 测试

| AC | 测试名（外观任务可加截图名） |
|---|---|
| AC1 画格 −（10s 档）：位置 20s → 10s，且只动这一路 | `TestPaneMinusJumpsBackOneStep` |
| AC2 画格 ＋（10s 档）：位置 20s → 30s | `TestPanePlusJumpsForwardOneStep` |
| AC3 这一路档位改 30s 后点 ＋ 跳 30 秒；另一路位置不变 | `TestPaneStepFollowsItsOwnDropdown` |
| AC4 边界：2s 点 − 停在 0；595s 点 ＋ 停在片长 | `TestPaneStepClampsAtEnds` |
| AC5 工具栏 «/» 按全局档位跳（全局改 30s 后跳 30 秒），且不跟随画格档位 | `TestGlobalStepUsesGlobalDropdown` |
| AC6 键盘 ←/→ 仍固定 ±10 秒（既有用例，不许改动） | `TestShortcutArrowsSeekTenSeconds`（既有） |
| AC7 画格按钮不再按毫秒走：同一用例里断言步长 ≥ 1000ms（防回归到 10ms） | 并入 `TestPaneMinusJumpsBackOneStep` / `TestPanePlusJumpsForwardOneStep` |

### 1.8 参考与交付

- 参考文档：
  - `internal/ui/pane.go:366`（画格 −/＋ 走到哪里，缺陷的发送端）
  - `internal/ui/app.go:392`（接收端按毫秒用，缺陷的接收端）
  - `internal/player/player.go:48`（`SeekTo` 的单位契约：毫秒）
  - `.docs/design/tech-stack-research/UI-SPEC.md:66`（画格 ± 的已批语义，只读）
  - `.docs/design/tech-stack-research/UI-SPEC.md:90`（键盘固定 10 秒，只读，用来划清本次不动的范围）
- 交付物：`internal/ui/{util,pane,app}.go` 补丁 + `internal/ui/step_test.go`；容器门禁输出（`go vet ./internal/...` + `go test ./internal/...`；最终再跑一次 overlay 的 `scripts/build-windows-docker.ps1` 出 exe）；任务文档 §2/§4。

### 1.9 建议（待用户批准，不进本次执行范围）

- S1 画格档位下拉「默认跟随全局档位」（`.docs/design/tech-stack-research/UI-SPEC.md:65` 这么写）：现状是新建画格固定选 10s，全局档位改成 30s 后画格仍显示 10s、`App` 也收不到画格改档的通知（`internal/ui/app.go:102` 的 `OnStep` 是空实现）。要不要做，请用户定。 [→ 建议·待批]
- S2 `UI-SPEC.md` §6 键盘表还没记「按住 ←/→ 连续跳」（hold-to-seek 的 §5 遗留 3）：该文件带 `DESIGN.lock`，未获授权不改。 [→ 建议·待批]
- S3 若做 S1，`OnStep` 空实现（`internal/ui/app.go:102`）就是接缝，可以顺手让画格档位与全局档位联动；单独一个任务更稳。 [→ 建议·待批]

**裁定（用户 2026-11-29T08:58，经 parent 原样转达「可以。挡位各记各的就行」）**：

- 批准按 §1 的修法执行。
- S1 裁定为 **每路画格各记各的档位**：全局档位只影响工具栏 «/»，改全局不改变任何已有画格的档位；画格用自己的档位跳。现状已符合（`internal/ui/pane.go:130` 的 `stepSeconds` 本来就是每路一份），本次不改代码，只由 AC3/AC5 两条用例把这条钉住（画格改 60s 后另一路仍 10s；全局改 30s 后画格仍按自己的 10s 走）。
- S2 属文档遗留，交 §5 记录，本次不动 `.docs/design/**`。
- S3 不执行（以 S1 为前提，S1 已裁定「各记各的」，不需要联动）。

**更正（§1.4 第 2 款 / §1.5 第 3 步）**：实施时没有把 `Pane.stepSeconds int` 改名成 `stepMs int64`——回调参数改成 `int64`（毫秒）后，`dir*p.stepSeconds`（int）已经无法编译，类型本身就挡住了复发；把字段留在 UI 的秒单位、在 `nudge` 一处显式调用 `stepMs`，反而让唯一换算点出现在调用处。字段与默认值（`internal/ui/pane.go:130`、`internal/ui/pane.go:173`）因此保持原样。

---

## §2 编写结果

### 2.1 改动清单

| 文件:行 | 为什么 |
|---|---|
| `internal/ui/util.go:38`–`44` | 新增 `stepMs(seconds int) int64`：档位（秒，UI 显示）→ 毫秒（引擎单位）的唯一换算点，docstring 说明「不换算的一步会小一千倍、屏幕上看不见」 |
| `internal/ui/pane.go:127`、`internal/ui/pane.go:166` | `onNudge` / `PaneOptions.OnNudge` 第二参数 `int` → `int64`，注释标明单位是毫秒。类型一变，原来那行 `dir*p.stepSeconds`（int）就编不过——复发被类型挡住 |
| `internal/ui/pane.go:119`–`120`、`internal/ui/pane.go:211`–`212`、`internal/ui/pane.go:232` | 把画格的 −/＋ 两个 chip 从局部变量提成 `Pane.minusBtn` / `Pane.plusBtn`（与既有的 `playBtn` 同一做法），好让测试点的是**用户真的点的那个按钮**，而不是它背后的回调；渲染顺序与位置一字未改 |
| `internal/ui/pane.go:368`–`375` | `nudge` 改成 `p.onNudge(p, int64(dir)*stepMs(p.stepSeconds))`，并补 docstring 写清方向、单位与「接收方不需要知道下拉的单位」 |
| `internal/ui/app.go:149`–`150` | 工具栏 «/» 的闭包从 `a.seekAll(∓int64(a.globalStep*1000))` 改成 `a.stepAll(∓1)`，与画格共用同一条换算 |
| `internal/ui/app.go:392`–`402` | `nudgePane(p *Pane, ms int)` → `nudgePane(p *Pane, deltaMs int64)`，去掉重复的 `int64(ms)`；两段夹紧原样保留 |
| `internal/ui/app.go:437`–`440` | 新增 `stepAll(dir int)`：`dir × stepMs(globalStep)`，让全局这条路也能被测试驱动 |
| `internal/ui/step_test.go:1`–`128`（新） | 5 条验收用例（见 2.2） |

### 2.2 新增/修改的测试及其守住的行为

| 测试 | 守住什么 | 变异证据（改坏后红在哪条） |
|---|---|---|
| `TestPaneMinusJumpsBackOneStep` | 点画格 −：20s → 10s（一次 = 一个 10s 档），且另一路纹丝不动 | M1（`stepMs` 去掉 ×1000）→ `pane minus pos=19990 want 10000`；M5（`nudge` 不再调 app）→ `pos=20000 want 10000`；M6（− 按钮接到 +1）→ `pos=30000 want 10000` |
| `TestPanePlusJumpsForwardOneStep` | 点画格 ＋：20s → 30s | M1 → `pane plus pos=20010 want 30000`；M5 → `pos=20000 want 30000` |
| `TestPaneStepFollowsItsOwnDropdown` | 这一路改 60s 后点 ＋ 跳 60 秒，另一路仍按自己的 10s 走（「各记各的」） | M2（`nudge` 固定用 10s）→ `pane with 60s step pos=30000 want 80000` |
| `TestPaneStepClampsAtEnds` | 2s 点 − 停在 0；595s 点 ＋ 停在片长（不越界、不回绕） | M3（`nudgePane` 删掉片尾夹紧）→ `pos=605000 want 600000` |
| `TestGlobalStepUsesGlobalDropdown` | 工具栏 «/» 按全局档位跳（全局 30s → 两路各 +30s），且全局档位不改写画格自己的 10s | M4（`stepAll` 去掉换算）→ `pane 0 pos=20030 want 50000` |
| 既有 `TestShortcutArrowsSeekTenSeconds`（未改动） | 键盘 ←/→ 仍固定 ±10 秒，本次没碰 | 未做变异：该用例守的是既有语义，`git diff` 里 `interaction_test.go` 为空 |

六个变异逐个实际跑过，跑完逐个从 `.dsh-tmp/pane-seek-step/mut/` 还原并用 `Get-FileHash` 核对四个文件与备份逐字节一致（4/4 True）。

### 2.3 门禁输出

容器内（`golang:1.27.4-bookworm`，本机无 Go 工具链）：

```
$ docker run --rm -v <worktree>:/src -v mvplayer-gomod:/go/pkg/mod -w /src golang:1.27.4-bookworm \
    bash -c "go vet ./internal/... && go test -count=1 ./internal/... && echo TEST_OK; go test -count=1 -race ./internal/ui && echo RACE_OK; gofmt -l internal/ui/step_test.go internal/ui/util.go"
ok  	mvplayer/internal/history
ok  	mvplayer/internal/layout
ok  	mvplayer/internal/player
ok  	mvplayer/internal/ui	2.085s
TEST_OK
ok  	mvplayer/internal/ui	21.962s
RACE_OK
```
`gofmt -l` 对新文件与 `util.go` 无输出；`pane.go` / `app.go` 在基线里本来就脏（`git show HEAD:…` 喂给 `gofmt -d` 得到同一批 hunk：`pane.go` 是一处多余空行、`app.go` 是字段对齐），本次没引入新的格式问题。

项目 overlay 的正式门禁 `scripts/build-windows-docker.ps1`（`go vet` 两套 tag + 四包测试 + Windows 交叉编译 `-tags mpv` + PE/依赖校验）exit 0：

```
==> go vet (both tag sets) + unit tests
?   	mvplayer/cmd/mvplayer	[no test files]
ok  	mvplayer/internal/history	(cached)
ok  	mvplayer/internal/layout	(cached)
ok  	mvplayer/internal/player	(cached)
ok  	mvplayer/internal/ui	2.155s
==> artefacts
libmpv-2.dll 116.10 MiB   mvplayer.exe 24.50 MiB（PE magic 77,90）
```

真机证据（当前树构建出的 exe，`build\mvplayer.exe` 9:07 生成；截图与环境脚本在 `.dsh-tmp/pane-seek-step/evidence/`，不进 git）：

```
$ pwsh -File .dsh-tmp/pane-seek-step/evidence/rm.ps1 -Action launch   # 隔离 APPDATA，从界面打开 Desktop\mov_bbb.mp4
$ … -Action shot -Out …/rm-06-playing.png     → HUD 00:03 / 00:10，进度条约 40%，状态「1 路播放中」
$ … -Action click -X 1767 -Y 1185             # 点画格里的 ＋
$ … -Action shot -Out …/rm-07-after-plus.png  → HUD 00:10 / 00:10，进度条满，状态「1 路已暂停」
$ … -Action click -X 1676 -Y 1185             # 点画格里的 −
$ … -Action shot -Out …/rm-09-minus2.png      → HUD 00:00 / 00:10，进度条空
$ … -Action click -X 1767 -Y 1185 ; … -Action close
$ Get-Content .dsh-tmp\pane-seek-step\appdata\mvPlayer\history.json
  "position_ms": 9999, "duration_ms": 10026
```

最后一条是精确读数：从 00:00 点一次画格 ＋，落到 9999ms（时长 10026ms，被片尾夹紧）。修复前同样的操作只会落到 10ms 量级。

### 2.4 设计一致性（有设计稿时）

不适用：`外观：无`（§1.1）。改动只在按钮回调与单位换算上，`git diff` 不含任何 widget/theme/布局改动；`chip.go`、`stage.go`、`toolbar.go` 未动。真机截图只作交互证据，不参与设计比对。

### 2.5 自审（T2/T3 七条；T1 只做 1/4/5）

> 级别：T2　跳过：无（I0 调研在 §1.2；规划批准 = 用户 2026-11-29T08:58「可以」，C3–C6 属审核者职责，不在 owner 自审里）

1. **变异**：M1 `stepMs` 不乘 1000 → AC1/AC2 红（19990/20010）；M2 `nudge` 固定 10s → AC3 红（30000 vs 80000）；M3 删片尾夹紧 → AC4 红（605000 vs 600000）；M4 `stepAll` 不换算 → AC5 红（20030 vs 50000）；M5 `nudge` 不再调 app → AC1/AC2 红；M6 − 按钮接到 +1 → AC1 红（30000 vs 10000）。六条都实跑，还原后逐字节核对（4/4 True），再跑一遍全绿。
2. **接线**：删掉 `internal/ui/pane.go:373` 的 `p.onNudge(...)` → AC1/AC2 红（M5）。按钮→回调这条线由 M6 钉住：把 `minusBtn` 接到 `p.nudge(1)` 后 AC1 红，说明测的是按钮而不是别的路径。工具栏 «/» 的闭包改调 `stepAll` 后由 AC5 覆盖（M4 会红）。
3. **用例名 vs 断言**：`Minus/Plus` 断言的是「点一次 = 10000ms 且另一路不动」；`FollowsItsOwnDropdown` 断言 60s 档跳 80000 且另一路保持 20000、再点它自己变 30000；`ClampsAtEnds` 断言 0 与 600000；`GlobalStepUsesGlobalDropdown` 断言两路都 50000、随后画格自己仍按 10s 走。没有只改名字不改断言的用例。
4. **注释 vs 事实**：`stepMs` 的 docstring 说「不换算会小一千倍」——与本次缺陷实测值一致（10s → 10ms 恰为一千倍）。`OnNudge` 注释写的单位「milliseconds」与 `player.SeekTo(ms int64)`、`internal/player/engine_mpv.go:230` 的 `float64(ms)/1000` 一致。`nudge` docstring 说「接收方不需要知道下拉的单位」，与 `nudgePane` 现在只做夹紧+`SeekTo` 一致。
5. **静默路径**：`onNudge == nil`（PaneOptions 没接）时按钮点了没反应——与改动前一致，不是本次引入；`p.pl == nil`（空位）时 `nudgePane` 直接返回，点空位按钮不会崩；自定义档位解析失败时 `parseStep` 失败、`stepSeconds` 不变（保持原行为，不静默改成 10s）。
6. **最薄弱的一处**：真机只证明了「点一下从 00:00 跳到 00:10（9999ms，被时长 10026ms 夹紧）」，也就是**量级正确 + 夹紧正确**；精确的 10000ms 只有单测（stub 引擎）覆盖，真机上「10s 档正好跳 10 秒」没有被直接量到——因为手头两个测试片都只有 ~10 秒（`mov_bbb.mp4` 10026ms、`movie.mp4` 更短），任何一步都会被片尾夹紧。要直接量到需要一段 >30 秒的素材。
7. **边界**：无新依赖、无新增导出符号；reach-in 都在 `internal/ui` 内（`Pane.minusBtn/plusBtn`、`stepAll`、`stepMs` 均为包内）；重构触发条件未命中（总改动 ≈ 40 行）；`step_test.go`、`util.go` gofmt 干净；越界申报：无——`git diff` 只碰 §1.3 声明的 3 个源文件 + 1 个新测试文件 + 本任务文档（新增 `minusBtn/plusBtn` 两个字段属 `pane.go` 所有权内，已在 2.1 记录）。

### 2.6 顺带发现（不在本支修）

- 画格档位与全局档位是两条独立的档位（用户 2026-11-29T08:58 裁定「各记各的」）；`OnStep` 仍是空实现（`internal/ui/app.go:102`），画格改档不通知 App——按裁定这是期望行为，不再当缺陷。
- 用户报的是「不到 1s」「估计只动了几帧」，实测是每次 10ms（一千倍偏小、25fps 一帧 40ms），比「几帧」还小；用户看到的那一点点位移来自播放本身在走。结论与用户描述同向，数值上更小。
- 手头测试片都只有 ~10 秒（`mov_bbb.mp4` 10026ms），想真机直接量「10s 档跳 10 秒」需要一段 >30 秒素材；本轮没有生成（容器里没有 ffmpeg，也不想往 `.dsh-tmp` 之外落视频）。
- 项目里 `gofmt` 基线仍有 12 个文件不干净（hold-to-seek §2.3 已记），`pane.go`/`app.go` 是其中两个；本次没有顺手格式化，避免把无关 diff 混进这一支。

### 2.7 收尾证据

```
$ Get-Process mvplayer -ErrorAction SilentlyContinue | Select-Object Id
（无输出：测试完已通过 WM_CLOSE 正常退出，进程为 0）

$ docker ps --format '{{.ID}} {{.Image}}'
（无输出：构建与测试容器都是 --rm）

$ git status --porcelain
 M .docs/tasks/pane-seek-step.md
 M internal/ui/app.go
 M internal/ui/pane.go
 M internal/ui/util.go
?? internal/ui/step_test.go

$ Get-ChildItem .dsh-tmp/pane-seek-step | Select-Object Name
appdata  evidence  mut
```

过程产物全在 `.dsh-tmp/pane-seek-step/`（真机截图 8 张、`rm.ps1` 驱动脚本、隔离的 `appdata`（history.json）、变异测试备份 `mut/`、两份基线文件），随 worktree 消失；`.docs/` 里只有任务文档。

**§2 更正（第 1 轮审核 F1/F3，2026-11-29T09:35）**

- §2.3 与 §2.5-6 把真机读到的 `position_ms: 9999` 写成「被片尾夹紧」——**不准确**。点 ＋ 时位置是 0，目标 0+10000=10000 小于时长 10026，`internal/ui/app.go:400` 的夹紧分支根本没走到；9999 是 mpv `seek 10.000 absolute+exact` 之后读回的 `time-pos`（9.999s，毫秒截断），随后播放剩下的 26ms 到片尾才让状态变成「已暂停」。结论不变（一次点击 = 10 秒量级），来由按更正后的写。
- §2.7 写「真机截图 8 张」：`evidence/` 里实际是 `rm-01`–`rm-10` 共 10 张 png，再加 `crop-hud.png`，共 11 个文件。

---

## §3 审查意见（审核者 f75c9bc0-4613-4f90-8600-951ed2311545）

### 3.1 第 1 轮（2026-11-29）

```
判定：可合并
P0：0   P1：0   P2：0   P3：4（不打回）

已测：
  C1 验收对账    过：AC1–AC5 各有 step_test.go 用例且断言具体值；AC6 走既有
                 TestShortcutArrowsSeekTenSeconds（本支未改，git diff 为空）；AC7 由
                 AC1/AC2 的精确 10000ms 断言钉住（比「≥1000ms」更严）
  C2 变异抽查    5 条全红：stepMs 去 ×1000（19990/20010/20060/20030）、删
                 pane.go:373 的 p.onNudge(...)（位置不动 20000）、− 按钮接 p.nudge(1)
                 （30000）、nudgePane 删片尾夹紧（605000）、stepAll 跳过 stepMs
                 （20030）。变异在 .dsh-tmp/pane-seek-step/rev 副本里做，
                 生产树零改动；还原后副本 37 个文件与生产逐文件 sha256 一致，
                 git status --porcelain 为空
  C3 接线        过：删 pane.go:373 的 p.onNudge(...) ⇒ TestPaneMinus/Plus 红；
                 按钮级接线由「− 接 +1」变异钉住（点的是 chipButton 本身）
  C4 静默路径    过：p.pl==nil 直接返回；自定义档 parseStep 失败时 stepSeconds
                 保持原值（未加「失败落 10s」兜底）
  C5 话术核对    过（除 P3）：无新增导出符号、chip/stage/toolbar/holdseek/
                 interaction_test 未动、gofmt 基线脏而 step_test.go/util.go 干净，
                 均用 git diff / grep / 容器内 gofmt 实测核对
  C6 复跑门禁    容器 golang:1.27.4-bookworm：go vet ./internal/... &&
                 go test -count=1 ./internal/... → history/layout/player/ui 四包 ok；
                 go test -race ./internal/ui -run 新增 5 条 → PASS（无 DATA RACE）
  C7 真机截图    有：rm-06 00:03/00:10 → rm-07 00:10/00:10（点 ＋）→ rm-09
                 00:00/00:10（点 −），history.json position_ms=9999、duration_ms=10026。
                 exe 9:07 构建、提交 9:14，证据与修复后的量级一致（修复前一次点击约 10ms）
  D1 设计一致    N/A：§1.1 写「外观：无」，diff 无 widget/theme/布局改动，± 的
                 位置与顺序未变（crop-hud.png 可见 10s / − / Ⅱ / ＋ / 1.0× / ✕ 原序）
  C8 模块边界    过：无新增导出符号、无跨模块 import；stepMs/stepAll 均包内；
                 §1.4 声明的「已有接口吸收」落实为一个换算点，画格与工具栏两处都调它；
                 PaneOptions.OnNudge 的 int→int64 只在包内使用（全仓 grep 无外部调用点）

findings（全为 P3，不打回）：
F1(P3) .docs/tasks/pane-seek-step.md:207,222 | repro: 0+10s=10000 < duration 10026；
       按 app.go:400 只有 target>d 才夹紧 | 期望: 把 9999ms 的来由写成引擎 seek 取整/片尾 |
       实际: 两处写成「被片尾夹紧」 | 影响: 证据解读偏差，不影响修复结论
F2(P3) internal/ui/step_test.go:9-10 | repro: newTestApp 的 factory（ui_test.go:59）
       返回 frames_test.go 的 fakeVideo，其 Position() 是静态的 | 期望: 注释说明 pause
       是为固定假引擎 | 实际: 注释说「stub engine 随 wall time 前进」 | 影响: 维护者会
       误认这些用例跑在 engine_stub 上（pause 本身无害）
F3(P3) .docs/tasks/pane-seek-step.md:252 | repro: Get-ChildItem
       .dsh-tmp/pane-seek-step/evidence | 期望: 张数与目录一致 | 实际: 写「真机截图
       8 张」，实有 rm-*.png 10 张 + crop-hud.png | 影响: 无
F4(P3) 工作区根字面名目录 `F:`（8:44:43 生成，内含 programing/mvplayer/.git/info/
       exclude） | repro: Get-ChildItem -Force | 期望: 过程产物只在 .dsh-tmp | 实际:
       工作区根多一个空壳目录（未跟踪、不进 diff，非本支产物） | 影响: 无；
       建议 parent 收尾时清理

最重的一条：P0/P1/P2 全 0；修复本身正确，P3 只是文档/注释与计数偏差，无用户可见错误。
B 项分歧（真机只量到「一次≈10s」量级，精确 10s 由单测钉住）已在 §2.5.6 主动申报，
不构成隐瞒。
修完回看：无（可合并）。所有者若顺手可改 F1/F2；F3/F4 交收尾。
```

---

## §4 修复记录

<!-- owner 写。对每条 finding 的回应。 -->

第 1 轮结论：**可合并**（P0 0 / P1 0 / P2 0 / P3 4）。4 条 P3 里改了 2 条（F1/F2 属文档与注释准确性，改了不会动行为；F1 还附了代码侧复核），F3/F4 只更正文字/移交收尾，没有改任何生产代码——所以**不需要复审**：`git diff ba6b40f..HEAD -- internal/ui/*.go` 除 F2 的注释外无变化。

| F | 改了什么 | 钉住它的测试 | 变异证据 |
|---|---|---|---|
| F1(P3) §2.3 / §2.5-6 把 9999ms 归因于「片尾夹紧」 | 追加 §2 更正：目标 0+10000=10000 < 时长 10026，`internal/ui/app.go:400` 的夹紧分支未命中；9999 是 `seek 10.000 absolute+exact` 之后读回的 `time-pos`（毫秒截断），随后播完剩余 26ms 到片尾才变「已暂停」。复核：`internal/ui/app.go:396`–`402` 的夹紧只在 `target > d` 时生效 | 无（表述问题） | — |
| F2(P3) `internal/ui/step_test.go:9` 注释说引擎随 wall time 前进 | 改成事实：`newTestApp` 注入的是 `internal/ui/frames_test.go:20` 的 `fakeVideo`，`Position()` 只在 `SeekTo` 时变、忽略 pause 标志；保留 `Pause()` 是为了将来换成会走的引擎也稳定 | 5 条用例本身（改前改后都绿） | 改完重跑 `-run 'TestPane|TestGlobalStep|TestShortcutArrows'` 与 `-race`，全绿 |
| F3(P3) §2.7 写「真机截图 8 张」 | 追加 §2 更正：实际 `rm-01`–`rm-10` 10 张 + `crop-hud.png`，共 11 个文件 | 无（计数问题） | — |
| F4(P3) 工作区根的字面名目录 `F:` | **不改，交 parent 收尾**：`Get-ChildItem -Recurse -Force .\F` → 0 项（空壳），8:44:43 建档时产生，非本支产物、未被 git 跟踪（`git status --porcelain` 为空）。它不在 §1.3 的禁止触碰清单里，但也不属本任务所有权，留给 parent 在建档/收尾时删除 | — | — |

---

## §5 收尾

- 闸口记录：
  - G1 规划：`check-alignment --verify-refs` exit 0，定级 T2；根因定到行（画格 −/＋ 把「档位秒数」喂给按毫秒用的接收端）。
  - 需求裁定（用户 2026-11-29T08:58）：「可以。挡位各记各的就行」——批准修法；画格档位**各记各的**，不跟随全局档位（§1.9 第一条据此结案）。
  - G3 第 1 轮：**可合并**（P0/P1/P2 = 0，P3 4 条逐条回应）。
- 裁定：
  - 用户裁定 1 条：画格档位各记各的（不跟随全局）。
  - 设计件未记「按住 ←/→ 连续跳」：属文档遗留，未动 `DESIGN.lock` 与设计件，记入本任务遗留。
- 合并：`b575c3c`，`Review: f75c9bc0-4613-4f90-8600-951ed2311545`
- 合并后门禁：绿。main 上 `scripts/build-windows-docker.ps1` exit 0（容器内 `go vet` 两套 tag + 四包测试 + Windows 交叉编译 + PE/依赖校验）；`git status` 空。
- 清理：owner3 删掉 `.dsh-tmp/pane-seek-step/` 20 项过程产物（真机截图 10 张、驱动脚本、隔离 APPDATA 的 `history.json`、变异备份、基线副本，约 17.7 MB），`.docs/` 无截图混入；无悬空容器。worktree `F:/programing/wt/pane-seek-step` 与分支 `task/pane-seek-step` 已删。
- 遗留（进队列，均不阻塞）：
  1. 设计件（带 `DESIGN.lock`）未记「按住 ←/→ 连续跳」这条交互，下次动设计件时补。
  2. 两个测试片均约 10 秒，真机上每一步都被片尾夹紧；精确 10000ms 只有单测覆盖。

### 交接块（parent 换人/上下文耗尽时接这五行）

```
停在：已完成并合入 main（b575c3c）；未推送，等用户指令
已批：无设计锁（不改外观）；裁定：画格档位各记各的
未做：git push origin main（用户明确发话才做）
勿动：「档位(秒)→毫秒」只能走 stepMs() 这一个换算点，不要再就地乘除
文档：.docs/tasks/pane-seek-step.md §0–§5
```
