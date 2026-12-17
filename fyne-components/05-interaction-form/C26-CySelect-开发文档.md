# C26 · CySelect 下拉选择 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C26` |
| 组件名称 | `CySelect`（下拉选择） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-select` + `el-option`（`placeholder` / `disabled`） | 实现文件 | `ui/cy_select.go` |
| 规格基线 | 规格书 v1.0 §5 C26 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C26-CySelect-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C26 `CySelect` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C26-CySelect-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：下拉选择：包装 Fyne `widget.Select`，把「值 / 显示文」分离的选项映射到原生下拉菜单；用于「请求方式」（GET / POST）与「鉴权方式」（无需鉴权 / Bearer Token / API Key）；实现 `CyField` 契约，可放入 C29 表单。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低（`widget.Select` 封装与值映射） · **DEMO 锚点**：`styles.css` `.select` / `.field`；`app.js` 设置页 `renderSettingsForm` 中 `method` / `auth` 两个 `<select>`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_select.go         # C26 实现：`CySelect`、`CySelectOptions`、`SelectOption`、值/显示文映射、`CyField` 实现、可选 `cySelectFrame`
├── cy_select_test.go    # C26 测试：TC-C26-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_select.go` | 是 | `CySelect`、`CySelectOptions`、`SelectOption`、值/显示文映射、`CyField` 实现、可选 `cySelectFrame` |
| `ui/cy_select_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`widget`（包装 `widget.Select`）；C01 令牌 | 业务包；C29（表单容器只依赖 `CyField` 接口）；自定义下拉弹层（不替代原生菜单） |

## 4. 接口设计

```go
func NewCySelect(o CySelectOptions) *CySelect // 包装 widget.Select；不新增 SetValue/SetDisabled
func (s *CySelect) FieldKey() string
func (s *CySelect) CanvasObject() fyne.CanvasObject
func (s *CySelect) Validate() error
func (s *CySelect) SetError(msg string)
func (s *CySelect) ClearError()
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C26-CySelect-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCySelect(o CySelectOptions) *CySelect`，但 `CySelectOptions` 结构体字段仅在 §5 参数表（`Key/Label/Options/Value/Placeholder/Disabled/MinHeight/OnChanged`）。`CyField` 的 5 个方法由接口契约要求，签名未逐条列入附录 A。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

正常 / 展开（Fyne 原生弹出菜单）/ 禁用；选中项由 Value 映射回 Fyne `Options` 的显示文索引（`Select.Selected`）。错误态：`SetError(msg)` 时在下方显示红色错误行（边框变色通过外层 `cySelectFrame` 重绘——DEMO 中两个下拉均无校验错误，P1 视觉增强即可）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：原生 `widget.Select` 的当前选中索引（由 `Value` 反查 `Label` 初始化）；无错误态以外的自定义状态。
- 选中链路：原生菜单点击 → `Select.OnChanged(displayLabel)` → 反查 `Value` → 调用 `OnChanged(value)`；仅选中变化时触发一次。
- 错误态：`SetError(msg)` 设置非空错误文案 → 控件下方显示红色错误行（外边距由外层 `cySelectFrame` 承担）；`ClearError()` 移除；`Validate()` 恒 `nil`。
- 禁用：`Disabled=true` 调用 `Select.Disable()`，不响应点击；`MinHeight` 超出 40–52 取边界值，高度由父布局分配。

**实现要点（规格 §5 原文，开发依据）**：

包装 `widget.Select`：`Options=Labels`，`OnChanged` 将显示文反查为 Value；高度通过父布局分配固定 46（`container.New(layout.NewGridWrapLayout(fyne.NewSize(width,46))` 或自定义 `cyFixedHeightLayout`）；配色由 `CyTheme` 的 `InputBackground/InputBorder/Primary/Placeholder` 映射。

## 6. 样式规范

- 宽度撑满所在单元格；高度默认 46（40–52）；文字左对齐 15px；右侧下拉箭头由原生 `Select` 绘制；圆角 8。
- 配色由 `CyTheme` 的 `InputBackground / InputBorder / Primary / Placeholder` 映射；错误行 12.5px `blocked`，位置与 C25 错误行一致。
- 错误态边框变色依赖外层 `cySelectFrame` 重绘，属 P1 视觉增强，不影响验收。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

宽度撑满单元格；高度 46；文字左对齐 15px，右侧下拉箭头由原生绘制；圆角 8。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- `Label` 由组件绘制在控件上方（13px 粗）；原生 `Select` 的按钮文本为当前选中显示文，读屏可读。
- 下拉为 Fyne 原生弹出菜单（系统级触摸可点）；组件不削减其点击热区，控件高默认 46 ≥44。
- 选中语义由显示文直接表达（如「Bearer Token」），不依赖颜色；错误同时有文字错误行。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C26-01` | 功能 | Given `Options:[GET, POST], Value:"GET"` When 构造并布局 | 控件显示「GET」；高度 46、圆角 8；`CanvasObject()` 返回自身 |
| `TC-C26-02` | 功能 | Given 鉴权 3 项 `Value:"token"` When 原生菜单选择「API Key」 | `OnChanged("key")` 调用一次（参数为 `Value` 而非显示文） |
| `TC-C26-03` | 状态 | Given 未传 `Value` When 构造 | 默认选中第一项并以其 `Value` 为当前值 |
| `TC-C26-04` | 状态 | Given `Disabled:true` When 点击控件 | 不弹出菜单、不触发 `OnChanged` |
| `TC-C26-05` | 功能 | Given 任意配置 When `SetError("请选择")` 与 `ClearError()` | 下方出现 / 移除红色错误行；`Validate()` 始终返回 nil，`FieldKey()` 返回 `Key` |
| `TC-C26-06` | 边界 | Given `Options` 为空 When 构造 | 不 panic；`Validate()` 返回 nil |
| `TC-C26-07` | 边界 | Given `Label` 重复的两项 When 选择第二项 | 反查取首个匹配值并记录调试日志，不 panic |
| `TC-C26-08` | 布局 | Given `MinHeight:30` / `60` When 构造 | 高度分别钳制为 40 / 52 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 「显示文 ↔ 值」映射正确，`OnChanged` 只回传 `Value`。
[ ] 控件高 46、圆角 8、文字 15px 左对齐、右侧原生箭头；配色经 `CyTheme` 映射。
[ ] `CyField` 方法齐备（签名待确认）；错误行显示/清除正确；禁用后不可交互。
[ ] 未自绘下拉菜单，原生弹出触摸可点；不承担业务校验。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C26 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 附录 A 仅列 `NewCySelect(o CySelectOptions) *CySelect`，未展开 `CySelectOptions` 字段 | 字段按 §5 参数表逐字：`Key/Label/Options/Value/Placeholder/Disabled/MinHeight/OnChanged`；开发前补录附录 A |
| 2 | `CyField` 的 `FieldKey/CanvasObject/Validate/SetError/ClearError` 签名未逐条列入附录 A | 按附录 A `CyField` 接口定义实现并在文档中标注；开发前冻结到 `CySelect` 方法表 |
| 3 | `SetValue` / `SetDisabled` 未在 §5 具名 | 变更默认由控制器重建实例；如需原地更新，先在附录 A 冻结 |
| 4 | `SelectOption` 类型未在附录 A 定义 | 字段按 §5 参数表：`Value string`、`Label string` |
