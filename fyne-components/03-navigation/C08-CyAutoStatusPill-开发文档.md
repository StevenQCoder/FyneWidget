# C08 · CyAutoStatusPill 自动运行状态胶囊 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C08` |
| 组件名称 | `CyAutoStatusPill`（自动运行状态胶囊） | 所属分层 | 03 导航（`03-navigation`） |
| 对应 Element Plus | `el-tag`（可点击状态标签）+ 状态指示 | 实现文件 | `ui/cy_auto_status_pill.go` |
| 规格基线 | 规格书 v1.0 §5 C08 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C08-CyAutoStatusPill-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C08 `CyAutoStatusPill` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C08-CyAutoStatusPill-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：顶栏左侧常驻的「自动运行状态胶囊」：既是当前运行模式的唯一常驻指示灯（手动暂停 / 自动运行中 / 警告），也是登录自检与运行接收配置的统一入口（点击触发 `check-open`）。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低 · **DEMO 锚点**：`index.html` 81 行 `#autoStatus`；`styles.css` `.kb-auto` 段；`app.js` `renderAutoStatus`（约 727 行）

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_auto_status_pill.go  # C08 实现：`CyAutoStatusPill`、`CyAutoStatusPillOptions`、两态渲染与 `SetState`
├── cy_auto_status_pill_test.go  # C08 测试：TC-C08-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_auto_status_pill.go` | 是 | `CyAutoStatusPill`、`CyAutoStatusPillOptions`、两态渲染与 `SetState` |
| `ui/cy_auto_status_pill_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`time`（仅格式化）；C01 令牌、C02 图标 | 业务包；C30/C31（弹层由控制器打开，胶囊不持有弹层引用）；C07（由顶栏内嵌，不反向依赖） |

## 4. 接口设计

```go
func NewCyAutoStatusPill(o CyAutoStatusPillOptions) *CyAutoStatusPill
func (p *CyAutoStatusPill) SetState(running bool, lastAutoAt string)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C08-CyAutoStatusPill-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `SetState` 见规格 §5 使用说明但未列入附录 A，签名待冻结【待确认】。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

按下态瞬时加深；禁用无；`Running` 与 `LastAutoAt` 更新重绘。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 两态显示逻辑：`Running=true`（绿）与 `Running=false`（琥珀）；`LastAutoAt` 只影响 true 态的副文。
- `SetState` 值未变化时不重绘；`Running` 切换时同时重算主文、副文、底色与圆点色。

**实现要点（规格 §5 原文，开发依据）**：

自绘圆角底（`color.NRGBA` 叠加 `surface` 近似半透明：rgba(34,197,94,.12)→在 `#111a2b` 上为 `#152c33` 等效实色，直接使用混合后不透明色保证一致）；边框 1px；左侧圆点 9px + 外圈 16px 半透明环（两个 `canvas.Circle`）；文字 `canvas.Text` 13 bold、副文 11.5 `#9fb2cd`；实现 `fyne.Tappable`，使用 `canvas.NewCircle`+`Text` 组合，点击时置 `cursor` 无。

## 6. 样式规范

- 胶囊圆角 99（全圆角），高约 44px（触摸目标达标）；左圆点 + 主文 13px 粗 + 副文 11.5px 次行。
- 配色取 §1.3：自动运行 `st-done #16a34a / #e8f7ed`；手动暂停 `st-warn #d97706 / #fff7e8`；文字与底色对比度 ≥4.5:1。
- 可选呼吸动效（P1）：绿点明暗脉冲，按 `fyne.NewAnimation` 实现，可关闭。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

单行不换行；最小高约 40px；内边距 8×12；圆角 9；与品牌区间距 10px；不可被压缩截断（父布局给固定内容宽）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 触摸目标高 ≥44px、宽随文字；具备 `OnTapped` 实现，键盘可触发。
- 读屏语义建议包含模式 + 动作（如「手动模式 · 已暂停，打开自检与运行配置」）——由 A11yLabel 提供。
- 状态不单靠颜色：主文文字直接表达「手动模式 · 已暂停 / 无人值守 · 自动运行中」。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C08-01` | 功能 | Given `Running:false` When 构造并布局 | 琥珀底；主文「手动模式 · 已暂停」；副文为 `PausedSubText` 默认文案 |
| `TC-C08-02` | 状态 | Given `Running:false` When `SetState(true, "15:08:30")` | 切为绿底、主文「无人值守 · 自动运行中」、副文「最近自动推进 15:08:30」 |
| `TC-C08-03` | 状态 | Given `Running:true, LastAutoAt:""` When 构造 | 副文为「已连接 · 自动推进就绪」 |
| `TC-C08-04` | 触摸 | Given 胶囊已显示 When 点击胶囊区域 | `OnTapped` 触发一次；点击顶栏其他区域不触发 |
| `TC-C08-05` | 边界 | Given `SetState(true, "15:08:30")` 后再次传入相同值 | 不触发重绘（值比较命中） |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 两种运行态的文案、配色与 §5 参数表/§3.3 一致；`LastAutoAt` 为空时副文正确回退。
[ ] 点击胶囊触发且仅触发 `OnTapped` 一次；胶囊不自行打开/关闭任何弹层。
[ ] 触摸目标高 ≥44px；文字对比度 ≥4.5:1；状态为「颜色 + 文字」双编码。
[ ] `SetState` 更新后不重建顶栏其他区域。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C08 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `SetState(running, lastAutoAt)` 的最终签名未列入附录 A | 按 `SetState(running bool, lastAutoAt string)` 预留；冻结时补录 |
| 2 | 是否存在「部分不可用但自动运行」的独立视觉态规格未定义 | 默认复用绿色运行态，具体可用性由 `check-open` 弹层展示；如需独立状态需补规格 |
