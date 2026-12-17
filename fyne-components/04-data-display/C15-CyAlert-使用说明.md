# C15 · CyAlert 提示条 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C15` |
| 组件名称 | `CyAlert`（提示条） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-alert`（`type` / `title` / `description` / `show-icon`） | 实现文件 | `ui/cy_alert.go` |
| 规格基线 | 规格书 v1.0 §5 C15 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C15-CyAlert-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

提示条：左侧图标 + 标题 + 说明（富文本标记 `{b}…{/b}`、`{code}…{/code}`、`\n`）+ 右侧行动作。主要承担主区顶部的地址告警条（warn/error，地址未配置或无效时占位，恢复后隐藏），也用于卡片内说明。DEMO 中的顶部告警条没有关闭按钮。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-alert`（`type`、`title`、`description`、`show-icon`、`effect="light"`）；动作按钮用默认插槽放 `el-button`，`summary` 为业务紧凑变体。

## 2. 适用场景

规格 §5 列明的适用场景：

- 任务页顶部地址告警条（warn/error + 动作按钮）
- 设置页表单上方地址校验提示（warn/error/ok）
- 自检弹层汇总条（summary）

## 3. 基础用法

```go
alert := ui.NewCyAlert(ui.CyAlertOptions{
    Type:  "warn", // warn | error | ok | info
    Icon:  "alert",
    Title: "任务地址未配置 · 已暂停同步",
    Description: "页面加载前校验未通过：系统设置中尚未配置「打印任务数据获取接口」的任务地址。当前展示{b}本地演示数据{/b}，不拉取真实任务。",
    Actions: []ui.CyAlertAction{{
        Label:    "前往参数配置",
        OnTapped: func() { ctrl.SwitchView("settings") },
    }},
})
```

`Type` 决定配色与默认图标：warn `#d97706/#fff7e8`、error `#dc2626/#fdecec`、ok `#16a34a/#e8f7ed`、info 为保留型（本期无实例）。地址三态：未配置→warn「任务地址未配置 · 已暂停同步」；无效→error「任务地址无效或无法连接 · 同步已阻断」+ 地址等宽展示；valid→隐藏且不占高度。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 主区顶部告警条 | 由 C03 `AlertBar` 承载：`Type` 随 `validateAddress` 三态变化；`Actions` 仅「前往参数配置」一个按钮；无关闭按钮 |
| 卡片内校验提示 | 设置页「打印任务数据获取接口」卡顶部：地址无效或未配置时显示，valid 时不出现 |
| 文案富文本 | `{b}…{/b}` 加粗、`{code}…{/code}` 等宽（地址/单号）、`\n` 换行；不解析 HTML |
| 行动作 | `Actions` 每项 `{Label, OnTapped}`；DEMO 顶部告警只有 1 个动作；>1 个时横排、间距 8 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Type` | `string` | `"info"` | `warn / error / ok / info` | 决定配色（见 §1.3）与默认图标 |
| `Icon` | `string` | 按 Type | C02 图标名 | `warn/error→alert`、`ok→check`、`info→info` |
| `Title` | `string` | 必填 | 任意 | 14px 粗（summary 15px） |
| `Description` | `string` | `""` | 支持标记：`{b}…{/b}` 粗体、`{code}…{/code}` 等宽、`\n` 换行 | 说明文（12.5px；summary 13.5px） |
| `Summary` | `bool` | `false` | — | 自检汇总样式：大图标 24、内边距 10×13、圆角 10、标题 15、标题与描述同段紧凑排布、无按钮 |
| `Actions` | `[]AlertAction` | `nil` | `{Label string, OnTapped func()}` | 右侧按钮（高 38、圆角 7、白 85% 底、1px 当前色描边、13px 粗）；仅非 summary 生效 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `Actions[].OnTapped` | `func()` | 点击条内动作按钮时回调（如「前往参数配置」→ 切换设置页）；告警条本身不可点、不可关 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetAlert(data AlertData)` | — | 已冻结（附录 A） |
| `SetAlert(typ, title, desc string, actions []CyAlertAction)` | 整体替换告警内容（规格 §5 状态变化提到；签名待冻结） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 类型 | `Type`：`warn` / `error` / `ok` / `info` | 底色/图标/文字色；info 仅保留定义（规格 L4 无实例） |
| 图标 | `Icon` | 默认按 Type：warn/error→`alert`，ok→`check`，info→`info` |
| 富文本 | `Description` / `Summary` | 支持 `{b}`、`{code}`、`\n`；`Summary` 为可选首行/摘要行（规格参数） |
| 动作 | `Actions[]` | 0–2 个文字动作；主色文字按钮，热区 ≥44px |

## 7. 注意事项

- 顶部告警条不提供手动关闭：只能由地址校验结果驱动显示/隐藏（`valid` 时 `SetAlertVisible(false)` 或清空内容）。
- `Description` 只能使用 `{b}`、`{code}`、`\n` 三种标记，禁止 HTML 与 Markdown。
- `Actions` 不用于危险操作（拦截/删除等），此类动作走 C32 确认弹窗。
- 告警条文字必须与规格 §2.4.4 的原文一致（含地址等宽段）。

## 8. 延伸阅读

- 组件开发文档：[C15-CyAlert-开发文档.md](./C15-CyAlert-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C15；DEMO 锚点：`index.html` 107–108 行 `#addrAlert`；`app.js` `renderAddrAlert`（378 行）/ `renderSettingsCheck`；`styles.css` 171–186 行
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
