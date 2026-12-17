# C32 · CyConfirmDialog 二次确认 / 通知弹窗 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C32` |
| 组件名称 | `CyConfirmDialog`（二次确认 / 通知弹窗） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-message-box`（`type` / `title` / `message` / `confirmButtonText` / `cancelButtonText` / `showCancelButton`）+ `el-dialog` 内容插槽 | 实现文件 | `ui/cy_confirm_dialog.go` |
| 规格基线 | 规格书 v1.0 §5 C32 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C32-CyConfirmDialog-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

二次确认 / 通知弹窗：图标块 + 标题 + 富文本动作说明（`Intro`）+ 描述（`Message`）+ 键值清单（C13 `boxed` 行）+ 提示条 + 双按钮（或通知态单按钮）；覆盖订单拦截、重新打印有效性、自动运行启停（含无法进入通知态）、退出登录与打印机连接断开提示五类高影响操作。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-message-box`（`type`、`title`、`message`、`confirmButtonText`、`cancelButtonText`、`showCancelButton`、`closeOnClickModal`）+ `el-dialog` 的内容插槽（清单用 `el-descriptions` 渲染）；DEMO 的图标块、清单、提示条为业务扩展。

## 2. 适用场景

规格 §5 列明的适用场景：

- 订单拦截确认（danger）、重新打印有效性确认（primary 宽版）、自动运行启停确认（动态图标/文案 + 警告变体 + 无法进入通知态）、退出登录确认（danger）、打印机连接断开提示（primary 双动作 + 清单 + 警告）

## 3. 基础用法

```go
// 订单拦截确认（danger）
blockDlg := ui.NewCyConfirmDialog(ui.CyConfirmOptions{
    Icon: "alert", IconTone: "danger",
    Title: "确认拦截该打印任务？",
    Message: "拦截后该任务将从打印队列移入「已拦截」记录并停止打印，可在随后提示条中撤销。",
    ConfirmText: "确认拦截", ConfirmKind: "danger",
    CancelText:  "取消",
    Width: 520, Padding: 28,
    MaskClosable: true,
    OnConfirm: func() { ctrl.doBlock() },
    OnCancel:  func() { ctrl.closeBlock() },
})

// 通知态（无法进入无人值守）：仅「知道了」
notice := ui.NewCyConfirmDialog(ui.CyConfirmOptions{
    Icon: "alert", IconTone: "danger",
    Title: "无法进入无人值守模式",
    ShowConfirm: false, ConfirmText: "", CancelText: "知道了",
    Width: 520, Padding: 28,
    OnCancel: func() { ctrl.closeAutoNotice() },
})
```

