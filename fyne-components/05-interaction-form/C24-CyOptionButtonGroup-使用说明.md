# C24 · CyOptionButtonGroup 选项按钮组 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C24` |
| 组件名称 | `CyOptionButtonGroup`（选项按钮组） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-radio-group` + `el-radio-button` | 实现文件 | `ui/cy_option_button_group.go` |
| 规格基线 | 规格书 v1.0 §5 C24 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C24-CyOptionButtonGroup-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

选项按钮组：等高按钮单选，可带前置图标并在选中时切换为勾选图标；用于「打印机类型」（普通打印机 / 针式打印机）、「联数类型」（二联–七联 6 项，3 列×2 行）与「规格」（一等 / 二等 / 三等）。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-radio-group` + `el-radio-button`；DEMO 为等高按钮组（当前项浅蓝底+边框，可带勾选图标），语义等同单选按钮组。

## 2. 适用场景

规格 §5 列明的适用场景：

- 打印机类型（普通打印机 / 针式打印机）
- 联数类型（二联–七联 6 项）
- 规格（一等 / 二等 / 三等）

## 3. 基础用法

```go
printerType := ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
    Options: []ui.OptionItem{
        {Value: "dotmatrix", Label: "针式打印机", Icon: "printer", ActiveIcon: "check"},
        {Value: "normal", Label: "普通打印机", Icon: "printer", ActiveIcon: "check"},
    },
    Value: "dotmatrix",
    Columns: 0,      // 0 = 单行等宽；>0 = 固定列数换行
    MinHeight: 46,
    Gap: 10,
    OnChanged: func(v string) { ctrl.setPrinterType(v) },
})
```

联数 6 项用 `Columns:3, MinHeight:44, Gap:8`（3 列 × 2 行）；规格 3 项用 `Columns:3, MinHeight:44`。切到「普通打印机」后，联数与规格两组由控制器整组替换为固定说明（不渲染本组件），切回针式时恢复。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 打印机类型（B05 纸张卡） | 2 项单行等宽：`dotmatrix` 针式打印机 / `normal` 普通打印机；`Columns:0, Gap:10, MinHeight:46`；`Icon:"printer", ActiveIcon:"check"` |
| 联数类型（B05 纸张卡） | 6 项：二联 / 三联 / 四联 / 五联 / 六联 / 七联；`Columns:3, MinHeight:44, Gap:8`；`Value` 默认三联 |
| 规格（B05 纸张卡） | 3 项：一等 / 二等 / 三等；`Columns:3, MinHeight:44`；`Value` 默认二等 |
| 联动约束 | 普通打印机模式下不渲染本组件（联数 / 规格整组隐藏，显示「A4 · 普通打印机固定纸张规格」及不可配置提示）；切回针式恢复记忆值 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Options` | `[]OptionItem` | 必填 | `{Value, Label, Icon, ActiveIcon}`；Icon=未选中时图标（可空）；ActiveIcon=选中时图标（可空；打印机类型用 `ActiveIcon:"check", Icon:"printer"`） | 选项列表 |
| `Value` | `string` | 必填 | 某 Option.Value | 当前值 |
| `Columns` | `int` | `0` | `0`=单行等宽（均分）；`1–4`=固定列等宽换行（联数 3 列×2 行） | 布局列数 |
| `MinHeight` | `float32` | `46` | `40–52` px | 按钮最小高（网格内 44、紧凑 44） |
| `Gap` | `float32` | `8` | `6–12` | 行列间距（类型行 10、网格 8） |
| `OnChanged` | `func(value string)` | `nil` | — | 选择回调（仅值变化） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(value string)` | 点击非当前项时同步调用，参数为新项 `Value`；点击已选项不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 选项数据 | `Options []OptionItem` | `{Value, Label, Icon, ActiveIcon}`；`Icon` 为未选中图标（可空），`ActiveIcon` 为选中图标（可空；打印机类型用 `ActiveIcon:"check", Icon:"printer"`） |
| 列数 | `Columns`：`0` 或 `1–4` | `0` = 单行等宽均分；`>0` = 固定列数等宽网格换行（联数 3 列×2 行） |
| 按钮高 | `MinHeight`：`40–52`，默认 46 | 按钮最小高（网格内 44、紧凑 44） |
| 间距 | `Gap`：`6–12`，默认 8 | 行列间距（类型行 10、网格 8） |

## 7. 注意事项

- `Value` 必须是某 `Option.Value`；传入不存在值时按未选中渲染并记调试日志，不 panic。
- 按钮文字单行不截断：联数 3 列在 1366 宽下每列需 ≥72px，列宽不足时应减少列数或缩短文案（不得截断）。
- 本组件不负责「普通打印机隐藏联数/规格」的联动，也不写纸张配置；联动与写入由控制器完成（切组即替换整个按钮组实例）。
- 选中态除底色与描边外，还需通过 `ActiveIcon`（如 `check`）做第二重编码。

## 8. 延伸阅读

- 组件开发文档：[C24-CyOptionButtonGroup-开发文档.md](./C24-CyOptionButtonGroup-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C24；DEMO 锚点：`styles.css` `.opt-grid` / `.opt` / `.opt.active`；`app.js` 设置页 `renderPaperConfig` 中类型、联数、规格按钮组
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
