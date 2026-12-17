# -*- coding: utf-8 -*-
"""03 导航层：C07 CyTopBar、C08 CyAutoStatusPill"""

DATA = [
    dict(
        id='C07', name='CyTopBar', layer='navigation', file='cy_top_bar.go',
        ep='`el-header` + 水平 `el-menu` + `el-badge`（组合）', priority='P0', interactive=True,
        pos='全局顶栏（固定 76px，深色渐变）：左侧品牌区（logo + 名称 + 副标题）；其右为自动运行状态胶囊 C08（也是自检/配置入口）；中部弹性留白与摘要（数据源状态、打印机与纸张、时钟，仅 Wide 显示）；右侧 7 个图标按钮按 4 组排列（组间竖线）：启停 ｜ 刷新、打印任务(角标) ｜ 设备、日志 ｜ 设置、帮助。',
        base='''topBar := ui.NewCyTopBar(ui.CyTopBarOptions{
    BrandLogo:  logoRes,                       // logo.svg；加载失败回退 C02 "printer"
    BrandName:  "创盈云枢 · 云印控制台",
    BrandSub:   "Ubuntu · 15.6\\" 触摸终端",     // Medium/Compact 隐藏
    AutoRun:    false,                         // 启停按钮图标/配色随此值
    LastAutoAt: "",                            // 传给 C08 显示最近自动推进时间
    SourceText: "未配置", SourceTone: "warn",   // 已连接/地址无效/未配置 → ok/err/warn
    PrinterText: "EPSON LQ-630KII · 三联二等分",
    ClockText:  "15:08:00",
    ActiveView: "tasks",
    NavBadge:   map[string]int{"tasks": 4},    // 类型待冻结，见 §10
    ShowMeta:   true,                          // 仅 Wide（>1500px）为 true
    OnAction: func(action string) {
        // 控制器按 key 分发（见 5.2）；顶栏自身不切页
    },
})''',
        base_note='顶栏是纯受控组件：7 个按钮、状态胶囊与摘要的全部变化都来自 `OnAction(key)` 回调与 `SetState(...)`；控制器每次状态变化后调用一次 `SetState` 刷新，时钟走独立 setter 避免整栏重建（规格 §5 使用说明）。',
        typical=[
            ('四组按钮（顺序固定）', '启停 `toggle-auto` ｜ 刷新 `resync`、任务 `view:tasks`（含角标）｜ 设备 `view:device`、日志 `goto-logs` ｜ 设置 `view:settings`、帮助 `help-open`'),
            ('运行态变化', '`AutoRun` 由 false→true：启停按钮由绿色 `play` 变红色 `pause`；`ActiveView` 变化时对应页面按钮显示选中态；`NavBadge["tasks"]` 变化只重绘角标'),
            ('断点切换', '窗口宽 ≤1500：`ShowMeta=false` 隐藏摘要与品牌副标题，图标按钮 48→44、图标 21→19、组内间距收紧；顶栏总高仍 76'),
            ('摘要文案', '`SourceText`：「已连接」/「地址无效」/「未配置」配圆点 `dot-ok/err/warn`；`PrinterText` 随纸张配置变化：`设备名 · 三联二等分`'),
        ],
        slots=[
            ('BrandLogo', '`fyne.Resource`（图片资源）', '品牌 logo；为空或加载失败回退为 C02 `printer`（30×30 主色）'),
            ('AutoStatus', '`*CyAutoStatusPill`（内嵌）', 'C08 状态胶囊；点击回调并入 `OnAction("check-open")`'),
            ('HeaderActions（内嵌）', '`[]*CyIconButton` ×7（固定）', '7 个 C20 图标按钮，顺序与 Kind 见上；不支持外部增删'),
            ('Meta（内嵌）', '`SourceText` + `PrinterText` + `ClockText`', '仅 `ShowMeta=true` 时绘制；由 C06 竖线分隔'),
        ],
        events=[
            ('`OnAction`', '`func(action string)`', '点击任一可控项时回调。固定 key：`toggle-auto`、`resync`、`view:tasks`、`view:device`、`view:settings`、`goto-logs`、`help-open`、`check-open`；未知 key 忽略并记调试日志'),
        ],
        methods_extra=[
            ('`SetState(state CyTopBarState)`', '一次刷新运行态、来源/打印机摘要、当前页与角标（规格 §5 使用说明；结构字段待冻结）'),
            ('`SetClockText(t string)`', '仅更新时钟文本，避免整栏重建（名称待冻结，规格仅述「ClockText 走单独 setter」）'),
        ],
        custom=[
            ('摘要可见性', '`ShowMeta`', '仅 Wide（>1500px）为 true；Medium/Compact 隐藏 `.kb-meta` 与品牌副标题'),
            ('图标按钮尺寸', '断点自动', '48×48（Wide）/ 44×44（≤1500），图标 21 / 19；由顶栏在紧凑档自动传入 C20'),
            ('按钮状态', '`AutoRun` / `ActiveView` / `NavBadge`', '决定启停图标与配色、页面选中态、任务角标数字'),
            ('品牌区', '`BrandLogo/BrandName/BrandSub`', '`BrandLogo` 为空时回退图标；副标题紧凑档隐藏'),
        ],
        notes=[
            '顶栏只抛 `OnAction`，不直接切页或改业务状态；`switchView`、启停确认弹层、自检弹层都由控制器执行（§3.2.1）。',
            '7 个图标按钮没有可见文字：每个都必须有 `A11yLabel`（取自 DEMO 的 `aria-label` 语义，如「暂停无人值守自动运行」「查看登录自检结果与运行接收配置」）。',
            '不要裁剪按钮区域：C20 角标会越过按钮边界 5px 绘制，顶栏容器必须允许该溢出可见。',
            '时钟由控制器 `tick`（1s）驱动；不要在顶栏内部起定时器。',
            '`ShowMeta` 只在 >1500px 为 true（中等及以下隐藏），顶栏高度不随断点变化。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`container`、`layout`、`image/color`、`time`（仅格式化用）；C01 令牌、C02、C06、C08、C20',
        deny='业务包；B03–B06 页面；切页/弹层逻辑（一律经 `OnAction` 交给控制器）',
        api_note='`TopBarState` 结构体字段、`NavBadge` 的具体类型未在规格中给出，按建议实现并列入 §10【待确认】。',
        state=[
            '无内部业务状态：所有可见状态来自 `CyTopBarOptions` / `SetState`。`SetState` 先比较旧值，仅重绘变化段（时钟只走 `SetClockText`）。',
            '`OnAction` 在按钮抬起时触发一次；禁用/未知项不触发。`activeView="logs"` 时日志按钮选中，其余按 `view` 对应。',
        ],
        style=[
            '高 76px；背景 `linear-gradient(180deg, bar2 #1a273e → bar #111a2b)`，底边 1px `barLine #26355a`。',
            '品牌名 15px 粗白、副标题 11px 浅蓝灰；摘要 12px 浅色（`#b6c4da` 级）加 C06 竖线分隔；时钟等宽数字。',
            '按钮 48/44 方形圆角 10/9；组内 5–6px 间距、组间 C06 竖线 18px 高；整栏左右内边距 14（紧凑同）。',
        ],
        a11y=[
            '7 个图标按钮全部设置 `A11yLabel`；选中页按钮的标签应带上下文（如「打印任务（当前页）」）。',
            '状态胶囊点击同样有语义（见 C08）；摘要与时钟为只读文本，不进入焦点。',
            '深色顶栏上的文本与背景对比度 ≥4.5:1；摘要色不得低于 `#b6c4da` 档。',
        ],
        tests=[
            ('功能', 'Given 构造顶栏并依次点击「启停 / 刷新 / 任务 / 设备 / 日志 / 设置 / 帮助 / 状态胶囊」When 记录 `OnAction` 入参', '依次收到 `toggle-auto`、`resync`、`view:tasks`、`view:device`、`goto-logs`、`view:settings`、`help-open`、`check-open`，各一次'),
            ('状态', 'Given `AutoRun:false` When `SetState` 置为 true 且 `ActiveView:"device"`、`NavBadge["tasks"]=7`', '启停变红色 pause、设备按钮选中、任务角标为 7，其余按钮不选中'),
            ('边界', 'Given `ShowMeta:false` When 布局', '摘要与品牌副标题不占宽；顶栏仍高 76；7 个按钮仍完整可见'),
            ('触摸', 'Given 紧凑档（≤1500）When 读取按钮边长', '44×44、图标 19；相邻按钮间距不小于 6px；角标不被裁剪'),
            ('边界', 'Given 未知 action 字符串模拟回调 When 控制器未实现分支', '顶栏不崩溃，不产生二次事件'),
        ],
        accept=[
            '品牌区、状态胶囊、摘要（仅 Wide）、4 组 7 按钮的组成与顺序与规格 §6.2 装配树一致；顶栏高 76px。',
            '`OnAction` 的 8 个 key 与规格 §3.2.1 一一对应；控制器仅凭该回调可完成全部顶栏交互。',
            '`AutoRun/ActiveView/NavBadge/SourceText/PrinterText/ClockText/ShowMeta` 任一变化后界面同步，时钟更新不重建整栏。',
            '所有图标按钮具备 A11yLabel；角标完整显示不被父容器裁剪。',
        ],
        tbd=[
            ('`TopBarState` 的字段集合与 `NavBadge` 的类型（`map[string]int` 或结构体）规格未给出', '建议 `CyTopBarState` 聚合 AutoRun/LastAutoAt/SourceText/SourceTone/PrinterText/ActiveView/NavBadge；冻结前以评审为准'),
            ('`SetState` / `SetClockText` 的最终签名未列入附录 A', '按建议签名预留，接口评审后补录附录 A'),
        ],
        demo='`index.html` 72–105 行（`header.kiosk-bar`）；`styles.css` 29–80 行、686–704 行紧凑规则；`app.js` `renderAutoStatus`、`renderFoot`',
        complexity='中（7+1 类控件装配、状态分段更新、角标溢出）',
        file_note='`CyTopBar`、`CyTopBarOptions`、品牌区/摘要/按钮组布局与 `OnAction` 分发',
        extra_files=[('ui/cy_top_bar_renderer.go', '可选拆分：渲染器与顶栏布局（主文件过长拆分）')],
    ),

    dict(
        id='C08', name='CyAutoStatusPill', layer='navigation', file='cy_auto_status_pill.go',
        ep='`el-tag`（可点击状态标签）+ 状态指示', priority='P0', interactive=True,
        pos='顶栏左侧常驻的「自动运行状态胶囊」：既是当前运行模式的唯一常驻指示灯（手动暂停 / 自动运行中 / 警告），也是登录自检与运行接收配置的统一入口（点击触发 `check-open`）。',
        base='''pill := ui.NewCyAutoStatusPill(ui.CyAutoStatusPillOptions{
    Running:       store.AutoRun,                                            // false=手动/暂停；true=自动运行
    LastAutoAt:    lastAutoAt,                                               // "15:08:00" 或空
    PausedSubText: "手动模式 · 点击「开始」进入无人值守",                      // 暂停态副文
    OnTapped:      func() { ctrl.OpenSelfCheck(false) },                     // check-open
})''',
        base_note='胶囊是受控展示 + 单一回调：不判断是否可用、不切换运行模式；可用性/启停确认在控制器（§3.2.1）。`Running=true` 时主文为「无人值守 · 自动运行中」，`LastAutoAt` 非空显示「最近自动推进 HH:mm:ss」，否则「已连接 · 自动推进就绪」。',
        typical=[
            ('手动模式（默认态）', '`Running:false` → 琥珀底「手动模式 · 已暂停」；副文取 `PausedSubText`'),
            ('自动运行中', '`Running:true` → 绿色底「无人值守 · 自动运行中」，副文显示最近推进时间或就绪文案'),
            ('部分不可用警告', '控制器在 `Running:true` 且部分可用时仍展示运行态；点击进入自检查看可用性徽标（不新增独立视觉态，保持规格参数集合）'),
            ('点击入口', '任意状态下点击 → `OnTapped` → 打开 O1 自检/接收配置弹层（再次点击已选中项无副作用）'),
        ],
        slots=None,
        events=[('`OnTapped`', '`func()`', '点击胶囊时回调一次（抬起触发）；控制器据此打开自检/配置弹层（`check-open`）。')],
        methods_extra=[('`SetState(running bool, lastAutoAt string)`', '更新运行态与最近推进时间（规格 §5 使用说明；签名待冻结）')],
        custom=[
            ('运行态', '`Running`', 'false=琥珀底「手动模式 · 已暂停」；true=绿底「无人值守 · 自动运行中」'),
            ('最近推进时间', '`LastAutoAt`', '`HH:mm:ss` 或空；仅 Running 且非空时显示「最近自动推进 HH:mm:ss」，否则显示「已连接 · 自动推进就绪」'),
            ('暂停副文', '`PausedSubText`', '默认「手动模式 · 点击「开始」进入无人值守」；可按场景覆盖（规格 §3.3 见对应表）'),
        ],
        notes=[
            '胶囊不显示「开始/暂停」文字按钮：启停入口是顶栏的启停图标按钮（C20）；胶囊点击只打开自检/配置。',
            '不要在胶囊内自行判断可用性：可用性徽标分别显示在三张数据卡头部（C09 mini，§3.3）。',
            '最近自动推进时间只在自动运行且非空时显示；不要在手动模式显示过期时间。',
            '状态必须有文字（不能只有颜色/圆点）：主文与副文已承载语义。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`time`（仅格式化）；C01 令牌、C02 图标',
        deny='业务包；C30/C31（弹层由控制器打开，胶囊不持有弹层引用）；C07（由顶栏内嵌，不反向依赖）',
        api_note='`SetState` 见规格 §5 使用说明但未列入附录 A，签名待冻结【待确认】。',
        state=[
            '两态显示逻辑：`Running=true`（绿）与 `Running=false`（琥珀）；`LastAutoAt` 只影响 true 态的副文。',
            '`SetState` 值未变化时不重绘；`Running` 切换时同时重算主文、副文、底色与圆点色。',
        ],
        style=[
            '胶囊圆角 99（全圆角），高约 44px（触摸目标达标）；左圆点 + 主文 13px 粗 + 副文 11.5px 次行。',
            '配色取 §1.3：自动运行 `st-done #16a34a / #e8f7ed`；手动暂停 `st-warn #d97706 / #fff7e8`；文字与底色对比度 ≥4.5:1。',
            '可选呼吸动效（P1）：绿点明暗脉冲，按 `fyne.NewAnimation` 实现，可关闭。',
        ],
        a11y=[
            '触摸目标高 ≥44px、宽随文字；具备 `OnTapped` 实现，键盘可触发。',
            '读屏语义建议包含模式 + 动作（如「手动模式 · 已暂停，打开自检与运行配置」）——由 A11yLabel 提供。',
            '状态不单靠颜色：主文文字直接表达「手动模式 · 已暂停 / 无人值守 · 自动运行中」。',
        ],
        tests=[
            ('功能', 'Given `Running:false` When 构造并布局', '琥珀底；主文「手动模式 · 已暂停」；副文为 `PausedSubText` 默认文案'),
            ('状态', 'Given `Running:false` When `SetState(true, "15:08:30")`', '切为绿底、主文「无人值守 · 自动运行中」、副文「最近自动推进 15:08:30」'),
            ('状态', 'Given `Running:true, LastAutoAt:""` When 构造', '副文为「已连接 · 自动推进就绪」'),
            ('触摸', 'Given 胶囊已显示 When 点击胶囊区域', '`OnTapped` 触发一次；点击顶栏其他区域不触发'),
            ('边界', 'Given `SetState(true, "15:08:30")` 后再次传入相同值', '不触发重绘（值比较命中）'),
        ],
        accept=[
            '两种运行态的文案、配色与 §5 参数表/§3.3 一致；`LastAutoAt` 为空时副文正确回退。',
            '点击胶囊触发且仅触发 `OnTapped` 一次；胶囊不自行打开/关闭任何弹层。',
            '触摸目标高 ≥44px；文字对比度 ≥4.5:1；状态为「颜色 + 文字」双编码。',
            '`SetState` 更新后不重建顶栏其他区域。',
        ],
        tbd=[
            ('`SetState(running, lastAutoAt)` 的最终签名未列入附录 A', '按 `SetState(running bool, lastAutoAt string)` 预留；冻结时补录'),
            ('是否存在「部分不可用但自动运行」的独立视觉态规格未定义', '默认复用绿色运行态，具体可用性由 `check-open` 弹层展示；如需独立状态需补规格'),
        ],
        demo='`index.html` 81 行 `#autoStatus`；`styles.css` `.kb-auto` 段；`app.js` `renderAutoStatus`（约 727 行）',
        complexity='低',
        file_note='`CyAutoStatusPill`、`CyAutoStatusPillOptions`、两态渲染与 `SetState`',
    ),
]
