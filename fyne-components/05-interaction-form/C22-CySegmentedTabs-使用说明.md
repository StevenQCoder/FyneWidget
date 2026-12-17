# C22 · CySegmentedTabs 分段标签页 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C22` |
| 组件名称 | `CySegmentedTabs`（分段标签页） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-tabs` / `el-segmented` | 实现文件 | `ui/cy_segmented_tabs.go` |
| 规格基线 | 规格书 v1.0 §5 C22 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C22-CySegmentedTabs-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

分段标签页控件：灰底容器 + 内嵌主色胶囊的选中态，直接嵌入卡片头部右侧作为「接收日志 / 打印日志 / 操作日志」切换；只负责标签外观与切换回调，不承载内容区。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-tabs`（下划线风格）与 `el-segmented`（胶囊分段）；DEMO 为「灰底容器 + 内边距 4px + 选中主色胶囊」，视觉与 `el-segmented` 一致，命名采用 Tabs。

## 2. 适用场景

规格 §5 列明的适用场景：

- 系统日志页卡片头右侧「接收日志 / 打印日志 / 操作日志」切换

## 3. 基础用法

```go
tabs := ui.NewCySegmentedTabs(ui.CySegmentedTabsOptions{
    Items: []ui.TabItem{
        {Value: "receive", Label: "接收日志"},
        {Value: "print", Label: "打印日志"},
        {Value: "operation", Label: "操作日志"},
    },
    Value: "receive",
    MinHeight: 40,
    OnChanged: func(v string) { ctrl.setLogTab(v) },
})
```

不采用 `container.NewAppTabs`：其自带完整 Tab 栏与内容区、选中样式遵循主题按钮，与 DEMO「胶囊嵌入卡头」的布局和「查询区 / 操作日志」完全不同的内容区结构不符；内容切换由控制器在 `OnChanged` 中重渲染卡片主体。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 系统日志卡片头（B06） | `Items` 3 项：`receive` 接收日志 / `print` 打印日志 / `operation` 操作日志；`Value` 为当前日志 Tab；`MinHeight:40`（紧凑 36） |
| 切换处理 | `OnChanged(v)` → 控制器关闭时间字段弹层（O9）、重置查询范围与结果为全量、按 `v` 重渲染卡片主体；组件自身不重渲染内容 |
| 外部同步 | 控制器改变 Tab 时调用 `tabs.SetValue(v)`，避免重建卡头 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Items` | `[]TabItem` | 必填 | `{Value, Label}`，2–5 项 | 标签集合 |
| `Value` | `string` | 必填 | 某 Item.Value | 当前激活项 |
| `MinHeight` | `float32` | `40` | `36–44` px | 标签最小高（紧凑 36） |
| `OnChanged` | `func(value string)` | `nil` | — | 切换回调（仅不同值触发） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(value string)` | 点击非当前项时同步调用，参数为新项 `Value`；点击当前项不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetValue(value string)` | — | 已冻结（附录 A） |
| `SetValue(value string)` | 设置激活项并重绘（规格 §5 使用说明：`tabs.SetValue(logTab)`）；不触发 `OnChanged`；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 标签集合 | `Items []TabItem{Value, Label}` | 2–5 项；每项为独立胶囊，标签文字单行 |
| 最小高 | `MinHeight`：`36–44`，默认 40 | 决定容器（内边距 4 + 标签高）的基准高度；紧凑传 36 |
| 激活项 | `Value` | 必须是某 `Item.Value`；激活项为主色底白字 |

## 7. 注意事项

- 组件不持有内容区，也不缓存各 Tab 的内容；切换即回调，由控制器决定重渲染逻辑。
- `Items` 按 2–5 项设计；超出时文字会挤压，应在设计阶段拆分。
- `Value` 不在 `Items` 中时按首项渲染并记调试日志，不 panic；随后以 `SetValue` 或重建纠正。
- 不使用 `Disabled`：DEMO 不存在禁用 Tab 的场景，参数表不设该字段。

## 8. 延伸阅读

- 组件开发文档：[C22-CySegmentedTabs-开发文档.md](./C22-CySegmentedTabs-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C22；DEMO 锚点：`styles.css` `.seg` / `.seg-btn` / `.seg-btn.active`；`app.js` `renderLogs` 卡头 Tab 模板
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
