# -*- coding: utf-8 -*-
"""待确认事项确认结论登记（2026-12-17）。

本文件是「所有待确认事项 → 最终结论」的机器可读单一登记处：
- GLOBAL：全局待确认项（对应 README §4 的 TBD-01–TBD-06）；
- AUTO：自动标记类事项（未列入附录 A 的构造、无 setter、B 层接口、包路径/资源）；
- CONFIRMED：组件级待确认项（与 data_*.py 的 tbd 列表逐项同序、一一对应）。

00-文档规范与模板.md §9 由本文件渲染生成；后续修改结论只改本文件并重生成 §9，
禁止只改生成后的 Markdown。
"""

GLOBAL = [
    ('TBD-01', '命名归一化最终确认（§5 简写 → 附录 A 写法；C21–C24 等未列构造、`Options` 类型名补录附录 A）',
     '确认。全部 §5 简写统一为附录 A 写法，只归一命名与参数位置、不新增能力；'
     'C21–C24、C33 构造按 `NewCy<Name>(o Cy<Name>Options) *Cy<Name>` 冻结；'
     'C32 选项类型名由 `CyConfirmOptions` 更名为 `CyConfirmDialogOptions`（尚未实现，无兼容包袱）。'),
    ('TBD-02', 'Go 包路径（如 `internal/ui` 或 `pkg/ui`）与模块名；共享基元文件名',
     '确认。模块为 `github.com/triwin/TriwinFyneWidget`，43 组件统一落在仓库根 `ui/` 包（导入路径 '
     '`github.com/triwin/TriwinFyneWidget/ui`，包名 `ui`）；共享基元文件固定为 `ui/cy_primitives.go`、'
     '`ui/cy_span_grid.go`、`ui/cy_cfg_block.go`；现有 `widget/*` 与 `theme` 为 v0.x 存量，保持不动、不与 `ui` 混用。'),
    ('TBD-03', '规格 §5 提到但附录 A 未冻结的方法签名（`SetTitle`、`SetState`、`SetValue`、`SetRows` 等）',
     '确认。全部按 §9.3 组件清单中给出的签名冻结并在规格附录 A 补录；无 setter 组件（C14、C18、C20、C21、'
     'C23、C24、C32、C33）不新增 setter，统一由控制器重建实例或调用 `Refresh()`。'),
    ('TBD-04', '图标资源（32 个 SVG）与字体的 `go:embed` 文件组织、字体子集范围（规格 Q2）',
     '确认。图标放 `ui/assets/icons/`（32 个 24×24 SVG、默认线宽 1.8），字体放 `ui/assets/fonts/`'
     '（Noto Sans SC Regular/Bold + Mono 子集，附 OFL 许可文件），由 `ui/cy_assets.go` 以 `//go:embed` 嵌入，'
     '不拆子包；未知图标名回退 `info` 并记调试日志。'),
    ('TBD-05', 'B 层 8 个复合视图的对外 Go 接口（构造函数名/选项字段/回调命名）',
     '确认。B01–B08 以各开发文档 §4 的建议签名（构造、Options、回调）为冻结基线，唯一调整：'
     '`B01LoginOptions` 增加 `HideDemoEntry bool`（默认 false 显示演示入口，正式环境传 true 隐藏）；'
     '规格附录 A 按本清单补录。'),
    ('TBD-06', '规格 Q1–Q6（真实后端接入、字体与 OFL 合规、日志分页、工控机 OpenGL 帧率、是否新增断点、'
     '演示入口是否隐藏）',
     '确认。Q1 组件层不接后端，仅通过构造参数/回调注入；Q2 采用 Noto Sans SC 子集 + OFL 许可随包分发；'
     'Q3 表格只告警不截断，分页另立需求；Q4 以 1920×1080 与 1366×768 下交互/滚动平均 ≥30fps 为验收基线；'
     'Q5 不新增断点（沿用 1400/1500 两界与 Compact/Medium/Wide 三档）；Q6 由 B01 `HideDemoEntry` 控制隐藏。'),
]

