# C34 · CyCalendarPicker 触摸日历弹层 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C34` |
| 组件名称 | `CyCalendarPicker`（触摸日历弹层） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-date-picker`（`type="date"` / `value-format="YYYY-MM-DD"` / `clearable`），无原生控件、按 DEMO 42 格触摸日历自绘 | 实现文件 | `ui/cy_calendar_picker.go` |
| 规格基线 | 规格书 v1.0 §5 C34 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C34-CyCalendarPicker-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C34 `CyCalendarPicker` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C34-CyCalendarPicker-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：触摸日历弹层：月份导航 + 星期头（周一起始）+ 42 格日期网格（含跨月灰格可点）+ 今天蓝点 / 选中蓝底 + 底部「今天 / 清空 / 关闭」；用于统计日期（不可清空）、日志查询起止日期（可清空）与操作日志起止日期（可清空）；通过 C28 触发器打开，选定后由控制器写回。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（42 格日历计算 + 多态格子绘制 + 月份导航 + 三按钮底栏） · **DEMO 锚点**：`styles.css` `.dp` / `.dp-head` / `.dp-nav` / `.dp-week` / `.dp-grid` / `.dp-day` / `.dp-day.today` / `.dp-day.sel` / `.dp-day.other` / `.dp-day.today.sel`；`app.js` `openDatePicker` / `renderCalendar` / `dpPrev` / `dpNext` / `pickDay`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_calendar_picker.go  # C34 实现：`CyCalendarPicker`、`CyCalendarOptions`、`cyCalendar` 容器、`cyDayCell`（多态自绘 + Tappable）、`cyNavBtn`、42 格计算与月份导航、`SetView/Refresh`
├── cy_calendar_picker_test.go  # C34 测试：TC-C34-xx + 可选黄金截图
├── ui/cy_calendar_picker_renderer.go  # 可选拆分：渲染器、cyDayCell/cyNavBtn/cyCalCloseBtn 绘制（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_calendar_picker.go` | 是 | `CyCalendarPicker`、`CyCalendarOptions`、`cyCalendar` 容器、`cyDayCell`（多态自绘 + Tappable）、`cyNavBtn`、42 格计算与月份导航、`SetView/Refresh` |
| `ui/cy_calendar_picker_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_calendar_picker_renderer.go` | 按需 | 可选拆分：渲染器、cyDayCell/cyNavBtn/cyCalCloseBtn 绘制（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`time`；C01 令牌、C02 图标、C19（底部按钮）；只读 `time.Weekday`/`time.Date` 计算 | 业务包；日期格式化/解析的业务语义（统计计算、查询过滤由控制器处理）；C30（宿主）；C28（触发器由控制器协调） |

## 4. 接口设计

```go
func NewCyCalendarPicker(o CyCalendarOptions) *CyCalendarPicker
func (c *CyCalendarPicker) SetView(year, month int)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C34-CyCalendarPicker-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyCalendarPicker(o CyCalendarOptions) *CyCalendarPicker`；`CyCalendarOptions` 字段按 §5 参数表（`Title/Subtitle/Value/Today/Clearable/Width/OnSelect/OnClear/OnClose`），附录 A 未展开结构体。`SetView(year, month)` 与 `Refresh()` 见 §5 事件行，签名未列入附录 A。

