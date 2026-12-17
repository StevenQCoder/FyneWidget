# C05 · CyCard 卡片容器 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C05` |
| 组件名称 | `CyCard`（卡片容器） | 所属分层 | 02 布局（`02-layout`） |
| 对应 Element Plus | `el-card` | 实现文件 | `ui/cy_card.go` |
| 规格基线 | 规格书 v1.0 §5 C05 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C05-CyCard-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

单屏看板的基本信息容器：统一卡头（图标 + 标题 + 副标题 + 右侧工具区）、主体与可选底栏；主体可按需内部滚动，`Emphasized` 变体用于当前操作焦点卡（队列）。一个卡片对应一块业务信息区，是 B03–B06 页面装配的主粒度。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-card` 的 `header/default/footer` 三插槽与 `shadow`；DEMO 的卡片头包含「图标+标题+副标题 \| 右侧工具区」，对应插槽内布局约定，`shadow="always"` → `Emphasized` 强调变体。

## 2. 适用场景

规格 §5 列明的适用场景：

- 所有看板/设置/日志/弹层内信息卡片
- 统一头-体-脚三段与滚动策略

## 3. 基础用法

```go
card := ui.NewCyCard(ui.CyCardOptions{
    Title:          "即将执行的打印队列",
    Subtitle:       "触摸行内按钮即可「优先」或「拦截」",
    Icon:           "tasks",       // C02 图标名（17px，紧凑 15）
    HeaderGradient: true,          // 卡头白→#f5f9ff 渐变
    Emphasized:     true,          // 焦点强调：主色描边 + 浅主色底
    HeaderTools:    toolsRow,      // C09 可用性徽标 + 计数标签（右侧）
    Body:           queueTable,    // C16 表格
    Scrollable:     true,          // 主体内部滚动
    Footer:         queueFoot,     // 底部操作引导（可选）
})
```

`HeaderTools`/`Body`/`Footer` 都是 `fyne.CanvasObject`，可放任意子组件或容器；为空时对应区域不占位。卡片不处理点击，所有交互来自工具区或主体内的组件。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 任务页五卡 | 当前执行（无 Footer）、发货（HeaderTools 含 C09 计数与「演示数据」标记）、队列（`Emphasized:true`）、统计（`Scrollable:false`）、历史（`HeaderTools=C21` 筛选） |
| 设置页纸张配置卡 | `Body` 为 C24×3 选项组；`Footer` 为横向四段（脏标记、保存槽位、恢复默认），等价 C04 自定义行 |
| 自检/详情弹层内分区 | 弹层不使用 C05 卡片头，分区由 C12/C13 自带标题行表达（见 B02/B07） |
| 列表型卡片 | `Scrollable:true`，默认一屏 ≤5 行可见，超出在卡内滚动（§1.4 密度） |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Title` | `string` | `""` | 任意 | 卡片标题（15px 粗，紧凑 14px） |
| `Subtitle` | `string` | `""` | 任意 | 副标题（12px，`text3`）；紧凑断点自动隐藏；空串时不占高 |
| `Icon` | `string` | `""` | C02 图标名或空 | 标题前主色图标 17px（紧凑 15px） |
| `HeaderTools` | `fyne.CanvasObject` | `nil` | 任意（通常为 HBox：C09/C15状态徽标/C28/C19/C20/C21） | 头部右侧工具区，水平排列间距 6 |
| `HeaderGradient` | `bool` | `false` | — | 头部浅蓝渐变 `#f5f9ff→#fff`（当前任务卡、队列卡） |
| `Emphasized` | `bool` | `false` | — | 强调描边 `#c9dbfb` + 主色系轻阴影近似（队列卡） |
| `Body` | `fyne.CanvasObject` | `nil` | 任意 | 主体（表格/空态/表单/列表） |
| `Scrollable` | `bool` | `true` | — | `true`：主体包入垂直 `Scroll`（仅主体滚动）；`false`：主体原尺寸展开（设备页全部卡片、统计卡） |
| `Footer` | `fyne.CanvasObject` | `nil` | `nil` 或 C19 行/说明行/表底提示 | 底部固定区（`.card-foot`，`surface2` 底、上边框、内边距 9×14） |
| `BodyMinHeight` | `float32` | `0` | `≥0` | 主体最小高度（空态/表单最小可视高，默认随内容） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 无事件；工具区与主体内的按钮/行自带回调（C19/C20/C21/C28/C16 等）。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| HeaderTools | `fyne.CanvasObject` | 卡头右侧工具区：标签、筛选 Chip、日期触发器、图标按钮等；垂直居中 |
| Body | `fyne.CanvasObject` | 主体内容；`Scrollable=true` 时包在 `container.NewScroll` 中，滚动条 9px |
| Footer | `fyne.CanvasObject` | 底栏（`surface2` 底、上边框、内边距 10×14）；为空时无底栏 |

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetTitle(title string)` | — | 已冻结（附录 A） |
| `SetSubtitle(subtitle string)` | — | 已冻结（附录 A） |
| `SetHeaderTools(tools fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `SetBody(body fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `SetFooter(footer fyne.CanvasObject)` | — | 已冻结（附录 A） |
| `SetTitle(title string)` / `SetSubtitle(s string)` | 更新标题/副标题并重绘卡头 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetHeaderTools(o fyne.CanvasObject)` / `SetBody(o fyne.CanvasObject)` / `SetFooter(o fyne.CanvasObject)` | 替换对应区域后 `Refresh`；传 nil 即隐藏该区 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 焦点强调 | `Emphasized` | 主色 1px 描边 + 极浅主色底；单屏最多 1 张（队列卡） |
| 卡头渐变 | `HeaderGradient` | `linear-gradient(180deg,#f5f9ff,#fff)` 由 `canvas.LinearGradient` 绘制；默认纯 `surface` |
| 主体滚动 | `Scrollable` + `BodyMinHeight` | 内部滚动而非整页滚动；`BodyMinHeight` 避免空态卡高度塌陷 |
| 圆角与描边 | C01 令牌 | 圆角 12；1px `border`；无模糊阴影（Fyne 限制，§1.5 允许近似） |

## 7. 注意事项

- 标题/副标题单行截断（`…`），不得换行挤压主体；标题为空时是否隐藏卡头见 §10。
- `Emphasized` 同屏最多一张：多张强调会破坏「当前操作焦点」语义。
- `Footer` 内控件高度与间距按触摸标准（≥44px）；底栏背景 `surface2`、上边框 `border`。
- 卡片高度由父布局（C04）给定；卡内内容不得依赖整页滚动。

## 8. 延伸阅读

- 组件开发文档：[C05-CyCard-开发文档.md](./C05-CyCard-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C05；DEMO 锚点：`index.html` 116–154 行（任务五卡）、194–247 行（设置卡）；`styles.css` 120–170 行 `.card*`、253–285 行 `.cur-*`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
