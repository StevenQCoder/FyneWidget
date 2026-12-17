# 架构与目录组织

## 设计目标

1. **可复用**：组件不绑定具体窗口、全局状态或业务逻辑，可直接被多个桌面端程序引用。
2. **组合优先**：在 Fyne 原生控件之上做组合与约束，而不是重写渲染与交互；保证键盘、焦点、可访问性等原生能力不丢失。
3. **主题一致**：颜色、字号、间距、圆角优先来自 Fyne 主题令牌或本库 `theme` 包，确保浅色/深色以及后续品牌主题统一切换。
4. **简单可维护**：一个分类一个包、一个组件一个文件；避免过度抽象与碎片化拆分。

## 分层结构

```text
业务桌面应用（调用方）
        │  按需导入 widget/<category>
        ▼
widget/<category>        组件层：按钮、展示、输入、反馈、布局、导航
        │  仅依赖
        ▼
theme                    基础层：调色板、语义色 Tone、主题覆盖、颜色工具
        │  仅依赖
        ▼
fyne.io/fyne/v2          Fyne 原生控件、容器、布局、主题与测试驱动
```

依赖规则：

- `theme` 是最底层，**不得**导入任何 `widget/...` 包或 `examples/...`。
- `widget/<category>` 之间**禁止**互相导入，避免循环依赖与隐式耦合；确需共享的公开令牌放到 `theme`。
- 仅作为实现细节、不对外暴露的共享代码可放入 `internal/`（当前暂无需要；出现后按需创建，不要提前建空包）。
- `examples/...` 只依赖公开包，用于演示与集成验证，不得被库代码反向依赖。
- 第三方依赖仅限 Fyne v2 与 Go 标准库；引入新依赖前需要单独评审。

## 组件分类

| 分类 | 目录 | 职责 | 当前组件 | 后续扩展示例 |
| --- | --- | --- | --- | --- |
| 主题基础 | `theme` | 设计令牌、语义色调、主题覆盖 | `Tone`、`Palette`、`New`、`NewWithPalette`、`ToneColor`、`ToneBackground`、`WithAlpha` | 扩展字体/间距令牌、更多语义色 |
| 按钮类 | `widget/button` | 操作触发与按钮语义 | `Primary`、`Secondary`、`Subtle`、`Success`、`Warning`、`Danger`、`Option` | `LoadingButton`、`SplitButton` |
| 展示类 | `widget/display` | 信息组织与状态呈现 | `Card`、`Tag` | `Badge`、`Stat`、`Divider` |
| 输入类 | `widget/input` | 表单与查询输入 | `FormField`、`SearchEntry` | `NumberField`、`PasswordField` |
| 反馈类 | `widget/feedback` | 状态通知与空状态引导 | `Banner`、`EmptyState` | `Toast`、`LoadingOverlay` |
| 布局类 | `widget/layout` | 容器布局算法 | `FlowLayout` | `ResponsiveLayout`、`AspectLayout` |
| 导航类 | `widget/navigation` | 层级与路径导航 | `Breadcrumb` | `Steps`、`SideNav` |

分类判断原则：

- 以**用户交互语义**分类，而不是以底层控件类型分类。例如同样是 `widget.Button`，按主次/危险语义归入 `button`；搜索框的清除按钮属于 `input` 内部实现，不单独放入 `button`。
- 新组件优先放入现有分类；只有职责明显不同且无法自然归入时才新增分类。
- 分类名使用小写单数名词（`navigation` 等集合概念除外），与目录名一致。

## 目录组织方式

```text
widget/
└── display/
    ├── doc.go          # 包文档（分类职责与导入提示）
    ├── card.go         # 单个组件实现
    ├── tag.go
    └── display_test.go # 与实现同包的测试（按组件拆分或按包聚合均可）
```

约定：

1. **一个分类一个 Go 包**：便于按需导入，也避免每个组件一个极碎小包；分类内通过文件拆分组件。
2. **一个组件一个实现文件**：文件名使用小写蛇形/单词（`card.go`、`search.go`），该组件的类型、选项、渲染器放在同一文件；公共辅助函数可在包内单独文件。
3. **`doc.go`**：每个包必须有包级文档，说明分类职责；跨包同名冲突（如 `layout`）在包文档与 README 中提示别名用法。
4. **测试同包**：测试文件与实现同目录同包名，优先通过公开行为断言（`MinSize`、setter 效果、回调触发），必要时可直接验证渲染器内部状态。
5. **示例集中**：跨组件的综合演示放在 `examples/showcase`，不散落在各包内；组件的简短用法写在 Go doc 与 `docs/components.md`。

## 组件实现模式

本库存在两种实现形态，按复杂度选择：

| 形态 | 适用场景 | 例子 | 要点 |
| --- | --- | --- | --- |
| 构造器封装 | 仅需预设 Fyne 原生控件属性，无需新渲染逻辑 | `widget/button` | 返回原生控件，复用原生行为，附加 `Option` 配置 |
| 自定义 Widget | 需要组合多个对象、响应主题重新绘制或维护可变状态 | `Card`、`Tag`、`Banner`、`EmptyState`、`FormField`、`SearchEntry`、`Breadcrumb` | 嵌入 `widget.BaseWidget`，构造函数调用 `ExtendBaseWidget`，实现 `CreateRenderer` 与完整渲染器接口 |

自定义 Widget 的内部约定：

- 可变状态字段全部未导出，通过 `SetXxx` 方法修改并在修改后调用 `Refresh()`。
- 需要重新创建内部对象树时，在渲染器 `Refresh()` 中更新根容器的 `Objects` 并调用 `root.Refresh()`，保证布局按当前尺寸重新执行。
- 渲染器 `Layout` 只做布局，不调用 `Refresh`；`MinSize` 委托根对象；`Objects` 返回稳定的根对象切片。
- 不在组件中保存 `fyne.App` / `fyne.Window` 引用，不启动 goroutine，不写包级全局变量。

## 主题与语义色

- 组件不直接写死颜色字面量（透明色除外），统一通过 `fyne.io/fyne/v2/theme` 的 `Color(name)` / `Size(name)` 或本库 `theme.ToneColor` / `theme.ToneBackground` 取值。
- `theme.Tone` 提供五种语义：`ToneNeutral`、`TonePrimary`、`ToneSuccess`、`ToneWarning`、`ToneDanger`，被 `Tag`、`Banner` 等状态类组件复用，避免各分类各自定义一套状态色。
- `theme.New()` 覆盖 Fyne 主题的主色、成功色、警告色与错误色；组件只读取主题颜色名称，因此会自动跟随浅色/深色变体与自定义调色板。
- 圆角、内边距等尺寸优先使用 `SizeNameCardRadius`、`SizeNameInputRadius`、`SizeNamePadding`、`SizeNameInnerPadding` 等主题尺寸名称。

## 变更边界

- 对外公开的类型、函数、字段、常量属于公共 API；破坏性修改遵循语义化版本并在文档中给出迁移说明。
- 未导出字段与渲染器实现属于内部细节，可随重构调整，但必须由测试覆盖其可观察行为。
- 新增分类或改变目录结构时，需要同步更新本文件、`README.md`、`docs/components.md` 与 `docs/extension-guide.md`。
