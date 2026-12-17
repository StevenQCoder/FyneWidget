# C33 · CyChoiceDialog 选项选择弹窗 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C33` |
| 组件名称 | `CyChoiceDialog`（选项选择弹窗） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-radio-group`（纵向）+ `el-dialog` 组合（替代触摸端过小的 `el-select` 下拉） | 实现文件 | `ui/cy_choice_dialog.go` |
| 规格基线 | 规格书 v1.0 §5 C33 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C33-CyChoiceDialog-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

选项选择弹窗：图标块 + 标题 + 说明 + 大号纵向选项列表（当前项高亮并带「当前选中」徽标）+ 底部「关闭」；用于日志查询的「时间字段」弹窗（接收日志 / 打印日志的时间维度单选：按接收时间 / 按打印时间 / 按发货日期）。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-select` 下拉在触摸终端上热区过小、选项说明难展示，DEMO 用「弹窗 + 大号选项列表」替代；对应 `el-radio-group`（纵向）+ `el-dialog` 组合。

## 2. 适用场景

规格 §5 列明的适用场景：

- 日志查询「时间字段」弹窗（接收/打印日志的时间维度单选：按接收时间 / 按打印时间 / 按发货日期）

## 3. 基础用法

```go
dimDlg := ui.NewCyChoiceDialog(ui.CyChoiceOptions{
    Title:       "接收日志 · 选择时间字段",
    Description: "选择用于筛选日志的时间维度",
    Icon:        "calendar",
    Options: []ui.ChoiceOption{
        {Value: "recv", Label: "按接收时间"},
        {Value: "print", Label: "按打印时间"},
    },
    Value: "recv",
    Width: 460, Padding: 24,
    OnPick:  func(v string) { ctrl.applyDim(v) },  // 控制器关闭弹层并应用
    OnClose: func() { ctrl.closeDimPicker() },
})
```

组件不自动关闭：`OnPick` 只回传被点选项的 `Value`，关闭弹层（`host.Remove("dim-picker")`）并写回维度、更新触发器的逻辑在控制器。点击当前选中项同样回调 `OnPick`（与 DEMO 一致：点击任意项都会关闭并应用）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 时间字段选择（O9，B06） | `ID:"dim-picker", Z:200`；`Options` 来自 `QUERY_DIMS[query.src]`（接收日志：按接收时间 / 按发货日期；打印日志：按打印时间 / 按发货日期，以规格 §2.4 为准）；`Value` 为当前维度；`Title` 如「接收日志 · 选择时间字段」 |
| 选择后行为 | `OnPick(v)` → 控制器 `applyDim(v)`：写回查询维度、更新维度触发器文案、关闭弹层；**不触发查询**（由用户再点「查询」） |
| 关闭路径 | 底部「关闭」按钮、右上 X、遮罩（`MaskClosable`）均走 `OnClose` → `host.Remove("dim-picker")` |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Title` | `string` | 必填 | 任意 | 标题（如「接收日志 · 选择时间字段」） |
| `Description` | `string` | `""` | 任意 | 说明文（13px，行高 1.65） |
| `Icon` | `string` | `"calendar"` | C02 图标名 | 图标块（58×58 圆角 15，蓝色底） |
| `Options` | `[]ChoiceOption` | 必填 | `{Value, Label}`，1–5 项 | 选项（当前维度 2–3 项） |
| `Value` | `string` | 必填 | 某 Option.Value | 当前选中项（高亮 + 「当前选中」徽标） |
| `Width` | `float32` | `460` | `380–600` | 弹层宽（紧凑同宽不缩放，按宿主比例钳制） |
| `Padding` | `float32` | `24` | `20–28` | 内边距 |
| `OnPick` | `func(value string)` | `nil` | — | 点击选项回调（组件不自动关闭，由控制器关闭并应用） |
| `OnClose` | `func()` | `nil` | — | 「关闭」按钮 / 遮罩关闭回调 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnPick` | `func(value string)` | 点击任意选项（含当前选中项）时同步调用，参数为该选项 `Value`；组件不自动关闭。 |
| `OnClose` | `func()` | 点击底部「关闭」按钮或 X 时调用；点遮罩由宿主层 `OnDismiss` 转向控制器关闭逻辑。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 标题与说明 | `Title` / `Description` | 标题必填；说明 13px、行高 1.65（可空） |
| 图标块 | `Icon`（默认 `"calendar"`） | 58×58 圆角 15 蓝色底（同 C32 `primary` 色调） |
| 选项 | `Options []ChoiceOption{Value, Label}`，1–5 项 | 纵向列表，项间距 10；未选 `surface2` 底 + `borderStrong` 边 + 圆角 10 + 高 54（紧凑 48）+ 15px 粗 `text`；选中 `primarySoft` 底 + `#a9c3f5` 边 + `primary` 字 + `check` 图标 + 「当前选中」徽标 |
| 当前值 | `Value` | 必须是某 `Option.Value`；对应行高亮并显示「当前选中」 |
| 尺寸 | `Width` 380–600 默认 460；`Padding` 20–28 默认 24 | 弹层宽与内边距；紧凑同宽不缩放，按宿主比例钳制 |
| 按钮 | 底部「关闭」 | C19 `ghost` + `lg`，通栏；仅一个按钮，不设确认/取消 |

## 7. 注意事项

- 选项最多 5 项、内容不滚动（规格 §5 布局约束：内容不滚动，最多 5 项）；超过 5 项应改用其他交互或补规格，不得依赖滚动。
- 选中项点击同样回调 `OnPick`：不要在组件内对当前项做「忽略点击」的判断，否则与 DEMO「点击当前项也关闭并应用」不一致。
- 徽标文案固定为「当前选中」（11.5px 粗 `primary`、底 `#eaf1ff`、圆角 99、内边距 3×9）；不要改成「默认」或图标。
- 本弹窗只负责单选不写入配置：`applyDim` 内的日志、Toast（如有）与查询触发与否由控制器决定，组件不触发查询。

## 8. 延伸阅读

- 组件开发文档：[C33-CyChoiceDialog-开发文档.md](./C33-CyChoiceDialog-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C33；DEMO 锚点：`styles.css` `.dim-modal` / `.dim-opt` / `.dim-opt.active` / `.dim-opt-badge`；`app.js` `openDimPicker` / `applyDim`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
