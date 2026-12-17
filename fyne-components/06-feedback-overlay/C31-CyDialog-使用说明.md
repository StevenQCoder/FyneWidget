# C31 · CyDialog 通用对话框 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C31` |
| 组件名称 | `CyDialog`（通用对话框） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-dialog`（`title` / `width` / `show-close` / `close-on-click-modal` / `destroy-on-close`）+ `header` / `footer` 插槽 | 实现文件 | `ui/cy_dialog.go` |
| 规格基线 | 规格书 v1.0 §5 C31 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C31-CyDialog-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

通用对话框：头（标题 + 副标题 + 关闭按钮）— 体（可滚动内容）— 脚（动作区）三段式自绘弹层；用于登录自检弹层（宽 980）、单条数据完整详情（宽 900）、应用程序完整说明文档（1120×760），自定义弹层也可复用其 `cyDialogFrame` 内部骨架。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-dialog`（`title`、`width`、`show-close`、`close-on-click-modal`、`modal`、`lock-scroll`、`destroy-on-close`）；标题下的副标题与底部自定义区对应 `header` 插槽与 `footer` 插槽。

## 2. 适用场景

规格 §5 列明的适用场景：

- 登录自检弹层（980 宽）、单条数据完整详情（900 宽）、应用程序完整说明文档（1120×760）
- 以及需要头-体-脚结构的自定义弹层（复用内部 `cyDialogFrame`）

## 3. 基础用法

```go
checkDlg := ui.NewCyDialog(ui.CyDialogOptions{
    Title:          "登录自检",
    Subtitle:       "创盈云枢 · 云印控制台 · 登录后必须执行的启动自检",
    Width:          980,
    MaxHeightRatio: 0.94,
    BodyPadding:    [4]float32{12, 16, 14, 16}, // 上/右/下/左
    Body:           checkBody,                  // 左自检清单 + 右运行配置块
    Footer:         checkFoot,                  // 「重新自检」ghost + 主按钮
    FooterAlign:    "between",
    CloseEnabled:   false,                      // 强制态：无 X，Close() 无效
    OnClose:        func() { ctrl.closeCheck() },
})

// 打开（由 C30 宿主承载，层 ID "self-check"，Z 230）
host.Show(ui.OverlayLayer{ID: "self-check", Z: ui.ZCheckDetail, Mask: true, MaskClosable: false, Content: checkDlg})
```

