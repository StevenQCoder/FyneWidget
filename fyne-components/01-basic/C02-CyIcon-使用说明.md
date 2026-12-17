# C02 · CyIcon 矢量图标 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C02` |
| 组件名称 | `CyIcon`（矢量图标） | 所属分层 | 01 基础（`01-basic`） |
| 对应 Element Plus | `el-icon`（Icon） | 实现文件 | `ui/cy_icon.go` |
| 规格基线 | 规格书 v1.0 §5 C02 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C02-CyIcon-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

全应用唯一的矢量图标组件：内置 32 个 24×24 线性图标（`stroke-width 1.8`，圆头圆角），按「名称 + 尺寸 + 颜色 + 线宽」从 SVG 模板生成并按 `name|hex|stroke` 缓存为 `fyne.StaticResource`，用于卡片标题、按钮内容、弹层图标块与空态插图。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-icon` + `@element-plus/icons-vue` 的图标插槽；Fyne 无 `currentColor`，改为「模板注入颜色 + 资源缓存」。

## 2. 适用场景

规格 §5 列明的适用场景：

- 替代 DEMO 中 32 个内联 SVG `<symbol>`
- 用于按钮、卡片标题、提示、空态、标签与顶栏

## 3. 基础用法

```go
pal := ui.DefaultCyPalette()

// 一般图标：卡片标题 17px、弹层 19–30px、大图标块 28–32px（见 §5）
ic := ui.NewCyIcon("printer", 18, pal.Primary)

// 运行中换图标 / 换色 / 换线宽
ic.SetName("check")
ic.SetColor(pal.Text3)
ic.SetStroke(2.0)
```

图标不响应点击也不读取悬停态：需要可点击时改用 C20 `CyIconButton` 或由调用方包一层可点区域。颜色必须显式传入，与图标的语义一起由调用方负责。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 卡片标题图标 | `NewCyIcon("activity", 17, pal.Primary)`；紧凑档 15px（C05 内部按断点取值） |
| 弹层图标块内图标 | `NewCyIcon("alert", 30, pal.StBlocked)`；块 58×58 圆角 15 由 C32 绘制 |
| 空状态插图 | `NewCyIcon("box", 24, pal.Text3)`；C14 内部使用（48×48 图标块） |
| 按钮内前置图标 | 由 C19/C20 按 `Icon` 字段内部绘制（13–16px），业务代码不直接 new |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Name` | `string` | 必填 | 下表 32 个图标名 | 选择图形 |
| `Size` | `float32` | `18` | `11–32` px | 图标边长（方形）；由父组件按场景传 13–32 |
| `Color` | `color.Color` | `nil`→`text2` | 任意不透明色 | 描边/填充色；选中/状态/主色传达 |
| `StrokeWidth` | `float32` | `1.8` | `1.5–2.2` | 线宽；`barcode` 固定使用 `2` |

**图标名清单（与 `index.html` `#i-*` 一一对应）**：`printer, tasks, device, settings, alert, check, info, x, refresh, block, top, reprint, link, clock, box, activity, shield, save, pause, play, search, barcode, calendar, log, qr, logout, user, dept, help, caret, left, right`（共 32）。

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 图标本身不抛出点击事件；如需点击使用 C20 CyIconButton，或由父组件实现 Tappable。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetName(name string)` | §C02 的 32 个图标名；表外回退 info 并记调试日志 | 已冻结（附录 A） |
| `SetColor(c color.Color)` | — | 已冻结（附录 A） |
| `SetStroke(w float32)` | 1.5–2.2 | 已冻结（附录 A） |
| `SetSize(size float32)` | 11–32 | 已冻结（附录 A） |
| `SetSize(size float32)` | 更新边长（11–32px）；`MinSize` 随之为 `size×size`（规格 §5 提到；签名待冻结） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 名称 | `NewCyIcon(name, …)` / `SetName` | 32 个内置图标名之一；表外名称回退为 `info` 并在调试日志告警 |
| 尺寸 | `size` / `SetSize` | 11–32px；规则：卡片标题 17（紧凑 15）、顶栏图标 21（紧凑 19）、按钮 13–16、弹层图标块 28–30、空态 24 |
| 颜色 | `color.Color` / `SetColor` | 由调用方按语义取令牌（如 `pal.Primary`、`pal.Text3`） |
| 线宽 | `StrokeWidth` / `SetStroke` | 1.5–2.2，默认 1.8 |

## 7. 注意事项

- 可用图标名（32 个）：`printer` `tasks` `device` `settings` `alert` `check` `info` `x` `refresh` `block` `top` `reprint` `link` `clock` `box` `activity` `shield` `save` `pause` `play` `search` `barcode` `calendar` `log` `qr` `logout` `user` `dept` `help` `caret` `left` `right`。
- SVG 不支持 `currentColor` 着色：同一图标在不同颜色/线宽下是不同缓存项，颜色由模板 `stroke` 注入后再光栅化。
- 不要在一个图标上频繁交替颜色（每次都是新资源缓存项）；按钮的按下态由 C19/C20 绘制，不切换图标颜色。
- 图标是装饰性还是信息性由使用位置决定：无文字伴随的图标必须由父组件提供 `A11yLabel`。

## 8. 延伸阅读

- 组件开发文档：[C02-CyIcon-开发文档.md](./C02-CyIcon-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C02；DEMO 锚点：`index.html` 1–44 行 SVG sprite（32 symbol）；`app.js` `icon()` 与 `render*` 调用
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