## 5. 状态与交互逻辑

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部视图状态：`viewYear`、`viewMonth`（0–11），由 `Value`（空则 `Today`）解析初始化；上/下月按钮切换并跨年回绕（1 月再上 → 上年 12 月；12 月再下 → 次年 1 月），仅重算 42 格，不改变 `Value`。
- 42 格计算：取当月 1 日星期（周一=0），`offset=(int(first.Weekday())+6)%7`；格序列 = 上月最后 `offset` 天 + 当月 `daysInMonth` 天 + 下月开头补足至 42 天。
- 格子状态优先级：按下（底 `#dce9ff`）＞ 选中（`primary` 底 + 白字，覆盖今天）＞ 今天（边 `#a9c3f5`、字 `primary`、底 `#f2f7ff`、底部 5px 圆点，选中时圆点白色）＞ 跨月（底透明、字 `#c2cad6`、常规字重，可点）＞ 普通（`surface2` 底、透明 1px 边、圆角 9、15px 粗）。
- 命中：每个日期格 `cyDayCell` 实现 `Tappable`，点击回调 `OnSelect(cell.date)`（含跨月）；上/下月按钮 `cyNavBtn` 48×48（Compact 44）；底部按钮为 C19。
- 渲染顺序：头部（标题/副标题/X）→ 导航区（上/下月按钮 + 居中「YYYY 年 M 月」18px 粗等宽）→ 星期头（高 30）→ 42 格网格（`layout.NewGridLayoutWithColumns(7)`，列间距 6）→ 底栏（`surface2` 底、上边框、内边距 12×18、按钮等分间距 10）。
- 初始 `MinSize` 约 440×500（宽度 `Width`；高 = 头部 46 + 导航 40 + 星期 52 + 6×(48+6) ≈ 500；Compact：格高 44、导航 44、间距 5 相应收紧）。
- `SetView(year, month)`：`month` 归一化到 0–11（`year` 随之进位/借位）并重建 42 格；`Refresh()` 以当前 `Value/Today` 重算后重绘。`Width` 钳制 380–480。

**实现要点（规格 §5 原文，开发依据）**：

内部 `cyCalendar` 自定义容器（`Width` + 垂直布局），底板 `Tappable` 吞点击；日期网格使用 `layout.NewGridLayoutWithColumns(7)`，每格为轻量 `cyDayCell`（自绘背景/文字/圆点，`Tappable` 传值）；月份切换重建 42 个 cell；`MinSize` 约宽 440、高 ≈ 46+40+52+30+6×（48+6）≈ 500。

## 6. 样式规范

- 头部：内边距 15×18、下边距 13、渐变底（同 dialog 头 `#f5f9ff→#fff`）；标题 18px 粗，副标题 12px `text3`；X 关闭按钮 44×44 风格。
- 星期头 12.5px 粗 `text3`、高 30，「六」「日」`blocked` 红；日期格：普通 `surface2` 底、圆角 9、高 48（Compact 44）、15px 粗；跨月透明底 `#c2cad6`；今天 `#a9c3f5` 边 + `primary` 字 + `#f2f7ff` 底 + 底部 5px 主色圆点；选中 `primary` 底白字；按下 `#dce9ff`。
- 底栏：`surface2` 底、上边框 1px `border`、内边距 12×18、按钮间距 10、等分宽、高 48、字号 14.5；「关闭」为 `primary`。
- 网格：左右内边距 18、列间距 6、7 等分；整卡不滚动。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

