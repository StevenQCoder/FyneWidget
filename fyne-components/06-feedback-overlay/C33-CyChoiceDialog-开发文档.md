# C33 · CyChoiceDialog 选项选择弹窗 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C33` |
| 组件名称 | `CyChoiceDialog`（选项选择弹窗） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-radio-group`（纵向）+ `el-dialog` 组合（替代触摸端过小的 `el-select` 下拉） | 实现文件 | `ui/cy_choice_dialog.go` |
| 规格基线 | 规格书 v1.0 §5 C33 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C33-CyChoiceDialog-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C33 `CyChoiceDialog` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C33-CyChoiceDialog-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：选项选择弹窗：图标块 + 标题 + 说明 + 大号纵向选项列表（当前项高亮并带「当前选中」徽标）+ 底部「关闭」；用于日志查询的「时间字段」弹窗（接收日志 / 打印日志的时间维度单选：按接收时间 / 按打印时间 / 按发货日期）。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（弹层框复用 + 可点选项行自绘 + 徽标） · **DEMO 锚点**：`styles.css` `.dim-modal` / `.dim-opt` / `.dim-opt.active` / `.dim-opt-badge`；`app.js` `openDimPicker` / `applyDim`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_choice_dialog.go  # C33 实现：`CyChoiceDialog`、`CyChoiceOptions`、`ChoiceOption`、`cyModalSurface` 复用、`cyChoiceRow` 行绘制、`Tappable`
├── cy_choice_dialog_test.go  # C33 测试：TC-C33-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_choice_dialog.go` | 是 | `CyChoiceDialog`、`CyChoiceOptions`、`ChoiceOption`、`cyModalSurface` 复用、`cyChoiceRow` 行绘制、`Tappable` |
| `ui/cy_choice_dialog_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标、C19（底部关闭按钮）、C30（宿主） | 业务包；查询维度字典 `QUERY_DIMS` 与查询逻辑（由控制器提供选项与处理回调） |

## 4. 接口设计

```go
func NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog // 无 setter；每次打开由控制器重建
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C33-CyChoiceDialog-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog`；`CyChoiceOptions` 字段按 §5 参数表（`Title/Description/Icon/Options/Value/Width/Padding/OnPick/OnClose`），附录 A 未展开结构体。规格 §5 未具名 setter。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

选项未选（`surface2` 底、1px `borderStrong`、圆角 10、高 54（紧凑 48）、字 15 粗 `text`、图标 20 `text3`）；选中（`primarySoft` 底、边 `#a9c3f5`、字 `primary`、图标 `check` 主色、右侧胶囊徽标「当前选中」11.5px 粗 `primary` 底 `#eaf1ff` 圆角 99 内边距 3×9）；按下瞬时；选项间距 10。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无持久状态：选中项由 `Value` 初始化并静态高亮；点击任意选项仅回调 `OnPick(value)`，组件内选中态不变（弹层随后由控制器关闭；若未关闭，仍显示原 `Value` 高亮）。
- 命中：每个选项行整块为热区（宽撑满、高 54/紧凑 48），实现 `fyne.Tappable`；当前行与未选行都可点、都回调。
- 渲染顺序：图标块 → 标题 → 说明 → 选项列表（距说明 16）→ 底部按钮区（距列表 26，「关闭」通栏）；内容不滚动。
- `Options` 为空时不 panic（列表为空）；超过 5 项仍全部渲染但不承诺单屏可见（调用方保证 1–5 项）。`Width` 钳制 380–600，`Padding` 钳制 20–28。
- 底板 `cyModalSurface` 实现 `Tappable` 吞点击；选项行点击不穿透至遮罩。

**实现要点（规格 §5 原文，开发依据）**：

与 C32 共用 `cyModalSurface`；选项行 `cyChoiceRow` 实现 `Tappable`（仅非当前项回调 `OnPick`；当前项点击无操作或也回调由控制器判断，DEMO 点击当前项关闭也可：`applyDim` 同样关闭，故点击任意项均回调 `OnPick`）；选项类型 `ChoiceOption{Value, Label string}`；无 setter，每次打开由控制器重建弹窗实例；图标色调固定为内部常量 `primary`，不新增参数。

## 6. 样式规范

