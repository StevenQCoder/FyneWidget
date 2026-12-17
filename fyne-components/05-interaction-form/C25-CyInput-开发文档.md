# C25 · CyInput 输入框 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C25` |
| 组件名称 | `CyInput`（输入框） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-input`（`type` / `placeholder` / `disabled` / `prefix-icon`）+ `el-input-number`（`min` / `max`）+ `el-form-item`（`label` / `required` / `help` / `error`） | 实现文件 | `ui/cy_input.go` |
| 规格基线 | 规格书 v1.0 §5 C25 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C25-CyInput-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C25 `CyInput` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C25-CyInput-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：带外框装饰的输入框：内嵌 `widget.Entry` 负责文本编辑，自绘外框负责常态 / 聚焦 / 错误 / 禁用四态；覆盖任务数据获取接口表单（地址、凭据、间隔、超时）、SSE 推送接口地址（裸输入态）与日志搜索框（前缀放大镜）；实现 `CyField` / `CyValueField` 契约，是 C29 表单的唯一文本输入实现。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（Entry 封装 + 外框自绘四态 + 聚焦判定 + 校验接口） · **DEMO 锚点**：`styles.css` `.input` / `.field` / `.field-label` / `.field-help` / `.field-err` / `.search-input`；`app.js` 设置表单、推送地址行、日志搜索框

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_input.go          # C25 实现：`CyInput`、`CyInputOptions`、`cyInputDecor`（装饰容器 + Layout + Renderer 四态）、聚焦/错误状态、`CyField`/`CyValueField` 实现
├── cy_input_test.go     # C25 测试：TC-C25-xx + 可选黄金截图
├── cy_input_decor.go    # 可选拆分：`cyInputDecor` 绘制与布局（若单文件过长）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_input.go` | 是 | `CyInput`、`CyInputOptions`、`cyInputDecor`（装饰容器 + Layout + Renderer 四态）、聚焦/错误状态、`CyField`/`CyValueField` 实现 |
| `ui/cy_input_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `cy_input_decor.go` | 按需 | 可选拆分：`cyInputDecor` 绘制与布局（若单文件过长） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`strconv`、`strings`；C01 令牌、C02 图标、`widget.Entry` | 业务包；C29（表单容器只依赖 `CyField` 接口）；URL 格式等业务校验（经 `ValidateFn` 由控制器注入） |

## 4. 接口设计

```go
func NewCyInput(o CyInputOptions) *CyInput
func (i *CyInput) FieldKey() string
func (i *CyInput) CanvasObject() fyne.CanvasObject
func (i *CyInput) Validate() error
func (i *CyInput) SetError(msg string)
func (i *CyInput) ClearError()
func (i *CyInput) Value() string
func (i *CyInput) SetValue(v string)
func (i *CyInput) SetDisabled(b bool)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C25-CyInput-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结 `NewCyInput(o CyInputOptions) *CyInput` 与全部方法：`FieldKey/CanvasObject/Validate/SetError/ClearError/Value/SetValue/SetDisabled`。注意：附录 A 的 `CyInputOptions` 未包含 `Error` 与 `ValidateFn`（§5 参数表有 `Error`，§5 实现要点 8 有 `ValidateFn`），且 `Min/Max` 类型在 §5 为 `float32`、在附录 A 为 `float64`，见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

常态（白底、1px `borderStrong`、圆角 8/9）；聚焦（边 `primary` + 外圈 3px `rgba(37,99,235,.11)` 聚焦环）；错误（边 `blocked` + 3px `rgba(220,38,38,.09)` 环，下方红色错误行出现，标签/帮助仍在）；禁用（不透明度降低、无光标）；数值非法（`number` 保存时由控制器钳制，组件 `Validate()` 对非数字返回「请输入数字」错误）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：外框视觉四态（常态 / 聚焦 / 错误 / 禁用）+ 文本值；状态由 `Error`、`Disabled`、当前焦点决定，错误态优先级最高。
- 聚焦判定：`cyInputDecor.refreshFocus()` 通过 `canvas.Focused() == entry` 查询（`fyne.Canvas` 提供 `Focused() fyne.Focusable`），在 `entry.OnCursorChanged` 与控制器显式 `decor.SetFocused(true)` 时刷新；失焦时恢复常态。
- 错误态：`SetError(msg)` 置 `Error` 并刷新 → 边 `blocked` + 外圈 3px `rgba(220,38,38,.09)` + 错误行出现；`ClearError()` / `SetError("")` 置空并刷新；`OnChanged` 默认自动清除已有错误。
- `Validate()`：`Required && trim(Value)==""` → `请填写{Label}`；`Kind=="number"` 且 `strconv.ParseFloat` 失败 → `请输入有效数字`；配置 `ValidateFn` → 返回其错误；否则 `nil`。空值且非必填的 `number` 字段视为使用默认值，不报错。
- `SetValue(v)`：同步写入 `entry.Text` 并刷新（不触发 `OnChanged`）；`SetDisabled(true)` 禁用 `entry` 并把外框切为禁用配色。
- `SetError/ClearError/SetValue/SetDisabled` 均不重建 `Entry`，避免丢失焦点与未完成的中文输入法组合串。

