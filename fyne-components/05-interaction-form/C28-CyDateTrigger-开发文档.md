# C28 · CyDateTrigger 日期触发器 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C28` |
| 组件名称 | `CyDateTrigger`（日期触发器） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-date-picker` 的输入触发框（只读显示 + 图标） | 实现文件 | `ui/cy_date_trigger.go` |
| 规格基线 | 规格书 v1.0 §5 C28 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C28-CyDateTrigger-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C28 `CyDateTrigger` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C28-CyDateTrigger-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：日期触发器：只读的日期显示框 + 日历图标 + 下拉箭头，点击只发出 `OnTapped` 由控制器打开触摸日历弹层（C34）；自身不承担日期选择。用于统计信息卡头日期（md）、日志查询起止日期（sm）、操作日志起止日期（xs）。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低（圆角底 + 图标 + 文本 + Tappable） · **DEMO 锚点**：`styles.css` `.date-trigger` / `.date-trigger.active` / `.date-trigger.sm` / `.date-trigger.xs`；`app.js` `renderStats` 卡头日期、`renderLogs` 起止日期、`renderOpLogs` 起止日期

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_date_trigger.go   # C28 实现：`CyDateTrigger`、`CyDateTriggerOptions`、三档尺寸绘制、`Tappable`、`SetValue`
├── cy_date_trigger_test.go  # C28 测试：TC-C28-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_date_trigger.go` | 是 | `CyDateTrigger`、`CyDateTriggerOptions`、三档尺寸绘制、`Tappable`、`SetValue` |
| `ui/cy_date_trigger_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标（`calendar`、`caretDown`/箭头） | 业务包；C34（日历弹层）与 C30（宿主）；日期解析/格式化（由控制器或 C34 处理） |

## 4. 接口设计

```go
func NewCyDateTrigger(o CyDateTriggerOptions) *CyDateTrigger
func (d *CyDateTrigger) SetValue(date string)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C28-CyDateTrigger-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyDateTrigger(o CyDateTriggerOptions) *CyDateTrigger`，未展开 `CyDateTriggerOptions` 字段；字段按 §5 参数表（`Value/Placeholder/Size/Width/OnTapped`）。`SetValue` 见 §5 使用说明，签名待冻结。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

空值（白底、1px `borderStrong`、占位 `text3`，日历图标 `primary`）；有值/激活（`primarySoft` 底、边 `#a9c3f5`、内描边 `#c3d7fd`、`text` 14.5 粗等宽数字）；按下瞬时。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：仅当前显示值（`Value`）；视觉两态：空值（白底、1px `borderStrong`、占位 `text3`、日历图标 `primary`）与有值/激活（`primarySoft` 底、边 `#a9c3f5`、内描边 `#c3d7fd`、`text` 14.5 粗等宽数字）。
- 命中：整个触发器（宽 × 高）为热区，实现 `fyne.Tappable`；点击（含按下瞬时态）→ 调用 `OnTapped()`；组件不改变自身状态。
- `SetValue(date)`：写入并 `Refresh()`，不触发 `OnTapped`；由控制器在 C34 选定/清空后调用。
- `Size` 非 `md/sm/xs` 回退 `md`；`Width<0` 按 0 处理。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyDateTrigger`（圆角底/边 + C02 日历图标 + 文本 + C02 `caret` 图标 16px/xs 14px，需要向下时在组件内旋转 180° + `Tappable`）；值文本为等宽数字；不扩充 C02 图标清单。

## 6. 样式规范

- 空值：白底、1px `borderStrong`、占位 `text3`、日历图标 `primary`；有值：底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、文字 14.5px 粗等宽数字（`xs` 12.5px）。
- 水平内边距 11（`xs` 9）；日历图标 18（`xs` 15）；下拉箭头 16（`xs` 14）；图标 / 文本 / 箭头间距 8（`xs` 6）；值区域最小宽 88（`xs` 72）左对齐。
- 圆角按尺寸收紧（≤ md 约 9–10，与输入框体系一致）；按下瞬时底色加深一档；单行不换行。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

高度按 Size；水平内边距 11（xs 9）；图标 18（xs 15），箭头 16（xs 14），间距 8（xs 6）；值区域最小宽 88（xs 72）左对齐；单行不换行；`sm` 在查询列中宽度撑满列。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 读屏语义 = `Placeholder`（字段名）+ 当前 `Value`（或「未选择」）；触发后打开日历弹层的标题由 C34 提供。
- 空值/有值两态由底色 + 边框 + 文字内容（占位 vs 日期）共同表达，不只靠颜色。
- 高度：`md` 46 / `sm` 44 / `xs` 36（紧凑 34）；`xs` 用于操作日志工具栏的既定紧凑场景，其余场景不得低于 44。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C28-01` | 功能 | Given `Value:""`、`Placeholder:"统计日期", Size:"md"` When 布局 | 显示「统计日期」（`text3`）；白底、1px `borderStrong`、`primary` 日历图标；高 46 |
| `TC-C28-02` | 功能 | Given `Value:"2026-12-17"` When 布局 | 显示等宽数字日期；`primarySoft` 底、`#a9c3f5` 边、字 14.5px 粗；值区最小宽 88 |
| `TC-C28-03` | 交互 | Given 任意状态 When 点击触发器 | `OnTapped` 调用一次；组件自身 `Value` 不变 |
| `TC-C28-04` | 状态 | Given `Value:""` When `SetValue("2026-12-18")` | 占位消失、切为激活态并显示「2026-12-18」；不触发 `OnTapped` |
| `TC-C28-05` | 状态 | Given 有值 When `SetValue("")` | 恢复占位态（`text3`），不触发 `OnTapped` |
| `TC-C28-06` | 布局 | Given `Size:"xs"` When 布局 | 高 36（紧凑 34）、字号 12.5、内边距 9、图标 15、间距 6、值区最小宽 72 |
| `TC-C28-07` | 边界 | Given `Size:"lg"`、`Width:-10` When 构造 | `Size` 回退 `md`；`Width` 按 0（内容最小宽）处理，不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 空值 / 有值 / 按下三态的配色、字号、图标尺寸、间距与 §5 C28 一致；`md/sm/xs` 三档高度正确。
[ ] 只读触发：仅调用 `OnTapped`，不自行改值、不弹出任何内容；`SetValue` 可回写。
[ ] 统计日期（md）、查询起止（sm）、操作日志起止（xs）三处按典型参数可复现。
[ ] 不解析日期、不依赖业务包；`SetValue` 已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C28 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 附录 A 仅列 `NewCyDateTrigger(o CyDateTriggerOptions) *CyDateTrigger`，未展开 `CyDateTriggerOptions` 字段 | 字段按 §5 参数表逐字：`Value/Placeholder/Size/Width/OnTapped`；开发前补录附录 A |
| 2 | `SetValue` 仅在 §5 使用说明出现，签名未冻结 | 按 `SetValue(date string)` 预留；开发前冻结到附录 A |
| 3 | 箭头图标名未在 §5 指明（仅描述「箭头 16（xs 14）」） | 实现从 C02 已列图标中选用下箭头样式并记录常量名；若 C02 无对应图标，须先补图标清单 |
