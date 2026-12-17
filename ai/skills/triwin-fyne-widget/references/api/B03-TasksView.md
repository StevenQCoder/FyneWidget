# B03 TasksView — API 卡片

> 生成自 `ui/b03_tasks_view.go` 的 `B03TasksOptions`。构造：`ui.NewTasksView(ui.B03TasksOptions{...})`。

| 字段 | 类型 | 说明 |
|---|---|---|
| CurrentCard | `*CyCard` | A 当前正在执行（左列 Row0） |
| ReceivedCard | `*CyCard` | B 已接收发货任务（左列 Row1） |
| QueueCard | `*CyCard` | C 即将执行的打印队列（中列，跨满整列） |
| StatsCard | `*CyCard` | D 统计信息（右列 Row0，按内容高） |
| HistoryCard | `*CyCard` | E 已完成 / 已拦截（右列 Row1） |
| Compact | `bool` | ≤1400 断点：Gap 9、首行高 242 |
