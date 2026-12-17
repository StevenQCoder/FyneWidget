# B01 · LoginView 登录层 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B01` |
| 组件名称 | `LoginView`（登录层） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Form 页 + Image（登录页参考） | 实现文件 | `ui/b01_login_view.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B01-LoginView-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

V0 登录层：未登录时覆盖全屏（z500，由 C03 `LoginLayer` + `ShowLogin` 承载）的深色背景登录面板——品牌区（logo/标题/副标题）+ 登录方式行 + 二维码（C18）+ 提示与说明 + 分隔线 + 「直接进入」主按钮（C19，通栏 `lg`）+ 演示说明 + 底栏；不提供账号密码登录。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| V0 未登录 | 全屏登录层覆盖一切页面内容；未登录状态下不可查看任务与设备数据 |
| 登录成功 | `ShowLogin=false` → B02 自检强制态 → 完成后进入 `tasks` |
| 退出登录（O6 确认后） | 回到本层；`autoRun=false`、`runMode="manual"`、`checkDone=false` |

## 3. 基础用法

```go
login := ui.NewB01LoginView(ui.B01LoginOptions{
    OnDemoLogin: func() { ctrl.doLogin("demo") },                         // 「直接进入」
    OnQrTapped:  func() { ctrl.toastInfo("请使用企业微信扫码登录") },     // 点二维码
})
shell.LoginLayer = login
shell.ShowLogin = true // 未登录（auth.loggedIn == false）时显示
```

登录层由 C03 `CyKioskShell` 承载（`LoginLayer` + `ShowLogin`），不属于 C30 弹层宿主；`doLogin` 成功后控制器置 `ShowLogin=false` 并打开 B02 自检（强制态），自检完成后进入 `tasks`。DEMO 中 `doLogin` 会重置 `autoRun=false / runMode="manual" / checkDone=false`，退出登录（O6）同样回到本层并重置运行态。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 首次进入 / 退出登录后（V0） | `shell.ShowLogin=true`；面板三段：品牌区（logo.svg 高 44，加载失败回退 C02 `printer` 30×30 primary；标题「创盈云枢 · 云印控制台」19px 粗；副标题「Ubuntu · 15.6" 触摸终端 · 企业微信身份认证」12px `text3`） |
| 登录方式行 | C02 `qr`（19px `primary`）+「企业微信扫码登录」15px 粗 + 小徽标「唯一登录方式」（11px `primary` / `primarySoft` / 边 `#c3d7fd` / 圆角 6） |
| 二维码与提示 | C18 `CyQrCode`（`Size:190`, `Matrix`= app.js 固定演示矩阵；白底、1px `borderStrong`、圆角 12、内边距 9）；提示行 C02 `info` +「请打开企业微信「扫一扫」，扫描上方二维码完成身份认证」12.5px `text2`；说明「本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。」11.5px `text3` |
| 演示入口 | 分隔线：C06 ─「DEMO 演示」11.5px 粗 `text3` ─ C06；C19「直接进入」`Kind:"primary", Size:"lg", Icon:"play"` 通栏；说明「演示环境可跳过扫码，直接进入单屏控制台」11.5px `text3` |
| 底栏 | `surface2` 底、上边 1px `border`、内边距 10×20、居中：「创盈云枢 · 打印管理终端 \| 未登录状态下不可查看任务与设备数据」11px `text3` |

```go
// 登录成功后的控制器流程（规格 §6.3）
// doLogin("demo") → shell.ShowLogin = false
//                 → 显示 B02 自检（强制态）
//                 → 自检完成后进入 tasks
// 退出登录确认（O6）→ shell.ShowLogin = true，autoRun=false，runMode="manual"
```

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.3 蓝图整理的**建议构造参数**（`B01LoginOptions`，【待确认】，评审后回填规格书与附录 A）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `OnDemoLogin` | `func()` | `nil` | 点击「直接进入」的回调（控制器执行 `doLogin("demo")`） |
| `OnQrTapped` | `func()` | `nil` | 点击二维码热区的回调（弹出 info Toast「请使用企业微信扫码登录」） |
| `Logo` | `fyne.Resource` | `nil` | logo.svg 资源；为 `nil` 或加载失败时回退 C02 `printer` 30×30 `primary` |
| `Compact` | `bool` | `false` | 断点紧凑态（面板宽 ≤94vw 自适应；文案不缩减） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnDemoLogin` | `func()` | 点击「直接进入」按钮（C19）时调用一次；控制器关闭登录层并进入自检流程。 |
| `OnQrTapped` | `func()` | 点击二维码区域（C18）时调用一次；控制器弹 info Toast。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| — | — | B 层整层复合视图：对外不暴露组合位；全部子元素（C02/C06/C18/C19 + 文本）按 §6.3 蓝图在内部固定装配。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 品牌资源 | `Logo`（建议） | `logo.svg` 加载失败回退 C02 `printer` 30×30 `primary`，不得空白 |
| 断点 | `Compact`（建议） | 面板宽 430 且 ≤94vw、高 ≤94vh；主体内容超出 94vh 时仅面板主体 `BodyScroll`，底栏固定 |

## 7. 注意事项

- 不显示任何「账号密码」输入框；登录方式行只呈现企业微信扫码 +「唯一登录方式」徽标。
- 固定文案必须逐字一致（A1/A2 验收）：标题「创盈云枢 · 云印控制台」、副标题「Ubuntu · 15.6" 触摸终端 · 企业微信身份认证」、「企业微信扫码登录」「唯一登录方式」「请打开企业微信「扫一扫」，扫描上方二维码完成身份认证」「本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。」「DEMO 演示」「直接进入」「演示环境可跳过扫码，直接进入单屏控制台」「创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据」。
- 二维码热区 ≥190×190 满足触摸；点二维码只弹 Toast（`OnQrTapped`），点击面板外或面板空白不关闭登录层（登录层不是弹层，没有遮罩关闭语义）。
- 「直接进入」为通栏主按钮高 ≥54（`lg`）；演示入口在正式环境是否隐藏属规格 Q6 待确认事项，本组件不内置隐藏逻辑。

## 8. 延伸阅读

- 组件开发文档：[B01-LoginView-开发文档.md](./B01-LoginView-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`index.html` 48–66 行登录层；`app.js` `doLogin`；`styles.css` `.login-*` 段
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
