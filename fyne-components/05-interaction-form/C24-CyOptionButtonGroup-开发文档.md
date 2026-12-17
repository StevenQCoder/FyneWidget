# C24 · CyOptionButtonGroup 选项按钮组 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C24` |
| 组件名称 | `CyOptionButtonGroup`（选项按钮组） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-radio-group` + `el-radio-button` | 实现文件 | `ui/cy_option_button_group.go` |
| 规格基线 | 规格书 v1.0 §5 C24 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C24-CyOptionButtonGroup-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C24 `CyOptionButtonGroup` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C24-CyOptionButtonGroup-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：选项按钮组：等高按钮单选，可带前置图标并在选中时切换为勾选图标；用于「打印机类型」（普通打印机 / 针式打印机）、「联数类型」（二联–七联 6 项，3 列×2 行）与「规格」（一等 / 二等 / 三等）。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（单行等分 / 网格换行两套布局 + 图标切换） · **DEMO 锚点**：`styles.css` `.opt-grid` / `.opt` / `.opt.active`；`app.js` 设置页 `renderPaperConfig` 中类型、联数、规格按钮组

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_option_button_group.go  # C24 实现：`CyOptionButtonGroup`、`OptionItem`、`cyOptionBtn` 按钮绘制、等分与网格布局、`Tappable`
├── cy_option_button_group_test.go  # C24 测试：TC-C24-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_option_button_group.go` | 是 | `CyOptionButtonGroup`、`OptionItem`、`cyOptionBtn` 按钮绘制、等分与网格布局、`Tappable` |
| `ui/cy_option_button_group_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标 | 业务包；纸张规格计算（`paperSpec` 由控制器完成）；C29（由父容器排列，本组件自带网格） |

## 4. 接口设计

```go
func NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup // 无 setter，重建实例
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C24-CyOptionButtonGroup-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 未列出 `NewCyOptionButtonGroup` 与 `CyOptionButtonGroupOptions`：按命名规则应为 `NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup`【待确认】。规格 §5 未具名 setter；与 C23 共用圆角底/边框绘制逻辑（实现要点）。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

未选（白底、1px `borderStrong`、字 `text2`）；选中（底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、字 `primary`、图标按 ActiveIcon）；按下瞬时；圆角 9；字号 14（网格 13.5，紧凑 12.5）；图标 17；图标文字间距 7。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无持久状态：选中项由 `Value` 决定；`Value/Options` 变化默认由控制器重建（如切换打印机类型后整组重建纸张区）。
- 命中：每个按钮整块为热区（高 = `MinHeight`，宽 = 单元格宽），实现 `fyne.Tappable`；点击非当前项 → `OnChanged(new)`；点击已选项 → 不回调。
- 按下瞬时：底色加深一档；无 hover 依赖。
- `Columns` 负值按 0 处理、大于 4 取 4；`MinHeight` 钳制 40–52；`Gap` 钳制 6–12。

**实现要点（规格 §5 原文，开发依据）**：

复用 `cyOptionCard` 的圆角底/边框绘制逻辑（简化为单行居中：图标+文字）；布局为单行等分 HBox 或 `Columns` 等分网格（C04）。

## 6. 样式规范

- 未选：白底、1px `borderStrong`、字 `text2`；选中：底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、字 `primary`，图标按 `ActiveIcon` 绘制；圆角 9。
- 字号 14（网格 13.5，紧凑 12.5）；图标 17px，图标与文字间距 7；按钮内文字单行居中。
- 复用 C23 `cyOptionCard` 的圆角底 / 边框绘制逻辑（简化为单行图标 + 文字），保持选中 / 未选 / 按下一套配色。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

`Columns=0` 单行等宽填满；`Columns>0` 等宽网格换行；按钮内文字单行不截断（联数 3 列需满足 1366 宽下每列 ≥72px）；按钮填充单元格宽度。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 选中态由「浅蓝底 + 蓝边 + 主色文字 + 勾选图标」多重编码，不单靠颜色；文字即选项语义。
- 按钮高 44–46 满足触摸目标 ≥44；列间距 8、行间距 8 满足间距要求且热区不重叠。
- 图标为装饰或第二重编码，读屏只读 `Label` + 选中状态。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C24-01` | 功能 | Given 类型 2 项 `Columns:0, MinHeight:46, Value:"dotmatrix"` When 布局 | 两按钮单行等宽、间距 10；「针式打印机」浅蓝底 + `#a9c3f5` 边 + `primary` 字 + `check` 图标 |
| `TC-C24-02` | 功能 | Given 联数 6 项 `Columns:3, MinHeight:44` When 布局 | 3 列 × 2 行等宽网格、行列间距 8；每个按钮高 ≥44；文字单行不截断 |
| `TC-C24-03` | 交互 | Given 选中「三联」When 点击「四联」 | `OnChanged` 调用一次并传入四联 `Value`；再次点击「四联」不回调 |
| `TC-C24-04` | 状态 | Given 选中「针式打印机」When 控制器重建为「普通打印机」选中 | 选中态移至 `normal`，图标切换为 `check`；本组件不自行处理联数隐藏 |
| `TC-C24-05` | 边界 | Given `Columns:7` / `MinHeight:20` / `Gap:20` When 构造 | `Columns` 取 4、`MinHeight` 取 40、`Gap` 取 12，不 panic |
| `TC-C24-06` | 边界 | Given `Value:"none"` When 构造 | 无选中项渲染，不 panic |
| `TC-C24-07` | 布局 | Given 联数 3 列 When 父宽 1366（列宽 ≥72） | 按钮文字「二联」至「七联」完整显示、不截断；图标与文字间距 7 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 未选 / 选中 / 按下配色与圆角、字号、图标尺寸、间距符合 §5 C24，绘制逻辑与 C23 一致。
[ ] `Columns=0` 单行等分与 `Columns>0` 等宽网格换行两种布局正确。
[ ] 打印机类型、联数、规格三处配置按典型参数可复现；仅值变化时回调一次。
[ ] 不写纸张配置、不处理联动；构造与类型已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C24 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 构造函数 `NewCyOptionButtonGroup` 与 `CyOptionButtonGroupOptions` 未列入附录 A | 按命名规则预留 `NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup`；开发前补录附录 A |
| 2 | `OptionItem` 未在附录 A 定义；`Icon`/`ActiveIcon` 为空时的绘制规则仅以「可空」描述 | 字段按 §5 参数表：`Value/Label/Icon/ActiveIcon`；为空时不预留图标宽度与间距 |
| 3 | 无 setter：`Value/Options/Columns` 更新方式未冻结 | 默认由控制器重建实例；如需原地更新，先在附录 A 冻结 `SetValue/SetOptions/SetColumns` |
