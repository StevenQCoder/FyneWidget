# C31 · CyDialog 通用对话框 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C31` |
| 组件名称 | `CyDialog`（通用对话框） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-dialog`（`title` / `width` / `show-close` / `close-on-click-modal` / `destroy-on-close`）+ `header` / `footer` 插槽 | 实现文件 | `ui/cy_dialog.go` |
| 规格基线 | 规格书 v1.0 §5 C31 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C31-CyDialog-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C31 `CyDialog` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C31-CyDialog-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：通用对话框：头（标题 + 副标题 + 关闭按钮）— 体（可滚动内容）— 脚（动作区）三段式自绘弹层；用于登录自检弹层（宽 980）、单条数据完整详情（宽 900）、应用程序完整说明文档（1120×760），自定义弹层也可复用其 `cyDialogFrame` 内部骨架。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（三段式框架布局 + 固定/自适应高度 + 强制关闭态） · **DEMO 锚点**：`styles.css` `.dlg` / `.dlg-head` / `.dlg-body` / `.dlg-foot` / `.dlg-check` / `.dlg-help` / `.dlg-close`；`index.html` 自检、详情、帮助弹层容器

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_dialog.go         # C31 实现：`CyDialog`、`CyDialogOptions`、`cyDialogFrame`（三段布局）、`cyDialogSurface`（吞点击底板）、头部渐变与关闭按钮、`CloseEnabled` 控制
├── cy_dialog_test.go    # C31 测试：TC-C31-xx + 可选黄金截图
├── ui/cy_dialog_renderer.go  # 可选拆分：渲染器、frame/surface/header/footer 与关闭按钮（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_dialog.go` | 是 | `CyDialog`、`CyDialogOptions`、`cyDialogFrame`（三段布局）、`cyDialogSurface`（吞点击底板）、头部渐变与关闭按钮、`CloseEnabled` 控制 |
| `ui/cy_dialog_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_dialog_renderer.go` | 按需 | 可选拆分：渲染器、frame/surface/header/footer 与关闭按钮（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标、C20（关闭按钮同款绘制）、C30（宿主） | 业务包；C35（Toast）；C32/C33/C34 的业务状态（本组件不含确认/选择逻辑） |

## 4. 接口设计

```go
func NewCyDialog(o CyDialogOptions) *CyDialog
func (d *CyDialog) SetTitle(title string)
func (d *CyDialog) SetSubtitle(subtitle string)
func (d *CyDialog) SetBody(body fyne.CanvasObject)
func (d *CyDialog) SetFooter(footer fyne.CanvasObject)
func (d *CyDialog) Close()
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C31-CyDialog-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyDialog(o CyDialogOptions) *CyDialog`；`CyDialogOptions` 字段按 §5 参数表（`Title/Subtitle/Width/Height/MaxHeightRatio/HeaderGradient/ShowHeader/ShowClose/CloseEnabled/MaskClosable/Body/BodyScroll/BodyPadding/Footer/FooterAlign/OnClose`），附录 A 未展开结构体。`SetTitle/SetSubtitle/SetBody/SetFooter/Close` 见 §5 事件行，签名未列入附录 A。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

显示/隐藏由 C30 增删层控制；`CloseEnabled=false` 隐藏 X、屏蔽 `OnClose`；主体超出时滚动条出现（宽 9px 自定义滚动条）；固定高度帮助弹层头部/底部固定、中间伸缩。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无业务状态：显示完全由挂载与否决定；`CloseEnabled` 决定关闭路径可用性；`BodyScroll` 决定主体是否包入 `Scroll`。
- 尺寸计算：`MinSize` 宽 = `Width`（钳制 360–1200）；`Height>0` 时高 = `Height`；否则高 = 头部最小高 + 主体最小高 + 底部最小高，最终由宿主 `cyCenter` 按 `MaxHeightRatio` 钳制。
- `cyDialogFrame` 布局：头部置顶（固定高）→ 底部贴底（`Footer!=nil` 时固定高）→ 主体填满中间；`Footer=nil` 时主体占满剩余；`ShowHeader=false` 时头部高度为 0。
- 命中：底板（`cyDialogSurface`）实现 `Tappable` 吞点击，点击内容区不会穿透到遮罩；关闭按钮同款 44×44 热区，由 X 图标触发 `OnClose`。
- `Close()`：`CloseEnabled=false` → 直接返回；`true` → 调用 `OnClose()`（不自行卸载，由控制器 `host.Remove`）。`OnClose` 为 `nil` 时安全忽略。
- `MaskClosable` 不在本组件内直接处理：由控制器组装 `OverlayLayer` 时取 `dialog.MaskClosable && layer.MaskClosable`，经 `OnDismiss` 调 `Close()` 或控制器关闭函数。

**实现要点（规格 §5 原文，开发依据）**：

内部 `cyDialogFrame`（自定义容器实现 `Layout/MinSize`）：
- `MinSize`：宽 = Width（被宿主钳制前），高 = 头部最小高 + 主体最小高 + 底部最小高（若 Height>0 则高=Height，宽=Width）；
- `Layout`：先放头部顶部（固定高），底部贴底（固定高），主体填中间；`BodyScroll=true` 时主体容器为 `Scroll`；
- 底板 `cyDialogSurface` 圆角白底 + 1px 边框近似（`canvas.Rectangle{CornerRadius:16}`）+ 实现 `Tappable` 吞点击；
- 关闭按钮：44×44 `surface2` 底、1px `border`、圆角 9、X 图标 19 `text2`。