头部内边距 15×18，下边距 13，渐变底；导航区 12×18，含上/下月按钮与居中「`YYYY 年 M 月`」18px 粗等宽数字；周头与日期网格左右内边距 18、列间距 6、7 等分；底栏内边距 12×18、上边框、`surface2` 底、按钮间距 10；按钮均分宽度。整体不滚动（最多 7 行高度固定）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 日期格文字为数字日期本身；今天与选中同时由「边框/底色 + 圆点 + 字色」多重编码，不只靠颜色（今天带圆点与蓝色边，选中为实心主色底白字）。
- 日期格 48（Compact 44）≥44，导航按钮 48×48（Compact 44）；底部按钮高 48、间距 10，满足触摸目标与间距基线。
- 月份标题「YYYY 年 M 月」等宽数字 18px 粗，切换后更新；读屏顺序：标题 → 月份 → 上/下月 → 星期头 → 日期格 → 底部按钮。
- 跨月格用灰色文字 + 常规字重区分于当月（粗体），仍可点，不隐藏、不禁用。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C34-01` | 功能 | Given `Value:"2026-12-17", Today:"2026-12-17"`（2026-12-01 为周二）When 布局 | 月份标题「2026 年 12 月」；周首「一」；首行 1 格补 11 月 30 日（周一）各 1 天再 12 月 1 日；总 42 格；「17」为选中（主色底白字）且同时今天（白色圆点） |
| `TC-C34-02` | 功能 | Given `Value:""`、`Today:"2026-12-17"` When 构造 | 初始展示 2026 年 12 月；无选中格；「17」显示今天样式（蓝边、蓝字、底部蓝点） |
| `TC-C34-03` | 交互 | Given 展示 2026-12 With `OnSelect` 设置 When 点击跨月灰格「30」（2026-11-30） | `OnSelect("2026-11-30")` 调用一次；展示月份不变、选中样式不迁移 |
| `TC-C34-04` | 交互 | Given 展示 2026 年 12 月 When 点击「下月」再点「下月」 | 月份依次为 2027 年 1 月、2027 年 2 月（跨年回绕）；`OnSelect` 不调用 |
| `TC-C34-05` | 交互 | Given `Clearable:true` When 点击「清空」 | `OnClear` 调用一次；`OnSelect` 不调用；`Clearable:false` 时不渲染「清空」按钮 |
| `TC-C34-06` | 交互 | Given 任意 When 点击底部「今天」 | `OnSelect(Today)` 调用一次，参数等于注入的 `Today`（`"2026-12-17"`） |
| `TC-C34-07` | 状态 | Given 展示 2026 年 12 月 When `SetView(2026, 0)` | 月份标题变「2026 年 1 月」并重建 42 格；选中值不变 |
| `TC-C34-08` | 边界 | Given `SetView(2026, -1)` / `SetView(2026, 12)` | 分别归一化为 2025 年 11 月 / 2026 年 12 月，不 panic |
| `TC-C34-09` | 布局 | Given `Width:440` 于 1920×1080；`Width:400` 于 1366×768 | 宽 440 / 400；格高 48 / 44；7 列等分、列间距 6 / 5；整卡不出现滚动条 |
| `TC-C34-10` | 边界 | Given `Value:"not-a-date"` When 构造 | 回退为 `Today` 所在月份展示，不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 周一首列、42 格含跨月灰格可点；今天 / 选中 / 跨月 / 当天圆点规则与 §5 C34 逐条一致；`Today` 注入可测。
[ ] 月份切换与跨年回绕正确；`SetView` / `Refresh` 生效（签名待确认）。
[ ] 统计日期（`Clearable:false`）、查询与操作日志日期（`Clearable:true`）两种底部按钮组合正确；按钮高 48 等分。
[ ] 组件不自动关闭、不修改业务字段；`OnSelect` 只回传 `YYYY-MM-DD`。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C34 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `CyCalendarOptions` 未在附录 A 展开；`SetView(year, month)` / `Refresh()` 签名未列入附录 A | 字段按 §5 参数表逐字：`Title/Subtitle/Value/Today/Clearable/Width/OnSelect/OnClear/OnClose`；方法按 `SetView(year, month int)` 预留；开发前补录附录 A |
| 2 | `Title` / `Subtitle` 的按 target 配置表（§2.4.10）未在 §5 内联 | 组件只接收传入的 `Title/Subtitle`；具体文案由控制器按 §2.4.10 目标配置表提供 |
| 3 | 底部「今天」按钮带 `calendar` 图标、`清空`/`关闭` 无图标，图标名与顺序依据 §5 底部描述 | 实现按「今天（ghost + calendar）、清空（ghost，仅 Clearable）、关闭（primary）」固定顺序；如与 DEMO 像素走查不一致，回改规格 §5 描述 |
| 4 | 跨月格选中的视觉保持：§5 未写「点击跨月格后展示月是否跳转」 | 按「只回调、不跳月、不改选中」实现（`viewYear/viewMonth` 仅在 `Value` 或 `SetView` 时变化）；如需跳月，评审后补规格 |
