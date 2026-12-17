# -*- coding: utf-8 -*-
"""02 布局层：C03 CyKioskShell、C04 CyRatioGridLayout、C05 CyCard、C06 CyDivider"""

DATA = [
    dict(
        id='C03', name='CyKioskShell', layer='layout', file='cy_kiosk_shell.go',
        ep='`el-container`（`el-header` + `el-main`）+ 全屏叠层容器', priority='P0', interactive=False,
        pos='应用根容器：纵向排布「顶栏（固定 76px）→ 告警条（按需占位）→ 主内容区（剩余高度，内边距 12/14/14/14，紧凑 9/10/10/10）」，同时持有 C30 叠层宿主与全屏登录层（B01）。全屏固定窗口的唯一尺寸根。',
        base='''shell := ui.NewCyKioskShell(ui.CyKioskShellOptions{
    TopBar:      topBar,      // C07，固定 76px
    AlertBar:    addrAlert,   // C15，可空；空态不占位
    Content:     tasksView,   // B03 / B04 / B05 / B06 之一
    OverlayHost: overlay,     // C30，常驻
    LoginLayer:  loginView,   // B01，可空
    ShowLogin:   true,        // 未登录：全屏登录层占满并阻断下方输入
    PageScroll:  false,       // 仅设备页为 true
    Padding:     ui.CyInsets{Top: 12, Right: 14, Bottom: 14, Left: 14},
})
w.SetContent(shell)''',
        base_note='外壳不负责业务与页面切换：切页由控制器按 §6.1 视图切换契约调用 `SetContent` / `SetPageScroll` / `SetAlertVisible` / `SetShowLogin`。`Padding` 在 Compact 档改为 `{9,10,10,10}`。',
        typical=[
            ('1920×1080 常规', '`Padding{12,14,14,14}`；任务/设置/日志页 `PageScroll:false`，所有滚动发生在卡片内'),
            ('1366×768 紧凑', '`Padding{9,10,10,10}`；顶栏仍 76px；网格间距由页面改为 9（C04 `SetGap`）'),
            ('设备状态页（唯一整页滚动）', '`SetContent(deviceView)` 后 `SetPageScroll(true)`；其余三页必须为 false'),
            ('未登录', '`ShowLogin:true`：B01 全屏层在 z500，接收全部触摸；主区与顶栏不接收输入'),
        ],
        slots=[
            ('TopBar', '`*CyTopBar`', 'C07，固定 76px；外壳不裁剪其右上角标（角标越界 5px，见 C20）'),
            ('AlertBar', '`fyne.CanvasObject`', 'C15；空或隐藏时不占位（布局流内，`padding 8×14`）'),
            ('Content', '`fyne.CanvasObject`', '当前页面 B03–B06，占剩余高度'),
            ('OverlayHost', '`*CyOverlayHost`', 'C30 叠层宿主，与外壳同尺寸；无打开层时不拦截触摸'),
            ('LoginLayer', '`fyne.CanvasObject`', 'B01 全屏登录层；由 `ShowLogin` 控制显隐'),
        ],
        events=[('—', '—', '无事件。视图切换、登录显隐、整页滚动归属均由控制器调用方法完成（规格 §5 事件）。')],
        api_extra='''func (s *CyKioskShell) SetAlertVisible(visible bool) // 规格 §5 使用说明提到；签名待冻结''',
        custom=[
            ('内边距', '`Padding CyInsets`', 'Wide/Medium：上 12 右 14 下 14 左 14；Compact：9/10/10/10'),
            ('整页滚动', '`PageScroll` / `SetPageScroll`', '仅设备页 true；其余 false（单屏不滚动原则，§6.1）'),
            ('登录层', '`ShowLogin` / `SetShowLogin`', 'true 时 B01 全屏显示在最上并阻断下方输入'),
            ('告警条', '`AlertBar` / `SetAlert` / `SetAlertVisible`', '地址非 valid 时占位；valid 时隐藏且不占高度'),
        ],
        notes=[
            '`Content` 同一时刻只能挂一个页面对象；切换页面直接替换（规格未要求过渡动画）。',
            '`PageScroll=true` 只允许用于设备页（§6.1）；其它页空间不足时改用卡片内滚动与 Compact 规则，不得擅自改为整页滚动。',
            '告警条是布局流内元素而非浮层：显示时会压缩 Main 高度，宽度为整屏减去左右内边距。',
            '外壳不得 import 页面包或业务包：页面由控制器注入为 `fyne.CanvasObject`，外壳只管层次与尺寸。',
        ],
        allow='`fyne.io/fyne/v2`、`fyne.io/fyne/v2/container`、`fyne.io/fyne/v2/layout`、`canvas`、`theme`；C07、C30（类型）、C01 令牌',
        deny='业务包；B03–B06 页面包（由控制器注入，禁止反向引用）；具体展示组件',
        api_note='`SetAlertVisible(bool)` 见规格 §5 使用说明但未列入附录 A，签名待冻结【待确认】；其余方法以附录 A 为准。',
        state=[
            '纵向三段：TopBar 固定 76 + AlertBar 可见时参与布局 + Main 权重 1；`ShowLogin` 为 true 时登录层在最上层且吞掉全部触摸。',
            '`PageScroll=true` 时 Main 内部包一层 `container.NewScroll` 并将内容最小高设为 100%；`false` 时 Main 不滚动、由子卡片各自滚动。',
            '`MinSize` 取各段最小值之和（不含隐藏的告警条与登录层）；窗口固定不可缩放，不提供自适应断点逻辑（断点由控制器判定）。',
        ],
        style=[
            '页面背景 `bg #f4f6fa`；顶栏自带深色渐变，外壳不重复铺色。',
            '内边距（§1.3）：12/14/14/14；Compact 9/10/10/10；告警条 `padding 8×14`。',
            '不使用阴影分割层次：外壳与 Main 之间不加边框，仅靠背景色与卡片描边区分。',
        ],
        a11y=[
            '根内容全屏、无窗口滚动；`ShowLogin=true` 时键盘焦点不得落到下层页面或顶栏（登录层全屏拦截触摸）。',
            '阅读顺序固定为：顶栏 → 告警条 → 主内容 → 叠层弹层 → 登录层（仅显示时）。',
        ],
        tests=[
            ('功能', 'Given 外壳已挂载 TopBar+AlertBar+Content，Window 高 1080 When 读取 `Content.MinSize()`/布局后位置', 'TopBar 占顶部 76px，告警条紧随其后，Main 占剩余高度且左右内边距 14'),
            ('状态', 'Given 告警条可见 When `SetAlertVisible(false)` 再布局', '告警条不占高度，Main 上移扩展；再次 `true` 恢复占位'),
            ('状态', 'Given `ShowLogin:true` When 点击屏幕坐标上的下层按钮位置', '事件被登录层消耗，下层按钮 `OnTapped` 不触发'),
            ('边界', 'Given `PageScroll:false` When 子页面内容 `MinSize` 高度超过窗口', '外壳不整体滚动；超出的部分由子卡片滚动区承接，无控件溢出裁剪'),
            ('功能', 'Given 控制器切到设备页 When `SetPageScroll(true)` 并滚动', 'Main 整体纵向滚动，滚动条 9px；切回任务页置 false 后不可整页滚动'),
        ],
        accept=[
            '顶栏高 76px 不随断点变化；告警条隐藏时高度为 0；Main 内边距与 §6.9 度量表一致（Wide 12/14/14/14，Compact 9/10/10/10）。',
            '`PageScroll` 只在控制器传入 `true` 时生效，默认 `false`。',
            '登录层显示时对下层点击/拖动的拦截 100% 生效（自动化用例 10 次连点全部被吞）。',
            'C30 叠层与登录层叠放后，任何弹层不越出窗口边界，且不改变 Main 布局高度。',
        ],
        tbd=[
            ('`SetAlertVisible(bool)` 的冻结签名（附录 A 未列）', '按 `SetAlertVisible(visible bool)` 预留，实现前补录附录 A'),
            ('登录层的层级实现（外壳 Stack 内 z500 顺序，或 `ShowLogin` 时整体替换内容）', '默认采用 Stack 顶层层序 + 全屏 Tappable；若改替换式需评审'),
        ],
        demo='`index.html` 70–268 行（`.app`、`.kiosk-bar`、`#addrAlert`、`main#content`）；`styles.css` 29–119 行',
        complexity='中（层次与滚动归属、登录层拦截、叠层排序）',
        file_note='`CyKioskShell`、`CyKioskShellOptions`、`CyInsets`、三段布局与叠层装配',
    ),

    dict(
        id='C04', name='CyRatioGridLayout', layer='layout', file='cy_ratio_grid.go',
        ep='`el-row` / `el-col`（24 栅格 + `gutter`）', priority='P0', interactive=False,
        pos='加权网格容器：列按权重（fr）分配宽度、行按「固定 px / 权重 / 按内容」分配高度，子项通过 `GridCell` 指定行列与跨行跨列。替代 Fyne 只能等分的 `GridLayout`，是 1920 与 1366 两档单屏布局的尺寸骨架。',
        base='''grid := ui.NewCyRatioGrid(
    []float32{0.92, 1.5, 0.92},                                         // 列权重（任务页）
    []ui.CyGridRow{{Kind: "fixed", Value: 256}, {Kind: "weight", Value: 1}}, // 首行 256，余下等高
    12,                                                                  // Gap
    ui.CyGridCell{Row: 0, Col: 0, Content: currentCard},                 // 当前正在执行
    ui.CyGridCell{Row: 1, Col: 0, Content: shipmentCard},                // 已接收发货任务
    ui.CyGridCell{Row: 0, Col: 1, RowSpan: 2, Content: queueCard},       // 队列卡跨两行
    ui.CyGridCell{Row: 0, Col: 2, Content: statsCard},                   // 统计信息
    ui.CyGridCell{Row: 1, Col: 2, Content: historyCard},                 // 已完成 / 已拦截
)''',
        base_note='列宽公式：`=(可用宽-gap×(列数-1)) × w_i ÷ Σw`。行：`fixed` 取固定值，`weight` 分剩余高度，`fixed` 且 `Value=0` 表示按内容自适应（设备页横幅行）。Compact 档由控制器调用 `SetRows`（256→242）与 `SetGap(9)`。',
        typical=[
            ('任务页（三列两行）', '`Columns{0.92,1.5,0.92}`、`Rows{Fixed 256, Weight 1}`、`Gap 12`；右列统计卡与左列当前卡同处第 0 行，严格等高'),
            ('设备页（两列两行）', '`Columns{1,1.15}`、`Rows{Fixed 0(自适应), Weight 1}`；横幅卡 `(0,0) ColSpan 2`，左列三卡叠放、右列系统信息'),
            ('设置页（三列一行）', '`Columns{0.8,1.05,1.05}`（Compact `0.75,1.12,1.05`）、`Rows{Weight 1}`；左列内部再用一个纵向网格/容器放两卡'),
            ('自检弹层 / 选项网格', '`Columns{1,1}` 双栏、`Columns{3}` 六项联数、`Columns{4}` 内核/循环使用；不用于页面滚动区'),
        ],
        slots=[('Cells（组合位）', '`[]CyGridCell`', '每个单元格 `{Row, Col, RowSpan, ColSpan, Content}`；行列从 0 起，越界项忽略并记调试日志')],
        events=[('`OnBreakpoint`', '`func(Breakpoint)`', '可用宽度跨越 1400 / 1500 阈值时（100ms 防抖）回调一次，入参为 `compact` / `medium` / `wide`；控制器据此调用 `SetCompact` 与 `SetRows/SetGap`')],
        custom=[
            ('列权重', '`Columns []float32`', '1–4 列，每项 >0；权重和不必为 1（按比例分配）'),
            ('行规则', '`Rows []CyGridRow`', '`Fixed`（Value≥0，0=按内容自适应）/ `Weight`（Value>0）；空表示单行权重 1'),
            ('间距', '`Gap`', '默认 12，范围 0–24；Compact 由控制器设为 9'),
            ('断点回调', '`OnBreakpoint`', '仅跨阈值时触发，不每帧触发'),
        ],
        notes=[
            '权重列不设最小列宽：内容过宽时会挤压相邻列，卡片内部必须自行截断/滚动（见 C05、C16）。',
            '同一网格内所有单元格的 `Row/Col` 必须落在 `Columns/Rows` 范围内；重复占用同一格的后者覆盖前者（仅调试日志提示，不崩溃）。',
            '`Columns` 长度 1–4；`Gap` 不超过 24。不要用它做等分列表（列表用 VBox/HBox 即可）。',
            '`OnBreakpoint` 只是通知：网格不会自行改变列数或行高，必须由控制器显式调用对应 setter。',
        ],
        allow='`fyne.io/fyne/v2`、`layout`、`canvas`、`math`；C01 令牌（仅尺寸/间距）',
        deny='业务包；具体组件；滚动容器（网格本身不滚动，滚动由单元格内容自持）',
        api_note='列宽/行高算法在 `Layout` 内实时计算；`MinSize` 按各列内容最小值加权求和、行高累加（含 gap）。',
        state=[
            '`Layout(objects, size)` 每次布局按当前 `Columns/Rows/Gap` 实时计算：先按权重分列（`w_i/Σw` 乘以扣除 gap 的可用宽），再把固定行、权重行、自适应行依次落位。',
            '断点检测在 `Layout` 中比较上次宽度与本次宽度是否跨过 1400/1500；跨过则起 100ms `time.AfterFunc` 合批，到期经 `RunOnMain` 触发 `OnBreakpoint` 一次。',
            '`SetColumns/SetRows/SetGap/SetOnBreakpoint` 只更新参数并 `Refresh`，不重建子对象；单元格越界或重复占用记日志后忽略。',
        ],
        style=[
            '自身不绘制背景与边框；间距即 gap（默认 12，Compact 9），内边距由外层 C03 或卡片内边距负责。',
            '子项尺寸完全由单元格决定（`Move/Resize`），不得给网格设置 padding 或圆角。',
        ],
        a11y=[
            '单元格加入顺序必须按「行优先、列次之」排列，确保读屏/焦点遍历顺序与视觉阅读顺序一致（左列从上到下，再中列、右列）。',
            '跨行/跨列单元格不改变逻辑阅读顺序提示：组件自身不做语义合并，语义由子卡片标题承担。',
        ],
        tests=[
            ('功能', 'Given 容器宽 1892、`Columns{0.92,1.5,0.92}`、`Gap 12` When 布局', '三列宽约为 `(1892-24)×0.92/3.34`、`×1.5/3.34`、`×0.92/3.34`，误差 ≤1px'),
            ('功能', 'Given `Rows{Fixed 256, Weight 1}`、可用高 900、gap 12 When 布局', '行高为 256 与 `900-256-12=632`；`Fixed` 行中 (0,0) 与 (0,2) 两卡顶对齐且等高'),
            ('状态', 'Given `Columns{1,1.15}`、首行 `Fixed 0` When 横幅卡内容 MinSize 高 96', '首行高 96（按内容自适应），第二行占剩余高度'),
            ('状态', 'Given 宽度 1501 When 把宽改为 1399 并触发多次重排（<100ms）', '`OnBreakpoint` 仅回调一次且入参 `compact`'),
            ('边界', 'Given 单元格 `Col:5` 超出 3 列 When 布局', '该单元格被忽略并记录一次调试日志；其余单元格正常布局，不 panic'),
        ],
        accept=[
            '列宽、行高、gap 的计算结果与公式及 §6.9 度量表一致（任务页/设备页/设置页/双栏弹层四类示例逐像素比对误差 ≤1px）。',
            '跨行跨列（队列卡 `RowSpan:2`、横幅卡 `ColSpan:2`）位置与尺寸正确，无重叠。',
            '`OnBreakpoint` 在 1400/1500 阈值来回跨越时每次仅回调一次（100ms 内多次变化合批）。',
            '修改 `Columns/Rows/Gap` 后只重排不闪烁；无子对象被重建（对象指针不变）。',
        ],
        demo='`styles.css` 85–119 行 `.kgrid-*` / `.ga-*` 网格定义；`app.js` `switchView`（1951 行）相关紧凑切换',
        complexity='中高（布局算法、断点防抖、越界容错）',
        file_note='`CyRatioGrid` 容器、`cyGridLayout` 实现 `fyne.Layout`/`MinSize`、`CyGridRow/CyGridCell`',
        extra_files=[('ui/cy_breakpoint.go（建议）', '断点类型 `Breakpoint`、阈值判定与 100ms 防抖辅助；与 C01/C03 共用，文件名待确认')],
    ),

    dict(
        id='C05', name='CyCard', layer='layout', file='cy_card.go',
        ep='`el-card`', priority='P0', interactive=False,
        pos='单屏看板的基本信息容器：统一卡头（图标 + 标题 + 副标题 + 右侧工具区）、主体与可选底栏；主体可按需内部滚动，`Emphasized` 变体用于当前操作焦点卡（队列）。一个卡片对应一块业务信息区，是 B03–B06 页面装配的主粒度。',
        base='''card := ui.NewCyCard(ui.CyCardOptions{
    Title:          "即将执行的打印队列",
    Subtitle:       "触摸行内按钮即可「优先」或「拦截」",
    Icon:           "tasks",       // C02 图标名（17px，紧凑 15）
    HeaderGradient: true,          // 卡头白→#f5f9ff 渐变
    Emphasized:     true,          // 焦点强调：主色描边 + 浅主色底
    HeaderTools:    toolsRow,      // C09 可用性徽标 + 计数标签（右侧）
    Body:           queueTable,    // C16 表格
    Scrollable:     true,          // 主体内部滚动
    Footer:         queueFoot,     // 底部操作引导（可选）
})''',
        base_note='`HeaderTools`/`Body`/`Footer` 都是 `fyne.CanvasObject`，可放任意子组件或容器；为空时对应区域不占位。卡片不处理点击，所有交互来自工具区或主体内的组件。',
        typical=[
            ('任务页五卡', '当前执行（无 Footer）、发货（HeaderTools 含 C09 计数与「演示数据」标记）、队列（`Emphasized:true`）、统计（`Scrollable:false`）、历史（`HeaderTools=C21` 筛选）'),
            ('设置页纸张配置卡', '`Body` 为 C24×3 选项组；`Footer` 为横向四段（脏标记、保存槽位、恢复默认），等价 C04 自定义行'),
            ('自检/详情弹层内分区', '弹层不使用 C05 卡片头，分区由 C12/C13 自带标题行表达（见 B02/B07）'),
            ('列表型卡片', '`Scrollable:true`，默认一屏 ≤5 行可见，超出在卡内滚动（§1.4 密度）'),
        ],
        slots=[
            ('HeaderTools', '`fyne.CanvasObject`', '卡头右侧工具区：标签、筛选 Chip、日期触发器、图标按钮等；垂直居中'),
            ('Body', '`fyne.CanvasObject`', '主体内容；`Scrollable=true` 时包在 `container.NewScroll` 中，滚动条 9px'),
            ('Footer', '`fyne.CanvasObject`', '底栏（`surface2` 底、上边框、内边距 10×14）；为空时无底栏'),
        ],
        events=[('—', '—', '无事件；工具区与主体内的按钮/行自带回调（C19/C20/C21/C28/C16 等）。')],
        methods_extra=[
            ('`SetTitle(title string)` / `SetSubtitle(s string)`', '更新标题/副标题并重绘卡头'),
            ('`SetHeaderTools(o fyne.CanvasObject)` / `SetBody(o fyne.CanvasObject)` / `SetFooter(o fyne.CanvasObject)`', '替换对应区域后 `Refresh`；传 nil 即隐藏该区'),
        ],
        custom=[
            ('焦点强调', '`Emphasized`', '主色 1px 描边 + 极浅主色底；单屏最多 1 张（队列卡）'),
            ('卡头渐变', '`HeaderGradient`', '`linear-gradient(180deg,#f5f9ff,#fff)` 由 `canvas.LinearGradient` 绘制；默认纯 `surface`'),
            ('主体滚动', '`Scrollable` + `BodyMinHeight`', '内部滚动而非整页滚动；`BodyMinHeight` 避免空态卡高度塌陷'),
            ('圆角与描边', 'C01 令牌', '圆角 12；1px `border`；无模糊阴影（Fyne 限制，§1.5 允许近似）'),
        ],
        notes=[
            '标题/副标题单行截断（`…`），不得换行挤压主体；标题为空时是否隐藏卡头见 §10。',
            '`Emphasized` 同屏最多一张：多张强调会破坏「当前操作焦点」语义。',
            '`Footer` 内控件高度与间距按触摸标准（≥44px）；底栏背景 `surface2`、上边框 `border`。',
            '卡片高度由父布局（C04）给定；卡内内容不得依赖整页滚动。',
        ],
        allow='`fyne.io/fyne/v2`、`container`、`canvas`、`layout`、`theme`；C01 令牌、C02 图标、C06 分割线（可选）',
        deny='业务包；B 层页面；任何 C09–C35 具体组件（工具/主体由调用方注入，卡片不得反向 import）',
        api_note='`SetTitle/SetSubtitle/SetHeaderTools/SetBody/SetFooter/Refresh` 见规格 §5 方法行；签名未列入附录 A，待冻结【待确认】。',
        state=[
            '卡头可见性：`Title`、`Subtitle`、`Icon`、`HeaderTools` 全空时不绘制卡头（默认约定，见 §10）；否则绘制。',
            '主体滚动：`Scrollable=true` 时 Body 包入滚动容器并取可分配高度；`false` 时按内容 `MinSize`（配合 C04 自适应行）。',
            '`SetBody` 替换后需重置滚动偏移到顶部（避免继承旧滚动位置）；`SetFooter(nil)` 移除底栏并回收高度。',
        ],
        style=[
            '底色 `surface #fff`，1px `border #e5e9f0`，圆角 12；头/体/脚以 1px `border` 分隔（无阴影质感）。',
            '卡头：内边距约 12×14（Compact 9×12），图标 17（紧凑 15）主色，标题 15px 粗（表格密集区 14 粗），副标题 11.5px `text3`。',
            '主体：内边距 12（统计卡）/14（列表卡）；滚动条宽 9、滑块 `#c9d3e2` 圆角 9。',
            '底栏：`surface2` 底、上边框 `border`、内边距 10×14；`Emphasized` 用主色描边 + 极浅主色底/顶线（复用 §1.3 `primary-soft`）。',
        ],
        a11y=[
            '卡头 `Title` 是该卡片的语义摘要；图标仅为装饰（有标题伴随，不需要 A11yLabel）。',
            '卡内滚动区必须可由触摸拖动滚动（Fyne `Scroll` 支持），不得要求双指或滚轮。',
        ],
        tests=[
            ('功能', 'Given `CyCardOptions{Title:"统计信息", Subtitle:"…", Icon:"activity", Body:body}` When 布局', '渲染卡头（图标 + 标题 + 副标题 + 工具区）与主体；`MinSize` 等于各段最小值之和'),
            ('状态', 'Given `Scrollable:true` 且 Body 高 800，卡体可用高 300 When 构造', 'Body 位于滚动容器内，卡高不随内容增长，可拖动查看余下 500px'),
            ('状态', 'Given 已调用 `SetBody(newBody)` When 布局', '旧主体不再布局；新主体显示且滚动偏移为 0'),
            ('边界', 'Given `Title`/`Subtitle`/`Icon` 均为空且无工具 When 构造', '不绘制卡头，主体占满整卡（高度对齐由父布局决定）'),
            ('回归', 'Given `Emphasized:true` When 绘制', '描边为主色 1px、底色为 `surface`（极浅主色底）；与普通卡仅此差异'),
        ],
        accept=[
            '卡头、主体、底栏三段的尺寸与 §6.9 度量表一致（卡头内边距、底栏 10×14、滚动条 9px、圆角 12）。',
            '`Scrollable` 为 true 时内容超出不撑高卡片；为 false 时按内容报 `MinSize`。',
            '`Footer=nil` 无底栏且不占高度；`Emphasized` 与普通卡视觉可区分且仅一张。',
            '通过 `SetBody/SetFooter/SetTitle` 更新不重建卡对象本身（外部持有的指针有效）。',
        ],
        tbd=[
            ('卡头隐藏条件（`Title` 为空是否隐藏）规格未明示', '默认：标题、副标题、图标、工具全空时隐藏卡头；否则显示'),
            ('设备页横幅卡、详情分区是否复用 C05（DEMO 中为无卡头 `.card`）', '默认复用 C05（依赖上一条隐藏规则）；若评审否，则 B04/B07 直接布局'),
        ],
        demo='`index.html` 116–154 行（任务五卡）、194–247 行（设置卡）；`styles.css` 120–170 行 `.card*`、253–285 行 `.cur-*`',
        complexity='中（三段布局、滚动归属、emphasis 变体）',
        file_note='`CyCard`、`CyCardOptions`、卡头/主体/底栏绘制与滚动包装',
    ),

    dict(
        id='C06', name='CyDivider', layer='layout', file='cy_divider.go',
        ep='`el-divider`', priority='P0', interactive=False,
        pos='一维分割线：横向用于配置卡分区、帮助正文标题下划线，竖向用于顶栏按钮分组。是纯装饰/结构元素，不拦截触摸、不可聚焦。',
        base='''// 顶栏按钮分组竖线：厚 1；长度按顶栏规范 18px、颜色取 barLine（传入方式见 §10）
v := ui.NewCyDivider(true, 1)

// 配置卡分区横线：厚 1、撑满卡片内容宽；上下留白由父容器外边距控制（16 / 紧凑 12）
h := ui.NewCyDivider(false, 1)''',
        base_note='附录 A 只冻结 `NewCyDivider(vertical bool, thickness float32)`；参数表中的 `Length` / `Color` 默认「0=撑满交叉轴、nil→主题 border」。这两项的传入方式（追加 Options 还是 setter）尚未冻结，见 §10。',
        typical=[
            ('顶栏分组竖线', '竖线，厚 1px、长 18px、色 `barLine #26355a`；位于 `kb-group` 之间'),
            ('配置卡分区横线', '横线，厚 1px、宽撑满；上下外边距 16px（Compact 12px），色 `border`'),
            ('帮助正文标题下划线', '横线，厚 2px、长按标题宽度、色 `primary` 或 `border`（规格 §5 布局约束）'),
        ],
        events=[('—', '—', '装饰元素，不产生任何事件，也不可聚焦。')],
        custom=[
            ('方向', '构造参数 `vertical`', '`true` 绘制竖线，`false` 绘制横线'),
            ('粗细', '构造参数 `thickness`', '1–2px；帮助标题下划线 2'),
            ('长度', '`Length` 参数（待确认入口）', '0=撑满交叉轴；>0 固定像素（顶栏竖线 18）'),
            ('颜色', '`Color` 参数（待确认入口）', '默认走主题 `Border`；顶栏竖线取 `BarLine`'),
        ],
        notes=[
            '分割线不承担布局间距：横线上下留白由外层容器外边距或 C04 `RowGap` 提供，不要把空白做进 Divider。',
            '不要在卡片头与主体之间另加 Divider（C05 已用 1px border 表达）。',
            '颜色禁止硬编码：默认 `theme.Color(theme.ColorNameSeparator)`；需要顶栏竖线色时取 `barLine`。',
            '`thickness` 只能 1–2；超范围按 1 处理并记调试日志。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`theme`、`image/color`；C01 令牌',
        deny='业务包；其它组件（除 C01 令牌外无依赖）',
        api_note='构造签名以附录 A 为准；`Direction`/`Length`/`Color` 三个参数与构造函数的对应关系见 §10。',
        state=[
            '无状态；`Refresh` 按当前方向/粗细/长度/颜色重新计算 `MinSize` 并绘制。',
            '`MinSize`：竖线 = `thickness × length`（length=0 时为 `thickness × 0`，由父容器拉伸高度）；横线 = `0 × thickness`（由父容器拉伸宽度）。',
        ],
        style=[
            '线体用 `canvas.Rectangle` 填充纯色，无圆角、无阴影。',
            '默认厚度 1px，色 `border #e5e9f0`；顶栏竖线色 `barLine #26355a`；标题下划线 2px。',
        ],
        a11y=[
            '装饰性元素：不参与焦点、不设 A11yLabel、不拦截触摸。',
            '不作为唯一的分组语义载体：分组关系由标题文字或顶栏按钮的 `A11yLabel` 表达。',
        ],
        tests=[
            ('功能', 'Given `NewCyDivider(true, 1)` When 取 `MinSize()`', '宽 1、高按 0（由容器拉伸）；绘制为竖向矩形'),
            ('功能', 'Given `NewCyDivider(false, 2)` When 放入宽 300 的容器', '绘制横向 2px 线，宽 300'),
            ('边界', 'Given `thickness=0` 或 `7` When 构造', '厚度归一为 1 并记调试日志，不 panic'),
            ('触摸', 'Given 分割线覆盖区域 When 点击其坐标', '不触发任何回调（无 Tappable 实现）'),
        ],
        accept=[
            '横/竖两向绘制正确；厚度 1–2 与颜色来源符合 §5 参数表默认值。',
            '`MinSize` 语义与「0=撑满交叉轴」一致，不额外占用空白。',
            '不拦截点击、不可聚焦；无事件。',
        ],
        tbd=[
            ('`Length` / `Color` 的传入方式未冻结（附录 A 只有 `vertical`、`thickness`）', '默认 `Length=0` 撑满、`Color=nil→border`；如需显式传长/色，评审后扩展为 `CyDividerOptions` 并补录附录 A'),
        ],
        demo='`styles.css` `.kb-divider`（顶栏竖线）、`.cfg-divider`（配置横线）、`.help-h` 下划线',
        complexity='低',
        file_note='`CyDivider`、`NewCyDivider`、横/竖矩形绘制与 MinSize 计算',
    ),
]