- 底板白底、圆角 16、内边距 `Padding`（默认 24）；图标块 58×58、圆角 15、底 `#eaf1ff`、图标主色；图标块下边距 18。
- 选项未选：底 `surface2`、1px `borderStrong`、圆角 10、高 54（紧凑 48）、文字 15px 粗 `text`、左侧图标 20px `text3`；选中：底 `primarySoft`、边 `#a9c3f5`、字 `primary`、图标 `check` 主色、右侧徽标「当前选中」（11.5px 粗 `primary`、底 `#eaf1ff`、圆角 99、内边距 3×9）。
- 选项间距 10；按下瞬时底色加深一档；底部按钮区上边距 26、按钮通栏高 54（`lg`）。
- 标题字号与 C32 标题一致（22px 粗）；说明 13px 行高 1.65。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

白底圆角 16；图标块下边距 18；选项列表距说明 16；底部按钮区距列表 26、按钮通栏；内容不滚动（最多 5 项）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 选项即语义：文字 + 选中态由「浅蓝底 + 主色文字 + 勾选图标 +『当前选中』徽标」多重编码，不单靠颜色。
- 选项高 54（紧凑 48）≥44、间距 10，满足触摸目标与间距基线；整行可点，不要求精确点中文字。
- 标题与说明构成弹窗读屏顺序的前两项；底部「关闭」为唯一按钮，文字即语义。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C33-01` | 功能 | Given 3 项 `Value:"recv"` When 布局 | 「按接收时间」行为 `primarySoft` 底 + `#a9c3f5` 边 + `primary` 字 + `check` 图标 +「当前选中」徽标；其余行为 `surface2` 底 + `borderStrong` 边；项间距 10 |
| `TC-C33-02` | 交互 | Given 当前 `recv` When 点击「按打印时间」 | `OnPick("print")` 调用一次；组件不自行关闭、原「接收时间」行仍为高亮 |
| `TC-C33-03` | 交互 | Given 当前 `recv` When 点击已选中的「按接收时间」 | 同样调用 `OnPick("recv")` 一次（与 DEMO 点击当前项也关闭一致） |
| `TC-C33-04` | 交互 | Given `OnClose` 已设置 When 点击底部「关闭」 | `OnClose` 调用一次；`OnPick` 不调用；底部按钮为通栏 `lg`（高 54） |
| `TC-C33-05` | 布局 | Given `Width:460, Padding:24, Options` 5 项 When 布局于 768 高屏幕 | 总高 < 屏高；不出现滚动条；按钮与最后一项间距 26 |
| `TC-C33-06` | 边界 | Given `Options` 为空 When 构造并布局 | 不 panic；仅图标块、标题、说明与「关闭」按钮 |
| `TC-C33-07` | 边界 | Given `Width:300` / `800`、`Padding:10` / `40` When 构造 | `Width` 钳制 380 / 600；`Padding` 钳制 20 / 28 |
| `TC-C33-08` | 状态 | Given `Description:""` When 布局 | 说明区域不占位；选项列表与标题间距按规则收紧无重叠 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 图标块、标题、说明、选项行（未选 / 当前选中 / 按下）、底部关闭按钮的尺寸与配色逐值符合 §5 C33。
[ ] 点击任意项（含当前项）调用 `OnPick(value)`；点击「关闭」调用 `OnClose`；组件不自动关闭。
[ ] 选项 1–5 项不滚动完整显示于两档分辨率；内容超出时不出现组件内滚动条（依赖调用方约束项数）。
[ ] 不负责查询与维度字典；与 C32 共用 `cyModalSurface`；构造与类型已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C33 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 构造函数 `NewCyChoiceDialog` 与 `CyChoiceOptions` 未列入附录 A | 按命名规则预留 `NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog`；开发前补录附录 A |
| 2 | `ChoiceOption` 未在附录 A 定义 | 字段按 §5 参数表：`Value string`、`Label string` |
| 3 | 无 setter：`Value/Options` 更新方式未冻结 | 默认每次打开由控制器重建弹窗实例；如需原地更新，先在附录 A 冻结 `SetValue/SetOptions` |
| 4 | `IconTone` 固定为蓝色（primary）为 §5 文字推导，无独立参数 | 实现为固定 `primary` 色调常量，不新增参数 |
