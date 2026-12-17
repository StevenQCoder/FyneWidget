# C03 · CyKioskShell 单屏外壳 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C03` |
| 组件名称 | `CyKioskShell`（单屏外壳） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-container`（`el-header` + `el-main`）+ 全屏叠层容器 | 实现文件 | `ui/cy_kiosk_shell.go` |
| 规格基线 | 规格书 v1.0 §5 C03 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C03-CyKioskShell-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C03 `CyKioskShell` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C03-CyKioskShell-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：应用根容器：纵向排布「顶栏（固定 76px）→ 告警条（按需占位）→ 主内容区（剩余高度，内边距 12/14/14/14，紧凑 9/10/10/10）」，同时持有 C30 叠层宿主与全屏登录层（B01）。全屏固定窗口的唯一尺寸根。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：中（层次与滚动归属、登录层拦截、叠层排序） · **DEMO 锚点**：`index.html` 70–268 行（`.app`、`.kiosk-bar`、`#addrAlert`、`main#content`）；`styles.css` 29–119 行

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_kiosk_shell.go    # C03 实现：`CyKioskShell`、`CyKioskShellOptions`、`CyInsets`、三段布局与叠层装配
├── cy_kiosk_shell_test.go  # C03 测试：TC-C03-xx + 可选黄金截图
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_kiosk_shell.go` | 是 | `CyKioskShell`、`CyKioskShellOptions`、`CyInsets`、三段布局与叠层装配 |
| `ui/cy_kiosk_shell_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`fyne.io/fyne/v2/container`、`fyne.io/fyne/v2/layout`、`canvas`、`theme`；C07、C30（类型）、C01 令牌 | 业务包；B03–B06 页面包（由控制器注入，禁止反向引用）；具体展示组件 |

## 4. 接口设计

```go
func NewCyKioskShell(o CyKioskShellOptions) *CyKioskShell
func (s *CyKioskShell) SetContent(o fyne.CanvasObject)
func (s *CyKioskShell) SetAlert(o fyne.CanvasObject)
func (s *CyKioskShell) SetPageScroll(b bool)
func (s *CyKioskShell) SetShowLogin(b bool)
func (s *CyKioskShell) SetAlertVisible(visible bool)
func (s *CyKioskShell) Overlay() *CyOverlayHost
func (s *CyKioskShell) SetAlertVisible(visible bool) // 规格 §5 使用说明提到；签名待冻结
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C03-CyKioskShell-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- `SetAlertVisible(bool)` 见规格 §5 使用说明但未列入附录 A，签名待冻结【待确认】；其余方法以附录 A 为准。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`PageScroll=false` 时主区严禁出现页面级滚动条，仅卡片体内滚动；`PageScroll=true` 时主区内容高度自适应展开、整页滚动；`AlertVisible` 切换时主区高度重算。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 纵向三段：TopBar 固定 76 + AlertBar 可见时参与布局 + Main 权重 1；`ShowLogin` 为 true 时登录层在最上层且吞掉全部触摸。
- `PageScroll=true` 时 Main 内部包一层 `container.NewScroll` 并将内容最小高设为 100%；`false` 时 Main 不滚动、由子卡片各自滚动。
- `MinSize` 取各段最小值之和（不含隐藏的告警条与登录层）；窗口固定不可缩放，不提供自适应断点逻辑（断点由控制器判定）。

**实现要点（规格 §5 原文，开发依据）**：

自定义 `cyPaddedLayout{left,top,right,bottom}` 或 `layout.NewCustomPaddedLayout`（提供四边像素）设置主区内边距；`PageScroll` 切换时替换 `Scroll.Content`（`Scroll.Direction = container.ScrollVerticalOnly`）；滚动条宽度使用主题 `ScrollBar=9` 与自定义色。

## 6. 样式规范

- 页面背景 `bg #f4f6fa`；顶栏自带深色渐变，外壳不重复铺色。
- 内边距（§1.3）：12/14/14/14；Compact 9/10/10/10；告警条 `padding 8×14`。
- 不使用阴影分割层次：外壳与 Main 之间不加边框，仅靠背景色与卡片描边区分。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

根为全屏 `container.NewStack`；第一层为 `VBox{TopBar(高76固定), AlertBar(高=8+内容+8), Main(权重1，内边距 12/14/14，紧凑 9/10/10)}`；第二层 C30；第三层登录层。最小窗口 1366×768，禁止窗口小于该尺寸（`window.Resize` 最小值限制）。

## 7. 可访问性

- 只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。
- 状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。
- 根内容全屏、无窗口滚动；`ShowLogin=true` 时键盘焦点不得落到下层页面或顶栏（登录层全屏拦截触摸）。
- 阅读顺序固定为：顶栏 → 告警条 → 主内容 → 叠层弹层 → 登录层（仅显示时）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C03-01` | 功能 | Given 外壳已挂载 TopBar+AlertBar+Content，Window 高 1080 When 读取 `Content.MinSize()`/布局后位置 | TopBar 占顶部 76px，告警条紧随其后，Main 占剩余高度且左右内边距 14 |
| `TC-C03-02` | 状态 | Given 告警条可见 When `SetAlertVisible(false)` 再布局 | 告警条不占高度，Main 上移扩展；再次 `true` 恢复占位 |
| `TC-C03-03` | 状态 | Given `ShowLogin:true` When 点击屏幕坐标上的下层按钮位置 | 事件被登录层消耗，下层按钮 `OnTapped` 不触发 |
| `TC-C03-04` | 边界 | Given `PageScroll:false` When 子页面内容 `MinSize` 高度超过窗口 | 外壳不整体滚动；超出的部分由子卡片滚动区承接，无控件溢出裁剪 |
| `TC-C03-05` | 功能 | Given 控制器切到设备页 When `SetPageScroll(true)` 并滚动 | Main 整体纵向滚动，滚动条 9px；切回任务页置 false 后不可整页滚动 |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 顶栏高 76px 不随断点变化；告警条隐藏时高度为 0；Main 内边距与 §6.9 度量表一致（Wide 12/14/14/14，Compact 9/10/10/10）。
[ ] `PageScroll` 只在控制器传入 `true` 时生效，默认 `false`。
[ ] 登录层显示时对下层点击/拖动的拦截 100% 生效（自动化用例 10 次连点全部被吞）。
[ ] C30 叠层与登录层叠放后，任何弹层不越出窗口边界，且不改变 Main 布局高度。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C03 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `SetAlertVisible(bool)` 的冻结签名（附录 A 未列） | 按 `SetAlertVisible(visible bool)` 预留，实现前补录附录 A |
| 2 | 登录层的层级实现（外壳 Stack 内 z500 顺序，或 `ShowLogin` 时整体替换内容） | 默认采用 Stack 顶层层序 + 全屏 Tappable；若改替换式需评审 |
