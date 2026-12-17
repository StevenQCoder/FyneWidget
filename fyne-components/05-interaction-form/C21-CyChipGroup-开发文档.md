# C21 · CyChipGroup 单选筛选胶囊组 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C21` |
| 组件名称 | `CyChipGroup`（单选筛选胶囊组） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-radio-group` + `el-radio-button`（等价 `el-check-tag`） | 实现文件 | `ui/cy_chip_group.go` |
| 规格基线 | 规格书 v1.0 §5 C21 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C21-CyChipGroup-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C21 `CyChipGroup` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C21-CyChipGroup-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：单选筛选胶囊组：2–8 个互斥选项常驻一行，选中项以主色浅底 + 主色文字标识；用于历史记录筛选（全部 / 已打印 / 已拦截）、日志快捷时间范围（今天 / 近 3 天 / 近 7 天 / 全部时间）与操作日志类型筛选。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（胶囊/描边两套变体 + 单选状态与命中） · **DEMO 锚点**：`styles.css` `.chip` / `.chip.active` / `.op-chip`；`app.js` `renderHistory` 筛选组、`renderLogs` 范围 chips、`renderOpLogs` 类型按钮组

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_chip_group.go     # C21 实现：`CyChipGroup`、`ChipOption`、`cyChip` 子项绘制、单选状态、`Tappable`、`Variant` 两套样式
├── cy_chip_group_test.go  # C21 测试：TC-C21-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_chip_group.go` | 是 | `CyChipGroup`、`ChipOption`、`cyChip` 子项绘制、单选状态、`Tappable`、`Variant` 两套样式 |
| `ui/cy_chip_group_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌 | 业务包；筛选与查询计算（由控制器处理）；C05（父为卡片工具区，由父组合） |

## 4. 接口设计

```go
func NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup // 无 setter；切换由控制器重建
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C21-CyChipGroup-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 未列出 `NewCyChipGroup` 与 `CyChipGroupOptions`：按附录 A 统一命名规则应为 `NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup`【待确认】。规格 §5 实现要点列出补充参数 `Variant/Wrap`（未进入参数表）；`SetValue` 未在 §5 具名。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

未选（底 `surface2`、1px `border`、字 `text2`）；选中（底 `primarySoft`、边 `#c3d7fd`、字 `primary`）；按下瞬时；不可多选、不可全不选（点已选项不触发回调）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态仅当前选中索引（由 `Value` 初始化）：单选互斥，任何时刻恰有一项处于选中态。
- 命中：每个胶囊整体为热区（高 = 36/44 或 `Height`，宽按文字 + 内边距），实现 `fyne.Tappable`；点击未选项 → 更新选中索引并调用 `OnChanged(new)`；点击已选项 → 无变化、不回调。
- 按下瞬时：底色相对常态加深/变浅一档，抬起后回到选中或未选态；无 hover 依赖。
- `Size/Height` 越界：`Size` 非 `sm/md` 回退 `sm`；`Height` 非 0 时钳制到 30–46。`Gap` 钳制到 4–8。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyChip`（圆角底 + 居中文本 + Tappable）；`CyChipGroup` 为 HBox 组合；操作日志类型按钮采用 `Variant:"outline"`（白底 `borderStrong` 描边、圆角 7、选中 `primarySoft`+`#c3d7fd`、字号 12.5、高 36/紧凑 34），`Wrap:true` 时由调用方按 8 项拆为 4+4 两行 HBox 布局；无 setter，切换由控制器重建实例。

## 6. 样式规范

- 未选（chip）：底 `surface2`、1px `border` 描边、字 `text2`；选中：底 `primarySoft`、边 `#c3d7fd`、字 `primary`；圆角 7。
- outline 变体：底白、1px `borderStrong`、圆角 7、字号 12.5、高 36/紧凑 34；选中态与 chip 相同（`primarySoft` + `#c3d7fd` + `primary`）。
- 尺寸：`sm` 高 36（紧凑 34）、字号 12.5、水平内边距 11；`md` 高 44（紧凑 42）、字号 13、水平内边距 13；文字单行居中。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

水平单行，不换行（DEMO 各分组最多 8 项，在 1366 宽下可容纳；操作日志类型 8 项位于独立工具栏整行并可换行——操作日志类型使用 `Variant:"outline"` 的按钮组样式与自动换行容器，见下）；圆角 7。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 选中态同时以「浅蓝底 + 主色文字」双编码表达，不单靠颜色；文字本身即选项语义。
- `sm` 高 36 小于 44：历史筛选控件位于卡片工具区，其所在整行可点区域需 ≥44 或在 Compact 下不低于 32 的既定例外（规格 §6.9）；不得再缩小 `Gap` 至 <4。
- 组内各项文字对比度满足 ≥4.5:1（`text2` / `primary` on `surface2` / `primarySoft`）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C21-01` | 功能 | Given 3 项（all/printed/blocked）`Value:"all"` When 布局 | 「全部」呈选中态（`primarySoft` 底、`primary` 字），其余未选（`surface2` 底、`text2` 字）；三项单行排列、间距 6 |
| `TC-C21-02` | 交互 | Given 选中 `all` When 点击 `printed` | `OnChanged("printed")` 调用一次；选中态移至 `printed` |
| `TC-C21-03` | 交互 | Given 选中 `printed` When 再次点击 `printed` | 不触发 `OnChanged`，选中态不变 |
| `TC-C21-04` | 状态 | Given 选中 `all` When `SetValue("blocked")` | 选中态移至 `blocked`，不触发 `OnChanged` |
| `TC-C21-05` | 边界 | Given `Size:"md", Height:32` When 布局 | 高度按 `Height` 覆盖为 32；`Height:60` 时钳制为 46 |
| `TC-C21-06` | 功能 | Given `Variant:"outline"` 8 项 When 在父容器按 4+4 两行布局 | 各项为白底描边圆角 7、选中项 `primarySoft`；两行均不超出 1366 宽 |
| `TC-C21-07` | 边界 | Given `Value:"unknown"` When 构造 | 无选中项渲染，不 panic；随后 `SetValue("all")` 恢复正常 |
| `TC-C21-08` | 布局 | Given 4 项 `Size:"sm", Gap:4` When 布局 | 总宽 = 4 项宽 + 3×4，单行不换行 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 未选 / 选中 / 按下三态的配色、圆角、字号、内边距与 §5 C21 一致；`outline` 变体表现符合 §5 实现要点。
[ ] 单选互斥、点击已选项不回调、仅值变化时触发一次 `OnChanged`。
[ ] 历史筛选 3 项、日志范围 4 项、操作日志类型 8 项均可按典型用法复现。
[ ] 不依赖业务包；`Variant/Wrap` 与 `SetValue` 已标注待确认。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C21 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 构造函数 `NewCyChipGroup` 与 `Options` 类型 `CyChipGroupOptions` 未列入附录 A | 按统一命名规则预留 `NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup`；开发前补录附录 A |
| 2 | 补充参数 `Variant`、`Wrap` 仅见于 §5 实现要点，未进入参数表 | 实现按 `Variant:"chip"`、`Wrap:false` 默认值预留；同步回填 §5 参数表 |
| 3 | 无 setter：`SetValue` 未在规格 §5 具名 | 默认由控制器重建；如需原地切换，先在附录 A 冻结 `SetValue(value string)` |
