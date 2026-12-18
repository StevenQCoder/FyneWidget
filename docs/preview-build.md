# 跨平台预览程序 · 构建与运行指南

预览程序 `examples/preview` 以可视化方式展示 `ui` 包全部 43 个组件（C01–C35、B01–B08），可在 macOS、Ubuntu、Windows 三个桌面平台直接运行。本文档说明它的功能目标、项目结构、依赖管理、构建与打包方式、各平台运行流程，以及跨平台测试验证要求。

## 1. 功能与目标

| 目标 | 说明 |
|---|---|
| 三平台直接执行 | 构建产物为各平台原生可执行文件（macOS 二进制/`.app`、Ubuntu 二进制、Windows `.exe`），无需运行时解释器 |
| 统一入口 | 开发态统一 `make preview`（或 `make run`）；分发态统一由 `bin/` 可执行文件或 `dist/` 安装包启动 |
| 零额外配置启动 | 运行期仅依赖各操作系统自带图形栈（macOS/Windows 自带 OpenGL；Ubuntu 桌面自带 GL 运行时） |
| 全量组件展示 | 左栏组件导航（01 基础～07 业务），右栏实时预览，默认 1366×768，兼容 1920×1080 |

## 2. 项目结构（预览程序相关）

```text
.
├── examples/preview/          # 预览程序源码（package main）
│   ├── main.go                # 入口：初始化 CyTheme、组装左右分栏、ShowAndRun
│   ├── previews.go            # 主程序 + C01–C18 预览构建器
│   ├── previews_b.go          # B01–B08 业务视图预览构建器
│   ├── previews_c.go          # C19–C35 交互/反馈组件预览构建器
│   └── main_test.go           # 43 组件覆盖、构建器可用性、双分辨率布局测试
├── scripts/package.sh         # 跨平台打包脚本（.app / tar.gz / zip）
├── bin/                       # 构建产物（git 忽略）
├── dist/                      # 打包产物（git 忽略）
└── Makefile                   # 统一构建/打包/运行入口
```

## 3. 依赖管理

依赖由 `go.mod` 锁定，`go mod download` / `go mod tidy` 管理：

- **语言**：Go ≥ 1.26（`go.mod` 声明 `go 1.26.0`）
- **GUI 框架**：Fyne `fyne.io/fyne/v2 v2.8.5`
- **组件库**：本仓库 `github.com/StevenQCoder/FyneWidget/ui`（源码内引用，无需发布）

Fyne 桌面端依赖 CGO 与系统图形库，**构建期**各平台需预装：

| 平台 | 构建期系统依赖 | 安装命令 |
|---|---|---|
| macOS | Xcode Command Line Tools（提供 C 编译器与系统头文件） | `xcode-select --install` |
| Ubuntu | gcc + OpenGL 开发库 + X11 开发库 + Wayland 开发库 | `sudo apt install -y gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` |
| Windows | Go + C 编译器（MSYS2 mingw-w64） | MSYS2 中 `pacman -S mingw-w64-x86_64-gcc` |

**运行期**：macOS / Windows 无需额外依赖；Ubuntu 桌面版自带 GL 运行时，无头环境（CI/服务器）跑 GUI 需 `xvfb`。

## 4. 统一入口

| 命令 | 作用 | 适用场景 |
|---|---|---|
| `make preview`（同 `make run`） | `go run ./examples/preview`，无需预编译 | 开发态，任意平台一致 |
| `make build` | 构建当前平台可执行文件到 `bin/` | 分发态本机构建 |
| `make package` | 构建并封装当前平台安装包到 `dist/` | 分发态本机打包 |

## 5. 构建步骤

### 5.1 本机构建（推荐）

在各目标操作系统上直接构建（Fyne 桌面端依赖系统 GL，本机构建最省事、产物直接可执行）：

```bash
# macOS / Ubuntu / Windows 通用
make build
```

- macOS（Apple Silicon）→ `bin/preview-darwin-arm64`
- macOS（Intel）→ `bin/preview-darwin-amd64`
- Ubuntu → `bin/preview-linux-amd64`
- Windows → `bin/preview-windows-amd64.exe`

也可以显式指定平台/架构：

```bash
make build-darwin-arm64
make build-darwin-amd64
make build-linux-amd64
make build-windows-amd64
make build-all            # 一次性产出四个目标
```

### 5.2 交叉构建（单机出三平台产物）

Fyne 桌面端需要 CGO，交叉编译需对应交叉工具链：

