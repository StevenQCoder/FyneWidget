# C29 · CyForm 表单容器 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C29` |
| 组件名称 | `CyForm`（表单容器） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-form`（`model` / `rules` / `label-position="top"`）+ `el-form-item`（`prop` / `required` / `error`） | 实现文件 | `ui/cy_form.go` |
| 规格基线 | 规格书 v1.0 §5 C29 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C29-CyForm-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

表单容器：以 `CyField` 接口统一编排 `CyInput` / `CySelect` / `CySwitch` 等字段，按 `Columns` 等权跨列网格排布（`Wide=true` 跨全行），提供 `Validate()` 校验编排、`Submit()` 提交入口与底部动作栏；用于系统设置页「打印任务数据获取接口」表单。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-form`（`model`、`rules`、`label-position="top"`、`label-width`）+ `el-form-item`（`prop`、`required`、`error`）；Fyne 无表单校验框架，定义 `CyField` 接口与 `Validate()` 编排。

## 2. 适用场景

规格 §5 列明的适用场景：

- 系统设置页「打印任务数据获取接口」表单（2 列网格 + 通栏地址 + 底部动作栏 + 校验）

## 3. 基础用法

```go
var form *ui.CyForm
saveBtn := ui.NewCyButton(ui.CyButtonOptions{
    Text: "保存设置", Icon: "save", Kind: "primary",
    OnTapped: func() { form.Submit() },
})
testBtn := ui.NewCyButton(ui.CyButtonOptions{
    Text: "测试连接", Icon: "link", Kind: "ghost",
    OnTapped: func() { ctrl.testConnection() },
})
clearBtn := ui.NewCyButton(ui.CyButtonOptions{
    Text: "清空地址", Kind: "dangerGhost",
    OnTapped: func() { ctrl.clearAddress() },
})

form = ui.NewCyForm(ui.CyFormOptions{
    Columns: 2, ColumnGap: 14, RowGap: 14,
    Fields: []ui.FormField{
        {Field: urlInput, Wide: true},   // 任务地址
        {Field: methodSelect},           // 请求方式
        {Field: authSelect},             // 鉴权方式
        {Field: tokenInput},             // 凭据（可选）
        {Field: intervalInput},          // 轮询间隔（秒）
        {Field: timeoutInput},           // 请求超时（秒）
        {Field: autoSyncSwitch},         // 自动同步
    },
    Actions:      []fyne.CanvasObject{testBtn, clearBtn, nil, saveBtn}, // nil = 弹性空白
    ActionsAlign: "between",
    Padding:      [4]float32{0, 4, 0, 0}, // 上/右/下/左
    OnSubmit:     func() { ctrl.saveSettings() },
})
```

