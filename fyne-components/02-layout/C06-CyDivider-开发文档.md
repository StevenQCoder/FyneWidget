# C06 · CyDivider 分割线 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C06` |
| 组件名称 | `CyDivider`（分割线） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-divider` | 实现文件 | `ui/cy_divider.go` |
| 规格基线 | 规格书 v1.0 §5 C06 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C06-CyDivider-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C06 `CyDivider` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C06-CyDivider-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：一维分割线：横向用于配置卡分区、帮助正文标题下划线，竖向用于顶栏按钮分组。是纯装饰/结构元素，不拦截触摸、不可聚焦。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：低 · **DEMO 锚点**：`styles.css` `.kb-divider`（顶栏竖线）、`.cfg-divider`（配置横线）、`.help-h` 下划线

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_divider.go        # C06 实现：`CyDivider`、`NewCyDivider`、横/竖矩形绘制与 MinSize 计算
├── cy_divider_test.go   # C06 测试：TC-C06-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_divider.go` | 是 | `CyDivider`、`NewCyDivider`、横/竖矩形绘制与 MinSize 计算 |
| `ui/cy_divider_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`theme`、`image/color`；C01 令牌 | 业务包；其它组件（除 C01 令牌外无依赖） |

## 4. 接口设计

```go
func NewCyDivider(vertical bool, thickness float32) *CyDivider // Length=0 撑满；Color=nil 取 border
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C06-CyDivider-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 构造签名以附录 A 为准；`Direction`/`Length`/`Color` 三个参数与构造函数的对应关系见 §10。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

无。**事件**：无。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无状态；`Refresh` 按当前方向/粗细/长度/颜色重新计算 `MinSize` 并绘制。
- `MinSize`：竖线 = `thickness × length`（length=0 时为 `thickness × 0`，由父容器拉伸高度）；横线 = `0 × thickness`（由父容器拉伸宽度）。

**实现要点（规格 §5 原文，开发依据）**：

`canvas.NewRectangle(color)` + `SetMinSize`；构造签名保持附录 A `NewCyDivider(vertical bool, thickness float32)`，不扩展参数；`Length=0` 撑满交叉轴、`Color=nil` 取 `border`。

## 6. 样式规范

- 线体用 `canvas.Rectangle` 填充纯色，无圆角、无阴影。
- 默认厚度 1px，色 `border #e5e9f0`；顶栏竖线色 `barLine #26355a`；标题下划线 2px。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

横线宽填满父宽、高 `Thickness`；竖线宽 `Thickness`、高 `Length`；不参与弹性分配。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 装饰性元素：不参与焦点、不设 A11yLabel、不拦截触摸。
- 不作为唯一的分组语义载体：分组关系由标题文字或顶栏按钮的 `A11yLabel` 表达。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C06-01` | 功能 | Given `NewCyDivider(true, 1)` When 取 `MinSize()` | 宽 1、高按 0（由容器拉伸）；绘制为竖向矩形 |
| `TC-C06-02` | 功能 | Given `NewCyDivider(false, 2)` When 放入宽 300 的容器 | 绘制横向 2px 线，宽 300 |
| `TC-C06-03` | 边界 | Given `thickness=0` 或 `7` When 构造 | 厚度归一为 1 并记调试日志，不 panic |
| `TC-C06-04` | 触摸 | Given 分割线覆盖区域 When 点击其坐标 | 不触发任何回调（无 Tappable 实现） |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 横/竖两向绘制正确；厚度 1–2 与颜色来源符合 §5 参数表默认值。
[ ] `MinSize` 语义与「0=撑满交叉轴」一致，不额外占用空白。
[ ] 不拦截点击、不可聚焦；无事件。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C06 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `Length` / `Color` 的传入方式未冻结（附录 A 只有 `vertical`、`thickness`） | 默认 `Length=0` 撑满、`Color=nil→border`；如需显式传长/色，评审后扩展为 `CyDividerOptions` 并补录附录 A |
