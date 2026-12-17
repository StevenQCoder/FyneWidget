# C30 · CyOverlayHost 弹层宿主 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C30` |
| 组件名称 | `CyOverlayHost`（弹层宿主） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-dialog` 的 `modal` / `append-to-body` / `close-on-click-modal` 与 `z-index` 管理机制 | 实现文件 | `ui/cy_overlay_host.go` |
| 规格基线 | 规格书 v1.0 §5 C30 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C30-CyOverlayHost-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

弹层宿主：承载全应用所有页面内弹层与 Toast 的叠放（`Z` 升序 Stack），按层绘制全屏遮罩与居中内容、转发遮罩点击给 `OnDismiss`；是「模态、Toast、日历、帮助、断连提示」共存与层序管理的唯一入口（登录层 z500 由 C03 单独承载，不入本宿主）。

**与 Element Plus 的对应（规格 §5 推演依据）**：对应 `el-dialog` 的 `modal`、`append-to-body`、`close-on-click-modal` 与 `z-index` 管理机制（Element Plus 由组件库内部 `PopupManager` 完成）；Fyne 无页面内浮层栈管理，需显式实现。

## 2. 适用场景

规格 §5 列明的适用场景：

- 承载全部页面内弹层与 Toast：二次确认弹窗（z200）、通用对话框（z210）、自检与详情（z230）、连接断开提示（z240）、日历（z260）、帮助文档（z300）、Toast（z150）。登录层由 C03 单独承载（z500）

## 3. 基础用法

```go
host := ui.NewCyOverlayHost()

// 打开订单拦截确认（z200，遮罩可点关闭）
host.Show(ui.OverlayLayer{
    ID:           "block-modal",
    Z:            ui.ZModalConfirm, // 200
    Mask:         true,
    MaskClosable: true,
    Content:      confirmDlg,       // C32
    OnDismiss:    func() { ctrl.closeBlock() },
})

