# C30 · CyOverlayHost 弹层宿主 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C30` |
| 组件名称 | `CyOverlayHost`（弹层宿主） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-dialog` 的 `modal` / `append-to-body` / `close-on-click-modal` 与 `z-index` 管理机制 | 实现文件 | `ui/cy_overlay_host.go` |
| 规格基线 | 规格书 v1.0 §5 C30 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C30-CyOverlayHost-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C30 `CyOverlayHost` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C30-CyOverlayHost-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：弹层宿主：承载全应用所有页面内弹层与 Toast 的叠放（`Z` 升序 Stack），按层绘制全屏遮罩与居中内容、转发遮罩点击给 `OnDismiss`；是「模态、Toast、日历、帮助、断连提示」共存与层序管理的唯一入口（登录层 z500 由 C03 单独承载，不入本宿主）。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（Stack 叠层管理 + 遮罩命中 + 居中钳制） · **DEMO 锚点**：`app.js` `showModal` / `closeModal` / `toast` 的 `z-index` 管理；`styles.css` `.modal-mask` / `.modal` / `.toast-stack`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_overlay_host.go   # C30 实现：`CyOverlayHost`、`OverlayLayer`、`Z*` 常量、`DefaultMaskColor`、`cyMask`（遮罩绘制 + Tappable）、`cyCenter`（最大占屏比布局）
├── cy_overlay_host_test.go  # C30 测试：TC-C30-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_overlay_host.go` | 是 | `CyOverlayHost`、`OverlayLayer`、`Z*` 常量、`DefaultMaskColor`、`cyMask`（遮罩绘制 + Tappable）、`cyCenter`（最大占屏比布局） |
| `ui/cy_overlay_host_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C31/C32/C33/C34/C35（作为层内容） | 业务包；登录层（由 C03 单独承载）；页面内容与路由（由 C03 与控制器处理） |

## 4. 接口设计

```go
func NewCyOverlayHost(o CyOverlayHostOptions) *CyOverlayHost
func (h *CyOverlayHost) Show(l OverlayLayer) // 同 ID 覆盖
func (h *CyOverlayHost) Remove(id string)
func (h *CyOverlayHost) RemovePrefix(prefix string)
func (h *CyOverlayHost) IsOpen(id string) bool
func (h *CyOverlayHost) Clear()
func (h *CyOverlayHost) Count() int
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C30-CyOverlayHost-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结：`NewCyOverlayHost() *CyOverlayHost`、`OverlayLayer` 结构、`OverlayZ*` 常量、`DefaultMaskColor`，以及 `Show/Remove/RemovePrefix/IsOpen/Clear/Count` 方法签名。注意：§5 参数表列出的 `MaxWidthRatio/MaxHeightRatio` 在附录 A 的构造签名中无对应入参，见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

层集合变化 → 按 `Z` 升序重建 Stack 子对象（`Show` 新层高于旧层时自动置顶；同层后者在上）；全部关闭后宿主透明且不拦截触摸。遮罩层点击：调用 `OnDismiss()` 并**不自动移除**（由控制器决定关闭或忽略）；内容区点击不触发遮罩关闭（各弹层底板为可吞掉点击的自定义面）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：`layers` 有序集合（按 `Z` 升序；同 `Z` 后加入者在上）；`Show` 同 ID 先移除旧层再按新 `Z` 插入；`Remove`/`RemovePrefix`/`Clear` 删除后重建 Stack 子对象。
- 每层渲染结构：`Stack[cyMask(全屏), cyCenter(content)]`；无 `Mask` 的层仅 `cyCenter`，且宿主非内容区域不拦截触摸（`cyCenter` 不满屏可点）。
- `cyMask`：自绘 `canvas.Rectangle{FillColor: MaskColor}`，实现 `fyne.Tappable`；`Tapped` 时若所在层 `MaskClosable=true` 则调用 `OnDismiss()`，自身无视觉变化；`MaskClosable=false` 时吞掉点击不穿透下层。
- `cyCenter`：内容按 `MinSize` 居中，宽不超过 `MaxWidthRatio × 宿主宽`、高不超过 `MaxHeightRatio × 宿主高`；超出最大高度时由弹层内部自身滚动（如 C31 主体 `Scroll`、C32 描述区 `Scroll`），宿主不滚动。
- 命中顺序：Fyne 取最上层可点击对象；弹层底板（`cyDialogSurface`/`cyModalSurface`）实现了 `Tappable`，因此在内容区域内点击不会落到遮罩的 `Tapped`。
- `Count()` 返回当前层数（含 Toast 常驻层）；`IsOpen(id)` 判断指定层是否存在；`RemovePrefix` 删除所有以 prefix 开头的层（如 `"detail:"`、`"calendar:"`）。

**实现要点（规格 §5 原文，开发依据）**：

`cyMask` 自定义 Widget：Renderer 画 `canvas.Rectangle{FillColor: MaskColor}`，实现 `fyne.Tappable`：`Tapped` 时若层 `MaskClosable` 调 `OnDismiss`（自身无视觉变化）；**弹层内容底板**（`cyDialogSurface`/`cyModalSurface`）必须实现 `Tappable` 空实现，确保点击弹窗内空白区域不会穿透到下方遮罩（Fyne 命中测试取最上层可点击对象）；`Refresh` 时重建 Stack 对象并保持层顺序；登录态切换时控制器先 `Clear()` 再显示登录层。

