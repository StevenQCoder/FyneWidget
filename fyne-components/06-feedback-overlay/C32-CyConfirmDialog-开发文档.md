# C32 · CyConfirmDialog 二次确认 / 通知弹窗 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C32` |
| 组件名称 | `CyConfirmDialog`（二次确认 / 通知弹窗） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-message-box`（`type` / `title` / `message` / `confirmButtonText` / `cancelButtonText` / `showCancelButton`）+ `el-dialog` 内容插槽 | 实现文件 | `ui/cy_confirm_dialog.go` |
| 规格基线 | 规格书 v1.0 §5 C32 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C32-CyConfirmDialog-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C32 `CyConfirmDialog` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C32-CyConfirmDialog-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：二次确认 / 通知弹窗：图标块 + 标题 + 富文本动作说明（`Intro`）+ 描述（`Message`）+ 键值清单（C13 `boxed` 行）+ 提示条 + 双按钮（或通知态单按钮）；覆盖订单拦截、重新打印有效性、自动运行启停（含无法进入通知态）、退出登录与打印机连接断开提示五类高影响操作。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（多形态配置 + 富文本 + 清单 + 滚动约束） · **DEMO 锚点**：`styles.css` `.modal` / `.modal-icon` / `.auto-op` / `.rc-list` / `.rc-tip` / `.modal-actions`；`app.js` `openBlockModal` / `openReprintModal` / `openAutoConfirm` / `forcePause` / `openLogoutModal` / `showLinkAlert`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_confirm_dialog.go  # C32 实现：`CyConfirmDialog`、`CyConfirmOptions`、`cyModalSurface`（宽度/内边距/堆叠布局/描述区滚动）、图标块/Intro/Message/Rows/Tip 绘制、富文本解析、按钮编排
├── cy_confirm_dialog_test.go  # C32 测试：TC-C32-xx + 可选黄金截图
├── ui/cy_confirm_dialog_renderer.go  # 可选拆分：渲染器与 body/icon/vstack/panel/rows/actions 绘制（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_confirm_dialog.go` | 是 | `CyConfirmDialog`、`CyConfirmOptions`、`cyModalSurface`（宽度/内边距/堆叠布局/描述区滚动）、图标块/Intro/Message/Rows/Tip 绘制、富文本解析、按钮编排 |
| `ui/cy_confirm_dialog_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_confirm_dialog_renderer.go` | 按需 | 可选拆分：渲染器与 body/icon/vstack/panel/rows/actions 绘制（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标、C13（`boxed` 清单样式）、C19（按钮）、C30（宿主） | 业务包；弹窗文案与状态判定（由控制器按 §5 配置映射表传入）；C35 的撤销逻辑（由控制器处理） |

## 4. 接口设计

```go
func NewCyConfirmDialog(o CyConfirmDialogOptions) *CyConfirmDialog // 无 setter
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C32-CyConfirmDialog-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyConfirmDialog(o CyConfirmOptions) *CyConfirmDialog`（注意选项类型名为 `CyConfirmOptions`，非 `CyConfirmDialogOptions`）；`CyConfirmOptions` 字段按 §5 参数表。§5 说明提到的 `Tips []TipBlock` 扩展未进入参数表。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

按配置渲染不同形态（见下表）；按下按钮瞬时；无其它内部状态。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无内部状态机：形态完全由构造参数决定（图标/色调/标题/说明/清单/提示/按钮），无 setter（规格未列出）。
- 渲染顺序（纵向堆叠，`cyModalSurface`）：图标块 58×58（圆角 15，下间距 18；宽版内边距 22 时 16）→ 标题 22px → `Intro`（若有，下间距 10）→ `Message`（距标题 10）→ `Rows` 清单（`boxed`）→ `Tip`（上边距 9）→ 动作区（上边距 26；宽版 18）。
- 命中：内容底板实现 `Tappable` 吞点击；按钮区为 C19（`lg`），确认按钮样式由 `ConfirmKind` 决定（`danger` 红底、`primary` 主色底）；`ShowConfirm=false` 时仅渲染取消按钮且用主按钮样式。
- 高度约束：内容总高超出宿主可用高度时，仅描述/清单区滚动（`MaxDescHeight` 为 0 时上限由可用高度自动约束；>0 时取该值）；图标块、标题与动作区不滚动。
- `Width` 钳制 480–640，`Padding` 钳制 20–32；`IconTone` / `IntroTone` / `TipTone` / `ConfirmKind` 越界时回退默认值（`danger` / `default` / `info` / `primary`）。
- 富文本解析：`{b}…{/b}` → 粗体段（`widget.RichText` 或分段 `canvas.Text`）；`{br}` → 换行；未闭合标记按普通文本处理，不 panic。

