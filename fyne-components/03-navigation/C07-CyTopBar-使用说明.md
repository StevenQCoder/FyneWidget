# C07 · CyTopBar 顶栏 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C07` |
| 组件名称 | `CyTopBar`（顶栏） | 所属分层 | 03 导航（`03-navigation`） |
| 对应 Element Plus | `el-header` + 水平 `el-menu` + `el-badge`（组合） | 实现文件 | `ui/cy_top_bar.go` |
| 规格基线 | 规格书 v1.0 §5 C07 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C07-CyTopBar-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

全局顶栏（固定 76px，深色渐变）：左侧品牌区（logo + 名称 + 副标题）；其右为自动运行状态胶囊 C08（也是自检/配置入口）；中部弹性留白与摘要（数据源状态、打印机与纸张、时钟，仅 Wide 显示）；右侧 7 个图标按钮按 4 组排列（组间竖线）：启停 ｜ 刷新、打印任务(角标) ｜ 设备、日志 ｜ 设置、帮助。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-header` 内组合 `el-menu(horizontal)`（当前页激活）、`el-badge`（任务角标）、`el-divider`（组分隔）、`el-button(circle)`（图标按钮）；Element Plus 无「带分组隔离的顶栏」整件，由业务组合推演为独立组件。

## 2. 适用场景

规格 §5 列明的适用场景：

- 登录后所有页面共用的全屏顶栏：品牌、自动运行状态、元信息、分组操作图标

## 3. 基础用法

```go
topBar := ui.NewCyTopBar(ui.CyTopBarOptions{
    BrandLogo:  logoRes,                       // logo.svg；加载失败回退 C02 "printer"
    BrandName:  "创盈云枢 · 云印控制台",
    BrandSub:   "Ubuntu · 15.6\" 触摸终端",     // Medium/Compact 隐藏
    AutoRun:    false,                         // 启停按钮图标/配色随此值
    LastAutoAt: "",                            // 传给 C08 显示最近自动推进时间
    SourceText: "未配置", SourceTone: "warn",   // 已连接/地址无效/未配置 → ok/err/warn
    PrinterText: "EPSON LQ-630KII · 三联二等分",
    ClockText:  "15:08:00",
    ActiveView: "tasks",
    NavBadge:   map[string]int{"tasks": 4},    // 类型待冻结，见 §10
    ShowMeta:   true,                          // 仅 Wide（>1500px）为 true
    OnAction: func(action string) {
        // 控制器按 key 分发（见 5.2）；顶栏自身不切页
    },
})
```

顶栏是纯受控组件：7 个按钮、状态胶囊与摘要的全部变化都来自 `OnAction(key)` 回调与 `SetState(...)`；控制器每次状态变化后调用一次 `SetState` 刷新，时钟走独立 setter 避免整栏重建（规格 §5 使用说明）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 四组按钮（顺序固定） | 启停 `toggle-auto` ｜ 刷新 `resync`、任务 `view:tasks`（含角标）｜ 设备 `view:device`、日志 `goto-logs` ｜ 设置 `view:settings`、帮助 `help-open` |
| 运行态变化 | `AutoRun` 由 false→true：启停按钮由绿色 `play` 变红色 `pause`；`ActiveView` 变化时对应页面按钮显示选中态；`NavBadge["tasks"]` 变化只重绘角标 |
| 断点切换 | 窗口宽 ≤1500：`ShowMeta=false` 隐藏摘要与品牌副标题，图标按钮 48→44、图标 21→19、组内间距收紧；顶栏总高仍 76 |
| 摘要文案 | `SourceText`：「已连接」/「地址无效」/「未配置」配圆点 `dot-ok/err/warn`；`PrinterText` 随纸张配置变化：`设备名 · 三联二等分` |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `BrandLogo` | `fyne.CanvasObject` | `nil`→内嵌 logo | 资源缺失自动回退 `printer` 图标 | 120×42 白底圆角品牌位 |
| `BrandName` | `string` | `"创盈云枢 · 云印控制台"` | — | 16px 白粗标题 |
| `BrandSub` | `string` | `"Ubuntu · 15.6\" 触摸终端"` | — | 11px 副标题（≤1500 隐藏） |
| `AutoRun` | `bool` | `false` | — | 决定状态胶囊与启停按钮颜色/图标 |
| `LastAutoAt` | `string` | `""` | `HH:mm:ss` 或空 | 状态胶囊副文「最近自动推进 …」 |
| `SourceText` | `string` | `"未配置"` | `已连接 / 地址无效 / 未配置` | 数据源状态文字 |
| `SourceTone` | `Tone` | `warn` | `ok / warn / err` | 状态圆点色（绿/琥珀/红） |
| `PrinterText` | `string` | `""` | 任意 | `设备名 · 纸张规格` |
| `ClockText` | `string` | `"--:--:--"` | `HH:mm:ss` | 实时时钟 |
| `ActiveView` | `string` | `"tasks"` | `tasks / device / settings / logs` | 当前页图标高亮 |
| `NavBadge` | `int` | `0` | `≥0` | 打印任务图标角标（恒显示，含 0） |
| `ShowMeta` | `bool`（派生） | 宽>1500 | 三断点 | ≤1500 隐藏元信息区与品牌副标题 |
| `OnAction` | `func(key string)` | `nil` | 见事件表 | 统一动作出口 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnAction` | `func(action string)` | 点击任一可控项时回调。固定 key：`toggle-auto`、`resync`、`view:tasks`、`view:device`、`view:settings`、`goto-logs`、`help-open`、`check-open`；未知 key 忽略并记调试日志 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| BrandLogo | `fyne.Resource`（图片资源） | 品牌 logo；为空或加载失败回退为 C02 `printer`（30×30 主色） |
| AutoStatus | `*CyAutoStatusPill`（内嵌） | C08 状态胶囊；点击回调并入 `OnAction("check-open")` |
| HeaderActions（内嵌） | `[]*CyIconButton` ×7（固定） | 7 个 C20 图标按钮，顺序与 Kind 见上；不支持外部增删 |
| Meta（内嵌） | `SourceText` + `PrinterText` + `ClockText` | 仅 `ShowMeta=true` 时绘制；由 C06 竖线分隔 |

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetState(s CyTopBarState)` | — | 已冻结（附录 A） |
| `SetClockText(text string)` | — | 已冻结（附录 A） |
| `SetState(state CyTopBarState)` | 一次刷新运行态、来源/打印机摘要、当前页与角标（规格 §5 使用说明；结构字段待冻结） | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetClockText(t string)` | 仅更新时钟文本，避免整栏重建（名称待冻结，规格仅述「ClockText 走单独 setter」） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 摘要可见性 | `ShowMeta` | 仅 Wide（>1500px）为 true；Medium/Compact 隐藏 `.kb-meta` 与品牌副标题 |
| 图标按钮尺寸 | 断点自动 | 48×48（Wide）/ 44×44（≤1500），图标 21 / 19；由顶栏在紧凑档自动传入 C20 |
| 按钮状态 | `AutoRun` / `ActiveView` / `NavBadge` | 决定启停图标与配色、页面选中态、任务角标数字 |
| 品牌区 | `BrandLogo/BrandName/BrandSub` | `BrandLogo` 为空时回退图标；副标题紧凑档隐藏 |

## 7. 注意事项

- 顶栏只抛 `OnAction`，不直接切页或改业务状态；`switchView`、启停确认弹层、自检弹层都由控制器执行（§3.2.1）。
- 7 个图标按钮没有可见文字：每个都必须有 `A11yLabel`（取自 DEMO 的 `aria-label` 语义，如「暂停无人值守自动运行」「查看登录自检结果与运行接收配置」）。
- 不要裁剪按钮区域：C20 角标会越过按钮边界 5px 绘制，顶栏容器必须允许该溢出可见。
- 时钟由控制器 `tick`（1s）驱动；不要在顶栏内部起定时器。
- `ShowMeta` 只在 >1500px 为 true（中等及以下隐藏），顶栏高度不随断点变化。

## 8. 延伸阅读

- 组件开发文档：[C07-CyTopBar-开发文档.md](./C07-CyTopBar-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C07；DEMO 锚点：`index.html` 72–105 行（`header.kiosk-bar`）；`styles.css` 29–80 行、686–704 行紧凑规则；`app.js` `renderAutoStatus`、`renderFoot`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
