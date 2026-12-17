# -*- coding: utf-8 -*-
"""04 数据展示层：C09–C18"""

DATA = [
    dict(
        id='C09', name='CyStatusTag', layer='display', file='cy_status_tag.go',
        ep='`el-tag`（`type` / `effect` / `round`）', priority='P0', interactive=False,
        pos='全应用统一的状态标签：把 16 个业务状态键映射为「文字 + 色点 + 语义色底」的胶囊；卡片头、表格单元格、弹层摘要与列表项里的状态一律经它渲染，保证同一状态在全应用同色同文。',
        base='''tag := ui.NewCyStatusTag("running") // → 「打印中」（蓝底蓝点）
next := ui.NewCyStatusTag("queued")  // → 「待打印」（灰蓝）
ok := ui.NewCyStatusTag("enabled")    // → 「已启用」（绿）

// 业务状态变化后由控制器更新
tag.SetStatus("printed") // → 「已打印」''',
        base_note='16 个状态键与默认文案/配色见规格 §5 C09 参数表与 §3.3；业务代码只传状态键，不要自己拼颜色与文案。需要非状态类小标签（如「重打」「N 项待打印」）时沿用同一组件样式，用 `Tone`/`Label`/`Size` 覆盖（传参方式见 §10）。',
        typical=[
            ('16 个状态键', '`running` `queued` `priority` `normal` `printed` `blocked` `processing` `pending` `completed` `held` `received` `enabled` `authed` `online` `offline` `idle`，具体文案与 Tone 见 §5 C09 表；表外状态回退 `queued`'),
            ('卡片头小标签（mini）', '`Size:"mini"`：用于「N 单 / N 项待打印」「在线 / 离线」「已认证」等头部计数与状态'),
            ('表格内状态', '历史/队列/操作日志（op-badge 风格）单元格使用普通尺寸；拦截记录的副行「原因：…」由 C16 行渲染，不由标签承担'),
            ('自定义文案覆盖', '如 `blocked` 需标注「重打」等业务化文案时以 `Label` 覆盖；`Tone` 可指定 neutral/running/priority/done/blocked/plain/info'),
        ],
        events=[('—', '—', '纯展示组件，无事件，不响应点击。')],
        methods_extra=[
            ('`SetStatus(status string)`', '按状态键更新文案与配色（未知键回退 `queued` 并记调试日志）'),
            ('`SetLabel(label string)`', '仅覆盖显示文字，不改状态色（如「重打」）'),
        ],
        custom=[
            ('尺寸', '`Size`：`normal` / `mini`', 'normal 用于单元格与摘要；mini 用于卡片头计数与状态（字号/内边距按 §5 表收紧）'),
            ('语义色', '`Tone`', '`neutral / running / priority / done / blocked / plain / info`；由状态默认映射，可被覆盖'),
            ('文案', '`Label`', '覆盖默认状态文案（默认取 STATUS 映射）'),
            ('读屏标签', '`A11yLabel`', '整块语义摘要（可选）；文本本身可读时无需重复设置'),
        ],
        notes=[
            '不要新增 16 键之外的状态：确需新状态先补规格 §3.3 映射表，再改组件字典。',
            '色点与文字必须同时存在：不要只画色点或只改底色来表意。',
            '同一状态在不同页面必须同文案同色（如 `blocked` 在历史筛选与操作日志中同为「已拦截」）。',
            '空字符串或不存在的状态键不得导致 panic：回退 `queued` 并记录调试日志。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌',
        deny='业务包；任何需要状态判断的容器（映射表只读常量，不引用 controller/store）',
        api_note='附录 A 冻结的构造为 `NewCyStatusTag(status string) *CyStatusTag`；`Label/Tone/Size/A11yLabel` 的覆盖入口与 `SetStatus/SetLabel` 签名未列入附录 A，见 §10。',
        state=[
            '无内部状态机：显示 = 状态映射字典查表（`Status → {Label, Tone}`），`SetStatus/SetLabel` 后立即重绘。',
            '状态切换时宽度变化（如「打印中」→「已拦截」），`MinSize` 随文本重新计算，父布局自动重排。',
        ],
        style=[
            '胶囊圆角 99，内边距约 4×8（mini 更紧），左侧 6px 圆点 + 文字 12px 粗（mini 11px）。',
            '七个 Tone 配色取 §1.3 状态色组：running `#2563eb/#eaf1ff`、priority `#d97706/#fff4e4`、done `#16a34a/#e8f7ed`、blocked `#dc2626/#fdecec`、neutral `#64748b/#f0f3f8`、warn `#d97706/#fff7e8`、plain 白底 `border` 描边 `text2`。',
        ],
        a11y=[
            '状态语义以文字为准：色点/底色只是辅助，去掉颜色后文字仍可完整判读。',
            '文字与底色对比度 ≥4.5:1。',
        ],
        tests=[
            ('功能', 'Given 16 个状态键 When 逐个 `NewCyStatusTag` 并布局', '每个键的文案、底色、圆点色与 §5 C09 表一致；无 panic'),
            ('边界', 'Given `"unknown"` When 构造并记录调试日志', '回退为 `queued` 的文案与配色，日志出现一次告警'),
            ('状态', 'Given `running` When `SetStatus("printed")`', '文案变「已打印」、色点与底色变绿系；`MinSize` 宽度随新文案变化'),
            ('状态', 'Given `blocked` When `SetLabel("重打")`', '仅文案变为「重打」，底色/色点仍为红系 blocked'),
        ],
        accept=[
            '16 个状态键的默认文案与色值与规格 §3.3 / §5 C09 完全一致。',
            'mini 与 normal 两档在卡片头/表格中的尺寸与 §6.9 度量一致（mini 不撑高 34px 表头）。',
            '未知状态回退 `queued` 且不崩溃；`SetStatus/SetLabel` 生效。',
        ],
        tbd=[
            ('`Size` / `Tone` / `Label` 的传参方式与 `SetStatus/SetLabel` 签名未列入附录 A', '默认保留 `NewCyStatusTag(status)` 并在 Options 化或 setter 冻结后统一；本文按参数表描述能力'),
        ],
        demo='`app.js` `STATUS`（9 行）与 `tag()` 调用点；`styles.css` `.tag-*` 段',
        complexity='低（字典映射与胶囊绘制）',
        file_note='`CyStatusTag`、状态字典、胶囊绘制、`SetStatus/SetLabel`',
    ),

    dict(
        id='C10', name='CyStatTile', layer='display', file='cy_stat_tile.go',
        ep='`el-statistic`', priority='P0', interactive=False,
        pos='统计信息卡内的 2×2 指标块：语义色图标块 + 指标名 + 大号数值。固定四种业务语义（发货 slate / 打印中 blue / 待打印 amber / 已打印 green），数值由控制器按所选统计日期重算后写入。',
        base='''tile := ui.NewCyStatTile(ui.CyStatTileOptions{
    Label: "发货",   // 发货 / 打印中 / 待打印 / 已打印
    Value: "21",     // 已格式化的整数字符串
    Tone:  "slate",  // slate | blue | amber | green
    Icon:  "box",    // box | printer | tasks | check
})
// 统计日期变化后由控制器重算并更新
tile.SetValue("22")''',
        base_note='`Tone` 与 `Icon` 与指标一一对应（勿混搭）：发货 slate/box、打印中 blue/printer、待打印 amber/tasks、已打印 green/check。`Value` 是显示串，千分位/单位由调用方格式化。',
        typical=[
            ('统计信息卡（2×2）', '四块按「发货 / 打印中 / 待打印 / 已打印」顺序排布，间距 9（Compact 7）；完整数值口径见规格 §5 C10 与 §2.3.2 统计说明'),
            ('数值刷新', '点击统计日期触发 C34 后控制器重算四值并分别 `SetValue`，不重建卡片'),
            ('零值展示', '`Value:"0"` 正常显示 0，不隐藏、不显示占位符'),
        ],
        events=[('—', '—', '纯展示，无事件。')],
        methods_extra=[('`SetValue(v string)`', '更新数值文本并重设 `MinSize`（数值字号 20，Compact 19）')],
        custom=[
            ('语义色', '`Tone`：`slate / blue / amber / green`', '决定图标块底色与数值色（§1.3 状态色组）'),
            ('图标', '`Icon`', '对应 4 个图标名之一（box/printer/tasks/check）'),
            ('标签', '`Label`', '指标名（卡片脚注显示统计口径与日期）'),
        ],
        notes=[
            'Tone 与 Icon 的对应关系属于业务语义，不得自由搭配（例如「已打印」不能配 amber）。',
            '统计卡是唯一承载四值的位置；不要在其他卡片重复堆叠这四个数字。',
            '数值字号 ≥20px（§1.4 关键数值），Compact 19px；数值过长时不得折行（截断会误导，应保证宽度）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标',
        deny='业务包；统计计算（数值由控制器算好传入）；C04/C05（由父容器排版）',
        api_note='`NewCyStatTile(o CyStatTileOptions) *CyStatTile` 见附录 A；`SetValue` 见规格 §5 使用说明，签名待冻结【待确认】。',
        state=[
            '无状态；`SetValue` 值未变化不重绘。',
            '`MinSize`：宽 = 图标块 + 间距 + max(标签宽, 数值宽)；高按最小 56–60 自适应（内边距 9×11，Compact 8×9）。',
        ],
        style=[
            '图标块约 34×34（Compact 32）圆角 10，底为 Tone 浅色、图标为 Tone 深色。',
            '标签 12px `text2`（Compact 11.5）；数值 20px 粗等宽（Compact 19）；底色 `surface2`、1px `border`、圆角 10。',
        ],
        a11y=[
            '标签 + 数值为完整语义（读屏顺序：指标名 → 数值）；图标为装饰。',
            '数值与标签对比度 ≥4.5:1；不单靠颜色区分四项指标（标签文字已区分）。',
        ],
        tests=[
            ('功能', 'Given 四块分别 slate/blue/amber/green When 布局', '图标块底色、图标与数值色与 §1.3 对应；2×2 排列（由父容器 C04 决定）'),
            ('状态', 'Given `Value:"21"` When `SetValue("305")`', '文本变 305；`MinSize` 宽度随新值增大；不重建对象'),
            ('边界', 'Given `Value:"0"` When 构造', '显示 0，无占位符、无空白'),
            ('边界', 'Given `Label:""` When 构造', '不 panic；标签区宽度为 0，数值仍显示'),
        ],
        accept=[
            '四种 Tone/Icon 配色与规格 §1.3 状态色一致；字号（20/19）与内边距符合 §6.9。',
            '`SetValue` 正确更新且不重建；零值显示正常。',
            '不响应点击，不引入业务依赖。',
        ],
        tbd=[
            ('`SetValue` 签名与 `Value` 是否允许数字类型重载', '默认按字符串 `SetValue(v string)`；需要数值态时由调用方格式化'),
        ],
        demo='`index.html` 139–148 行 `#statRow`；`app.js` `renderStats`（823 行）；`styles.css` 187–198 行 `.stat-*`',
        complexity='低',
        file_note='`CyStatTile`、`CyStatTileOptions`、图标块与数值绘制、`SetValue`',
    ),

    dict(
        id='C11', name='CyProgressBar', layer='display', file='cy_progress_bar.go',
        ep='`el-progress`（`percentage` / `stroke-width` / `color` / `status`）', priority='P0', interactive=False,
        pos='水平进度条：当前任务打印进度（8px 渐变条，主色）与系统信息卡的内存/硬盘/CPU 占用条（6px，自动阈值变色）、碳带余量小条（warn）；圆角轨道 + 填充，`Animate` 可关。',
        base='''bar := ui.NewCyProgressBar(ui.CyProgressBarOptions{
    Value:   64,
    Max:     100,
    Height:  8,         // 5–12；系统占用条与碳带条用 6
    Tone:    "primary", // primary 渐变；auto 按阈值变色
    Animate: true,      // 450ms 补间（P1，可关）
})
// 自动推进后更新
bar.SetValue(72)''',
        base_note='`Tone="auto"` 时颜色随占比变化：<60 绿（done）、60–79 琥珀（warn）、≥80 红（err）；系统占用条使用 auto。当前任务进度固定用 `primary` 渐变。百分比文字不由进度条绘制：由上方「进度头」文本（如「进度 64%」）给出。',
        typical=[
            ('当前打印任务进度', '`Tone:"primary"`、`Height:8`、`Animate:true`；上方进度头「打印进度 · EPSON LQ-630KII」+ `64%`（主色等宽）'),
            ('系统占用率（内存/硬盘/CPU）', '`Tone:"auto"`、`Height:6`；与「已用 / 总量」文本和百分比同区展示，阈值变色'),
            ('碳带余量', '`Value:23`、`Height:6`、`Tone:"warn"`；数值另由摘要行「23% · 偏低」文字表达'),
            ('值变化限制', '`SetValue` 传入越界值会被钳制到 `[0, Max]`；`Max<=0` 按 100 处理'),
        ],
        events=[('—', '—', '纯展示，无事件。')],
        methods_extra=[('`SetValue(v float32)`', '更新占比；变化时重绘，`Animate=true` 时播放 450ms 补间（P1）')],
        custom=[
            ('色调', '`Tone`：`auto / primary / done / warn / err`', 'auto 按阈值：<60 done(绿)、60–79 warn(琥珀)、≥80 err(红)；primary 为蓝渐变 `#3b82f6→#1d4ed8`'),
            ('高度', '`Height`：5–12 px', '当前任务 8；系统占用与碳带 6'),
            ('轨道色', '`TrackColor`', '默认 `#e8eef8`（内存条 `#edf1f6` 由调用方传入）'),
            ('动画', '`Animate`', '450ms 补间；关闭后立即跳变（P1 增强，不影响验收）'),
        ],
        notes=[
            '必须有配套的百分比文本：进度条自身不显示数字，不可作为唯一信息源（无障碍与读屏要求）。',
            '`Value` 超界不报错只钳制；不要在组件外自行计算百分比。',
            '系统占用条的「已用/总量」文本与阈值色由调用方提供，进度条不负责格式化字节单位。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`animation`、`layout`、`theme`、`image/color`、`math`；C01 令牌',
        deny='业务包；采样/统计逻辑（数值由控制器注入）',
        api_note='`NewCyProgressBar(o CyProgressBarOptions) *CyProgressBar` 见附录 A；`SetValue` 见规格 §5 使用说明，签名待冻结【待确认】。',
        state=[
            '无状态机；内部记录当前显示值（动画期间为插值）。`SetValue` 目标值与显示值相同时不重绘。',
            '`Animate=true` 且已有显示值时播放 450ms 补间（`fyne.NewAnimation`）；首次绘制直接落到目标值，不播动画。',
            '`Tone="auto"` 在目标值变化时重算颜色：`pct = Value/Max*100`；`<60` done、`<80` warn、其余 err（边界 60 与 80 分别归入 warn、err）。',
        ],
        style=[
            '轨道：圆角 99、高 `Height`、色 `TrackColor`（默认 #e8eef8）；填充：圆角 99、渐变（primary）或纯色（auto/warn 等）。',
            '宽度由父布局分配（通栏），无最小宽度要求；上下外边距由容器控制。',
        ],
        a11y=[
            '进度条不可聚焦；语义由相邻百分比文本承担（如「进度 64%」「内存使用率 62%」）。',
            '纯色/渐变条不单独表意：阈值色必配百分比数字与文字（已用/总量）。',
        ],
        tests=[
            ('功能', 'Given `Value:64, Max:100, Tone:"primary"` When 布局', '填充长度为轨道宽的 64%；渐变自 `#3b82f6` 至 `#1d4ed8`'),
            ('状态', 'Given `Tone:"auto"` When 依次 `SetValue(59)`/`60`/`79`/`80`', '填充色依次 done(绿) / warn(琥珀) / warn(琥珀) / err(红)'),
            ('边界', 'Given `Value:150` 或 `-5` When 设置并读取占比', '钳制为 100% / 0%，无 panic'),
            ('状态', 'Given `Animate:false` When `SetValue`', '立即重绘到新值，不创建动画；`Animate:true` 时约 450ms 后到达'),
        ],
        accept=[
            '`Value/Max` 归零的安全处理与钳制逻辑正确（`Max<=0` 按 100）。',
            'auto 三档阈值（60/80）与颜色符合 §5 C11；高度 8/6、圆角 99。',
            '不显示也不格式化数字；关闭动画功能与验收不受影响。',
        ],
        tbd=[
            ('`SetValue` 签名与 `Animate` 默认值（规格参数表未标默认）', '默认 `Animate:true`（P1 可关）；签名按 `SetValue(v float32)` 预留'),
        ],
        demo='`styles.css` `.progress`/`.progress-bar` 段；`app.js` `renderCurrent` / `renderSysInfo` 中占用条',
        complexity='低中（补间动画、阈值色切换）',
        file_note='`CyProgressBar`、`CyProgressBarOptions`、填充绘制、auto 阈值与 `SetValue`',
    ),

    dict(
        id='C12', name='CyDescriptionGrid', layer='display', file='cy_desc_grid.go',
        ep='`el-descriptions`（`column` / `border` / `direction`）', priority='P0', interactive=False,
        pos='多列键值网格：把同一分区内的若干「标签/值」按列排布并允许跨列，用于详情弹窗各分区、系统信息卡各子区（2/4/6 格）、默认打印机 6 格与弹层摘要块；支持 `boxed`（独立小格）与 `grid` 两种外观及 `compact` 紧凑档。',
        base='''// items 元素结构见 §5 C12：{Label, Value, Mono, Span, Tone}
grid := ui.NewCyDescriptionGrid(ui.CyDescriptionGridOptions{
    Columns: 2,        // 1–6
    Style:   "boxed",  // boxed：独立小格；grid：无明显分格
    Size:    "normal", // compact：小格内边距/字号收紧（系统信息卡用）
    Items:   items,    // Mono=true 以等宽渲染（单号/URI/版本号等）
})''',
        base_note='`Span` 让某项占多列（如「详情地址」「备注」跨两列）；空值由调用方先转为「—」再传入（组件不猜默认符号）。',
        typical=[
            ('详情弹窗分区', '`Columns:3`（Compact 时控制器改 2）、`Style:"boxed"`；发货单号/创盈编码/订单号等 `Mono:true`，地址与备注 `Span:2`'),
            ('当前系统信息', '每个子区一个 C12：操作系统 6 格、内存 4 格、硬盘 6 格、CPU 5 格、运行环境 6 格、其他系统信息 9 格；`Size:"compact"`，`Columns` 2/3/4 按宽度传入'),
            ('默认打印机', '`Columns:2`、6 个 `boxed` 小格：设备名称 / 型号 / URI / 端口 / 驱动 / 当前状态'),
            ('跨列项', '`Span:2` 的宽项独占一行剩余宽度；同一行剩余格子由后续项按顺序补齐'),
        ],
        events=[('—', '—', '纯展示，无事件。')],
        methods_extra=[
            ('`SetColumns(n int)`', '更新列数并重排（断点切换用）'),
            ('`SetItems(items …)`', '替换全部条目并重算 `MinSize`（条目类型名见 §10）'),
        ],
        custom=[
            ('列数', '`Columns`：1–6', '常用 2（详情/打印机）、3（详情宽屏）、4–6（系统信息）'),
            ('外观', '`Style`：`boxed` / `grid`', 'boxed：浅底 + 1px 边 + 圆角 8；grid：无独立底，仅排版'),
            ('密度', '`Size`：`normal` / `compact`', 'compact 收紧格内边距与字号（系统信息卡）'),
            ('等宽值', '`Items[].Mono`', '单号、编码、URI、版本、路径等以等宽字体渲染'),
            ('标签色调', '`LabelTone`', '标签文字色调（默认 `text3`；`Tone` 可对单值着色）'),
        ],
        notes=[
            '每格只放「标签 + 单值」；不要把按钮/输入放进网格（交互元素属于表单 C29 或列表 C13）。',
            '超长无空格串（URL、路径）必须允许换行或截断；不得撑破列宽导致网格溢出卡片。',
            '`Columns` 不得超过 6；`Span` 不得大于 `Columns`（越界按 1 处理）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`；C01 令牌',
        deny='业务包；数据格式化（调用方负责）；C04（网格自身按列排版）',
        api_note='`SetColumns` / `SetItems` 的签名与条目类型名未列入附录 A，见 §10。',
        state=[
            '无状态；`Columns`/`Items`/`Size` 变化后重排并重算 `MinSize`（宽度按每列最大项、高度按行累加）。',
            '行高按该行最高小格确定（boxed 时等高对齐）；`Span` 项跨列后其高度计入所在行。',
        ],
        style=[
            'boxed 小格：底 `surface2`、1px `border`、圆角 8、内边距约 7×9（compact 6×8）；标签 11px `text3`、值 12.5px `text` 粗（compact 12）。',
            'grid 风格：无底色与边框，标签/值排成两列，行距 6；`Mono` 值使用等宽字体。',
        ],
        a11y=[
            '条目按 Items 顺序逐格阅读（标签 → 值）；`Span` 项保持原位置顺序。',
            '值颜色（`Tone`）不得作为唯一状态表达，需配合文字含义（如「在线 · 就绪」）。',
        ],
        tests=[
            ('功能', 'Given `Columns:2`、5 个 Items（含 1 个 `Span:2`）When 布局', '共 3 行：跨列项独占一行，其余两行各两格；无重叠、无越界'),
            ('状态', 'Given `Columns:3` When `SetColumns(2)`', '重排为 2 列；`MinSize` 宽度按 2 列重算'),
            ('边界', 'Given `Span:9` 或 `Columns:0` When 构造', '`Columns` 归 1、`Span` 归 1，记调试日志，不 panic'),
            ('视觉', 'Given `Mono:true` 的值 When 绘制', '使用主题等宽字体（`theme.Font(Monospace)`）'),
        ],
        accept=[
            'boxed/grid 两种外观与 compact 密度符合 §5 C12；列数 1–6、Span 生效且不越界。',
            '每个小格标签/值顺序正确；空值显示「—」（由调用方保证）。',
            '`SetColumns/SetItems` 生效且不重建网格对象。',
        ],
        tbd=[
            ('条目类型名（如 `DescItem`）与 `SetItems` 参数类型未冻结', '数据侧按 §5 字段 `{Label, Value, Mono, Span, Tone}` 组织；类型名实现前补录附录 A'),
        ],
        demo='`index.html` 系统信息 `#sysInfoArea`；`app.js` `detailHTML` 的 `dt-kv`、`renderSysInfo`、`renderSettings` 的 `def-grid`',
        complexity='中（多列排版、跨列、行高对齐、MinSize 计算）',
        file_note='`CyDescriptionGrid`、`CyDescriptionGridOptions`、多列排版与 `SetColumns/SetItems`',
    ),

    dict(
        id='C13', name='CyDescriptionList', layer='display', file='cy_desc_list.go',
        ep='`el-descriptions`（纵向单列）/ 描述清单', priority='P0', interactive=False,
        pos='纵向键值行列表：`kv`（设备身份 8 行）、`boxed`（弹窗信息清单：Text2 行 + 右对齐值）、`summary`（设备状态摘要：图标 + 标签 + 右对齐语义色值，可选带小进度条）、`chip`（当前任务元信息胶囊行）；支持行分隔线、行内边距与标签列宽定制。',
        base='''list := ui.NewCyDescriptionList(ui.CyDescriptionListOptions{
    Variant:  "kv",        // kv | boxed | summary | chip
    Dividers: true,        // 行间 1px 分隔线
    Rows: []ui.KVRow{
        {Label: "设备厂商", Value: "EPSON"},
        {Label: "设备型号", Value: "LQ-630KII"},
        {Label: "序列号 / S/N", Value: "LQ63K2-20241108", Mono: true},
    },
})''',
        base_note='四类变体共用同一数据结构 `KVRow{Label, Value, Mono, Tone, Icon, Trailing}`：`Tone` 控制值色（ok / warn / err 等），`Trailing` 用于行尾附加内容（如 C11 碳带余量小条）。行内不放按钮；需要动作请用 C19 或 C16 行操作列。',
        typical=[
            ('设备身份信息（kv）', '8 行：设备厂商 / 型号 / 序列号 / 固件版本 / 设备 URI / 连接端口 / 驱动程序 / 在线起始；值等宽'),
            ('弹窗信息清单（boxed）', 'C32 `Rows` 复用本组件：拦截确认、重打说明、启停确认、退出确认、断连提示的键值清单，标签 `text2`、值右对齐'),
            ('设备状态摘要（summary）', '6 行：识别设备 / 设备状态（ok|err）/ 纸张规格 / 任务数据源（ok|err|warn）/ CUPS 作业 / 运行模式（ok|warn），再加「碳带余量 23% · 偏低」行（warn + `Trailing` 为 C11 6px 条）'),
            ('当前任务元信息（chip）', '胶囊式标签行（打印份数 / 纸张规格 / 开始时间），值加粗等宽'),
        ],
        events=[('—', '—', '纯展示，无事件。')],
        methods_extra=[('`SetRows(rows []KVRow)`', '替换全部行并重算高度；类型 `KVRow` 与 C32 `Rows` 同源（签名待冻结）')],
        custom=[
            ('变体', '`Variant`：`kv` / `boxed` / `summary` / `chip`', '决定行的排版与外观；同一列表不得混用变体'),
            ('分隔线', '`Dividers`', 'true 时行间绘制 1px `#eef1f6` 分隔线'),
            ('行内边距', '`RowPadding`', '行上下内边距；紧凑档传较小值'),
            ('标签列宽', '`LabelWidth`', '0=按内容自适应；固定宽度时值列对齐更整齐'),
        ],
        notes=[
            '`Value` 为空时显示「—」；数值必须由调用方带单位（如「56 份」「23% · 偏低」）。',
            '`summary` 的值右对齐且可带语义色；颜色只做辅助，值文本本身要能表达状态（如「在线 · 就绪」）。',
            '行高按触摸友好设置（约 40px，紧凑可压到 36）；不要把超过 8 行的长清单塞进一张卡（改用 C16 或分页）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标',
        deny='业务包；C11（碳带条由调用方作为 `Trailing` 传入，组件不直接 new）',
        api_note='`SetRows` 签名与 `RowPadding` 单位（px 数值或枚举）未列入附录 A，见 §10。',
        state=[
            '无状态；`SetRows` 后按新行数重算 `MinSize` 高度并刷新。',
            '`summary` 行的 `Trailing` 若提供，绘制在右侧值下方/旁侧（按规格：值右对齐、条在值下方宽约 110px）。',
        ],
        style=[
            'kv 行：高约 38–40，标签 12.5px `text2`、值 12.5px `text` 粗（等宽由 `Mono`）；分隔线 `#eef1f6`。',
            'boxed 行：底 `surface2` 或白底 + 1px 边，标签 13px `text2`、值 13.5px 粗；行内边距 9×0。',
            'summary 行：左侧图标 16px `text3` + 标签 13px `text2`；右侧值 13.5px 粗 + 语义色；小进度条 6px 高、宽约 110。',
            'chip 行：每项为圆角胶囊（底 `surface2`、1px `border`、高约 32），标签 10.5（仅宽屏显示）或隐藏、值 12px 粗。',
        ],
        a11y=[
            '行按 Rows 顺序阅读（标签 → 值）；`summary` 的图标仅为辅助，语义靠值文本。',
            'chip 变体标签字号小（10.5），宽屏隐藏时值本身须自解释（如「56 份」）。',
        ],
        tests=[
            ('功能', 'Given `Variant:"kv"`、8 行 When 布局', '8 行依次渲染，值等宽对齐；`Dividers:true` 时行间有 1px 分隔线'),
            ('功能', 'Given `Variant:"summary"` 且某行 `Tone:"warn", Trailing:bar` When 布局', '该行值为 warn 色，`Trailing` 绘制在值区；其余行值色默认 `text`'),
            ('边界', 'Given `Value:""` When 渲染', '显示「—」；行高不变'),
            ('状态', 'Given 5 行 When `SetRows(3 行)`', '高度缩为 3 行；旧行不再绘制'),
        ],
        accept=[
            '四种变体的排版/配色/字号与 §5 C13 与 §6.9 对齐（身份 8 行、摘要 6+1 行、chip 行等）。',
            '空值「—」、Mono 等宽、Tone 语义色、Trailing 附加项均按预期生效。',
            '总行数超出卡片高度时由父级滚动承接，组件自身不滚动。',
        ],
        tbd=[
            ('`RowPadding` 的类型（单值或上下值）与默认值、`SetRows` 签名未冻结', '按数值单值预留；实现前补录附录 A'),
        ],
        demo='`app.js` `renderDeviceSummary`（937 行）、`detailHTML` 的 `boxed` 清单（C32 Rows 同源）、`renderCurrent` 的 `.cur-meta`',
        complexity='中（四种变体 + 行内 Trailing + MinSize）',
        file_note='`CyDescriptionList`、四种变体绘制、`SetRows`',
        extra_files=[('ui/cy_description_list_renderer.go', '可选拆分：渲染器与四种变体行绘制（主文件过长拆分）')],
    ),

    dict(
        id='C14', name='CyEmpty', layer='display', file='cy_empty.go',
        ep='`el-empty`（`image` / `description`）', priority='P0', interactive=False,
        pos='空状态占位：图标 + 标题 + 一句说明。用于卡片无数据、查询无结果、筛选无记录等 6 个场景；文案必须逐字取自 DEMO，不得改写。',
        base='''empty := ui.NewCyEmpty(ui.CyEmptyOptions{
    Icon:        "box",
    Title:       "暂无发货任务",
    Description: "配置任务地址后将自动拉取",
})''',
        base_note='六处空态文案（逐字基线，完整版见规格 §5 C14 使用说明）：① `暂无发货任务` / `配置任务地址后将自动拉取`；② `设备当前空闲` / `队列中的任务将自动开始打印`；③ `打印队列为空` / `可通过「重新打印」把历史任务重新加入队列`；④ `暂无相关记录` / `切换上方筛选条件查看其他状态`；⑤ `暂无操作记录` / `执行相关操作后会自动记录在此处。`；⑥ 查询无结果 `未查询到匹配记录`（说明文案见规格 §5 C14）。',
        typical=[
            ('卡片空态', '放在 C05 主体、C16 `EmptyView` 中；`Compact:true` 时缩小图标与上下留白'),
            ('弹层空态（操作日志）', '无操作记录时在结果区展示 C14；不附按钮'),
            ('图标对应', '发货 `box`、空闲 `check`、队列 `tasks`、历史 `clock`、查询 `search`、操作日志 `log`'),
            ('禁止改写', '标题与说明是验收文案（§6.10 A10/A16/A17/A22）；如需调整先改规格与 DEMO'),
        ],
        events=[('—', '—', '纯展示，无事件。')],
        custom=[
            ('紧凑', '`Compact`', 'true：图标缩小（约 28）、上下留白减半，用于卡内较小区域'),
            ('图标', '`Icon`', 'C02 图标名（默认 `info`）'),
            ('文案', '`Title` / `Description`', '必须与 §5 C14 六组文案一致'),
        ],
        notes=[
            '空态不等于错误态：查询失败/地址无效用 C15 提示条，不要用 C14 冒充。',
            '空态卡片内不显示「新增/刷新」等按钮（DEMO 无空态操作）；刷新入口在顶栏或卡片工具区。',
            '数据恢复后由控制器整体替换主体内容（移除空态），组件本身不轮询。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`；C01 令牌、C02 图标',
        deny='业务包；任何按钮/交互逻辑',
        state=[
            '无状态；内容完全由参数决定。',
            '`MinSize`：宽 = max(标题宽, 说明宽) + 左右内边距；高 = 图标 + 间距 + 两行文本 + 上下留白（Compact 更小）。',
        ],
        style=[
            '图标 40px `text3`（Compact 28）；标题 13.5px 粗 `text2`；说明 12px `text3`，居中，可换行 2 行。',
            '上下留白约 24（Compact 14）；无底色、无边框（放在卡片/表格空区中）。',
        ],
        a11y=[
            '标题与说明为可读文本，图标仅装饰；整体不以图标单独表意。',
            '「暂无」类否定文本与背景对比度 ≥4.5:1（`text2`/`text3` 令牌已满足）。',
        ],
        tests=[
            ('功能', 'Given 发货空态参数 When 布局', '图标 40、标题与说明居中显示；两行文案与规格逐字一致'),
            ('视觉', 'Given `Compact:true` When 布局', '图标 28、上下留白约 14，高度较普通态明显减小'),
            ('回归', 'Given 6 组空态文案 When 与规格 §5 C14 原文比对', '全部逐字一致（含标点「。」），无改写'),
            ('边界', 'Given `Description:""` When 构造', '只显示图标与标题；不 panic'),
        ],
        accept=[
            '六处空态文案与规格 §5 C14 逐字一致；图标映射与场景对应。',
            'Compact 与普通两种密度的高度差异符合 §6.9；不撑破 C05 `BodyMinHeight`。',
            '组件不响应点击。',
        ],
        tbd=[
            ('第 ⑥ 组「未查询到匹配记录」的完整说明文案在规格中较长（含扫码查询说明）', '直接复制规格 §5 C14 使用说明原文；实现前由测试逐字核对'),
        ],
        demo='`app.js` `empty()` 调用点（`renderShipments`/`renderCurrent`/`renderQueue`/`renderHistory`/`renderQueryResult`/`renderOpLogs`）',
        complexity='低',
        file_note='`CyEmpty`、`CyEmptyOptions`、空态图标/两行文本绘制',
    ),

    dict(
        id='C15', name='CyAlert', layer='display', file='cy_alert.go',
        ep='`el-alert`（`type` / `title` / `description` / `show-icon`）', priority='P0', interactive=False,
        pos='提示条：左侧图标 + 标题 + 说明（富文本标记 `{b}…{/b}`、`{code}…{/code}`、`\\n`）+ 右侧行动作。主要承担主区顶部的地址告警条（warn/error，地址未配置或无效时占位，恢复后隐藏），也用于卡片内说明。DEMO 中的顶部告警条没有关闭按钮。',
        base='''alert := ui.NewCyAlert(ui.CyAlertOptions{
    Type:  "warn", // warn | error | ok | info
    Icon:  "alert",
    Title: "任务地址未配置 · 已暂停同步",
    Description: "页面加载前校验未通过：系统设置中尚未配置「打印任务数据获取接口」的任务地址。当前展示{b}本地演示数据{/b}，不拉取真实任务。",
    Actions: []ui.CyAlertAction{{
        Label:    "前往参数配置",
        OnTapped: func() { ctrl.SwitchView("settings") },
    }},
})''',
        base_note='`Type` 决定配色与默认图标：warn `#d97706/#fff7e8`、error `#dc2626/#fdecec`、ok `#16a34a/#e8f7ed`、info 为保留型（本期无实例）。地址三态：未配置→warn「任务地址未配置 · 已暂停同步」；无效→error「任务地址无效或无法连接 · 同步已阻断」+ 地址等宽展示；valid→隐藏且不占高度。',
        typical=[
            ('主区顶部告警条', '由 C03 `AlertBar` 承载：`Type` 随 `validateAddress` 三态变化；`Actions` 仅「前往参数配置」一个按钮；无关闭按钮'),
            ('卡片内校验提示', '设置页「打印任务数据获取接口」卡顶部：地址无效或未配置时显示，valid 时不出现'),
            ('文案富文本', '`{b}…{/b}` 加粗、`{code}…{/code}` 等宽（地址/单号）、`\\n` 换行；不解析 HTML'),
            ('行动作', '`Actions` 每项 `{Label, OnTapped}`；DEMO 顶部告警只有 1 个动作；>1 个时横排、间距 8'),
        ],
        events=[('`Actions[].OnTapped`', '`func()`', '点击条内动作按钮时回调（如「前往参数配置」→ 切换设置页）；告警条本身不可点、不可关')],
        methods_extra=[('`SetAlert(typ, title, desc string, actions []CyAlertAction)`', '整体替换告警内容（规格 §5 状态变化提到；签名待冻结）')],
        custom=[
            ('类型', '`Type`：`warn` / `error` / `ok` / `info`', '底色/图标/文字色；info 仅保留定义（规格 L4 无实例）'),
            ('图标', '`Icon`', '默认按 Type：warn/error→`alert`，ok→`check`，info→`info`'),
            ('富文本', '`Description` / `Summary`', '支持 `{b}`、`{code}`、`\\n`；`Summary` 为可选首行/摘要行（规格参数）'),
            ('动作', '`Actions[]`', '0–2 个文字动作；主色文字按钮，热区 ≥44px'),
        ],
        notes=[
            '顶部告警条不提供手动关闭：只能由地址校验结果驱动显示/隐藏（`valid` 时 `SetAlertVisible(false)` 或清空内容）。',
            '`Description` 只能使用 `{b}`、`{code}`、`\\n` 三种标记，禁止 HTML 与 Markdown。',
            '`Actions` 不用于危险操作（拦截/删除等），此类动作走 C32 确认弹窗。',
            '告警条文字必须与规格 §2.4.4 的原文一致（含地址等宽段）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`strings`；C01 令牌、C02 图标、C19（动作按钮内部样式）',
        deny='业务包；C30/C03（不自行定位或显示隐藏外层容器）',
        api_note='`SetAlert(type,title,desc,actions)` 见规格 §5 状态变化，签名与 `Actions` 元素类型名待冻结【待确认】。',
        state=[
            '无内部状态；`SetAlert`/`SetType` 变更后重算 `MinSize`（长说明自动换行，宽度随父容器）。',
            '渲染顺序：图标（20）→ 文本列（标题 14 粗 + 说明 12.5/行高 1.65）→ 弹性 → 动作按钮；无关闭按钮。',
        ],
        style=[
            '容器：圆角 10、内边距 9×12（卡内）/ 8×14（顶部条）、1px 边框取 Type 对应浅色；左侧无 4px 色条（与 Toast 区别）。',
            'warn：底 `#fff7e8`、边 `#f5dfae`、字 `#a3650b`；error：底 `#fdecec`、边 `#f3c4c4`、字 `#dc2626`；ok：底 `#e8f7ed`、边 `#b9e5c9`、字 `#16a34a`。',
            '标题 14px 粗；说明 12.5px（顶部条 13px）；富文本粗体继承文字色。',
        ],
        a11y=[
            '告警条文本必须能独立传达信息（图标仅辅助）：`Title` + `Description` 完整可读。',
            '动作按钮必须有清晰文字（不使用纯图标）；触摸热区 ≥44px。',
            '颜色 + 图标 + 文字三重表达（warn 与 error 文案也不同）。',
        ],
        tests=[
            ('功能', 'Given 地址未配置文案 When 构造并布局', '渲染 warn 样式；标题与说明逐字等于规格 §2.4.4 原文；出现「前往参数配置」按钮'),
            ('功能', 'Given `Description` 含 `{b}本地演示数据{/b}` 与 `{code}http://…{/code}` When 渲染', '对应片段粗体/等宽显示，其他文本正常'),
            ('事件', 'Given 告警条上的「前往参数配置」 When 点击', '`OnTapped` 触发一次，控制器切到设置页（`switchView("settings")`）'),
            ('边界', 'Given `Type:"error"` 且描述超长（300 字） When 宽度 900', '文本在文本列内自动换行，不覆盖动作按钮；无横向溢出'),
        ],
        accept=[
            'warn/error 两态的配色、标题/说明文案与 §2.4.4 一致；设计区无关闭按钮。',
            '富文本标记 `{b}`/`{code}`/`\\n` 生效且不解析其它语法；行动作回调正确。',
            'valid 地址时告警条隐藏且不占位（配合 C03 `SetAlertVisible(false)`）。',
        ],
        tbd=[
            ('`SetAlert` 签名与 `Actions` 元素类型名未冻结', '按 `{Label string; OnTapped func()}` 预留；实现前补录附录 A'),
            ('`info` 型 `CyAlert` 的实际使用场景（规格 L4 说明本期无实例）', '仅实现配色，不参与验收'),
        ],
        demo='`index.html` 107–108 行 `#addrAlert`；`app.js` `renderAddrAlert`（378 行）/ `renderSettingsCheck`；`styles.css` 171–186 行',
        complexity='中（富文本解析、按类型配色、动作区排版）',
        file_note='`CyAlert`、`CyAlertOptions`、富文本标记解析与 Type 配色、`SetAlert`',
        extra_files=[('ui/cy_alert_renderer.go', '可选拆分：渲染器与告警条绘制（主文件过长拆分）')],
    ),

    dict(
        id='C16', name='CyDataTable', layer='display', file='cy_data_table.go',
        ep='`el-table` + `el-table-column`（含自定义列 / 操作列插槽）', priority='P0', interactive=True,
        pos='触摸友好的数据表格：固定表头 + 可滚动行区（非虚拟化），行高 ≥42；支持列宽/权重/对齐、`Dense` 紧凑、首行高亮（优先）、行内操作（单元格内放 C19/C20 等任意组件）、整行点击与空态。用于发货任务、打印队列、历史记录、CUPS 队列、详情产品明细、日志查询结果与操作日志 7 处。',
        base='''table := ui.NewCyDataTable(ui.CyDataTableOptions{
    Dense:           true,   // 发货/历史/日志用 true；队列用 false
    HeaderHeight:    34,
    RowMinHeight:    42,     // 触摸下限
    ShowHeader:      true,
    HighlightTopRow: false,  // 仅发货表为 true（首行优先提示）
    Columns: cols,           // 结构见 §5 C16：{Key, Title, Width, Weight, Align, HeaderAlign}
    Rows:    rows,           // 结构见 §5 C16：{ID, Cells, Highlight}
    EmptyView: ui.NewCyEmpty(ui.CyEmptyOptions{Icon: "box", Title: "暂无发货任务", Description: "配置任务地址后将自动拉取"}),
    OnRowTapped: func(id string) { ctrl.OpenDetail("shipments", id) },
})''',
        base_note='`Cells` 是 `fyne.CanvasObject` 的二维数组（每行与 `Columns` 等长），文本、标签、行内按钮都直接放组件——这正是 Fyne 原生 Table 无法做到的部分。列宽：固定 `Width` 先分配，剩余宽度按 `Weight` 比例分给权重列（同为 0 时按内容最小宽）。行内按钮命中优先于整行点击（Fyne 命中取最上层可点对象，不冒泡）。',
        typical=[
            ('发货任务表', '`Dense:true`、`HighlightTopRow:true`；列 `deliver(权重 1.6,「发货单号 / 客户名称」两行式) / shipDate(96) / priority(58) / recv(92)`；点击行 → 详情 O7'),
            ('打印队列表', '`Dense:false`；列 `idx(44) / task(权重 1) / state(64) / ops(128, 右对齐)`；`ops` 内为 C19「优先」（首行禁用）与「拦截」'),
            ('历史记录表', '`Dense:true`、首行筛选见卡片工具区；列 `deliver(1.3) / time(96) / state(84) / ops(52)`；`ops` 为 C20 重打 44×44；拦截行副行显示原因（列宽 >1400 时）'),
            ('CUPS 队列 / 详情产品明细', 'CUPS 5 列（作业 ID/名称/状态/大小/提交时间）；产品明细 8 列（序号/产品编码/产品名称/客户料号/库位/数量/单位/备注）'),
            ('日志与操作日志', '查询结果与操作日志各 5 列；数据多时由外层滚动或分页（见 §10）'),
        ],
        slots=[
            ('Columns', '`[]Column`（见 §5）', '列定义：Key/Title/Width/Weight/Align/HeaderAlign；无 Weight 的列先按 Width 固定分配'),
            ('Rows', '`[]Row`（见 §5）', '行：`{ID string, Cells []fyne.CanvasObject, Highlight bool}`；`Cells` 长度与列数一致'),
            ('EmptyView', '`fyne.CanvasObject`', '无数据时显示（通常为 C14）；为空时显示空白区'),
        ],
        events=[
            ('`OnRowTapped`', '`func(id string)`', '点击行内非交互区域时回调行 `ID`；点在行内按钮/开关上由该控件处理，不触发本回调'),
        ],
        methods_extra=[('`SetRows(rows …)`', '替换数据行并重算滚动内容高度（行类型名与签名待冻结）')],
        custom=[
            ('密度', '`Dense`', 'true：单元格内边距 7×10、副行字号更小（紧凑列表）；false：更舒展（队列表）'),
            ('表头', '`ShowHeader` / `HeaderHeight`', '默认显示，表头高 34、`surface2` 底、`text3` 12px 粗；数据滚动时表头固定'),
            ('行高', '`RowMinHeight`', '默认/下限 42（触摸）；行高随单元格内容（两行式）增加'),
            ('首行高亮', '`HighlightTopRow`', '首行加浅主色底（发货表表达优先任务）；与 `Rows[0].Highlight` 二选一'),
            ('列对齐', '`Align` / `HeaderAlign`', 'left/right/center；数字与时间右对齐'),
            ('空态', '`EmptyView`', '无行时显示；不改变表头可见性（ShowHeader 仍显示表头）'),
        ],
        notes=[
            '行数超过 100 时记告警日志（规格 §7.2 R6），不得静默截断；真实数据接入需另立分页。',
            '单元格里的行内按钮高度按 38（`xs`）设计并可触达；不要放输入框或下拉（会与行点击冲突）。',
            '表头固定（sticky）：纵向滚动只滚行区，不滚表头与卡片标题。',
            '宽表在 Compact 下的列取舍由控制器传入精简列集合（DEMO `.c-hide` 列在 ≤1400 隐藏），表格本身不猜测隐藏哪列。',
            '表格不得嵌套在横向滚动容器内；长文本列用截断 + 两行式副行（`cell-title`/`cell-sub` 风格）。',
        ],
        allow='`fyne.io/fyne/v2`、`container`、`canvas`、`layout`、`widget`（仅 `BaseWidget`/滚动）、`theme`；C01 令牌、C02、C14',
        deny='业务包；C09/C19/C20 等单元格内容组件（由调用方构造后以 `Cells` 注入，表格只做命中测试与布局）',
        api_note='`SetRows` 的行类型/签名与 `Column`/`Row` 结构名未全部列入附录 A，见 §10。',
        state=[
            '内部状态：滚动偏移、高亮行索引、当前按压行；数据变化走 `SetRows` 并重置滚动到顶部（调用方可选保留）。',
            '命中顺序：单元格子控件（若实现 `Tappable`）→ 行容器（`cyTableRow` 实现 `Tappable`）→ 无人处理则忽略。行点击回调只带 `ID`，不带行列号。',
            '表头独立绘制在滚动区之上；滚动时只 `Move` 行区偏移并重绘可见部分（非虚拟化，行数多时性能下降见 R6）。',
        ],
        style=[
            '表头：底 `surface2`、下边 1px `border`、文字 12px 粗 `text3`、左对齐（数字列右对齐），高 34。',
            '行：底白、下边 1px `#eef1f6`；高亮行浅主色底（`primary-soft` 级）；单元格内主行 13px `text`（粗/等宽可配）、副行 11.5px `text3`。',
            '`Dense` 行内边距 7×10（Compact 6×6）、字号 11.5–12.5；非 dense 行内边距 9×14。',
            '滚动条宽 9、滑块 `#c9d3e2` 圆角 9；表格外圆角随卡片（不单独加边框）。',
        ],
        a11y=[
            '`A11yLabel` 为表格整体摘要（如「已接收发货任务，共 8 条」）；行内按钮自身带 `A11yLabel`。',
            '行高 ≥42，行内操作按钮 ≥38×38 且位于独立列；行点击与按钮点击命中区域不重叠。',
            '状态列使用 C09（颜色 + 文字双编码），不得只以行底色表达状态。',
        ],
        tests=[
            ('功能', 'Given 4 列（含 1 个权重列）与 8 行 When 宽 600 布局', '固定列宽按 Width；权重列占剩余宽度；行高 ≥42；表头高 34 且不随滚动移动'),
            ('事件', 'Given 队列表 ops 列含 C19「拦截」 When 点击该按钮坐标', '仅触发按钮 `OnTapped`，`OnRowTapped` 不触发'),
            ('事件', 'Given 发货表 When 点击某行非按钮区域', '`OnRowTapped(id)` 携带该行 `ID` 触发一次'),
            ('边界', 'Given `Rows` 为空且提供 `EmptyView` When 布局', '显示 `EmptyView`（如 C14），表头按 `ShowHeader` 保留'),
            ('边界', 'Given `Rows` 含 120 行 When `SetRows`', '全部渲染并记录一次超 100 行告警日志；不崩溃、不截断'),
        ],
        accept=[
            '7 处使用（发货/队列/历史/CUPS/产品明细/查询结果/操作日志）的列定义与 §6.4–§6.7 装配列宽一致。',
            '表头固定、行区可滚动、`Dense`/`HighlightTopRow`/`EmptyView`/`OnRowTapped` 行为正确。',
            '行内 C19/C20 按钮命中不影响行点击；按钮禁用（如首行「优先」）时不触发。',
            '行高 ≥42（Dense 亦不例外）、表头 34、滚动条 9；行数 >100 有告警日志。',
        ],
        tbd=[
            ('`Column` / `Row` 结构的具体 Go 类型名与 `SetRows` 签名未列入附录 A', '按参数表字段实现内部结构；导出类型名冻结前补录附录 A'),
            ('行数上限策略（仅告警后全量渲染 vs 分页）', '默认只告警不截断；真实数据接入时分页另立需求（规格 Q3）'),
        ],
        demo='`index.html` 各表容器；`app.js` `renderShipments`/`renderQueue`/`renderHistory`/`renderDevice`（CUPS）/`detailHTML`/`renderQueryResult`/`renderOpLogs`；`styles.css` 221–236 行 `.tbl`',
        complexity='高（自绘表头 + 滚动 + 行命中 + 列宽算法 + 富单元格）',
        file_note='`CyDataTable`、`CyDataTableOptions`、列宽算法、`cyTableRow`（`Tappable`）、表头/滚动/空态',
        extra_files=[('ui/cy_data_table_renderer.go', '可选拆分：渲染器、cyTableRow/cyTableBody 与单元格绘制（主文件过长拆分）')],
    ),

    dict(
        id='C17', name='CyAvatar', layer='display', file='cy_avatar.go',
        ep='`el-avatar`', priority='P0', interactive=False,
        pos='文字头像：取当前用户名称首字（如 Admin → A）以主色圆角方块展示；未登录或用户无名称时回退为 `user` 图标（灰色）。仅用于设置页「当前登录用户」卡。',
        base='''av := ui.NewCyAvatar(ui.CyAvatarOptions{
    Text: "A",       // 取姓名首字（大写）；空时显示 Icon
    Icon: "",        // Text 为空时回退图标（如 "user"）
    Size: 56,        // 48–64；紧凑 46
    Tone: "primary", // primary | muted
})''',
        base_note='DEMO 不加载用户照片：头像永远是「文字首字」或「图标」两种形态之一。用户信息变化时用 `SetUser(text, tone)` 更新。',
        typical=[
            ('已登录用户（Admin）', '`Text:"A"`（`avatar` 字段）、`Size:56`、`Tone:"primary"`；姓名为空则回退 `Icon:"user"`'),
            ('未登录/无用户', '`Text:""`, `Icon:"user"`, `Size:46`, `Tone:"muted"`（灰底）'),
            ('紧凑档', '`Size:46`，圆角 12，字号随之调整（约 19）'),
        ],
        events=[('—', '—', '纯展示，无事件。')],
        methods_extra=[('`SetUser(text, tone string)`', '切换头像文字与色调（规格 §5 状态变化；签名待冻结）')],
        custom=[
            ('文本/图标', '`Text` / `Icon`', '`Text` 非空显示首字；为空显示 `Icon`（C02 名，默认 `user`）'),
            ('尺寸', '`Size`', '48–64px；紧凑 46'),
            ('色调', '`Tone`：`primary` / `muted`', 'primary：主色底（`#2563eb` 或主色渐变）白字；muted：灰底 `#94a3b8` 白字/图标'),
        ],
        notes=[
            '只显示名称首字符（最多 1 个 Unicode 字符）：传入多字符时取第一个字符，不换行。',
            '头像不可点击；退出登录入口是用户卡上的 C20 logout 图标按钮，不是头像。',
            '不实现图片加载/上传：规格参数只有 Text/Icon/Size/Tone。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`unicode/utf8`；C01 令牌、C02 图标',
        deny='网络/图片解码（无图片头像能力）；业务包',
        api_note='`SetUser(text, tone string)` 见规格 §5 状态变化，未列入附录 A，签名待冻结【待确认】。',
        state=[
            '无状态；`SetUser` 更新后重绘（文字/图标二选一）。',
            '`MinSize` 为 `Size × Size` 正方；圆角 12（紧凑同比例）。',
        ],
        style=[
            '圆角方块 12（非圆形）；`primary` 底 `#2563eb`（或 `primary` 渐变）白字 700，字号约 `Size×0.43`（56 → 24）；`muted` 底 `#94a3b8`。',
            '无边框、无阴影；文字居中。',
        ],
        a11y=[
            '头像为装饰/辅助：用户姓名在右侧文本列中完整出现，读屏不依赖头像。',
            '文字与底色对比度 ≥4.5:1（白字 on primary 满足）。',
        ],
        tests=[
            ('功能', 'Given `Text:"A", Size:56, Tone:"primary"` When 布局', '`MinSize` 为 56×56；显示大写 A；主色底'),
            ('状态', 'Given 已显示 A When `SetUser("", "muted")` 且 Icon 为 `user`', '切换为灰底图标，无残留字母'),
            ('边界', 'Given `Text:"Admin"` When 构造', '只显示首字「A」，不溢出、不换行'),
            ('边界', 'Given `Text:""` 且 `Icon:""` When 构造', '回退 `user` 图标，不空白、不 panic'),
        ],
        accept=[
            '已登录（56/主色/「A」）与未登录（46/灰/图标）两态与 §6.6 用户卡一致。',
            '`SetUser` 正确切换文字/色调；多余字符被截为 1 个。',
            '无图片加载逻辑，不依赖网络。',
        ],
        tbd=[
            ('`avatar` 首字提取规则（是否由组件内部取首 rune）', '默认组件内部取首个 rune 并转大写；调用方可直接传单字'),
        ],
        demo='`index.html` 215–219 行用户卡；`app.js` `renderUserCard`（670 行）；`styles.css` `.user-avatar` 段',
        complexity='低',
        file_note='`CyAvatar`、`CyAvatarOptions`、方块绘制与文字/图标切换',
    ),

    dict(
        id='C18', name='CyQrCode', layer='display', file='cy_qr_code.go',
        ep='无直接对应组件；等价 `el-image` 承载业务二维码', priority='P0', interactive=True,
        pos='二维码展示位：登录层 190×190 的企业微信扫码占位图。DEMO 使用确定性伪随机图形（LCG + 三个定位角，非真实可扫码）；生产接入时由认证接口返回 `Matrix` 后原样绘制。点击给出扫码提示。',
        base='''qr := ui.NewCyQrCode(ui.CyQrCodeOptions{
    Size:    190,
    Modules: 25,       // 演示矩阵阶数 21–33 奇数
    Seed:    20261216, // 演示伪随机种子（同一会话图形稳定）
    OnTapped: func() {
        ctrl.Toast("info", "企业微信扫码登录", "请在企业微信中扫描二维码完成身份认证；DEMO 环境可点击「直接进入」。")
    },
})''',
        base_note='`Matrix` 非空时优先按矩阵绘制（生产）；为空时才按 `Modules/Seed` 生成演示图形（LCG：`seed=(seed*1103515245+12345)&0x7fffffff`，>0.52 为实心模块）。演示图形不可扫——不得对外宣称可扫码登录。',
        typical=[
            ('登录层演示码', '`Size:190`、`Modules:25`、`Seed:20261216`；白底圆角 12、1px `borderStrong` 边框、内边距 9（由登录面板容器绘制）'),
            ('生产真实码', '`Matrix: [][]bool`（N×N，N∈[21,33] 奇数），由认证接口返回；`Size` 仍 190；不再使用演示种子'),
            ('点击提示', '`OnTapped`：Toast info「企业微信扫码登录」+ 指引；不可扫码时明确说明 DEMO 可点「直接进入」'),
        ],
        events=[('`OnTapped`', '`func()`', '点击二维码区域时回调（登录层用它提示扫码方式）。')],
        custom=[
            ('尺寸', '`Size`：120–260', '默认 190；图形为正方形，模块边长 = `Size / Modules`（向下取整后居中）'),
            ('颜色', '`DarkColor` / `LightColor`', '默认 `#111a2b` / `#ffffff`；前景/背景对比度必须足够（深色浅底）'),
            ('演示参数', '`Modules` / `Seed`', '仅演示模式生效；`Modules` 取 21–33 的奇数，非法值回退 25'),
            ('真实矩阵', '`Matrix`', '方阵 N×N 且 N 为奇数；与 `Modules` 不一致时以 `Matrix` 为准'),
        ],
        notes=[
            '演示二维码不可扫描：不得用于真实登录，也不得替换为随机噪点（同一 `Seed` 图形必须稳定，便于截图比对）。',
            '定位图案生成规则（规格 §5 C18 生成规则）：三处 7×7 定位角（外框 + 3×3 内核、环形留空）+ 周围 8×8 清空区；非定位区随机。',
            '`Matrix` 行数/列数不合法或非奇数时回退演示图形并记告警日志，不 panic。',
            '点击热区是整个 190×190 区域；二维码本身不做悬停/放大动效。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`image/color`、`math`；C01 令牌',
        deny='二维码编码库/网络（本期只画矩阵）；业务包',
        api_note='`CyQrCodeOptions` 含 `OnTapped`；`OnTapped` 是否属于 Options 还是 `Tappable` 包装以附录 A 为准（`NewCyQrCode(o CyQrCodeOptions)` 已冻结）。',
        state=[
            '无状态机；绘制 = `Matrix`（若有效）或 LCG 生成（`Modules×Modules`）；每次 `Refresh` 重新计算模块尺寸（缓存模块布尔矩阵，尺寸不变不重算）。',
            '单元格绘制：先铺 `LightColor` 底，再画 `DarkColor` 实心方块；定位角按规格 4 条规则生成（含清空带）。',
        ],
        style=[
            '默认 190×190；模块为整像素方块，边缘对齐（不抗锯齿、不做圆角）。',
            '深色 `#111a2b`、浅色 `#ffffff`；外框白底、圆角 12、1px `#d6dce6` 与内边距 9 由登录面板的容器绘制，二维码自身不画边框。',
        ],
        a11y=[
            '`OnTapped` 让 190×190 的整块可点，满足触摸热区要求。',
            '二维码无内在文本：需由相邻提示文案（「请打开企业微信「扫一扫」…」）表达用途；组件本身可设 `A11yLabel`（如「企业微信登录二维码」）——若规格未包含该字段则依赖上下文文本。',
        ],
        tests=[
            ('功能', 'Given `Modules:25, Seed:20261216` When 构造并两次刷新', '两次生成的模块矩阵完全一致（确定性）；四个角存在 7×7 定位图案'),
            ('功能', 'Given 合法 `Matrix`（21×21） When 构造', '按 Matrix 绘制，忽略演示种子；输出矩阵与入参逐格一致'),
            ('事件', 'Given 登录层二维码 When 点击其中心', '`OnTapped` 触发一次，出现 Toast info「企业微信扫码登录」'),
            ('边界', 'Given `Modules:24`（偶数）/ `Matrix` 行数不匹配 When 构造', '回退 25 阶演示矩阵并记告警日志，不 panic'),
        ],
        accept=[
            '190×190 默认尺寸；演示图形由固定种子确定性生成且带三处定位角，视觉与 DEMO `renderQR` 一致。',
            '`Matrix` 有效时完全按矩阵绘制；非法时安全回退。',
            '点击整块触发 `OnTapped` 一次；不宣称可扫码。',
        ],
        tbd=[
            ('`Matrix` 规模上限（规格 21–33）与真实认证接口的字段形状', '按 `[][]bool` 预留；真实接口接入时按 Q1 另立协议'),
            ('`A11yLabel` 是否属于本组件参数', '规格 C18 参数表未列；默认由上下文文本承担，如需独立字段评审追加'),
        ],
        demo='`index.html` 59 行 `#loginQr`；`app.js` `renderQR` 与 `doLogin`；`styles.css` `.login-qr` 段',
        complexity='中（LCG 矩阵生成、定位图案清空规则、整块命中）',
        file_note='`CyQrCode`、`CyQrCodeOptions`、演示矩阵生成、`Matrix` 绘制、`OnTapped` 命中',
    ),
]
