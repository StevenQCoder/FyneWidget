# -*- coding: utf-8 -*-
"""01 基础层：C01 CyTheme、C02 CyIcon"""

DATA = [
    dict(
        id='C01', name='CyTheme', layer='basic', file='cy_theme.go',
        ep='`el-config-provider`（ConfigProvider）', priority='P0', interactive=False,
        pos='全局主题对象：把 §1.3 的颜色 / 字体 / 字号 / 断点令牌封装为 `fyne.Theme` 实现，供全部 Cy 组件统一取色、取字与判定档位；是唯一允许集中声明原始色值的地方。',
        base='''// 启动时设置一次（main 或 app 初始化阶段）
pal := ui.DefaultCyPalette()
theme := ui.NewCyTheme(ui.CyThemeOptions{
    Palette:     pal,
    FontRegular: fonts.NotoSansSCRegular, // go:embed，务必含中文字形
    FontBold:    fonts.NotoSansSCBold,
    FontMono:    fonts.MonoRegular,
    BaseScale:   14,
    Compact:     false,
    Breakpoint:  ui.BPWide,
})
a.Settings().SetTheme(theme)''',
        base_note='`NewCyTheme` 只构造主题对象；必须再交给 `a.Settings().SetTheme(theme)` 才生效，且要在创建任何 Cy 组件之前完成。之后组件内部通过 `theme.Color(...)` / `theme.Font(...)` / `theme.Size(...)` 取值，示例里需要显式颜色时直接用调色板字段（如 `pal.Primary`）。',
        typical=[
            ('全局默认（1920×1080）', '`Palette: DefaultCyPalette()`，`BaseScale: 14`，`Compact: false`，`Breakpoint: BPWide`；顶栏 `ShowMeta=true`（§1.4）'),
            ('1366×768 工控机', '`Compact: true`，`Breakpoint: BPCompact`，`BaseScale: 13.5`；卡片头更紧凑、顶栏图标 44px'),
            ('1401–1500 中间档', '`Compact: false`，`Breakpoint: BPMedium`，`BaseScale: 14`；仅隐藏 `ShowMeta` 等 Medium 规则'),
        ],
        events=[('—', '—', '主题对象不抛出事件；窗口宽度跨 1400/1500 时由 C04 `OnBreakpoint` 通知控制器，再切换主题档位并重绘。')],
        methods_extra=[
            ('`Breakpoint()`', '返回当前断点 `Compact / Medium / Wide`（附录 A 已冻结）'),
            ('`SetCompact(compact bool)`', '切换紧凑档并联动字号基调（规格 §5 状态变化提到；签名待冻结）'),
        ],
        custom=[
            ('颜色', '`CyThemeOptions.Palette`', '整套 §1.3 令牌（21 个颜色项）；组件不得各自改色'),
            ('字体', '`FontRegular / FontBold / FontMono`', '三套 `go:embed` 资源；分别用于常规、粗体、等宽数字/编号'),
            ('字号基调', '`BaseScale`', '13.5 / 14 / 15 三档；各组件字号令牌随其缩放'),
            ('档位', '`Compact` + `Breakpoint`', '决定 C07 `ShowMeta`、C04 行高 256/242、紧凑间距等；判定依据是窗口宽度不是 DPI'),
        ],
        notes=[
            '先 `SetTheme` 后建组件：主题替换不会回溯已创建组件的私有颜色副本，运行时热切换未在规格中定义（见 §10）。',
            '字体必须含中文字形：Fyne 默认字体无 CJK，缺字会显示豆腐块；子集范围与 OFL 合规见规格 §7.2 R4 / Q2。',
            '组件内禁止直接写十六进制色值：所有颜色经 `CyTheme` 取用；确需组件私有色时必须来自规格 §5 参数表并声明为包内常量。',
            '断点判定以窗口宽度 1400 / 1500 为界（§1.4），不要读取系统缩放系数推断。',
        ],
        allow='`fyne.io/fyne/v2`（`Theme`、`ThemeVariant`、`ThemeColorName`、`ThemeSizeName`、`TextStyle`、`Resource`）；标准库 `image/color`、`embed`',
        deny='任何业务包（controller / store / service）、任何具体 Cy 组件（主题不反向依赖组件）、网络与文件 I/O',
        api_note='`CyTheme` 必须满足 `var _ fyne.Theme = (*CyTheme)(nil)`；令牌常量表放同包 `cy_theme_tokens.go`（建议，见 §2）。',
        state=[
            '主题对象构造后按只读使用；`Color/Font/Size/Icon` 不得返回 nil（未知 ColorName 返回稳定中性色，未知字体回退到 `FontRegular`）。',
            '宽屏档位由外部控制器在 `C04.OnBreakpoint` 回调中切换；主题本身不监听窗口事件。',
        ],
        style=[
            '令牌值逐项对应 `styles.css :root`（规格 §1.3 表）：`bg #f4f6fa`、`surface #ffffff`、`border #e5e9f0`、`text #1a2434`、`primary #2563eb`、`bar #111a2b` 等 21 项。',
            '`Color(ThemeColorName)` 映射：Background→`bg`、Foreground→`text`、Button→`primary`、InputBackground/InputBorder→透明或 `surface`（C25 自绘外框，见 C25 规格）、Separator→`border`、ScrollBar→`#c9d3e2`、PlaceHolder→`text3` 等。',
            '`Size(ThemeSizeName)` 映射按 §1.3 字号令牌：Text 14、SubText 12.5、Caption 11.5、Heading 19、Padding 12、InnerPadding 8、InputBorder 1、ScrollBar 9、InlineIcon 18。',
        ],
        a11y=[
            '主题是全局对比度的唯一来源：正文与背景对比度 ≥4.5:1；修改 `Palette` 后必须重跑对比度检查并全部通过。',
            '状态色不能是唯一区分手段：同色系令牌还需配合文字或图标（各组件规格已内置双编码）。',
        ],
        tests=[
            ('功能', 'Given 默认调色板 When `NewCyTheme(...)` 后读取 `Color(Background)/Color(Foreground)/Color(Primary)`', '依次得到 `#f4f6fa` / `#1a2434` / `#2563eb`，与 §1.3 一致'),
            ('边界', 'Given `CyThemeOptions{}` 零值 When 构造主题', '自动使用 `DefaultCyPalette()` 与内嵌字体，不 panic'),
            ('状态', 'Given 宽屏主题 When 调用 `SetCompact(true)` 并读取 `Breakpoint()` / `Size(Text)`', '断点变为 `compact`，字号随 `BaseScale=13.5` 生效'),
            ('功能', 'Given `FontBold` 为空 When 请求 `TextStyle{Bold:true}` 的字体', '回退到 `FontRegular`，不返回 nil'),
        ],
        accept=[
            '§1.3 的全部颜色令牌可经 `Color()` 取到且取值与表一致；`Background/Foreground/Button/InputBorder/Separator` 等映射与 §1.3 说明一致。',
            '三套字体资源非 nil，中文标题「创盈云枢 · 云印控制台」与数字「0123456789」渲染无缺字。',
            '`BaseScale` 三档与 `Compact` 切换后，C07 顶栏 / C05 卡头等字号与 §1.4 紧凑规则一致。',
            '组件内不存在业务逻辑或 controller/store 引用（依赖检查通过）。',
        ],
        tbd=[
            ('运行时热切换主题未在规格中定义', '默认仅启动时 `SetTheme` 一次；确需运行时切换时另立需求并补规格'),
            ('`SetCompact` 的最终签名与行为归属（主题自身或控制器）', '按「主题提供 `SetCompact`，控制器调用」实现，冻结前确认'),
        ],
        demo='`styles.css :root` 1–16 行、断点 270/274/687/705/856/892 行',
        complexity='低（令牌映射完整性 + 字体嵌入）',
        file_note='`CyTheme`、`CyThemeOptions`、`CyPalette`；实现 `fyne.Theme`',
        extra_files=[('ui/cy_theme_tokens.go（建议）', '`DefaultCyPalette()` 与 `ThemeColorName → 令牌` 映射表（§1.3）；文件名实现阶段确定【待确认】')],
    ),

    dict(
        id='C02', name='CyIcon', layer='basic', file='cy_icon.go',
        ep='`el-icon`（Icon）', priority='P0', interactive=False,
        pos='全应用唯一的矢量图标组件：内置 32 个 24×24 线性图标（`stroke-width 1.8`，圆头圆角），按「名称 + 尺寸 + 颜色 + 线宽」从 SVG 模板生成并按 `name|hex|stroke` 缓存为 `fyne.StaticResource`，用于卡片标题、按钮内容、弹层图标块与空态插图。',
        base='''pal := ui.DefaultCyPalette()

// 一般图标：卡片标题 17px、弹层 19–30px、大图标块 28–32px（见 §5）
ic := ui.NewCyIcon("printer", 18, pal.Primary)

// 运行中换图标 / 换色 / 换线宽
ic.SetName("check")
ic.SetColor(pal.Text3)
ic.SetStroke(2.0)''',
        base_note='图标不响应点击也不读取悬停态：需要可点击时改用 C20 `CyIconButton` 或由调用方包一层可点区域。颜色必须显式传入，与图标的语义一起由调用方负责。',
        typical=[
            ('卡片标题图标', '`NewCyIcon("activity", 17, pal.Primary)`；紧凑档 15px（C05 内部按断点取值）'),
            ('弹层图标块内图标', '`NewCyIcon("alert", 30, pal.StBlocked)`；块 58×58 圆角 15 由 C32 绘制'),
            ('空状态插图', '`NewCyIcon("box", 24, pal.Text3)`；C14 内部使用（48×48 图标块）'),
            ('按钮内前置图标', '由 C19/C20 按 `Icon` 字段内部绘制（13–16px），业务代码不直接 new'),
        ],
        events=[('—', '—', '图标本身不抛出点击事件；如需点击使用 C20 CyIconButton，或由父组件实现 Tappable。')],
        methods_extra=[('`SetSize(size float32)`', '更新边长（11–32px）；`MinSize` 随之为 `size×size`（规格 §5 提到；签名待冻结）')],
        custom=[
            ('名称', '`NewCyIcon(name, …)` / `SetName`', '32 个内置图标名之一；表外名称回退为 `info` 并在调试日志告警'),
            ('尺寸', '`size` / `SetSize`', '11–32px；规则：卡片标题 17（紧凑 15）、顶栏图标 21（紧凑 19）、按钮 13–16、弹层图标块 28–30、空态 24'),
            ('颜色', '`color.Color` / `SetColor`', '由调用方按语义取令牌（如 `pal.Primary`、`pal.Text3`）'),
            ('线宽', '`StrokeWidth` / `SetStroke`', '1.5–2.2，默认 1.8'),
        ],
        notes=[
            '可用图标名（32 个）：`printer` `tasks` `device` `settings` `alert` `check` `info` `x` `refresh` `block` `top` `reprint` `link` `clock` `box` `activity` `shield` `save` `pause` `play` `search` `barcode` `calendar` `log` `qr` `logout` `user` `dept` `help` `caret` `left` `right`。',
            'SVG 不支持 `currentColor` 着色：同一图标在不同颜色/线宽下是不同缓存项，颜色由模板 `stroke` 注入后再光栅化。',
            '不要在一个图标上频繁交替颜色（每次都是新资源缓存项）；按钮的按下态由 C19/C20 绘制，不切换图标颜色。',
            '图标是装饰性还是信息性由使用位置决定：无文字伴随的图标必须由父组件提供 `A11yLabel`。',
        ],
        allow='`fyne.io/fyne/v2`、`fyne.io/fyne/v2/canvas`、`image/color`、`strings`、`sync`（缓存）',
        deny='业务包；C19/C20/C05 等其它组件（图标不得反向依赖使用者）；网络与磁盘（图标必须在编译期嵌入）',
        api_note='缓存键至少包含 `name|hex|stroke`（规格 §5 实现要点）；缓存需并发安全但只在主线程写入渲染资源。',
        state=[
            '`SetName/SetColor/SetStroke/SetSize` 只在值变化时使旧资源失效并重绘，无独立状态机。',
            '同一缓存键的资源全局复用；测试需要隔离缓存时通过包内 `resetIconCache()`（测试辅助，非公开）。',
        ],
        style=[
            'SVG 视图盒 24×24，`fill:none`、`stroke-linecap:round`、`stroke-linejoin:round`；默认线宽 1.8（规格与 DEMO `.svg-sprite` 一致）。',
            '尺寸映射（规格 §5 使用说明）：卡片标题 17（紧凑 15）、顶栏按钮内 21（紧凑 19）、历史重打 18、退出登录 19、弹层图标块 30、登录二维码方式图标 19、提示条图标 16、Toast 图标 19。',
        ],
        a11y=[
            '图标本身无文本、不可聚焦；当它单独承载信息时（无相邻文字），使用它的组件必须为该控件设置语义（如 C20 的 `A11yLabel`）。',
            '不依赖颜色传达状态：图标旁应有文字或该图标本身语义明确（如 `check` 配「已打印」）。',
        ],
        tests=[
            ('功能', 'Given 名称 `"printer"`、尺寸 18、主色 When `NewCyIcon` 并取 `MinSize()`', '返回 `18×18`，且缓存中存在对应资源'),
            ('回归', 'Given 32 个内置名称 When 逐个构造', '全部成功且无回退告警；图标列表与 §5 C02 名称表一一对应'),
            ('边界', 'Given 表外名称 `"not-exist"` When 构造', '不 panic，回退 `info` 并输出一次调试日志'),
            ('状态', 'Given 已构造图标 When `SetColor(red)` 后再 `SetColor(red)`', '第二次不触发重绘（值未变化）；换色后缓存新增一项'),
        ],
        accept=[
            '32 个图标名与规格 §5 列表一致，缺任一即不通过。',
            '`stroke="currentColor"` 不出现在最终资源中：每个资源都是具体颜色值。',
            '同一 `name|hex|stroke` 连续构造 1000 次不新增长期缓存项（命中缓存）。',
            '改色、改尺寸或改线宽后 `MinSize` 与绘制同步更新，无残留旧图。',
        ],
        tbd=[
            ('图标源文件组织（`go:embed` 目录、命名、默认线宽是否统一 1.8）', '文档按「32 个 24×24 SVG 模板、编译期嵌入」约定；路径实现阶段确认（TBD-04）'),
            ('表外图标名的回退策略（回退 `info` 还是空白）', '默认回退 `info` + 调试日志，可评审调整'),
        ],
        demo='`index.html` 1–44 行 SVG sprite（32 symbol）；`app.js` `icon()` 与 `render*` 调用',
        complexity='中（SVG 模板解析/着色、资源缓存、并发安全）',
        file_note='`CyIcon`、SVG 模板着色、静态资源缓存、`SetName/SetColor/SetStroke/SetSize`',
        extra_files=[('ui/cy_icons_data.go（建议）', '`go:embed` 的 32 个图标源（内嵌字符串或 embed 目录）；路径与格式实现阶段确定【待确认】')],
    ),
]