**实现要点（规格 §5 原文，开发依据）**：

1. **编辑内核使用 `widget.Entry`**（保证光标、选区、复制粘贴、中文输入法），不自行实现文本编辑。
2. **外框自绘**：`cyInputDecor`（自定义容器，实现 `fyne.Layout`）负责绘制完整输入框：`surface` 底、圆角 `Radius`、1px 描边；内部按「左内边距 12 → [可选前缀图标区 18+间距 8] → Entry 弹性 → 右内边距 12」布局，并将 Entry 分配到 `MinHeight` 高（`Layout` 中 `entry.Resize(fyne.NewSize(w, MinHeight))`）。
3. **隐藏 Entry 原生边框**：`CyTheme.Color()` 将 `ColorNameInputBackground` 与 `ColorNameInputBorder` 映射为全透明（仅 C25/C26 使用这两个色名，其它组件均为自绘，不受影响）；Entry 只负责文字、光标（主色）、选择（`primarySoft`）、输入法候选定位。
4. **聚焦/错误视觉**：`cyInputDecor` 的 Renderer 按状态绘制：常态 1px `borderStrong`；聚焦 1px `primary` + 外圈 3px `rgba(37,99,235,.11)` 光晕（光晕绘制在框外 3px 范围内，通过给控件预留 3px 外边距不遮挡相邻内容）；错误 1px `blocked` + 外圈 3px `rgba(220,38,38,.09)`。聚焦判定：`decor.refreshFocus()` 通过 `canvas.Focused() == entry` 查询（`fyne.Canvas` 提供 `Focused() fyne.Focusable`），在 `entry.OnCursorChanged` 与控制器显式 `decor.SetFocused(true)` 时刷新；`Error != ""` 时错误态优先于聚焦态。
5. **禁用**：`entry.Disabled = true`（或调用 `entry.Disable()`），外框底降为 `#f6f7f9`、文字 `#b6c0cc`。
6. **错误行**：组件自行渲染错误行（12.5px `blocked`，距输入框 6px），**不使用** `Entry.SetValidationError`（避免 Entry 在框下追加内置错误文案导致重复与位置错乱）。
7. **数值校验**：`Kind="number"` 时 `Validate()` 做 `strconv.ParseFloat`（空值：`Required` 则报「必填」，否则视为默认值）；`Min/Max` 为 `float64`，默认 0 不限制，仅当 `Min>0`/`Max>0` 时分别做下限/上限校验；业务限制值（间隔 5/600、超时 1/60）由调用方传入；保存时钳制，不在输入过程中阻断键入。
8. **校验规则**：`Validate()` 顺序：`Required && trim(Value)==""` → 返回「请填写{Label}」；`Kind=="number"` 解析失败 → 「请输入有效数字」；若配置了 `ValidateFn func(value string) error` → 返回其错误（如任务地址 URL 格式校验）。`SetError(msg)` 设置 `Error` 并刷新；`ClearError()` 置空并刷新；`OnChanged` 触发时默认自动清除当前错误（不设开关，符合 DEMO `input` 事件移除红框）。

## 6. 样式规范

- 外框：`surface` 底、圆角 `Radius`（默认 8）、1px `borderStrong`；聚焦 1px `primary` + 外圈 3px `rgba(37,99,235,.11)`；错误 1px `blocked` + 外圈 3px `rgba(220,38,38,.09)`；禁用底 `#f6f7f9`、文字 `#b6c0cc`。
- 内部布局（`cyInputDecor` 实现 `fyne.Layout`）：左内边距 12 → 可选前缀图标区（18 + 间距 8）→ `Entry` 弹性 → 右内边距 12；`Entry` 高度分配为 `MinHeight`。
- 文本：`Entry` 仅负责文字/光标（主色）/选择（`primarySoft`）；占位文 `text3`；标签 13px 粗 + 红色 `*`；帮助 12px `text3`；错误行 12.5px `blocked` 距输入框 6px。
- 标签行高 20、与输入框间距 7；帮助/错误行条件显示；字段整体宽度撑满父容器；单行不换行（横向滚动由 `Entry` 承担）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

