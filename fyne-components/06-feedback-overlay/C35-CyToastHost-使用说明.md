# C35 · CyToastHost Toast 提示宿主 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C35` |
| 组件名称 | `CyToastHost`（Toast 提示宿主） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `ElNotification`（`title` / `message` / `type` / `duration` / `position: top-right` / `showClose`）+ 操作按钮插槽（业务扩展） | 实现文件 | `ui/cy_toast_host.go` |
| 规格基线 | 规格书 v1.0 §5 C35 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C35-CyToastHost-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

Toast 提示宿主：右上角自上而下堆叠卡片式通知（左侧 4px 状态色条 + 图标 + 标题 + 富文本描述 + 可选操作按钮 + 关闭），承载全应用操作反馈（成功 / 错误 / 警告 / 信息）与「撤销拦截」等可操作提示；对应 DEMO `toast(type,title,desc,action)`。

**与 Element Plus 的对应（规格 §5 推演依据）**：`ElNotification`（`title`、`message`、`type`、`duration`、`position: top-right`、`showClose`）+ `ElMessage`（轻量自动消失）；DEMO 为右上角卡片式通知（带标题、描述、操作按钮、左侧色条），操作按钮对应 Element Plus 通知的自定义操作插槽（业务扩展）。

## 2. 适用场景

规格 §5 列明的适用场景：

- 全局操作反馈（成功 / 错误 / 警告 / 信息），含可选操作按钮（「撤销拦截」）
- 对应 DEMO `toast(type,title,desc,action)`

## 3. 基础用法

```go
// 根装配时常驻挂载到 C30（仅 Show 一次）
host.Show(ui.OverlayLayer{
    ID: "toasts", Z: ui.ZToast, Mask: false,
    Content: ui.NewCyToastHost(ui.CyToastHostOptions{
        Width: 340, Top: 88, Right: 18, Gap: 10,
        DefaultDuration: 3800, ActionDuration: 6000, MaxVisible: 5,
    }),
})

// 成功提示
toastHost.Show(ui.Toast{
    Type: "success", Title: "设置已保存",
    Desc: "任务数据获取接口参数已更新",
})
// 带操作的提示（撤销拦截）
toastHost.Show(ui.Toast{
    Type: "success", Title: "订单已拦截", Desc: "…",
    Action: &ui.ToastAction{Label: "撤销拦截", OnTapped: func() { ctrl.undoBlock() }},
})
```

