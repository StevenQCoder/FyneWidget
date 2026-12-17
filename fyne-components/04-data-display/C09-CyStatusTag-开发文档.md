# C09 · CyStatusTag 状态标签 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C09` |
| 组件名称 | `CyStatusTag`（状态标签） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-tag`（`type` / `effect` / `round`） | 实现文件 | `ui/cy_status_tag.go` |
| 规格基线 | 规格书 v1.0 §5 C09 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C09-CyStatusTag-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C09 `CyStatusTag` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C09-CyStatusTag-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：全应用统一的状态标签：把 16 个业务状态键映射为「文字 + 色点 + 语义色底」的胶囊；卡片头、表格单元格、弹层摘要与列表项里的状态一律经它渲染，保证同一状态在全应用同色同文。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低（字典映射与胶囊绘制） · **DEMO 锚点**：`app.js` `STATUS`（9 行）与 `tag()` 调用点；`styles.css` `.tag-*` 段

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_status_tag.go     # C09 实现：`CyStatusTag`、状态字典、胶囊绘制、`SetStatus/SetLabel`
├── cy_status_tag_test.go  # C09 测试：TC-C09-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_status_tag.go` | 是 | `CyStatusTag`、状态字典、胶囊绘制、`SetStatus/SetLabel` |
| `ui/cy_status_tag_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌 | 业务包；任何需要状态判断的容器（映射表只读常量，不引用 controller/store） |

## 4. 接口设计

```go
func NewCyStatusTag(status string) *CyStatusTag
func (t *CyStatusTag) SetStatus(status string)
func (t *CyStatusTag) SetLabel(label string)
func (t *CyStatusTag) SetTone(tone string)
func (t *CyStatusTag) SetSize(size string)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C09-CyStatusTag-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结的构造为 `NewCyStatusTag(status string) *CyStatusTag`；`Label/Tone/Size/A11yLabel` 的覆盖入口与 `SetStatus/SetLabel` 签名未列入附录 A，见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetStatus(status string)`、`SetLabel(label string)`、`SetTone(tone string)`、`SetSize(size string)` 重绘；无交互态。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无内部状态机：显示 = 状态映射字典查表（`Status → {Label, Tone}`），`SetStatus/SetLabel` 后立即重绘。
- 状态切换时宽度变化（如「打印中」→「已拦截」），`MinSize` 随文本重新计算，父布局自动重排。

**实现要点（规格 §5 原文，开发依据）**：

`cyTag` 自定义 Widget：Renderer 含 `canvas.Rectangle`（圆角 7/5，底色，圆角矩形需 Fyne ≥ v2.4）、可选 `canvas.Circle`（圆点）、`canvas.Text`（粗体 12/11）；`MinSize = 内边距 + 圆点 + 间距 + 文本宽`；不响应点击。

## 6. 样式规范

- 胶囊圆角 99，内边距约 4×8（mini 更紧），左侧 6px 圆点 + 文字 12px 粗（mini 11px）。
- 七个 Tone 配色取 §1.3 状态色组：running `#2563eb/#eaf1ff`、priority `#d97706/#fff4e4`、done `#16a34a/#e8f7ed`、blocked `#dc2626/#fdecec`、neutral `#64748b/#f0f3f8`、warn `#d97706/#fff7e8`、plain 白底 `border` 描边 `text2`。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

单行不换行；宽度随内容；不可压缩省略（需要截断时由父容器处理；表内状态列给固定列宽）；高度约 26px（mini 约 19px）。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 状态语义以文字为准：色点/底色只是辅助，去掉颜色后文字仍可完整判读。
- 文字与底色对比度 ≥4.5:1。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C09-01` | 功能 | Given 16 个状态键 When 逐个 `NewCyStatusTag` 并布局 | 每个键的文案、底色、圆点色与 §5 C09 表一致；无 panic |
| `TC-C09-02` | 边界 | Given `"unknown"` When 构造并记录调试日志 | 回退为 `queued` 的文案与配色，日志出现一次告警 |
| `TC-C09-03` | 状态 | Given `running` When `SetStatus("printed")` | 文案变「已打印」、色点与底色变绿系；`MinSize` 宽度随新文案变化 |
| `TC-C09-04` | 状态 | Given `blocked` When `SetLabel("重打")` | 仅文案变为「重打」，底色/色点仍为红系 blocked |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 16 个状态键的默认文案与色值与规格 §3.3 / §5 C09 完全一致。
[ ] mini 与 normal 两档在卡片头/表格中的尺寸与 §6.9 度量一致（mini 不撑高 34px 表头）。
[ ] 未知状态回退 `queued` 且不崩溃；`SetStatus/SetLabel` 生效。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C09 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `Size` / `Tone` / `Label` 的传参方式与 `SetStatus/SetLabel` 签名未列入附录 A | 默认保留 `NewCyStatusTag(status)` 并在 Options 化或 setter 冻结后统一；本文按参数表描述能力 |