AUTO = [
    ('CONF-AUTO-01', '未列入附录 A 的构造函数（C04、C21–C24）',
     '确认统一按 `NewCy<Name>(o Cy<Name>Options) *Cy<Name>` 冻结：`NewCyRatioGridLayout(o CyRatioGridLayoutOptions) *CyRatioGridLayout`、'
     '`NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup`、`NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs`、'
     '`NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup`、`NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup`；补录附录 A。'),
    ('CONF-AUTO-02', '无 setter 组件（C14、C18、C20、C21、C23、C24、C32、C33）',
     '确认不新增 setter；动态数据由控制器重建实例或调用 `Refresh()` 刷新。'),
    ('CONF-AUTO-03', 'B 层对外 Go 接口未冻结（B01–B08）',
     '确认以各开发文档 §4 的建议签名为冻结基线（B01 增加 `HideDemoEntry bool`），规格附录 A 补录后即视为冻结。'),
    ('CONF-AUTO-04', 'Go 包路径、模块名与共享基元文件名',
     '确认见 TBD-02：仓库根 `ui/` 包（`github.com/triwin/TriwinFyneWidget/ui`），共享基元文件 '
     '`ui/cy_primitives.go`、`ui/cy_span_grid.go`、`ui/cy_cfg_block.go`。'),
    ('CONF-AUTO-05', '图标/字体资源嵌入与未知图标回退',
     '确认见 TBD-04 与 C02：`ui/cy_assets.go` + `ui/assets/icons/` + `ui/assets/fonts/`；未知图标名回退 `info` 并记调试日志。'),
    ('CONF-AUTO-06', '规格书原件缺失',
     '已关闭：`FyneV2-组件需求规格说明书.md`（v1.0，2026-12-17）已补回仓库根；`gen.py` 按仓库根探测规格书成功，'
     '`gen.py` 与 `check.py`（含链接可达性）已通过。'),
]

