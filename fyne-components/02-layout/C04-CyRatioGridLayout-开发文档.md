# C04 · CyRatioGridLayout 加权网格布局 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C04` |
| 组件名称 | `CyRatioGridLayout`（加权网格布局） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-row` / `el-col`（24 栅格 + `gutter`） | 实现文件 | `ui/cy_ratio_grid.go` |
| 规格基线 | 规格书 v1.0 §5 C04 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C04-CyRatioGridLayout-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C04 `CyRatioGridLayout` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C04-CyRatioGridLayout-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：加权网格容器：列按权重（fr）分配宽度、行按「固定 px / 权重 / 按内容」分配高度，子项通过 `GridCell` 指定行列与跨行跨列。替代 Fyne 只能等分的 `GridLayout`，是 1920 与 1366 两档单屏布局的尺寸骨架。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中高（布局算法、断点防抖、越界容错） · **DEMO 锚点**：`styles.css` 85–119 行 `.kgrid-*` / `.ga-*` 网格定义；`app.js` `switchView`（1951 行）相关紧凑切换

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_ratio_grid.go     # C04 实现：`CyRatioGrid` 容器、`cyGridLayout` 实现 `fyne.Layout`/`MinSize`、`CyGridRow/CyGridCell`
├── cy_ratio_grid_test.go  # C04 测试：TC-C04-xx + 可选黄金截图
├── ui/cy_breakpoint.go（建议）  # 断点类型 `Breakpoint`、阈值判定与 100ms 防抖辅助；与 C01/C03 共用，文件名待确认
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_ratio_grid.go` | 是 | `CyRatioGrid` 容器、`cyGridLayout` 实现 `fyne.Layout`/`MinSize`、`CyGridRow/CyGridCell` |
| `ui/cy_ratio_grid_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_breakpoint.go（建议）` | 按需 | 断点类型 `Breakpoint`、阈值判定与 100ms 防抖辅助；与 C01/C03 共用，文件名待确认 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`layout`、`canvas`、`math`；C01 令牌（仅尺寸/间距） | 业务包；具体组件；滚动容器（网格本身不滚动，滚动由单元格内容自持） |

## 4. 接口设计

```go
func NewCyRatioGridLayout(o CyRatioGridLayoutOptions) *CyRatioGridLayout
func (g *CyRatioGridLayout) SetColumns(cols []float32)
func (g *CyRatioGridLayout) SetRows(rows []CyGridRow)
func (g *CyRatioGridLayout) SetGap(gap float32)
func (g *CyRatioGridLayout) SetOnBreakpoint(fn func(Breakpoint))
func (g *CyRatioGridLayout) Refresh()
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C04-CyRatioGridLayout-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 列宽/行高算法在 `Layout` 内实时计算；`MinSize` 按各列内容最小值加权求和、行高累加（含 gap）。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

布局在 `Layout(objects, size)` 中实时计算：列宽 `=(size.Width-gap*(n-1))*w_i/Σw`；固定行取 `Value`，权重行按剩余高度分；`Fixed` 自适应行（`Value=0`）取内容 `MinSize().Height`。断点变化只在阈值穿越时触发 `OnBreakpoint`，不每帧触发。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- `Layout(objects, size)` 每次布局按当前 `Columns/Rows/Gap` 实时计算：先按权重分列（`w_i/Σw` 乘以扣除 gap 的可用宽），再把固定行、权重行、自适应行依次落位。
- 断点检测在 `Layout` 中比较上次宽度与本次宽度是否跨过 1400/1500；跨过则起 100ms `time.AfterFunc` 合批，到期经 `RunOnMain` 触发 `OnBreakpoint` 一次。
- `SetColumns/SetRows/SetGap/SetOnBreakpoint` 只更新参数并 `Refresh`，不重建子对象；单元格越界或重复占用记日志后忽略。

**实现要点（规格 §5 原文，开发依据）**：

`cyGridLayout` 实现 `Layout` 与 `MinSize`；`MinSize` 宽度按各列内容最小值加权求和（跨列取该列最小值和）；高度按行累加；`Layout` 中先按权重分列、再按行分高，逐格 `Move/Resize`；`OnBreakpoint` 通过 `time.AfterFunc` 合批后 `RunOnMain` 回调。

## 6. 样式规范

- 自身不绘制背景与边框；间距即 gap（默认 12，Compact 9），内边距由外层 C03 或卡片内边距负责。
- 子项尺寸完全由单元格决定（`Move/Resize`），不得给网格设置 padding 或圆角。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

单元格最小尺寸取内容 `MinSize()`；可用高度小于所有行最小值时按最小值排布并由外层（C03）裁剪或滚动；**溢出处理责任在子组件**（卡片内部滚动）。权重列宽度下限 0，不设最小列宽。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 单元格加入顺序必须按「行优先、列次之」排列，确保读屏/焦点遍历顺序与视觉阅读顺序一致（左列从上到下，再中列、右列）。
- 跨行/跨列单元格不改变逻辑阅读顺序提示：组件自身不做语义合并，语义由子卡片标题承担。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C04-01` | 功能 | Given 容器宽 1892、`Columns{0.92,1.5,0.92}`、`Gap 12` When 布局 | 三列宽约为 `(1892-24)×0.92/3.34`、`×1.5/3.34`、`×0.92/3.34`，误差 ≤1px |
| `TC-C04-02` | 功能 | Given `Rows{Fixed 256, Weight 1}`、可用高 900、gap 12 When 布局 | 行高为 256 与 `900-256-12=632`；`Fixed` 行中 (0,0) 与 (0,2) 两卡顶对齐且等高 |
| `TC-C04-03` | 状态 | Given `Columns{1,1.15}`、首行 `Fixed 0` When 横幅卡内容 MinSize 高 96 | 首行高 96（按内容自适应），第二行占剩余高度 |
| `TC-C04-04` | 状态 | Given 宽度 1501 When 把宽改为 1399 并触发多次重排（<100ms） | `OnBreakpoint` 仅回调一次且入参 `compact` |
| `TC-C04-05` | 边界 | Given 单元格 `Col:5` 超出 3 列 When 布局 | 该单元格被忽略并记录一次调试日志；其余单元格正常布局，不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 列宽、行高、gap 的计算结果与公式及 §6.9 度量表一致（任务页/设备页/设置页/双栏弹层四类示例逐像素比对误差 ≤1px）。
[ ] 跨行跨列（队列卡 `RowSpan:2`、横幅卡 `ColSpan:2`）位置与尺寸正确，无重叠。
[ ] `OnBreakpoint` 在 1400/1500 阈值来回跨越时每次仅回调一次（100ms 内多次变化合批）。
[ ] 修改 `Columns/Rows/Gap` 后只重排不闪烁；无子对象被重建（对象指针不变）。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C04 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

无组件级待确认项；通用待确认项（Q1–Q6、命名归一化 TBD-01 等）见 [README.md](../README.md) 的「待确认清单」。
