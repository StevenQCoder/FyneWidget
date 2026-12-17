# B03 · TasksView 打印任务页 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B03` |
| 组件名称 | `TasksView`（打印任务页） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Dashboard | 实现文件 | `ui/b03_tasks_view.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B03-TasksView-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

V1 打印任务页（`ActiveView=="tasks"`，不进整页滚动）：以 C04 加权网格三列排布 5 张卡片——左列「当前正在执行」+「已接收发货任务」，中列「即将执行的打印队列」（唯一强调卡），右列「统计信息」+「已完成 / 已拦截」；页面只负责网格装配与断点参数，卡片内容与数据绑定由控制器写入。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| V1 打印任务（默认视图） | 登录后自检完成进入此页；5 卡一屏可见，不整页滚动 |
| 数据刷新 | 控制器按 §6.4 数据驱动顺序调用各卡片子组件的 `Set*` 写入，不重建页面 |
| 视图切入（`switchView("tasks")`） | 地址校验 → 告警条、自动状态胶囊、四张统计、顶栏摘要、发货/当前/队列/历史、设备摘要全部重渲染 |

## 3. 基础用法

```go
tasks := ui.NewB03TasksView(ui.B03TasksOptions{
    CurrentCard:  currentCard,  // A 当前正在执行（C05）
    ReceivedCard: receivedCard, // B 已接收发货任务（C05）
    QueueCard:    queueCard,    // C 即将执行的打印队列（C05，Emphasized:true）
    StatsCard:    statsCard,    // D 统计信息（C05）
    HistoryCard:  historyCard,  // E 已完成 / 已拦截（C05）
})
shell.SetContent(tasks) // ActiveView == "tasks"；shell.PageScroll = false
```

5 张卡片及其内部所有子组件（C09/C10/C11/C12/C13/C14/C15/C16/C19/C20/C21/C28）由控制器按规格 §6.4 蓝图构造并持有引用；B03 只把它们摆进三列网格，不持有数据。断点参数：列宽 `.92fr : 1.5fr : .92fr`、`Gap` 12（Compact 9）、左/右列首行高 256（Medium/Compact 242）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 三列网格（Wide） | `C04 Columns:[0.92, 1.5, 0.92], Rows:[1fr], Gap:12`；左列内嵌两行（Row0 Fixed 256 / Row1 Weight 1，Gap 12）；中列队列卡跨满整列高；右列内嵌两行（Row0 auto 按内容 / Row1 Weight 1，Gap 12） |
| A 当前正在执行（左上） | C05 `Icon:"activity", Title:"当前正在执行", Subtitle:"设备实时处理 · 自动推进", BodyScroll:true`；HeaderTools：C09 mini（`打印服务可用/不可用`）+ C09 `Status:"running"`；Body：有任务=任务块 + 客户条 + 元信息条 + C11（`Value:progress, Tone:"auto", Animate:true`）+ 进度头「进度 64%」+ 动作行（C19「完成并取下一项」primary、「优先」top xs、「拦截」block xs）；无任务=C14「暂无正在执行的任务 / 等待自动推进或手动完成当前任务」 |
| B 已接收发货任务（左下） | C05 `Icon:"box", Title:"已接收发货任务", Subtitle:"接口拉取 · 自动生成打印任务"`；HeaderTools：C09 mini（数据源状态）+ C09 `Status:"neutral", Label:"N 单"` + 地址未通过校验时的「演示数据」标记；Body：C16 `Dense:true, HighlightTopRow:true`，列：发货单号/客户名称（权重 1.6，两行式）、发货日期（96）、优先级（58）、接收时间（92）；行点击 → O7 详情（`src="shipments"`）；空态 C14「暂无发货任务」 |
| C 即将执行的打印队列（中列） | C05 `Emphasized:true, Icon:"tasks", Title:"即将执行的打印队列", Subtitle:"触摸行内按钮即可「优先」或「拦截」", Footer=队列操作引导（Compact 隐藏）`；HeaderTools：C09 mini（打印服务状态）+ C09 `Status:"neutral", Label:"N 项待打印"`；Body：C16 `Dense:false`，列：顺序（44）、打印任务/客户名称（权重 1）、状态（64）、操作（128，右对齐）；操作列为 C19「优先」`Kind:"top", Size:"xs"`（首行 `Disabled:true`）与「拦截」`Kind:"block", Size:"xs"`；状态列为 C09（`queued/priority/running` 等） |
| D 统计信息（右上） | C05 `Icon:"activity", Title:"统计信息", Subtitle:"发货 / 打印中 / 待打印 / 已打印", BodyScroll:false`；HeaderTools：C28 `Size:"md", Value:statDate, Clearable:false`；Body：2×2 C10（发货 slate/box、打印中 blue/printer、待打印 amber/tasks、已打印 green/check）；脚注行为统计口径说明（11px `text3`） |
| E 已完成 / 已拦截（右下） | C05 `Icon:"clock", Title:"已完成 / 已拦截", Subtitle:"「重新打印」移回队列", BodyScroll:true`；HeaderTools：C21 `Variant:"chip", Size:"sm"`，选项 all/printed/blocked；Body：C16 `Dense:true`，列：发货单号（权重 1.3）、打印时间（96）、状态（84）、操作（52，右对齐）；操作列 C20 `Icon:"reprint", Kind:"reprint", Size:44`；行点击 → O7（`src="history"`）；空态 C14「暂无记录」 |

```go
// 断点（规格 §6.4 / §6.9）
//  ≤1500：左/右列首行高 242
//  ≤1400：网格 Gap 9；卡片头内边距 9×12、副标题隐藏；表格内边距 7×10；
//          btn-xs 高 38；历史筛选 chip 高 32；日期触发器高 44
// 数据驱动顺序（renderTasks，控制器）：
//  告警条 → 自动状态 → 统计 → 顶栏摘要 → 发货表 → 当前任务 → 队列 → 历史 → 设备摘要 → 刷新查询结果
```

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.4 蓝图整理的**建议构造参数**（`B03TasksOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `CurrentCard` | `*CyCard` | 必填 | A 当前正在执行（C05，含 HeaderTools 与 Body） |
| `ReceivedCard` | `*CyCard` | 必填 | B 已接收发货任务（C05） |
| `QueueCard` | `*CyCard` | 必填 | C 即将执行的打印队列（C05，`Emphasized:true`） |
| `StatsCard` | `*CyCard` | 必填 | D 统计信息（C05） |
| `HistoryCard` | `*CyCard` | 必填 | E 已完成 / 已拦截（C05） |
| `Compact` | `bool` | `false` | 断点 ≤1400：Gap 9、首行高 242；`Medium`（≤1500）首行高 242 由 `Gap` 与行高参数体现 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 视图本身不抛事件：全部交互（行点击、行内按钮、筛选切换、日期触发、完成/优先/拦截）由各卡片内 C 组件的回调直接连到控制器。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `CurrentCard` / `ReceivedCard` / `QueueCard` / `StatsCard` / `HistoryCard` | `*CyCard` | 5 张卡片的组合位（构造注入）；视图只负责将其放入三列网格，不修改卡片内部。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 列宽比例 | 内置（规格 §6.4） | `.92fr : 1.5fr : .92fr`（Wide / Medium / Compact 同） |
| 行高 | `Compact`/`Medium`（建议） | 左/右列首行 256（Wide）；≤1500 时 242；右列行 0 `auto`、行 1 `Weight 1` |
| 断点间距 | `Gap` | 12（Wide/Medium）；Compact 9 |

## 7. 注意事项

- 5 张卡片的数量、归属列与相对位置固定（A7）：左 2 / 中 1 / 右 2；中列队列卡为唯一 `Emphasized` 卡；左列首卡与右列首卡顶对齐等高。
- 队列卡行内「优先」「拦截」按钮必须常驻可见、不依赖滚动（每行高 ≥42）；首行「优先」`Disabled:true`。
- 本页禁止整页滚动：`shell.PageScroll=false`，所有滚动发生在卡片内（C05 `BodyScroll` 或表格滚动）。
- 不要在 B03 内缓存业务数据或直接读 `store`：5 张卡片由控制器构建并持有，数据写入通过子组件 `Set*` 完成。
- 卡片标题 / 副标题与统计四格名称逐字固定（A8）：当前正在执行 / 已接收发货任务 / 即将执行的打印队列 / 统计信息 / 已完成 / 已拦截；统计四格 发货 / 打印中 / 待打印 / 已打印。

## 8. 延伸阅读

- 组件开发文档：[B03-TasksView-开发文档.md](./B03-TasksView-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`index.html` 117–153 行（V1 五卡）；`app.js` `renderTasks`；`styles.css` `.kgrid-tasks` / `.kgrid` / `--top-h`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