显示/隐藏由 C30 的 `Show/Remove` 控制，本组件不自行打开或关闭。`CloseEnabled=false` 时隐藏右上 X 且 `Close()` 无效（登录自检强制态）；非强制态切换为 `CloseEnabled=true` 并重绘同一实例即可。`MaskClosable` 与宿主层 `OverlayLayer.MaskClosable` 取交集（由控制器组装层时决定）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 登录自检（O1，B02） | `Title:"登录自检"`、`Subtitle:"创盈云枢 · 云印控制台 · 登录后必须执行的启动自检"`、`Width:980`（Compact 900）、`MaxHeightRatio:0.94`、`BodyPadding:{12,16,14,16}`、`FooterAlign:"between"`、强制态 `CloseEnabled:false` |
| 单条数据完整详情（O7，B07） | `Title:"打印任务 · 完整详细信息"` / `"已完成 / 已拦截 · 完整详细信息"` / `"已接收发货任务 · 完整详细信息"`；`Subtitle:"发货单号 · 客户名称 · 创盈编码 xxxx"`；`Width:900, MaxHeightRatio:0.9, BodyPadding:{0,0,0,0}, BodyScroll:true`；`Footer` 按来源变化的动作组 +「关闭」 |
| 应用程序完整说明文档（O8，B08） | `Width:1120`、`Height:760`（Medium ≤1500 时 700）、`MaxHeightRatio:0.88`（或固定高）、`ShowHeader:true`；`Body` 为左目录 + 右正文；`FooterAlign:"between"`；`BodyScroll:false` 由内部左右分栏自行滚动 |
| 再次打开自检（非强制态） | 同一实例切换为 `Title:"登录自检 · 运行与接收配置"`、主按钮「关闭」、`CloseEnabled:true`、`ShowClose:true`；由控制器 `SetTitle/SetSubtitle/SetFooter`（见 §10）或重建实例切换 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Title` | `string` | 必填 | 任意 | 头部标题（19px 粗，紧凑 18） |
| `Subtitle` | `string` | `""` | 任意 | 头部副标题（12.5px `text3`，距标题 4px） |
| `Width` | `float32` | `520` | `360–1200` px | 弹层宽（自检 980、详情 900、帮助 1120） |
| `Height` | `float32` | `0` | `0`=自适应内容且 ≤ `MaxHeightRatio`×屏高；`>0` 固定高（帮助 760，紧凑 700） | 弹层高度 |
| `MaxHeightRatio` | `float32` | `0.94` | `0.8–0.96` | 最大屏高占比（自检 94%、详情 90%、帮助 88%） |
| `HeaderGradient` | `bool` | `true` | — | 头部浅蓝渐变底 `#f5f9ff→#fff` + 底边框 |
| `ShowHeader` | `bool` | `true` | — | 隐藏头部（自定义内容占满时） |
| `ShowClose` | `bool` | `true` | — | 是否显示右上关闭按钮 |
| `CloseEnabled` | `bool` | `true` | — | 关闭可用性；false 时隐藏 X 且 `Close()` 无效（自检强制态） |
| `MaskClosable` | `bool` | `true` | — | 点击遮罩是否触发 `OnClose`（由宿主层 `MaskClosable` 与本字段共同决定，控制器组装层时取交集） |
| `Body` | `fyne.CanvasObject` | 必填 | 任意 | 主体内容（B02 内容 / 详情分区 / 帮助左右栏） |
| `BodyScroll` | `bool` | `true` | — | 主体包入垂直滚动（帮助内部左右分栏时由正文区独立滚动，可设 false 并自管理） |
| `BodyPadding` | `[4]float32` | `{0,0,0,0}` | `0–24` | 主体内边距（自检 12/16/14，详情 0，帮助 0） |
| `Footer` | `fyne.CanvasObject` | `nil` | 任意 HBox | 底部动作区（`nil` 隐藏） |
| `FooterAlign` | `string` | `"end"` | `end / between` | 动作对齐（自检、帮助两端对齐；详情右对齐） |
| `OnClose` | `func()` | `nil` | — | 关闭回调（X；以及宿主遮罩点击时由层 `OnDismiss` 调用控制器的关闭函数） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnClose` | `func()` | 点击右上关闭按钮（X）时同步调用；`CloseEnabled=false` 时不显示 X 且 `Close()` 不触发。点击遮罩经由宿主层 `OnDismiss` 转向控制器的关闭函数，不直接进入本回调。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetTitle(title string)` | — | 已冻结（附录 A） |
| `SetSubtitle(subtitle string)` | — | 已冻结（附录 A） |
| `SetBody(body fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `SetFooter(footer fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `Close()` | — | 已冻结（附录 A） |
| `SetTitle(title string)` | 更新头部标题并重绘；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetSubtitle(subtitle string)` | 更新头部副标题并重绘；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetBody(o fyne.CanvasObject)` | 替换主体内容并重排（`BodyScroll` 包络保持）；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetFooter(o fyne.CanvasObject)` | 替换底部动作区；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Close()` | 触发关闭：`CloseEnabled=true` 时调用 `OnClose`；`CloseEnabled=false` 时无操作；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 头 | `Title` / `Subtitle` / `ShowHeader` / `HeaderGradient` | 标题 19px 粗（紧凑 18）；副标题 12.5px `text3` 距标题 4px；`HeaderGradient:true` 头部浅蓝渐变 `#f5f9ff→#fff` + 底边框；`ShowHeader:false` 时内容占满 |
| 关闭控制 | `ShowClose` / `CloseEnabled` | `ShowClose:false` 隐藏 X；`CloseEnabled:false` 隐藏 X 且 `Close()` 无效（强制态） |
| 尺寸 | `Width` 360–1200 默认 520；`Height` 0 或 >0；`MaxHeightRatio` 0.8–0.96 默认 0.94 | `Width` 为弹层宽；`Height=0` 自适应内容且 ≤ `MaxHeightRatio`×屏高；`Height>0` 固定高 |
| 主体 | `Body` / `BodyScroll` / `BodyPadding` | `BodyScroll:true` 主体包入垂直滚动；`BodyPadding` 为 `[4]float32{上,右,下,左}`（0–24） |
| 脚 | `Footer` / `FooterAlign` | `Footer=nil` 隐藏；`FooterAlign`：`end`（默认）/ `between` |
| 遮罩可关 | `MaskClosable`（默认 true） | 与宿主层 `MaskClosable` 取交集；点击遮罩经层 `OnDismiss` 调用控制器关闭函数 |

## 7. 注意事项

- 弹层本体不负责显示/隐藏：必须由 C30 `Show`/`Remove` 挂载与卸载（宿主层 `ID` 按 §6.8 约定，如 `self-check`、`detail:<src>:<id>`、`help`）。
- 强制态（登录自检首轮）必须 `CloseEnabled:false` 且宿主层 `MaskClosable:false`，同时不提供越过自检的「关闭/取消/完成」以外按钮。
- 主体超出最大高度时由 `BodyScroll` 滚动（自定义 9px 滚动条）；固定高帮助（`Height>0`）时头部、底部固定、主体伸缩；不要让头部或底部随内容滚动。
- 自检/详情/帮助的标题、副标题、按钮文案必须逐字取规格 §5 配置与 §6.8 矩阵，不在组件内做业务文案拼接。
- 圆角 16、白底、`MaxWidthRatio/MaxHeightRatio` 钳制由宿主与底板共同保证：本组件 `MinSize` 不应超过宿主可用空间。

## 8. 延伸阅读

- 组件开发文档：[C31-CyDialog-开发文档.md](./C31-CyDialog-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C31；DEMO 锚点：`styles.css` `.dlg` / `.dlg-head` / `.dlg-body` / `.dlg-foot` / `.dlg-check` / `.dlg-help` / `.dlg-close`；`index.html` 自检、详情、帮助弹层容器
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
