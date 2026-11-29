# 状态

## 任务队列

| 任务 | 级别 | 状态 | 文档 |
|---|---|---|---|
| tech-stack-research | T3 | 已完成并合入 main（`86d053e`）；已推送（`760c9ca`，CI 两作业全绿）；真机剩余验证见下 | `.docs/tasks/tech-stack-research.md` |
| ui-and-playback-fixes | T3（分两期走 T2，用户要求一次做完） | 已合并 main（`e7c4034`，`Review: 4fcba16e…`）；**未推送**；用户已真机点过本轮 6 项，剩余验证见下 | `.docs/tasks/ui-and-playback-fixes.md` |
| hold-to-seek | T2 | 已合并 main（`e7908b3`，`Review: reviewer-1@2026-11-29T00:40+08:00`）；**未推送**；用户已真机按键验收 | `.docs/tasks/hold-to-seek.md` |
| pane-seek-step | T2 | 已合并 main（`b575c3c`，`Review: f75c9bc0…`）；**未推送**；画格 −/＋ 按该路档位步进，用户已验收 | `.docs/tasks/pane-seek-step.md` |
| single-pane-flicker | T2 | 已合并 main（`f0a570c`，`Review: owner4/reviewer-flicker2`）；**未推送**；单路黑闪已修（alpha 异常 3.7%→0），用户已验收 | `.docs/tasks/single-pane-flicker.md` |
| pane-remove-freeze | T2 | 已合并 main（`68376a5`，`Review: fa2ff621…`）；**未推送**；卸载不再冻结、重开可播，偶发崩溃同源已堵，用户已验收 | `.docs/tasks/pane-remove-freeze.md` |
## 项目概况

- 目标：多 mkv 播放小工具（1～4 路、多布局、独立倍速/跳转、全局控制、历史记忆、可拖分割线）。
- 路线（已定）：Go 1.27 + Fyne 2.8 + libmpv（cgo）。
- 实测门槛：4×1080p 同播 CPU 均值 0.91 核；Linux 二进制 30 MiB；Windows exe 25 MiB；**NSIS 安装包 42.6 MiB（≤50MiB）**。
- 仓库：`main`，远端 `origin` = https://github.com/raochongqi/mvplayer.git。
- Windows 出包通路（2026-11-28 打通）：本机 `scripts/build-windows-docker.ps1`（Docker 里交叉编译，无需 mingw）；
  CI `.github/workflows/ci.yml` 的 `windows-package` 作业。二进制一律不进仓库（`.gitignore` + `.gitattributes`）。

## 待用户机器验证

1. 4 路同播 + 拖分割线 + 长播（上下布局 30fps、播完重放已在本轮真机跑过，见任务文档 §2.3）。
2. Windows 安装包实机安装（`build/mvPlayer-0.1.0-setup.exe`）。
3. 长片（>1h）历史恢复手感。
4. 真实长素材下的上下布局稳定性（本轮只验了 3 秒连续运动素材的采样）。

## 长期指令 / 经验

- **推送与合并都要用户明确指令**；不要自动推送，避免刷出一堆 CI 运行。
- 包管理只用 `uv` 与 `npm`；临时文件只放 `.dsh-tmp`。
- `.docs` 是唯一文档目录；parent 不读源码、不写需求、不定级。
- 提交信息只写必要信息，不写原因分析。
- 构建脚本在 Linux 容器里跑，`*.sh`/`Makefile` 必须是 LF（`.gitattributes` 已钉住）；Windows 检出若带 CRLF 会直接报 `set: pipefail: invalid option`。
- Go 的 cgo 不认 MSVC，Windows 出包只能在 mingw/Docker 里交叉编译。
- 容器 `uptime`/`loadavg` 来自 proot 绑定的 sysdata，不可信；测 CPU 用逐进程 `/proc/<pid>/stat` 采样。
- **真机验证（Windows）可行且必要**：PowerShell 侧先 `SetProcessDpiAwarenessContext(-4)` 再 `GetWindowRect`/BitBlt，否则坐标被 150% DPI 虚拟化，量到的画面尺寸是错的。
- **Fyne 帧性能判据**：`canvas.Image` 的像素尺寸必须与分配到的纹理尺寸一致（或设 `ScaleMode=ImageScaleFastest` 让 GPU 放大）；两侧不一致会让 Fyne 每帧 CPU 重采样，宽画格（上下布局）最先垮——症状就是「画面抖/闪」。
- `fyne.Do` 在 test driver 下是同步执行，渲染/刷新循环要放在 `Start()` 而不是 `New()`，否则 `-race` 会把测试线程与循环算成竞态。