**实现要点（规格 §5 原文，开发依据）**：

选项类型统一为 `CyConfirmDialogOptions`（替换旧名 `CyConfirmOptions`，不设别名）；内部 `cyModalSurface` 自定义容器（宽度 + 内边距 + 垂直堆叠 + 描述区 Scroll），`MinSize` 返回配置宽度与内容高；底板实现 `Tappable` 吞点击；富文本解析抽为同包共享解析器 `cyRichText`（C32 支持 `{b}/{br}`，C35 支持 `{b}/{code}/{br}`）；`IconTone` 只接受 `danger / primary / success`，越界回退 `danger`，不设 `"err"` 别名容错。

## 6. 样式规范

- 底板：白底、圆角 16、内边距 `Padding`（20–32，默认 28）；底板 `cyModalSurface` 吞点击。
- 图标块：58×58、圆角 15；`danger` 底 `#fdecec` 字 `#dc2626`，`primary` 底 `#eaf1ff` 字 `#2563eb`，`success` 底 `#e8f7ed` 字 `#16a34a`；块内图标 30px。
- `Intro`：底 `surface2`、1px `border`、圆角 9、内边距 10×12、14px；粗体段 15.5px（颜色随 `IntroTone`：`default` 深色、`danger` 红、`success` 绿）。
- `Message`：15px `text2` 行高 1.75；`Tip`：内边距 9×12、圆角 9、12.5px（`info` / `warn` 配色见上）；`Rows`：C13 `boxed` 风格。
- 按钮：高 54、字号 16、等宽两列、间距 12；动作区上边距 26（宽版 18）；整体宽不超过屏宽 90%（与 `cyCenter` 共同保证）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

