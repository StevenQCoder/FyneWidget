# Fyne v2 组件文档（`fyne-components/`）— 总览

> 版本 v1.0 · 2026-12-17 · 基线：[FyneV2-组件需求规格说明书.md](../FyneV2-组件需求规格说明书.md) v1.0（2026-12-17）· Fyne v2.5.x / Go 1.22+ / Ubuntu 22.04 · 15.6" 触摸工控机（1920×1080、1366×768）。

本目录把规格书第 4～6 章的 43 个组件（35 个 `C*` 组件 + 8 个 `B*` 业务复合视图）按**既有分层**展开为两类文档：

| 文档类型 | 面向 | 回答的问题 | 统一结构 |
|---|---|---|---|
| **使用说明** `*-使用说明.md` | 业务/页面开发、评审、测试 | 它是什么、何时用、怎么用、有哪些属性/事件/插槽/方法、能改什么、要注意什么 | 组件定位 → 适用场景 → 基础用法 → 典型用法 → 属性/事件/插槽/方法 → 定制项 → 注意事项 → 延伸阅读 |
| **开发文档** `*-开发文档.md` | 组件开发、测试、架构 | 怎么实现、依赖什么、接口与状态、样式与可访问性、怎么测、怎样算验收通过 | 职责与边界 → 目录结构 → 依赖边界 → 接口设计 → 状态与交互逻辑 → 样式规范 → 可访问性 → 测试用例 → 验收标准 → 待确认与风险 |

> 写作与修订约定见 [00-文档规范与模板.md](./00-文档规范与模板.md)。**后续组件开发严格以本目录文档 + 规格书为唯一依据**；二者不一致时按规格书执行并回改文档（00-规范 §7）。

## 1. 分层导航

| 分层 | 目录 | 编号范围 | 组件数 | 层说明 |
|---|---|---|---|---|
| 01 基础 | [`01-basic/`](./01-basic/README.md) | C01–C02 | 2 | 主题与图标：全应用的视觉与语义底座，不承载业务数据。 |
| 02 布局 | [`02-layout/`](./02-layout/README.md) | C03–C06 | 4 | 外壳、加权网格、卡片与分割线：负责单屏结构、分区与层级。 |
| 03 导航 | [`03-navigation/`](./03-navigation/README.md) | C07–C08 | 2 | 顶栏与自动运行状态胶囊：全局导航、运行指示与自检入口。 |
| 04 数据展示 | [`04-data-display/`](./04-data-display/README.md) | C09–C18 | 10 | 状态标签、统计块、进度条、键值网格/列表、空态、提示条、表格、头像、二维码等只读展示组件。 |
| 05 交互与表单 | [`05-interaction-form/`](./05-interaction-form/README.md) | C19–C29 | 11 | 按钮、选项组、输入框、下拉、开关、日期触发器与表单容器等交互录入组件。 |
| 06 反馈与弹层 | [`06-feedback-overlay/`](./06-feedback-overlay/README.md) | C30–C35 | 6 | 叠层宿主、对话框、确认/选择弹窗、触摸日历与 Toast 通知。 |
| 07 业务复合 | [`07-business/`](./07-business/README.md) | B01–B08 | 8 | 业务复合视图（B 层）：按规格 §6 装配蓝图把 C 组件拼装为完整页面或业务弹层。 |

## 2. 组件索引（43 项）