// 关闭与查询
if host.IsOpen("block-modal") {
    host.Remove("block-modal")
}
// 登录态切换：先清空全部层再显示登录层
host.Clear()
```

同 `ID` 再次 `Show` 覆盖旧层；`Show` 新层高于旧层时自动置顶；全部关闭后宿主透明且不拦截触摸。遮罩点击只调用该层的 `OnDismiss()`，**不自动移除**该层（关闭与否由控制器决定）。Toast 层（`ID:"toasts", Z:150, Mask:false`）由根装配常驻 `Show` 一次。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 模态弹层（O2/O3/O4/O6/O9，z200） | `Mask:true, MaskClosable` 由控制器按弹窗 `MaskClosable` 与业务决定；`Content` 为 C32/C33；`OnDismiss` 指向取消/关闭函数 |
| 自检与详情（O1/O7，z230） | `ID:"self-check"` / `"detail:<src>:<id>"`；`Z:ZCheckDetail`；`MaskClosable` 在自检强制态为 false，完成自检后 true |
| 断连提示（O5，z240） | `ID:"link-alert"`；`Z:ZLinkAlert`；内容为 C32 断连形态；由连接监测触发与恢复自动 `Remove` |
| 日历（O10，z260）与帮助（O8，z300） | `ID:"calendar:<target>"`（如 `calendar:statDate`）与 `ID:"help"`；`Z:ZCalendar` / `ZHelp`；日历按 target 多实例共存，故关闭时可用 `RemovePrefix("calendar:")` |
| Toast（O11，z150，无遮罩） | `ID:"toasts", Z:ZToast, Mask:false`，根装配仅 `Show` 一次；卡片增删由 C35 自己在层内完成，宿主不感知每条 Toast |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数 / 数据结构**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Layers` | `[]OverlayLayer`（内部状态，通过方法操作） | 空 | 每项 `{ID string, Z int, Mask bool, MaskColor color.Color, MaskClosable bool, Content fyne.CanvasObject, OnDismiss func()}` | 弹层清单；`ID` 唯一（如 `"block-modal"`、`"self-check"`、`"calendar:statDate"`、`"toasts"`） |
| `MaskColor` | `color.Color`（层字段） | `color.NRGBA{R:9,G:15,B:28,A:148}` | 任意半透明色 | 遮罩色 58% 深蓝黑 |
| `MaxWidthRatio` / `MaxHeightRatio` | `float32` | `0.94` / `0.94`（零值回退 0.94） | `0.5–1.0` | 弹层内容最大占屏比例（宽不超 94vw，高不超 94vh）；经 `CyOverlayHostOptions` 传入 |
| `LayersZ` | 常量表 | 见左 | `Toast 150 / ModalConfirm 200 / Dialog 210 / CheckDetail 230 / LinkAlert 240 / Calendar 260 / Help 300` | 叠放顺序（数值大在上） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OverlayLayer.OnDismiss` | `func()` | 仅在层 `MaskClosable=true` 且点击落在内容区之外（遮罩）时调用；宿主不自动移除该层。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `Show(l OverlayLayer)` | 同 ID 覆盖 | 已冻结（附录 A） |
| `Remove(id string)` | — | 已冻结（附录 A） |
| `RemovePrefix(prefix string)` | — | 已冻结（附录 A） |
| `IsOpen(id string) bool` | — | 已冻结（附录 A） |
| `Clear()` | — | 已冻结（附录 A） |
| `Count() int` | — | 已冻结（附录 A） |
| `Refresh()` | 重排层集合：按 `Z` 升序重建 Stack 子对象并刷新（同名继承 `widget.BaseWidget`，覆写以生效） | 继承 `widget.BaseWidget`（无需附录 A 冻结） |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 层字段 | `OverlayLayer{ID, Z, Mask, MaskColor, MaskClosable, Content, OnDismiss}` | 每层参数；`ID` 唯一（同 ID 覆盖）；`MaskColor` 为空时用 `DefaultMaskColor` |
| 遮罩色 | `DefaultMaskColor` = `color.NRGBA{R:9, G:15, B:28, A:148}` | 58% 深蓝黑；单层可经 `MaskColor` 覆盖 |
| 层序常量 | `ZToast 150 / ZModalConfirm 200 / ZDialog 210 / ZCheckDetail 230 / ZLinkAlert 240 / ZCalendar 260 / ZHelp 300` | 数值大者在上；与 DEMO `z-index` 一致；`ZDialog 210` 为通用保留 |
| 最大占屏比 | `MaxWidthRatio` / `MaxHeightRatio` = `0.94` / `0.94`（`0.8–1.0`） | 居中容器对内容的宽 / 高钳制上限；规格 §5 参数表列出，但附录 A 构造 `NewCyOverlayHost()` 无入参，见 §10 |

## 7. 注意事项

- 弹层内容底板（`cyDialogSurface` / `cyModalSurface`）必须实现 `Tappable` 空实现并吞掉点击，否则点击弹窗内空白会穿透到遮罩触发 `OnDismiss`。
- `MaskClosable` 以两层共同决定：宿主层 `OverlayLayer.MaskClosable` 与弹窗自身 `MaskClosable` 取交集；自检强制态两层都为 false。
- 遮罩点击不会自动移除层：控制器若在 `OnDismiss` 中决定关闭，必须显式 `Remove(id)`（或 `Clear()`）。
- 层序规则（规格 §6.8）：Toast（150）位于模态遮罩之下属预期；当 O1/O7/O10 等高层打开期间发生 O5 断连，控制器应延后到高层关闭后再 `Show` 断连层，避免提示被覆盖。
- `Clear()` 只清本宿主层（O 系列），不影响 `C03` 的登录层；登录态切换时控制器先 `Clear()` 再显示登录层。
- `Refresh()`/`Show/Remove` 必须在主线程调用；不得在 goroutine 中直接操作层集合。

## 8. 延伸阅读

- 组件开发文档：[C30-CyOverlayHost-开发文档.md](./C30-CyOverlayHost-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C30；DEMO 锚点：`app.js` `showModal` / `closeModal` / `toast` 的 `z-index` 管理；`styles.css` `.modal-mask` / `.modal` / `.toast-stack`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
