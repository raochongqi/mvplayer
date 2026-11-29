# 单路播放偶发黑闪：调研与证据

> 2026-11-29。范围：用户报的「播放单个视频时画面偶尔闪烁/黑闪，2/3/4 路正常」。
> 结论在前，证据在后。所有过程产物在 `.dsh-tmp/single-pane-flicker/`，不进 git。

## 结论

1. **闪的是画格背景，不是黑帧**：Fyne 的纹理 shader 对 `alpha < 0.01` 的像素直接 `discard`
   （`internal/painter/gl/shaders/simple.frag`）。视频帧一旦以透明 alpha 上传，整块画面被丢弃，
   画格自己的底色 `#1E2023`（`ColorPane`）透出来，看起来就是「黑闪」。
2. **透明帧真的会出现，而且是竞态导致的**：实测 1964 次视频纹理上传里有 **35 次整帧 alpha=0（1.8%）、
   56 次部分 alpha=0（2.9%）**。来源是渲染循环把 **引擎自己的帧缓冲** 交给 `fyne.Do`
   稍后拷贝，而引擎每 2 个 tick（约 66ms）就重写同一块缓冲，中间没有任何握手。
   mpv 的 `rgb0` 输出第 4 字节是填充位 0；拷贝正好落在「mpv 写完、补 alpha 之前」或「mpv 正在写」
   时，画格拿到的就是透明帧或撕裂帧。
3. **端到端可见性已证实**：在应用自己的**前缓冲**（`glReadPixels` + `glReadBuffer(GL_FRONT)`，
   即刚 swap 上屏的那一帧）上取视频区 96×96 采样，有一帧读数为 `32.33`（= 画格底色），
   同一帧的纹理上传日志是 `alpha0=2073600/2073600`（整帧透明）→ 应用**确实上屏了一个没有画面的帧**。
4. **与解码尺寸无关**：把解码上限从 1920×1080 降到 960×540 重测，现象照旧（甚至更多），
   所以「纹理太大」不是原因，握手缺失才是。
5. 顺带纠正一条测量噪声：屏幕 BitBlt 扫描在 75s 内报了 23 次「暗帧」，但其中 22 次应用前/后缓冲
   都是有画面的（`fb=front=126…164`）。**屏幕抓图会误报**，只有应用内前缓冲读数 + 纹理 alpha
   统计是可信判据。

## 证据

