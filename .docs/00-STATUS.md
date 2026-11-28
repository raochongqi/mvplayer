# 状态

## 任务队列

| 任务 | 级别 | 状态 | 文档 |
|---|---|---|---|
| tech-stack-research | T3 | 已完成并合入 main（`86d053e`）；待推送 GitHub + 真机验证 | `.docs/tasks/tech-stack-research.md` |
| ui-and-playback-fixes | T3 | 编码完成、待审核 → 待用户验收（本支未推送） | `.docs/tasks/ui-and-playback-fixes.md` |

## 项目概况

- 目标：多 mkv 播放小工具（1～4 路、多布局、独立倍速/跳转、全局控制、历史记忆、可拖分割线）。
- 路线（已定）：Go 1.27 + Fyne 2.8 + libmpv（cgo；容器内需 `CC=/usr/bin/gcc-13`）。
- 实测门槛：4×1080p 同播 CPU 均值 0.91 核；Linux 二进制 30 MiB；Windows exe 25 MiB；**NSIS 安装包 42.5 MiB（≤50MiB）**。
- 仓库：`main`，49 个受控文件。远端 `origin` = https://github.com/raochongqi/mvplayer.git。
- **阻塞**：`~/.git-credentials` 只有 gitee 凭据，`git push origin main` 失败，需用户提供 GitHub token 或自行 push。
- 产物：`build/mvPlayer-0.1.0-setup.exe`（42.5MiB，gitignore）。

## 待用户机器验证

1. 4 路同播 + 拖分割线 + 长播（本支已把「上下布局 30fps」与「播完重放」在真机跑过，见任务文档 §2.3）。
2. Windows 安装包实机安装。
3. 长片（>1h）历史恢复手感。

## 长期指令 / 经验

- 包管理只用 `uv` 与 `npm`；临时文件只放 `.dsh-tmp`。
- `.docs` 是唯一文档目录；parent 不读源码、不写需求、不定级。
- 容器 `uptime`/`loadavg` 来自 proot 绑定的 sysdata，不可信；测 CPU 用逐进程 `/proc/<pid>/stat` 采样。
- cgo 必须显式 `CC=/usr/bin/gcc-13`（容器默认 gcc 是 termux clang + Android sysroot）。
- **真机验证（Windows）可行且必要**：Docker 里用 `golang:1.27.4-bookworm` + mingw 交叉编译 `-tags mpv`，`third_party/mpv` 从主仓 `F:\programing\mvplayer\third_party\mpv` 拷过来即可；PowerShell 侧先 `SetProcessDpiAwarenessContext(-4)` 再 `GetWindowRect`/BitBlt，否则坐标被 150% DPI 虚拟化，量到的画面尺寸是错的。
- **Fyne 帧性能判据**：`canvas.Image` 的像素尺寸必须和它被分配的纹理尺寸一致（或设 `ScaleMode=ImageScaleFastest` 让 GPU 放大）；两侧不一致会让 Fyne 每帧 CPU 重采样，宽画格（上下布局）最先垮——症状就是「画面抖/闪」。
- `fyne.Do` 在 **test driver 下是同步执行**（`test/driver.go:53`），所以渲染/刷新循环要放在 `Start()` 而不是 `New()`，否则 `-race` 会把测试线程与循环算成竞态。
