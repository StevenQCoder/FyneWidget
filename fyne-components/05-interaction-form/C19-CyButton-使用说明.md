# C19 · CyButton 文字按钮 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C19` |
| 组件名称 | `CyButton`（文字按钮） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-button`（`type` / `size` / `plain` / `disabled` / `icon`） | 实现文件 | `ui/cy_button.go` |
| 规格基线 | 规格书 v1.0 §5 C19 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C19-CyButton-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

全站唯一的文字按钮：以 `Kind` 承载主操作 / 次级 / 危险 / 行内轻量等业务语义，以 `Size` 覆盖 5 档高度；用于表单动作栏、弹层底部动作区、表格行内「优先 / 拦截」、详情「重新打印」、登录「直接进入」等全部带文字操作。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-button`（`type`、`size`、`plain`、`disabled`、`icon`）；DEMO 的 `btn-block/btn-top/btn-reprint/btn-danger-ghost` 是 `plain + 业务语义色` 的变体，统一收敛为 `Kind` 枚举。

## 2. 适用场景

规格 §5 列明的适用场景：

- 全部带文字操作按钮：主操作、取消、危险确认、行内「优先/拦截」、详情「重新打印」、弹层底部动作等

## 3. 基础用法

```go
save := ui.NewCyButton(ui.CyButtonOptions{
    Text: "保存设置",
    Icon: "save",
    Kind: "primary", // primary / ghost / danger / dangerGhost / block / top / reprint
    Size: "md",      // xs / sm / md / touch / lg
    OnTapped: func() { ctrl.saveSettings() },
})

// 弹层底部双按钮：父容器两等分，各传 Size:"lg"
// 队列行内操作：Size:"xs"；首行「优先」Disabled:true
```

