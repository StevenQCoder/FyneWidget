# C29 · CyForm 表单容器 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C29` |
| 组件名称 | `CyForm`（表单容器） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-form`（`model` / `rules` / `label-position="top"`）+ `el-form-item`（`prop` / `required` / `error`） | 实现文件 | `ui/cy_form.go` |
| 规格基线 | 规格书 v1.0 §5 C29 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C29-CyForm-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C29 `CyForm` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C29-CyForm-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：表单容器：以 `CyField` 接口统一编排 `CyInput` / `CySelect` / `CySwitch` 等字段，按 `Columns` 等权跨列网格排布（`Wide=true` 跨全行），提供 `Validate()` 校验编排、`Submit()` 提交入口与底部动作栏；用于系统设置页「打印任务数据获取接口」表单。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（跨列网格布局 + 校验编排 + 动作栏对齐） · **DEMO 锚点**：`styles.css` `.form-grid` / `.form-actions` / `.field`；`app.js` `renderSettingsForm` 表单区与动作栏

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_form.go           # C29 实现：`CyForm`、`CyFormOptions`、`FormField`、`cySpanGridLayout`（跨列网格）、动作栏布局、`Validate/Submit/ClearErrors/SetFieldError/AddField`
├── cy_form_test.go      # C29 测试：TC-C29-xx + 可选黄金截图
├── cy_span_grid.go      # 若 `cySpanGridLayout` 同时供 C12 使用，可抽为共享布局文件
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_form.go` | 是 | `CyForm`、`CyFormOptions`、`FormField`、`cySpanGridLayout`（跨列网格）、动作栏布局、`Validate/Submit/ClearErrors/SetFieldError/AddField` |
| `ui/cy_form_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `cy_span_grid.go` | 按需 | 若 `cySpanGridLayout` 同时供 C12 使用，可抽为共享布局文件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、`CyField` / `CyValueField` 契约（附录 A） | 业务包；C25/C26/C27 具体类型（只依赖 `CyField` 接口）；具体保存/测试连接逻辑（由 `OnSubmit` 与按钮回调交给控制器） |

## 4. 接口设计

```go
func NewCyForm(o CyFormOptions) *CyForm
func (f *CyForm) AddField(field CyField, wide bool)
func (f *CyForm) Validate() bool // 全量 ClearErrors → 逐字段校验并对全部失败字段 SetError → 返回是否全部通过
func (f *CyForm) Submit()        // 仅 Validate() 全部通过时调用 OnSubmit
func (f *CyForm) ClearErrors()
func (f *CyForm) SetFieldError(key, msg string)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C29-CyForm-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyForm(o CyFormOptions) *CyForm`；`CyField` 接口（`FieldKey/CanvasObject/Validate/SetError/ClearError`）与 `CyValueField` 扩展在附录 A 定义；`CyFormOptions` 字段仅在 §5 参数表（`Fields/Columns/ColumnGap/RowGap/Actions/ActionsAlign/Padding/ShowErrorSummary/OnSubmit`）。`AddField/Validate/Submit/ClearErrors/SetFieldError` 列于附录 A 注释行，未给出 `func` 签名。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`Validate()` 统一策略：先 `ClearErrors()` 全量清除 → 按 `Fields` 顺序逐字段 `Validate()` 并对**全部失败字段** `SetError(msg)`，记录首个失败字段用于聚焦/滚动 → 返回是否全部通过；`ShowErrorSummary=true` 时汇总全部错误。`Submit()`：仅在 `Validate()` 全部通过时调用 `OnSubmit`。字段错误态由字段组件自身视觉呈现（C25 红框+错误行）。`Actions` 中 `nil` 仅在 `ActionsAlign:"between"` 时生成权重 1 的弹性空白。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无数据状态：仅维护字段引用列表 `[]FormField` 与错误选中项（`key, msg`）；值全部在字段对象中。
- 布局：`cySpanGridLayout`（复用 C12 内部跨列网格逻辑）：`Columns` 等权列、列间距 `ColumnGap`、行间距 `RowGap`；字段从第 0 列顺序放置，`Wide=true` 占满整行并换行；每行高度取该行最高字段的 `MinSize().Height`。
- 动作栏：位于字段网格下方；上边框 1px `border`、上外边距 16、内边距 14×16；`ActionsAlign:"between"` 时 `nil` 生成权重 1 的弹性空白（等价 `C04` 行布局权重），`start/end` 时其余空间留在尾部/首部。
- `Validate()`：遍历 `Fields` → `f.Field.ClearError()` → 若 `err := f.Field.Validate(); err != nil` → `f.Field.SetError(err.Error())`、记录 `key,msg`、返回 `false`；遍历结束返回 `true`。注意「先清全部再校验」还是「逐字段先清后验」以规格「逐字段 ClearError() → Validate()；首个失败字段 SetError 并记录」为准。
- `Submit()`：`if !Validate() { return }` → 调用 `OnSubmit()`（`nil` 安全）。`ClearErrors()`：遍历字段 `ClearError()` 并清记录。`SetFieldError(key,msg)`：按 `FieldKey()` 匹配设置错误；未匹配记调试日志。
- `AddField(f, wide)`：追加到字段列表并重建网格；`Columns` 超出 1–3 取边界值，间距钳制 8–20，`Padding` 各分量钳制 0–20。

**实现要点（规格 §5 原文，开发依据）**：

`cyForm` 组合容器 + `cySpanGridLayout`（复用 C12 内部布局）；`Actions` 使用 HBox（支持 `nil` 占位生成弹性空白：使用 C04 行布局权重或在 `between` 下将 `nil` 视为权重 1 的空容器）。

## 6. 样式规范

- 字段网格间距：`ColumnGap` / `RowGap` 默认 14（DEMO 列间距 16 可显式传入）；字段标签 / 错误样式由字段组件自身负责（C25/C26/C27）。
- 动作栏：上边框 1px `border`、上外边距 16、内边距 14×16；按钮间距由 `Actions` 排布给定（默认 8–10，与 C19 约定一致）；`ActionsAlign:"end"` 右对齐、「start」左对齐、「between」两端对齐。
- 容器本身无底色与边框（透明、无圆角），底色由所在 C05 卡片提供；`Padding` 仅作用于字段区外沿。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

字段网格使用加权跨列布局（`Wide=true` 跨全行）；字段默认占 1 列；动作栏位于字段区下方，上边框 1px `border`、上外边距 16、内边距 14×16、两端对齐；字段纵向排布：标签行→控件→帮助→错误（由字段控件负责）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 字段标签 / 必填标记 / 帮助文 / 错误行由各 `CyField` 组件呈现；表单保证顺序阅读（字段按 `Fields` 顺序、动作栏在最后）。
- 错误以字段自身红色描边 + 文字错误行双编码；`ShowErrorSummary=true` 时汇总区同样以文字列出错误。
- 触摸目标：字段默认高 ≥44（C25 `MinHeight:46`、C26 46、C27 46），动作栏按钮 `md`（42）或 `lg`（54）按场景选择；动作栏 `Padding` 保证按钮间 ≥8 间距。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C29-01` | 功能 | Given 7 字段 `Columns:2, ColumnGap:16, RowGap:14` When 布局 | 首行「任务地址」跨两列；其后字段两列等宽排列；列间距 16、行间距 14；动作栏在字段下方 |
| `TC-C29-02` | 交互 | Given 任务地址为空且 `Required:true` When `Validate()` | 返回 false；仅任务地址字段出现错误行「请填写任务地址」；其余字段不置错；`OnSubmit` 未调用 |
| `TC-C29-03` | 交互 | Given 所有字段合法 When `Submit()` | `Validate()` 返回 true；`OnSubmit` 调用一次 |
| `TC-C29-04` | 交互 | Given 任务地址非法（`ValidateFn` 返回错误）When `Submit()` | `OnSubmit` 不调用；地址字段错误行显示对应错误 |
| `TC-C29-05` | 状态 | Given 已有错误 When `ClearErrors()` | 全部字段错误行清除；再次 `Validate()` 重新逐字段校验 |
| `TC-C29-06` | 功能 | Given 字段键 `taskUrl` When `SetFieldError("taskUrl", "地址无效")` | 该字段显示错误行；其他字段不受影响；`SetFieldError("taskUrl", "")` 清除 |
| `TC-C29-07` | 布局 | Given `Actions:[a, b, nil, c], ActionsAlign:"between"` When 布局 | a、b 靠左相邻，c 靠右，`nil` 处为弹性空白；动作栏上边框 1px、上外边距 16、内边距 14×16 |
| `TC-C29-08` | 状态 | Given 已构建表单 When `AddField(newField, true)` | 新字段追加到网格末尾并独占一行；既有字段引用与值不变 |
| `TC-C29-09` | 边界 | Given `Columns:0` / `Columns:9`、`RowGap:2` / `RowGap:40` When 构造 | `Columns` 取 1 / 3，`RowGap` 取 8 / 20，不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 字段按 `Fields` 顺序与 `Columns` 等权网格排布，`Wide=true` 跨全行；动作栏位置、上边框、内边距与 `ActionsAlign` 符合 §5 C29。
[ ] `Validate()` / `Submit()` 编排语义正确：首个失败字段置错并阻断提交；全部通过才调用 `OnSubmit` 一次。
[ ] `ClearErrors` / `SetFieldError` / `AddField` 可用（签名待确认）；系统设置表单 7 字段 + 动作栏可按基础用法复现。
[ ] 仅依赖 `CyField` 接口，不引用 C25/C26/C27 具体类型；不依赖业务包。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C29 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `CyFormOptions` 结构体未在附录 A 展开 | 字段按 §5 参数表逐字：`Fields/Columns/ColumnGap/RowGap/Actions/ActionsAlign/Padding/ShowErrorSummary/OnSubmit`；开发前补录附录 A |
| 2 | `AddField/Validate/Submit/ClearErrors/SetFieldError` 仅在附录 A 注释行与 §5 出现，未给 `func` 签名 | 按 §5 语义预留：`AddField(f CyField, wide bool)`、`Validate() bool`、`Submit()`、`ClearErrors()`、`SetFieldError(key, msg string)`；开发前冻结 |
| 3 | `Validate()` 的清理策略存在两种读法：状态变化写「逐字段 ClearError() → Validate()」，实现要点写「逐字段 ClearError() → Validate()；首个失败字段 SetError 并记录」 | 按「每个字段先 ClearError 再 Validate，遇到首个失败即停」实现：失败字段之后的既有错误保留、失败字段之前的错误被清除；如评审期望「先清全部再校验」，需在规格 §5 C29 明确后再改 |
| 4 | `ColumnGap` 默认 14 与 DEMO 列间距 16 不一致（§5 表内同时注明「默认 14（列间距，DEMO 16）」） | 默认值按 14；设置页由调用方显式传 `ColumnGap:16` 复现 DEMO |
| 5 | `FormField` 类型与 `Actions` 中 `nil` 的弹性语义未在附录 A 定义 | `FormField{Field CyField; Wide bool}`；`nil` 仅在 `ActionsAlign:"between"` 下生成权重 1 弹性空白（规格 §5 参数表 `ActionsAlign` 行） |
