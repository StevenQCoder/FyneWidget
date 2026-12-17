# B08 · HelpDialog 应用程序帮助弹层 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `B08` |
| 组件名称 | `HelpDialog`（应用程序帮助弹层） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Tabs/Drawer 文档 | 实现文件 | `ui/b08_help_dialog.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./B08-HelpDialog-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 B08 `HelpDialog` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./B08-HelpDialog-使用说明.md)（同源规格 §6 装配蓝图）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：O8 应用程序完整说明文档：以 C31 `CyDialog` 变体承载（`Width:1120`、`Height:min(760, 0.88×屏高)`（≤1500 时 700、0.90×屏高）、`ShowHeader:true`），主体左右分栏——左目录（宽 210，≤1500 时 190；8 项：overview / login / tasks / device / settings / logs / toolbar / common，当前项高亮）+ 右正文（按页由 C14 空态 / C13 列表 / C15 提示组织）；底部为分页器：C19「上一页」ghost +「下一页」primary +「关闭」ghost + 页码「第 N / 8 页」，首末页翻页按钮禁用。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不直接读写配置、日志或业务数据（由 Controller 处理）。
- 不维护帮助文档内容与页码持久化：页码变化通过 `OnPageChange` 通知控制器，`Pages` 由控制器提供。
- 不管理弹层挂载：`OverlayLayer{ID:"help", Z:ZHelp}` 由控制器 `Show/Remove`。

**优先级**：P0 · **复杂度来源**：中（C31 固定高变体 + 左右分栏 + 目录/分页状态） · **DEMO 锚点**：`app.js` `HELP_PAGES` / `openHelp` / `renderHelp` / `help-prev` / `help-next`；`styles.css` `.dlg-help` / `.help-*` 段

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── b08_help_dialog.go   # B08 实现：`HelpDialog`（B08）、`B08HelpOptions`、`HelpPage`、两栏布局（目录 + 正文滚动）、分页器与页码、C31 配置映射
├── b08_help_dialog_test.go  # B08 测试：TC-B08-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/b08_help_dialog.go` | 是 | `HelpDialog`（B08）、`B08HelpOptions`、`HelpPage`、两栏布局（目录 + 正文滚动）、分页器与页码、C31 配置映射 |
| `ui/b08_help_dialog_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C31（弹层外壳）、C19（分页器按钮）、C14/C13/C15（正文内容，经 `Pages[].Content` 注入） | 业务包；帮助文档正文（由控制器提供 `Pages`）；C30（宿主由控制器调用） |

## 4. 接口设计

> B 层对外接口未在规格书冻结：以下为按 §6 装配蓝图给出的**建议签名**，标注 `【待确认】`，评审通过并回填规格书后方可作为契约实现。

```go
// 【待确认】B 层接口为按 §6.8 O8 装配蓝图的建议签名，未在附录 A 冻结
type HelpPage struct {
	Key     string            // overview|login|tasks|device|settings|logs|toolbar|common
	Title   string            // 目录显示名
	Content fyne.CanvasObject // 右正文内容
}

type B08HelpOptions struct {
	Pages        []HelpPage // 固定 8 项、顺序不变
	Page         int        // 当前页 0–7
	OnPageChange func(page int)
	OnClose      func()
	Compact      bool
}

type B08HelpDialog struct{ widget.BaseWidget } // 内部：C31（1120 / 760|700 / Body=目录+正文 / Footer=分页器）
func NewB08HelpDialog(o B08HelpOptions) *B08HelpDialog
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./B08-HelpDialog-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- B 层接口未冻结；内部复用 C31 `CyDialog`（固定高、`BodyScroll:false`、`FooterAlign:"between"`）与 C19 按钮。

## 5. 状态与交互逻辑

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：当前页索引 `page`（0–7）；由构造参数 `Page` 初始化，目录点击或翻页按钮更新；`Pages` 为只读引用，缺页时该页正文显示为空并记调试日志。
- 布局：C31 `Width:1120, Height:760`（Compact `Height:700` 且 `MaxHeightRatio:0.90` 取与 0.88 一致的宿主钳制策略）；头部固定；主体为横向两栏——左目录宽 210（Compact 190，项高 42、当前项高亮）+ 右正文 `Scroll` 独立滚动；底部 `Footer` 分页器固定。
- 分页器：`Footer` 左侧/中部/右侧按「上一页 | 下一页 | 弹性 | 页码 | 关闭」排列（`FooterAlign:"between"` 或内部 HBox），按钮为 C19：上一页 `ghost`（`page==0` 时 `Disabled:true`）、下一页 `primary`（`page==len-1` 时 `Disabled:true`）、关闭 `ghost`；页码文本「第 N / 8 页」。
- 点击路径：目录项 → `page = i` 并高亮该项、切换右正文、调用 `OnPageChange(i)`；上一页/下一页 → `page±1`（越界不动作）；关闭 → `OnClose()`；X 由 C31 转发 `OnClose`。
- `Page` 越界钳制到 `[0, len(Pages)-1]`；`Pages` 少于 8 项时不 panic（按实际项数显示「第 N / M 页」并记录调试日志）。

