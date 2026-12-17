# C11 · CyProgressBar 进度条 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C11` |
| 组件名称 | `CyProgressBar`（进度条） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-progress`（`percentage` / `stroke-width` / `color` / `status`） | 实现文件 | `ui/cy_progress_bar.go` |
| 规格基线 | 规格书 v1.0 §5 C11 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C11-CyProgressBar-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C11 `CyProgressBar` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C11-CyProgressBar-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：水平进度条：当前任务打印进度（8px 渐变条，主色）与系统信息卡的内存/硬盘/CPU 占用条（6px，自动阈值变色）、碳带余量小条（warn）；圆角轨道 + 填充，`Animate` 可关。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低中（补间动画、阈值色切换） · **DEMO 锚点**：`styles.css` `.progress`/`.progress-bar` 段；`app.js` `renderCurrent` / `renderSysInfo` 中占用条

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_progress_bar.go   # C11 实现：`CyProgressBar`、`CyProgressBarOptions`、填充绘制、auto 阈值与 `SetValue`
├── cy_progress_bar_test.go  # C11 测试：TC-C11-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_progress_bar.go` | 是 | `CyProgressBar`、`CyProgressBarOptions`、填充绘制、auto 阈值与 `SetValue` |
| `ui/cy_progress_bar_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`animation`、`layout`、`theme`、`image/color`、`math`；C01 令牌 | 业务包；采样/统计逻辑（数值由控制器注入） |

## 4. 接口设计

```go
func NewCyProgressBar(o CyProgressBarOptions) *CyProgressBar
func (b *CyProgressBar) SetValue(v float32)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C11-CyProgressBar-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `NewCyProgressBar(o CyProgressBarOptions) *CyProgressBar` 见附录 A；`SetValue` 见规格 §5 使用说明，签名待冻结【待确认】。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetValue` 更新目标值并按 `Animate` 过渡；`Tone=auto` 每次值变重算色；`Value<=0` 不绘制填充（宽度 0，不可见）；`Value>=Max` 填满。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无状态机；内部记录当前显示值（动画期间为插值）。`SetValue` 目标值与显示值相同时不重绘。
- `Animate=true` 且已有显示值时播放 450ms 补间（`fyne.NewAnimation`）；首次绘制直接落到目标值，不播动画。
- `Tone="auto"` 在目标值变化时重算颜色：`pct = Value/Max*100`；`<60` done、`<80` warn、其余 err（边界 60 与 80 分别归入 warn、err）。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyProgress`：Renderer 画轨道圆角矩形 + 填充圆角矩形；`primary` 用 `canvas.LinearGradient{StartColor, EndColor, Angle: 0}` 作为填充矩形 `FillColor`；`Layout` 中填充宽 = `clamp(v/Max)*availW`；动画帧中 `RunOnMain` 更新并 `Refresh`（或在主线程 ticker 驱动）。

## 6. 样式规范

- 轨道：圆角 99、高 `Height`、色 `TrackColor`（默认 #e8eef8）；填充：圆角 99、渐变（primary）或纯色（auto/warn 等）。
- 宽度由父布局分配（通栏），无最小宽度要求；上下外边距由容器控制。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

宽度随父容器（最小 20）；高度固定 `Height`；圆角胶囊（半径=Height/2）；不显示内嵌文字。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 进度条不可聚焦；语义由相邻百分比文本承担（如「进度 64%」「内存使用率 62%」）。
- 纯色/渐变条不单独表意：阈值色必配百分比数字与文字（已用/总量）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C11-01` | 功能 | Given `Value:64, Max:100, Tone:"primary"` When 布局 | 填充长度为轨道宽的 64%；渐变自 `#3b82f6` 至 `#1d4ed8` |
| `TC-C11-02` | 状态 | Given `Tone:"auto"` When 依次 `SetValue(59)`/`60`/`79`/`80` | 填充色依次 done(绿) / warn(琥珀) / warn(琥珀) / err(红) |
| `TC-C11-03` | 边界 | Given `Value:150` 或 `-5` When 设置并读取占比 | 钳制为 100% / 0%，无 panic |
| `TC-C11-04` | 状态 | Given `Animate:false` When `SetValue` | 立即重绘到新值，不创建动画；`Animate:true` 时约 450ms 后到达 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] `Value/Max` 归零的安全处理与钳制逻辑正确（`Max<=0` 按 100）。
[ ] auto 三档阈值（60/80）与颜色符合 §5 C11；高度 8/6、圆角 99。
[ ] 不显示也不格式化数字；关闭动画功能与验收不受影响。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C11 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `SetValue` 签名与 `Animate` 默认值（规格参数表未标默认） | 默认 `Animate:true`（P1 可关）；签名按 `SetValue(v float32)` 预留 |
