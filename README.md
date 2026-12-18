# TriwinFyneWidget

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fyne](https://img.shields.io/badge/Fyne-v2.8.5-blue)](https://fyne.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![CI](https://github.com/StevenQCoder/FyneWidget/actions/workflows/ci.yml/badge.svg)](https://github.com/StevenQCoder/FyneWidget/actions/workflows/ci.yml)

基于 [Fyne v2](https://fyne.io/) 的开源桌面端 UI 组件库，适用于基于 Fyne v2 的桌面程序（重点适配 15.6" 触摸工控机，1920×1080 / 1366×768），提供统一的视觉令牌、43 个业务组件与多语言支持。

## 特性

- **单包即用**：全部 43 个组件位于同一 `ui` 包（导入路径 `github.com/StevenQCoder/FyneWidget/ui`），构造统一 `ui.NewCy<Name>(ui.Cy<Name>Options{...})`。
- **统一设计令牌**：`CyTheme`（C01）集中提供颜色、字体、字号、圆角、间距与断点令牌，浅色/深色一致切换。
- **默认中文 + 多语言**：内置文案默认简体中文，`ui.SetLocale(ui.LocaleEnUS)` 一键切换英语，无需改组件代码。
- **七层功能域分类**：43 组件按 01 基础～07 业务复合七层分类（见下方清单），同一 `ui` 包内按功能域组织文档。
- **可验证**：每个组件附带 Fyne 测试驱动单元测试，`make check` 一键完成格式、静态检查与测试。
- **AI 就绪**：提供 `llms.txt`、Agent Skills 技能包与 MCP 服务器，供 LLM 按需检索组件 API。

## 环境要求

- Go 1.26 及以上
- Fyne v2.8.5（`go.mod` 声明，组件使用 `CardRadius` 等 v2.8 API）
- 桌面端构建依赖 CGO 及系统图形库；单元测试使用 Fyne 测试驱动，无需图形窗口

> 模块路径为 `github.com/StevenQCoder/FyneWidget`；如实际仓库地址不同，请同步修改 `go.mod` 的 `module` 声明与本文档中的导入路径。

## 快速开始

### 引入组件库

仓库发布到可访问的 Go 模块源后：

```bash
go get github.com/StevenQCoder/FyneWidget@latest
```

本地联调（在业务模块根目录使用 `replace` 指向本仓库）：

```bash
go mod edit -require=github.com/StevenQCoder/FyneWidget@v0.0.0
go mod edit -replace=github.com/StevenQCoder/FyneWidget=../FyneWidget
go mod tidy
```

### 最小示例

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	"github.com/StevenQCoder/FyneWidget/ui"
)

func main() {
	a := app.New()

	// 1) 初始化主题（可选；不设置则组件回退内置默认调色板）
	a.Settings().SetTheme(ui.NewCyTheme(ui.CyThemeOptions{}))

	// 2) 设置语言（默认中文，可省略；切换英文须在构造任何组件之前调用）
	ui.SetLocale(ui.LocaleZhCN)

	// 3) 构造组件
	btn := ui.NewCyButton(ui.CyButtonOptions{
		Text:     "保存",
		Kind:     "primary",
		Size:     "md",
		OnTapped: func() {},
	})

	w := a.NewWindow("示例")
	w.SetContent(container.NewCenter(btn))
	w.Resize(fyne.NewSize(800, 600))
	w.ShowAndRun()
}
```

## 项目结构

```text
.
├── ui/                            # 组件库（单包 ui）：43 组件 + 共享基元 + 多语言 + 测试
├── fyne-components/               # 43 组件「使用说明 / 开发文档」（生成物，分七层目录）
├── site/                          # 文档站：组件说明 + SVG 效果图 + 集成指南
├── ai/                            # AI 能力：Skills 技能包 + MCP 服务器
├── examples/preview/              # 全 43 组件可视化预览程序
├── scripts/                       # 跨平台打包脚本（package.sh）
├── .github/                       # GitHub Actions CI、Issue/PR 模板、Dependabot 配置
├── bin/                           # 构建产物（git 忽略）
├── dist/                          # 打包产物（git 忽略）
├── docs/                          # 文档导航
├── FyneV2-组件需求规格说明书.md   # 需求与设计基线（v1.0，唯一事实源）
├── llms.txt                       # LLMs 上下文入口
├── go.mod / go.sum                # 模块与依赖锁定
├── Makefile                       # 常用开发命令
├── CONTRIBUTING.md                # 贡献指南
├── CODE_OF_CONDUCT.md             # 行为准则
├── SECURITY.md                    # 安全策略
├── LICENSE                        # MIT 许可证
└── README.md
```

## 组件分类与清单（43 项）

| 分层 | 编号 | 组件 |
| --- | --- | --- |
| 01 基础 | C01–C02 | `CyTheme` 主题、`CyIcon` 矢量图标 |
| 02 布局 | C03–C06 | `CyKioskShell` 单屏外壳、`CyRatioGridLayout` 加权网格、`CyCard` 卡片、`CyDivider` 分割线 |
| 03 导航 | C07–C08 | `CyTopBar` 顶栏、`CyAutoStatusPill` 自动状态胶囊 |
| 04 数据展示 | C09–C18 | `CyStatusTag`、`CyStatTile`、`CyProgressBar`、`CyDescriptionGrid`、`CyDescriptionList`、`CyEmpty`、`CyAlert`、`CyDataTable`、`CyAvatar`、`CyQrCode` |
| 05 交互表单 | C19–C29 | `CyButton`、`CyIconButton`、`CyChipGroup`、`CySegmentedTabs`、`CyOptionCardGroup`、`CyOptionButtonGroup`、`CyInput`、`CySelect`、`CySwitch`、`CyDateTrigger`、`CyForm` |
| 06 反馈弹层 | C30–C35 | `CyOverlayHost`、`CyDialog`、`CyConfirmDialog`、`CyChoiceDialog`、`CyCalendarPicker`、`CyToastHost` |
| 07 业务复合 | B01–B08 | `LoginView`、`SelfCheckDialog`、`TasksView`、`DeviceView`、`SettingsView`、`LogsView`、`DetailDialog`、`HelpDialog` |

完整 API、参数表与 SVG 效果图见 [site/components](site/components/README.md)；接口契约、状态与测试用例见 [fyne-components](fyne-components/README.md)。

## 关键约定

- **接口形态**：构造 `ui.NewCy<Name>(ui.Cy<Name>Options) *Cy<Name>`（B 层 `ui.NewB<NN><Name>(ui.B<NN><Name>Options{...})`）；枚举以字符串字面量传入，越界回退默认值、不 panic 并记调试日志。
- **插槽（组合位）**：Fyne 无模板插槽，`Options` 中类型为 `fyne.CanvasObject` 的字段即插槽（`Body`/`Footer`/`HeaderTools`/`Content` 等）。
- **组件层不接后端**：不发起网络/文件/打印 I/O，不读写全局状态；数据经构造参数或 `Set*` 注入，事件只通过回调抛出。
- **线程模型**：UI 结构与属性变更只在主线程；异步回调经 `fyne.Do`（Fyne v2.6+）回投。
- **刷新**：数据变化用 `Set*` 增量刷新，禁止整页重建。

详见 [快速开始 / 业务集成](site/guide/quick-start.md)、[多语言支持](site/guide/i18n.md)、[主题与令牌](site/guide/theme.md)。

## AI 能力

- `llms.txt`（仓库根）——LLMs 上下文入口，索引组件与文档。
- [Agent Skills 技能包](ai/skills/triwin-fyne-widget/SKILL.md)——按需检索 43 组件 API 与用法。
- [MCP 服务器](ai/mcp/README.md)——`list_components` / `get_component` / `search_components` 工具。

## 开发与验证

```bash
make check          # gofmt 检查 + go vet + go test ./...
go test -race ./ui/...   # 竞态检测
make test           # 仅运行单元测试
make preview        # 运行全 43 组件可视化预览（go run ./examples/preview）
make build          # 构建当前平台可执行文件到 bin/
make package        # 构建并封装当前平台安装包到 dist/
make build-all      # 交叉构建 macOS/Ubuntu/Windows 四个目标
make docs-gen       # 重新生成 fyne-components 组件文档
make docs-check     # 组件文档自检
```

跨平台构建、打包与各平台运行/验证要求详见 [docs/preview-build.md](docs/preview-build.md)。CI 在 Linux 上自动运行上述格式检查、`go vet`、单元测试、竞态检测与文档自检（见 [.github/workflows/ci.yml](.github/workflows/ci.yml)）。

## 参与贡献

欢迎参与贡献！提交 Issue 或 Pull Request 前请阅读：

- [贡献指南](CONTRIBUTING.md)：开发环境、校验命令、代码与文档约定、提交流程
- [行为准则](CODE_OF_CONDUCT.md)：社区协作的基本规范
- [安全策略](SECURITY.md)：安全漏洞请通过 GitHub 私下渠道报告，勿公开提交 Issue
- [Issue 模板](.github/ISSUE_TEMPLATE/) 与 [Pull Request 模板](.github/PULL_REQUEST_TEMPLATE.md)

提交 PR 前请确保本地 `make check`、`go test -race ./ui/...` 与文档自检全部通过。

## 文档索引

- [需求与设计基线（规格书 v1.0）](FyneV2-组件需求规格说明书.md)
- [组件文档总览（43 组件双文档）](fyne-components/README.md)
- [组件说明 + SVG 效果图](site/components/README.md)
- [快速开始 / 业务集成](site/guide/quick-start.md)
- [跨平台预览程序构建与运行](docs/preview-build.md)
- [文档导航](docs/README.md)

## 版本与兼容性

遵循语义化版本；当前处于 `v0.x` 阶段。对公开 API 的破坏性变更会提升次版本号并标注迁移方式；新增能力优先通过新增构造函数、选项或 setter 实现。组件库最低依赖 Fyne v2.8.x，升级最低 Fyne 版本时会同步更新 `go.mod` 与本文档。

## 许可证

本项目代码以 [MIT 许可证](LICENSE) 发布，Copyright (c) 2026 TriwinFyneWidget contributors。

仓库内嵌的第三方字体遵循其各自许可证，许可证文件随字体一并分发于 `ui/assets/fonts/`：

- **Noto Sans SC**：SIL Open Font License 1.1，见 [ui/assets/fonts/OFL-NotoSansSC.txt](ui/assets/fonts/OFL-NotoSansSC.txt)
- **DejaVu Sans Mono**：Bitstream Vera / DejaVu 许可证，见 [ui/assets/fonts/LICENSE-DejaVuSansMono.txt](ui/assets/fonts/LICENSE-DejaVuSansMono.txt)

提交贡献即表示同意以 MIT 许可证授权你的贡献，详见 [贡献指南](CONTRIBUTING.md)。
