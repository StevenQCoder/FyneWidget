# C20 · CyIconButton 图标按钮（含角标、选中态） — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C20` |
| 组件名称 | `CyIconButton`（图标按钮） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-button`（`circle` / `icon`）+ `el-badge`（`value` / `hidden`） | 实现文件 | `ui/cy_icon_button.go` |
| 规格基线 | 规格书 v1.0 §5 C20 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C20-CyIconButton-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

方形图标按钮：承载顶栏 7 个功能图标（启停、刷新、打印任务 + 角标、设备、日志、设置、帮助）、历史行 44×44 重打按钮与设置页 44×44 退出登录按钮；支持当前页选中态（`Selected`）与右上角数字角标（`Badge`）。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-button`（`circle`、`icon` 插槽）嵌套 `el-badge`（`value`、`max`、`hidden`）；Element Plus 无独立图标按钮，拆为独立组件承载 `Selected`（当前页高亮）与 `Kind`（顶栏语义配色）。

## 2. 适用场景

规格 §5 列明的适用场景：

- 顶栏 7 个功能图标（启停、刷新、打印任务+角标、设备、日志、设置、帮助）
- 历史行 44×44 重打按钮
- 设置页 44×44 退出登录按钮

## 3. 基础用法

```go
// 顶栏：打印任务（带队列数角标 + 当前页选中）
tasksBtn := ui.NewCyIconButton(ui.CyIconButtonOptions{
    Icon: "tasks", Kind: "task", Size: 48,
    Selected: true, Badge: 3,
    A11yLabel: "打印任务（3 项待打印）",
    OnTapped: func() { ctrl.switchView("tasks") },
})

// 历史行重打（无角标）
reprint := ui.NewCyIconButton(ui.CyIconButtonOptions{
    Icon: "reprint", Kind: "reprint", Size: 44,
    A11yLabel: "重新打印",
    OnTapped: func() { ctrl.openReprint(id) },
})
```

顶栏启停按钮的 `Kind` 由自动运行状态决定：`AutoRun=false` 时 `Kind:"green"`、`Icon:"play"`；`AutoRun=true` 时 `Kind:"red"`、`Icon:"pause"`。顶栏图标按钮没有可见文字，必须填写 `A11yLabel`。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 顶栏运行控制组（C07） | 启停：`Kind` 随 `AutoRun` 取 `green`（`Icon:"play"`）或 `red`（`Icon:"pause"`）；刷新：`Icon:"refresh", Kind:"blue"`，Size 46（Compact 44） |
| 顶栏路由组（C07） | 打印任务：`Icon:"tasks", Kind:"task", Selected:ActiveView=="tasks", Badge:队列条数`；设备：`Icon:"device", Kind:"plain", Selected:ActiveView=="device"`；日志：`Icon:"log", Kind:"plain", Selected:ActiveView=="logs"` |
| 顶栏配置与帮助组（C07） | 设置：`Icon:"settings", Kind:"plain", Selected:ActiveView=="settings"`；帮助：`Icon:"help", Kind:"help"` |
| 历史行重打（C16 历史表 ops 列） | `Icon:"reprint", Kind:"reprint", Size:44`，无角标，位于表格单元格内不溢出 |
| 设置页用户卡退出登录（B05） | `Icon:"logout", Kind:"logout", Size:44`；`logout` 为规格 §5 补充的最终枚举（底 `#fdecec`、边 `#f3c4c4`、图标 `#dc2626`） |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Icon` | `string` | 必填 | C02 图标名 | 图标（顶栏 48px 按钮内 21px、紧凑 44/19；历史重打 18；退出 19） |
| `Kind` | `string` | `"plain"` | `plain / blue / red / green / task / help / reprint / logout` | 常态配色（`reprint` 圆角 8；`logout` 退出专用：底 `#fdecec`、边 `#f3c4c4`、图标 `#dc2626`；共 8 值） |
| `Size` | `float32` | `48` | `36–56` px | 方形边长（顶栏 48/紧凑 44、表格/退出 44） |
| `IconSize` | `float32` | `0` | `0`=自动（≈Size×0.43）；或显式 13–32 | 图标边长 |
| `Selected` | `bool` | `false` | — | 当前页/选中态：主色渐变底 `#1e40af→#2b55c9`、边 `#3b6ae0`、白图标 |
| `Badge` | `int` | `-1` | `-1`=不显示；`≥0` 显示数字（含 0） | 右上角数字角标（队列数），琥珀底 `#d97706` 白字 11px 粗、最小宽/高 20、圆角 99、2px `bar` 色描边、偏移 top/right −5 |
| `Disabled` | `bool` | `false` | — | 透明度 0.42，无事件 |
| `A11yLabel` | `string` | `""` | 任意 | 读屏标签（顶栏图标无文字，必须填写） |
| `OnTapped` | `func()` | `nil` | — | 点击回调 |

