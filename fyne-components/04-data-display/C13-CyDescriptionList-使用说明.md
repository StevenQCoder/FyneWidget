# C13 · CyDescriptionList 键值行列表 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C13` |
| 组件名称 | `CyDescriptionList`（键值行列表） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-descriptions`（纵向单列）/ 描述清单 | 实现文件 | `ui/cy_desc_list.go` |
| 规格基线 | 规格书 v1.0 §5 C13 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C13-CyDescriptionList-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

纵向键值行列表：`kv`（设备身份 8 行）、`boxed`（弹窗信息清单：Text2 行 + 右对齐值）、`summary`（设备状态摘要：图标 + 标签 + 右对齐语义色值，可选带小进度条）、`chip`（当前任务元信息胶囊行）；支持行分隔线、行内边距与标签列宽定制。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-descriptions` 的纵向无边框变体（`direction="vertical"`/单列行式）；`boxed` 变体为「带外框键值对清单」，对应 `el-descriptions :border="true" :column="1"`。

## 2. 适用场景

规格 §5 列明的适用场景：

- 确认/通知弹窗内的信息清单（`rc-list`）
- 身份信息 8 行（`kv-list`）
- 设备摘要行
- 当前任务客户条与三格元信息
- 拦截/重打/启停描述中的行

## 3. 基础用法

```go
list := ui.NewCyDescriptionList(ui.CyDescriptionListOptions{
    Variant:  "kv",        // kv | boxed | summary | chip
    Dividers: true,        // 行间 1px 分隔线
    Rows: []ui.KVRow{
        {Label: "设备厂商", Value: "EPSON"},
        {Label: "设备型号", Value: "LQ-630KII"},
        {Label: "序列号 / S/N", Value: "LQ63K2-20241108", Mono: true},
    },
})
```

四类变体共用同一数据结构 `KVRow{Label, Value, Mono, Tone, Icon, Trailing}`：`Tone` 控制值色（ok / warn / err 等），`Trailing` 用于行尾附加内容（如 C11 碳带余量小条）。行内不放按钮；需要动作请用 C19 或 C16 行操作列。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 设备身份信息（kv） | 8 行：设备厂商 / 型号 / 序列号 / 固件版本 / 设备 URI / 连接端口 / 驱动程序 / 在线起始；值等宽 |
| 弹窗信息清单（boxed） | C32 `Rows` 复用本组件：拦截确认、重打说明、启停确认、退出确认、断连提示的键值清单，标签 `text2`、值右对齐 |
| 设备状态摘要（summary） | 6 行：识别设备 / 设备状态（ok\|err）/ 纸张规格 / 任务数据源（ok\|err\|warn）/ CUPS 作业 / 运行模式（ok\|warn），再加「碳带余量 23% · 偏低」行（warn + `Trailing` 为 C11 6px 条） |
| 当前任务元信息（chip） | 胶囊式标签行（打印份数 / 纸张规格 / 开始时间），值加粗等宽 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Rows` | `[]KVRow` | 必填 | `{Label, Value, Mono bool, Tone Tone, Icon string, Trailing fyne.CanvasObject}` | 行数据；`Tone` 用于值着色（ok/warn/err）；`Icon` 仅 `summary`/`chip` 使用；`Trailing` 仅 `summary`（进度小条） |
| `Variant` | `string` | `"kv"` | `kv / boxed / summary / chip` | `kv`：透明底、上下 8 内边距、行底分隔线 `#eef1f6`；`boxed`：整体外框圆角 9 + `surface2` 底、每行内边距 6×12、行间 1px `border`；`summary`：同 kv 但标签带 16px 图标，值支持色调与尾随条（摘要卡）；`chip`：32px 高 `surface2` 圆角 8 带边框，图标主色 + 小标签 + 粗值（当前任务客户/元信息） |
| `Dividers` | `bool` | `true` | — | 行间分隔线；`boxed` 为行间边框，`chip` 忽略 |
| `RowPadding` | `float32` | `0`（按变体） | `0–16` | 行垂直内边距覆盖（紧凑由断点自动取 7/6） |
| `LabelWidth` | `float32` | `0` | `0`=按内容；`>0` 固定 | 标签列宽（当前任务元信息小标签由断点决定是否显示文字） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 纯展示，无事件。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetRows(rows []KVRow)` | — | 已冻结（附录 A） |
| `SetRows(rows []KVRow)` | 替换全部行并重算高度；类型 `KVRow` 与 C32 `Rows` 同源（签名待冻结） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 变体 | `Variant`：`kv` / `boxed` / `summary` / `chip` | 决定行的排版与外观；同一列表不得混用变体 |
| 分隔线 | `Dividers` | true 时行间绘制 1px `#eef1f6` 分隔线 |
| 行内边距 | `RowPadding` | 行上下内边距；紧凑档传较小值 |
| 标签列宽 | `LabelWidth` | 0=按内容自适应；固定宽度时值列对齐更整齐 |

## 7. 注意事项

- `Value` 为空时显示「—」；数值必须由调用方带单位（如「56 份」「23% · 偏低」）。
- `summary` 的值右对齐且可带语义色；颜色只做辅助，值文本本身要能表达状态（如「在线 · 就绪」）。
- 行高按触摸友好设置（约 40px，紧凑可压到 36）；不要把超过 8 行的长清单塞进一张卡（改用 C16 或分页）。

## 8. 延伸阅读

- 组件开发文档：[C13-CyDescriptionList-开发文档.md](./C13-CyDescriptionList-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C13；DEMO 锚点：`app.js` `renderDeviceSummary`（937 行）、`detailHTML` 的 `boxed` 清单（C32 Rows 同源）、`renderCurrent` 的 `.cur-meta`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