## 6. 样式规范

- 底板：白底、圆角 16、1px 边框近似（规格实现要点：`cyDialogSurface` 圆角白底 + 1px 边框近似）；头部内边距 16×20、底部 12×20、主体内边距由 `BodyPadding` 给定。
- 头部：`HeaderGradient:true` 时为 `#f5f9ff→#fff` 纵向浅蓝渐变 + 底部 1px 边框；标题 19px 粗（紧凑 18），副标题 12.5px `text3` 距标题 4px。
- 关闭按钮：44×44、`surface2` 底、1px `border`、圆角 9、X 图标 19px `text2`；`ShowClose:false` 或 `CloseEnabled:false` 时不绘制。
- 主体滚动条宽 9px；底部按钮最小高 44（`Footer` 内容自定，自检/详情/帮助用 C19）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

圆角 16；白底；头部内边距 16×20，底部 12×20，主体滚动区自适应；底部按钮最小高 44；宽高不超过宿主 `cyCenter` 给定的最大比例；对话框外壳最小尺寸按 Width 与内容高计算（`MinSize`）。详情宽 900 时主体 3 列分区。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 标题为弹层主语义（读屏先读标题再读副标题 → 主体 → 底部按钮）；关闭按钮无文字，必须带读屏标签（如「关闭弹窗」）。
- 弹层打开期间由宿主遮罩拦截下层输入（模态语义）；`CloseEnabled:false` 时关闭路径仅剩底部明确按钮。
- 滚动条 9px 仅视觉；主体滚动可由触摸拖动或滚轮完成；正文对比度 ≥4.5:1（白底 `text` / `text2` / `text3` 取 §1.3 令牌）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C31-01` | 功能 | Given `Title/Subtitle/Width:980/Height:0/Body/Footer` When 布局于 1920×1080 宿主 | 宽 980；头部高随标题+副标题；主体填中间；底部贴底；总高 ≤0.94×1080 |
| `TC-C31-02` | 状态 | Given `CloseEnabled:false, ShowClose:true` When 布局并调用 `Close()` | 不绘制 X；`Close()` 不调用 `OnClose` |
| `TC-C31-03` | 状态 | Given `CloseEnabled:false` When 切换为 `CloseEnabled:true` 并重绘 | X 出现；`Close()` 调用 `OnClose` 一次；不自行从宿主移除 |
| `TC-C31-04` | 交互 | Given `CloseEnabled:true` When 点击 X | `OnClose` 调用一次 |
| `TC-C31-05` | 功能 | Given `Height:760, BodyScroll:false`（帮助）When 布局于 1366×768 | 高 760（若宿主钳制则按 MaxHeightRatio）；头部与底部固定、主体伸缩且不随主体滚动 |
| `TC-C31-06` | 功能 | Given `BodyScroll:true, Height:0` 且主体最小高 2000 When 布局于 1080 高屏幕 | 弹层总高被钳至 0.94×屏高；主体出现垂直滚动，头部与底部始终可见 |
| `TC-C31-07` | 状态 | Given `Footer:nil` When 布局 | 不绘制底部动作区；主体占满至底部内边距 |
| `TC-C31-08` | 状态 | Given `ShowHeader:false` When 布局 | 不绘制头部（含标题/副标题/关闭按钮）；主体自顶部开始 |
| `TC-C31-09` | 边界 | Given `Width:100` / `Width:5000`、`MaxHeightRatio:0.5` / `0.99` When 构造 | `Width` 钳制 360 / 1200；`MaxHeightRatio` 钳制 0.8 / 0.96，不 panic |
| `TC-C31-10` | 交互 | Given 弹层挂载于 C30 When 点击弹窗内空白 | 底板吞点击，不触发宿主遮罩 `OnDismiss` |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 头部（标题/副标题/渐变）、主体（滚动/内边距）、底部（对齐）三段尺寸与配色逐值符合 §5 C31；固定高帮助时头尾固定。
[ ] `CloseEnabled`、`ShowClose`、`ShowHeader`、`Footer`、`BodyScroll` 各开关组合表现正确；强制态无 X 且 `Close()` 无效。
[ ] 作为 O1/O7/O8 容器时宽 980/900/1120（紧凑 900）与 §6.9 度量一致；内容溢出时仅主体滚动。
[ ] 不负责显示隐藏与遮罩逻辑；`SetTitle/SetSubtitle/SetBody/SetFooter/Close` 已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C31 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `SetTitle/SetSubtitle/SetBody/SetFooter/Close` 见 §5 事件行，签名未列入附录 A | 按 `SetTitle(string)/SetSubtitle(string)/SetBody(fyne.CanvasObject)/SetFooter(fyne.CanvasObject)/Close()` 预留；开发前冻结到附录 A |
| 2 | `CyDialogOptions` 未在附录 A 展开；`BodyPadding` 类型为 `[4]float32` | 字段按 §5 参数表逐字；四元数组顺序为上 / 右 / 下 / 左（§5 参数表 `Padding` 同口径），实现前在附录 A 固化类型 |
| 3 | `MaskClosable` 的「取交集」执行位置未明确（组件内或控制器组装层时） | 按 §5 状态变化口径由控制器组装 `OverlayLayer` 时取交集；组件自身只持字段，不直接监听遮罩 |
| 4 | `cyDialogSurface` 的 1px 边框为「近似」（§5 实现要点） | 按圆角白底 + 最外层 1px 描边叠放实现；像素级以视觉走查为准，属 §1.5 允许近似 |
