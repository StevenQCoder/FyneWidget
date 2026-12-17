# C12 · CyDescriptionGrid 键值网格 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C12` |
| 组件名称 | `CyDescriptionGrid`（键值网格） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-descriptions`（`column` / `border` / `direction`） | 实现文件 | `ui/cy_desc_grid.go` |
| 规格基线 | 规格书 v1.0 §5 C12 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C12-CyDescriptionGrid-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

多列键值网格：把同一分区内的若干「标签/值」按列排布并允许跨列，用于详情弹窗各分区、系统信息卡各子区（2/4/6 格）、默认打印机 6 格与弹层摘要块；支持 `boxed`（独立小格）与 `grid` 两种外观及 `compact` 紧凑档。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-descriptions` + `el-descriptions-item`（`column`、`border`、`span`、`label`）；DEMO 为「圆角键值小块」或「1px 网格贴边格」两种外观。

## 2. 适用场景

规格 §5 列明的适用场景：

- 详情弹窗四个信息分区（3 列→紧凑 2 列）
- 系统信息 7 卡内的字段格
- 默认打印机 2 列贴边网格

## 3. 基础用法

```go
// items 元素结构见 §5 C12：{Label, Value, Mono, Span, Tone}
grid := ui.NewCyDescriptionGrid(ui.CyDescriptionGridOptions{
    Columns: 2,        // 1–6
    Style:   "boxed",  // boxed：独立小格；grid：无明显分格
    Size:    "normal", // compact：小格内边距/字号收紧（系统信息卡用）
    Items:   items,    // Mono=true 以等宽渲染（单号/URI/版本号等）
})
```

`Span` 让某项占多列（如「详情地址」「备注」跨两列）；空值由调用方先转为「—」再传入（组件不猜默认符号）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 详情弹窗分区 | `Columns:3`（Compact 时控制器改 2）、`Style:"boxed"`；发货单号/创盈编码/订单号等 `Mono:true`，地址与备注 `Span:2` |
| 当前系统信息 | 每个子区一个 C12：操作系统 6 格、内存 4 格、硬盘 6 格、CPU 5 格、运行环境 6 格、其他系统信息 9 格；`Size:"compact"`，`Columns` 2/3/4 按宽度传入 |
| 默认打印机 | `Columns:2`、6 个 `boxed` 小格：设备名称 / 型号 / URI / 端口 / 驱动 / 当前状态 |
| 跨列项 | `Span:2` 的宽项独占一行剩余宽度；同一行剩余格子由后续项按顺序补齐 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Columns` | `int` | `2` | `1–4` | 每行列数（详情宽屏 3，≤1400 变 2；系统卡 2；默认打印机 2） |
| `Items` | `[]DescItem` | 必填 | `{Label, Value, Mono bool, Span int(默认1，≤Columns), Tone Tone}` | 字段列表；`Value==""` 渲染 `—`；`Span=Columns` 通栏（备注/地址/报告要求） |
| `Style` | `string` | `"boxed"` | `boxed / grid` | `boxed`：独立圆角块 `surface2` 底 + 1px `border`，gap 7（紧凑 6）；`grid`：白底格 + 1px `border` 间隙拼合（默认打印机 6 格：2 列） |
| `Size` | `string` | `"compact"` | `compact / normal` | compact：标签 11 / 值 13（系统卡）；normal：标签 11.5 / 值 13.5（详情、默认打印机标签 12） |
| `LabelTone` | `color.Color` | `nil`→`text3` | 任意 | 标签色（默认打印机用 12px `text3`，详情/系统同 `text3`） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 纯展示，无事件。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetItems(items []DescItem)` | — | 已冻结（附录 A） |
| `SetColumns(n int)` | — | 已冻结（附录 A） |
| `SetColumns(n int)` | 更新列数并重排（断点切换用） | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetItems(items …)` | 替换全部条目并重算 `MinSize`（条目类型名见 §10） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 列数 | `Columns`：1–6 | 常用 2（详情/打印机）、3（详情宽屏）、4–6（系统信息） |
| 外观 | `Style`：`boxed` / `grid` | boxed：浅底 + 1px 边 + 圆角 8；grid：无独立底，仅排版 |
| 密度 | `Size`：`normal` / `compact` | compact 收紧格内边距与字号（系统信息卡） |
| 等宽值 | `Items[].Mono` | 单号、编码、URI、版本、路径等以等宽字体渲染 |
| 标签色调 | `LabelTone` | 标签文字色调（默认 `text3`；`Tone` 可对单值着色） |

## 7. 注意事项

- 每格只放「标签 + 单值」；不要把按钮/输入放进网格（交互元素属于表单 C29 或列表 C13）。
- 超长无空格串（URL、路径）必须允许换行或截断；不得撑破列宽导致网格溢出卡片。
- `Columns` 不得超过 6；`Span` 不得大于 `Columns`（越界按 1 处理）。

## 8. 延伸阅读

- 组件开发文档：[C12-CyDescriptionGrid-开发文档.md](./C12-CyDescriptionGrid-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C12；DEMO 锚点：`index.html` 系统信息 `#sysInfoArea`；`app.js` `detailHTML` 的 `dt-kv`、`renderSysInfo`、`renderSettings` 的 `def-grid`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