| 编号 | 组件 | 中文名 | 分层 | Element Plus 对应 | 优先级 | 使用说明 | 开发文档 |
|---|---|---|---|---|---|---|---|
| `C01` | `CyTheme` | 主题 | 01 基础 | `el-config-provider`（ConfigProvider） | P0 | [使用说明](./01-basic/C01-CyTheme-使用说明.md) | [开发文档](./01-basic/C01-CyTheme-开发文档.md) |
| `C02` | `CyIcon` | 矢量图标 | 01 基础 | `el-icon`（Icon） | P0 | [使用说明](./01-basic/C02-CyIcon-使用说明.md) | [开发文档](./01-basic/C02-CyIcon-开发文档.md) |
| `C03` | `CyKioskShell` | 单屏外壳 | 02 布局 | `el-container`（`el-header` + `el-main`）+ 全屏叠层容器 | P0 | [使用说明](./02-layout/C03-CyKioskShell-使用说明.md) | [开发文档](./02-layout/C03-CyKioskShell-开发文档.md) |
| `C04` | `CyRatioGridLayout` | 加权网格布局 | 02 布局 | `el-row` / `el-col`（24 栅格 + `gutter`） | P0 | [使用说明](./02-layout/C04-CyRatioGridLayout-使用说明.md) | [开发文档](./02-layout/C04-CyRatioGridLayout-开发文档.md) |
| `C05` | `CyCard` | 卡片容器 | 02 布局 | `el-card` | P0 | [使用说明](./02-layout/C05-CyCard-使用说明.md) | [开发文档](./02-layout/C05-CyCard-开发文档.md) |
| `C06` | `CyDivider` | 分割线 | 02 布局 | `el-divider` | P0 | [使用说明](./02-layout/C06-CyDivider-使用说明.md) | [开发文档](./02-layout/C06-CyDivider-开发文档.md) |
| `C07` | `CyTopBar` | 顶栏 | 03 导航 | `el-header` + 水平 `el-menu` + `el-badge`（组合） | P0 | [使用说明](./03-navigation/C07-CyTopBar-使用说明.md) | [开发文档](./03-navigation/C07-CyTopBar-开发文档.md) |
| `C08` | `CyAutoStatusPill` | 自动运行状态胶囊 | 03 导航 | `el-tag`（可点击状态标签）+ 状态指示 | P0 | [使用说明](./03-navigation/C08-CyAutoStatusPill-使用说明.md) | [开发文档](./03-navigation/C08-CyAutoStatusPill-开发文档.md) |
| `C09` | `CyStatusTag` | 状态标签 | 04 数据展示 | `el-tag`（`type` / `effect` / `round`） | P0 | [使用说明](./04-data-display/C09-CyStatusTag-使用说明.md) | [开发文档](./04-data-display/C09-CyStatusTag-开发文档.md) |
| `C10` | `CyStatTile` | 统计卡片 | 04 数据展示 | `el-statistic` | P0 | [使用说明](./04-data-display/C10-CyStatTile-使用说明.md) | [开发文档](./04-data-display/C10-CyStatTile-开发文档.md) |
| `C11` | `CyProgressBar` | 进度条 | 04 数据展示 | `el-progress`（`percentage` / `stroke-width` / `color` / `status`） | P0 | [使用说明](./04-data-display/C11-CyProgressBar-使用说明.md) | [开发文档](./04-data-display/C11-CyProgressBar-开发文档.md) |
| `C12` | `CyDescriptionGrid` | 键值网格 | 04 数据展示 | `el-descriptions`（`column` / `border` / `direction`） | P0 | [使用说明](./04-data-display/C12-CyDescriptionGrid-使用说明.md) | [开发文档](./04-data-display/C12-CyDescriptionGrid-开发文档.md) |
| `C13` | `CyDescriptionList` | 键值行列表 | 04 数据展示 | `el-descriptions`（纵向单列）/ 描述清单 | P0 | [使用说明](./04-data-display/C13-CyDescriptionList-使用说明.md) | [开发文档](./04-data-display/C13-CyDescriptionList-开发文档.md) |
| `C14` | `CyEmpty` | 空状态 | 04 数据展示 | `el-empty`（`image` / `description`） | P0 | [使用说明](./04-data-display/C14-CyEmpty-使用说明.md) | [开发文档](./04-data-display/C14-CyEmpty-开发文档.md) |
| `C15` | `CyAlert` | 提示条 | 04 数据展示 | `el-alert`（`type` / `title` / `description` / `show-icon`） | P0 | [使用说明](./04-data-display/C15-CyAlert-使用说明.md) | [开发文档](./04-data-display/C15-CyAlert-开发文档.md) |
| `C16` | `CyDataTable` | 数据表格 | 04 数据展示 | `el-table` + `el-table-column`（含自定义列 / 操作列插槽） | P0 | [使用说明](./04-data-display/C16-CyDataTable-使用说明.md) | [开发文档](./04-data-display/C16-CyDataTable-开发文档.md) |
| `C17` | `CyAvatar` | 文字头像 | 04 数据展示 | `el-avatar` | P0 | [使用说明](./04-data-display/C17-CyAvatar-使用说明.md) | [开发文档](./04-data-display/C17-CyAvatar-开发文档.md) |
| `C18` | `CyQrCode` | 二维码占位图 | 04 数据展示 | 无直接对应组件；等价 `el-image` 承载业务二维码 | P0 | [使用说明](./04-data-display/C18-CyQrCode-使用说明.md) | [开发文档](./04-data-display/C18-CyQrCode-开发文档.md) |
| `C19` | `CyButton` | 文字按钮 | 05 交互与表单 | `el-button`（`type` / `size` / `plain` / `disabled` / `icon`） | P0 | [使用说明](./05-interaction-form/C19-CyButton-使用说明.md) | [开发文档](./05-interaction-form/C19-CyButton-开发文档.md) |
| `C20` | `CyIconButton` | 图标按钮 | 05 交互与表单 | `el-button`（`circle` / `icon`）+ `el-badge`（`value` / `hidden`） | P0 | [使用说明](./05-interaction-form/C20-CyIconButton-使用说明.md) | [开发文档](./05-interaction-form/C20-CyIconButton-开发文档.md) |
| `C21` | `CyChipGroup` | 单选筛选胶囊组 | 05 交互与表单 | `el-radio-group` + `el-radio-button`（等价 `el-check-tag`） | P0 | [使用说明](./05-interaction-form/C21-CyChipGroup-使用说明.md) | [开发文档](./05-interaction-form/C21-CyChipGroup-开发文档.md) |
| `C22` | `CySegmentedTabs` | 分段标签页 | 05 交互与表单 | `el-tabs` / `el-segmented` | P0 | [使用说明](./05-interaction-form/C22-CySegmentedTabs-使用说明.md) | [开发文档](./05-interaction-form/C22-CySegmentedTabs-开发文档.md) |
| `C23` | `CyOptionCardGroup` | 大选项卡组 | 05 交互与表单 | `el-radio-group` + `el-radio`（`border` / `disabled`）+ 卡片式自定义内容 | P0 | [使用说明](./05-interaction-form/C23-CyOptionCardGroup-使用说明.md) | [开发文档](./05-interaction-form/C23-CyOptionCardGroup-开发文档.md) |
| `C24` | `CyOptionButtonGroup` | 选项按钮组 | 05 交互与表单 | `el-radio-group` + `el-radio-button` | P0 | [使用说明](./05-interaction-form/C24-CyOptionButtonGroup-使用说明.md) | [开发文档](./05-interaction-form/C24-CyOptionButtonGroup-开发文档.md) |
| `C25` | `CyInput` | 输入框 | 05 交互与表单 | `el-input`（`type` / `placeholder` / `disabled` / `prefix-icon`）+ `el-input-number`（`min` / `max`）+ `el-form-item`（`label` / `required` / `help` / `error`） | P0 | [使用说明](./05-interaction-form/C25-CyInput-使用说明.md) | [开发文档](./05-interaction-form/C25-CyInput-开发文档.md) |
| `C26` | `CySelect` | 下拉选择 | 05 交互与表单 | `el-select` + `el-option`（`placeholder` / `disabled`） | P0 | [使用说明](./05-interaction-form/C26-CySelect-使用说明.md) | [开发文档](./05-interaction-form/C26-CySelect-开发文档.md) |
| `C27` | `CySwitch` | 开关 | 05 交互与表单 | `el-switch`（`v-model` / `active-text` / `inactive-text` / `active-color` / `inactive-color`） | P0 | [使用说明](./05-interaction-form/C27-CySwitch-使用说明.md) | [开发文档](./05-interaction-form/C27-CySwitch-开发文档.md) |
| `C28` | `CyDateTrigger` | 日期触发器 | 05 交互与表单 | `el-date-picker` 的输入触发框（只读显示 + 图标） | P0 | [使用说明](./05-interaction-form/C28-CyDateTrigger-使用说明.md) | [开发文档](./05-interaction-form/C28-CyDateTrigger-开发文档.md) |
| `C29` | `CyForm` | 表单容器 | 05 交互与表单 | `el-form`（`model` / `rules` / `label-position="top"`）+ `el-form-item`（`prop` / `required` / `error`） | P0 | [使用说明](./05-interaction-form/C29-CyForm-使用说明.md) | [开发文档](./05-interaction-form/C29-CyForm-开发文档.md) |
| `C30` | `CyOverlayHost` | 弹层宿主 | 06 反馈与弹层 | `el-dialog` 的 `modal` / `append-to-body` / `close-on-click-modal` 与 `z-index` 管理机制 | P0 | [使用说明](./06-feedback-overlay/C30-CyOverlayHost-使用说明.md) | [开发文档](./06-feedback-overlay/C30-CyOverlayHost-开发文档.md) |
| `C31` | `CyDialog` | 通用对话框 | 06 反馈与弹层 | `el-dialog`（`title` / `width` / `show-close` / `close-on-click-modal` / `destroy-on-close`）+ `header` / `footer` 插槽 | P0 | [使用说明](./06-feedback-overlay/C31-CyDialog-使用说明.md) | [开发文档](./06-feedback-overlay/C31-CyDialog-开发文档.md) |
| `C32` | `CyConfirmDialog` | 二次确认 / 通知弹窗 | 06 反馈与弹层 | `el-message-box`（`type` / `title` / `message` / `confirmButtonText` / `cancelButtonText` / `showCancelButton`）+ `el-dialog` 内容插槽 | P0 | [使用说明](./06-feedback-overlay/C32-CyConfirmDialog-使用说明.md) | [开发文档](./06-feedback-overlay/C32-CyConfirmDialog-开发文档.md) |
| `C33` | `CyChoiceDialog` | 选项选择弹窗 | 06 反馈与弹层 | `el-radio-group`（纵向）+ `el-dialog` 组合（替代触摸端过小的 `el-select` 下拉） | P0 | [使用说明](./06-feedback-overlay/C33-CyChoiceDialog-使用说明.md) | [开发文档](./06-feedback-overlay/C33-CyChoiceDialog-开发文档.md) |
| `C34` | `CyCalendarPicker` | 触摸日历弹层 | 06 反馈与弹层 | `el-date-picker`（`type="date"` / `value-format="YYYY-MM-DD"` / `clearable`），无原生控件、按 DEMO 42 格触摸日历自绘 | P0 | [使用说明](./06-feedback-overlay/C34-CyCalendarPicker-使用说明.md) | [开发文档](./06-feedback-overlay/C34-CyCalendarPicker-开发文档.md) |
| `C35` | `CyToastHost` | Toast 提示宿主 | 06 反馈与弹层 | `ElNotification`（`title` / `message` / `type` / `duration` / `position: top-right` / `showClose`）+ 操作按钮插槽（业务扩展） | P0 | [使用说明](./06-feedback-overlay/C35-CyToastHost-使用说明.md) | [开发文档](./06-feedback-overlay/C35-CyToastHost-开发文档.md) |
| `B01` | `LoginView` | 登录层 | 07 业务复合 | Form 页 + Image（登录页参考） | P0 | [使用说明](./07-business/B01-LoginView-使用说明.md) | [开发文档](./07-business/B01-LoginView-开发文档.md) |
| `B02` | `SelfCheckDialog` | 登录自检弹层 | 07 业务复合 | Dialog + Descriptions | P0 | [使用说明](./07-business/B02-SelfCheckDialog-使用说明.md) | [开发文档](./07-business/B02-SelfCheckDialog-开发文档.md) |
| `B03` | `TasksView` | 打印任务页 | 07 业务复合 | Dashboard | P0 | [使用说明](./07-business/B03-TasksView-使用说明.md) | [开发文档](./07-business/B03-TasksView-开发文档.md) |
| `B04` | `DeviceView` | 设备状态页 | 07 业务复合 | Descriptions 页 | P1 | [使用说明](./07-business/B04-DeviceView-使用说明.md) | [开发文档](./07-business/B04-DeviceView-开发文档.md) |
| `B05` | `SettingsView` | 系统设置页 | 07 业务复合 | Form 页 + Tabs | P1 | [使用说明](./07-business/B05-SettingsView-使用说明.md) | [开发文档](./07-business/B05-SettingsView-开发文档.md) |
| `B06` | `LogsView` | 系统日志页 | 07 业务复合 | Tabs + Table 查询页 | P1 | [使用说明](./07-business/B06-LogsView-使用说明.md) | [开发文档](./07-business/B06-LogsView-开发文档.md) |
| `B07` | `DetailDialog` | 单条数据详情弹层 | 07 业务复合 | Descriptions in Dialog | P0 | [使用说明](./07-business/B07-DetailDialog-使用说明.md) | [开发文档](./07-business/B07-DetailDialog-开发文档.md) |
| `B08` | `HelpDialog` | 应用程序帮助弹层 | 07 业务复合 | Tabs/Drawer 文档 | P0 | [使用说明](./07-business/B08-HelpDialog-使用说明.md) | [开发文档](./07-business/B08-HelpDialog-开发文档.md) |

