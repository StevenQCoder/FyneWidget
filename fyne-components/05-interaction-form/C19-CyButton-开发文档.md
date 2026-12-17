# C19 · CyButton 文字按钮 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C19` |
| 组件名称 | `CyButton`（文字按钮） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-button`（`type` / `size` / `plain` / `disabled` / `icon`） | 实现文件 | `ui/cy_button.go` |
| 规格基线 | 规格书 v1.0 §5 C19 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C19-CyButton-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C19 `CyButton` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C19-CyButton-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：全站唯一的文字按钮：以 `Kind` 承载主操作 / 次级 / 危险 / 行内轻量等业务语义，以 `Size` 覆盖 5 档高度；用于表单动作栏、弹层底部动作区、表格行内「优先 / 拦截」、详情「重新打印」、登录「直接进入」等全部带文字操作。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（7 种语义色 × 5 档尺寸的圆角描边绘制与 Tappable） · **DEMO 锚点**：`styles.css` `.btn` / `.btn-primary` / `.btn-ghost` / `.btn-danger` / `.btn-danger-ghost` / `.btn-block` / `.btn-top` / `.btn-reprint` / `.btn-xs` / `.btn-lg`；`app.js` 各 `btn` 模板

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_button.go         # C19 实现：`CyButton`、`CyButtonOptions`、语义色/尺寸表、双层圆角矩形绘制、`Tappable`、`SetText/SetDisabled`
├── cy_button_test.go    # C19 测试：TC-C19-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_button.go` | 是 | `CyButton`、`CyButtonOptions`、语义色/尺寸表、双层圆角矩形绘制、`Tappable`、`SetText/SetDisabled` |
| `ui/cy_button_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`theme`、`image/color`、`math`；C01 令牌、C02 图标 | 业务包；页面/控制器（点击后做什么由 `OnTapped` 回调交给控制器）；C16/C31/C32/C34 等父容器（由父组合本组件） |

## 4. 接口设计

```go
func NewCyButton(o CyButtonOptions) *CyButton
func (b *CyButton) SetText(s string)
func (b *CyButton) SetDisabled(b2 bool)
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C19-CyButton-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyButton(o CyButtonOptions) *CyButton`；`CyButtonOptions` 字段按 §5 参数表（附录 A 未展开结构体）。`SetText/SetDisabled` 见 §5 状态变化但未列入附录 A，签名待冻结【待确认】。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

常态 / 按下瞬时 / 禁用；禁用时 `Tapped` 忽略。`SetText/SetDisabled` 重绘。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无持久内部状态：渲染完全由 `Options`（`Kind/Size/Radius/Disabled/Icon/Text`）决定；仅按下瞬时按 §5 配色表切换底色/描边。
- 命中：整个 `Size×Size`（宽由父布局分配、高=`Size` 高度）为热区，实现 `fyne.Tappable`；`Disabled=true` 时 `Tapped` 直接返回。
- `SetText` 更新文本后重算 `MinSize`（宽 = 左右内边距 + 图标 + 间距 + 文本宽，高 = `Size` 高度）并 `Refresh()`；`SetDisabled(true)` 同时忽略进行中的点击。
- `Size` 取值不在 5 档内时回退 `md`；`Radius` 超出 4–14 时取边界值（0 仍表示按 `Size` 默认）。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyButton`（`widget.BaseWidget` + Renderer）：圆角矩形背景（`canvas.Rectangle{CornerRadius, FillColor}`，部分 Kind 需 1px 描边，使用两个叠放圆角矩形：外圈描边色尺寸为控件尺寸、内圈填充尺寸内缩 1px，避免依赖 Rectangle 同时填充+描边的像素对齐问题）；图标 C02 与 `canvas.Text` 居中布局；实现 `fyne.Tappable`；`MinSize` = 左右内边距 +（图标+间距）+ 文本宽，高=`Size` 高度。

## 6. 样式规范

