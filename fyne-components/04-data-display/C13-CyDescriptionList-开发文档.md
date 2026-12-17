# C13 · CyDescriptionList 键值行列表 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C13` |
| 组件名称 | `CyDescriptionList`（键值行列表） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-descriptions`（纵向单列）/ 描述清单 | 实现文件 | `ui/cy_desc_list.go` |
| 规格基线 | 规格书 v1.0 §5 C13 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C13-CyDescriptionList-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C13 `CyDescriptionList` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C13-CyDescriptionList-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：纵向键值行列表：`kv`（设备身份 8 行）、`boxed`（弹窗信息清单：Text2 行 + 右对齐值）、`summary`（设备状态摘要：图标 + 标签 + 右对齐语义色值，可选带小进度条）、`chip`（当前任务元信息胶囊行）；支持行分隔线、行内边距与标签列宽定制。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（四种变体 + 行内 Trailing + MinSize） · **DEMO 锚点**：`app.js` `renderDeviceSummary`（937 行）、`detailHTML` 的 `boxed` 清单（C32 Rows 同源）、`renderCurrent` 的 `.cur-meta`

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_desc_list.go      # C13 实现：`CyDescriptionList`、四种变体绘制、`SetRows`
├── cy_desc_list_test.go  # C13 测试：TC-C13-xx + 可选黄金截图
├── ui/cy_description_list_renderer.go  # 可选拆分：渲染器与四种变体行绘制（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_desc_list.go` | 是 | `CyDescriptionList`、四种变体绘制、`SetRows` |
| `ui/cy_desc_list_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `ui/cy_description_list_renderer.go` | 按需 | 可选拆分：渲染器与四种变体行绘制（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标 | 业务包；C11（碳带条由调用方作为 `Trailing` 传入，组件不直接 new） |

## 4. 接口设计

```go
func NewCyDescriptionList(o CyDescriptionListOptions) *CyDescriptionList
func (l *CyDescriptionList) SetRows(rows []KVRow)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C13-CyDescriptionList-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `SetRows` 签名与 `RowPadding` 单位（px 数值或枚举）未列入附录 A，见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`SetRows(rows []KVRow)` 重绘；`summary` 行 `Trailing` 宽度为 110px 小进度条；无点击态。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无状态；`SetRows` 后按新行数重算 `MinSize` 高度并刷新。
- `summary` 行的 `Trailing` 若提供，绘制在右侧值下方/旁侧（按规格：值右对齐、条在值下方宽约 110px）。

**实现要点（规格 §5 原文，开发依据）**：

`cyDescList` 用 VBox 行容器，行内自定义 `cyKVRow` 布局：左标签（可选图标）、右值（flex、右对齐）；`boxed` 外框用圆角矩形；`chip` 单行自绘。

## 6. 样式规范

- kv 行：高约 38–40，标签 12.5px `text2`、值 12.5px `text` 粗（等宽由 `Mono`）；分隔线 `#eef1f6`。
- boxed 行：底 `surface2` 或白底 + 1px 边，标签 13px `text2`、值 13.5px 粗；行内边距 9×0。
- summary 行：左侧图标 16px `text3` + 标签 13px `text2`；右侧值 13.5px 粗 + 语义色；小进度条 6px 高、宽约 110。
- chip 行：每项为圆角胶囊（底 `surface2`、1px `border`、高约 32），标签 10.5（仅宽屏显示）或隐藏、值 12px 粗。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

值右对齐，长值按字符换行；行最小高：kv 约 34、boxed 约 30、summary 约 40、chip 32；`chip` 放在横向等宽容器（3 列 gap 7）中，超长值单行省略并保留标签。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 行按 Rows 顺序阅读（标签 → 值）；`summary` 的图标仅为辅助，语义靠值文本。
- chip 变体标签字号小（10.5），宽屏隐藏时值本身须自解释（如「56 份」）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C13-01` | 功能 | Given `Variant:"kv"`、8 行 When 布局 | 8 行依次渲染，值等宽对齐；`Dividers:true` 时行间有 1px 分隔线 |
| `TC-C13-02` | 功能 | Given `Variant:"summary"` 且某行 `Tone:"warn", Trailing:bar` When 布局 | 该行值为 warn 色，`Trailing` 绘制在值区；其余行值色默认 `text` |
| `TC-C13-03` | 边界 | Given `Value:""` When 渲染 | 显示「—」；行高不变 |
| `TC-C13-04` | 状态 | Given 5 行 When `SetRows(3 行)` | 高度缩为 3 行；旧行不再绘制 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 四种变体的排版/配色/字号与 §5 C13 与 §6.9 对齐（身份 8 行、摘要 6+1 行、chip 行等）。
[ ] 空值「—」、Mono 等宽、Tone 语义色、Trailing 附加项均按预期生效。
[ ] 总行数超出卡片高度时由父级滚动承接，组件自身不滚动。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C13 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `RowPadding` 的类型（单值或上下值）与默认值、`SetRows` 签名未冻结 | 按数值单值预留；实现前补录附录 A |