`Fields` 顺序即布局顺序；`Validate()` 逐字段 `ClearError()` → `Validate()`，首个失败字段 `SetError(msg)` 并记录、立即返回 `false`（后续字段不再校验，也不清除其既有错误）；全部通过返回 `true`。`Submit()` 仅在 `Validate()` 通过后调用 `OnSubmit`。「测试连接」「清空地址」直接绑定控制器，不经过表单校验。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 打印任务数据获取接口表单（B05） | 7 个字段：任务地址（`Wide:true`）→ 请求方式 → 鉴权方式 → 凭据 → 轮询间隔 → 请求超时 → 自动同步；`Columns:2, ColumnGap:16`（DEMO `gap:14px 16px`）, `RowGap:14` |
| 动作栏 | `Actions:[测试连接(ghost), 清空地址(dangerGhost), nil, 保存设置(primary)]`，`ActionsAlign:"between"`：`nil` 生成弹性空白，把「保存设置」推到右端；`Padding:{0,4,0,0}` 复现 DEMO `4px 16px 0` 的内边距节奏 |
| 校验与提交 | 「保存设置」的 `OnTapped` 调用 `form.Submit()`：地址必填/格式错误时字段下方出现红色错误行，`OnSubmit` 不被调用；通过后控制器写配置、Toast 并重算可用性 |
| 错误清理 | 控制器在需要时调用 `SetFieldError("taskUrl", msg)` 针对单字段置错，或 `ClearErrors()` 清空全部字段错误后再判定 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Fields` | `[]FormField` | 必填 | `{Field CyField, Wide bool}`；字段顺序即布局顺序（地址 Wide、请求方式、鉴权方式、凭据、间隔、超时、自动同步） | 表单字段集合 |
| `Columns` | `int` | `2` | `1–3` | 列数（DEMO 固定 2） |
| `ColumnGap` / `RowGap` | `float32` | `14` / `14` | `8–20` | 网格间距；默认列间距 14，设置页由调用方显式传 `ColumnGap:16` 复现 DEMO `gap:14px 16px` |
| `Actions` | `[]fyne.CanvasObject` | `nil` | C19 按钮与弹性占位 | 动作栏（测试连接、清空地址、弹性空白、保存设置） |
| `ActionsAlign` | `string` | `"end"` | `start / end / between` | 动作栏对齐（DEMO 为左侧两按钮+弹性+右侧提交；`between` 时 `Actions` 中可用 `nil` 表示弹性空白） |
| `Padding` | `[4]float32` | `{0,4,0,0}` | `0–20` | 字段区上/右/下/左内边距（DEMO `4px 16px 0`） |
| `ShowErrorSummary` | `bool` | `false` | — | 是否在动作栏上方汇总错误（DEMO 仅单字段红框+错误行，默认关） |
| `OnSubmit` | `func()` | `nil` | — | `Submit()` 校验通过后回调（控制器执行保存逻辑） |

**`CyField` 接口契约**

| 方法 | 签名 | 说明 |
|---|---|---|
| `FieldKey` | `() string` | 字段键 |
| `CanvasObject` | `() fyne.CanvasObject` | 字段控件对象 |
| `Validate` | `() error` | 返回 nil 表示通过；否则错误文案（必填为空/数字格式/范围） |
| `SetError` / `ClearError` | `(msg string)` / `()` | 显示/清除字段错误态 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnSubmit` | `func()` | `Submit()` 且 `Validate()` 通过后同步调用一次；校验失败时不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `AddField(field CyField, wide bool)` | — | 已冻结（附录 A） |
| `Validate() bool ` | 全量 ClearErrors → 逐字段校验并对全部失败字段 SetError → 返回是否全部通过 | 已冻结（附录 A） |
| `Submit()` | 仅 Validate() 全部通过时调用 OnSubmit | 已冻结（附录 A） |
| `ClearErrors()` | — | 已冻结（附录 A） |
| `SetFieldError(key, msg string)` | — | 已冻结（附录 A） |
| `AddField(f CyField, wide bool)` | 追加字段到网格末尾（`wide=true` 跨全行）；规格 §5 实现要点/附录 A 注释列出，签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Validate() bool` | 按字段顺序校验：清错误 → 逐字段 `Validate()`；首个失败字段 `SetError` 并返回 false，全部通过返回 true【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Submit()` | `Validate()` 通过则调用 `OnSubmit`，否则不调用【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `ClearErrors()` | 清空全部字段错误态【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetFieldError(key, msg string)` | 按字段 `Key` 设置单字段错误（`msg` 空串清除）【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 字段集 | `Fields []FormField{Field CyField, Wide bool}` | 顺序即布局顺序；`Wide:true` 跨全行（任务地址） |
| 网格 | `Columns`：`1–3`，默认 2；`ColumnGap` / `RowGap`：`8–20`，默认 14 | 等权列网格；行 / 列间距由调用方给定（DEMO 列 16、行 14 可分别传入） |
| 动作栏 | `Actions` / `ActionsAlign` / `Padding` | `Actions` 放 C19 按钮与 `nil`（弹性空白）；`ActionsAlign`：`end`（默认）/ `start` / `between`；`Padding` 为 `[4]float32{上,右,下,左}` |
| 错误汇总 | `ShowErrorSummary`（默认 false） | 为 true 时在动作栏上方汇总错误；DEMO 仅单字段红框 + 错误行，默认关闭 |
| 提交 | `OnSubmit` | 校验通过后的业务回调（由控制器执行保存） |

## 7. 注意事项

- 表单不持有数据模型：字段值由各 `CyField` 自己持有，控制器通过 `CyValueField` 或字段具体方法读写；表单只做布局与校验编排。
- `Validate()` 遇到首个失败字段即停止，不会一次性高亮全部错误字段；如需逐字段全部提示，应在业务允许时调整顺序或先 `ClearErrors()` 再逐字段校验（规格 §5 状态变化口径：首个失败字段 `SetError` 并记录）。
- `Actions` 中的 `nil` 仅在 `ActionsAlign:"between"` 时语义明确（弹性空白）；`start/end` 下传 `nil` 不产生弹性占位，只是跳过。
- 「保存设置」按钮不要在点击回调里直接调用控制器保存，必须经 `form.Submit()`，否则会绕过校验。
- 表格下方的错误汇总 `ShowErrorSummary` 默认关闭，保持与 DEMO 一致；开启属可选增强，需评审确认。

## 8. 延伸阅读

- 组件开发文档：[C29-CyForm-开发文档.md](./C29-CyForm-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C29；DEMO 锚点：`styles.css` `.form-grid` / `.form-actions` / `.field`；`app.js` `renderSettingsForm` 表单区与动作栏
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