- 常态 / 按下底色、描边、文字色严格按规格 §5 C19「Kind 配色与状态」表逐值取值，集中声明为包内私有常量。
- 1px 描边采用两层叠放圆角矩形绘制（外圈描边色 = 控件尺寸，内圈填充色内缩 1px），避免 `canvas.Rectangle` 同时填充与描边的像素对齐偏差。
- 文字粗体单行居中；图标与文字间距 7（`xs` 为 4）；水平内边距 14（`xs` 12、`sm` 9、`lg` 16）。
- 圆角默认按 `Size`：`xs/sm` 7、`md/touch` 8、`lg` 10；`Radius>0` 时覆盖。禁用态整体透明度 0.42。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

宽度由父布局分配（等分/通栏由父容器决定，文字图标整体居中）；最小高按 `Size`；水平内边距 14（xs 12、sm 9、lg 16）；不换行；图标与文字间距 7（xs 4）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 含可见文字时读屏直接读 `Text`；`A11yLabel` 仅在需要补充动作结果（例如「确认有效并重新打印」）时提供。
- `touch`（44）满足普通可点目标 ≥44px；`lg`（54）满足关键确认 ≥52px。`xs`（40）仅用于表格行内且行高 ≥42 的已确认场景。
- 危险 / 成功 / 主色按钮上的文字与底色对比度均按 §5 配色表取色，满足 ≥4.5:1。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C19-01` | 功能 | Given `Kind:"primary", Size:"md", Text:"保存设置"` When 构造并布局 | 底色 `#2563eb`、无描边、白字粗体；高 42、圆角 8、水平内边距 14 |
| `TC-C19-02` | 功能 | Given 7 种 `Kind` When 逐个构造 | 常态与按下态配色逐值等于 §5「Kind 配色与状态」表；`ghost`/`dangerGhost`/`block`/`top`/`reprint` 显示 1px 描边 |
| `TC-C19-03` | 交互 | Given 按钮 `Disabled:false` When 在热区内点击一次 | `OnTapped` 被调用且仅一次；按下期间显示对应按下色 |
| `TC-C19-04` | 状态 | Given `Disabled:true` When 点击按钮 | `OnTapped` 不被调用；整体透明度 0.42 |
| `TC-C19-05` | 状态 | Given `Text:"保存设置"` When `SetText("保存中…")` 与 `SetDisabled(true)` | 文本更新且 `MinSize` 宽度随新文案重算；禁用后点击无效 |
| `TC-C19-06` | 边界 | Given `Size:"xxl"`、`Radius:99` When 构造 | `Size` 回退 `md`；`Radius` 钳制为 14，不 panic |
| `TC-C19-07` | 布局 | Given 父容器为两等分（C04 `Columns{1,1}`）When 放入两个 `Size:"lg"` 按钮 | 两按钮等宽、高 54、间距由父布局给定；文字与图标整体居中且不换行 |
| `TC-C19-08` | 边界 | Given 文案为 20 个汉字 When 布局 | 文字单行不截断、不换行；`MinSize` 宽度随文案增大并由父布局分配 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 7 种 `Kind` × 5 档 `Size` 的常态 / 按下 / 禁用表现与 §5 C19 表一致（配色、圆角、内边距、字号逐值核对）。
[ ] 点击仅在热区内触发一次 `OnTapped`；`Disabled` 时不触发；`SetText/SetDisabled` 可重绘。
[ ] 弹层底部 `lg` 双按钮高 54、等分；行内 `xs` 按钮不撑高表格行。
[ ] 不引入任何业务依赖；图标仅来自 C02。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C19 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `SetText` / `SetDisabled` 签名未列入附录 A | 按 §5 状态变化以 `SetText(s string)` / `SetDisabled(b bool)` 预留；开发前补录附录 A 冻结 |
| 2 | `CyButtonOptions` 结构体未在附录 A 展开 | 字段名与类型按 §5 参数表逐行同名（`Text/Icon/Kind/Size/Radius/Disabled/A11yLabel/OnTapped`） |
