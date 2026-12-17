# C16 · CyDataTable 数据表格 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C16` |
| 组件名称 | `CyDataTable`（数据表格） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-table` + `el-table-column`（含自定义列 / 操作列插槽） | 实现文件 | `ui/cy_data_table.go` |
| 规格基线 | 规格书 v1.0 §5 C16 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C16-CyDataTable-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

触摸友好的数据表格：固定表头 + 可滚动行区（非虚拟化），行高 ≥42；支持列宽/权重/对齐、`Dense` 紧凑、首行高亮（优先）、行内操作（单元格内放 C19/C20 等任意组件）、整行点击与空态。用于发货任务、打印队列、历史记录、CUPS 队列、详情产品明细、日志查询结果与操作日志 7 处。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-table` + `el-table-column`：取 `data`、列定义、`row-click`、操作列插槽、`empty-text`；不支持/不使用的能力（多选、排序、展开、固定列）不设计参数。Fyne `widget.Table` 无法嵌入多按钮与双行富文本，改为「固定表头 + Scroll 行容器」，行通过 `fyne.Tappable` 响应点击。

## 2. 适用场景

规格 §5 列明的适用场景：

- 发货任务表、队列操作表、历史记录表、日志查询结果表、操作日志表、CUPS 作业表、详情产品明细表

## 3. 基础用法

```go
table := ui.NewCyDataTable(ui.CyDataTableOptions{
    Dense:           true,   // 发货/历史/日志用 true；队列用 false
    HeaderHeight:    34,
    RowMinHeight:    42,     // 触摸下限
    ShowHeader:      true,
    HighlightTopRow: false,  // 仅发货表为 true（首行优先提示）
    Columns: cols,           // 结构见 §5 C16：{Key, Title, Width, Weight, Align, HeaderAlign}
    Rows:    rows,           // 结构见 §5 C16：{ID, Cells, Highlight}
    EmptyView: ui.NewCyEmpty(ui.CyEmptyOptions{Icon: "box", Title: "暂无发货任务", Description: "配置任务地址后将自动拉取"}),
    OnRowTapped: func(id string) { ctrl.OpenDetail("shipments", id) },
})
```