CONFIRMED = {
    'C01': [
        '本期不支持运行时热切换主题，仅启动时 `SetTheme` 一次；热切换另立需求。',
        '冻结 `SetCompact(compact bool)` 为主题方法，由控制器在 C04 `OnBreakpoint` 回调中调用；补录附录 A。',
    ],
    'C02': [
        '`go:embed` 组织见 TBD-04；图标固定 32 个 24×24 SVG、默认线宽 1.8，全部由 `ui/cy_assets.go` 嵌入。',
        '表外图标名统一回退 `info` 并输出调试日志，不渲染空白。',
    ],
    'C03': [
        '冻结 `SetAlertVisible(visible bool)`，补录附录 A。',
        '登录层采用外壳 Stack 顶层（z500）+ 全屏 Tappable 的层序方案（`LoginLayer`），不采用整体替换内容。',
    ],
    'C05': [
        '`Title`、`Subtitle`、`Icon`、`HeaderTools` 全空时不绘制卡头，否则绘制。',
        '设备页横幅卡与详情分区复用 C05（依赖上条隐藏规则）。',
    ],
    'C06': [
        '不扩展构造签名；保持附录 A `NewCyDivider(vertical bool, thickness float32)`，'
        '`Length=0` 撑满、`Color=nil` 取 border。',
    ],
    'C07': [
        '冻结 `CyTopBarState{AutoRun bool; LastAutoAt, SourceText, SourceTone, PrinterText, ActiveView string; NavBadge map[string]int}`。',
        '冻结 `SetState(s CyTopBarState)` 与 `SetClockText(text string)`，补录附录 A。',
    ],
    'C08': [
        '冻结 `SetState(running bool, lastAutoAt string)`，补录附录 A。',
        '不新增「部分不可用但自动运行」独立视觉态；复用绿色运行态，可用性详情由 `check-open` 弹层展示。',
    ],
    'C09': [
        '保留附录 A 构造 `NewCyStatusTag(status string)`；冻结运行时方法 `SetStatus(status string)`、'
        '`SetLabel(label string)`、`SetTone(tone string)`、`SetSize(size string)`，补录附录 A。',
    ],
    'C10': [
        '冻结 `SetValue(v string)`；不接受数值重载，数值展示由调用方格式化。',
    ],
    'C11': [
        '`Animate` 默认 `true`；冻结 `SetValue(v float32)`，补录附录 A。',
    ],
    'C12': [
        '冻结 `DescItem{Label, Value string; Mono bool; Span int; Tone string}` 与 `SetItems(items []DescItem)`，补录附录 A。',
    ],
    'C13': [
        '`RowPadding` 冻结为单值 `float32`（上下同值，默认值按 §5 参数表）；类型统一复用 `KVRow`，'
        '冻结 `SetRows(rows []KVRow)`，补录附录 A。',
    ],
    'C14': [
        '第 ⑥ 组「未查询到匹配记录」完整说明文案按规格 §5 C14 原文逐字实现，由测试逐字核对（含扫码查询说明）。',
    ],
    'C15': [
        '冻结 `AlertAction{Label string; OnTapped func()}`、`AlertData{Type, Title, Description, Summary, Icon string; Actions []AlertAction}` '
        '与 `SetAlert(data AlertData)`，补录附录 A。',
        '`info` 型仅实现配色与渲染，不设业务实例、不参与验收（规格 L4 本期无实例）。',
    ],
    'C16': [
        '冻结 `TableColumn{Key, Title string; Width, Weight float32; Align, HeaderAlign string}`、'
        '`TableRow{ID string; Cells map[string]fyne.CanvasObject; Highlight bool}` 与 `SetRows(rows []TableRow)`，补录附录 A。',
        '行数超限仅告警并全量渲染，不截断；分页另立需求（Q3）。',
    ],
    'C17': [
        '组件内部取 `avatar` 首个 rune 并转大写；调用方可直接传单字。',
    ],
    'C18': [
        '`Matrix` 固定 `[][]bool`（规模 21–33 格），真实认证接口按 Q1 另立协议，不在组件内解析。',
        '不新增 `A11yLabel` 参数，读屏语义由上下文文本承担。',
    ],
    'C19': [
        '冻结 `SetText(s string)`、`SetDisabled(b bool)`，补录附录 A。',
        '冻结 `CyButtonOptions{Text, Icon, Kind, Size string; Radius, Disabled float32/bool; A11yLabel string; OnTapped func()}`'
        '（字段名与类型按 §5 参数表逐行一致），补录附录 A。',
    ],
    'C20': [
        '`Kind` 枚举冻结为 8 值并含 `logout`，同步回填规格 §5 参数表。',
        '不新增原地更新方法；队列数/选中态变化由控制器重建按钮或工具区。',
        '冻结 `CyIconButtonOptions` 字段与 §5 参数表同名：`Icon, Kind, Size string; IconSize float32; Selected bool; '
        'Badge int; Disabled bool; A11yLabel string; OnTapped func()`，补录附录 A。',
    ],
    'C21': [
        '冻结 `NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup`，补录附录 A。',
        '把 `Variant`（默认 `"chip"`）与 `Wrap`（默认 `false`）补入 §5 参数表并按默认值实现。',
        '不新增 `SetValue`；切换由控制器重建实例。',
    ],
    'C22': [
        '冻结 `NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs`，补录附录 A。',
        '冻结 `SetValue(value string)`，补录附录 A。',
    ],
    'C23': [
        '冻结 `NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup`，补录附录 A。',
        '冻结 `OptionCard{Value, Label, Note, CompactNote string; Disabled bool; DisabledBadge string}`，补录附录 A。',
        '不新增 setter；`Value/Items` 更新由控制器重建实例。',
    ],
    'C24': [
        '冻结 `NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup`，补录附录 A。',
        '冻结 `OptionItem{Value, Label, Icon, ActiveIcon string}`；`Icon/ActiveIcon` 为空时不预留图标宽度与间距。',
        '不新增 setter；`Value/Options/Columns` 更新由控制器重建实例。',
    ],
    'C25': [
        '`CyInputOptions` 增加 `Error string` 与 `ValidateFn func(value string) error`；运行时保留 `SetError(msg string)` / `ClearError()`，补录附录 A。',
        '`Min`/`Max` 统一为 `float64`（以附录 A 为准修正 §5 参数表），二者保持一致后再编码。',
        '组件默认 `Min=0, Max=0` 表示不限制；仅当 `Min>0` / `Max>0` 时分别做下限/上限校验，业务限制值（间隔 5/600、超时 1/60）由调用方传入。',
        '`OnChanged` 触发时默认自动清除当前错误；不新增开关参数。',
    ],
    'C26': [
        '冻结 `CySelectOptions` 字段与 §5 参数表同名：`Key, Label string; Options []SelectOption; Value, Placeholder string; '
        'Disabled bool; MinHeight float32; OnChanged func(value string)`，补录附录 A。',
        '按附录 A `CyField` 接口实现 `FieldKey() string`、`CanvasObject() fyne.CanvasObject`、`Validate() error`、`SetError(msg string)`、`ClearError()` 并冻结方法表。',
        '不新增 `SetValue`/`SetDisabled`；更新由控制器重建实例。',
        '冻结 `SelectOption{Value, Label string}`，补录附录 A。',
    ],
    'C27': [
        '冻结 `CySwitchOptions` 字段与 §5 参数表同名：`Key string; Checked bool; Label string; TrackWidth, TrackHeight float32; '
        'Animate, Disabled bool; OnChanged func(checked bool)`，补录附录 A。',
        '冻结 `SetChecked(checked bool)`，补录附录 A。',
        '按 `CyField` 接口实现并冻结方法表；不实现 `CyValueField` 的 `SetValue/Value`，控制器直接读取 `Checked`。',
    ],
    'C28': [
        '冻结 `CyDateTriggerOptions{Value, Placeholder, Size string; Width float32; OnTapped func()}`，补录附录 A。',
        '冻结 `SetValue(date string)`，补录附录 A。',
        '下拉指示使用 C02 清单内 `caret` 图标（16px / xs 14px；需要向下时在组件内旋转 180°），不扩充 C02 图标清单。',
    ],
    'C29': [
        '冻结 `CyFormOptions{Fields []FormField; Columns int; ColumnGap, RowGap float32; Actions []fyne.CanvasObject; '
        'ActionsAlign string; Padding [4]float32; ShowErrorSummary bool; OnSubmit func()}`，补录附录 A。',
        '冻结 `AddField(f CyField, wide bool)`、`Validate() bool`、`Submit()`、`ClearErrors()`、`SetFieldError(key, msg string)`，补录附录 A。',
        '校验策略统一为：先 `ClearErrors()` 全量清除 → 按 `Fields` 顺序逐字段 `Validate()` 并对全部失败字段 `SetError`，'
        '记录首个失败字段用于聚焦/滚动 → `Validate()` 返回是否全部通过 → 仅在全部通过时调用 `OnSubmit`；`ShowErrorSummary` 汇总全部错误。',
        '`ColumnGap` 默认 14；设置页由调用方显式传 `ColumnGap:16` 复现 DEMO，不改默认值。',
        '冻结 `FormField{Field CyField; Wide bool}`；`Actions` 中的 `nil` 仅在 `ActionsAlign:"between"` 时生成权重 1 的弹性空白。',
    ],
    'C30': [
        '采用 Options 化构造 `NewCyOverlayHost(o CyOverlayHostOptions) *CyOverlayHost`，`CyOverlayHostOptions{MaxWidthRatio, MaxHeightRatio float32}` '
        '零值回退 0.94，合法范围 0.5–1.0；补录附录 A。',
        '`Refresh()` 按 `widget.BaseWidget` 约定覆写，不单列附录 A。',
        '层叠常量统一以附录 A `Z*` 常量为准（如 `ZToast=150`），§6.1 中旧写法 `OverlayZToast(150)` 更正为 `ZToast`。',
    ],
    'C31': [
        '冻结 `SetTitle(string)`、`SetSubtitle(string)`、`SetBody(fyne.CanvasObject)`、`SetFooter(fyne.CanvasObject)`、`Close()`，补录附录 A。',
        '冻结 `CyDialogOptions` 字段与 §5 参数表同名；`BodyPadding`/`Padding` 类型为 `[4]float32`，顺序为上/右/下/左。',
        '`MaskClosable` 的取交集由控制器组装 `OverlayLayer` 时执行；组件只持有字段，不监听遮罩。',
        '1px 边框按「圆角白底 + 最外层 1px 描边叠放」实现，属规格 §1.5 允许的近似的视觉走查项。',
    ],
    'C32': [
        '选项类型名统一更名为 `CyConfirmDialogOptions`（替换附录 A 的 `CyConfirmOptions`，不做别名）。',
        '不引入 `Tips []TipBlock`；保持单 `Tip`/`TipTone`，多条提示由控制器合并进主 `Tip`。',
        '`IconTone` 只接受 `danger / primary / success`；§6.8 的 `"err"` 更正为 `danger`，不设别名容错。',
        '`KVRow` 与 C13 共用 `KVRow{Label, Value string; Mono bool}`；`TipBlock` 不实现。',
        '`Tip` 文案中 `{icon alert?}` 视为说明性占位而非富文本标记：删除占位文本，由 `warn` 提示条自带 alert 图标。',
    ],
    'C33': [
        '冻结 `NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog`，补录附录 A。',
        '冻结 `ChoiceOption{Value, Label string}`，补录附录 A。',
        '不新增 setter；每次打开由控制器重建弹窗实例。',
        '图标色调固定为内部常量 `primary`，不新增参数。',
    ],
    'C34': [
        '冻结 `CyCalendarOptions{Title, Subtitle, Value, Today string; Clearable bool; Width float32; OnSelect func(date string); '
        'OnClear func(); OnClose func()}` 与 `SetView(year, month int)`，补录附录 A。',
        '`Title`/`Subtitle` 由控制器按规格 §2.4.10 目标配置表传入，组件不内置文案表。',
        '底部按钮顺序与样式固定：今天（ghost + `calendar` 图标）、清空（ghost，仅 `Clearable` 时显示）、关闭（primary）；清空/关闭无图标。',
        '点击跨月格仅触发回调，不跳月、不改内部 `viewYear/viewMonth`；展示月仅在 `Value` 或 `SetView` 变化时更新。',
    ],
    'C35': [
        '冻结 `Show(t Toast)`、`Dismiss(id string)`、`Clear()`、`Count() int`，补录附录 A。',
        '冻结 `CyToastHostOptions{Width, Top, Right, Gap float32; DefaultDuration, ActionDuration int; MaxVisible int}`、'
        '`Toast{Type, Title, Desc string; Action *ToastAction; Duration int; ID string}`、`ToastAction{Label string; OnTapped func()}`，补录附录 A。',
        '未传 `ID` 时按进程内自增生成 `toast-<n>`（n≥1）；显式 `ID` 原样保留；重复 `ID` 作为新卡片并存，`Dismiss(id)` 移除全部同 ID 卡片。',
        '富文本解析抽为同包共享解析器 `cyRichText`，按组件配置标记集：C35 支持 `{b}/{code}/{br}`，C32 支持 `{b}/{br}`。',
        '支持显式 `ID`：点击操作按钮先移除卡片再调用 `OnTapped`；控制器可保存传入的显式 `ID` 并调用 `Dismiss(id)` 主动关闭。',
    ],
    'B01': [
        '采用开发文档 §4 建议签名 `B01LoginOptions` / `NewB01LoginView`，并增加 `HideDemoEntry bool`（默认 false 显示「直接进入」，正式环境传 true 隐藏）。',
        '演示入口由 `HideDemoEntry` 控制显隐，不改变视图结构与文案。',
        '二维码演示矩阵由控制器作为 C18 `Matrix` 传入，视图只负责摆放、不生成矩阵。',
    ],
    'B02': [
        '采用开发文档 §4 建议签名（`B02SelfCheckOptions`、`CheckItem`、`NewB02SelfCheckDialog`）。',
        '`CheckItem.Note` 与 `Summary` 原文由控制器按 DEMO 自检清单传入，逐字核对纳入 A24 走查。',
        'Footer 固定为「重新自检 + 主按钮」，再次打开时主按钮文案为「关闭」；X 与遮罩走 `OnClose`，不另加独立「关闭」按钮。',
    ],
    'B03': [
        '采用开发文档 §4 建议签名，视图接收 5 个 `*CyCard`，卡片由控制器构造并注入。',
        '`QueueCard` 的 Footer 引导文案与「演示数据」标记由控制器按 `#queueFoot` 原文传入，B03 只负责装配。',
        '左列首行 `Fixed 256/242`、右列 `auto` 按 §6.4 数值实现；两列首行齐平纳入视觉走查。',
    ],
    'B04': [
        '采用开发文档 §4 建议签名（`B04DeviceOptions`、`NewB04DeviceView`）。',
        '不新增 `SetSections`；系统信息刷新由控制器调用 C05 冻结方法 `SetBody(newBody)` 替换内容（保留卡片外壳，不重建）。',
        '横幅卡隐藏卡头沿用 C05 约定：`Header`/`HeaderTools` 为空（nil）即不绘制卡头。',
    ],
    'B05': [
        '采用开发文档 §4 建议签名（`B05SettingsOptions`、`NewB05SettingsView`）。',
        '纸张卡「联数类型」取 C24 `Columns:3, MinHeight:44`（3 列×2 行）；不支持 6 列并排，不扩展 C24 上限。',
        '`CfgBlock` 共享构造落 `ui/cy_cfg_block.go`（`newCfgBlock`），由 B02 与 B05 的控制器装配处共同调用。',
        '默认打印机设备卡按 C12 `Columns:2` 自动换行 3 行（2 列×3 行），与 DEMO 视觉走查确认。',
    ],
    'B06': [
        '采用开发文档 §4 建议签名（`B06LogsOptions`、`NewB06LogsView`），保持仅持 `*CyCard`。',
        '切换 Tab 时由控制器调用 C05 冻结方法 `SetBody(newBody)` 更新日志卡主体，不重建卡片外壳。',
        '操作日志类型选项由控制器按 DEMO 常量传入 C21（上限 8 项，父容器按 4+4 两行布局）；B06 不硬编码业务选项名称。',
    ],
    'B07': [
        '采用开发文档 §4 建议签名（`B07DetailOptions`、`NewB07DetailDialog`）。',
        '4 分区内容由控制器按 C12/C16/C13 规格装配为 `Body` 传入；分区标题复用 C13 分组标题风格，不新建共享构造。',
        '三种来源统一附「关闭」ghost 按钮：来源动作在前、「关闭」在后并右对齐。',
    ],
    'B08': [
        '采用开发文档 §4 建议签名（`B08HelpOptions`、`HelpPage`、`NewB08HelpDialog`）；`OnPageChange` 可为 nil。',
        '目录显示名由控制器按 `HELP_PAGES` 原文传入 `Pages[].Title`，B08 不硬编码中文目录名。',
        '关闭后保持当前页码不变，B08 不重置；如业务需重置第 1 页，由控制器在 `OnClose` 中处理。',
        '尺寸组合：Compact 时 `Height=700, MaxHeightRatio=0.90`；Wide 时 `Height=760, MaxHeightRatio=0.88`；宿主钳制取更小值，保证 768 高屏不溢出。',
    ],
}