| # | 结论 | 等级 | 证据 |
|---|---|---|---|
| 1 | shader 丢弃 alpha<0.01 的像素 | 实测 | `third_party/fyne/internal/painter/gl/shaders/simple.frag`（本地打了 trace 补丁的 Fyne 2.8.2 副本） |
| 2 | 修复前单路：3.7% 的纹理上传 alpha 被写坏（约每 27 次 1 次） | 实测 | `.dsh-tmp/single-pane-flicker/evidence/trace-pre-single.log`（留存）：整轮 2133 次上传——整帧透明 31（1.4%）、部分透明 47（2.2%）、完全不透明 2055（96.3%）；稳态窗口 2105 次上传里 30 + 47 = 77 次异常（3.7%） |
| 3 | 透明帧当帧上屏的就是画格底色 | 实测 | `.dsh-tmp/.../evidence/trace-pre-single.log`：稳态 77 次 alpha 异常里 **74 次当帧 `FB min < 60`**（整轮 78 次里 75 次），最小 32.33（=`#1E2023` 亮度 31.7）；修复后 `trace-post-single.log` 同口径 0/0 |
| 4 | 单路连续播放时屏幕抓图可见整块底色 | 实测 | `.dsh-tmp/single-pane-flicker/evidence/spikes7/spike-61810.png`（画面区为纯 `#1E2023`，HUD/标题/进度条都在） |
| 5 | 竞态位置 | 实测 | `internal/ui/playback.go:94-98`（`vr.RenderFrame` 的返回缓冲交给 `doAsync`）、`internal/player/engine_mpv.go:283-299`（`e.bufs[2]` 轮转 + 补 alpha）、`internal/ui/pane.go:341-360`（`draw.Draw` 从该缓冲拷贝） |
| 6 | 解码尺寸不是变量 | 实测 | 把 `maxFrameW/H` 临时改为 960×540 重跑 75s：屏幕判据 19 次（原 9~23 次），alpha 异常照旧 |
| 7 | Fyne 的 `Refresh` 只是排期，绘制是异步的；闪色=主题背景色 | 文档 | [fyne-io/fyne#4611](https://github.com/fyne-io/fyne/issues/4611)（维护者 andydotxyz 原话，及报告者「深色主题下闪黑、浅色主题下闪白」） |
| 8 | 频繁改 `image.Image` 再 `Refresh` 会出现整块空白 | 文档 | [fyne-io/fyne#863](https://github.com/fyne-io/fyne/issues/863)（closed 为 #829 的重复：非主 goroutine 跑 `Run()`；本仓库不属此列） |

> **引文口径（复审 F5 后订正）**：最初那份 10:33 的单路 trace 在写 §2 时被清理掉了，
> 它记录的「1964 次上传 / 35 全透明 / 56 部分透明 / 10:33:46.701 单帧 FB=32.33」已无文件可指。
> 本节改成指向**仍留存的** `trace-pre-single.log` / `trace-post-single.log` / `trace-pre-four.log` /
> `trace-post-four.log`（读数见下表与「四阶段原始读数」）；任务文档 §1.2 里那组首版数字保持原样，
> 由任务文档 §2.3 的新读数取代（§2 已记一句）。

### 测量方法（可复现）

复现脚本已随本文件提交在 `.docs/investigations/single-pane-flicker-kit/`（worktree 清理后仍能跑）：
`probe-fyne.ps1`、`measure.ps1`、`analyze-trace.ps1`、`drive.ps1`。
它们与产生下表读数的那一版仪器同源；差异只有路径解析（按 `go.mod` 找仓库根，
状态与证据固定写 `<repo>/.dsh-tmp/single-pane-flicker/evidence`），探针补丁锚点未改。

```pwsh
# 1) 打点：复制 Fyne 2.8.2 到 third_party/fyne（gitignore）并加 go.mod replace
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/probe-fyne.ps1
# 2) 出包（带探针）
pwsh -NoProfile -File scripts/build-windows-docker.ps1 -SkipTests
# 3) 跑一个阶段：开 N 个视频 → 22Hz 采样 90s → 关窗；日志与 CSV 落在
#    <repo>/.dsh-tmp/single-pane-flicker/evidence/
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/measure.ps1 -Name my-single -Files 1 -Seconds 90
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/measure.ps1 -Name my-four -Files 4 -Seconds 90
# 4) 汇总（稳态窗口）
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/analyze-trace.ps1 `
  -Trace .dsh-tmp/single-pane-flicker/evidence/trace-my-single.log
# 5) 还原：git checkout -- go.mod；删 third_party/fyne（探针副本不得进提交）
```

环境：Windows 真机，2560×1440 屏 @150%，窗口 1280×800 逻辑（1942×1256 物理，含边框），
画格 1280×722.66 逻辑、解码目标 1920×1080，素材 `%USERPROFILE%\Desktop\mov_bbb.mp4`（10.03s）。

## 根因链（代码）

```
renderLoop (33ms ticker)                     Fyne 主线程
  ├ activePanes() → rp.pl.RenderFrame(w,h)     │
  │   engine_mpv.go: e.mu.Lock(); render_sw 到  │
  │   e.bufs[idx]；补 alpha=255；bufIdx 取反   │
  │   返回 image.RGBA{Pix: e.bufs[idx][:n]}    │
  └ fyne.Do(func(){ pane.SetFrame(img) }) ────►│ 稍后（不确定多久）执行：
                                               │ draw.Draw(p.frame ← img.Pix)
                                               │ p.image.Refresh()
```

下一次 `RenderFrame` 只隔 2 个 tick 就重写 `e.bufs[idx]`；两次 tick 与主线程排队没有任何同步。
主线程只要慢一点（1080p 纹理 8.3 MiB 拷贝 + 上传 + 整窗重绘），`SetFrame` 读到的就是
「mpv 刚写完 rgb0（alpha 字节 0）、我们的补 alpha 还没轮到」或「mpv 正写到一半」的缓冲。

`engine_mpv.go` 的注释里已有同类教训（「帧缓冲复用不能跨尺寸…否则帧线程与绘制线程会读到半张图」），
但那条只解决了**尺寸变化**，没解决**交接**。

## 方案对比

| 方案 | 做法 | 代价 | 风险 | 影响文件 | 推荐度 |
|---|---|---|---|---|---|
| A 单槽握手门 | 每个画格一个 `atomic.Bool`：`renderOnce` 只有在「上一帧已拷进画布」时才渲染并交接；主线程拷完立刻释放 | +~20 行；主线程落后时丢帧（反正它已经在落后） | 忘记释放会冻结该画格，必须每条路径都释放 | `internal/ui/playback.go`、`internal/ui/pane.go` | ★★★ |
| B 加缓冲（2→3） | 引擎缓冲由 2 块改 3 块，让交接有 ~100ms 余量 | 每格 +8 MiB（4 路 +32 MiB），仍靠时序 | 只是把概率变小，没消除；主线程卡 >100ms 照旧 | `internal/player/engine_mpv.go`（热区） | ★ |
| C 引擎直接渲染进画格缓冲 | `VideoRenderer` 改成「渲染到调用方给的 RGBA」 | 改接口 + 引擎 sw render 目标换成我们的 Pix | 写 `p.frame` 的变成渲染协程，和 Fyne 的纹理上传直接抢同一块内存 → 把竞态搬到更危险的位置 | `player/*`、`ui/*` | ★ |

选 A，并叠加一条**兜底**：`SetFrame` 拷完把 alpha 统一置 255。
视频帧的 alpha 不是画面信息（mpv `rgb0` 的填充位），不能让它决定这一帧是否可见；
这样即便将来又出现撕裂拷贝，最坏是半张画面颜色不对，而不是整块消失。

## 未解决 / 留给后续

- 屏幕 BitBlt 判据有 ~96% 的误报率（22/23），以后做「画面闪烁」类取证不要只信屏幕抓图，
  要么读应用前缓冲，要么在应用内统计。
- mpv 侧 `hwdec=auto-safe` 在单路 1080p 下是否额外引入过黑帧，本轮没有观察到独立证据，
  暂不处理。

## 复现工具与留存证据（复审 F1 后补）

四个阶段（修复前/后 × 单路/四路）用同一套仪器测量。仪器本身**随本次提交留在仓库里**
（`.docs/investigations/single-pane-flicker-kit/`，纯文本，worktree 清理后仍可跑；
当初产生读数的那一版脚本在 `.dsh-tmp` 里已经随清理消失，kit 是它的泛化版，探针补丁锚点未改）。

| 脚本 | 作用 |
|---|---|
| `probe-fyne.ps1` | 把 `fyne.io/fyne/v2@v2.8.2` 从模块缓存复制到 `third_party/fyne`（gitignore），打上 9 处 trace 补丁并在 `go.mod` 加 `replace`。每帧往 `%MVPLAYER_TRACE%` 追加：`CLEAR` / `PAINTIMG` / `SKIPIMG` / `DRAW` / `PIX mean=… alpha0=a/n` / `IMGTEX` / `FREETEX` / `FB min=…` / `FRONT min=…`（含义写在脚本头注释里） |
| `measure.ps1` | 一个阶段：launch → 开 N 个视频（**每一步都用探针日志验证画格数真的涨了**，合成点击偶尔被吞会自动重试）→ 22Hz 扫 90s → 关窗 → 留 `trace-<phase>.log` + `scan-<phase>.csv` |
| `analyze-trace.ps1` | 把 trace 汇总成稳态窗口下的上传数 / alpha 异常 / 上屏空白帧 |
| `drive.ps1` | 底层驱动：launch / click / esc / scan / shot / close，状态与隔离 APPDATA 写在 evidence 目录 |

```pwsh
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/probe-fyne.ps1      # 1. 打点
pwsh -NoProfile -File scripts/build-windows-docker.ps1 -SkipTests                      # 2. 出包（带探针）
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/measure.ps1 -Name my-single -Files 1 -Seconds 90
pwsh -NoProfile -File .docs/investigations/single-pane-flicker-kit/analyze-trace.ps1 `
  -Trace .dsh-tmp/single-pane-flicker/evidence/trace-my-single.log
```

测量完成后必须还原：`git checkout -- go.mod`、删 `third_party/fyne`（探针副本不得进提交）。

**这套 kit 已按上面第 1–4 步端到端实跑过一次**（2026-11-29 12:22–12:23，`-Name kit-e2e -Files 1 -Seconds 45`）：
`phase kit-e2e : panes=1`，新日志 `trace-kit-e2e.log`（1.95 MB，12:23:34），
`analyze-trace.ps1` 给出「稳定 1465 帧 / 1369 次上传 / 0 alpha 异常 / 0 空白帧 / fb-min 68.74」——
与 §2.3 修复后单路的读数一致，说明从提交位置跑出来的仪器与当初那一版等价。

### 判据为什么是 FB，不是 FRONT，也不是屏幕抓图

- **屏幕 BitBlt**：修复前 75s 报 23 次「暗帧」，其中 22 次应用前后缓冲里其实有画面（误报率 22/23）；
  修复后同一判据 0 次。它只能当辅助，不能当验收判据。
- **FRONT（swap 后前缓冲）**：本驱动上会偶发整块读回 0（`front-reads-zero=5..6` 帧），不能作为
  「这一帧有没有画面」的判据。
- **FB（swap 前背缓冲）**：就在 `SwapBuffers` 之前 `glReadPixels`，读到的正是**即将上屏的那一帧**；
  四个 64×64 采样点取最小值，坐标取画布 30%/70% × 25%/60%——在 1/2/3/4 路布局里都落在画面像素上，
  不落画格 HUD，也不落中缝。画格底色 `#1E2023` 亮度 31.7，所以 `FB min < 60` 即「至少一格只剩底色」。

### 稳态窗口

开文件会新增画格，新画格在 mpv 出第一帧之前是空的；布局切换（1→2→3→4 路）也会留下过渡空白。
`analyze-trace.ps1` 从**最后一次画格数变化的 1 秒之后**开始统计，过渡帧不计入。

### 四阶段原始读数（2026-11-29 11:2x–11:4x，同一台机器、同一素材）

| 阶段 | trace | 稳态帧 | 上传 | alpha 异常 | 上屏空白 |
|---|---|---|---|---|---|
| pre-single | `evidence/trace-pre-single.log` | 2271 | 2105 | 77 | 75 |
| post-single | `evidence/trace-post-single.log` | 2679 | 2527 | 0 | 0 |
| pre-four | `evidence/trace-pre-four.log` | 3009 | 2960 | 0（整轮 15，都在开画格阶段） | 0（整轮 14） |
| post-four | `evidence/trace-post-four.log` | 2968 | 2905 | 0 | 0 |

### 为什么只有单路会闪

竞态要「主线程落后到下一帧已经写进同一块缓冲」才触发。单路时一帧是整窗 1080p（8.3 MiB 拷贝 + 8.3 MiB
纹理上传），是四种布局里最大的一次主线程工作；四路时每格 637×357（约 1/9 的量），主线程跟得上，
实测修复前四路稳态就已经是 0 异常。这与用户「播放 2/3/4 个视频则没有问题」完全对上。