## 3. 命名与书写约定（摘要）

- **接口写法统一**：构造函数一律 `ui.NewCy<Name>(o ui.Cy<Name>Options) *Cy<Name>` 或 `NewCy<Name>(o Cy<Name>Options)`（同包写法，附录 A 口径）；枚举以字符串字面量传入（如 `Kind:"primary"`、`Size:"lg"`）。
- **命名归一化（TBD-01）**：规格 §5「使用说明」行的简写（如 `cy.NewCard(cy.CardOptions{…})`、`ProgressOpts`、`cy.NewDivider("vertical", 18, barLine)`）在本目录统一为附录 A 写法（`CyCardOptions` / `CyProgressBarOptions` / `NewCyDivider(vertical, thickness)`）；仅统一命名与参数位置，未新增能力。TBD-01 已确认，结论见 [00-文档规范与模板.md](./00-文档规范与模板.md) §9.1。
- **插槽**：Fyne 无插槽，文档中的「插槽（组合位）」指 `Options` 中类型为 `fyne.CanvasObject` 的字段（`Body` / `Footer` / `HeaderTools` / `Content` 等）。
- **未冻结接口**：B 层构造、C21–C24 构造、以及规格 §5 提到但附录 A 未冻结的 `Set*` 方法，文中一律带 `【待确认】`；实现前须先补录附录 A。
- **不虚构能力**：凡 Fyne v2.5 原生不具备的能力（模态、Toast、Switch、日历、富行表格等）均按规格 §1.5 的自定义/组合路径书写，文档不出现 DOM/CSS/JS 专属 API。