字段整体宽度撑满父容器；标签行（高 20 + 下间距 7）；输入框固定高 `MinHeight`；帮助行/错误行条件显示；输入框内文本左内边距 12（有前缀图标时前缀区 38 + 文本区从 38 起）；单行不换行（按字符横向滚动，Fyne Entry 自带）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 标签文本与该输入框的关联在视觉上由「标签 → 控件」纵向相邻表达；`Label` 为空（搜索框/推送地址）时语义由上下文（卡头标题、按钮文案）提供，读屏标签由 `Key` 或外部 `A11yLabel` 补充。
- 错误必须同时有红色描边与文字错误行（颜色 + 文字双编码），不只用红框；错误文案应可读（≥12.5px、`blocked` 在 `surface` 上对比度达标）。
- 触摸目标：输入框高默认 46（≥44），紧凑最小 40；表单内字段间距 14，不重叠。
- 不使用 hover 才可见的提示；`Help` 常驻显示在标签下方。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C25-01` | 功能 | Given `Label:"任务地址", Required:true, MinHeight:46, Radius:8` When 布局 | 标签 13px 粗后跟红色 `*`；输入框高 46、圆角 8；标签行与输入框间距 7 |
| `TC-C25-02` | 状态 | Given 输入框未聚焦 When 点击进入 | 边变 `primary` 并出现 3px 外圈 `rgba(37,99,235,.11)`；失焦恢复 1px `borderStrong` |
| `TC-C25-03` | 状态 | Given 已聚焦 When `SetError("地址格式无效")` | 边变 `blocked`、外圈 `rgba(220,38,38,.09)`，框下 6px 出现红色错误行（错误优先于聚焦）；`ClearError()` 后恢复聚焦态 |
| `TC-C25-04` | 状态 | Given 错误态 When 再键入任意字符 | 默认自动清除错误，错误行消失、描边恢复 |
| `TC-C25-05` | 功能 | Given `Key:"taskUrl", Required:true, Value:"  "` When `Validate()` | 返回错误「请填写任务地址」 |
| `TC-C25-06` | 功能 | Given `Kind:"number", Value:"abc"` When `Validate()` | 返回「请输入有效数字」；`Value:"30"` 时返回 nil |
| `TC-C25-07` | 状态 | Given `Value:"旧"` When `SetValue("新")` | `Entry` 文本变为「新」，`Value()` 返回「新」，不触发 `OnChanged`；焦点与光标状态保留 |
| `TC-C25-08` | 状态 | Given `Disabled:false` When `SetDisabled(true)` | 底变 `#f6f7f9`、文字 `#b6c0cc`，键入无效；`SetDisabled(false)` 恢复可输入 |
| `TC-C25-09` | 功能 | Given `Kind:"password", Value:"secret"` When 布局 | 文本以掩码显示；`Value()` 仍返回明文 |
| `TC-C25-10` | 布局 | Given `PrefixIcon:"search", MinHeight:44, Radius:9` When 布局 | 左侧图标区 38px、文本区自 38px 起；高 44、圆角 9 |
| `TC-C25-11` | 边界 | Given `MinHeight:20` / `80`、`Radius:2` / `30` When 构造 | `MinHeight` 钳制为 38 / 54，`Radius` 钳制为 6 / 12，不 panic |
| `TC-C25-12` | 交互 | Given `OnSubmitted` 已设置 When 输入框内回车 | `OnSubmitted(value)` 调用一次，参数为当前文本 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 外框四态（常态 / 聚焦 / 错误 / 禁用）的描边、聚焦环、底色与 §5 C25 及实现要点 1–8 一致；错误行不使用 `Entry.SetValidationError`。
[ ] `CyField` / `CyValueField` 全部方法可用；`Validate()` 三条规则顺序正确。
[ ] `Entry` 原生编辑能力（光标、选区、复制粘贴、中文输入法）可用；主题透明映射仅影响输入框背景/边框色名。
[ ] `number` 不在键入时阻断，钳制由控制器保存时处理；`password` 掩码正确且 `Value()` 返回明文。
[ ] 偏差项（`Error`/`ValidateFn` 字段、`Min/Max` 类型）已在 §10 标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C25 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 附录 A `CyInputOptions` 未列 `Error` 与 `ValidateFn`（§5 参数表列 `Error`，§5 实现要点 8 提到 `ValidateFn func(value string) error`） | `Error` 以 `SetError/ClearError` 为运行时入口；`ValidateFn` 是否进入 `CyInputOptions` 须先补录附录 A 并冻结字段名 |
| 2 | `Min` / `Max` 类型冲突：§5 参数表为 `float32`，附录 A 为 `float64` | 实现以附录 A `float64` 为准预留；同步修正 §5 参数表或附录 A，二者统一后再编码 |
| 3 | §5 参数表 `Min`/`Max` 默认值与范围描述（`Min` 间隔 5、超时 1；`Max` 间隔 600、超时 60）为业务取值，组件默认值 0 表示不限制 | 组件仅在 `Max>0` 时做范围判断；具体限制值由调用方传入，不在组件内硬编码 |
| 4 | `OnChanged` 自动清错误的开关未参数化（§5 实现要点 8：默认清除） | 按默认清除实现；是否增加开关不在规格内，不新增参数 |
