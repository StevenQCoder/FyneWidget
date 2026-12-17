# C27 · CySwitch 开关 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C27` |
| 组件名称 | `CySwitch`（开关） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-switch`（`v-model` / `active-text` / `inactive-text` / `active-color` / `inactive-color`） | 实现文件 | `ui/cy_switch.go` |
| 规格基线 | 规格书 v1.0 §5 C27 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C27-CySwitch-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C27 `CySwitch` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C27-CySwitch-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：开关：Fyne 核心无 Switch，按 DEMO 自绘轨道 + 圆形滑块；用于任务数据获取接口表单的「自动同步」（标签文「启用后按间隔拉取」），整行（轨道 + 文字）可点，切换支持 180ms 滑块位移动画。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（自绘轨道 + 滑块 + Tappable + 180ms 动画） · **DEMO 锚点**：`styles.css` `.switch` / `.switch-track` / `.switch-thumb`；`app.js` `renderSettingsForm` 中 `autoSync` 开关行

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_switch.go         # C27 实现：`CySwitch`、`CySwitchOptions`、`cySwitch` 自绘（轨道/滑块/Tappable）、动画控制、`CyField` 实现
├── cy_switch_test.go    # C27 测试：TC-C27-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_switch.go` | 是 | `CySwitch`、`CySwitchOptions`、`cySwitch` 自绘（轨道/滑块/Tappable）、动画控制、`CyField` 实现 |
| `ui/cy_switch_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`theme`、`animation`、`image/color`、`time`；C01 令牌 | 业务包；C29（表单容器只依赖 `CyField`）；配置持久化与定时器（由控制器处理） |

## 4. 接口设计

```go
func NewCySwitch(o CySwitchOptions) *CySwitch // 自绘 + fyne.NewAnimation(180ms)
func (s *CySwitch) SetChecked(checked bool)
func (s *CySwitch) FieldKey() string
func (s *CySwitch) CanvasObject() fyne.CanvasObject
func (s *CySwitch) Validate() error
func (s *CySwitch) SetError(msg string)
func (s *CySwitch) ClearError()
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C27-CySwitch-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCySwitch(o CySwitchOptions) *CySwitch`；节选未展开 `CySwitchOptions` 字段，字段按 §5 参数表（`Key/Checked/Label/TrackWidth/TrackHeight/Animate/Disabled/OnChanged`）。`SetChecked` 与 `CyField` 方法见 §5 文字，签名未列入附录 A。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

关（轨道 `#cbd5e1`，滑块居左 3px）；开（轨道 `primary`，滑块右移 `TrackWidth−TrackHeight`）；按下区域为整行（含文字，最小高 46，整行可点）便于触摸；禁用不响应。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：`Checked`（目标值）+ 动画期间的滑块位置（插值）；`Disabled` 独立。
- 命中：整行（轨道 + 间距 10 + 说明文）为热区，最小高 46，实现 `fyne.Tappable`；`Disabled=true` 时 `Tapped` 直接返回。
- 点击链路：`Checked = !Checked` → 若 `Animate` 则启动 180ms 动画（关闭：滑块自右移至 3px；开启：自左移至 `TrackWidth−TrackHeight`），否则直接设置终点位置 → 重绘 → 立即回调 `OnChanged(Checked)`（回调在状态切换后同步执行，动画只影响视觉）。
- `SetChecked(b)`：无动画直接落到目标位置并刷新；与当前 `Checked` 相同则不重绘、不回调。
- `TrackWidth` 钳制 40–60、`TrackHeight` 钳制 22–32；若 `TrackHeight > TrackWidth` 不合法时以 `TrackWidth` 为上限收敛，保证滑块直径为正。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cySwitch`：Renderer 画圆角轨道矩形（CornerRadius=高/2）+ `canvas.Circle` 滑块；实现 `Tappable` 整行切换；动画用 `fyne.NewAnimation(180ms, fn)` 逐帧设置滑块 X 并刷新（主线程启动）。

## 6. 样式规范

- 轨道：圆角 = `TrackHeight/2`；关 `#cbd5e1`，开 `primary`（`#2563eb`）。
- 滑块：`canvas.Circle`，直径 `TrackHeight−6`（默认 20），白色，关时距左 3px，开时距右 3px；阴影省略。
- 整体最小高 46，轨道左置、说明文右侧间距 10，文字 13px `text2`；宽度随内容，不撑满父容器时左对齐。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

