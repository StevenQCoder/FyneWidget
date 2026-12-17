# C07 · CyTopBar 顶栏 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C07` |
| 组件名称 | `CyTopBar`（顶栏） | 所属分层 | 03 导航（`03-navigation`） |
| 对应 Element Plus | `el-header` + 水平 `el-menu` + `el-badge`（组合） | 实现文件 | `ui/cy_top_bar.go` |
| 规格基线 | 规格书 v1.0 §5 C07 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C07-CyTopBar-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C07 `CyTopBar` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C07-CyTopBar-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：全局顶栏（固定 76px，深色渐变）：左侧品牌区（logo + 名称 + 副标题）；其右为自动运行状态胶囊 C08（也是自检/配置入口）；中部弹性留白与摘要（数据源状态、打印机与纸张、时钟，仅 Wide 显示）；右侧 7 个图标按钮按 4 组排列（组间竖线）：启停 ｜ 刷新、打印任务(角标) ｜ 设备、日志 ｜ 设置、帮助。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（7+1 类控件装配、状态分段更新、角标溢出） · **DEMO 锚点**：`index.html` 72–105 行（`header.kiosk-bar`）；`styles.css` 29–80 行、686–704 行紧凑规则；`app.js` `renderAutoStatus`、`renderFoot`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_top_bar.go        # C07 实现：`CyTopBar`、`CyTopBarOptions`、品牌区/摘要/按钮组布局与 `OnAction` 分发
├── cy_top_bar_test.go   # C07 测试：TC-C07-xx + 可选黄金截图
├── ui/cy_top_bar_renderer.go  # 可选拆分：渲染器与顶栏布局（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_top_bar.go` | 是 | `CyTopBar`、`CyTopBarOptions`、品牌区/摘要/按钮组布局与 `OnAction` 分发 |
| `ui/cy_top_bar_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_top_bar_renderer.go` | 按需 | 可选拆分：渲染器与顶栏布局（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`container`、`layout`、`image/color`、`time`（仅格式化用）；C01 令牌、C02、C06、C08、C20 | 业务包；B03–B06 页面；切页/弹层逻辑（一律经 `OnAction` 交给控制器） |

## 4. 接口设计

```go
func NewCyTopBar(o CyTopBarOptions) *CyTopBar
func (b *CyTopBar) SetState(s CyTopBarState)
func (b *CyTopBar) SetClockText(text string)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C07-CyTopBar-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `TopBarState` 结构体字段、`NavBadge` 的具体类型未在规格中给出，按建议实现并列入 §10【待确认】。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`AutoRun` 切换 → 启停按钮在「红底 pause」与「绿底 play」间切换、状态胶囊在绿/琥珀间切换；`ActiveView` 切换 → 对应图标选中渐变（tasks/device/settings/logs）；`NavBadge` 数字更新；时钟每秒更新只重绘文本不重建整栏；断点变化重排并切换紧凑尺寸（图标 48→44，gap 8→6、组内 6→5）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无内部业务状态：所有可见状态来自 `CyTopBarOptions` / `SetState`。`SetState` 先比较旧值，仅重绘变化段（时钟只走 `SetClockText`）。
- `OnAction` 在按钮抬起时触发一次；禁用/未知项不触发。`activeView="logs"` 时日志按钮选中，其余按 `view` 对应。

**实现要点（规格 §5 原文，开发依据）**：

自绘背景矩形 `bar` + 底边 1px `#22304a`；内部用 `layout.NewHBoxLayout`/自定义行布局；图标组为 HBox；`C20` 的 `Selected/Kind` 按上表绑定；无 hover，仅按下瞬时反馈；`title/aria-label` 不渲染，操作语义在帮助文档「顶栏操作区」中完整列出。

## 6. 样式规范

- 高 76px；背景 `linear-gradient(180deg, bar2 #1a273e → bar #111a2b)`，底边 1px `barLine #26355a`。
- 品牌名 15px 粗白、副标题 11px 浅蓝灰；摘要 12px 浅色（`#b6c4da` 级）加 C06 竖线分隔；时钟等宽数字。
- 按钮 48/44 方形圆角 10/9；组内 5–6px 间距、组间 C06 竖线 18px 高；整栏左右内边距 14（紧凑同）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

高 76px 固定；水平 HBox 不换行；顺序：品牌 → 状态胶囊 → 弹性空白 → 元信息（可隐藏）→ 操作区；操作区分四组：`[ctrl 独立描边容器] | [刷新, 打印任务] | [设备状态, 系统日志] | [系统设置, 帮助]`；启停组外圈 `padding 4, radius 13, 1px rgba(148,163,184,.34), bg rgba(255,255,255,.045)` 且右侧额外 2px 间距。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 7 个图标按钮全部设置 `A11yLabel`；选中页按钮的标签应带上下文（如「打印任务（当前页）」）。
- 状态胶囊点击同样有语义（见 C08）；摘要与时钟为只读文本，不进入焦点。
- 深色顶栏上的文本与背景对比度 ≥4.5:1；摘要色不得低于 `#b6c4da` 档。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C07-01` | 功能 | Given 构造顶栏并依次点击「启停 / 刷新 / 任务 / 设备 / 日志 / 设置 / 帮助 / 状态胶囊」When 记录 `OnAction` 入参 | 依次收到 `toggle-auto`、`resync`、`view:tasks`、`view:device`、`goto-logs`、`view:settings`、`help-open`、`check-open`，各一次 |
| `TC-C07-02` | 状态 | Given `AutoRun:false` When `SetState` 置为 true 且 `ActiveView:"device"`、`NavBadge["tasks"]=7` | 启停变红色 pause、设备按钮选中、任务角标为 7，其余按钮不选中 |
| `TC-C07-03` | 边界 | Given `ShowMeta:false` When 布局 | 摘要与品牌副标题不占宽；顶栏仍高 76；7 个按钮仍完整可见 |
| `TC-C07-04` | 触摸 | Given 紧凑档（≤1500）When 读取按钮边长 | 44×44、图标 19；相邻按钮间距不小于 6px；角标不被裁剪 |
| `TC-C07-05` | 边界 | Given 未知 action 字符串模拟回调 When 控制器未实现分支 | 顶栏不崩溃，不产生二次事件 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 品牌区、状态胶囊、摘要（仅 Wide）、4 组 7 按钮的组成与顺序与规格 §6.2 装配树一致；顶栏高 76px。
[ ] `OnAction` 的 8 个 key 与规格 §3.2.1 一一对应；控制器仅凭该回调可完成全部顶栏交互。
[ ] `AutoRun/ActiveView/NavBadge/SourceText/PrinterText/ClockText/ShowMeta` 任一变化后界面同步，时钟更新不重建整栏。
[ ] 所有图标按钮具备 A11yLabel；角标完整显示不被父容器裁剪。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C07 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `TopBarState` 的字段集合与 `NavBadge` 的类型（`map[string]int` 或结构体）规格未给出 | 建议 `CyTopBarState` 聚合 AutoRun/LastAutoAt/SourceText/SourceTone/PrinterText/ActiveView/NavBadge；冻结前以评审为准 |
| 2 | `SetState` / `SetClockText` 的最终签名未列入附录 A | 按建议签名预留，接口评审后补录附录 A |
