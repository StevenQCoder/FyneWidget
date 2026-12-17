# C34 · CyCalendarPicker 触摸日历弹层 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C34` |
| 组件名称 | `CyCalendarPicker`（触摸日历弹层） | 所属分层 | 06 反馈与弹层（`06-feedback-overlay`） |
| 对应 Element Plus | `el-date-picker`（`type="date"` / `value-format="YYYY-MM-DD"` / `clearable`），无原生控件、按 DEMO 42 格触摸日历自绘 | 实现文件 | `ui/cy_calendar_picker.go` |
| 规格基线 | 规格书 v1.0 §5 C34 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C34-CyCalendarPicker-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

触摸日历弹层：月份导航 + 星期头（周一起始）+ 42 格日期网格（含跨月灰格可点）+ 今天蓝点 / 选中蓝底 + 底部「今天 / 清空 / 关闭」；用于统计日期（不可清空）、日志查询起止日期（可清空）与操作日志起止日期（可清空）；通过 C28 触发器打开，选定后由控制器写回。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-date-picker`（`type="date"`、`value-format="YYYY-MM-DD"`、`clearable`、`shortcuts`）；Fyne 无日期控件，按 DEMO 的 42 格大号触摸日历完整自绘。

## 2. 适用场景

规格 §5 列明的适用场景：

- 统计日期选择（不可清空）
- 查询起止日期（可清空）
- 操作日志起止日期（可清空）

## 3. 基础用法

```go
cal := ui.NewCyCalendarPicker(ui.CyCalendarOptions{
    Title:    "选择日期",
    Subtitle: "统计信息按所选日期重新计算 · 点击日期即生效",
    Value:    "2026-12-17", // 空串则按 Today 所在月份展示
    Today:    "2026-12-17",
    Clearable: false,       // 统计日期不可清空；查询/操作日志日期为 true
    Width:    440,
    OnSelect: func(date string) { ctrl.applyStatDate(date) },
    OnClear:  func() { ctrl.clearStatDate() },
    OnClose:  func() { ctrl.closeCalendar() },
})
```

初始展示月份：`Value` 非空取其年月，否则取 `Today` 的年月；`viewYear/viewMonth` 仅随上/下月按钮切换（跨年回绕），不因点击日期而改写。`Today` 可注入（测试用），默认取运行日。组件不自行关闭：`OnSelect` / `OnClear` 回调后由控制器写字段并 `host.Remove("calendar:<target>")`。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 统计日期（O10，B03 统计信息卡头） | `Title:"选择日期"`、`Subtitle:"统计信息按所选日期重新计算 · 点击日期即生效"`、`Clearable:false`、`Value:store.statDate`、`Width:440`（Compact 400）；`OnSelect` 写入 `statDate` 并重算统计与 Toast；不显示「清空」 |
| 日志查询起止日期（B06 查询区） | `Clearable:true`、`Value` 为 `qFrom` / `qTo`、`Title`/`Subtitle` 按 §2.4.10 目标配置表；选中仅写对应日期字段并同步 C28 触发器，不自动查询；「清空」写入空串 |
| 操作日志起止日期（B06 操作日志工具栏） | `Clearable:true`、`Value` 为 `opFrom` / `opTo`；行为同上 |
| 状态回写 | 控制器打开前按目标字段构造/重建；`OnSelect(date)` → 写字段、`trigger.SetValue(date)`、关闭层；`OnClear()` → 写空串、`trigger.SetValue("")`、关闭层；`OnClose()` 仅关闭 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Title` | `string` | `"选择日期"` | 任意 | 头部标题（18px 粗） |
| `Subtitle` | `string` | `""` | 任意 | 头部副标题（12px `text3`，如「统计信息按所选日期重新计算 · 点击日期即生效」） |
| `Value` | `string` | `""` | `YYYY-MM-DD` 或空 | 当前值：决定初始展示月份与选中格（空则用 `Today` 月份） |
| `Today` | `string` | 运行日 | `YYYY-MM-DD` | 今日（测试可注入；高亮「今天」与选中样式） |
| `Clearable` | `bool` | `false` | — | 显示「清空」按钮（查询/操作日志日期 true；统计日期 false） |
| `Width` | `float32` | `440` | `380–480`（紧凑 400） | 弹层宽 |
| `OnSelect` | `func(date string)` | `nil` | — | 选定日期：点任意日期格（含跨月灰格，取其真实日期）/「今天」→ `YYYY-MM-DD`；点击跨月格仅触发回调，不跳月、不改内部 `viewYear/viewMonth` |
| `OnClear` | `func()` | `nil` | — | 点击「清空」 |
| `OnClose` | `func()` | `nil` | — | 「关闭」/ X / 遮罩 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnSelect` | `func(date string)` | 点击任意日期格（含跨月灰格，按其真实日期）或底部「今天」时同步调用，参数为 `YYYY-MM-DD`；组件不自动关闭。 |
| `OnClear` | `func()` | `Clearable=true` 时点击底部「清空」调用；组件不自动关闭。 |
| `OnClose` | `func()` | 点击「关闭」、右上 X 时调用；点遮罩由宿主层 `OnDismiss` 转向控制器关闭逻辑。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetView(year, month int)` | — | 已冻结（附录 A） |
| `SetView(year, month int)` | 切换当前展示年月并重建 42 格（`month` 0–11，跨年回绕）；不改变选中值；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Refresh()` | 重算并重绘 42 格（测试与控制器重开时用）；签名随 `widget.BaseWidget` | 继承 `widget.BaseWidget`（无需附录 A 冻结） |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 头部 | `Title` / `Subtitle` | 标题默认「选择日期」18px 粗；副标题 12px `text3`（可空）；头部内边距 15×18、下边距 13、渐变底 |
| 当前值 | `Value` | `YYYY-MM-DD` 或空；决定初始展示月份与选中格 |
| 今日 | `Today` | `YYYY-MM-DD`，默认运行日；高亮「今天」（`#a9c3f5` 边、`primary` 字、`#f2f7ff` 底、底部 5px 主色圆点） |
| 可清空 | `Clearable` | `true` 时底部显示「清空」按钮；统计日期为 `false` |
| 宽度 | `Width`：`380–480`，默认 440 | Compact 400；由宿主 `cyCenter` 按比例再钳制 |
| 底部按钮 | `OnSelect` / `OnClear` / `OnClose` | 「今天」ghost（带 `calendar` 图标）、「清空」ghost（仅 `Clearable`）、「关闭」primary；等宽等分、高 48、字号 14.5 |