- **推荐 `fyne-cross`**（Docker，最省事）：
  ```bash
  go install github.com/fyne-io/fyne-cross@latest
  fyne-cross darwin -arch=amd64,arm64
  fyne-cross linux   -arch=amd64
  fyne-cross windows -arch=amd64
  ```
- **Windows 交叉**：本机安装 `x86_64-w64-mingw32-gcc`（macOS 用 `brew install mingw-w64`，GCC ≥ 14）后 `make build-windows-amd64`（Makefile 已内置 `CC` 指向该编译器，Windows 产物自动加 `-H windowsgui`，双击运行不弹控制台窗口）。macOS 26+ 若 `brew install` 报 `sandbox-exec: sandbox_apply: Operation not permitted`，是本机 `/usr/bin/sandbox-exec` 被 Apple 废弃所致，需临时禁用 Homebrew 沙箱后重试。
- **Linux/macOS 交叉**：需对应平台 C 工具链与头文件，建议直接改用 `fyne-cross` 或目标机本机构建。

## 6. 打包（可执行文件的封装）

```bash
make package           # 当前平台
make package-darwin    # → dist/TriwinFyneWidget Preview.app
make package-linux     # → dist/preview-linux-amd64-v0.1.0.tar.gz
make package-windows   # → dist/preview-windows-amd64-v0.1.0.zip
make package-all       # 三平台全量打包（需各交叉工具链）
```

- `.app` 内含 `Info.plist`（含 Bundle ID、版本、`NSHighResolutionCapable`）并做 ad-hoc 签名。
- Windows 打包依赖 `zip` 命令；Linux 打包用 `tar`。
- 自定义版本号：`make package VERSION=v1.2.3`。

## 7. 各平台安装与执行流程

| 平台 | 产物 | 运行方式 |
|---|---|---|
| macOS | `dist/TriwinFyneWidget Preview.app` 或 `bin/preview-darwin-*` | 双击 `.app`；或终端 `./bin/preview-darwin-arm64`。首次运行未签名应用若被 Gatekeeper 拦截：右键 → 打开 |
| Ubuntu | `dist/preview-linux-*.tar.gz` 或 `bin/preview-linux-amd64` | `tar -xzf preview-linux-amd64-*.tar.gz && ./preview/preview`；或直接 `./bin/preview-linux-amd64` |
| Windows | `dist/preview-windows-*.zip` 或 `bin/preview-windows-amd64.exe` | 解压 `zip` 后双击 `preview.exe`；或 `.\bin\preview-windows-amd64.exe` |

> 三个平台产物均由同一入口源码 `examples/preview/main.go` 构建，运行行为一致（默认 1366×768 窗口，可缩放）。

## 8. 跨平台测试验证要求

### 8.1 自动化验证（任意平台，无需图形窗口）

```bash
make check                        # gofmt 检查 + go vet + go test ./...
go test ./examples/preview/...    # 预览程序：43 组件覆盖 / 构建器可用 / 双分辨率布局
go test -race ./ui/...            # 组件库竞态检测
```

`examples/preview/main_test.go` 已覆盖：43 个 `previewEntry` 完整无缺、每个 `build*` 构建器返回非 nil、以及 1366×768 与 1920×1080 两档分辨率下全量布局不崩溃。

### 8.2 跨平台验证矩阵（发布前必过）

| 平台 / 架构 | 构建 | 启动 | 窗口渲染 | 组件交互 | 缩放（1366↔1920） |
|---|---|---|---|---|---|
| macOS arm64 | ✔ 必测 | ✔ | ✔ | ✔ | ✔ |
| macOS amd64 | ✔ 必测 | ✔ | ✔ | ✔ | ✔ |
| Ubuntu amd64 | ✔ 必测 | ✔ | ✔ | ✔ | ✔ |
| Windows amd64 | ✔ 必测 | ✔ | ✔ | ✔ | ✔ |

每台目标机按序执行：`make check` → `make build` → 启动程序 → 遍历左栏 43 项逐一渲染 → 在 1366×768 与 1920×1080 间缩放确认无错位/闪烁 → `make package` 后安装包可正常解包运行。

### 8.3 验收判定

- 三平台 `make build` 均产出可执行文件且直接启动成功。
- `make check` 三平台全绿；`go test -race ./ui/...` 无数据竞争。
- `dist/` 下 `.app` / `tar.gz` / `zip` 解包后可直接运行。
- 43 项组件在双分辨率下渲染正常、交互不卡顿（平均 ≥ 30fps）。
