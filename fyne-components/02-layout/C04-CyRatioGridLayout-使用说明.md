# C04 · CyRatioGridLayout 加权网格布局 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C04` |
| 组件名称 | `CyRatioGridLayout`（加权网格布局） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-row` / `el-col`（24 栅格 + `gutter`） | 实现文件 | `ui/cy_ratio_grid.go` |
| 规格基线 | 规格书 v1.0 §5 C04 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C04-CyRatioGridLayout-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

加权网格容器：列按权重（fr）分配宽度、行按「固定 px / 权重 / 按内容」分配高度，子项通过 `GridCell` 指定行列与跨行跨列。替代 Fyne 只能等分的 `GridLayout`，是 1920 与 1366 两档单屏布局的尺寸骨架。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-row`/`el-col` 24 栅格与 `gutter`；DEMO 使用 CSS Grid `fr` 权重与跨行，Fyne 内置 `GridLayout` 等分且不支持权重/跨行，故以自定义 `fyne.Layout` 实现。

## 2. 适用场景

规格 §5 列明的适用场景：

- 任务页三列两行、设备页两列两行、设置页三列、设置页左列纵向两卡、自检弹层双栏、选项网格、推送接口输入+按钮行、表格行（内部同源实现）

## 3. 基础用法

```go
grid := ui.NewCyRatioGrid(
    []float32{0.92, 1.5, 0.92},                                         // 列权重（任务页）
    []ui.CyGridRow{{Kind: "fixed", Value: 256}, {Kind: "weight", Value: 1}}, // 首行 256，余下等高
    12,                                                                  // Gap
    ui.CyGridCell{Row: 0, Col: 0, Content: currentCard},                 // 当前正在执行
    ui.CyGridCell{Row: 1, Col: 0, Content: shipmentCard},                // 已接收发货任务
    ui.CyGridCell{Row: 0, Col: 1, RowSpan: 2, Content: queueCard},       // 队列卡跨两行
    ui.CyGridCell{Row: 0, Col: 2, Content: statsCard},                   // 统计信息
    ui.CyGridCell{Row: 1, Col: 2, Content: historyCard},                 // 已完成 / 已拦截
)
```

列宽公式：`=(可用宽-gap×(列数-1)) × w_i ÷ Σw`。行：`fixed` 取固定值，`weight` 分剩余高度，`fixed` 且 `Value=0` 表示按内容自适应（设备页横幅行）。Compact 档由控制器调用 `SetRows`（256→242）与 `SetGap(9)`。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 任务页（三列两行） | `Columns{0.92,1.5,0.92}`、`Rows{Fixed 256, Weight 1}`、`Gap 12`；右列统计卡与左列当前卡同处第 0 行，严格等高 |
| 设备页（两列两行） | `Columns{1,1.15}`、`Rows{Fixed 0(自适应), Weight 1}`；横幅卡 `(0,0) ColSpan 2`，左列三卡叠放、右列系统信息 |
| 设置页（三列一行） | `Columns{0.8,1.05,1.05}`（Compact `0.75,1.12,1.05`）、`Rows{Weight 1}`；左列内部再用一个纵向网格/容器放两卡 |
| 自检弹层 / 选项网格 | `Columns{1,1}` 双栏、`Columns{3}` 六项联数、`Columns{4}` 内核/循环使用；不用于页面滚动区 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Columns` | `[]float32` | `nil`（单列） | 每项 >0，长度 1–4 | 列权重；任务页 `{0.92,1.5,0.92}`、设备 `{1,1.15}`、设置 `{0.8,1.05,1.05}`（紧凑 `.75,1.12,1.05`） |
| `Rows` | `[]GridRow` | `nil`（单行权重 1） | `GridRow{Kind: Fixed\|Weight, Value}`，`Fixed≥0`，`Weight>0` | 行高；任务页 `{Fixed,256},{Weight,1}`（≤1500 `Fixed,242`）；设备页 `{Fixed,0(自适应内容)}, {Weight,1}` |
| `Cells` | `[]GridCell` | 必填 | `{Row,Col,RowSpan,ColSpan, Content}`，行列越界视为无效并忽略日志告警 | 区域摆放；队列卡 `Row=0,Col=1,RowSpan=2` |
| `Gap` | `float32` | `12` | `0–24` | 行/列间距（紧凑由 `SetGap` 改为 9） |
| `OnBreakpoint` | `func(Breakpoint)` | `nil` | — | 可用宽度跨 1400/1500 阈值时回调一次（防抖 100ms） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnBreakpoint` | `func(Breakpoint)` | 可用宽度跨越 1400 / 1500 阈值时（100ms 防抖）回调一次，入参为 `compact` / `medium` / `wide`；控制器据此调用 `SetCompact` 与 `SetRows/SetGap` |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| Cells（组合位） | `[]CyGridCell` | 每个单元格 `{Row, Col, RowSpan, ColSpan, Content}`；行列从 0 起，越界项忽略并记调试日志 |

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetColumns(cols []float32)` | — | 已冻结（附录 A） |
| `SetRows(rows []CyGridRow)` | — | 已冻结（附录 A） |
| `SetGap(gap float32)` | — | 已冻结（附录 A） |
| `SetOnBreakpoint(fn func(Breakpoint) )` | — | 已冻结（附录 A） |
| `Refresh()` | — | 已冻结（附录 A） |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 列权重 | `Columns []float32` | 1–4 列，每项 >0；权重和不必为 1（按比例分配） |
| 行规则 | `Rows []CyGridRow` | `Fixed`（Value≥0，0=按内容自适应）/ `Weight`（Value>0）；空表示单行权重 1 |
| 间距 | `Gap` | 默认 12，范围 0–24；Compact 由控制器设为 9 |
| 断点回调 | `OnBreakpoint` | 仅跨阈值时触发，不每帧触发 |

## 7. 注意事项

- 权重列不设最小列宽：内容过宽时会挤压相邻列，卡片内部必须自行截断/滚动（见 C05、C16）。
- 同一网格内所有单元格的 `Row/Col` 必须落在 `Columns/Rows` 范围内；重复占用同一格的后者覆盖前者（仅调试日志提示，不崩溃）。
- `Columns` 长度 1–4；`Gap` 不超过 24。不要用它做等分列表（列表用 VBox/HBox 即可）。
- `OnBreakpoint` 只是通知：网格不会自行改变列数或行高，必须由控制器显式调用对应 setter。

## 8. 延伸阅读

- 组件开发文档：[C04-CyRatioGridLayout-开发文档.md](./C04-CyRatioGridLayout-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C04；DEMO 锚点：`styles.css` 85–119 行 `.kgrid-*` / `.ga-*` 网格定义；`app.js` `switchView`（1951 行）相关紧凑切换
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
