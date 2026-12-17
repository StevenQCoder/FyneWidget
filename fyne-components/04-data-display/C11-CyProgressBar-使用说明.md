# C11 · CyProgressBar 进度条 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C11` |
| 组件名称 | `CyProgressBar`（进度条） | 所属分层 | 04 数据展示（`04-data-display`） |
| 对应 Element Plus | `el-progress`（`percentage` / `stroke-width` / `color` / `status`） | 实现文件 | `ui/cy_progress_bar.go` |
| 规格基线 | 规格书 v1.0 §5 C11 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C11-CyProgressBar-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

水平进度条：当前任务打印进度（8px 渐变条，主色）与系统信息卡的内存/硬盘/CPU 占用条（6px，自动阈值变色）、碳带余量小条（warn）；圆角轨道 + 填充，`Animate` 可关。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-progress`（`percentage`、`stroke-width`、`status`、`color`、`show-text`）；DEMO 文本全部在条外，故等价 `show-text=false`，`status/color` 归纳为 `Tone`。

## 2. 适用场景

规格 §5 列明的适用场景：

- 当前任务打印进度（64%）
- 设备摘要碳带余量（23% 警告）
- 系统信息内存/硬盘/CPU 占用条与 4 核心条

## 3. 基础用法

```go
bar := ui.NewCyProgressBar(ui.CyProgressBarOptions{
    Value:   64,
    Max:     100,
    Height:  8,         // 5–12；系统占用条与碳带条用 6
    Tone:    "primary", // primary 渐变；auto 按阈值变色
    Animate: true,      // 450ms 补间（P1，可关）
})
// 自动推进后更新
bar.SetValue(72)
```

`Tone="auto"` 时颜色随占比变化：<60 绿（done）、60–79 琥珀（warn）、≥80 红（err）；系统占用条使用 auto。当前任务进度固定用 `primary` 渐变。百分比文字不由进度条绘制：由上方「进度头」文本（如「进度 64%」）给出。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 当前打印任务进度 | `Tone:"primary"`、`Height:8`、`Animate:true`；上方进度头「打印进度 · EPSON LQ-630KII」+ `64%`（主色等宽） |
| 系统占用率（内存/硬盘/CPU） | `Tone:"auto"`、`Height:6`；与「已用 / 总量」文本和百分比同区展示，阈值变色 |
| 碳带余量 | `Value:23`、`Height:6`、`Tone:"warn"`；数值另由摘要行「23% · 偏低」文字表达 |
| 值变化限制 | `SetValue` 传入越界值会被钳制到 `[0, Max]`；`Max<=0` 按 100 处理 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Value` | `float32` | `0` | `0–Max`，越界钳制 | 当前值（百分比语义） |
| `Max` | `float32` | `100` | `>0` | 满值；占宽 = `Value/Max` |
| `Height` | `float32` | `8` | `5–12` px | 条高（任务 8、系统 7、核心/碳带 6） |
| `Tone` | `string` | `"auto"` | `auto / primary / done / warn / err` | `auto`：<60 绿(done)、60–79 琥珀、≥80 红；`primary`：水平渐变 `#3b82f6→#1d4ed8`；其余指定固定色 |
| `TrackColor` | `color.Color` | `nil`→`#e8eef8` | 任意 | 轨道底色 |
| `Animate` | `bool` | `true` | — | 值变化时用 `fyne.NewAnimation(450ms)` 线性过渡（任务进度 500ms） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 纯展示，无事件。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetValue(v float32)` | — | 已冻结（附录 A） |
| `SetValue(v float32)` | 更新占比；变化时重绘，`Animate=true` 时播放 450ms 补间（P1） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 色调 | `Tone`：`auto / primary / done / warn / err` | auto 按阈值：<60 done(绿)、60–79 warn(琥珀)、≥80 err(红)；primary 为蓝渐变 `#3b82f6→#1d4ed8` |
| 高度 | `Height`：5–12 px | 当前任务 8；系统占用与碳带 6 |
| 轨道色 | `TrackColor` | 默认 `#e8eef8`（内存条 `#edf1f6` 由调用方传入） |
| 动画 | `Animate` | 450ms 补间；关闭后立即跳变（P1 增强，不影响验收） |

## 7. 注意事项

- 必须有配套的百分比文本：进度条自身不显示数字，不可作为唯一信息源（无障碍与读屏要求）。
- `Value` 超界不报错只钳制；不要在组件外自行计算百分比。
- 系统占用条的「已用/总量」文本与阈值色由调用方提供，进度条不负责格式化字节单位。

## 8. 延伸阅读

- 组件开发文档：[C11-CyProgressBar-开发文档.md](./C11-CyProgressBar-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C11；DEMO 锚点：`styles.css` `.progress`/`.progress-bar` 段；`app.js` `renderCurrent` / `renderSysInfo` 中占用条
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
