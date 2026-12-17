# B06 · LogsView 系统日志页 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B06` |
| 组件名称 | `LogsView`（系统日志页） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Tabs + Table 查询页 | 实现文件 | `ui/b06_logs_view.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B06-LogsView-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

V4 系统日志页（`ActiveView=="logs"`）：单卡满屏（C04 `1fr` 单列）承载 1 张日志卡（C05），卡片头右侧为 C22 分段标签「接收日志 / 打印日志 / 操作日志」；`receive/print` 两个 Tab 的主体为查询区（时间维度、起止日期、快捷范围、搜索行）+ 结果表（C16）；`operation` Tab 的主体为操作日志工具栏（范围、起止日期、类型、计数）+ 结果表。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| V4 系统日志（单卡满屏） | 三 Tab 切换；`receive/print` 为查询表单 + 结果；`operation` 为工具栏 + 结果表 |
| 切 Tab 重置 | 进入 `logs` 与切换 Tab 时：`query.range="all"`、结果重置为全量、关闭 O9；`operation` Tab 不渲染查询表单 |
| 维度与日期弹层 | 点「时间字段」→ O9（C33）选择后触发器文案更新但不触发查询（A20）；点起/止日期 → O10（C34）选中即写字段 |

## 3. 基础用法

```go
logsView := ui.NewB06LogsView(ui.B06LogsOptions{LogsCard: logsCard})
shell.SetContent(logsView) // ActiveView == "logs"；shell.PageScroll = false

// logsCard 由控制器按当前 Tab 装配（规格 §6.7）：
// receive / print → C29 查询区（维度 C28 + 起止 C28 ×2 + 范围 C21 + 搜索 C25 + 按钮 C19）+ 结果 C16 / C14
// operation       → 操作日志工具栏（范围 C21 + 起止 C28 ×2 + 类型 C21 outline）+ 结果 C16 / C14
```

日志卡 `HeaderTools` 为 C22（3 项：`receive` 接收日志 / `print` 打印日志 / `operation` 操作日志，`Value:store.logTab`）；切换 Tab 时控制器关闭时间字段弹层（O9）、重置 `query.range="all"`、`query.src/range` 与查询结果为全量，并重渲染卡片主体（规格 §6.7）。B06 仅做单卡满屏布局，不实现 Tab 切换逻辑。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 卡片头与 Tab（C22） | C05 `Icon:"log", Title:"系统日志", Subtitle:"接收 / 打印 / 操作全量记录 · 支持时间、模糊与扫码查询", HeaderTools=C22`；C22 `MinHeight:40, Items: receive 接收日志 / print 打印日志 / operation 操作日志, Value:store.logTab` → `setLogTab`（3 个 Tab 均在卡头工具区、不换行） |
| receive / print：查询区 | 首行：标签「{接收日志\|打印日志} · 时间维度筛选」+「时间字段」C28 触发器（文案=`QUERY_DIMS` 维度名）→ 打开 O9（C33）；「起始日期」「结束日期」C28 ×2（`Clearable:true`）→ 打开 O10；快捷范围 C21（`today` 今天 / `3d` 近 3 天 / `7d` 近 7 天 / `all` 全部时间）→ `applyRange`（today=0 天、3d=今日−2、7d=今日−6）；搜索行：C25（`Kind:"text", PrefixIcon:"search"`）+ C19「查询」primary+search + C19「模拟扫码」ghost+barcode + C19「重置条件」ghost |
| receive / print：结果区 | C16 `Dense:true`，行可点 → O7 详情；命中数量提示；无结果 C14 `Icon:"search", Title:"未找到匹配记录"` |
| operation：工具栏 | 标题「操作日志 · 时间范围与类型筛选」+ 范围 C21（今天/近 3 天/近 7 天/全部时间）→ `applyOpRange`（写 `opFrom/opTo`）+ 起止 C28 ×2（`Clearable:true`）+ 类型 C21（`all` 全部 / `auto` 自动 / `priority` 优先 / `block` 拦截 / `reprint` 重打 / `printer` 打印机设置 / `auth` 登录退出；`Variant:"outline"`, `Wrap:true`，按 4+4 两行布局）+ 计数「共 N 条记录 · {范围名}」 |
| operation：结果与空态 | C16：操作时间（mono）/ 操作类型（C09 或 op-badge，按 `OP_TYPES.cls`）/ 操作内容（两行：主行描述 + 副行来源）/ 操作人 / 记录编号（mono）；空 C14 `Icon:"log", Title:"暂无操作记录", Description:"执行相关操作后会自动记录在此处。"` |
| 查询逻辑（控制器） | `computeQuery(fromScan)`：扫码仅做四码精确匹配（四码字段清单以规格 §7.4 与 DEMO `computeQuery` 原文为准）；普通查询 = 四码精确 或 客户名称 / 收件人 / 联系方式模糊 + 时间字段区间；「模拟扫码」填入示例码并执行查询（A21） |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.7 蓝图整理的**建议构造参数**（`B06LogsOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `LogsCard` | `*CyCard` | 必填 | 系统日志卡（含 HeaderTools C22 与随 Tab 变化的 Body），由控制器装配并持有引用 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 视图本身不抛事件：Tab 切换（C22）、查询/扫码/重置按钮、维度与日期触发器、分页/行点击等均由卡片内 C 组件回调直连控制器。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `LogsCard` | `*CyCard` | 日志卡片组合位（构造注入）；单卡占满主区。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 列数 | 内置（§6.7） | `Columns:[1fr], Rows:[1fr]` 单列单卡满屏 |
| 卡片间距 | 不适用 | 仅一张卡片，无网格间距 |

## 7. 注意事项

- 三个 Tab 必须位于卡片头工具区、同排且不换行（A19/A32 走查）；查询/操作日志的控件必须在卡片主体内一屏可达。
- Tab 切换后的状态重置由控制器完成：`tabs.SetValue`、关闭 O9、`query.range="all"`、结果重算并重渲染卡片 Body；B06 不缓存查询状态。
- `operation` Tab 渲染工具栏而非查询表单；`receive/print` 使用两套相同的查询区结构，仅文案与 `QUERY_DIMS` 不同。
- 操作日志类型 C21 使用 `Variant:"outline"` 并在父容器按 4+4 两行布局（规格 §5 C21 使用说明），组件自身不自动换行。
- 「模拟扫码」按钮由控制器填入示例码并执行精确查询；本视图不访问扫码硬件。

## 8. 延伸阅读

- 组件开发文档：[B06-LogsView-开发文档.md](./B06-LogsView-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`index.html` V4 日志段；`app.js` `renderLogs` / `setLogTab` / `computeQuery` / `renderOpLogs` / `applyRange` / `applyOpRange`；`styles.css` `.kgrid-logs` / `.q-form` / `.q-result` / `.op-*`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
