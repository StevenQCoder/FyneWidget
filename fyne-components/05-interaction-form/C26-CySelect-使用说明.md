# C26 · CySelect 下拉选择 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C26` |
| 组件名称 | `CySelect`（下拉选择） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-select` + `el-option`（`placeholder` / `disabled`） | 实现文件 | `ui/cy_select.go` |
| 规格基线 | 规格书 v1.0 §5 C26 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C26-CySelect-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

下拉选择：包装 Fyne `widget.Select`，把「值 / 显示文」分离的选项映射到原生下拉菜单；用于「请求方式」（GET / POST）与「鉴权方式」（无需鉴权 / Bearer Token / API Key）；实现 `CyField` 契约，可放入 C29 表单。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-select` + `el-option`（`v-model`、`placeholder`、`disabled`）；Fyne 封装 `widget.Select`（点击弹出系统风格选项菜单，触摸可点）。

## 2. 适用场景

规格 §5 列明的适用场景：

- 请求方式（GET/POST）
- 鉴权方式（无需鉴权 / Bearer Token / API Key）

## 3. 基础用法

```go
method := ui.NewCySelect(ui.CySelectOptions{
    Key: "method", Label: "请求方式",
    Options: []ui.SelectOption{
        {Value: "GET", Label: "GET"},
        {Value: "POST", Label: "POST"},
    },
    Value:  "GET",
    OnChanged: func(v string) { ctrl.setMethod(v) },
})

auth := ui.NewCySelect(ui.CySelectOptions{
    Key: "auth", Label: "鉴权方式",
    Options: []ui.SelectOption{
        {Value: "none", Label: "无需鉴权"},
        {Value: "token", Label: "Bearer Token"},
        {Value: "key", Label: "API Key"},
    },
    Value:  "none",
    OnChanged: func(v string) { ctrl.setAuth(v) },
})
```

`Options` 的 `Label` 作为 Fyne `Select.Options` 显示；选中回调时按显示文反查回 `Value` 传给 `OnChanged`。`Value` 未指定时默认第一项；DEMO 两个下拉始终有默认值，`Placeholder` 仅作未选时的占位预留。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 请求方式（B05 / C29 表单） | `Key:"method", Label:"请求方式"`；`Options`：`GET` / `POST`；默认 `GET` |
| 鉴权方式（B05 / C29 表单） | `Key:"auth", Label:"鉴权方式"`；`Options`：`none` 无需鉴权 / `token` Bearer Token / `key` API Key；默认 `none`；切换后凭据字段是否必填由控制器判断 |
| 表单接入 | 实现 `CyField`：`FieldKey()` 返回 `Key`，`CanvasObject()` 返回自身，`Validate()` 恒 `nil`，`SetError(msg)` 在下方显示红色错误行，`ClearError()` 清除 |
| 默认值回填 | 控制器加载配置后通过重建实例（传入 `Value`）回填，不依赖内部 setter |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Key` | `string` | `""` | 任意 | 表单字段键（实现 `CyField`） |
| `Label` | `string` | `""` | 任意 | 字段标签（13px 粗；空则隐藏） |
| `Options` | `[]SelectOption` | 必填 | `{Value, Label}` | 选项值/显示文分离（如 `none→无需鉴权`） |
| `Value` | `string` | 第一项 | 某 Option.Value | 当前选中 |
| `Placeholder` | `string` | `""` | 任意 | 未选占位（DEMO 始终有默认值，可不设） |
| `Disabled` | `bool` | `false` | — | 禁用（`Select.Disable()/Enable()`） |
| `MinHeight` | `float32` | `46` | `40–52` | 控件高（由布局分配） |
| `OnChanged` | `func(value string)` | `nil` | — | 选择变化回调 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(value string)` | 原生下拉菜单选中不同项时同步调用，参数为对应 `Value`（非显示文）。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `FieldKey() string` | — | 已冻结（附录 A） |
| `CanvasObject() fyne.CanvasObject` | — | 已冻结（附录 A） |
| `Validate() error` | — | 已冻结（附录 A） |
| `SetError(msg string)` | — | 已冻结（附录 A） |
| `ClearError()` | — | 已冻结（附录 A） |
| `FieldKey() string` | 实现 `CyField`：返回 `Options.Key`；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `CanvasObject() fyne.CanvasObject` | 实现 `CyField`：返回下拉控件自身；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Validate() error` | 实现 `CyField`：恒返回 `nil`（下拉始终有合法选中值）；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetError(msg string)` | 实现 `CyField`：在控件下方显示红色错误行（边框变色经外层 `cySelectFrame` 重绘，P1 视觉增强）；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `ClearError()` | 实现 `CyField`：清除错误行；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 选项 | `Options []SelectOption{Value, Label}` | `Value` 为业务值，`Label` 为显示文（如 `none→无需鉴权`）；顺序即下拉菜单顺序 |
| 默认选中 | `Value` | 为某 `Option.Value`；未指定时取第一项 |
| 占位 | `Placeholder` | 未选时的占位文案（原生 `Select.Placeholder`） |
| 禁用 | `Disabled` | 经 `Select.Disable()/Enable()` 控制 |
| 高度 | `MinHeight`：`40–52`，默认 46 | 控件高由布局分配（通过固定高度布局或 `GridWrap`） |

## 7. 注意事项

- 包装而非重写：下拉菜单为 Fyne 原生弹出层（触摸可点），组件不接管弹出菜单的绘制、最大高度与滚动。
- 组件只做「显示文 ↔ 值」映射，不校验业务合法性（`Validate()` 恒 `nil`）；如「鉴权方式为 token 时凭据必填」由控制器联动，不写在本组件内。
- 选项为显示文反查 `Value`：不同选项的 `Label` 不应重复，否则反查结果不确定；重复时取首个匹配并记调试日志。
- `Disabled` 的切换请重建实例或调用 `Refresh()` 前先确认冻结的 `SetDisabled` 签名（见 §10）。

## 8. 延伸阅读

- 组件开发文档：[C26-CySelect-开发文档.md](./C26-CySelect-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C26；DEMO 锚点：`styles.css` `.select` / `.field`；`app.js` 设置页 `renderSettingsForm` 中 `method` / `auth` 两个 `<select>`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