## 6. 样式规范

- 遮罩：`DefaultMaskColor` `rgba(9,15,28,.58)` 全屏纯色矩形；无圆角、无动画（打开/关闭即时）。
- 内容：仅作为 `cyCenter` 的子对象居中摆放，宿主不自带底色、边框、圆角（由具体弹层 C31/C32/C33/C34 自绘）；宿主本身透明。
- 层序完全由 `Z` 常量决定，不通过视觉（阴影等）区分层级。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

宿主本身全屏（与根同尺寸），除子层外不绘制、不参与命中；每层结构 `Stack[cyMask(全屏), cyCenter(content)]`；`cyCenter` 将内容按其 `MinSize` 居中并钳制到最大宽高比例内；弹层超出最大高度时由弹层内部滚动。仅模态弹窗打开时遮罩拦截下层输入；Toast 层无遮罩、仅卡片区域拦截。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 弹层打开时上层遮罩拦截下层输入（`cyMask` 吞点击；模态时下层不可交互），焦点保持在弹层内（弹层内容不使用下层控件）。
- 无可见文字的遮罩不承担读屏语义；关闭与确认动作均由弹层内按钮的文案表达。
- 非模态 Toast 层 `Mask:false`，仅卡片区域拦截点击，不阻挡页面其他区域操作。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C30-01` | 功能 | Given 空宿主 When `Show` 三层 `Z` 依次为 300、150、230 | Stack 子对象顺序按 Z 升序（150→230→300）；`Count()` 返回 3；`Refresh()` 后顺序不变 |
| `TC-C30-02` | 状态 | Given 已显示 `ID:"block-modal"` When 再次 `Show` 同 ID、`Z` 由 200 改为 230 | 旧层被覆盖，仅保留一层且位置按新 Z 排列；`Count()` 不增加 |
| `TC-C30-03` | 交互 | Given 某层 `Mask:true, MaskClosable:true, OnDismiss:fn` When 点击内容区之外的遮罩 | `fn` 调用一次；层仍存在（未自动移除），`IsOpen` 为 true |
| `TC-C30-04` | 交互 | Given 某层 `MaskClosable:false` When 点击遮罩 | `OnDismiss` 不调用；点击被吞掉，不穿透到下层控件 |
| `TC-C30-05` | 交互 | Given 内容底板实现 `Tappable` When 点击弹层内部空白 | 不触发遮罩 `OnDismiss` |
| `TC-C30-06` | 状态 | Given 日历层 `calendar:statDate` 与 `calendar:qFrom` When `RemovePrefix("calendar:")` | 两层均被移除，其它层保留 |
| `TC-C30-07` | 状态 | Given 多层 When `Clear()` | 层数归零；宿主不绘制、不拦截触摸；`IsOpen` 全部 false |
| `TC-C30-08` | 布局 | Given 宿主 1920×1080、内容 `MinSize` 1500×1200 When `Show` | 内容被钳制在 0.94×宽与 0.94×高以内并居中，不溢出屏幕 |
| `TC-C30-09` | 边界 | Given `Shadow` 无关参数 When 空宿主 `Refresh()` / `Count()` | `Count()` 返回 0；不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 层序严格按 `ZToast 150 < ZModalConfirm 200 < ZDialog 210 < ZCheckDetail 230 < ZLinkAlert 240 < ZCalendar 260 < ZHelp 300` 升序渲染。
[ ] 遮罩色 `rgba(9,15,28,.58)`；`MaskClosable=true` 时点击遮罩调用 `OnDismiss` 且不自动移除；`MaskClosable=false` 吞点击不穿透。
[ ] 内容区点击不触发遮罩关闭（底板吞点击）；内容最大占屏 94% 且有内部滚动承接溢出。
[ ] 同 ID 覆盖、`RemovePrefix`、`Clear`、`IsOpen`、`Count` 行为正确；`MaxWidthRatio/MaxHeightRatio` 可配方式已在 §10 标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C30 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `MaxWidthRatio` / `MaxHeightRatio`（默认 0.94/0.94）在 §5 参数表列出，但附录 A 构造 `NewCyOverlayHost()` 无入参，也未提供 `Options` 或 setter | 实现以 0.94 作为包内常量默认；是否增加 `CyOverlayHostOptions` 或 `SetMaxRatio(w, h float32)` 须先补录附录 A 后再编码 |
| 2 | `Refresh()` 在 §5 方法中列出，附录 A 未单列（继承自 `widget.BaseWidget`） | 按 BaseWidget 约定覆写并保持签名 `Refresh()`；无需额外冻结 |
| 3 | `OverlayZToast(150)` 等常量写法与附录 A `ZToast = 150` 命名不一致（§6.1 装配步骤写法） | 以附录 A `Z*` 常量为准；装配示例中的 `OverlayZToast(150)` 视为同一常量的旧写法 |