整体最小高 46；轨道左置、文字右侧间距 10；宽度随内容（不撑满父宽时左对齐；在表单网格中自然占一列）。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 状态不能只靠轨道颜色：开/关时滑块位置左右变化，同时 `Label` 说明文字描述开启后的行为（「启用后按间隔拉取」）。
- 整行热区高 ≥46、宽 = 轨道 + 10 + 文字宽，满足 ≥44 触摸目标。
- 读屏语义：可将状态与 `Label` 组合为「自动同步：开/关」；若需显式读屏标签，由调用方在 `Label` 中给出完整描述。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C27-01` | 功能 | Given `Checked:false, TrackWidth:46, TrackHeight:26` When 布局 | 轨道 `#cbd5e1`、滑块直径 20 距左 3px；整体最小高 46 |
| `TC-C27-02` | 功能 | Given `Checked:true` When 布局 | 轨道 `primary`、滑块居右（距右 3px） |
| `TC-C27-03` | 交互 | Given `Checked:false, Animate:false` When 点击整行（含文字） | `Checked` 变 true，立即切换视觉，`OnChanged(true)` 调用一次 |
| `TC-C27-04` | 状态 | Given `Checked:false, Animate:true` When 点击整行 | 回调立即触发一次；滑块在约 180ms 内移动到右端；期间再次点击以新目标重新启动动画且不叠加 |
| `TC-C27-05` | 状态 | Given `Checked:true` When `SetChecked(false)` | 静默变为关闭态，不触发 `OnChanged` |
| `TC-C27-06` | 状态 | Given `Disabled:true` When 点击整行 | 状态不变、不触发 `OnChanged` |
| `TC-C27-07` | 边界 | Given `TrackWidth:20, TrackHeight:50` When 构造 | 钳制为 40 / 32（并保证滑块直径为正），不 panic |
| `TC-C27-08` | 功能 | Given 作为 `CyField` 放入 C29 When 调用 `FieldKey()/Validate()` | `FieldKey()` 返回 `Key`（默认 `"autoSync"`）；`Validate()` 返回 nil |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 开/关配色（`#cbd5e1` / `primary`）、滑块几何（直径 = 高−6、两端 3px）、整体最小高 46 与 §5 C27 一致。
[ ] 整行可点、`SetChecked` 静默、`Disabled` 不响应；`OnChanged` 仅在用户切换时触发一次。
[ ] `Animate=true` 为 180ms 主线程动画，可关闭且不影响验收；连续点击不产生叠加动画。
[ ] `CyField` 方法齐备（签名待确认）；不依赖业务包。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C27 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | 附录 A 仅列 `NewCySwitch(o CySwitchOptions) *CySwitch`，未展开 `CySwitchOptions` 字段 | 字段按 §5 参数表逐字：`Key/Checked/Label/TrackWidth/TrackHeight/Animate/Disabled/OnChanged`；开发前补录附录 A |
| 2 | `SetChecked` 仅在 §5 使用说明出现，签名未冻结 | 按 `SetChecked(checked bool)` 预留；开发前冻结到附录 A |
| 3 | `CyField` 方法（`FieldKey/CanvasObject/Validate/SetError/ClearError`）与 `CyValueField` 扩展未列入附录 A | 按 `CyField` 接口实现；`SetValue/Value` 是否保留待确认，控制器可直接读取 `Checked` |
