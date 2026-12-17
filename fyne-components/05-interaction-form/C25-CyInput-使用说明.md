# C25 · CyInput 输入框 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C25` |
| 组件名称 | `CyInput`（输入框） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-input`（`type` / `placeholder` / `disabled` / `prefix-icon`）+ `el-input-number`（`min` / `max`）+ `el-form-item`（`label` / `required` / `help` / `error`） | 实现文件 | `ui/cy_input.go` |
| 规格基线 | 规格书 v1.0 §5 C25 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C25-CyInput-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

带外框装饰的输入框：内嵌 `widget.Entry` 负责文本编辑，自绘外框负责常态 / 聚焦 / 错误 / 禁用四态；覆盖任务数据获取接口表单（地址、凭据、间隔、超时）、SSE 推送接口地址（裸输入态）与日志搜索框（前缀放大镜）；实现 `CyField` / `CyValueField` 契约，是 C29 表单的唯一文本输入实现。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-input`（`type=text\|password`、`placeholder`、`disabled`、`prefix-icon`）+ `el-input-number`（`min`/`max`）；`el-form-item` 的 `label/required/help/error` 结构内置于本组件，便于独立使用。

## 2. 适用场景

规格 §5 列明的适用场景：

- 任务数据获取接口表单（地址/凭据/间隔/超时）
- SSE 推送接口地址输入（自检弹层与设置卡共用）
- 日志合并搜索框（带前缀放大镜）

## 3. 基础用法

```go
url := ui.NewCyInput(ui.CyInputOptions{
    Key: "taskUrl", Label: "任务地址", Required: true,
    Kind: "text", MinHeight: 46, Radius: 8,
    Placeholder: "http://192.168.1.100:8080/api/print/tasks",
    Help: "必填，完整 http/https 地址；应用启动时与每次进入打印任务页前校验",
    OnChanged: func(v string) { ctrl.clearAddrError() },
})

// 搜索框：无标签 + 前缀图标
search := ui.NewCyInput(ui.CyInputOptions{
    Key: "qKeyword",
    Placeholder: "输入客户名称 / 收件人 / 联系方式模糊查询，或输入、扫描发货单号 / 创盈编码 / 快递面单（快递号）精确查询",
    PrefixIcon: "search", MinHeight: 44, Radius: 9,
    OnSubmitted: func(v string) { ctrl.runQuery() },
})
```

