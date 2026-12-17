# C01 · CyTheme 主题（设计令牌） — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C01` |
| 组件名称 | `CyTheme`（主题） | 所属分层 | 01 基础（`01-basic`） |
| 对应 Element Plus | `el-config-provider`（ConfigProvider） | 实现文件 | `ui/cy_theme.go` |
| 规格基线 | 规格书 v1.0 §5 C01 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C01-CyTheme-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C01 `CyTheme` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C01-CyTheme-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：全局主题对象：把 §1.3 的颜色 / 字体 / 字号 / 断点令牌封装为 `fyne.Theme` 实现，供全部 Cy 组件统一取色、取字与判定档位；是唯一允许集中声明原始色值的地方。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低（令牌映射完整性 + 字体嵌入） · **DEMO 锚点**：`styles.css :root` 1–16 行、断点 270/274/687/705/856/892 行

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_theme.go          # C01 实现：`CyTheme`、`CyThemeOptions`、`CyPalette`；实现 `fyne.Theme`
├── cy_theme_test.go     # C01 测试：TC-C01-xx + 可选黄金截图
├── ui/cy_theme_tokens.go（建议）  # `DefaultCyPalette()` 与 `ThemeColorName → 令牌` 映射表（§1.3）；文件名实现阶段确定【待确认】
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_theme.go` | 是 | `CyTheme`、`CyThemeOptions`、`CyPalette`；实现 `fyne.Theme` |
| `ui/cy_theme_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_theme_tokens.go（建议）` | 按需 | `DefaultCyPalette()` 与 `ThemeColorName → 令牌` 映射表（§1.3）；文件名实现阶段确定【待确认】 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`（`Theme`、`ThemeVariant`、`ThemeColorName`、`ThemeSizeName`、`TextStyle`、`Resource`）；标准库 `image/color`、`embed` | 任何业务包（controller / store / service）、任何具体 Cy 组件（主题不反向依赖组件）、网络与文件 I/O |

## 4. 接口设计

```go
func NewCyTheme(o CyThemeOptions) *CyTheme
func (t *CyTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color
func (t *CyTheme) Font(s fyne.TextStyle) fyne.Resource
func (t *CyTheme) Icon(n fyne.ThemeIconName) fyne.Resource
func (t *CyTheme) Size(n fyne.ThemeSizeName) float32
func (t *CyTheme) Breakpoint() Breakpoint
func (t *CyTheme) SetCompact(compact bool) // 由控制器在 C04.OnBreakpoint 回调中调用
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C01-CyTheme-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `CyTheme` 必须满足 `var _ fyne.Theme = (*CyTheme)(nil)`；令牌常量表放同包 `cy_theme_tokens.go`（建议，见 §2）。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetCompact(bool)`/`SetBreakpoint` 后触发所有已注册组件 `Refresh()`（通过主题的监听列表广播，需防重入）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 主题对象构造后按只读使用；`Color/Font/Size/Icon` 不得返回 nil（未知 ColorName 返回稳定中性色，未知字体回退到 `FontRegular`）。
- 宽屏档位由外部控制器在 `C04.OnBreakpoint` 回调中切换；主题本身不监听窗口事件。

**实现要点（规格 §5 原文，开发依据）**：

`CyTheme` 结构体持有令牌；为自定义组件提供包级 `TokenColor(t Token) color.Color`（读取 `app.Settings().Theme()` 断言为 `*CyTheme` 失败则回退内置表），避免把颜色硬编码在组件内部。

## 6. 样式规范

- 令牌值逐项对应 `styles.css :root`（规格 §1.3 表）：`bg #f4f6fa`、`surface #ffffff`、`border #e5e9f0`、`text #1a2434`、`primary #2563eb`、`bar #111a2b` 等 21 项。
- `Color(ThemeColorName)` 映射：Background→`bg`、Foreground→`text`、Button→`primary`、InputBackground/InputBorder→透明或 `surface`（C25 自绘外框，见 C25 规格）、Separator→`border`、ScrollBar→`#c9d3e2`、PlaceHolder→`text3` 等。
- `Size(ThemeSizeName)` 映射按 §1.3 字号令牌：Text 14、SubText 12.5、Caption 11.5、Heading 19、Padding 12、InnerPadding 8、InputBorder 1、ScrollBar 9、InlineIcon 18。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

必须使用浅色变体（`theme.VariantLight`）；不实现深色主题。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 主题是全局对比度的唯一来源：正文与背景对比度 ≥4.5:1；修改 `Palette` 后必须重跑对比度检查并全部通过。
- 状态色不能是唯一区分手段：同色系令牌还需配合文字或图标（各组件规格已内置双编码）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C01-01` | 功能 | Given 默认调色板 When `NewCyTheme(...)` 后读取 `Color(Background)/Color(Foreground)/Color(Primary)` | 依次得到 `#f4f6fa` / `#1a2434` / `#2563eb`，与 §1.3 一致 |
| `TC-C01-02` | 边界 | Given `CyThemeOptions{}` 零值 When 构造主题 | 自动使用 `DefaultCyPalette()` 与内嵌字体，不 panic |
| `TC-C01-03` | 状态 | Given 宽屏主题 When 调用 `SetCompact(true)` 并读取 `Breakpoint()` / `Size(Text)` | 断点变为 `compact`，字号随 `BaseScale=13.5` 生效 |
| `TC-C01-04` | 功能 | Given `FontBold` 为空 When 请求 `TextStyle{Bold:true}` 的字体 | 回退到 `FontRegular`，不返回 nil |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] §1.3 的全部颜色令牌可经 `Color()` 取到且取值与表一致；`Background/Foreground/Button/InputBorder/Separator` 等映射与 §1.3 说明一致。
[ ] 三套字体资源非 nil，中文标题「创盈云枢 · 云印控制台」与数字「0123456789」渲染无缺字。
[ ] `BaseScale` 三档与 `Compact` 切换后，C07 顶栏 / C05 卡头等字号与 §1.4 紧凑规则一致。
[ ] 组件内不存在业务逻辑或 controller/store 引用（依赖检查通过）。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C01 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 运行时热切换主题未在规格中定义 | 默认仅启动时 `SetTheme` 一次；确需运行时切换时另立需求并补规格 |
| 2 | `SetCompact` 的最终签名与行为归属（主题自身或控制器） | 按「主题提供 `SetCompact`，控制器调用」实现，冻结前确认 |
