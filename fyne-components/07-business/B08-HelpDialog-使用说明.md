# B08 · HelpDialog 应用程序帮助弹层 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B08` |
| 组件名称 | `HelpDialog`（应用程序帮助弹层） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Tabs/Drawer 文档 | 实现文件 | `ui/b08_help_dialog.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B08-HelpDialog-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

O8 应用程序完整说明文档：以 C31 `CyDialog` 变体承载（`Width:1120`、`Height:min(760, 0.88×屏高)`（≤1500 时 700、0.90×屏高）、`ShowHeader:true`），主体左右分栏——左目录（宽 210，≤1500 时 190；8 项：overview / login / tasks / device / settings / logs / toolbar / common，当前项高亮）+ 右正文（按页由 C14 空态 / C13 列表 / C15 提示组织）；底部为分页器：C19「上一页」ghost +「下一页」primary +「关闭」ghost + 页码「第 N / 8 页」，首末页翻页按钮禁用。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| 打开帮助（O8，z300） | `ID:"help"` / `Z:ZHelp` / `MaskClosable:true`；始终位于所有弹层之上（300 最高） |
| 目录跳转与翻页 | 目录点击 → 目标页；上一页/下一页 → 相邻页（越界禁用）；页码同步「第 N / 8 页」 |
| 再次打开 | 按 `Pages` 与上次 `Page`（或重置为第 1 页，按 DEMO `helpPage` 保持）渲染 |

## 3. 基础用法

```go
help := ui.NewB08HelpDialog(ui.B08HelpOptions{
    Pages: helpPages, // 8 页：overview / login / tasks / device / settings / logs / toolbar / common
    Page:  0,
    OnPageChange: func(p int) { ctrl.setHelpPage(p) },
    OnClose:      func() { ctrl.closeHelp() },
})

host.Show(ui.OverlayLayer{
    ID: "help", Z: ui.ZHelp, Mask: true, MaskClosable: true,
    Content: help, OnDismiss: func() { ctrl.closeHelp() },
})
```

左目录 8 项顺序固定：`overview`（概览）/ `login`（登录）/ `tasks`（打印任务）/ `device`（设备状态）/ `settings`（系统设置）/ `logs`（系统日志）/ `toolbar`（工具栏）/ `common`（其他）；点击目录项跳转到对应页，当前页目录项高亮。分页器「上一页」在第 1 页禁用、「下一页」在第 8 页禁用；「关闭」与 X / 遮罩关闭后不改变当前页记录（或按 DEMO 保持 `page`）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 弹层外形 | C31 `Width:1120, Height:760`（≤1500: 700）、`MaxHeightRatio:0.88`（≤1500 用 0.90 且固定高 700/以 min 取最小值）、`ShowHeader:true, ShowClose:true, BodyScroll:false`（左右分栏由右正文区独立滚动）、`Footer` 为分页器 |
| 左目录 | 宽 210（≤1500: 190）；8 项固定顺序；当前项高亮（主色浅底 + 主色文字），其余 `text2`；目录项高 42（紧凑 42）；点击 → 跳转并高亮该页 |
| 右正文 | 按当前页由 `Pages[p].Content` 提供：`overview` 等页由 C14 空态 / C13 列表 / C15 提示等 C 组件组织；正文区独立滚动（`BodyScroll:false` 时由右栏 Scroll 承担） |
| 分页器（Footer） | C19「上一页」`ghost`（首页禁用）+ C19「下一页」`primary`（末页禁用）+ C19「关闭」`ghost` + 页码「第 N / 8 页」（等宽数字）；左右翻页、目录跳转均更新页码与按钮禁用态；首末页按钮禁用（A32） |
| 关闭 | X /「关闭」/ 遮罩 → `OnClose` → 控制器 `host.Remove("help")`；关闭后不改变当前页记录或按 DEMO 保持 `page` |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.8 O8 蓝图整理的**建议构造参数**（`B08HelpOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `Pages` | `[]HelpPage` | 必填 8 项 | `{Key, Title string; Content fyne.CanvasObject}`；顺序固定：`overview / login / tasks / device / settings / logs / toolbar / common` |
| `Page` | `int` | `0` | 当前页索引（0–7），越界钳制 |
| `OnPageChange` | `func(page int)` | `nil` | 翻页 / 目录跳转后回调（供控制器记录或重渲染） |
| `OnClose` | `func()` | `nil` | 关闭回调（X /「关闭」/ 遮罩） |
| `Compact` | `bool` | `false` | ≤1500 紧凑态：目录宽 190、弹层高上限 700 或 0.90×屏高（取小） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnPageChange` | `func(page int)` | 点击目录项或「上一页 / 下一页」导致当前页变化时调用，参数为新页索引（0–7）。 |
| `OnClose` | `func()` | 点击弹层 X 或底部「关闭」时调用；点遮罩经宿主 `OnDismiss` 转向控制器关闭逻辑。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `Pages[p].Content` | `fyne.CanvasObject` | 右正文内容（按页由控制器用 C14 / C13 / C15 等装配）；B08 负责右栏滚动与切换显示。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 页数与顺序 | `Pages`（建议） | 固定 8 页，目录顺序不可变；`Page` 越界钳制到 0–7 |
| 尺寸 | 内置（§6.8 / §6.9） | `Width:1120`、`Height:760`（紧凑 700）、`MaxHeightRatio:0.88`（紧凑 0.90）；目录宽 210（紧凑 190） |
| 分页器 | 内部 | 上一页 ghost（首页禁用）、下一页 primary（末页禁用）、关闭 ghost、页码「第 N / 8 页」 |

## 7. 注意事项

- 左目录 + 右正文 + 底部分页器三部分必须同时存在（A31）：目录 8 项、页码「第 N / 8 页」、上一页/下一页/关闭三按钮。
- 分页器按钮禁用态边界：第 1 页「上一页」禁用、第 8 页「下一页」禁用（A32），仍可点「关闭」与目录项。
- 关闭后页记录：按 DEMO 保持 `page` 或由控制器决定是否重置；视图不擅自清零页码，`OnPageChange` 供控制器记录。
- 固定高模式下头部（标题/副标题/渐变）与底部分页器固定，中间左右分栏伸缩；右正文区独立滚动，左目录不可滚（8 项固定）。
- 帮助页内容（`Pages[].Content`）不由 B08 编写，由控制器按 `HELP_PAGES` 原文组织；B08 不复制文档正文。

## 8. 延伸阅读

- 组件开发文档：[B08-HelpDialog-开发文档.md](./B08-HelpDialog-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`app.js` `HELP_PAGES` / `openHelp` / `renderHelp` / `help-prev` / `help-next`；`styles.css` `.dlg-help` / `.help-*` 段
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
