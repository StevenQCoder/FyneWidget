# C09 · CyStatusTag 状态标签 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C09` |
| 组件名称 | `CyStatusTag`（状态标签） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-tag`（`type` / `effect` / `round`） | 实现文件 | `ui/cy_status_tag.go` |
| 规格基线 | 规格书 v1.0 §5 C09 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C09-CyStatusTag-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

全应用统一的状态标签：把 16 个业务状态键映射为「文字 + 色点 + 语义色底」的胶囊；卡片头、表格单元格、弹层摘要与列表项里的状态一律经它渲染，保证同一状态在全应用同色同文。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-tag`（`type`、`size`、`effect`、圆点前缀）；DEMO 的 `.tag::before` 圆点为业务扩展，`tag-plain` 对应 `effect="plain"` 语义但采用灰底无点样式。

## 2. 适用场景

规格 §5 列明的适用场景：

- 所有业务状态、优先级、自检结论、可用性徽标的统一展示（16 个 `STATUS` 键 + 少量自定义文案）

## 3. 基础用法

```go
tag := ui.NewCyStatusTag("running") // → 「打印中」（蓝底蓝点）
next := ui.NewCyStatusTag("queued")  // → 「待打印」（灰蓝）
ok := ui.NewCyStatusTag("enabled")    // → 「已启用」（绿）

// 业务状态变化后由控制器更新
tag.SetStatus("printed") // → 「已打印」
```

16 个状态键与默认文案/配色见规格 §5 C09 参数表与 §3.3；业务代码只传状态键，不要自己拼颜色与文案。需要非状态类小标签（如「重打」「N 项待打印」）时沿用同一组件样式，用 `Tone`/`Label`/`Size` 覆盖（传参方式见 §10）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 16 个状态键 | `running` `queued` `priority` `normal` `printed` `blocked` `processing` `pending` `completed` `held` `received` `enabled` `authed` `online` `offline` `idle`，具体文案与 Tone 见 §5 C09 表；表外状态回退 `queued` |
| 卡片头小标签（mini） | `Size:"mini"`：用于「N 单 / N 项待打印」「在线 / 离线」「已认证」等头部计数与状态 |
| 表格内状态 | 历史/队列/操作日志（op-badge 风格）单元格使用普通尺寸；拦截记录的副行「原因：…」由 C16 行渲染，不由标签承担 |
| 自定义文案覆盖 | 如 `blocked` 需标注「重打」等业务化文案时以 `Label` 覆盖；`Tone` 可指定 neutral/running/priority/done/blocked/plain/info |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Status` | `string` | `""` | §3.3 的 16 个 StatusKey | 业务状态自动取文案+色（优先级高于 `Label`） |
| `Label` | `string` | `""` | 任意短文本 | `Status` 为空时自定义文案（如 驱动标签、`重打`、`N 单`、`N 项待打印`） |
| `Tone` | `Tone` | `neutral` | `neutral / running / priority / done / blocked / plain / info` | `Status` 为空时指定色系；`Status` 非空时忽略 |
| `Size` | `string` | `"normal"` | `normal / mini` | 常规 12px/内边距 5×10/圆点 7；mini 11px/2×7/圆点 5（`重打` 标、其它嵌入标签） |
| `A11yLabel` | `string` | `""` | — | 语义备注，不渲染 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 纯展示组件，无事件，不响应点击。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetStatus(status string)` | — | 已冻结（附录 A） |
| `SetLabel(label string)` | — | 已冻结（附录 A） |
| `SetTone(tone string)` | — | 已冻结（附录 A） |
| `SetSize(size string)` | — | 已冻结（附录 A） |
| `SetStatus(status string)` | 按状态键更新文案与配色（未知键回退 `queued` 并记调试日志） | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetLabel(label string)` | 仅覆盖显示文字，不改状态色（如「重打」） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 尺寸 | `Size`：`normal` / `mini` | normal 用于单元格与摘要；mini 用于卡片头计数与状态（字号/内边距按 §5 表收紧） |
| 语义色 | `Tone` | `neutral / running / priority / done / blocked / plain / info`；由状态默认映射，可被覆盖 |
| 文案 | `Label` | 覆盖默认状态文案（默认取 STATUS 映射） |
| 读屏标签 | `A11yLabel` | 整块语义摘要（可选）；文本本身可读时无需重复设置 |

## 7. 注意事项

- 不要新增 16 键之外的状态：确需新状态先补规格 §3.3 映射表，再改组件字典。
- 色点与文字必须同时存在：不要只画色点或只改底色来表意。
- 同一状态在不同页面必须同文案同色（如 `blocked` 在历史筛选与操作日志中同为「已拦截」）。
- 空字符串或不存在的状态键不得导致 panic：回退 `queued` 并记录调试日志。

## 8. 延伸阅读

- 组件开发文档：[C09-CyStatusTag-开发文档.md](./C09-CyStatusTag-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C09；DEMO 锚点：`app.js` `STATUS`（9 行）与 `tag()` 调用点；`styles.css` `.tag-*` 段
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
