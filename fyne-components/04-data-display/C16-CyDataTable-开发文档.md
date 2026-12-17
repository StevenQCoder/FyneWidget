# C16 · CyDataTable 数据表格 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C16` |
| 组件名称 | `CyDataTable`（数据表格） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-table` + `el-table-column`（含自定义列 / 操作列插槽） | 实现文件 | `ui/cy_data_table.go` |
| 规格基线 | 规格书 v1.0 §5 C16 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C16-CyDataTable-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C16 `CyDataTable` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C16-CyDataTable-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：触摸友好的数据表格：固定表头 + 可滚动行区（非虚拟化），行高 ≥42；支持列宽/权重/对齐、`Dense` 紧凑、首行高亮（优先）、行内操作（单元格内放 C19/C20 等任意组件）、整行点击与空态。用于发货任务、打印队列、历史记录、CUPS 队列、详情产品明细、日志查询结果与操作日志 7 处。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（自绘表头 + 滚动 + 行命中 + 列宽算法 + 富单元格） · **DEMO 锚点**：`index.html` 各表容器；`app.js` `renderShipments`/`renderQueue`/`renderHistory`/`renderDevice`（CUPS）/`detailHTML`/`renderQueryResult`/`renderOpLogs`；`styles.css` 221–236 行 `.tbl`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_data_table.go     # C16 实现：`CyDataTable`、`CyDataTableOptions`、列宽算法、`cyTableRow`（`Tappable`）、表头/滚动/空态
├── cy_data_table_test.go  # C16 测试：TC-C16-xx + 可选黄金截图
├── ui/cy_data_table_renderer.go  # 可选拆分：渲染器、cyTableRow/cyTableBody 与单元格绘制（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_data_table.go` | 是 | `CyDataTable`、`CyDataTableOptions`、列宽算法、`cyTableRow`（`Tappable`）、表头/滚动/空态 |
| `ui/cy_data_table_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_data_table_renderer.go` | 按需 | 可选拆分：渲染器、cyTableRow/cyTableBody 与单元格绘制（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`container`、`canvas`、`layout`、`widget`（仅 `BaseWidget`/滚动）、`theme`；C01 令牌、C02、C14 | 业务包；C09/C19/C20 等单元格内容组件（由调用方构造后以 `Cells` 注入，表格只做命中测试与布局） |

## 4. 接口设计

```go
func NewCyDataTable(o CyDataTableOptions) *CyDataTable
func (t *CyDataTable) SetRows(rows []TableRow) // 超过 100 行仅告警并全量渲染，不截断
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C16-CyDataTable-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `SetRows` 的行类型/签名与 `Column`/`Row` 结构名未全部列入附录 A，见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetRows` 重建行容器（保持滚动位置或默认置顶，由调用方 `ScrollToTop` 决定）；空行集合 → 渲染 `EmptyView`；行按压态 `#e6f0ff` 约 120ms 后触发 `OnRowTapped`；行高随单元格内容（`Max(MinHeight, 内容最小高)`）；`Rows[i].Highlight` 切换首行底色。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：滚动偏移、高亮行索引、当前按压行；数据变化走 `SetRows` 并重置滚动到顶部（调用方可选保留）。
- 命中顺序：单元格子控件（若实现 `Tappable`）→ 行容器（`cyTableRow` 实现 `Tappable`）→ 无人处理则忽略。行点击回调只带 `ID`，不带行列号。
- 表头独立绘制在滚动区之上；滚动时只 `Move` 行区偏移并重绘可见部分（非虚拟化，行数多时性能下降见 R6）。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyTableRow` 实现 `fyne.Tappable`（按下变色由 Renderer 绘制圆角 0 行底）；行布局 `cyColumnsLayout`（实现 `Layout/MinSize`，与 C04 同文件）；表头同布局；单元格辅助函数（内部非导出）：`cyCellLine(主文, 主样式, 副文)` 生成两行文本组（主 13.5/12.5 粗，副 12/11.5 `text3`，主/副均可等宽、可省略）、`cyIndexBadge(n, first)` 生成 30×28 圆角 7 序号块（首行琥珀底、其余灰蓝底）、`cyActionRow(buttons...)` 右对齐间距 8。

## 6. 样式规范

- 表头：底 `surface2`、下边 1px `border`、文字 12px 粗 `text3`、左对齐（数字列右对齐），高 34。
- 行：底白、下边 1px `#eef1f6`；高亮行浅主色底（`primary-soft` 级）；单元格内主行 13px `text`（粗/等宽可配）、副行 11.5px `text3`。
- `Dense` 行内边距 7×10（Compact 6×6）、字号 11.5–12.5；非 dense 行内边距 9×14。
- 滚动条宽 9、滑块 `#c9d3e2` 圆角 9；表格外圆角随卡片（不单独加边框）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

外层 VBox = 表头（固定高，不滚动，底边框 1px `border`，底 `surface2`）+ `Scroll` 包裹 VBox 行；表格撑满父宽；列宽算法：`avail = width`；先分配固定宽列（若总固定宽 > width，则固定列按比例压缩，最小 32）；余下按 `Weight` 分配；每列内部按 `Align` 对齐，左右内边距按 `Dense/紧凑`；行底边框 1px `#eef1f6`（末行无）；行数 >100 输出告警（不虚拟化）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- `A11yLabel` 为表格整体摘要（如「已接收发货任务，共 8 条」）；行内按钮自身带 `A11yLabel`。
- 行高 ≥42，行内操作按钮 ≥38×38 且位于独立列；行点击与按钮点击命中区域不重叠。
- 状态列使用 C09（颜色 + 文字双编码），不得只以行底色表达状态。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C16-01` | 功能 | Given 4 列（含 1 个权重列）与 8 行 When 宽 600 布局 | 固定列宽按 Width；权重列占剩余宽度；行高 ≥42；表头高 34 且不随滚动移动 |
| `TC-C16-02` | 事件 | Given 队列表 ops 列含 C19「拦截」 When 点击该按钮坐标 | 仅触发按钮 `OnTapped`，`OnRowTapped` 不触发 |
| `TC-C16-03` | 事件 | Given 发货表 When 点击某行非按钮区域 | `OnRowTapped(id)` 携带该行 `ID` 触发一次 |
| `TC-C16-04` | 边界 | Given `Rows` 为空且提供 `EmptyView` When 布局 | 显示 `EmptyView`（如 C14），表头按 `ShowHeader` 保留 |
| `TC-C16-05` | 边界 | Given `Rows` 含 120 行 When `SetRows` | 全部渲染并记录一次超 100 行告警日志；不崩溃、不截断 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 7 处使用（发货/队列/历史/CUPS/产品明细/查询结果/操作日志）的列定义与 §6.4–§6.7 装配列宽一致。
[ ] 表头固定、行区可滚动、`Dense`/`HighlightTopRow`/`EmptyView`/`OnRowTapped` 行为正确。
[ ] 行内 C19/C20 按钮命中不影响行点击；按钮禁用（如首行「优先」）时不触发。
[ ] 行高 ≥42（Dense 亦不例外）、表头 34、滚动条 9；行数 >100 有告警日志。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C16 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `Column` / `Row` 结构的具体 Go 类型名与 `SetRows` 签名未列入附录 A | 按参数表字段实现内部结构；导出类型名冻结前补录附录 A |
| 2 | 行数上限策略（仅告警后全量渲染 vs 分页） | 默认只告警不截断；真实数据接入时分页另立需求（规格 Q3） |