## 7. 注意事项

- 周首固定为周一：首日偏移 `offset = (Weekday(first) + 6) % 7`，前补上月尾、后补下月头凑满 42 格；星期头顺序「一 二 三 四 五 六 日」，「六」「日」为 `blocked` 红色。
- 跨月灰格仍可点：点击返回其真实日期（上月/下月）并回调 `OnSelect`，不得禁用或忽略。
- 选中样式优先于今天样式：选中格为 `primary` 底白字；若选中格恰为今天，则底部圆点改白色。
- 组件不解析外部业务规则（范围限制、最大可选日期等均无参数）；`OnSelect` 只是回传日期，范围/合法性由控制器判断。
- 不要在组件内自动关闭弹层；`OnSelect`/`OnClear`/`OnClose` 后由控制器 `host.Remove("calendar:"+target)`。
- 测试必须注入 `Today`（避免真实日期导致断言随运行日漂移）。

## 8. 延伸阅读

- 组件开发文档：[C34-CyCalendarPicker-开发文档.md](./C34-CyCalendarPicker-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C34；DEMO 锚点：`styles.css` `.dp` / `.dp-head` / `.dp-nav` / `.dp-week` / `.dp-grid` / `.dp-day` / `.dp-day.today` / `.dp-day.sel` / `.dp-day.other` / `.dp-day.today.sel`；`app.js` `openDatePicker` / `renderCalendar` / `dpPrev` / `dpNext` / `pickDay`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
