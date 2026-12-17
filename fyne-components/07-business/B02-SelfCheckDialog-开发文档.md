# B02 · SelfCheckDialog 登录自检弹层 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `B02` |
| 组件名称 | `SelfCheckDialog`（登录自检弹层） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Dialog + Descriptions | 实现文件 | `ui/b02_self_check_dialog.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./B02-SelfCheckDialog-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 B02 `SelfCheckDialog` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./B02-SelfCheckDialog-使用说明.md)（同源规格 §6 装配蓝图）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：O1 登录自检弹层：以 C31 `CyDialog` 变体承载（宽 980、≤1400 时 900，`MaxHeightRatio 0.94`），主体左右两栏——左栏 5 项自检（打印机设置 / 打印纸张设置 / 任务接收协议 / 任务接收有效性 / 打印机打印协议，每项带通过徽标与说明）+ 汇总提示（C15），右栏为「运行与接收配置」块（任务接收协议 C23、接收模式 C23、状态推送接口 C25 + C19 保存）；首次登录为强制态，完成后进入控制台。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不直接读写配置、日志或业务数据（由 Controller 处理）。
- 不执行自检判定、不保存配置：自检结果（`Items/Summary`）与右栏配置块的操作均由控制器驱动。
- 不管理宿主层：`OverlayLayer` 的 `ID/Z/MaskClosable` 由控制器组装并 `Show/Remove`。

**优先级**：P0 · **复杂度来源**：高（C31 变体 + 左右两栏 + 强制/非强制双态流转 + 右栏配置联动） · **DEMO 锚点**：`app.js` `openSelfCheck` / `runSelfCheck` / `renderCheckFoot` / `finishSelfCheck`；`styles.css` `.dlg-check` / `.check-list` / `.check-item` 等

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── b02_self_check_dialog.go  # B02 实现：`SelfCheckDialog`（B02）、`B02SelfCheckOptions`、`CheckItem`、两栏布局、C31 配置映射（双态 Footer 切换）
├── b02_self_check_dialog_test.go  # B02 测试：TC-B02-xx + 可选黄金截图
├── ui/b02_self_check_dialog_renderer.go  # 可选拆分：渲染器与 body/left/list/checkrow 绘制（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/b02_self_check_dialog.go` | 是 | `SelfCheckDialog`（B02）、`B02SelfCheckOptions`、`CheckItem`、两栏布局、C31 配置映射（双态 Footer 切换） |
| `ui/b02_self_check_dialog_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/b02_self_check_dialog_renderer.go` | 按需 | 可选拆分：渲染器与 body/left/list/checkrow 绘制（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C31、C09、C15、C23、C25、C19、C30 | 业务包；自检项判定与配置读写（由控制器提供 `Items/Summary` 与 `ReceiverConfig` 的回调）；不直接创建配置模型 |

## 4. 接口设计

> B 层对外接口未在规格书冻结：以下为按 §6 装配蓝图给出的**建议签名**，标注 `【待确认】`，评审通过并回填规格书后方可作为契约实现。