# --------------------------------------------------------------------------
# 渲染 00-文档规范与模板.md §9（唯一生成入口）
# --------------------------------------------------------------------------
BEGIN = '<!-- CONFIRMED:BEGIN -->'
END = '<!-- CONFIRMED:END -->'


def _md_table(headers, rows):
    def esc(x):
        return str(x).replace('|', '\\|').replace('\n', ' ')
    out = ['| ' + ' | '.join(headers) + ' |', '|' + '---|' * len(headers)]
    for r in rows:
        out.append('| ' + ' | '.join(esc(x) for x in r) + ' |')
    return '\n'.join(out)


def _load_tbd_items():
    import importlib
    items = {}
    for mod in ['data_basic', 'data_layout', 'data_navigation', 'data_display',
                'data_form', 'data_feedback', 'data_business']:
        for c in importlib.import_module(mod).DATA:
            items[c['id']] = [a for a, _ in c.get('tbd', [])]
    return items


def render_md():
    items = _load_tbd_items()
    L = [BEGIN, '', '## 9. 待确认事项确认结论（2026-12-17）', '',
         '> 依据：对规格 §5/§6/§7 与 43 组件开发文档 §10 的逐项推演。自本章发布起，组件文档 §10、内联 `【待确认】` 与 README §4 的待确认项均以本章结论为准；'
         '下次规格书同步与文档重生成时按本清单关闭对应标注。机器可读登记源：`_tools/confirmations.py`（修改结论只改该文件并重渲染本章）。', '',
         '### 9.1 全局待确认（TBD-01–TBD-06）', '',
         _md_table(['编号', '待确认事项', '确认结论'],
                   [[f'`{i}`', a, b] for i, a, b in GLOBAL]), '',
         '### 9.2 自动标记与跨组件事项', '',
         _md_table(['编号', '事项', '确认结论'],
                   [[f'`{i}`', a, b] for i, a, b in AUTO]), '',
         '### 9.3 组件级确认清单（42 组件共 112 项）', '',
         '编号规则：`CONF-<组件编号>-NN`；「原待确认事项」与 `_tools/data_*.py` 的 `tbd` 列表及开发文档 §10 逐项同序对应。', '']
    rows = []
    for cid, confs in CONFIRMED.items():
        src = items.get(cid, [])
        for n, (item, concl) in enumerate(zip(src, confs), 1):
            rows.append([f'`CONF-{cid}-{n:02d}`', cid, item, concl])
    L.append(_md_table(['编号', '组件', '原待确认事项', '确认结论'], rows))
    L.append('')
    L.append(END)
    return '\n'.join(L)


def write_into_rule_doc(path):
    text = open(path, encoding='utf-8').read()
    block = render_md()
    if BEGIN in text and END in text:
        pre = text[:text.index(BEGIN)]
        post = text[text.index(END) + len(END):].lstrip('\n')
        text = pre + block + ('\n\n' + post if post else '\n')
    else:
        text = text.rstrip('\n') + '\n\n---\n\n' + block + '\n'
    open(path, 'w', encoding='utf-8').write(text)


if __name__ == '__main__':
    import os
    here = os.path.dirname(os.path.abspath(__file__))
    target = os.path.join(os.path.dirname(here), '00-文档规范与模板.md')
    write_into_rule_doc(target)
    print('updated', target)

