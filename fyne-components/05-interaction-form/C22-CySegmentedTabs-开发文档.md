# C22 · CySegmentedTabs 分段标签页 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C22` |
| 组件名称 | `CySegmentedTabs`（分段标签页） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-tabs` / `el-segmented` | 实现文件 | `ui/cy_segmented_tabs.go` |
| 规格基线 | 规格书 v1.0 §5 C22 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C22-CySegmentedTabs-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C22 `CySegmentedTabs` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C22-CySegmentedTabs-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：分段标签页控件：灰底容器 + 内嵌主色胶囊的选中态，直接嵌入卡片头部右侧作为「接收日志 / 打印日志 / 操作日志」切换；只负责标签外观与切换回调，不承载内容区。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（容器 + 子胶囊自绘、切换状态与外同步） · **DEMO 锚点**：`styles.css` `.seg` / `.seg-btn` / `.seg-btn.active`；`app.js` `renderLogs` 卡头 Tab 模板

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_segmented_tabs.go  # C22 实现：`CySegmentedTabs`、`TabItem`、`cySegTab` 子项、容器绘制、`Tappable`、`SetValue`
├── cy_segmented_tabs_test.go  # C22 测试：TC-C22-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_segmented_tabs.go` | 是 | `CySegmentedTabs`、`TabItem`、`cySegTab` 子项、容器绘制、`Tappable`、`SetValue` |
| `ui/cy_segmented_tabs_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌 | 业务包；日志查询与渲染逻辑（由控制器处理）；`container.AppTabs`（规格 §5 实现要点明确不采用） |

## 4. 接口设计

```go
func NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs
func (t *CySegmentedTabs) SetValue(value string)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C22-CySegmentedTabs-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 未列出 `NewCySegmentedTabs` 与 `CySegmentedTabsOptions`：按命名规则应为 `NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs`【待确认】。`SetValue` 见 §5 使用说明，签名待冻结。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

容器底 `surface2`、1px `border`、圆角 9、内边距 4、项间距 6；未选（透明底、`text2`、13.5px 粗，紧凑 12.5）；选中（底 `primary`、白字，阴影省略）；按下瞬时。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态仅当前激活索引（由 `Value` 初始化）；每次点击更新索引并立即重绘容器内各项底色。
- 命中：每个标签胶囊为热区（高 ≥36，内边距 0×18，紧凑 0×12），实现 `fyne.Tappable`；点击非当前项 → `OnChanged(new)`；点击当前项 → 无变化、不回调。
- 按下瞬时：标签底色相对常态加深一档；无 hover 依赖、无滑动切换手势。
- `MinHeight` 超出 36–44 取边界值；`Items` 为空时渲染为空容器，不 panic。

**实现要点（规格 §5 原文，开发依据）**：

HBox 组合容器背景圆角矩形 + 子项自定义 `cySegTab`；未采用 `container.NewAppTabs`：该组件自带完整 Tab 栏与内容区、选中样式遵循主题按钮而非 DEMO 的「胶囊嵌入卡头」布局，且 DEMO 内容区结构随 Tab 完全不同（查询区/操作日志），由控制器切换更贴近 1:1。

## 6. 样式规范

- 容器：底 `surface2`、1px `border` 描边、圆角 9、内边距 4、项间距 6。
- 未选标签：透明底、`text2` 字、13.5px 粗（紧凑 12.5px）；选中标签：底 `primary`、白字；标签圆角 7、水平内边距 18（紧凑 12）、高 `MinHeight`。
- 阴影省略（与规格 §5 状态变化一致）；选中态同时由底色与文字反色双编码。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

水平排列；项内边距 0×18（紧凑 0×12）；圆角 7；高度 `MinHeight`；不换行；位于卡片头右侧。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 标签文字即语义；选中项以「主色底 + 白字」双编码，不单靠颜色。
- 标签高 36–40、宽 ≥ 文字 + 36：虽低于 44，位于卡片头工具区且一项宽度远超 44 宽，纵向热区按容器高（内边距 4）略扩大命中范围（实现时按容器整体高度响应）。
- 文字对比度：未选 `text2` on `surface2`、选中白字 on `primary` 均 ≥4.5:1。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C22-01` | 功能 | Given 3 项 `Value:"receive", MinHeight:40` When 布局 | 容器底 `surface2` 圆角 9 内边距 4；「接收日志」为主色底白字，其余透明底 `text2` |
| `TC-C22-02` | 交互 | Given 当前 `receive` When 点击「打印日志」 | `OnChanged("print")` 调用一次；激活胶囊移至「打印日志」 |
| `TC-C22-03` | 交互 | Given 当前 `print` When 再次点击「打印日志」 | 不触发 `OnChanged` |
| `TC-C22-04` | 状态 | Given 当前 `receive` When `SetValue("operation")` | 激活态移至「操作日志」，不触发 `OnChanged` |
| `TC-C22-05` | 边界 | Given `Value:"unknown"` When 构造 | 按首项渲染，不 panic |
| `TC-C22-06` | 边界 | Given `MinHeight:30` / `60` When 构造 | 分别钳制为 36 / 44 |
| `TC-C22-07` | 布局 | Given 3 项中文标签 When 放入 1366 宽卡片头右侧 | 三标签单行完整显示，不换行、不被截断 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 容器与标签的配色、圆角、内边距、字号、最小高与 §5 C22 一致；未使用 `AppTabs`。
[ ] 仅点击非当前项触发一次 `OnChanged`；`SetValue` 可外部同步。
[ ] 3 个标签在 1920 与 1366 两档均常驻卡片头右侧、不换行。
[ ] 不承担内容渲染，不依赖业务包；构造与 `SetValue` 已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C22 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 构造函数 `NewCySegmentedTabs` 与 `CySegmentedTabsOptions` 未列入附录 A | 按命名规则预留 `NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs`；开发前补录附录 A |
| 2 | `SetValue` 仅在 §5 使用说明出现，签名未冻结 | 按 `SetValue(value string)` 预留；开发前在附录 A 冻结 |