白底圆角 16、内边距 `Padding`；图标块 58×58 圆角 15、下间距 18（宽版 22 内边距时 16）；标题 22；描述块距标题 10；Intro 下间距 10；提示条上边距 9；动作区上边距 26（宽版 18），按钮等宽、间距 12、高 54、字号 16；内容高度超出可用高度时描述区滚动；宽不超屏宽 90%。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 标题为弹窗语义主入口；`Intro`/`Message`/`Rows`/`Tip` 依次可读；确认与取消按钮带可见文字，读屏顺序为 标题 → 描述 → 清单 → 提示 → 取消 → 确认。
- 破坏性操作同时由 `ConfirmKind:"danger"` 红色底 + 文案「确认拦截 / 确认退出」双编码；图标 `Icon` 为装饰性第二编码，不单独承载语义。
- 按钮高 54（≥52 关键确认）满足触摸基线；两按钮间距 12；点遮罩关闭属高风险误触，`MaskClosable` 默认 true 与规格一致，强制/通知关键场景由控制器传 false。
- `Tip` 与 `Intro` 的文字对比度：`warn` 字 `#a3650b` on `#fff7e8`、`info` 字 `primary` on `primarySoft`、`danger` 红字 on `surface2` 均满足 ≥4.5:1。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C32-01` | 功能 | Given 拦截配置（`Width:520, Padding:28, Icon:"alert", IconTone:"danger", ConfirmKind:"danger"`）When 布局 | 图标块 58×58 圆角 15、底 `#fdecec`、图标 `#dc2626`；标题 22px；按钮两枚等宽高 54 间距 12，确认按钮红底 |
| `TC-C32-02` | 功能 | Given 重打配置（`Width:600, Padding:22, Rows` 10 行 + `Tip` info）When 布局于 768 高宿主 | 总高不超宿主可用高；清单区可滚动且 `Tip` 与动作区保持可见 |
| `TC-C32-03` | 功能 | Given 通知态 `ShowConfirm:false, CancelText:"知道了"` When 布局并点击唯一按钮 | 仅一个主按钮样式按钮「知道了」；点击调用 `OnCancel` 一次，`OnConfirm` 不调用 |
| `TC-C32-04` | 状态 | Given 启停配置 `Icon:"pause", IconTone:"danger", Intro, IntroTone:"danger"` When 布局 | 标题「确认暂停自动运行？」；`Intro` 框显示 `{b}` 段 15.5px 红色粗体；`ConfirmKind:"danger"` |
| `TC-C32-05` | 交互 | Given `OnConfirm/OnCancel` 已设置 When 分别点击确认与取消 | 各调用一次对应回调；组件不自行关闭弹层（需控制器 `host.Remove`） |
| `TC-C32-06` | 功能 | Given `Message:"A{b}B{br}C"` When 布局 | A 后「B」为粗体，随后换行显示「C」；不出现字面 `{b}`/`{br}` 标记 |
| `TC-C32-07` | 边界 | Given `IconTone:"err"`、`TipTone:"unknown"`、`ConfirmKind:"x"` When 构造 | 回退为 `danger` / `info` / `primary`，记调试日志，不 panic |
| `TC-C32-08` | 边界 | Given `Width:300` / `900`、`Padding:10` / `50` When 构造 | `Width` 钳制 480 / 640；`Padding` 钳制 20 / 32 |
| `TC-C32-09` | 交互 | Given 弹窗挂载于 C30 When 点击弹窗内空白 | 底板吞点击，不触发宿主遮罩 `OnDismiss` |
| `TC-C32-10` | 布局 | Given `ShowConfirm:false` 且 `Rows` 为空、`Message` 为空 When 布局 | 不 panic；仅图标块 + 标题 + 单按钮，间距按规则收紧无重叠 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 五类业务弹窗（拦截 / 重打 / 启停与通知 / 退出 / 断连）的参数与文案可按 §5 配置映射表逐项复现；组件内无硬编码业务文案。
[ ] 图标块、`Intro`、`Message`、`Rows`（`boxed`）、`Tip`、按钮的尺寸/配色/间距与 §5 C32 一致；通知态仅单主按钮。
[ ] 回调仅触发 `OnConfirm` / `OnCancel`；不自动关闭、不执行撤销；`IconTone:"err"` 归并 `danger` 已在 §10 记录。
[ ] `Tips` 多条提示未实现（待确认），当前单 `Tip` 覆盖规格映射表全部场景。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C32 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 选项类型名：附录 A 为 `CyConfirmOptions`，不符合 `Cy<Name>Options` 统一规则（其余组件均为 `CyConfirmDialogOptions` 形态） | 实现按附录 A `CyConfirmOptions` 冻结名；是否更名为 `CyConfirmDialogOptions` 交评审，二者仅能保留一个 |
| 2 | `Tips []TipBlock` 多条提示在 §5 说明中提及为可选扩展，但未进入参数表、未在附录 A 定义 | 当前按单 `Tip`/`TipTone` 实现；启停「存在不可用项」需两条提示时，由控制器合并进主 `Tip`，或先补录参数表与附录 A 后扩展 |
| 3 | `IconTone` 取值：§5 参数表为 `danger / primary / success`，§6.8 装配矩阵写作 `"err"` | 以 §5 参数表为准，`"err"` 作为 `danger` 别名容错；同步修正 §6.8 文案 |
| 4 | `Rows` 元素类型 `KVRow` 未在附录 A 定义；`TipBlock` 未定义 | `KVRow{Label, Value string; Mono bool}`（与 C13 行结构同源）；`TipBlock` 若引入再定义，当前不实现 |
| 5 | 启停确认的 `Tip` 文案含 `{icon alert?}` 占位（§5 配置映射表「暂停」行） | 按 `warn` 提示条自带 info/alert 图标规则确定：暂停提示用 alert 图标（warn 语义），不把 `{icon}` 作为富文本标记解析 |
| 6 | 动态字段的 setter 未冻结 | 默认由 Controller 重建实例或 `Refresh()` 刷新；如需 `SetValue/SetChecked` 等，先更新附录 A |
