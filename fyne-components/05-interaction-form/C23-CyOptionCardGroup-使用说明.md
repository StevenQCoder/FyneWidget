# C23 · CyOptionCardGroup 大选项卡组 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C23` |
| 组件名称 | `CyOptionCardGroup`（大选项卡组） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-radio-group` + `el-radio`（`border` / `disabled`）+ 卡片式自定义内容 | 实现文件 | `ui/cy_option_card_group.go` |
| 规格基线 | 规格书 v1.0 §5 C23 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C23-CyOptionCardGroup-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

大选项卡组（卡片式单选）：每项由标题 + 说明/徽标组成，可禁用并显示徽标；用于「任务接收协议」3 选 1（SSE / RabbitMQ / MQTT）与「接收模式」2 选 1（全量接收 / 按账套角色），登录自检弹层右栏与设置页「运行与接收配置」卡共用同一组件，仅切换 `Compact` 与 `Columns`。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-radio-group` + `el-radio`（`border`、`disabled`）+ 自定义默认插槽（标题+说明）；Element Plus 无现成「备注型选项卡片」，由单选语义 + 卡片布局推演。

## 2. 适用场景

规格 §5 列明的适用场景：

- 任务接收协议 3 选 1（SSE / RabbitMQ / MQTT）
- 接收模式参数 2 选 1（全量接收 / 按账套角色）。同时用于自检弹层右栏与设置页「运行与接收配置」卡（紧凑样式）

## 3. 基础用法

```go
proto := ui.NewCyOptionCardGroup(ui.CyOptionCardGroupOptions{
    Items: []ui.OptionCard{
        {Value: "sse", Label: "SSE", Note: "默认 · 服务端事件推送", CompactNote: "默认 · 当前可用"},
        {Value: "rabbitmq", Label: "RabbitMQ", Note: "二期迭代", CompactNote: "二期迭代", Disabled: true, DisabledBadge: "二期迭代"},
        {Value: "mqtt", Label: "MQTT", Note: "二期迭代", CompactNote: "二期迭代", Disabled: true, DisabledBadge: "二期迭代"},
    },
    Value: "sse",
    Columns: 3,
    OnChanged: func(v string) { ctrl.setRecvProtocol(v) },
})
```

自检弹层右栏与设置页卡片共用同一份 `Items` 常量，仅 `Compact`（设置卡为 `true`）与 `Columns` 不同；选项切换后的日志、Toast 与配置写入由控制器在 `OnChanged` 中处理，组件本身不写业务状态。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 任务接收协议 3 选 1（自检弹层 / 设置卡） | `Items` 3 项：SSE 可用（`Note:"默认 · 服务端事件推送"`, `CompactNote:"默认 · 当前可用"`）；RabbitMQ、MQTT `Disabled:true` 且徽标「二期迭代」；`Columns:3` |
| 接收模式 2 选 1 | `全量接收（默认）` / `按账套角色`；`Columns:2` |
| 紧凑样式（设置页卡 B05） | `Compact:true`：最小高 54、内边距 6×8、标题 12.5、说明 10.5、间距 6；说明使用 `CompactNote` |
| 非紧凑样式（自检弹层 B02 右栏） | `Compact:false`：最小高 66、内边距 9×12、标题 14、说明 11.5、间距 9；说明使用 `Note` |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Items` | `[]OptionCard` | 必填 | `{Value, Label, Note, CompactNote, Disabled, DisabledBadge}`：`DisabledBadge` 默认 `"二期迭代"`；`Note` 为空回退 Label | 选项卡片数据；协议项：SSE `{sse,"SSE","默认 · 服务端事件推送","默认 · 当前可用",false}`；RabbitMQ/MQTT `{…, "二期迭代", "二期迭代", true, "二期迭代"}`（`Note` 按 DEMO：弹层右栏显示 `二期迭代`；设置卡紧凑显示 `short`） |
| `Value` | `string` | 必填 | 某启用项 Value | 当前选中 |
| `Columns` | `int` | `3` | `1–4` | 网格列数（协议 3、模式 2） |
| `Compact` | `bool` | `false` | — | 紧凑样式（设置页卡）：最小高 54、内边距 6×8、标题 12.5、说明 10.5、间距 6；非紧凑（自检弹层）：最小高 66、内边距 9×12、标题 14、说明 11.5、间距 9 |
| `OnChanged` | `func(value string)` | `nil` | — | 选择回调（仅启用且值变化） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(value string)` | 点击启用且非当前项的卡片时同步调用；点击已选项或禁用项不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 选项数据 | `Items []OptionCard` | `{Value, Label, Note, CompactNote, Disabled, DisabledBadge}`；`Note` 为空回退 `Label`；`DisabledBadge` 默认「二期迭代」 |
| 样式档 | `Compact` | `true` 为设置卡紧凑样式，`false` 为自检弹层标准样式 |
| 列数 | `Columns`：`1–4`，默认 3 | 等宽网格列数；协议 3 列、模式 2 列 |
| 禁用项 | `Disabled` / `DisabledBadge` | 禁用卡片仍参与布局但不可点，灰色虚线边框 + 「二期迭代」徽标 |

## 7. 注意事项

- `Value` 必须是某个启用项（`Disabled=false`）的 `Value`；若指向禁用项，按首项可用值渲染并记调试日志。
- 选中卡片右上/标题内联的「当前」徽标与禁用徽标均由组件绘制，不需要调用方额外拼装标签。
- 禁用项不实现点击语义（`Tapped` 直接返回），但仍占据网格位置，保证列宽稳定。
- SSE 是唯一可选协议：RabbitMQ / MQTT 不得通过改参数变为可用，除非二期迭代并更新规格。

## 8. 延伸阅读

- 组件开发文档：[C23-CyOptionCardGroup-开发文档.md](./C23-CyOptionCardGroup-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C23；DEMO 锚点：`styles.css` `.opt-card` / `.opt-card.active` / `.opt-card.disabled` / `.opt-card-badge`；`app.js` `renderProtocolOpts` / `renderModeOpts` / 自检右栏
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
