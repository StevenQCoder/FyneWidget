# TriwinFyneWidget

基于 [Fyne v2](https://fyne.io/) 的可复用桌面端 UI 组件库，面向 Triwin 体系内基于 Fyne v2 开发的桌面程序，提供统一的视觉令牌与常用业务组件。

## 特性

- **开箱即用**：所有组件均返回标准 Fyne 对象或实现 `fyne.Widget`，可直接放入任意容器与布局。
- **统一设计令牌**：`theme` 包提供品牌语义色、语义色调（`Tone`）与透明度工具，支持浅色/深色主题自动适配。
- **语义化组件分类**：按 `button`、`display`、`input`、`feedback`、`layout`、`navigation` 分类，目录清晰、易于查找与维护。
- **主题可覆盖**：默认遵循应用当前 Fyne 主题；可通过 `theme.New()` / `theme.NewWithPalette(...)` 一键切换品牌调色板。
- **可验证**：每个组件附带基于 Fyne 测试驱动的单元测试，`make check` 一键完成格式、静态检查与测试。
- **可扩展**：提供完整的[架构说明](docs/architecture.md)、[组件手册](docs/components.md) 与[新增组件规范](docs/extension-guide.md)。

## 环境要求

- Go 1.22 及以上
- Fyne v2.8.4（`go.mod` 中声明，组件使用了 `CardRadius` 等 v2.8 API）
- 桌面端构建依赖 CGO 及系统图形库，具体参考 Fyne 官方文档；单元测试使用 Fyne 测试驱动，无需启动图形窗口

> 模块路径当前为 `github.com/triwin/TriwinFyneWidget`，如实际 Git 仓库地址不同，请同步修改 `go.mod` 的 `module` 声明与本文档中的导入路径。

## 快速开始

### 在业务应用中引用

仓库发布到可访问的 Go 模块源后：

```bash
go get github.com/triwin/TriwinFyneWidget@latest
```

本地联调时，可在业务应用模块根目录使用 `replace` 指向本仓库：

```bash
go mod edit -require=github.com/triwin/TriwinFyneWidget@v0.0.0
go mod edit -replace=github.com/triwin/TriwinFyneWidget=../TriwinFyneWidget
go mod tidy
```

### 最小示例

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	tritheme "github.com/triwin/TriwinFyneWidget/theme"
	"github.com/triwin/TriwinFyneWidget/widget/button"
	"github.com/triwin/TriwinFyneWidget/widget/display"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(tritheme.New())

	card := display.NewCard(
		"欢迎使用 TriwinFyneWidget",
		"基于 Fyne v2 的可复用桌面端组件库",
		container.NewVBox(
			widget.NewLabel("这是一个卡片组件示例。"),
			container.NewHBox(
				button.Primary("确定", func() {}),
				button.Secondary("取消", func() {}),
			),
		),
	)

	w := a.NewWindow("组件库示例")
	w.SetContent(container.NewPadded(container.NewVBox(card)))
	w.Resize(fyne.NewSize(560, 320))
	w.ShowAndRun()
}
```

## 项目结构

```text
.
├── theme/                 # 基础层：设计令牌、语义色 Tone、品牌主题
├── widget/                # 组件层，按语义分类组织
│   ├── button/            # 按钮类：语义化按钮构造器与选项
│   ├── display/           # 展示类：Card、Tag
│   ├── input/             # 输入类：FormField、SearchEntry
│   ├── feedback/          # 反馈类：Banner、EmptyState
│   ├── layout/            # 布局类：FlowLayout（流式布局）
│   └── navigation/        # 导航类：Breadcrumb
├── examples/
│   └── showcase/          # 全组件演示程序（可直接运行）
├── docs/
│   ├── architecture.md    # 架构、分类职责与目录组织规范
│   ├── components.md      # 组件 API 手册
│   └── extension-guide.md # 新增/扩展组件的规范与检查清单
├── go.mod / go.sum        # 模块与依赖锁定
├── Makefile               # 常用开发命令
└── README.md
```

## 组件分类与清单

| 分类 | 目录 | 组件 | 说明 |
| --- | --- | --- | --- |
| 主题基础 | `theme` | `New`、`NewWithPalette`、`Palette`、`Tone`、`ToneColor`、`ToneBackground`、`WithAlpha` | 品牌语义色、语义色调与颜色工具 |
| 按钮类 | `widget/button` | `Primary`、`Secondary`、`Subtle`、`Success`、`Warning`、`Danger`，选项 `WithIcon`、`WithAlignment`、`WithDisabled` | 语义化构造器，返回原生 `*widget.Button` |
| 展示类 | `widget/display` | `Card`、`Tag` | 带操作区的卡片容器、胶囊状态标签 |
| 输入类 | `widget/input` | `FormField`、`SearchEntry` | 标签/帮助/错误提示包装、搜索输入框 |
| 反馈类 | `widget/feedback` | `Banner`、`EmptyState` | 内联反馈横幅、空状态引导 |
| 布局类 | `widget/layout` | `FlowLayout` | 自动换行布局，支持自定义间距与行对齐 |
| 导航类 | `widget/navigation` | `Breadcrumb` | 可点击面包屑路径 |

各组件签名、行为与示例见 [docs/components.md](docs/components.md)。

## 使用要点

- **启用品牌主题**：`app.Settings().SetTheme(tritheme.New())`；如需自定义语义色，使用 `tritheme.NewWithPalette(...)`。
- **按需导入**：组件按分类分包，只导入用到的包即可；所有组件均不依赖具体窗口或业务状态。
- **包名冲突提示**：`widget/layout` 的包名为 `layout`，与 `fyne.io/fyne/v2/layout` 同名，同时使用时请为其中一个起别名：
  ```go
  import (
      fynelayout "fyne.io/fyne/v2/layout"
      flowlayout "github.com/triwin/TriwinFyneWidget/widget/layout"
  )
  ```
- **布局尺寸**：`FlowLayout` 与 Fyne 内置 `RowWrapLayout` 类似，会自动换行；它额外支持自定义行/列间距与行内水平对齐。

## 开发与验证

```bash
make check          # gofmt 检查 + go vet + go test ./...
make test           # 仅运行单元测试
make build-example  # 编译演示程序到 bin/showcase
make run            # 直接运行全组件演示程序
```

## 扩展新组件

新增组件前请阅读 [docs/extension-guide.md](docs/extension-guide.md)，核心约定：

1. 优先归入现有分类；确需新分类时新建 `widget/<category>/` 并补充 `doc.go`。
2. 每个分类一个 Go 包，每个组件一个实现文件，测试与实现同包。
3. 组件状态使用未导出字段 + `SetXxx` 方法，变更后调用 `Refresh()`；颜色/尺寸统一取自主题令牌，禁止硬编码业务色值。
4. 同步更新组件测试、`docs/components.md`、README 组件清单与 `examples/showcase`。
5. 提交前执行 `make check`。

## 文档索引

- [架构与目录组织](docs/architecture.md)
- [组件 API 手册](docs/components.md)
- [扩展规范与检查清单](docs/extension-guide.md)
- [文档总导航（含 Fyne v2 组件文档基线）](docs/README.md)
- [Fyne v2 组件文档总览（`fyne-components/`）](fyne-components/README.md)

## 版本与兼容性

遵循语义化版本；当前处于 `v0.x` 初始阶段。对公开 API 的破坏性变更会提升次版本号并在变更说明中标注迁移方式；新增能力优先通过新增构造函数、选项或 setter 实现。组件库最低依赖 Fyne v2.8.x，升级最低 Fyne 版本时会同步更新 `go.mod` 与本文档。