**Kind 配色（常态 底 / 1px 边 / 图标）**：`plain` `bar2 / barLine / #b6c4da`；`blue` `#1d4ed8 / #3b6ae0 / #dbeafe`；`red` `#b91c1c / #dc2626 / #fee2e2`；`green` `#15803d / #22c55e / #dcfce7`；`task` `#172e5c / #2b4a8c / #bfd3ff`；`help` `#0f3f4a / #1c6b78 / #a5e8ef`；`reprint` `#fff / #c9d8f7 / #2563eb`（圆角 8）。`Selected=true` 覆盖任意 Kind 为渐变选中态。

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnTapped` | `func()` | 在按钮正方形热区内完成一次点击（抬起）时同步调用；`Disabled=true` 时不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 语义色 | `Kind`：`plain / blue / red / green / task / help / reprint / logout` | 8 种常态「底 / 1px 边 / 图标」配色见规格 §5 C20；`Selected=true` 时覆盖为选中渐变 |
| 选中态 | `Selected` | 主色渐变底 `#1e40af→#2b55c9`、边 `#3b6ae0`、白色图标（当前页高亮） |
| 尺寸 | `Size`：`36–56`，默认 48 | 正方形边长；顶栏 48（紧凑 44）、表格行与退出 44；圆角 10（48）/ 9（44） |
| 图标尺寸 | `IconSize`：`0` 或 `13–32` | `0` = 自动（约 `Size×0.43`）；显式值用于微调 |
| 角标 | `Badge`：`-1` 或 `≥0` | `-1` 不显示；`≥0` 显示数字（含 0，如队列为空时显示 0）；琥珀底 `#d97706` 白字 11px 粗 |
| 读屏标签 | `A11yLabel` | 无可见文字的按钮必须填写，内容为「动作 + 必要数量」（如「打印任务（3 项待打印）」） |
| 禁用 | `Disabled` | 整体透明度 0.42，点击不触发 `OnTapped` |

## 7. 注意事项

- 角标绘制在控件边界外约 5px：父容器不得是 `Scroll` 或裁剪容器（否则角标被裁切）；顶栏各按钮间距需 ≥6 才能完整显示角标。
- 不需要角标时保持默认 `-1`；不要用 `0` 表达「无角标」——`0` 会显示数字 0。
- 历史行与退出按钮不使用角标，位于表格单元格或卡片内，不会溢出。
- 顶栏按钮无可见文字，`A11yLabel` 为空即违反可访问性基线；选中态不是唯一可读信息，读屏以 `A11yLabel` 为准。
- `Icon` 只接受 C02 已列出的图标名；不存在的图标名按空图标绘制，不 panic。

## 8. 延伸阅读

- 组件开发文档：[C20-CyIconButton-开发文档.md](./C20-CyIconButton-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C20；DEMO 锚点：`styles.css` `.icon-btn` / `.icon-btn.selected` / `.nav-badge` / `.user-logout`；`app.js` `renderFoot` / `renderHistory` 中图标按钮模板
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