```go
// 【待确认】B 层接口为按 §6.8 O1 的建议签名，未在附录 A 冻结
type CheckItem struct {
	Name   string // 5 项固定名称之一
	Passed bool
	Note   string // 说明文案
}

type B02SelfCheckOptions struct {
	Force          bool              // true=首次强制态
	Items          []CheckItem       // 固定 5 项
	Summary        string
	SummaryTone    string            // "success" | "warn" | "error"
	ReceiverConfig fyne.CanvasObject // 右栏运行配置块
	OnRecheck      func()
	OnComplete     func()
	OnClose        func()
}

type B02SelfCheckDialog struct{ widget.BaseWidget } // 内部持有 C31（c31 变体配置）
func NewB02SelfCheckDialog(o B02SelfCheckOptions) *B02SelfCheckDialog
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./B02-SelfCheckDialog-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- B 层接口未冻结；内部复用 C31 `CyDialog`（`Width:980`、`MaxHeightRatio:0.94`）与 C23/C25/C19 右栏，不新增 C 层能力。

## 5. 状态与交互逻辑

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：`Force` 模式决定关闭路径与文案；自检项通过态与汇总由外部 `Items/Summary` 注入，完成/重检时控制器重建或更新本视图。
- 布局映射到 C31：`Title/Subtitle` 由 `Force` 决定（见 §6.8 O1）；`Body` = 左右两栏（左：5 项自检 + 汇总 C15；右：`ReceiverConfig`）；`Footer` = 「重新自检」ghost + 主按钮（`lg`）；`FooterAlign:"between"`；`BodyPadding` 12/16/14/16；强制态 `CloseEnabled=false`、`ShowClose=false`。
- 宽度：Wide `Width:980`；Compact（≤1400）`Width:900` 并按 94vw 钳制；`Height:0` 随内容且受 `MaxHeightRatio:0.94` 约束，主体超限时 C31 `BodyScroll` 滚动。
- 点击路径：主按钮 `OnTapped` → `Force ? OnComplete : OnClose`；「重新自检」→ `OnRecheck`；X → `OnClose`（仅非强制态渲染）；遮罩点击经宿主 `OnDismiss` 由控制器决定仅在非强制时关闭。
- 完成自检后：控制器切换 `Force=false` → 视图切为「登录自检 · 运行与接收配置」标题、主按钮「关闭」、`CloseEnabled=true`、X 出现，并 `host` 层 `MaskClosable=true`（DEMO `renderCheckFoot` 行为）。

## 6. 样式规范

- 弹层外壳完全由 C31 绘制：白底圆角 16、头部浅蓝渐变 `#f5f9ff→#fff`、标题 19px 粗、副标题 12.5px `text3`、右上 44×44 关闭按钮；不另设 B 层私有配色。
- 左栏：5 行自检项（名称 + C09 通过徽标 + 说明）+ 底部 C15 汇总；右栏：配置块（C23 卡片网格、C25 输入 + C19 保存）——间距、字号、圆角全部取各 C 组件自身规格。
- 两栏等宽或按内容比例由 B02 内部布局决定（建议左栏略宽以容纳说明），整体不超出 C31 主体内边距 12/16/14/16。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 弹层标题为读屏主入口；强制态唯一出口按钮文案明确「完成自检，进入控制台」，高 54（`lg`）。
- 自检项通过态由 C09「徽标文字 + 颜色」双编码；5 项名称完整可读，不缩写。
- 右栏字段与按钮沿用 C23/C25/C19 的触摸目标（≥44/46px）；两栏内容顺序即阅读顺序：先左栏自检结论、后右栏配置。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-B02-01` | 状态 | Given `Force:true` When 以 `self-check` 层挂载（`MaskClosable:false`） | 无 X；底部仅「重新自检」+「完成自检，进入控制台」；标题「登录自检」、副标题「创盈云枢 · 云印控制台 · 登录后必须执行的启动自检」；点遮罩不关闭 |
| `TC-B02-02` | 交互 | Given 强制态 When 点击「完成自检，进入控制台」 | `OnComplete` 调用一次；控制器移除层并切换至 `tasks`；若仅切换为非强制态则标题变「登录自检 · 运行与接收配置」、主按钮「关闭」、X 出现 |
| `TC-B02-03` | 功能 | Given 左栏 5 项 When 布局 | 名称与顺序为 打印机设置 → 打印纸张设置 → 任务接收协议 → 任务接收有效性 → 打印机打印协议；每项含通过徽标与说明；底部显示 C15 汇总（`Summary` 非空时） |
| `TC-B02-04` | 功能 | Given 右栏 `ReceiverConfig` When 布局 | 协议组 3 项：SSE 可选且选中，RabbitMQ/MQTT 置灰不可选并带「二期迭代」；接收模式 2 项：全量接收（默认）/ 按账套角色；推送接口 C25 + 「保存」按钮 |
| `TC-B02-05` | 状态 | Given 自检项 ④ 未通过、`SummaryTone:"error"` When 控制器更新 `Items/Summary` 并重绘 | 对应行徽标变为未通过样式；汇总条显示错误文案与 error 色调；其余行不受影响 |
| `TC-B02-06` | 布局 | Given 1920×1080 与 1366×768 两档 When 显示 | 宽度 980 / 900，总高 ≤94% 屏高；超出时主体滚动，头部与底部按钮区始终可见 |
| `TC-B02-07` | 状态 | Given 非强制态 When 点击 X 或遮罩 | `OnClose`（或经 `OnDismiss` 的控制器关闭）调用一次；组件不自行移除层 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] A23 状态：首次强制无 X、无遮罩关闭、仅「重新自检」+「完成自检，进入控制台」；完成后按钮变「关闭」且 X 出现。
[ ] A24 内容：5 项名称/顺序一致；SSE 可选且默认，RabbitMQ/MQTT 置灰并带「二期迭代」。
[ ] A25 交互：修改推送地址并保存后，任务接收有效性、可用性徽标、卡片头部状态同步变化；无效地址出现校验错误。
[ ] 弹层外壳、头部、底部与两栏布局符合 §6.8 O1 与 §6.9；强制态无法通过遮罩/空白绕过。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §6 装配蓝图 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | B02 对外接口（`B02SelfCheckOptions` 字段、`CheckItem` 结构、`SummaryTone` 取值）未冻结 | 按 §6.8 O1 给出建议签名；开发前评审并回填规格附录 A |
| 2 | `CheckItem.Note` 的逐项说明文案与 `Summary` 的通过/未通过原文以 DEMO 为准，规格未逐字内联 | 实现时由控制器从 DEMO 自检清单取原文传入；逐字核对纳入 A24 走查 |
| 3 | 再次打开自检时底部「关闭」按钮的数量与位置（§6.8 O1 写「X /『关闭』/ 遮罩 / 底部『关闭』」） | 按「Footer = 重新自检 + 主按钮（文案变『关闭』）」实现，X 与遮罩走 `OnClose`；是否另加独立「关闭」按钮待确认 |
| 4 | B 层对外 Go 接口（构造函数名/选项字段）未在规格书冻结 | 本文接口为按 §6 装配蓝图的建议签名，仅供评审；开发前须由接口评审确认后回填规格书 |