`Type` 决定图标（`success`→`check`、`error`→`alert`、`warn`→`alert`、`info`→`info`）、图标色与左侧色条（`done` / `blocked` / `priority` / `primary`）。无操作按钮按 `DefaultDuration`（默认 3800ms）自动消失；带操作按钮按 `ActionDuration`（默认 6000ms）；`Toast.Duration>0` 时覆盖。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 普通反馈（3.8s 自动消失） | `Show(Toast{Type:"success", Title:"…", Desc:"…"})`；可用于保存设置、测试连接、刷新系统信息、重置条件等操作结果（文案见规格 §3.2 与 DEMO `toast()` 调用点） |
| 可操作提示（6s） | `Action:&ToastAction{Label:"撤销拦截", OnTapped: undo}`；点击操作按钮时**先移除卡片再调用** `OnTapped`（确保撤销逻辑执行时提示已消失） |
| 手动关闭 | 点击卡片右上关闭区 → 立即 `Dismiss(id)`；`Clear()` 清空全部（如退出登录重置时） |
| 数量与叠放 | 宿主锚定右上角：卡片宽 `Width`、间距 `Gap`、同时可见上限 `MaxVisible`（默认 5）；超出时移除最早一条；`Count()` 返回当前可见条数 |
| 与模态的层序 | Toast 层 `Z:150` 位于模态遮罩（z200+）之下：模态打开时 Toast 被遮罩盖住属预期（规格 §6.8 层序规则），不作「必须浮于模态之上」的要求 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数（宿主）**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Width` | `float32` | `340` | `300–400` | 卡片宽度 |
| `Top` / `Right` | `float32` | `88` / `18` | `≥0` | 定位（顶栏 76 + 12） |
| `Gap` | `float32` | `10` | `6–14` | 卡片间距 |
| `DefaultDuration` | `int` (ms) | `3800` | `1500–10000` | 无操作按钮时的自动消失时长 |
| `ActionDuration` | `int` (ms) | `6000` | `3000–15000` | 带操作按钮时的自动消失时长 |
| `MaxVisible` | `int` | `5` | `1–8` | 同时可见上限；超出时移除最早一条（防止溢出屏幕；DEMO 正常不会触发，作为保护） |

**`Toast` 数据**

| 字段 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Type` | `string` | `"info"` | `success / error / warn / info` | 决定图标（check/alert/alert/info）、图标色与左侧 4px 色条（done/blocked/priority/primary） |
| `Title` | `string` | 必填 | 任意 | 标题 14px 粗 |
| `Desc` | `string` | `""` | 富文本 `{b}`、`{code}`、`{br}` | 描述 12.5px `text2`（可主色/粗体/等宽片段） |
| `Action` | `*ToastAction` | `nil` | `{Label string, OnTapped func()}` | 操作按钮（主色文字 13px 粗，高 32，位于描述下） |
| `Duration` | `int` (ms) | `0` | `0`=按默认；`>0` 覆盖 | 单条时长 |
| `ID` | `string` | 自动 | 任意字符串 | 显式 ID 原样保留；未传时按进程内自增生成 `toast-<n>`（n≥1）；重复 ID 作为新卡片并存 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `ToastAction.OnTapped` | `func()` | 点击 Toast 的操作按钮时触发：先移除该卡片，再同步调用 `OnTapped()`。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `Show(t Toast)` | — | 已冻结（附录 A） |
| `Dismiss(id string)` | 移除全部同 ID 卡片 | 已冻结（附录 A） |
| `Clear()` | — | 已冻结（附录 A） |
| `Count() int` | — | 已冻结（附录 A） |
| `ToastAction{Label string, OnTapped func()}`（类型） | 操作按钮数据：`Label` 为主色文字 13px 粗，`OnTapped` 点击回调；附录 A 注释行给出，未给 `func` 签名实现 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 宿主参数 | `Width` 300–400 默认 340；`Top` 88；`Right` 18；`Gap` 6–14 默认 10 | 卡片宽、右上定位（顶栏 76 + 12）、卡片间距；均 `≥0`（`Top/Right`） |
| 时长 | `DefaultDuration` 3800（1500–10000）；`ActionDuration` 6000（3000–15000） | 无操作按钮 / 带操作按钮的自动消失毫秒数 |
| 可见上限 | `MaxVisible`：`1–8`，默认 5 | 超出时移除最早一条（防止溢出屏幕） |
| Toast 单条 | `Toast{Type, Title, Desc, Action, Duration, ID}` | `Type`：`success / error / warn / info`；`Desc` 支持 `{b}` / `{code}` / `{br}`；`Duration>0` 覆盖默认；`ID` 自动生成或显式指定 |

## 7. 注意事项

- 定时器回调必须 `fyne.CurrentApp().Driver().RunOnMain` 后再增删卡片（`time.AfterFunc` 在独立 goroutine 触发）；过期移除前先确认卡片仍存在（已被手动关闭则跳过）。
- 操作按钮点击顺序固定为「先移除卡片 → 再 `OnTapped`」，与 DEMO 先 `close` 后 `fn` 一致，不得反过来。
- `MaxVisible` 溢出时移除最早一条（FIFO）；被移除的最早条目的定时器到期回调安全忽略。
- `Desc` 富文本只支持 `{b}`、`{code}`、`{br}`（与 C32 的 `{b}`/`{br}` 不同，多出等宽片段 `{code}`）；不得写入 HTML 标签。
- 无默认进场/退场动画（规格明确「无默认动画，不承诺淡出」）；不要在实现中擅自加入位移动画作为验收项。
- Toast 卡片文案必须与规格 §3.2 / DEMO 调用点逐字一致（标题、描述、按钮文案）；组件不拼接业务文案。

## 8. 延伸阅读

- 组件开发文档：[C35-CyToastHost-开发文档.md](./C35-CyToastHost-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C35；DEMO 锚点：`styles.css` `.toast` / `.toast-stack` / `.toast-title` / `.toast-desc` / `.toast-action` / `.toast-close` / `.toast-success|error|warn|info`；`app.js` `toast()` 与各业务调用点
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