组件按配置渲染不同形态，不自行关闭弹层或执行业务：`OnConfirm` / `OnCancel` 只回调，关闭（`host.Remove`）与后续（写日志、Toast、撤销）由控制器完成。`ShowConfirm=false` 时为通知态：隐藏确认按钮，取消按钮自动改用主按钮样式（「知道了」）。`Rows` 清单复用 C13 的 `boxed` 列表样式；`Tip`/`Intro`/`Message` 支持 `{b}`、`{br}` 富文本标记。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 订单拦截（O2） | `Icon:"alert", IconTone:"danger", Title:"确认拦截该打印任务？", ConfirmText:"确认拦截", ConfirmKind:"danger", CancelText:"取消", Width:520, Padding:28`；描述含任务名/单号/客户/份数（`{b}` 加粗）与拦截后果；成功后 Toast 带「撤销拦截」操作（6s） |
| 重新打印（O3，宽版） | `Icon:"reprint", IconTone:"primary", Title:"确认该任务重新打印？", Width:600, Padding:22`；`Rows` 10 行（任务号/发货单号/客户名称/创盈编码/快递面单/收件人联系方式/原状态/打印时间/打印份数/纸张规格；已拦截追加拦截原因）；`Tip` info「请确认以上任务信息有效、纸张规格匹配…」；`ConfirmText:"确认有效并重新打印", ConfirmKind:"primary"`；长清单由 `MaxDescHeight` 约束滚动 |
| 自动运行启停（O4） | `AutoRun=false`：`Icon:"play", IconTone:"success", Title:"确认启动无人值守？", Intro:"即将执行：{b}启动自动 / 无人值守模式{/b}", IntroTone:"success", ConfirmKind:"primary"`；`AutoRun=true`：`Icon:"pause", IconTone:"danger", Title:"确认暂停自动运行？", Intro:"即将执行：{b}暂停无人值守自动运行{/b}", IntroTone:"danger", ConfirmKind:"danger"`；`Rows` 5 行：当前状态 / 任务数据源 / 打印服务 / 当前执行任务 / 待打印队列；`Tip` 视主提示 info 或 warn |
| 无法进入无人值守（O4 通知态） | `ShowConfirm:false, ConfirmText:"", CancelText:"知道了", Icon:"alert", IconTone:"danger", Title:"无法进入无人值守模式"`；`Intro:"可用性检查：{b}任务数据源与打印服务全部不可用{/b}", IntroTone:"danger"`；`Rows` 3 行；`Tip` warn |
| 退出登录（O6） | `Icon:"logout", IconTone:"danger", Title:"确认退出登录？", ConfirmText:"确认退出", ConfirmKind:"danger", CancelText:"取消"`；`Rows` 5 行（当前登录用户 / 登录时间 / 自动运行状态 / 当前执行任务 / 待打印队列）；`Tip` warn |
| 打印机连接断开（O5） | `Icon:"alert", IconTone:"danger", Title:"打印机连接已断开", Width:540, Padding:28`；`CancelText:"手动关闭", ConfirmText:"模拟恢复连接", ConfirmKind:"primary"`；`Rows` 4 行（当前识别设备 / 连接端口与协议 / 断开时间 / 当前运行模式）；`Tip` warn；恢复连接后由控制器自动关闭 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Icon` | `string` | `"alert"` | C02 图标名 | 顶部 58×58 图标块内 30px 图标（拦截/退出 alert、重打/连接 primary reprint/alert、启停 pause/play、断连 alert） |
| `IconTone` | `string` | `"danger"` | `danger / primary / success` | 图标块配色（danger：底 `#fdecec` 字 `#dc2626`；primary：底 `#eaf1ff` 字 `#2563eb`；success：底 `#e8f7ed` 字 `#16a34a`） |
| `Title` | `string` | 必填 | 任意 | 标题 22px 粗 |
| `Intro` | `string` | `""` | 富文本标记 `{b}…{/b}` | 顶部动作说明框（`.auto-op`）：底 `surface2`、1px `border`、圆角 9、内边距 10×12、14px，`{b}` 字 15.5px（启停/通知态使用） |
| `IntroTone` | `string` | `"default"` | `default / danger / success` | Intro 粗体字色（`default` 深色、`danger` 红、`success` 绿） |
| `Message` | `string` | `""` | 支持 `{b}`、`{br}` 换行 | 普通描述文（15px `text2`，行高 1.75，距标题 10） |
| `Rows` | `[]KVRow` | `nil` | `{Label, Value, Mono}` | 信息清单（`boxed` 列表，详见 C13）：拦截/重打/启停/退出/断连均用 |
| `Tip` | `string` | `""` | 富文本标记 | 底部提示条（`.rc-tip`）：icon info/alert，内边距 9×12，圆角 9，12.5px |
| `TipTone` | `string` | `"info"` | `info / warn` | info：底 `primarySoft`、边 `#c9dbfb`、字 `primary`；warn：底 `#fff7e8`、边 `#f5dfae`、字 `#a3650b` |
| `ConfirmText` | `string` | `"确认"` | 任意 | 确认按钮文案（确认拦截 / 确认有效并重新打印 / 确认执行 / 确认退出 / 模拟恢复连接） |
| `ConfirmKind` | `string` | `"primary"` | `primary / danger` | 确认按钮语义色 |
| `ShowConfirm` | `bool` | `true` | — | false 时为通知态：隐藏确认按钮，取消按钮自动改用主按钮样式（「知道了」） |
| `CancelText` | `string` | `"取消"` | 任意 | 取消按钮文案（取消 / 知道了 / 手动关闭） |
| `Width` | `float32` | `520` | `480–640` px | 弹窗宽（重打 600、断连 540） |
| `Padding` | `float32` | `28` | `20–32` px | 内边距（宽版/断连 22–28） |
| `MaxDescHeight` | `float32` | `0`（自适应，上限由宿主高度钳制并可滚动） | `>0` 固定上限 | 描述区超长滚动（重打 10 行清单） |
| `MaskClosable` | `bool` | `true` | — | 点遮罩等同取消 |
| `OnConfirm` | `func()` | `nil` | — | 确认回调（关闭与业务执行由控制器处理） |
| `OnCancel` | `func()` | `nil` | — | 取消/通知关闭回调 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnConfirm` | `func()` | 点击确认按钮时同步调用；`ShowConfirm=false` 时不渲染确认按钮，不会调用。 |
| `OnCancel` | `func()` | 点击取消按钮（通知态为「知道了」）时同步调用；点遮罩时由控制器经宿主 `OnDismiss` 转向等价取消逻辑（若 `MaskClosable=true`）。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 图标块 | `Icon` / `IconTone`：`danger / primary / success` | `Icon` 为 C02 图标名（顶部 58×58 图标块内 30px）；`IconTone` 决定肤色：`danger` 底 `#fdecec` 字 `#dc2626`、`primary` 底 `#eaf1ff` 字 `#2563eb`、`success` 底 `#e8f7ed` 字 `#16a34a` |
| 标题 | `Title` | 22px 粗（弹窗主语义） |
| 说明框 | `Intro` / `IntroTone`：`default / danger / success` | 顶部动作说明框（底 `surface2`、1px `border`、圆角 9、内边距 10×12、14px；`{b}` 段 15.5px）；`IntroTone` 决定粗体字色 |
| 描述 | `Message` | 15px `text2`，行高 1.75，距标题 10px；支持 `{b}`、`{br}` 换行 |
| 清单 | `Rows []KVRow{Label, Value, Mono}` | C13 `boxed` 列表样式；用于拦截 / 重打 / 启停 / 退出 / 断连摘要 |
| 提示条 | `Tip` / `TipTone`：`info / warn` | 底部 `.rc-tip` 风格：`info` 底 `primarySoft`、边 `#c9dbfb`、字 `primary`；`warn` 底 `#fff7e8`、边 `#f5dfae`、字 `#a3650b`；`{b}` 富文本 |
| 按钮 | `ConfirmText` / `ConfirmKind` / `ShowConfirm` / `CancelText` | 确认按钮语义 `primary / danger`；`ShowConfirm=false` 隐藏确认，取消按钮变主按钮样式；按钮高 54、等宽、间距 12、字号 16 |
| 尺寸 | `Width` 480–640 默认 520；`Padding` 20–32 默认 28；`MaxDescHeight` | 重打 600/22、断连 540/28；`MaxDescHeight>0` 时描述清单区按上限滚动（默认自适应并由宿主高度钳制） |
| 遮罩可关 | `MaskClosable`（默认 true） | 点遮罩等同取消（经宿主层 `OnDismiss` 由控制器处理） |

