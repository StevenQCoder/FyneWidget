# 组件文档

TriwinFyneWidget 组件库共 43 个组件（35 个 C 组件 + 8 个 B 业务复合视图）。每个组件页含定位、基础用法、构造签名、参数表与 SVG 效果图。

| 编号 | 组件 | 分层 | 说明 |
|---|---|---|---|
| B01 | [LoginView](./B01-LoginView.md) | 07 业务 | 深色渐变全屏登录面板，含二维码登录与演示入口显隐。 |
| B02 | [SelfCheckDialog](./B02-SelfCheckDialog.md) | 07 业务 | 强制/非强制自检弹窗，展示检查项、摘要与接收端配置。 |
| B03 | [TasksView](./B03-TasksView.md) | 07 业务 | 三列任务首页装配：当前任务、已接收、队列、统计与历史卡片。 |
| B04 | [DeviceView](./B04-DeviceView.md) | 07 业务 | 设备信息两列装配：横幅、摘要、身份、耗材与系统信息卡片。 |
| B05 | [SettingsView](./B05-SettingsView.md) | 07 业务 | 三列设置页装配：默认打印机、运行参数、纸张、用户与表单卡片。 |
| B06 | [LogsView](./B06-LogsView.md) | 07 业务 | 单列日志页视图，在接收/打印/操作日志间切换。 |
| B07 | [DetailDialog](./B07-DetailDialog.md) | 07 业务 | 900 宽详情弹窗，按来源映射默认标题并提供长正文滚动。 |
| B08 | [HelpDialog](./B08-HelpDialog.md) | 07 业务 | 两栏帮助弹窗：左侧目录、右侧正文滚动、底部分页器。 |
| C01 | [CyTheme](./C01-CyTheme.md) | 01 基础 | 全局主题对象：颜色令牌、字体与字号、断点与紧凑档位。 |
| C02 | [CyIcon](./C02-CyIcon.md) | 01 基础 | 32 个内置 24×24 线性图标：可调整尺寸、线宽与颜色。 |
| C03 | [CyKioskShell](./C03-CyKioskShell.md) | 02 布局 | 应用根容器：顶栏、告警条占位、主内容区、叠层宿主与全屏登录层。 |
| C04 | [CyRatioGridLayout](./C04-CyRatioGridLayout.md) | 02 布局 | 按权重分配列宽、按固定/权重/内容分配行高的加权网格。 |
| C05 | [CyCard](./C05-CyCard.md) | 02 布局 | 统一卡头、主体与可选底栏，支持强调、渐变与内部滚动。 |
| C06 | [CyDivider](./C06-CyDivider.md) | 02 布局 | 一维装饰分割线：横向/竖向与 1–2px 粗细。 |
| C07 | [CyTopBar](./C07-CyTopBar.md) | 03 导航 | 应用顶部品牌区、时钟与操作按钮，支持自动运行/来源状态与导航角标。 |
| C08 | [CyAutoStatusPill](./C08-CyAutoStatusPill.md) | 03 导航 | 展示手动/无人值守运行状态、最近自动推进时间与点击入口。 |
| C09 | [CyStatusTag](./C09-CyStatusTag.md) | 04 数据展示 | 16 种业务状态标签，支持文案、色调与尺寸切换。 |
| C10 | [CyStatTile](./C10-CyStatTile.md) | 04 数据展示 | 带图标与色调的统计数值磁贴，支持 SetValue 更新。 |
| C11 | [CyProgressBar](./C11-CyProgressBar.md) | 04 数据展示 | 支持主色/完成/警告/错误色调与 450ms 动画的进度条。 |
| C12 | [CyDescriptionGrid](./C12-CyDescriptionGrid.md) | 04 数据展示 | 按列权重排布的描述项网格，支持跨列与等宽数值样式。 |
| C13 | [CyDescriptionList](./C13-CyDescriptionList.md) | 04 数据展示 | kv/boxed/summary/chip 多形态描述列表。 |
| C14 | [CyEmpty](./C14-CyEmpty.md) | 04 数据展示 | 带图标、标题与描述的只读空状态占位。 |
| C15 | [CyAlert](./C15-CyAlert.md) | 04 数据展示 | info/ok/warn/error 多类型提示条，支持摘要与动作按钮。 |
| C16 | [CyDataTable](./C16-CyDataTable.md) | 04 数据展示 | 列宽加权分配的数据表格，支持高亮行、空态与长表告警。 |
| C17 | [CyAvatar](./C17-CyAvatar.md) | 04 数据展示 | 文本首字或图标头像，支持尺寸与主/弱色调。 |
| C18 | [CyQrCode](./C18-CyQrCode.md) | 04 数据展示 | 确定性演示矩阵二维码，支持尺寸、颜色与点击回调。 |
| C19 | [CyButton](./C19-CyButton.md) | 05 交互表单 | primary/ghost/danger 等七种按钮形态。 |
| C20 | [CyIconButton](./C20-CyIconButton.md) | 05 交互表单 | 八种图标按钮样式，支持选中态、角标与禁用态。 |
| C21 | [CyChipGroup](./C21-CyChipGroup.md) | 05 交互表单 | 单值互斥筛选芯片组，支持数量/高度/间距与可选样式。 |
| C22 | [CySegmentedTabs](./C22-CySegmentedTabs.md) | 05 交互表单 | 分段式互斥标签切换，支持 SetValue 与换行布局。 |
| C23 | [CyOptionCardGroup](./C23-CyOptionCardGroup.md) | 05 交互表单 | 可跨列的选项卡片组，支持说明、禁用与选中标记。 |
| C24 | [CyOptionButtonGroup](./C24-CyOptionButtonGroup.md) | 05 交互表单 | 支持图标与多列等宽排布的选项按钮组。 |
| C25 | [CyInput](./C25-CyInput.md) | 05 交互表单 | 带标签、帮助、错误与校验函数的输入框，实现 CyField。 |
| C26 | [CySelect](./C26-CySelect.md) | 05 交互表单 | 带占位与字段错误态的下拉选择，实现 CyField。 |
| C27 | [CySwitch](./C27-CySwitch.md) | 05 交互表单 | 可带动画的开关控件，支持 SetChecked 与字段错误态。 |
| C28 | [CyDateTrigger](./C28-CyDateTrigger.md) | 05 交互表单 | 显示日期值的触发器，支持 sm/md/xs 尺寸与点击打开日历。 |
| C29 | [CyForm](./C29-CyForm.md) | 05 交互表单 | 基于跨列网格的表单容器，支持字段校验汇总与动作栏。 |
| C30 | [CyOverlayHost](./C30-CyOverlayHost.md) | 06 反馈弹层 | 按 Z 序管理页面弹层与遮罩，支持按 ID 移除与遮罩回调。 |
| C31 | [CyDialog](./C31-CyDialog.md) | 06 反馈弹层 | 带头部渐变、主体滚动与页脚操作区的通用弹窗。 |
| C32 | [CyConfirmDialog](./C32-CyConfirmDialog.md) | 06 反馈弹层 | 危险/主色/成功确认弹窗，支持说明、信息行与双按钮。 |
| C33 | [CyChoiceDialog](./C33-CyChoiceDialog.md) | 06 反馈弹层 | 单选选项弹窗，支持图标、选项描述与当前选中标记。 |
| C34 | [CyCalendarPicker](./C34-CyCalendarPicker.md) | 06 反馈弹层 | 周一起始的月历选择器，支持跨月切换、今天/清空与已选状态。 |
| C35 | [CyToastHost](./C35-CyToastHost.md) | 06 反馈弹层 | 右上角堆叠 Message Toast，支持类型、时长、操作按钮。 |
