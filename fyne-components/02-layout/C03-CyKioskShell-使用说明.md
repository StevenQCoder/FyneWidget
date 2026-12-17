# C03 · CyKioskShell 单屏外壳 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C03` |
| 组件名称 | `CyKioskShell`（单屏外壳） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-container`（`el-header` + `el-main`）+ 全屏叠层容器 | 实现文件 | `ui/cy_kiosk_shell.go` |
| 规格基线 | 规格书 v1.0 §5 C03 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C03-CyKioskShell-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

应用根容器：纵向排布「顶栏（固定 76px）→ 告警条（按需占位）→ 主内容区（剩余高度，内边距 12/14/14/14，紧凑 9/10/10/10）」，同时持有 C30 叠层宿主与全屏登录层（B01）。全屏固定窗口的唯一尺寸根。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-container`（`el-header` + `el-main`）；告警条对应 `el-alert` 挂载位；登录层与叠层为业务扩展。

## 2. 适用场景

规格 §5 列明的适用场景：

- 应用根布局
- 承载顶栏、地址告警条、主区页面、全局叠层与登录层

## 3. 基础用法

```go
shell := ui.NewCyKioskShell(ui.CyKioskShellOptions{
    TopBar:      topBar,      // C07，固定 76px
    AlertBar:    addrAlert,   // C15，可空；空态不占位
    Content:     tasksView,   // B03 / B04 / B05 / B06 之一
    OverlayHost: overlay,     // C30，常驻
    LoginLayer:  loginView,   // B01，可空
    ShowLogin:   true,        // 未登录：全屏登录层占满并阻断下方输入
    PageScroll:  false,       // 仅设备页为 true
    Padding:     ui.CyInsets{Top: 12, Right: 14, Bottom: 14, Left: 14},
})
w.SetContent(shell)
```

外壳不负责业务与页面切换：切页由控制器按 §6.1 视图切换契约调用 `SetContent` / `SetPageScroll` / `SetAlertVisible` / `SetShowLogin`。`Padding` 在 Compact 档改为 `{9,10,10,10}`。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 1920×1080 常规 | `Padding{12,14,14,14}`；任务/设置/日志页 `PageScroll:false`，所有滚动发生在卡片内 |
| 1366×768 紧凑 | `Padding{9,10,10,10}`；顶栏仍 76px；网格间距由页面改为 9（C04 `SetGap`） |
| 设备状态页（唯一整页滚动） | `SetContent(deviceView)` 后 `SetPageScroll(true)`；其余三页必须为 false |
| 未登录 | `ShowLogin:true`：B01 全屏层在 z500，接收全部触摸；主区与顶栏不接收输入 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `TopBar` | `fyne.CanvasObject` | 必填 | C07 | 固定 76px 顶栏 |
| `AlertBar` | `fyne.CanvasObject` | `nil` | `nil` 或 C15 | 地址告警条；`nil` 或 `AlertVisible=false` 时高度为 0 |
| `AlertVisible` | `bool` | `false` | `true/false` | 控制告警条占位（DEMO `addrAlert` 空/有内容） |
| `Content` | `fyne.CanvasObject` | 必填 | B03/B04/B05/B06 之一 | 当前功能页 |
| `OverlayHost` | `*CyOverlayHost` | `nil` | C30 | 所有弹层/Toast 挂载点 |
| `LoginLayer` | `fyne.CanvasObject` | `nil` | B01 或 `nil` | 非空时全屏渲染并阻断下方输入 |
| `ShowLogin` | `bool` | `false` | `true/false` | 登录层显隐 |
| `PageScroll` | `bool` | `false` | `true/false` | 仅设备页为 `true`：主区整体包入 `container.NewScroll`（垂直） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 无事件。视图切换、登录显隐、整页滚动归属均由控制器调用方法完成（规格 §5 事件）。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| TopBar | `*CyTopBar` | C07，固定 76px；外壳不裁剪其右上角标（角标越界 5px，见 C20） |
| AlertBar | `fyne.CanvasObject` | C15；空或隐藏时不占位（布局流内，`padding 8×14`） |
| Content | `fyne.CanvasObject` | 当前页面 B03–B06，占剩余高度 |
| OverlayHost | `*CyOverlayHost` | C30 叠层宿主，与外壳同尺寸；无打开层时不拦截触摸 |
| LoginLayer | `fyne.CanvasObject` | B01 全屏登录层；由 `ShowLogin` 控制显隐 |

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetContent(o fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `SetAlert(o fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `SetPageScroll(b bool)` | — | 已冻结（附录 A） |
| `SetShowLogin(b bool)` | — | 已冻结（附录 A） |
| `SetAlertVisible(visible bool)` | — | 已冻结（附录 A） |
| `Overlay() *CyOverlayHost` | — | 已冻结（附录 A） |
| `SetAlertVisible(visible bool)` | 规格 §5 使用说明提到；签名待冻结 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 内边距 | `Padding CyInsets` | Wide/Medium：上 12 右 14 下 14 左 14；Compact：9/10/10/10 |
| 整页滚动 | `PageScroll` / `SetPageScroll` | 仅设备页 true；其余 false（单屏不滚动原则，§6.1） |
| 登录层 | `ShowLogin` / `SetShowLogin` | true 时 B01 全屏显示在最上并阻断下方输入 |
| 告警条 | `AlertBar` / `SetAlert` / `SetAlertVisible` | 地址非 valid 时占位；valid 时隐藏且不占高度 |

## 7. 注意事项

- `Content` 同一时刻只能挂一个页面对象；切换页面直接替换（规格未要求过渡动画）。
- `PageScroll=true` 只允许用于设备页（§6.1）；其它页空间不足时改用卡片内滚动与 Compact 规则，不得擅自改为整页滚动。
- 告警条是布局流内元素而非浮层：显示时会压缩 Main 高度，宽度为整屏减去左右内边距。
- 外壳不得 import 页面包或业务包：页面由控制器注入为 `fyne.CanvasObject`，外壳只管层次与尺寸。

## 8. 延伸阅读

- 组件开发文档：[C03-CyKioskShell-开发文档.md](./C03-CyKioskShell-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C03；DEMO 锚点：`index.html` 70–268 行（`.app`、`.kiosk-bar`、`#addrAlert`、`main#content`）；`styles.css` 29–119 行
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