`Cells` 是 `fyne.CanvasObject` 的二维数组（每行与 `Columns` 等长），文本、标签、行内按钮都直接放组件——这正是 Fyne 原生 Table 无法做到的部分。列宽：固定 `Width` 先分配，剩余宽度按 `Weight` 比例分给权重列（同为 0 时按内容最小宽）。行内按钮命中优先于整行点击（Fyne 命中取最上层可点对象，不冒泡）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 发货任务表 | `Dense:true`、`HighlightTopRow:true`；列 `deliver(权重 1.6,「发货单号 / 客户名称」两行式) / shipDate(96) / priority(58) / recv(92)`；点击行 → 详情 O7 |
| 打印队列表 | `Dense:false`；列 `idx(44) / task(权重 1) / state(64) / ops(128, 右对齐)`；`ops` 内为 C19「优先」（首行禁用）与「拦截」 |
| 历史记录表 | `Dense:true`、首行筛选见卡片工具区；列 `deliver(1.3) / time(96) / state(84) / ops(52)`；`ops` 为 C20 重打 44×44；拦截行副行显示原因（列宽 >1400 时） |
| CUPS 队列 / 详情产品明细 | CUPS 5 列（作业 ID/名称/状态/大小/提交时间）；产品明细 8 列（序号/产品编码/产品名称/客户料号/库位/数量/单位/备注） |
| 日志与操作日志 | 查询结果与操作日志各 5 列；数据多时由外层滚动或分页（见 §10） |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Columns` | `[]TableColumn` | 必填 | `{Key, Title, Width float32(固定px，0=权重), Weight float32(默认1), Align "left"/"right", HeaderAlign}` | 列定义；固定列先分走 `Width`，剩余宽按 `Weight` 分给权重列 |
| `Rows` | `[]TableRow` | `nil` | `{ID string, Cells map[string]fyne.CanvasObject, Highlight bool}` | 行数据；`Cells` 的 key 对应列 `Key`，值可为任意组件（文本块、C09、C19、C20、C13） |
| `OnRowTapped` | `func(id string)` | `nil` | — | 行点击（`row-detail`）；为 `nil` 或行内 `Cells` 被按钮消费时不触发 |
| `Dense` | `bool` | `true` | — | 紧凑表（`tbl-compact`）：内边距 8×10、主文 12.5、副文 11.5；`false`：9×14、13.5/12 |
| `HeaderHeight` | `float32` | `0` | `0`=34；`≥28` | 表头高度（紧凑 32） |
| `RowMinHeight` | `float32` | `40` | `36–64` | 行最小高（触摸下限 40；按钮行随按钮 40 撑至 ~56） |
| `ShowHeader` | `bool` | `true` | — | 是否显示表头（空态/详情产品表可关） |
| `HighlightTopRow` | `bool` | `false` | — | 通过 `Rows[0].Highlight` 实现首行浅琥珀底 `#fffaf2` + 按下 `#fff6e8` |
| `EmptyView` | `fyne.CanvasObject` | `nil` | 任意 | 空数据时整体替代（连表头一起不渲染，符合 DEMO 空态）；`nil` 用默认 C14 |
| `A11yLabel` | `string` | `""` | — | 表格语义名 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnRowTapped` | `func(id string)` | 点击行内非交互区域时回调行 `ID`；点在行内按钮/开关上由该控件处理，不触发本回调 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| Columns | `[]Column`（见 §5） | 列定义：Key/Title/Width/Weight/Align/HeaderAlign；无 Weight 的列先按 Width 固定分配 |
| Rows | `[]Row`（见 §5） | 行：`{ID string, Cells []fyne.CanvasObject, Highlight bool}`；`Cells` 长度与列数一致 |
| EmptyView | `fyne.CanvasObject` | 无数据时显示（通常为 C14）；为空时显示空白区 |

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetRows(rows []TableRow)` | 超过 100 行仅告警并全量渲染，不截断 | 已冻结（附录 A） |
| `SetRows(rows …)` | 替换数据行并重算滚动内容高度（行类型名与签名待冻结） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 密度 | `Dense` | true：单元格内边距 7×10、副行字号更小（紧凑列表）；false：更舒展（队列表） |
| 表头 | `ShowHeader` / `HeaderHeight` | 默认显示，表头高 34、`surface2` 底、`text3` 12px 粗；数据滚动时表头固定 |
| 行高 | `RowMinHeight` | 默认/下限 42（触摸）；行高随单元格内容（两行式）增加 |
| 首行高亮 | `HighlightTopRow` | 首行加浅主色底（发货表表达优先任务）；与 `Rows[0].Highlight` 二选一 |
| 列对齐 | `Align` / `HeaderAlign` | left/right/center；数字与时间右对齐 |
| 空态 | `EmptyView` | 无行时显示；不改变表头可见性（ShowHeader 仍显示表头） |

## 7. 注意事项

- 行数超过 100 时记告警日志（规格 §7.2 R6），不得静默截断；真实数据接入需另立分页。
- 单元格里的行内按钮高度按 38（`xs`）设计并可触达；不要放输入框或下拉（会与行点击冲突）。
- 表头固定（sticky）：纵向滚动只滚行区，不滚表头与卡片标题。
- 宽表在 Compact 下的列取舍由控制器传入精简列集合（DEMO `.c-hide` 列在 ≤1400 隐藏），表格本身不猜测隐藏哪列。
- 表格不得嵌套在横向滚动容器内；长文本列用截断 + 两行式副行（`cell-title`/`cell-sub` 风格）。

## 8. 延伸阅读

- 组件开发文档：[C16-CyDataTable-开发文档.md](./C16-CyDataTable-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C16；DEMO 锚点：`index.html` 各表容器；`app.js` `renderShipments`/`renderQueue`/`renderHistory`/`renderDevice`（CUPS）/`detailHTML`/`renderQueryResult`/`renderOpLogs`；`styles.css` 221–236 行 `.tbl`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
