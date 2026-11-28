# 状态

## 任务队列

| 任务 | 级别 | 状态 | 文档 |
|---|---|---|---|
| tech-stack-research | T3 | 已完成并合入 main（`86d053e`）；已推送（`760c9ca`，CI 两作业全绿）；真机剩余验证见下 | `.docs/tasks/tech-stack-research.md` |
| ui-and-playback-fixes | 未定（owner 在 §1 定） | 进行中：owner 调研/写任务书，未开始写码；6 条串行做，待用户批准 §1 | `.docs/tasks/ui-and-playback-fixes.md`（现在只在 worktree `F:/programing/wt/ui-and-playback-fixes`，合并后进主仓） |

未决问题（等 owner 的 §1）：6 条里哪几条不共享文件、可以安全劈出第二支并行。
skill 规则：最多 2 支、同热区排队、不得同时合并两支。

## 项目概况

- 目标：多 mkv 播放小工具（1～4 路、多布局、独立倍速/跳转、全局控制、历史记忆、可拖分割线）。
- 路线（已定）：Go 1.27 + Fyne 2.8 + libmpv（cgo）。
- 实测门槛：4×1080p 同播 CPU 均值 0.91 核；Linux 二进制 30 MiB；Windows exe 25 MiB；**NSIS 安装包 42.6 MiB（≤50MiB）**。
- 仓库：`main`，49 个受控文件。远端 `origin` = https://github.com/raochongqi/mvplayer.git。
- Windows 出包通路（2026-11-28 打通）：本机 `scripts/build-windows-docker.ps1`（Docker 里交叉编译，无需 mingw）；
  CI `.github/workflows/ci.yml` 的 `windows-package` 作业。二进制一律不进仓库（`.gitignore` + `.gitattributes`）。

## 待用户机器验证

1. 真窗口运行与点按：Windows exe 已启动出窗口，**交互（拖分割线、切布局、改倍速）未在真机点过**。
2. Windows 安装包：已产出 `build/mvPlayer-0.1.0-setup.exe`（42.6 MiB），**尚未在真机安装验证**。
3. 长片历史恢复手感。

## 长期指令 / 经验

- **推送与合并都要用户明确指令**；不要自动推送，避免刷出一堆 CI 运行。
- 包管理只用 `uv` 与 `npm`；临时文件只放 `.dsh-tmp`。
- `.docs` 是唯一文档目录；parent 不读源码、不写需求、不定级。
- 构建脚本在 Linux 容器里跑，`*.sh`/`Makefile` 必须是 LF（`.gitattributes` 已钉住）；Windows 检出若带 CRLF 会直接报 `set: pipefail: invalid option`。
- Go 的 cgo 不认 MSVC，Windows 出包只能在 mingw/Docker 里交叉编译。
