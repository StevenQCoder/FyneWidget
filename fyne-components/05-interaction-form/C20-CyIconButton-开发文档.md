# C20 · CyIconButton 图标按钮（含角标、选中态） — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C20` |
| 组件名称 | `CyIconButton`（图标按钮） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-button`（`circle` / `icon`）+ `el-badge`（`value` / `hidden`） | 实现文件 | `ui/cy_icon_button.go` |
| 规格基线 | 规格书 v1.0 §5 C20 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C20-CyIconButton-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C20 `CyIconButton` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C20-CyIconButton-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：方形图标按钮：承载顶栏 7 个功能图标（启停、刷新、打印任务 + 角标、设备、日志、设置、帮助）、历史行 44×44 重打按钮与设置页 44×44 退出登录按钮；支持当前页选中态（`Selected`）与右上角数字角标（`Badge`）。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（选中渐变、8 种语义色、越界角标绘制） · **DEMO 锚点**：`styles.css` `.icon-btn` / `.icon-btn.selected` / `.nav-badge` / `.user-logout`；`app.js` `renderFoot` / `renderHistory` 中图标按钮模板

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_icon_button.go    # C20 实现：`CyIconButton`、`CyIconButtonOptions`、`Kind` 配色表、渐变选中态、角标绘制、`Tappable`
├── cy_icon_button_test.go  # C20 测试：TC-C20-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_icon_button.go` | 是 | `CyIconButton`、`CyIconButtonOptions`、`Kind` 配色表、渐变选中态、角标绘制、`Tappable` |
| `ui/cy_icon_button_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`theme`、`image/color`、`math`；C01 令牌、C02 图标 | 业务包；C07/C16/C05 等父容器（由父组合）；任何业务状态字典（`AutoRun`、`ActiveView` 由控制器换算为 `Kind/Icon/Selected` 后传入） |

## 4. 接口设计

```go
func NewCyIconButton(o CyIconButtonOptions) *CyIconButton // 无 setter，重建实例或 Refresh()
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C20-CyIconButton-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyIconButton(o CyIconButtonOptions) *CyIconButton`；`CyIconButtonOptions` 字段按 §5 参数表（附录 A 未展开结构体）。`Kind` 最终枚举为 `plain/blue/red/green/task/help/reprint/logout`（`logout` 为 §5 使用说明补充）。`SetBadge/SetSelected` 等原地更新方法未在 §5 具名、亦未列入附录 A。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

常态 / 按下（底色加深一档，如 plain→`#223454`）/ 选中 / 禁用；`Badge` 改变仅重绘角标。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 无持久内部状态：常态 / 选中 / 按下 / 禁用四态由 `Kind/Selected/Disabled` 决定；按下态在 `Kind` 常态底色上加深一档（如 `plain` 底变 `#223454`）。
- 命中：正方形 `Size×Size` 全部可点，实现 `fyne.Tappable`；`Disabled=true` 时 `Tapped` 直接返回。
- `Badge` 变化仅重绘角标（不清空按钮其他部分的缓存像素）；角标半径为 `max(10, 文本宽/2+5)`，2px `bar` 色外描边。
- `Size` 超出 36–56 取边界值；`IconSize` 为 0 时按 `Size×0.43` 计算，非 0 时钳制到 13–32。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyIconButton`：Renderer 画圆角底、描边（选中用 `canvas.LinearGradient`）、C02 图标、可选角标组（`canvas.Circle`（半径 `max(10, textW/2+5)`）+ `canvas.Text` 11 bold 居中 + 外圈 2px `bar` 描边圆）；实现 `Tappable`；`MinSize = Size×Size`（角标溢出由父容器可见性保证）。

## 6. 样式规范

- 8 种 `Kind` 的「底 / 1px 边 / 图标」颜色逐值按规格 §5 C20 取值并集中声明为常量；`Selected=true` 使用 `canvas.LinearGradient` 自 `#1e40af` 至 `#2b55c9`，描边 `#3b6ae0`，图标白色。
- 圆角：`Size=48` 为 10，`Size=44` 为 9；`reprint` 常态为白底、`#c9d8f7` 描边、`#2563eb` 图标、圆角 8。
- 角标：圆形底 `#d97706`，数字白色 11px 粗体居中，最小宽/高 20，圆角 99，外侧 2px `bar` 色描边，圆心相对按钮右上角偏移约（−5, +5）。
- 按下态在常态底色上加深一档；禁用态整体透明度 0.42。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