宽度由父布局分配（等分或通栏），文字 + 图标整体居中；弹窗底部双按钮使用父容器两等分（C04 `Columns{1,1}`）并各传 `Size:"lg"`；队列行内按钮 `Size:"xs"`，首行「优先」`Disabled:true`。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 弹层底部动作区（C31/C32/C34） | `Size:"lg"`（高 54、字号 16），双按钮由父容器等分（如 C04 `Columns{1,1}`）；确认拦截 / 确认退出用 `Kind:"danger"`，取消用 `Kind:"ghost"` |
| 表单动作栏（C29） | 「测试连接」「清空地址」「保存设置」：`Size:"md"`；「清空地址」用 `Kind:"dangerGhost"`，「保存设置」`Kind:"primary", Icon:"save"` |
| 队列行内「优先 / 拦截」（C16 ops 列） | `Size:"xs"`；「优先」`Kind:"top"`、首行 `Disabled:true`；「拦截」`Kind:"block"` |
| 详情「重新打印」与历史行重打 | 详情底栏用文字按钮 `Kind:"reprint"`；历史行内为 44×44 图标形态，使用 C20（`Icon:"reprint", Kind:"reprint"`） |
| 登录层「直接进入」 | `Kind:"primary", Size:"lg", Icon:"play"`，由父容器分配通栏宽 |
| 完成自检 / 确认有效并重新打印 | `Kind:"primary"`；主操作同一屏内只保留一个 `primary` 实心按钮作为视觉焦点 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Text` | `string` | 必填 | 任意短文案 | 按钮文字（粗体，单行） |
| `Icon` | `string` | `""` | C02 图标名或空 | 左侧图标（md/touch 16px、lg 16px、xs/sm 13–14px），与文字间距 7 |
| `Kind` | `string` | `"primary"` | `primary / ghost / danger / dangerGhost / block / top / reprint` | 语义色（见下表） |
| `Size` | `string` | `"md"` | `xs 40 / sm 38 / md 42 / touch 44 / lg 54`（高度 px） | 尺寸与字号（xs 13、sm 12、md 13.5、touch 13.5、lg 16） |
| `Radius` | `float32` | `0`（按 Size：md 8 / lg 10 / xs 7 / sm 7 / touch 8） | `4–14` | 圆角覆盖 |
| `Disabled` | `bool` | `false` | — | 禁用：透明度 0.42，不触发事件（队列首行「优先」、详情首位「设为优先」） |
| `A11yLabel` | `string` | `""` | — | 无障碍语义标签（例如为 icon 按钮补充完整读屏文字） |
| `OnTapped` | `func()` | `nil` | — | 点击回调（禁用时不调用） |

**Kind 配色与状态**

| Kind | 常态（底 / 边 1px / 字） | 按下态 | 业务示例 |
|---|---|---|---|
| primary | `#2563eb` / 透明 / `#fff` | `#1d4ed8` | 保存设置、保存接口、完成自检、确认有效并重新打印、进入控制台、查询、确认执行、模拟恢复连接、参数配置、登录「直接进入」、今天 |
| ghost | `#fff` / `borderStrong` / `text2` | 底 `surface2`、边 `#b9c3d2`、字 `text` | 取消、恢复默认、测试连接、重新自检、关闭、关闭自检、重置条件、模拟扫码、手动关闭、清空日期、今天、关闭文档、上一页 |
| danger | `#dc2626` / 透明 / `#fff` | `#b91c1c` | 确认拦截、确认退出 |
| dangerGhost | `#fff` / `borderStrong` / `text2` | 底 `#fef5f5`、边 `#f0b9b9`、字 `blocked` | 清空地址 |
| block | `#fff` / `#f0c4c4` / `#dc2626` | 底 `#fdecec`、边 `#e9a2a2` | 队列行「拦截」、详情「拦截该任务」、CUPS 行占位 |
| top | `#fff` / `#f2d6a8` / `#d97706` | 底 `#fff4e4`、边 `#e9bf7d` | 队列行「优先」、详情「设为优先」 |
| reprint | `#fff` / `#c9d8f7` / `#2563eb` | 底 `#eaf1ff`、边 `#a9c3f5` | 历史行重打（图标形态使用 C20）、详情「重新打印」 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnTapped` | `func()` | 在按钮热区内完成一次点击（抬起）时同步调用一次；`Disabled=true` 时不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetText(s string)` | — | 已冻结（附录 A） |
| `SetDisabled(b2 bool)` | — | 已冻结（附录 A） |
| `SetText(s string)` | 更新按钮文字并重算 `MinSize`（规格 §5 状态变化：`SetText/SetDisabled` 重绘）；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetDisabled(b bool)` | 切换禁用态（透明度 0.42，不触发事件）；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 语义色 | `Kind`：`primary / ghost / danger / dangerGhost / block / top / reprint` | 决定常态底色 / 1px 描边 / 文字色与按下态，取值与配色见规格 §5 C19「Kind 配色与状态」表 |
| 尺寸档 | `Size`：`xs 40 / sm 38 / md 42 / touch 44 / lg 54` | 同时决定高度、字号（xs 13、sm 12、md 13.5、touch 13.5、lg 16）、水平内边距（xs 12、sm 9、md 14、lg 16）与默认圆角 |
| 圆角覆盖 | `Radius`：`4–14` | `0` 表示按 `Size` 取默认（xs/sm 7、md/touch 8、lg 10）；非 0 时以传入值绘制 |
| 图标 | `Icon` | C02 图标名（16px，xs/sm 13–14px），与文字间距 7（xs 4）；不需要图标时留空 |
| 禁用 | `Disabled` | 整体透明度 0.42，点击不触发 `OnTapped` |
| 读屏标签 | `A11yLabel` | 文字按钮默认以 `Text` 作为读屏文案；仅当需要补充动作结果说明时填写 |

## 7. 注意事项

- 文案保持单行短句（如「保存设置」「确认拦截」「重新打印」）：组件不换行、不截断，过长会撑大 `MinSize` 挤压相邻元素。
- 同一屏内 `primary` 实心主按钮只给唯一主操作；破坏性动作一律 `danger` 或 `block`，不要用主色按钮承载。
- `Icon` 只接受 C02 已列出的图标名；不存在的图标名按空图标绘制，不 panic。
- 禁用态必须同时配合外部说明（如「首行已优先」），不要只用透明度表达不可用原因。
- 弹层底部按钮必须 ≥ `lg`（高 54）并等分；行内按钮用 `xs`，不要用 `md` 撑高表格行。

## 8. 延伸阅读

- 组件开发文档：[C19-CyButton-开发文档.md](./C19-CyButton-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C19；DEMO 锚点：`styles.css` `.btn` / `.btn-primary` / `.btn-ghost` / `.btn-danger` / `.btn-danger-ghost` / `.btn-block` / `.btn-top` / `.btn-reprint` / `.btn-xs` / `.btn-lg`；`app.js` 各 `btn` 模板
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
