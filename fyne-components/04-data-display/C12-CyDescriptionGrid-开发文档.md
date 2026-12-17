# C12 · CyDescriptionGrid 键值网格 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C12` |
| 组件名称 | `CyDescriptionGrid`（键值网格） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-descriptions`（`column` / `border` / `direction`） | 实现文件 | `ui/cy_desc_grid.go` |
| 规格基线 | 规格书 v1.0 §5 C12 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C12-CyDescriptionGrid-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C12 `CyDescriptionGrid` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C12-CyDescriptionGrid-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：多列键值网格：把同一分区内的若干「标签/值」按列排布并允许跨列，用于详情弹窗各分区、系统信息卡各子区（2/4/6 格）、默认打印机 6 格与弹层摘要块；支持 `boxed`（独立小格）与 `grid` 两种外观及 `compact` 紧凑档。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（多列排版、跨列、行高对齐、MinSize 计算） · **DEMO 锚点**：`index.html` 系统信息 `#sysInfoArea`；`app.js` `detailHTML` 的 `dt-kv`、`renderSysInfo`、`renderSettings` 的 `def-grid`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_desc_grid.go      # C12 实现：`CyDescriptionGrid`、`CyDescriptionGridOptions`、多列排版与 `SetColumns/SetItems`
├── cy_desc_grid_test.go  # C12 测试：TC-C12-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_desc_grid.go` | 是 | `CyDescriptionGrid`、`CyDescriptionGridOptions`、多列排版与 `SetColumns/SetItems` |
| `ui/cy_desc_grid_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`；C01 令牌 | 业务包；数据格式化（调用方负责）；C04（网格自身按列排版） |

## 4. 接口设计

```go
func NewCyDescriptionGrid(o CyDescriptionGridOptions) *CyDescriptionGrid
func (g *CyDescriptionGrid) SetItems(items []DescItem)
func (g *CyDescriptionGrid) SetColumns(n int)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C12-CyDescriptionGrid-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `SetColumns` / `SetItems` 的签名与条目类型名未列入附录 A，见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetItems(items []DescItem)`、`SetColumns(n int)` 重绘；无交互态。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无状态；`Columns`/`Items`/`Size` 变化后重排并重算 `MinSize`（宽度按每列最大项、高度按行累加）。
- 行高按该行最高小格确定（boxed 时等高对齐）；`Span` 项跨列后其高度计入所在行。

**实现要点（规格 §5 原文，开发依据）**：

自定义布局 `cySpanGridLayout`（支持 `Span` 与 gap），或按行拆分子 `GridLayout`；单元格为自绘圆角块 + 两段 `canvas.Text`（值标签 13 粗；`Mono=true` 用等宽字体 12.5/12 常规），按宽度 `Wrapping=fyne.TextWrapBreak` 计算高度。

## 6. 样式规范

- boxed 小格：底 `surface2`、1px `border`、圆角 8、内边距约 7×9（compact 6×8）；标签 11px `text3`、值 12.5px `text` 粗（compact 12）。
- grid 风格：无底色与边框，标签/值排成两列，行距 6；`Mono` 值使用等宽字体。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

网格宽度撑满；每格最小高 = 上下内边距 + 两行文本；通栏格占满整行；`boxed` 圆角 8、内边距 8×10（系统）/8×10（详情）/12×14（grid）；值换行（`word-break: break-all` 等价：按字符换行），不省略。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 条目按 Items 顺序逐格阅读（标签 → 值）；`Span` 项保持原位置顺序。
- 值颜色（`Tone`）不得作为唯一状态表达，需配合文字含义（如「在线 · 就绪」）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C12-01` | 功能 | Given `Columns:2`、5 个 Items（含 1 个 `Span:2`）When 布局 | 共 3 行：跨列项独占一行，其余两行各两格；无重叠、无越界 |
| `TC-C12-02` | 状态 | Given `Columns:3` When `SetColumns(2)` | 重排为 2 列；`MinSize` 宽度按 2 列重算 |
| `TC-C12-03` | 边界 | Given `Span:9` 或 `Columns:0` When 构造 | `Columns` 归 1、`Span` 归 1，记调试日志，不 panic |
| `TC-C12-04` | 视觉 | Given `Mono:true` 的值 When 绘制 | 使用主题等宽字体（`theme.Font(Monospace)`） |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] boxed/grid 两种外观与 compact 密度符合 §5 C12；列数 1–6、Span 生效且不越界。
[ ] 每个小格标签/值顺序正确；空值显示「—」（由调用方保证）。
[ ] `SetColumns/SetItems` 生效且不重建网格对象。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C12 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 条目类型名（如 `DescItem`）与 `SetItems` 参数类型未冻结 | 数据侧按 §5 字段 `{Label, Value, Mono, Span, Tone}` 组织；类型名实现前补录附录 A |
