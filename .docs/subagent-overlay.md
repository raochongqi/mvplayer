# 项目 overlay（mvPlayer）

## 主干与版本控制

```
trunk: main
```

远端 `origin` = https://github.com/raochongqi/mvplayer.git。**推送与合并都要用户明确指令。**

## worktree 工具

```
worktree_create: git worktree add -b task/<slug> <dir> <base>
worktree_list:   git worktree list --porcelain
worktree_remove: git worktree remove <dir> --force
```

本仓没有 `tools/wt.mjs`，一律用原生 git。worktree 放在 `F:/programing/wt/<slug>`。

## 门禁命令

本机没有 gcc（只有 MSVC，而 cgo 不认 MSVC），**所有 Go 门禁都必须在 Docker 容器里跑**：

| # | 用途 | 命令 | 期望 |
|---|---|---|---|
| 1 | 单测 | `pwsh -File scripts/build-windows-docker.ps1`（或在容器内 `go test ./...`） | `ok mvplayer/internal/...` 四包 |
| 2 | 类型 | 同上脚本内含；单独跑在容器内 `go vet ./...` + `go vet -tags mpv ./...` | 无输出，exit 0 |
| 3 | 层依赖 | 无 | — |
| 4 | 其它 | 容器内 `CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc go build -tags mpv ./cmd/mvplayer`；`go test -race ./internal/...` | exit 0 |

耗时：整条脚本约 6–10 分钟（首次含 apt + 116 MiB libmpv 下载，之后走缓存）。可并行：`-race` 与普通测试不要同时跑同一包。
`scripts/build-windows-docker.ps1 -SkipTests` 只出包不跑测试，用于快速迭代。

## 截图与真机验证

```
screenshot: 容器内用 Fyne test driver 渲染 PNG（`test.NewApp()` + canvas 抓图）；真机用 PowerShell + BitBlt（先 SetProcessDpiAwarenessContext(-4)，否则 150% DPI 下坐标失真）
```

本机是 Windows 真机，**可以也应当真机验证**：`scripts/build-windows-docker.ps1` 出 `build/mvplayer.exe`，双击可跑。
容器里没有 GL/libmpv 播放能力，画面/交互问题只能真机看。

## 状态文档

```
status_doc: .docs/00-STATUS.md
```

## 热区（不许并行、改动必须申报）

- `internal/ui/**` —— 工具栏、面板、画格布局都在这层，多任务同时改必冲突
- `internal/player/engine_mpv.go` —— cgo 指令（`#cgo !windows pkg-config: mpv`），改错两侧构建都挂
- `.github/workflows/ci.yml`、`scripts/**` —— 构建门禁本身

## 设计基线

- 视口 / DPR / 主题：设计件 1440×900 / DPR 1 / 深色中性（具体值见 `.docs/design/<slug>/DESIGN.lock`）；真机常用窗口 1700×950
- 字体加载：不涉及（Fyne 系统字体；测试驱动字体 NotoSansSC-VF 缺 U+2715 等字形）
- 数据 fixture：全屏 4 路画格 + 「打开视频 / 历史 / 设置」三个面板

## 引用扩展名白名单

```
ref_exts: go sh yml yaml nsi md html
```
