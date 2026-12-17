# C21 · CyChipGroup 单选筛选胶囊组 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C21` |
| 组件名称 | `CyChipGroup`（单选筛选胶囊组） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-radio-group` + `el-radio-button`（等价 `el-check-tag`） | 实现文件 | `ui/cy_chip_group.go` |
| 规格基线 | 规格书 v1.0 §5 C21 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C21-CyChipGroup-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

单选筛选胶囊组：2–8 个互斥选项常驻一行，选中项以主色浅底 + 主色文字标识；用于历史记录筛选（全部 / 已打印 / 已拦截）、日志快捷时间范围（今天 / 近 3 天 / 近 7 天 / 全部时间）与操作日志类型筛选。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-radio-group` + `el-radio-button`（单选按钮组）；Element Plus 2.6+ 的 `el-check-tag` 亦为同构；Fyne 无现成组件，自绘胶囊。

## 2. 适用场景

规格 §5 列明的适用场景：

- 历史记录筛选（全部/已打印/已拦截）
- 日志快捷时间范围（今天/近 3 天/近 7 天/全部时间）
- 操作日志时间范围
- 操作日志类型（8 项为按钮组样式，见使用说明差异）

## 3. 基础用法

```go
filter := ui.NewCyChipGroup(ui.CyChipGroupOptions{
    Options: []ui.ChipOption{
        {Value: "all", Label: "全部"},
        {Value: "printed", Label: "已打印"},
        {Value: "blocked", Label: "已拦截"},
    },
    Value: "all",
    Size:  "sm", // sm（高 36/紧凑 34） / md（高 44/紧凑 42）
    OnChanged: func(v string) { ctrl.setHistoryFilter(v) },
})
```

单选、不可多选、不可全部取消：点击已选中项不触发 `OnChanged`。`Variant:"outline"`（操作日志类型）为白底描边的按钮组样式，8 项在父容器中拆为两行（如 4 + 4 的 HBox 或 `container.NewGridWrap`），组件自身保持水平单行不换行；`Wrap` 仅作为调用方布局提示。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 历史记录筛选（C05 工具区） | `Options`：`all` 全部 / `printed` 已打印 / `blocked` 已拦截；`Size:"sm"`；切换后控制器按筛选重渲染历史表，不重建筛选组 |
| 日志快捷时间范围（B06 查询区） | `Options`：`today` 今天 / `3d` 近 3 天 / `7d` 近 7 天 / `all` 全部时间；`Size:"md"`（紧凑 42，可经 `Height` 覆盖）；切换即写入起止日期（today=0 天、3d=今日−2、7d=今日−6） |
| 操作日志时间范围（B06 工具栏） | 与上相同的 4 项 `Size:"md"`；切换写入 `opFrom/opTo` |
| 操作日志类型（B06 工具栏，outline 变体） | `Variant:"outline"`、`Wrap:true`；8 项：`all` 全部 / `auto` 自动 / `priority` 优先 / `block` 拦截 / `reprint` 重打 / `printer` 打印机设置 / `auth` 登录退出；建议按 4 + 4 两行 HBox 布局 |
| 紧凑修正 | 历史筛选在 Compact 下高 32：由调用方传 `Height:32`（在 30–46 范围内，覆盖 `Size` 默认高度） |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Options` | `[]ChipOption` | 必填 | `{Value, Label}`，2–8 项 | 选项集合 |
| `Value` | `string` | 必填 | 必须为某 Option.Value | 当前选中值 |
| `Size` | `string` | `"sm"` | `sm`（高 36/紧凑 34，字号 12.5，内边距 11） / `md`（高 44/紧凑 42，字号 13，内边距 13） | 尺寸档位 |
| `Height` | `float32` | `0` | `0`=按 Size/断点；`30–46` 显式覆盖 | 例外修正（历史筛选紧凑 32） |
| `Gap` | `float32` | `6` | `4–8` | 项间距（紧凑由调用方传 4/5） |
| `Variant` | `string` | `"chip"` | `chip / outline` | 外观变体：`chip` 胶囊（默认）；`outline` 白底 `borderStrong` 描边按钮组（操作日志类型） |
| `Wrap` | `bool` | `false` | `true / false` | 是否允许父容器按行换行布局（`outline` 且项数 >4 时由调用方按 4+4 两行 HBox 布局） |
| `OnChanged` | `func(value string)` | `nil` | — | 选中变化回调（仅值变化时触发） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(value string)` | 选中值发生变化时同步调用，参数为新选中项的 `Value`；点击已选中项不调用。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 样式变体 | `Variant`：`chip`（默认）/ `outline` | `chip` 为浅灰底胶囊；`outline` 为白底 `borderStrong` 描边、圆角 7、选中 `primarySoft` + `#c3d7fd` 描边、字号 12.5、高 36/紧凑 34 —— 规格 §5 实现要点中的补充参数，未进入参数表 |
| 换行提示 | `Wrap`（默认 `false`） | `outline` 且项数多时由调用方设为 `true` 并按两行布局；组件不自动换行 |
| 尺寸 | `Size`：`sm` / `md` | `sm` 高 36（紧凑 34）、字号 12.5、内边距 11；`md` 高 44（紧凑 42）、字号 13、内边距 13 |
| 高度覆盖 | `Height`：`0` 或 `30–46` | `0` = 按 `Size` 与断点取默认；非 0 显式覆盖（如历史筛选紧凑 32） |
| 项间距 | `Gap`：`4–8`，默认 6 | 紧凑由调用方传 4/5 |

## 7. 注意事项

- `Value` 必须是某个 `Option.Value`；传入不存在的值时按未选中渲染且不触发回调，直到调用 `SetValue` 或重建为合法值。
- `Options` 项数按 2–8 设计；超过 8 项或少于 2 项属调用错误，应在评审阶段拆分为多个组（如操作日志类型拆两行仍为一组 8 项）。
- 不要在 `OnChanged` 内重建本组：直接 `SetValue` 或仅重渲染结果区；控制器重建时保持选中值一致。
- 组件不执行筛选逻辑，也不修改查询条件；它只回传被选中的 `Value`。

## 8. 延伸阅读

- 组件开发文档：[C21-CyChipGroup-开发文档.md](./C21-CyChipGroup-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C21；DEMO 锚点：`styles.css` `.chip` / `.chip.active` / `.op-chip`；`app.js` `renderHistory` 筛选组、`renderLogs` 范围 chips、`renderOpLogs` 类型按钮组
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
