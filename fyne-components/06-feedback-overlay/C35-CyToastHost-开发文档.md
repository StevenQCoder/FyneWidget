# C35 · CyToastHost Toast 提示宿主 — 开发文档

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 开发文档（Development） | 组件编号 | `C35` |
| 组件名称 | `CyToastHost`（Toast 提示宿主） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `ElNotification`（`title` / `message` / `type` / `duration` / `position: top-right` / `showClose`）+ 操作按钮插槽（业务扩展） | 实现文件 | `ui/cy_toast_host.go` |
| 规格基线 | 规格书 v1.0 §5 C35 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [使用说明](./C35-CyToastHost-使用说明.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 本文是 C35 `CyToastHost` 的开发契约：接口、状态、样式、可访问性、测试与验收。参数默认值/取值以[使用说明 §5.1](./C35-CyToastHost-使用说明.md)（同源规格 §5）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。

## 1. 职责与边界

**职责**：Toast 提示宿主：右上角自上而下堆叠卡片式通知（左侧 4px 状态色条 + 图标 + 标题 + 富文本描述 + 可选操作按钮 + 关闭），承载全应用操作反馈（成功 / 错误 / 警告 / 信息）与「撤销拦截」等可操作提示；对应 DEMO `toast(type,title,desc,action)`。

**不负责**：

- 不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。
- 不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。

**优先级**：P0 · **复杂度来源**：高（宿主锚定布局 + 多卡片增删 + 定时器主线程回投 + 富文本） · **DEMO 锚点**：`styles.css` `.toast` / `.toast-stack` / `.toast-title` / `.toast-desc` / `.toast-action` / `.toast-close` / `.toast-success|error|warn|info`；`app.js` `toast()` 与各业务调用点

## 2. 目录结构

```text
<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】
├── cy_toast_host.go     # C35 实现：`CyToastHost`、`CyToastHostOptions`、`Toast`、`ToastAction`、`cyToast` 卡片绘制（色条/图标/富文本/操作/关闭）、`cyTopRightLayout`、定时器与 `RunOnMain` 增删
├── cy_toast_host_test.go  # C35 测试：TC-C35-xx + 可选黄金截图
├── cy_toast_render.go   # 可选拆分：`Toast.Desc` 富文本 `{b}/{code}/{br}` 解析与绘制
├── ui/cy_toast_host_renderer.go  # 可选拆分：渲染器与 Toast 卡片/关闭按钮绘制（主文件过长拆分）
└── …（同包其余组件文件见 00-文档规范与模板 §2）
```

| 文件 | 必需 | 内容 |
|---|---|---|
| `ui/cy_toast_host.go` | 是 | `CyToastHost`、`CyToastHostOptions`、`Toast`、`ToastAction`、`cyToast` 卡片绘制（色条/图标/富文本/操作/关闭）、`cyTopRightLayout`、定时器与 `RunOnMain` 增删 |
| `ui/cy_toast_host_test.go` | 是 | §8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件 |
| `cy_toast_render.go` | 按需 | 可选拆分：`Toast.Desc` 富文本 `{b}/{code}/{br}` 解析与绘制 |
| `ui/cy_toast_host_renderer.go` | 按需 | 可选拆分：渲染器与 Toast 卡片/关闭按钮绘制（主文件过长拆分） |

> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。

## 3. 依赖边界

| 允许依赖 | 禁止依赖 |
|---|---|
| `fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`time`；C01 令牌、C02 图标；`fyne.CurrentApp().Driver().RunOnMain` | 业务包；撤销/保存等业务逻辑（由 `OnTapped` 与控制器处理）；C30 的层序管理（仅作为 `toasts` 层内容） |

## 4. 接口设计

```go
func NewCyToastHost(o CyToastHostOptions) *CyToastHost
func (h *CyToastHost) Show(t Toast)
func (h *CyToastHost) Dismiss(id string) // 移除全部同 ID 卡片
func (h *CyToastHost) Clear()
func (h *CyToastHost) Count() int
```

- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./C35-CyToastHost-使用说明.md)（同源规格 §5 参数表）；实现不得增删字段或改默认值。
- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。
- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。
- 附录 A 冻结构造函数 `NewCyToastHost(o CyToastHostOptions) *CyToastHost`；`Show(Toast)`、`Dismiss(id string)`、`Clear()`、`Count() int` 仅在附录 A 注释行与 §5「方法」列出，未给 `func` 签名实现；`CyToastHostOptions` 字段按 §5 参数表。`Toast` / `ToastAction` 在附录 A 注释行定义。

## 5. 状态与交互逻辑

**规格口径（§5 状态变化，原文）**：

`Show` → 追加卡片，启动 `time.AfterFunc(duration)`；到期在主线程移除；点关闭 X 立即移除；点操作按钮：先移除卡片再调用 `OnTapped`（确保「撤销拦截」等业务回调执行时提示已消失，与 DEMO 先 close 后 fn 一致）；超过 `MaxVisible` 移除最早卡片。无默认动画（P1 可选位移动画，不承诺淡出）。

**实现约束（组件内部状态机 / 命中与事件顺序）**：

- 内部状态：可见卡片有序列表（按加入顺序自上而下）；每条含 `Toast` 数据、生成 `ID`、到期 `time.Timer`/`AfterFunc`。
- `Show(t)`：`ID` 为空时自动生成唯一 ID；追加卡片并布局；启动 `AfterFunc(duration)`，`duration = t.Duration>0 ? t.Duration : (t.Action!=nil ? ActionDuration : DefaultDuration)`；若可见数 > `MaxVisible` 移除最早一条（并停止其定时器）。
- 到期回调：`RunOnMain(func(){ 若卡片仍存在则移除并刷新 })`；若卡片已被 `Dismiss` 或 `Clear` 移除则忽略；`Dismiss`/`Clear` 同时停止对应定时器。
- 操作按钮点击：定位卡片 → 先从列表移除并刷新 → 再调用 `Action.OnTapped()`（`nil` 安全）；不等待定时器。
- 布局：宿主锚定右上角（`cyTopRightLayout`：宽 `Width`、高随内容、右上对齐）；卡片纵向排列、间距 `Gap`；宿主非卡片区域不拦截点击（不吞掉卡片之外的触摸）。
- `Count()` 返回当前可见卡片数；`Clear()` 移除全部并停止全部定时器；`Width` 钳制 300–400，`Gap` 6–14，`MaxVisible` 1–8，`DefaultDuration` 1500–10000，`ActionDuration` 3000–15000；`Top/Right` 负值按 0。

**实现要点（规格 §5 原文，开发依据）**：

`cyToast` 自定义 Widget（Renderer 画圆角底/边/色条 + 图标 + 文本 + 操作/关闭热区，内部子按钮使用 `Tappable` 区域）；定时器回调统一 `RunOnMain` 增删；`cyToastHost` 重新布局全部卡片（gap 10）；`Desc` 富文本交由同包共享解析器 `cyRichText`（C35 标记集 `{b}/{code}/{br}`，C32 标记集 `{b}/{br}`）；支持显式 `ID`，点击操作按钮先移除卡片再调用 `OnTapped`。DEMO 文案与类型清单见 §3.2，必须逐条保持标题/描述/按钮文案一致。

---

## 6. 样式规范

- 卡片：白底、1px `border`、圆角 10、内边距 13×14、左侧 4px 状态色条（内嵌高占比圆角色块）；图标 19px 顶部对齐；正文区弹性；关闭区点击热区 ≥32×32（视觉图标 16px、`text3`）。
- `Type` 映射：`success` 图标 `check` / 色条与图标 `done`（绿）；`error` 图标 `alert` / `blocked`（红）；`warn` 图标 `alert` / `priority`（琥珀）；`info` 图标 `info` / `primary`（蓝）。
- 标题 14px 粗 `text`；描述 12.5px `text2`（可含主色、粗体、等宽片段）；操作按钮主色文字 13px 粗、高 32，位于描述下方；卡片宽固定 `Width`、高随内容，描述按词/字符换行。
- 卡片间距 `Gap`（默认 10）；无阴影、无进出场动画；整栈锚定距顶 `Top`（默认 88）、距右 `Right`（默认 18）。
- 颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。

**布局约束（规格 §5 原文）**：

宿主锚定右上角（`cyTopRightLayout` 自定义布局：宽 `Width`，高随内容，右上对齐），非卡片区域不拦截点击；卡片白底、1px `border`、圆角 10、内边距 13×14、左侧 4px 状态色条（绘制为内嵌高占比圆角色块）；图标 19 顶部对齐；正文区弹性；关闭区点击热区 ≥32×32（视觉图标 16，`text3`）；卡片宽度固定 `Width`，高度随内容，描述按词/字符换行。

## 7. 可访问性

- 触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。
- 相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。
- 对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。
- 读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。
- 每条 Toast 的读屏语义为「标题 + 描述 + 操作按钮 + 关闭」；图标与色条仅为辅助编码，类型信息由标题/描述文字表达（不得只靠颜色区分成功与错误）。
- 操作按钮高 32 小于 44：其所在卡片行需提供足够内边距使实际可点热区 ≥44 高，或与关闭区一并保持间距 ≥8；关闭热区 ≥32×32 并按触摸容错外扩，不得与操作按钮重叠。
- 卡片文字对比度：`text` / `text2` on 白底、主色操作文字 on 白底均 ≥4.5:1；色条仅装饰。
- 无操作按钮的 Toast 3.8s 自动消失；涉及撤销等关键操作的 Toast 必须带操作按钮（6s）且文案明确（如「撤销拦截」）。

## 8. 测试用例

| 编号 | 类型 | 步骤（Given → When → Then） | 期望结果 |
|---|---|---|---|
| `TC-C35-01` | 功能 | Given 宿主默认参数 When `Show(Toast{Type:"success", Title:"设置已保存"})` | `Count()` 返回 1；卡片右上角、宽 340、圆角 10、左侧 4px 绿色条、`check` 图标、标题 14px 粗 |
| `TC-C35-02` | 状态 | Given `DefaultDuration:3800` When 显示普通 Toast 并推进 3800ms | 卡片被移除，`Count()` 归零；推进 3000ms 时仍存在 |
| `TC-C35-03` | 状态 | Given 带 `Action` 的 Toast When 推进 3800ms 与 6000ms | 3800ms 时仍存在；6000ms 时移除 |
| `TC-C35-04` | 状态 | Given 带 `Action` 的 Toast When 点击操作按钮 | 卡片立即移除（`Count()` 减 1），随后 `OnTapped` 调用一次；到期后不再有重复回调 |
| `TC-C35-05` | 交互 | Given 多条 Toast When 点击某条关闭区 | 仅该条立即移除，其余保留；其定时器到期后无副作用 |
| `TC-C35-06` | 状态 | Given `MaxVisible:3` When 连续 `Show` 5 条 | 仅保留最新 3 条，最早 2 条被移除；`Count()` 为 3；未被移除条目的顺序自上而下为加入顺序 |
| `TC-C35-07` | 功能 | Given `Toast.Duration:1500` When 显示 | 1500ms 后移除（覆盖默认 3800/6000） |
| `TC-C35-08` | 功能 | Given `Toast.Desc:"共 {b}3{/b} 项，单号 {code}PT-2421{/code}{br}已拦截"` When 显示 | 「3」粗体、`PT-2421` 等宽、换行显示「已拦截」；不出现字面标记 |
| `TC-C35-09` | 布局 | Given 5 条 Toast 于 1920×1080；宿主 `Top:88, Right:18, Gap:10` | 卡片纵向堆叠、宽 340、间距 10、右边距 18、顶部起于 88；点击卡片之外区域不拦截下层操作 |
| `TC-C35-10` | 状态 | Given 有 2 条 Toast When `Clear()` | 两条立即移除；`Count()` 为 0；定时器到期无异常 |
| `TC-C35-11` | 边界 | Given `Width:200` / `Gap:50` / `MaxVisible:0` When 构造 | `Width` 钳制为 300、`Gap` 钳制为 14、`MaxVisible` 钳制为 1，不 panic |

> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。

## 9. 验收标准

[ ] 卡片结构（白底、圆角 10、1px `border`、内边距 13×14、左侧 4px 色条、图标 19、标题 14px、描述 12.5px、关闭热区 ≥32×32、操作按钮 13px 粗高 32）与 §5 C35 一致。
[ ] 普通 3800ms / 带操作 6000ms / `Duration` 覆盖、`MaxVisible` FIFO 溢出、`Clear`、`Count` 均正确。
[ ] 操作按钮「先移除再回调」；过期回调经 `RunOnMain`；手动关闭/清空后定时器无副作用（`-race` 通过）。
[ ] 右上锚定、宽 340、Top 88、Right 18、Gap 10 与 §6.9 度量一致；无默认动画。
[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。
[ ] 与规格书 v1.0 §5 C35 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。

## 10. 待确认与风险

| # | 待确认事项 | 当前处理 / 关闭条件 |
|---|---|---|
| 1 | `Show/Dismiss/Clear/Count` 仅在附录 A 注释行与 §5「方法」列出，未给 `func` 签名实现 | 按 `Show(Toast)`、`Dismiss(id string)`、`Clear()`、`Count() int` 预留；开发前在附录 A 冻结 |
| 2 | `CyToastHostOptions` 未在附录 A 展开；`Toast`/`ToastAction` 字段以注释行给出 | `CyToastHostOptions` 字段按 §5 参数表：`Width/Top/Right/Gap/DefaultDuration/ActionDuration/MaxVisible`；`Toast{Type, Title, Desc string; Action *ToastAction; Duration int; ID string}`、`ToastAction{Label string; OnTapped func()}` |
| 3 | `Toast{,ID}`「自动生成」规则未写（格式、是否可重复） | 实现以进程内自增 ID（如 `toast-<n>`）生成；`Dismiss(id)` 按精确匹配；重复 ID 视为新卡片加入 |
| 4 | `Toast.Desc` 支持 `{b}/{code}/{br}`，而 C32 仅 `{b}/{br}`：是否统一富文本解析器未定 | 本组件按 §5 C35 支持三种标记；如需与 C32 共用解析器，须先统一规格两处的标记集 |
| 5 | 带操作 Toast 的 `ID` 是否可被调用方用于撤销后主动 `Dismiss`（DEMO 撤销后提示已先移除） | 支持：操作按钮点击已先移除；控制器若需主动关闭可保存 `Show` 前传入的显式 `ID` 后调用 `Dismiss(id)` |
