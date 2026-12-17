# C05 · CyCard 卡片容器 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C05` |
| 组件名称 | `CyCard`（卡片容器） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-card` | 实现文件 | `ui/cy_card.go` |
| 规格基线 | 规格书 v1.0 §5 C05 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C05-CyCard-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C05 `CyCard` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C05-CyCard-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：单屏看板的基本信息容器：统一卡头（图标 + 标题 + 副标题 + 右侧工具区）、主体与可选底栏；主体可按需内部滚动，`Emphasized` 变体用于当前操作焦点卡（队列）。一个卡片对应一块业务信息区，是 B03–B06 页面装配的主粒度。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（三段布局、滚动归属、emphasis 变体） · **DEMO 锚点**：`index.html` 116–154 行（任务五卡）、194–247 行（设置卡）；`styles.css` 120–170 行 `.card*`、253–285 行 `.cur-*`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_card.go           # C05 实现：`CyCard`、`CyCardOptions`、卡头/主体/底栏绘制与滚动包装
├── cy_card_test.go      # C05 测试：TC-C05-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_card.go` | 是 | `CyCard`、`CyCardOptions`、卡头/主体/底栏绘制与滚动包装 |
| `ui/cy_card_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`container`、`canvas`、`layout`、`theme`；C01 令牌、C02 图标、C06 分割线（可选） | 业务包；B 层页面；任何 C09–C35 具体组件（工具/主体由调用方注入，卡片不得反向 import） |

## 4. 接口设计

```go
func NewCyCard(o CyCardOptions) *CyCard
func (c *CyCard) SetTitle(title string)
func (c *CyCard) SetSubtitle(subtitle string)
func (c *CyCard) SetHeaderTools(tools fyne.CanvasObject)
func (c *CyCard) SetBody(body fyne.CanvasObject)
func (c *CyCard) SetFooter(footer fyne.CanvasObject)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C05-CyCard-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `SetTitle/SetSubtitle/SetHeaderTools/SetBody/SetFooter/Refresh` 见规格 §5 方法行；签名未列入附录 A，待冻结【待确认】。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`Title`、`Subtitle`、`Icon`、`HeaderTools` 全空时（如设备页横幅卡）不绘制卡头，否则绘制卡头；紧凑断点隐藏副标题并收紧内边距（头 9×12、标题 14px）；`Emphasized` 改变描边/底；`Footer=nil` 隐藏底栏；主体滚动条仅在溢出时显示。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 卡头可见性：`Title`、`Subtitle`、`Icon`、`HeaderTools` 全空时不绘制卡头（默认约定，见 §10）；否则绘制。
- 主体滚动：`Scrollable=true` 时 Body 包入滚动容器并取可分配高度；`false` 时按内容 `MinSize`（配合 C04 自适应行）。
- `SetBody` 替换后需重置滚动偏移到顶部（避免继承旧滚动位置）；`SetFooter(nil)` 移除底栏并回收高度。

**实现要点（规格 §5 原文，开发依据）**：

自绘卡片外框 `canvas.Rectangle{CornerRadius:12, FillColor:surface, StrokeColor:border, StrokeWidth:1}`；头部用 `BorderLayout` 或自定义 `cyCardHeaderLayout`（左：图标+两行文字；右：工具区；高=`padding*2+文字高`）；主体放入 `BorderLayout.Center`，`Scrollable` 时 `Content` 为 `container.NewScroll(body)` 且 `Scroll.SetMinSize(fyne.NewSize(0, BodyMinHeight))`；底栏另绘背景与上分隔线。阴影不绘制高斯模糊（见 §1.5-5），以描边+可选偏移浅色圆角矩形近似。

## 6. 样式规范

- 底色 `surface #fff`，1px `border #e5e9f0`，圆角 12；头/体/脚以 1px `border` 分隔（无阴影质感）。
- 卡头：内边距约 12×14（Compact 9×12），图标 17（紧凑 15）主色，标题 15px 粗（表格密集区 14 粗），副标题 11.5px `text3`。
- 主体：内边距 12（统计卡）/14（列表卡）；滚动条宽 9、滑块 `#c9d3e2` 圆角 9。
- 底栏：`surface2` 底、上边框 `border`、内边距 10×14；`Emphasized` 用主色描边 + 极浅主色底/顶线（复用 §1.3 `primary-soft`）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

父容器必须给出确定高度或位于自适应高度行；`Scrollable=true` 时必须处于有界高度容器（网格/对话框），否则滚动体按最小高度展开；头部单行不换行，标题过长截断；`HeaderTools` 总宽超过可用宽时工具区优先保留，标题省略。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 卡头 `Title` 是该卡片的语义摘要；图标仅为装饰（有标题伴随，不需要 A11yLabel）。
- 卡内滚动区必须可由触摸拖动滚动（Fyne `Scroll` 支持），不得要求双指或滚轮。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C05-01` | 功能 | Given `CyCardOptions{Title:"统计信息", Subtitle:"…", Icon:"activity", Body:body}` When 布局 | 渲染卡头（图标 + 标题 + 副标题 + 工具区）与主体；`MinSize` 等于各段最小值之和 |
| `TC-C05-02` | 状态 | Given `Scrollable:true` 且 Body 高 800，卡体可用高 300 When 构造 | Body 位于滚动容器内，卡高不随内容增长，可拖动查看余下 500px |
| `TC-C05-03` | 状态 | Given 已调用 `SetBody(newBody)` When 布局 | 旧主体不再布局；新主体显示且滚动偏移为 0 |
| `TC-C05-04` | 边界 | Given `Title`/`Subtitle`/`Icon` 均为空且无工具 When 构造 | 不绘制卡头，主体占满整卡（高度对齐由父布局决定） |
| `TC-C05-05` | 回归 | Given `Emphasized:true` When 绘制 | 描边为主色 1px、底色为 `surface`（极浅主色底）；与普通卡仅此差异 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 卡头、主体、底栏三段的尺寸与 §6.9 度量表一致（卡头内边距、底栏 10×14、滚动条 9px、圆角 12）。
[ ] `Scrollable` 为 true 时内容超出不撑高卡片；为 false 时按内容报 `MinSize`。
[ ] `Footer=nil` 无底栏且不占高度；`Emphasized` 与普通卡视觉可区分且仅一张。
[ ] 通过 `SetBody/SetFooter/SetTitle` 更新不重建卡对象本身（外部持有的指针有效）。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C05 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 卡头隐藏条件（`Title` 为空是否隐藏）规格未明示 | 默认：标题、副标题、图标、工具全空时隐藏卡头；否则显示 |
| 2 | 设备页横幅卡、详情分区是否复用 C05（DEMO 中为无卡头 `.card`） | 默认复用 C05（依赖上一条隐藏规则）；若评审否，则 B04/B07 直接布局 |
