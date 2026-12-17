# C02 · CyIcon 矢量图标 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C02` |
| 组件名称 | `CyIcon`（矢量图标） | 所属分层 | 01 基础（`01-basic`） |
| 对应 Element Plus | `el-icon`（Icon） | 实现文件 | `ui/cy_icon.go` |
| 规格基线 | 规格书 v1.0 §5 C02 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C02-CyIcon-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C02 `CyIcon` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C02-CyIcon-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：全应用唯一的矢量图标组件：内置 32 个 24×24 线性图标（`stroke-width 1.8`，圆头圆角），按「名称 + 尺寸 + 颜色 + 线宽」从 SVG 模板生成并按 `name|hex|stroke` 缓存为 `fyne.StaticResource`，用于卡片标题、按钮内容、弹层图标块与空态插图。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（SVG 模板解析/着色、资源缓存、并发安全） · **DEMO 锚点**：`index.html` 1–44 行 SVG sprite（32 symbol）；`app.js` `icon()` 与 `render*` 调用

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_icon.go           # C02 实现：`CyIcon`、SVG 模板着色、静态资源缓存、`SetName/SetColor/SetStroke/SetSize`
├── cy_icon_test.go      # C02 测试：TC-C02-xx + 可选黄金截图
├── ui/cy_icons_data.go（建议）  # `go:embed` 的 32 个图标源（内嵌字符串或 embed 目录）；路径与格式实现阶段确定【待确认】
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_icon.go` | 是 | `CyIcon`、SVG 模板着色、静态资源缓存、`SetName/SetColor/SetStroke/SetSize` |
| `ui/cy_icon_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_icons_data.go（建议）` | 按需 | `go:embed` 的 32 个图标源（内嵌字符串或 embed 目录）；路径与格式实现阶段确定【待确认】 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`fyne.io/fyne/v2/canvas`、`image/color`、`strings`、`sync`（缓存） | 业务包；C19/C20/C05 等其它组件（图标不得反向依赖使用者）；网络与磁盘（图标必须在编译期嵌入） |

## 4. 接口设计

```go
func NewCyIcon(name string, size float32, c color.Color) *CyIcon // 默认 StrokeWidth 1.8
func (i *CyIcon) SetName(name string)                            // §C02 的 32 个图标名；表外回退 info 并记调试日志
func (i *CyIcon) SetColor(c color.Color)
func (i *CyIcon) SetStroke(w float32) // 1.5–2.2
func (i *CyIcon) SetSize(size float32) // 11–32
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C02-CyIcon-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 缓存键至少包含 `name|hex|stroke`（规格 §5 实现要点）；缓存需并发安全但只在主线程写入渲染资源。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetName/SetSize/SetColor` 触发重建资源与重绘；表外图标名统一回退 `info` 并输出调试日志，不渲染空白；禁用态透明度由父组件统一乘 0.42，不在本组件内。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- `SetName/SetColor/SetStroke/SetSize` 只在值变化时使旧资源失效并重绘，无独立状态机。
- 同一缓存键的资源全局复用；测试需要隔离缓存时通过包内 `resetIconCache()`（测试辅助，非公开）。

**实现要点（规格 §5 原文，开发依据）**：

内置 32 份 SVG 模板字符串；生成 key=`name|hex(color)|stroke`；把 `currentColor` 与 `stroke-width` 替换后 `fyne.NewStaticResource` 缓存；用 `canvas.NewImageFromResource`（`ImageFillContain`）放入 `container.NewGridWrap(fyne.NewSize(Size,Size), img)`；`barcode` 的 6 条竖线用 `M3 5v14…` 模板已含，宽度取 `StrokeWidth=2`。

## 6. 样式规范

- SVG 视图盒 24×24，`fill:none`、`stroke-linecap:round`、`stroke-linejoin:round`；默认线宽 1.8（规格与 DEMO `.svg-sprite` 一致）。
- 尺寸映射（规格 §5 使用说明）：卡片标题 17（紧凑 15）、顶栏按钮内 21（紧凑 19）、历史重打 18、退出登录 19、弹层图标块 30、登录二维码方式图标 19、提示条图标 16、Toast 图标 19。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

占位严格 `Size×Size`；不参与弹性伸缩；不被父容器裁剪时图标完整显示；不旋转（无 loading 旋转需求）。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 图标本身无文本、不可聚焦；当它单独承载信息时（无相邻文字），使用它的组件必须为该控件设置语义（如 C20 的 `A11yLabel`）。
- 不依赖颜色传达状态：图标旁应有文字或该图标本身语义明确（如 `check` 配「已打印」）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C02-01` | 功能 | Given 名称 `"printer"`、尺寸 18、主色 When `NewCyIcon` 并取 `MinSize()` | 返回 `18×18`，且缓存中存在对应资源 |
| `TC-C02-02` | 回归 | Given 32 个内置名称 When 逐个构造 | 全部成功且无回退告警；图标列表与 §5 C02 名称表一一对应 |
| `TC-C02-03` | 边界 | Given 表外名称 `"not-exist"` When 构造 | 不 panic，回退 `info` 并输出一次调试日志 |
| `TC-C02-04` | 状态 | Given 已构造图标 When `SetColor(red)` 后再 `SetColor(red)` | 第二次不触发重绘（值未变化）；换色后缓存新增一项 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 32 个图标名与规格 §5 列表一致，缺任一即不通过。
[ ] `stroke="currentColor"` 不出现在最终资源中：每个资源都是具体颜色值。
[ ] 同一 `name|hex|stroke` 连续构造 1000 次不新增长期缓存项（命中缓存）。
[ ] 改色、改尺寸或改线宽后 `MinSize` 与绘制同步更新，无残留旧图。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C02 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 图标源文件组织（`go:embed` 目录、命名、默认线宽是否统一 1.8） | 文档按「32 个 24×24 SVG 模板、编译期嵌入」约定；路径实现阶段确认（TBD-04） |
| 2 | 表外图标名的回退策略（回退 `info` 还是空白） | 默认回退 `info` + 调试日志，可评审调整 |