## 6. 样式规范

- 外壳完全由 C31 绘制（白底圆角 16、头部浅蓝渐变、标题 19px 粗）；B08 只约定内部栏宽与按钮组合。
- 左目录：宽 210（Compact 190）、项高 42、当前项高亮（`primarySoft` 底 + `primary` 字、圆角 7–8），其余 `text2`；目录区右边界以细分隔线与正文区分。
- 右正文：内边距与排版由注入的 `Content`（C14/C13/C15 等）决定；底部分页器：按钮为 C19（`md`），页码为等宽数字，右对齐「关闭」为 `ghost`。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 读屏顺序：标题 → 左目录 8 项（当前项标出）→ 右正文 → 分页器（上一页 / 下一页 / 页码 / 关闭）。
- 目录项高 42 接近 44：其所在列宽 210（紧凑 190）整行可点，实际热区按整行 42 高判定；分页按钮使用 C19 `md`（42）或 `touch`（44）以满足触摸目标（评审确认）。
- 当前页由「浅蓝底 + 主色文字」双编码；页码为文字「第 N / 8 页」；按钮禁用态由透明度 + 不可点共同表达。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-B08-01` | 布局 | Given `Pages` 8 项、`Page:0`、1920×1080 When 打开 `help` 层 | 弹层宽 1120、高 760（或 88% 屏高取小）；左目录 8 项顺序为 overview→common、第 1 项高亮；右正文显示 overview；底部分页器含上一页（禁用）、下一页、关闭、页码「第 1 / 8 页」 |
| `TC-B08-02` | 布局 | Given 窗口 1366×768（紧凑）When 打开帮助 | 目录宽 190、弹层高 700（或 90% 屏高取小）；右正文独立滚动；分页器固定可见 |
| `TC-B08-03` | 交互 | Given 第 1 页 When 点击「上一页」 | 按钮禁用无响应，「第 1 / 8 页」不变；点击「下一页」→ 第 2 页、上一页启用 |
| `TC-B08-04` | 交互 | Given 第 8 页 When 布局 | 「下一页」禁用；点击「上一页」→ 第 7 页 |
| `TC-B08-05` | 交互 | Given 当前第 2 页 When 点击目录第 6 项（logs） | `OnPageChange(5)` 调用一次；高亮移至 logs；右正文切换为对应内容；页码「第 6 / 8 页」 |
| `TC-B08-06` | 交互 | Given 帮助已打开 When 点击「关闭」/ X / 遮罩 | `OnClose` 调用一次（遮罩经宿主 `OnDismiss`）；由控制器移除 `help` 层；关闭前页码由控制器保持或重置 |
| `TC-B08-07` | 边界 | Given `Page:99` / `-3` When 构造 | 分别钳制为 7 / 0，不 panic |
| `TC-B08-08` | 边界 | Given `Pages` 仅 3 项 When 构造 | 目录显示 3 项、页码「第 N / 3 页」，第 3 页下一页禁用，不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] A31 结构：左目录 8 项 + 右正文 + 底部分页器（上一页 / 下一页 / 关闭 /「第 N / 8 页」）。
[ ] A32 交互：左右翻页、目录跳转、首末页按钮禁用；关闭后当前页记录按 DEMO 保持或由控制器决定。
[ ] 尺寸：宽 1120、高 760（紧凑 700）、目录 210（紧凑 190）、目录项高 42；位于 z300 最上层。
[ ] 不编写帮助正文；接口为建议签名（§10 待确认）。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §6 装配蓝图 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | B08 对外接口（`B08HelpOptions`、`HelpPage` 结构、`OnPageChange` 是否必需）未冻结 | 按 §6.8 O8 给出建议签名；评审后回填规格附录 A |
| 2 | 8 页 `Key` 与目录显示名的对应（规格只列 `overview/login/tasks/device/settings/logs/toolbar/common` 8 个 key，未给中文目录名逐字原文） | 目录名由控制器按 `HELP_PAGES` 原文传入 `Pages[].Title`；B08 不硬编码目录中文 |
| 3 | 关闭后页码策略：§6.8 写「关闭后不改变当前页记录或按 DEMO 保持 page」（A32 同） | 实现保持 `page` 不变并通过 `OnPageChange` 让控制器记录；若 DEMO 实际为重置第 1 页，由控制器在 `OnClose` 中重置，B08 不改 |
| 4 | 「≤1500 时 700、0.90×屏高」与「0.88」的最大高比例取值组合 | 实现按 `Compact` 时 `Height=700`、`MaxHeightRatio=0.90`（宿主钳制取更小值）；Wide 时 `Height=760`、`MaxHeightRatio=0.88`；确保 768 高屏幕下不溢出 |
| 5 | B 层对外 Go 接口（构造函数名/选项字段）未在规格书冻结 | 本文接口为按 §6 装配蓝图的建议签名，仅供评审；开发前须由接口评审确认后回填规格书 |