## 7. 注意事项

- 规格 §5 C32 的「配置映射（业务弹窗参数表）」是五类弹窗文案与参数的逐字基线；控制器传参时必须按该表取文案（含 `{b}` 标记），不得在组件内硬编码业务文案。
- `IconTone` 以 §5 参数表 `danger / primary / success` 为准；§6.8 装配矩阵中出现的 `"err"` 为旧写法，实现按 `danger` 取值，传入未知值时回退 `danger` 并记调试日志。
- 启停确认在「存在不可用项」时需要主提示 + 追加警告提示两条提示：当前参数表只有单个 `Tip`/`TipTone`。规格 §5 说明提到「可扩展为 `Tips []TipBlock`」，但未进入参数表/附录 A —— 见 §10，默认按单 `Tip` 实现，控制器可把两条语义合并进主 `Tip` 或先补录规格。
- `Tip`/`Intro` 富文本标记仅 `{b}`（加粗）与 `{br}`（换行，见 `Message`）；不要写入 HTML 标签（如 `<b>`、`<br>`）或未定义的 `{code}` 标记。
- 确认按钮不直接执行 `doBlock/doReprint/toggleAuto/doLogout` 等业务，只调用 `OnConfirm`；关闭弹层与 Undo Toast 由控制器在回调内编排。
- `ShowConfirm=false` 时不要再传 `ConfirmText`；`CancelText` 为唯一按钮文案（「知道了」）。通知态点击遮罩是否等同知道了，由宿主层 `MaskClosable` 与控制器决定（O4 通知态在 §6.8 中按可关闭处理）。

## 8. 延伸阅读

- 组件开发文档：[C32-CyConfirmDialog-开发文档.md](./C32-CyConfirmDialog-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C32；DEMO 锚点：`styles.css` `.modal` / `.modal-icon` / `.auto-op` / `.rc-list` / `.rc-tip` / `.modal-actions`；`app.js` `openBlockModal` / `openReprintModal` / `openAutoConfirm` / `forcePause` / `openLogoutModal` / `showLinkAlert`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