正方形 `Size×Size`；圆角 10（48）/9（44）；图标居中；**角标绘制在控件边界外 5px**：父容器不得是 `Scroll`/`Clip`（否则裁切），顶栏各按钮间距 ≥6 可完整显示；历史行与退出按钮无角标、位于表格单元格/卡片内不溢出。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 顶栏、历史行、退出按钮均无可见文字：必须设置 `A11yLabel`，内容为动作及其结果（如「暂停无人值守自动运行」「重新打印」「退出登录」）。
- `Size=44/48` 均满足触摸目标 ≥44×44 px；按钮间距按父容器 ≥6（同时满足角标不重叠与热区不重叠）。
- 状态（选中、运行中、禁用）不能只靠颜色：选中态由 `A11yLabel` 语义或所在页面当前位置辅助判读；角标数量写入 `A11yLabel` 文案。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C20-01` | 功能 | Given `Icon:"tasks", Kind:"task", Size:48, Badge:3` When 构造并布局 | 底色/描边/图标色等于 §5 `task` 配色；角标为琥珀底白字「3」，位于右上角外侧约 5px |
| `TC-C20-02` | 功能 | Given `Badge:-1` When 构造 | 不绘制角标；按钮区域外无溢出像素 |
| `TC-C20-03` | 边界 | Given `Badge:0` When 构造 | 显示数字「0」的角标（与 `-1` 区分） |
| `TC-C20-04` | 状态 | Given `Selected:false, Kind:"task"` When 切换为 `Selected:true` | 底色变为 `#1e40af→#2b55c9` 渐变、描边 `#3b6ae0`、图标白色，覆盖原 `Kind` 配色 |
| `TC-C20-05` | 交互 | Given `Disabled:false` When 点击按钮 | `OnTapped` 调用一次；按下期间底色加深一档 |
| `TC-C20-06` | 状态 | Given `Disabled:true` When 点击 | `OnTapped` 不调用；整体透明度 0.42 |
| `TC-C20-07` | 布局 | Given 7 个顶栏按钮间距 6 When 其中「打印任务」有两位角标 | 角标完整绘制在按钮边界外，不被相邻按钮遮挡；父容器为普通容器而非 `Scroll` |
| `TC-C20-08` | 布局 | Given `Size:48, IconSize:0` When 布局 | 图标边长约 21px 居中；`IconSize:40` 时钳制为 32 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 8 种 `Kind` 配色、`Selected` 渐变选中态、`logout` 语义色与 §5 C20 逐值一致。
[ ] `Badge=-1` 不显示、`Badge=0` 显示 0、`Badge≥0` 显示对应数字；角标在按钮边界外可见且不被裁剪。
[ ] `Size` 44/48 满足触摸目标；顶栏所有图标按钮均设置了 `A11yLabel`。
[ ] 历史行重打按钮 44×44 位于单元格内不溢出；点击只触发一次回调。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C20 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `Kind:"logout"` 为 §5 使用说明中的最终枚举补充，未进入参数表「可选值」列 | 实现按最终 8 值枚举；同步在规格 §5 参数表 `Kind` 行补录 `logout` |
| 2 | `SetBadge/SetSelected/SetKind` 等原地更新方法未具名 | 队列数/选中态变化默认由控制器重建按钮或重建所在工具区；如需原地更新，先在附录 A 冻结方法签名 |
| 3 | `CyIconButtonOptions` 结构体未在附录 A 展开 | 字段名与类型按 §5 参数表逐行同名（`Icon/Kind/Size/IconSize/Selected/Badge/Disabled/A11yLabel/OnTapped`） |
| 4 | 动态字段的 setter 未冻结 | 默认由 Controller 重建实例或 `Refresh()` 刷新；如需 `SetValue/SetChecked` 等，先更新附录 A |