`Validate()` 顺序固定：① `Required` 且去空白后为空 →「请填写{Label}」；② `Kind=="number"` 解析失败 →「请输入有效数字」；③ 配置了 `ValidateFn` → 返回其错误。`number` 的 `Min/Max` 不在输入过程中阻断键入，由控制器保存时钳制（复现 DEMO `Math.min/Max` + 非法回退默认值）；`OnChanged` 时默认自动清除已有错误（复现 DEMO 输入即移除红框）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 任务数据获取接口表单（B05 / C29） | 任务地址：`Key:"taskUrl", Label:"任务地址", Required:true, Kind:"text", MinHeight:46`；凭据：`Kind:"password", Placeholder:"仅在启用鉴权时填写"`；轮询间隔：`Kind:"number", Min:5, Max:600, Value:"30"`；请求超时：`Kind:"number", Min:1, Max:60, Value:"5"` |
| SSE 推送接口地址（自检弹层右栏 / 设置卡） | 裸输入态（`Label` 为空隐藏标签行），`Kind:"text"`，`Placeholder` 为默认推送地址，`MinHeight` 紧凑 40 / 常规 46；旁置「保存」按钮（C19）；保存后由控制器校验并写入 |
| 日志搜索框（B06） | `Key:"qKeyword"`、`PrefixIcon:"search"`、`MinHeight:44, Radius:9`，无标签；`OnSubmitted` 触发查询；`OnChanged` 由控制器做扫码聚合与普通键入区分 |
| 校验错误呈现 | 控制器调用 `SetError(msg)` 后：输入框边 `blocked` + 外圈 3px `rgba(220,38,38,.09)` 聚焦环 + 下方红色错误行；`ClearError()` 或输入变化清除 |
| 数值字段钳制 | `number` 保存时由控制器读取 `Value()` 解析并按 `[Min, Max]` 钳制；非法或空值回退默认值；`Validate()` 自身只判非数字与必填 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Key` | `string` | `""` | 任意 | 表单字段键（实现 `CyField` 接口时必填：taskUrl/token/interval/timeout/pushUrl…） |
| `Label` | `string` | `""` | 任意 | 字段标签（13px 粗；为空时隐藏标签行 → 裸输入态，用于推送地址与搜索框） |
| `Required` | `bool` | `false` | — | 标签后红 `*`（必填校验：非空） |
| `Value` | `string` | `""` | 任意 | 当前文本 |
| `Placeholder` | `string` | `""` | 任意 | 占位文案（`text3`） |
| `Kind` | `string` | `"text"` | `text / password / number` | `password` 掩码显示（凭据）；`number` 仅数字并参与数值校验与钳制 |
| `Min` | `float64` | `0` | 任意；`0`=不限制 | `number` 下限；仅 `Min>0` 时校验（业务值由调用方传入：间隔 5、超时 1） |
| `Max` | `float64` | `0` | 任意；`0`=不限制 | `number` 上限；仅 `Max>0` 时校验（业务值由调用方传入：间隔 600、超时 60） |
| `PrefixIcon` | `string` | `""` | C02 图标名或空 | 输入框内左侧图标（搜索框 `search`，占位 38px） |
| `Help` | `string` | `""` | 任意 | 标签下方帮助文（12px `text3`） |
| `Error` | `string` | `""` | 任意 | 非空时显示错误行（12.5px `blocked`）并输入框红描边 + 浅红聚焦环；`SetError("")` 清除 |
| `ValidateFn` | `func(value string) error` | `nil` | 任意校验函数 | 自定义校验（如任务地址 URL 格式）；返回非 nil 错误作为字段错误文案 |
| `Disabled` | `bool` | `false` | — | 禁用 |
| `MinHeight` | `float32` | `46` | `38–54` px | 输入框高（查询 44/紧凑 42；推送接口紧凑 40） |
| `Radius` | `float32` | `8` | `6–12` px | 圆角（表单 8、搜索框 9） |
| `OnChanged` | `func(value string)` | `nil` | — | 每次键入触发；触发时默认自动清除当前错误（不设开关） |
| `OnSubmitted` | `func(value string)` | `nil` | — | 回车提交（搜索框回车查询） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(value string)` | 每次键入触发，参数为当前文本；默认同时清除已有错误态；不负责数值钳制。 |
| `OnSubmitted` | `func(value string)` | 在输入框内回车提交时触发（如搜索框回车查询）。 |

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
| `Value() string` | — | 已冻结（附录 A） |
| `SetValue(v string)` | — | 已冻结（附录 A） |
| `SetDisabled(b bool)` | — | 已冻结（附录 A） |
| `ValidateFn func(value string) error`（`Options` 字段） | §5 实现要点 8 提到的可选校验函数；附录 A `CyInputOptions` 未列出，字段与是否保留待确认【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 输入类型 | `Kind`：`text / password / number` | `password` 掩码显示；`number` 仅数字并参与数值校验，`Min/Max` 仅保存时钳制 |
| 标签区 | `Label` / `Required` / `Help` | 标签 13px 粗，`Required` 在标签后显示红色 `*`；`Label` 为空时隐藏标签行（裸输入态）；`Help` 为标签下 12px `text3` 帮助文 |
| 前缀图标 | `PrefixIcon` | C02 图标名，输入框内左侧图标（搜索框 `search`），占据 38px 前缀区 |
| 尺寸 | `MinHeight`：`38–54`，默认 46；`Radius`：`6–12`，默认 8 | 输入框高与圆角；紧凑可传 42/40，搜索框 44/9 |
| 错误态 | `Error` / `SetError(msg)` / `ClearError()` | `Error` 非空时显示红色错误行 + 红描边 + 浅红聚焦环；错误态优先于聚焦态 |
| 禁用 | `Disabled` / `SetDisabled(b)` | 禁用时外框底 `#f6f7f9`、文字 `#b6c0cc`，不接收输入 |
| 值读写 | `Value()` / `SetValue(v)` | 供 `CyValueField` 与控制器统一读写字符串值 |

## 7. 注意事项

- 错误行由组件自绘（12.5px `blocked`，距输入框 6px），不得使用 `Entry.SetValidationError`，避免 Entry 在框下追加内置错误文案造成重复与错位。
- 编辑内核必须是 `widget.Entry`（保证光标、选区、复制粘贴、中文输入法），不得自绘文本编辑器。
- `CyTheme.Color()` 将 `ColorNameInputBackground` 与 `ColorNameInputBorder` 映射为全透明，仅本组件与 C26 使用这两个色名；其他组件均为自绘，不受影响。
- 聚焦光晕绘制在框外 3px 范围：控件须预留 3px 外边距，避免光晕遮挡相邻字段或文字。
- `number` 不在键入过程中阻断非法字符或越界值；`Min/Max` 钳制由控制器保存时完成，组件 `Validate()` 只返回「请输入有效数字」/「请填写…」。
- 不要把 `Placeholder` 当作 `Label` 使用：无标签的搜索框/推送地址须在上下文（卡头、按钮）中已有明确语义。

## 8. 延伸阅读

- 组件开发文档：[C25-CyInput-开发文档.md](./C25-CyInput-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C25；DEMO 锚点：`styles.css` `.input` / `.field` / `.field-label` / `.field-help` / `.field-err` / `.search-input`；`app.js` 设置表单、推送地址行、日志搜索框
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
