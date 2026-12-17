# C23 · CyOptionCardGroup 大选项卡组 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C23` |
| 组件名称 | `CyOptionCardGroup`（大选项卡组） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-radio-group` + `el-radio`（`border` / `disabled`）+ 卡片式自定义内容 | 实现文件 | `ui/cy_option_card_group.go` |
| 规格基线 | 规格书 v1.0 §5 C23 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C23-CyOptionCardGroup-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C23 `CyOptionCardGroup` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C23-CyOptionCardGroup-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：大选项卡组（卡片式单选）：每项由标题 + 说明/徽标组成，可禁用并显示徽标；用于「任务接收协议」3 选 1（SSE / RabbitMQ / MQTT）与「接收模式」2 选 1（全量接收 / 按账套角色），登录自检弹层右栏与设置页「运行与接收配置」卡共用同一组件，仅切换 `Compact` 与 `Columns`。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（卡片多态绘制 + 等权网格 + 禁用徽标） · **DEMO 锚点**：`styles.css` `.opt-card` / `.opt-card.active` / `.opt-card.disabled` / `.opt-card-badge`；`app.js` `renderProtocolOpts` / `renderModeOpts` / 自检右栏

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_option_card_group.go  # C23 实现：`CyOptionCardGroup`、`OptionCard`、`cyOptionCard` 卡片绘制、徽标、等权网格布局、`Tappable`
├── cy_option_card_group_test.go  # C23 测试：TC-C23-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_option_card_group.go` | 是 | `CyOptionCardGroup`、`OptionCard`、`cyOptionCard` 卡片绘制、徽标、等权网格布局、`Tappable` |
| `ui/cy_option_card_group_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌 | 业务包；配置读写与日志（由控制器处理）；C29（由父容器排列，本组件自带网格） |

## 4. 接口设计

```go
func NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup // 无 setter，重建实例
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C23-CyOptionCardGroup-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 未列出 `NewCyOptionCardGroup` 与 `CyOptionCardGroupOptions`：按命名规则应为 `NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup`【待确认】。规格 §5 未具名任何 setter。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

未选（白底、1px `borderStrong`、圆角 9）；选中（底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、标题 `primary`、右上/标题内联徽标「当前」底 `#dce9ff` 字 `primary`）；禁用（底 `#f6f7f9`、虚线 `borderStrong`、整体不透明度 0.66、标题内联徽标 `二期迭代` 底 `#eceff3` 字 `text3`，不响应点击）；按下瞬时。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无持久状态：选中、禁用、按下均由 `Options` 决定；`Items` 或 `Value` 变化默认由控制器重建实例（或调用构建新实例替换）。
- 命中：启用卡片整块为热区（宽 = 单元格宽，高 ≥ 最小高），实现 `fyne.Tappable`；禁用卡片不注册点击或 `Tapped` 返回。
- 点击启用且非当前项 → `OnChanged(new)`；点击已选项 → 不回调；点击禁用项 → 不回调、无视觉变化。
- 按下瞬时：选中/未选底色加深一档；`Columns` 超出 1–4 取边界值；`Columns` 大于 `Items` 数时多余列为空。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyOptionCard`（圆角底 + 边框/内描边 + 文本行 + 徽标）与网格布局（C04 `Columns` 等权）；徽标为小圆角胶囊（高 ~18–20，10.5px 粗）；禁用卡片仍参与布局但不实现 `Tappable`（或 `Tapped` 直接 return）。

## 6. 样式规范

- 未选：白底、1px `borderStrong`、圆角 9；选中：底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、标题 `primary`，标题内联徽标「当前」（底 `#dce9ff`、字 `primary`）。
- 禁用：底 `#f6f7f9`、虚线 `borderStrong`、整体不透明度 0.66，内联徽标（文本取 `DisabledBadge`，默认「二期迭代」）底 `#eceff3`、字 `text3`。
- 非紧凑：最小高 66、内边距 9×12、标题 14px、说明 11.5px、行列间距 9；紧凑：最小高 54、内边距 6×8、标题 12.5px、说明 10.5px、间距 6。
- 徽标为小圆角胶囊（高约 18–20、10.5px 粗）；卡片宽度填满单元格，文本左对齐、标题行可换行、说明单行或按宽换行。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

等宽网格，列数 `Columns`，行列间距 `Gap`（非紧凑 9 / 紧凑 6）；卡片宽度填满单元格，高度至少 `MinHeight`（紧凑 54）；标题行可换行，说明单行或按宽度换行；文本左对齐。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 选中态同时以「浅蓝底 + 蓝边 + 标题主色 +『当前』徽标」多重编码，不单靠颜色。
- 禁用态以「灰底虚线 + 0.66 不透明度 + 徽标文字」表达，读屏由说明文本（如「二期迭代」）传达不可选原因。
- 卡片最小高 54（紧凑）/66（标准）满足触摸目标 ≥44；卡片间距 6（紧凑）需确保相邻热区不重叠（命中按单元格内缩绘制区域判定）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C23-01` | 功能 | Given 协议 3 项 `Value:"sse", Columns:3, Compact:false` When 布局 | 三卡等宽三列、间距 9；SSE 呈选中态（`primarySoft` 底、`#a9c3f5` 边、标题 `primary`、「当前」徽标）；RabbitMQ/MQTT 灰底虚线、徽标「二期迭代」 |
| `TC-C23-02` | 状态 | Given `Compact:true` When 布局 | 卡片最小高 54、内边距 6×8、标题 12.5、说明 10.5、间距 6；说明取 `CompactNote` |
| `TC-C23-03` | 交互 | Given 选中 `sse` When 点击 RabbitMQ（禁用） | 不触发 `OnChanged`，选中态不变 |
| `TC-C23-04` | 交互 | Given 模式组 2 项选中「全量接收」 When 点击「按账套角色」 | `OnChanged` 调用一次并传入对应 `Value`；再次点击已选项不回调 |
| `TC-C23-05` | 边界 | Given `Value:"rabbitmq"`（禁用项）When 构造 | 回退为首个启用项 `sse`，记调试日志，不 panic |
| `TC-C23-06` | 边界 | Given `Columns:0` / `9` When 构造 | 分别钳制为 1 / 4；`Items` 少于列数时网格补齐空位且无 panic |
| `TC-C23-07` | 状态 | Given `Note:""` When 布局 | 说明文本回退显示 `Label`；`CompactNote` 同理 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 选中 / 未选 / 禁用三态与标准、紧凑两档尺寸逐值符合 §5 C23。
[ ] 协议 3 选 1 与模式 2 选 1 两种布局正确，共用同一组件；禁用项不可选、不回调。
[ ] 徽标「当前」「二期迭代」由组件绘制，位置与配色一致。
[ ] 不处理业务写入；构造与选项类型已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C23 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 构造函数 `NewCyOptionCardGroup` 与 `CyOptionCardGroupOptions` 未列入附录 A | 按命名规则预留 `NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup`；开发前补录附录 A |
| 2 | `Options` 结构 `OptionCard` 未在附录 A 定义 | 字段按 §5 参数表逐字：`Value/Label/Note/CompactNote/Disabled/DisabledBadge` |
| 3 | 无 setter：`Value/Items` 更新方式未冻结 | 默认由控制器重建实例或整体替换；如需原地更新，先在附录 A 冻结 `SetValue/SetItems` |