## 4. 待确认清单（已确认，结论见规范 §9）

> 全局 6 项与各组件共 112 项组件级待确认已于 2026-12-17 逐项确认，结论见 [00-文档规范与模板.md](./00-文档规范与模板.md) §9（机器可读登记：`_tools/confirmations.py`）。下表保留原始登记；「当前处理」即确认结论，规格书同步与文档重生成时按 §9 关闭文内 `【待确认】` 标注。

| 编号 | 事项 | 影响 | 当前处理 | 状态 |
|---|---|---|---|---|
| TBD-01 | 命名归一化最终确认（§5 简写 → 附录 A 写法；C21–C24 等未列构造、`Options` 类型名补录附录 A） | 所有组件接口签名 | 本目录已统一写法并在相关开发文档 §10 逐项标注 | 已确认（§9.1） |
| TBD-02 | Go 包路径（如 `internal/ui` 或 `pkg/ui`）与模块名；共享基元文件名 | 目录结构、import 路径 | 文档写「`<包根>/`，包名 `ui`」 | 已确认（§9.1） |
| TBD-03 | 规格 §5 提到但附录 A 未冻结的方法签名（`SetTitle`、`SetState`、`SetValue`、`SetRows` 等） | 组件动态更新 API | 文档标注 `规格 §5 已列出；签名待冻结【待确认】`；无 setter 的组件默认重建/`Refresh()` | 已确认（§9.1） |
| TBD-04 | 图标资源（32 个 SVG）与字体的 `go:embed` 文件组织、字体子集范围（规格 Q2） | C01/C02 构建体积与许可 | 文档不写死资源路径，仅声明「go:embed，名称实现阶段确定」 | 已确认（§9.1） |
| TBD-05 | B 层 8 个复合视图的对外 Go 接口（构造函数名/选项字段/回调命名） | B01–B08 集成方式 | 文档给出按 §6 蓝图的建议签名，逐篇标注【待确认】 | 已确认（§9.1） |
| TBD-06 | 规格 Q1–Q6（真实后端接入、字体与 OFL 合规、日志分页、工控机 OpenGL 帧率、是否新增断点、演示入口是否隐藏） | 范围/合规/性能 | 沿用规格 §7.5 结论；组件层不依赖未就绪能力 | 已确认（§9.1） |

> 以上待确认项均已确认（见 [00-文档规范与模板.md](./00-文档规范与模板.md) §9）。后续按流程同步规格书附录 A 与 §5/§6 文案，再改 `_tools/data_*.py` 并重新生成本目录（`python3 _tools/gen.py`），最后跑自检（`python3 _tools/check.py`）。

## 5. 文档统计与维护

- 组件：43 个（C 层 35 个 + B 层 8 个）；文档：86 篇组件文档 + 1 篇规范 + 1 篇总览 + 7 篇分层索引。
- 生成方式：`python3 _tools/gen.py`（数据在 `_tools/data_*.py`，参数表等原文实时取自规格书 §5）。修改文档请改数据/模板后重新生成，不手改生成物。
- 自检：`python3 _tools/check.py` 校验文件齐全、互链可达、无残留占位、表格列数一致。
