# -*- coding: utf-8 -*-
"""05 交互与表单层：C19–C29"""

DATA = [
    dict(
        id='C19', name='CyButton', layer='form', file='cy_button.go',
        ep='`el-button`（`type` / `size` / `plain` / `disabled` / `icon`）', priority='P0', interactive=True,
        pos='全站唯一的文字按钮：以 `Kind` 承载主操作 / 次级 / 危险 / 行内轻量等业务语义，以 `Size` 覆盖 5 档高度；用于表单动作栏、弹层底部动作区、表格行内「优先 / 拦截」、详情「重新打印」、登录「直接进入」等全部带文字操作。',
        base='''save := ui.NewCyButton(ui.CyButtonOptions{
    Text: "保存设置",
    Icon: "save",
    Kind: "primary", // primary / ghost / danger / dangerGhost / block / top / reprint
    Size: "md",      // xs / sm / md / touch / lg
    OnTapped: func() { ctrl.saveSettings() },
})

// 弹层底部双按钮：父容器两等分，各传 Size:"lg"
// 队列行内操作：Size:"xs"；首行「优先」Disabled:true''',
        base_note='宽度由父布局分配（等分或通栏），文字 + 图标整体居中；弹窗底部双按钮使用父容器两等分（C04 `Columns{1,1}`）并各传 `Size:"lg"`；队列行内按钮 `Size:"xs"`，首行「优先」`Disabled:true`。',
        typical=[
            ('弹层底部动作区（C31/C32/C34）', '`Size:"lg"`（高 54、字号 16），双按钮由父容器等分（如 C04 `Columns{1,1}`）；确认拦截 / 确认退出用 `Kind:"danger"`，取消用 `Kind:"ghost"`'),
            ('表单动作栏（C29）', '「测试连接」「清空地址」「保存设置」：`Size:"md"`；「清空地址」用 `Kind:"dangerGhost"`，「保存设置」`Kind:"primary", Icon:"save"`'),
            ('队列行内「优先 / 拦截」（C16 ops 列）', '`Size:"xs"`；「优先」`Kind:"top"`、首行 `Disabled:true`；「拦截」`Kind:"block"`'),
            ('详情「重新打印」与历史行重打', '详情底栏用文字按钮 `Kind:"reprint"`；历史行内为 44×44 图标形态，使用 C20（`Icon:"reprint", Kind:"reprint"`）'),
            ('登录层「直接进入」', '`Kind:"primary", Size:"lg", Icon:"play"`，由父容器分配通栏宽'),
            ('完成自检 / 确认有效并重新打印', '`Kind:"primary"`；主操作同一屏内只保留一个 `primary` 实心按钮作为视觉焦点'),
        ],
        events=[
            ('`OnTapped`', '`func()`', '在按钮热区内完成一次点击（抬起）时同步调用一次；`Disabled=true` 时不调用。'),
        ],
        methods_extra=[
            ('`SetText(s string)`', '更新按钮文字并重算 `MinSize`（规格 §5 状态变化：`SetText/SetDisabled` 重绘）；签名待冻结【待确认】'),
            ('`SetDisabled(b bool)`', '切换禁用态（透明度 0.42，不触发事件）；签名待冻结【待确认】'),
        ],
        custom=[
            ('语义色', '`Kind`：`primary / ghost / danger / dangerGhost / block / top / reprint`', '决定常态底色 / 1px 描边 / 文字色与按下态，取值与配色见规格 §5 C19「Kind 配色与状态」表'),
            ('尺寸档', '`Size`：`xs 40 / sm 38 / md 42 / touch 44 / lg 54`', '同时决定高度、字号（xs 13、sm 12、md 13.5、touch 13.5、lg 16）、水平内边距（xs 12、sm 9、md 14、lg 16）与默认圆角'),
            ('圆角覆盖', '`Radius`：`4–14`', '`0` 表示按 `Size` 取默认（xs/sm 7、md/touch 8、lg 10）；非 0 时以传入值绘制'),
            ('图标', '`Icon`', 'C02 图标名（16px，xs/sm 13–14px），与文字间距 7（xs 4）；不需要图标时留空'),
            ('禁用', '`Disabled`', '整体透明度 0.42，点击不触发 `OnTapped`'),
            ('读屏标签', '`A11yLabel`', '文字按钮默认以 `Text` 作为读屏文案；仅当需要补充动作结果说明时填写'),
        ],
        notes=[
            '文案保持单行短句（如「保存设置」「确认拦截」「重新打印」）：组件不换行、不截断，过长会撑大 `MinSize` 挤压相邻元素。',
            '同一屏内 `primary` 实心主按钮只给唯一主操作；破坏性动作一律 `danger` 或 `block`，不要用主色按钮承载。',
            '`Icon` 只接受 C02 已列出的图标名；不存在的图标名按空图标绘制，不 panic。',
            '禁用态必须同时配合外部说明（如「首行已优先」），不要只用透明度表达不可用原因。',
            '弹层底部按钮必须 ≥ `lg`（高 54）并等分；行内按钮用 `xs`，不要用 `md` 撑高表格行。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`theme`、`image/color`、`math`；C01 令牌、C02 图标',
        deny='业务包；页面/控制器（点击后做什么由 `OnTapped` 回调交给控制器）；C16/C31/C32/C34 等父容器（由父组合本组件）',
        api_note='附录 A 冻结构造函数 `NewCyButton(o CyButtonOptions) *CyButton`；`CyButtonOptions` 字段按 §5 参数表（附录 A 未展开结构体）。`SetText/SetDisabled` 见 §5 状态变化但未列入附录 A，签名待冻结【待确认】。',
        state=[
            '无持久内部状态：渲染完全由 `Options`（`Kind/Size/Radius/Disabled/Icon/Text`）决定；仅按下瞬时按 §5 配色表切换底色/描边。',
            '命中：整个 `Size×Size`（宽由父布局分配、高=`Size` 高度）为热区，实现 `fyne.Tappable`；`Disabled=true` 时 `Tapped` 直接返回。',
            '`SetText` 更新文本后重算 `MinSize`（宽 = 左右内边距 + 图标 + 间距 + 文本宽，高 = `Size` 高度）并 `Refresh()`；`SetDisabled(true)` 同时忽略进行中的点击。',
            '`Size` 取值不在 5 档内时回退 `md`；`Radius` 超出 4–14 时取边界值（0 仍表示按 `Size` 默认）。',
        ],
        style=[
            '常态 / 按下底色、描边、文字色严格按规格 §5 C19「Kind 配色与状态」表逐值取值，集中声明为包内私有常量。',
            '1px 描边采用两层叠放圆角矩形绘制（外圈描边色 = 控件尺寸，内圈填充色内缩 1px），避免 `canvas.Rectangle` 同时填充与描边的像素对齐偏差。',
            '文字粗体单行居中；图标与文字间距 7（`xs` 为 4）；水平内边距 14（`xs` 12、`sm` 9、`lg` 16）。',
            '圆角默认按 `Size`：`xs/sm` 7、`md/touch` 8、`lg` 10；`Radius>0` 时覆盖。禁用态整体透明度 0.42。',
        ],
        a11y=[
            '含可见文字时读屏直接读 `Text`；`A11yLabel` 仅在需要补充动作结果（例如「确认有效并重新打印」）时提供。',
            '`touch`（44）满足普通可点目标 ≥44px；`lg`（54）满足关键确认 ≥52px。`xs`（40）仅用于表格行内且行高 ≥42 的已确认场景。',
            '危险 / 成功 / 主色按钮上的文字与底色对比度均按 §5 配色表取色，满足 ≥4.5:1。',
        ],
        tests=[
            ('功能', 'Given `Kind:"primary", Size:"md", Text:"保存设置"` When 构造并布局', '底色 `#2563eb`、无描边、白字粗体；高 42、圆角 8、水平内边距 14'),
            ('功能', 'Given 7 种 `Kind` When 逐个构造', '常态与按下态配色逐值等于 §5「Kind 配色与状态」表；`ghost`/`dangerGhost`/`block`/`top`/`reprint` 显示 1px 描边'),
            ('交互', 'Given 按钮 `Disabled:false` When 在热区内点击一次', '`OnTapped` 被调用且仅一次；按下期间显示对应按下色'),
            ('状态', 'Given `Disabled:true` When 点击按钮', '`OnTapped` 不被调用；整体透明度 0.42'),
            ('状态', 'Given `Text:"保存设置"` When `SetText("保存中…")` 与 `SetDisabled(true)`', '文本更新且 `MinSize` 宽度随新文案重算；禁用后点击无效'),
            ('边界', 'Given `Size:"xxl"`、`Radius:99` When 构造', '`Size` 回退 `md`；`Radius` 钳制为 14，不 panic'),
            ('布局', 'Given 父容器为两等分（C04 `Columns{1,1}`）When 放入两个 `Size:"lg"` 按钮', '两按钮等宽、高 54、间距由父布局给定；文字与图标整体居中且不换行'),
            ('边界', 'Given 文案为 20 个汉字 When 布局', '文字单行不截断、不换行；`MinSize` 宽度随文案增大并由父布局分配'),
        ],
        accept=[
            '7 种 `Kind` × 5 档 `Size` 的常态 / 按下 / 禁用表现与 §5 C19 表一致（配色、圆角、内边距、字号逐值核对）。',
            '点击仅在热区内触发一次 `OnTapped`；`Disabled` 时不触发；`SetText/SetDisabled` 可重绘。',
            '弹层底部 `lg` 双按钮高 54、等分；行内 `xs` 按钮不撑高表格行。',
            '不引入任何业务依赖；图标仅来自 C02。',
        ],
        tbd=[
            ('`SetText` / `SetDisabled` 签名未列入附录 A', '按 §5 状态变化以 `SetText(s string)` / `SetDisabled(b bool)` 预留；开发前补录附录 A 冻结'),
            ('`CyButtonOptions` 结构体未在附录 A 展开', '字段名与类型按 §5 参数表逐行同名（`Text/Icon/Kind/Size/Radius/Disabled/A11yLabel/OnTapped`）'),
        ],
        demo='`styles.css` `.btn` / `.btn-primary` / `.btn-ghost` / `.btn-danger` / `.btn-danger-ghost` / `.btn-block` / `.btn-top` / `.btn-reprint` / `.btn-xs` / `.btn-lg`；`app.js` 各 `btn` 模板',
        complexity='中（7 种语义色 × 5 档尺寸的圆角描边绘制与 Tappable）',
        file_note='`CyButton`、`CyButtonOptions`、语义色/尺寸表、双层圆角矩形绘制、`Tappable`、`SetText/SetDisabled`',
    ),

    dict(
        id='C20', name='CyIconButton', layer='form', file='cy_icon_button.go',
        ep='`el-button`（`circle` / `icon`）+ `el-badge`（`value` / `hidden`）', priority='P0', interactive=True,
        pos='方形图标按钮：承载顶栏 7 个功能图标（启停、刷新、打印任务 + 角标、设备、日志、设置、帮助）、历史行 44×44 重打按钮与设置页 44×44 退出登录按钮；支持当前页选中态（`Selected`）与右上角数字角标（`Badge`）。',
        base='''// 顶栏：打印任务（带队列数角标 + 当前页选中）
tasksBtn := ui.NewCyIconButton(ui.CyIconButtonOptions{
    Icon: "tasks", Kind: "task", Size: 48,
    Selected: true, Badge: 3,
    A11yLabel: "打印任务（3 项待打印）",
    OnTapped: func() { ctrl.switchView("tasks") },
})

// 历史行重打（无角标）
reprint := ui.NewCyIconButton(ui.CyIconButtonOptions{
    Icon: "reprint", Kind: "reprint", Size: 44,
    A11yLabel: "重新打印",
    OnTapped: func() { ctrl.openReprint(id) },
})''',
        base_note='顶栏启停按钮的 `Kind` 由自动运行状态决定：`AutoRun=false` 时 `Kind:"green"`、`Icon:"play"`；`AutoRun=true` 时 `Kind:"red"`、`Icon:"pause"`。顶栏图标按钮没有可见文字，必须填写 `A11yLabel`。',
        typical=[
            ('顶栏运行控制组（C07）', '启停：`Kind` 随 `AutoRun` 取 `green`（`Icon:"play"`）或 `red`（`Icon:"pause"`）；刷新：`Icon:"refresh", Kind:"blue"`，Size 46（Compact 44）'),
            ('顶栏路由组（C07）', '打印任务：`Icon:"tasks", Kind:"task", Selected:ActiveView=="tasks", Badge:队列条数`；设备：`Icon:"device", Kind:"plain", Selected:ActiveView=="device"`；日志：`Icon:"log", Kind:"plain", Selected:ActiveView=="logs"`'),
            ('顶栏配置与帮助组（C07）', '设置：`Icon:"settings", Kind:"plain", Selected:ActiveView=="settings"`；帮助：`Icon:"help", Kind:"help"`'),
            ('历史行重打（C16 历史表 ops 列）', '`Icon:"reprint", Kind:"reprint", Size:44`，无角标，位于表格单元格内不溢出'),
            ('设置页用户卡退出登录（B05）', '`Icon:"logout", Kind:"logout", Size:44`；`logout` 为规格 §5 补充的最终枚举（底 `#fdecec`、边 `#f3c4c4`、图标 `#dc2626`）'),
        ],
        events=[
            ('`OnTapped`', '`func()`', '在按钮正方形热区内完成一次点击（抬起）时同步调用；`Disabled=true` 时不调用。'),
        ],
        custom=[
            ('语义色', '`Kind`：`plain / blue / red / green / task / help / reprint / logout`', '8 种常态「底 / 1px 边 / 图标」配色见规格 §5 C20；`Selected=true` 时覆盖为选中渐变'),
            ('选中态', '`Selected`', '主色渐变底 `#1e40af→#2b55c9`、边 `#3b6ae0`、白色图标（当前页高亮）'),
            ('尺寸', '`Size`：`36–56`，默认 48', '正方形边长；顶栏 48（紧凑 44）、表格行与退出 44；圆角 10（48）/ 9（44）'),
            ('图标尺寸', '`IconSize`：`0` 或 `13–32`', '`0` = 自动（约 `Size×0.43`）；显式值用于微调'),
            ('角标', '`Badge`：`-1` 或 `≥0`', '`-1` 不显示；`≥0` 显示数字（含 0，如队列为空时显示 0）；琥珀底 `#d97706` 白字 11px 粗'),
            ('读屏标签', '`A11yLabel`', '无可见文字的按钮必须填写，内容为「动作 + 必要数量」（如「打印任务（3 项待打印）」）'),
            ('禁用', '`Disabled`', '整体透明度 0.42，点击不触发 `OnTapped`'),
        ],
        notes=[
            '角标绘制在控件边界外约 5px：父容器不得是 `Scroll` 或裁剪容器（否则角标被裁切）；顶栏各按钮间距需 ≥6 才能完整显示角标。',
            '不需要角标时保持默认 `-1`；不要用 `0` 表达「无角标」——`0` 会显示数字 0。',
            '历史行与退出按钮不使用角标，位于表格单元格或卡片内，不会溢出。',
            '顶栏按钮无可见文字，`A11yLabel` 为空即违反可访问性基线；选中态不是唯一可读信息，读屏以 `A11yLabel` 为准。',
            '`Icon` 只接受 C02 已列出的图标名；不存在的图标名按空图标绘制，不 panic。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`theme`、`image/color`、`math`；C01 令牌、C02 图标',
        deny='业务包；C07/C16/C05 等父容器（由父组合）；任何业务状态字典（`AutoRun`、`ActiveView` 由控制器换算为 `Kind/Icon/Selected` 后传入）',
        api_note='附录 A 冻结构造函数 `NewCyIconButton(o CyIconButtonOptions) *CyIconButton`；`CyIconButtonOptions` 字段按 §5 参数表（附录 A 未展开结构体）。`Kind` 最终枚举为 `plain/blue/red/green/task/help/reprint/logout`（`logout` 为 §5 使用说明补充）。`SetBadge/SetSelected` 等原地更新方法未在 §5 具名、亦未列入附录 A。',
        state=[
            '无持久内部状态：常态 / 选中 / 按下 / 禁用四态由 `Kind/Selected/Disabled` 决定；按下态在 `Kind` 常态底色上加深一档（如 `plain` 底变 `#223454`）。',
            '命中：正方形 `Size×Size` 全部可点，实现 `fyne.Tappable`；`Disabled=true` 时 `Tapped` 直接返回。',
            '`Badge` 变化仅重绘角标（不清空按钮其他部分的缓存像素）；角标半径为 `max(10, 文本宽/2+5)`，2px `bar` 色外描边。',
            '`Size` 超出 36–56 取边界值；`IconSize` 为 0 时按 `Size×0.43` 计算，非 0 时钳制到 13–32。',
        ],
        style=[
            '8 种 `Kind` 的「底 / 1px 边 / 图标」颜色逐值按规格 §5 C20 取值并集中声明为常量；`Selected=true` 使用 `canvas.LinearGradient` 自 `#1e40af` 至 `#2b55c9`，描边 `#3b6ae0`，图标白色。',
            '圆角：`Size=48` 为 10，`Size=44` 为 9；`reprint` 常态为白底、`#c9d8f7` 描边、`#2563eb` 图标、圆角 8。',
            '角标：圆形底 `#d97706`，数字白色 11px 粗体居中，最小宽/高 20，圆角 99，外侧 2px `bar` 色描边，圆心相对按钮右上角偏移约（−5, +5）。',
            '按下态在常态底色上加深一档；禁用态整体透明度 0.42。',
        ],
        a11y=[
            '顶栏、历史行、退出按钮均无可见文字：必须设置 `A11yLabel`，内容为动作及其结果（如「暂停无人值守自动运行」「重新打印」「退出登录」）。',
            '`Size=44/48` 均满足触摸目标 ≥44×44 px；按钮间距按父容器 ≥6（同时满足角标不重叠与热区不重叠）。',
            '状态（选中、运行中、禁用）不能只靠颜色：选中态由 `A11yLabel` 语义或所在页面当前位置辅助判读；角标数量写入 `A11yLabel` 文案。',
        ],
        tests=[
            ('功能', 'Given `Icon:"tasks", Kind:"task", Size:48, Badge:3` When 构造并布局', '底色/描边/图标色等于 §5 `task` 配色；角标为琥珀底白字「3」，位于右上角外侧约 5px'),
            ('功能', 'Given `Badge:-1` When 构造', '不绘制角标；按钮区域外无溢出像素'),
            ('边界', 'Given `Badge:0` When 构造', '显示数字「0」的角标（与 `-1` 区分）'),
            ('状态', 'Given `Selected:false, Kind:"task"` When 切换为 `Selected:true`', '底色变为 `#1e40af→#2b55c9` 渐变、描边 `#3b6ae0`、图标白色，覆盖原 `Kind` 配色'),
            ('交互', 'Given `Disabled:false` When 点击按钮', '`OnTapped` 调用一次；按下期间底色加深一档'),
            ('状态', 'Given `Disabled:true` When 点击', '`OnTapped` 不调用；整体透明度 0.42'),
            ('布局', 'Given 7 个顶栏按钮间距 6 When 其中「打印任务」有两位角标', '角标完整绘制在按钮边界外，不被相邻按钮遮挡；父容器为普通容器而非 `Scroll`'),
            ('布局', 'Given `Size:48, IconSize:0` When 布局', '图标边长约 21px 居中；`IconSize:40` 时钳制为 32'),
        ],
        accept=[
            '8 种 `Kind` 配色、`Selected` 渐变选中态、`logout` 语义色与 §5 C20 逐值一致。',
            '`Badge=-1` 不显示、`Badge=0` 显示 0、`Badge≥0` 显示对应数字；角标在按钮边界外可见且不被裁剪。',
            '`Size` 44/48 满足触摸目标；顶栏所有图标按钮均设置了 `A11yLabel`。',
            '历史行重打按钮 44×44 位于单元格内不溢出；点击只触发一次回调。',
        ],
        tbd=[
            ('`Kind:"logout"` 为 §5 使用说明中的最终枚举补充，未进入参数表「可选值」列', '实现按最终 8 值枚举；同步在规格 §5 参数表 `Kind` 行补录 `logout`'),
            ('`SetBadge/SetSelected/SetKind` 等原地更新方法未具名', '队列数/选中态变化默认由控制器重建按钮或重建所在工具区；如需原地更新，先在附录 A 冻结方法签名'),
            ('`CyIconButtonOptions` 结构体未在附录 A 展开', '字段名与类型按 §5 参数表逐行同名（`Icon/Kind/Size/IconSize/Selected/Badge/Disabled/A11yLabel/OnTapped`）'),
        ],
        demo='`styles.css` `.icon-btn` / `.icon-btn.selected` / `.nav-badge` / `.user-logout`；`app.js` `renderFoot` / `renderHistory` 中图标按钮模板',
        complexity='中（选中渐变、8 种语义色、越界角标绘制）',
        file_note='`CyIconButton`、`CyIconButtonOptions`、`Kind` 配色表、渐变选中态、角标绘制、`Tappable`',
    ),

    dict(
        id='C21', name='CyChipGroup', layer='form', file='cy_chip_group.go',
        ep='`el-radio-group` + `el-radio-button`（等价 `el-check-tag`）', priority='P0', interactive=True,
        pos='单选筛选胶囊组：2–8 个互斥选项常驻一行，选中项以主色浅底 + 主色文字标识；用于历史记录筛选（全部 / 已打印 / 已拦截）、日志快捷时间范围（今天 / 近 3 天 / 近 7 天 / 全部时间）与操作日志类型筛选。',
        base='''filter := ui.NewCyChipGroup(ui.CyChipGroupOptions{
    Options: []ui.ChipOption{
        {Value: "all", Label: "全部"},
        {Value: "printed", Label: "已打印"},
        {Value: "blocked", Label: "已拦截"},
    },
    Value: "all",
    Size:  "sm", // sm（高 36/紧凑 34） / md（高 44/紧凑 42）
    OnChanged: func(v string) { ctrl.setHistoryFilter(v) },
})''',
        base_note='单选、不可多选、不可全部取消：点击已选中项不触发 `OnChanged`。`Variant:"outline"`（操作日志类型）为白底描边的按钮组样式，8 项在父容器中拆为两行（如 4 + 4 的 HBox 或 `container.NewGridWrap`），组件自身保持水平单行不换行；`Wrap` 仅作为调用方布局提示。',
        typical=[
            ('历史记录筛选（C05 工具区）', '`Options`：`all` 全部 / `printed` 已打印 / `blocked` 已拦截；`Size:"sm"`；切换后控制器按筛选重渲染历史表，不重建筛选组'),
            ('日志快捷时间范围（B06 查询区）', '`Options`：`today` 今天 / `3d` 近 3 天 / `7d` 近 7 天 / `all` 全部时间；`Size:"md"`（紧凑 42，可经 `Height` 覆盖）；切换即写入起止日期（today=0 天、3d=今日−2、7d=今日−6）'),
            ('操作日志时间范围（B06 工具栏）', '与上相同的 4 项 `Size:"md"`；切换写入 `opFrom/opTo`'),
            ('操作日志类型（B06 工具栏，outline 变体）', '`Variant:"outline"`、`Wrap:true`；8 项：`all` 全部 / `auto` 自动 / `priority` 优先 / `block` 拦截 / `reprint` 重打 / `printer` 打印机设置 / `auth` 登录退出；建议按 4 + 4 两行 HBox 布局'),
            ('紧凑修正', '历史筛选在 Compact 下高 32：由调用方传 `Height:32`（在 30–46 范围内，覆盖 `Size` 默认高度）'),
        ],
        events=[
            ('`OnChanged`', '`func(value string)`', '选中值发生变化时同步调用，参数为新选中项的 `Value`；点击已选中项不调用。'),
        ],
        custom=[
            ('样式变体', '`Variant`：`chip`（默认）/ `outline`', '`chip` 为浅灰底胶囊；`outline` 为白底 `borderStrong` 描边、圆角 7、选中 `primarySoft` + `#c3d7fd` 描边、字号 12.5、高 36/紧凑 34 —— 规格 §5 实现要点中的补充参数，未进入参数表'),
            ('换行提示', '`Wrap`（默认 `false`）', '`outline` 且项数多时由调用方设为 `true` 并按两行布局；组件不自动换行'),
            ('尺寸', '`Size`：`sm` / `md`', '`sm` 高 36（紧凑 34）、字号 12.5、内边距 11；`md` 高 44（紧凑 42）、字号 13、内边距 13'),
            ('高度覆盖', '`Height`：`0` 或 `30–46`', '`0` = 按 `Size` 与断点取默认；非 0 显式覆盖（如历史筛选紧凑 32）'),
            ('项间距', '`Gap`：`4–8`，默认 6', '紧凑由调用方传 4/5'),
        ],
        notes=[
            '`Value` 必须是某个 `Option.Value`；传入不存在的值时按未选中渲染且不触发回调，直到调用 `SetValue` 或重建为合法值。',
            '`Options` 项数按 2–8 设计；超过 8 项或少于 2 项属调用错误，应在评审阶段拆分为多个组（如操作日志类型拆两行仍为一组 8 项）。',
            '不要在 `OnChanged` 内重建本组：直接 `SetValue` 或仅重渲染结果区；控制器重建时保持选中值一致。',
            '组件不执行筛选逻辑，也不修改查询条件；它只回传被选中的 `Value`。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌',
        deny='业务包；筛选与查询计算（由控制器处理）；C05（父为卡片工具区，由父组合）',
        api_note='附录 A 未列出 `NewCyChipGroup` 与 `CyChipGroupOptions`：按附录 A 统一命名规则应为 `NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup`【待确认】。规格 §5 实现要点列出补充参数 `Variant/Wrap`（未进入参数表）；`SetValue` 未在 §5 具名。',
        state=[
            '内部状态仅当前选中索引（由 `Value` 初始化）：单选互斥，任何时刻恰有一项处于选中态。',
            '命中：每个胶囊整体为热区（高 = 36/44 或 `Height`，宽按文字 + 内边距），实现 `fyne.Tappable`；点击未选项 → 更新选中索引并调用 `OnChanged(new)`；点击已选项 → 无变化、不回调。',
            '按下瞬时：底色相对常态加深/变浅一档，抬起后回到选中或未选态；无 hover 依赖。',
            '`Size/Height` 越界：`Size` 非 `sm/md` 回退 `sm`；`Height` 非 0 时钳制到 30–46。`Gap` 钳制到 4–8。',
        ],
        style=[
            '未选（chip）：底 `surface2`、1px `border` 描边、字 `text2`；选中：底 `primarySoft`、边 `#c3d7fd`、字 `primary`；圆角 7。',
            'outline 变体：底白、1px `borderStrong`、圆角 7、字号 12.5、高 36/紧凑 34；选中态与 chip 相同（`primarySoft` + `#c3d7fd` + `primary`）。',
            '尺寸：`sm` 高 36（紧凑 34）、字号 12.5、水平内边距 11；`md` 高 44（紧凑 42）、字号 13、水平内边距 13；文字单行居中。',
        ],
        a11y=[
            '选中态同时以「浅蓝底 + 主色文字」双编码表达，不单靠颜色；文字本身即选项语义。',
            '`sm` 高 36 小于 44：历史筛选控件位于卡片工具区，其所在整行可点区域需 ≥44 或在 Compact 下不低于 32 的既定例外（规格 §6.9）；不得再缩小 `Gap` 至 <4。',
            '组内各项文字对比度满足 ≥4.5:1（`text2` / `primary` on `surface2` / `primarySoft`）。',
        ],
        tests=[
            ('功能', 'Given 3 项（all/printed/blocked）`Value:"all"` When 布局', '「全部」呈选中态（`primarySoft` 底、`primary` 字），其余未选（`surface2` 底、`text2` 字）；三项单行排列、间距 6'),
            ('交互', 'Given 选中 `all` When 点击 `printed`', '`OnChanged("printed")` 调用一次；选中态移至 `printed`'),
            ('交互', 'Given 选中 `printed` When 再次点击 `printed`', '不触发 `OnChanged`，选中态不变'),
            ('状态', 'Given 选中 `all` When `SetValue("blocked")`', '选中态移至 `blocked`，不触发 `OnChanged`'),
            ('边界', 'Given `Size:"md", Height:32` When 布局', '高度按 `Height` 覆盖为 32；`Height:60` 时钳制为 46'),
            ('功能', 'Given `Variant:"outline"` 8 项 When 在父容器按 4+4 两行布局', '各项为白底描边圆角 7、选中项 `primarySoft`；两行均不超出 1366 宽'),
            ('边界', 'Given `Value:"unknown"` When 构造', '无选中项渲染，不 panic；随后 `SetValue("all")` 恢复正常'),
            ('布局', 'Given 4 项 `Size:"sm", Gap:4` When 布局', '总宽 = 4 项宽 + 3×4，单行不换行'),
        ],
        accept=[
            '未选 / 选中 / 按下三态的配色、圆角、字号、内边距与 §5 C21 一致；`outline` 变体表现符合 §5 实现要点。',
            '单选互斥、点击已选项不回调、仅值变化时触发一次 `OnChanged`。',
            '历史筛选 3 项、日志范围 4 项、操作日志类型 8 项均可按典型用法复现。',
            '不依赖业务包；`Variant/Wrap` 与 `SetValue` 已标注待确认。',
        ],
        tbd=[
            ('构造函数 `NewCyChipGroup` 与 `Options` 类型 `CyChipGroupOptions` 未列入附录 A', '按统一命名规则预留 `NewCyChipGroup(o CyChipGroupOptions) *CyChipGroup`；开发前补录附录 A'),
            ('补充参数 `Variant`、`Wrap` 仅见于 §5 实现要点，未进入参数表', '实现按 `Variant:"chip"`、`Wrap:false` 默认值预留；同步回填 §5 参数表'),
            ('无 setter：`SetValue` 未在规格 §5 具名', '默认由控制器重建；如需原地切换，先在附录 A 冻结 `SetValue(value string)`'),
        ],
        demo='`styles.css` `.chip` / `.chip.active` / `.op-chip`；`app.js` `renderHistory` 筛选组、`renderLogs` 范围 chips、`renderOpLogs` 类型按钮组',
        complexity='中（胶囊/描边两套变体 + 单选状态与命中）',
        file_note='`CyChipGroup`、`ChipOption`、`cyChip` 子项绘制、单选状态、`Tappable`、`Variant` 两套样式',
    ),

    dict(
        id='C22', name='CySegmentedTabs', layer='form', file='cy_segmented_tabs.go',
        ep='`el-tabs` / `el-segmented`', priority='P0', interactive=True,
        pos='分段标签页控件：灰底容器 + 内嵌主色胶囊的选中态，直接嵌入卡片头部右侧作为「接收日志 / 打印日志 / 操作日志」切换；只负责标签外观与切换回调，不承载内容区。',
        base='''tabs := ui.NewCySegmentedTabs(ui.CySegmentedTabsOptions{
    Items: []ui.TabItem{
        {Value: "receive", Label: "接收日志"},
        {Value: "print", Label: "打印日志"},
        {Value: "operation", Label: "操作日志"},
    },
    Value: "receive",
    MinHeight: 40,
    OnChanged: func(v string) { ctrl.setLogTab(v) },
})''',
        base_note='不采用 `container.NewAppTabs`：其自带完整 Tab 栏与内容区、选中样式遵循主题按钮，与 DEMO「胶囊嵌入卡头」的布局和「查询区 / 操作日志」完全不同的内容区结构不符；内容切换由控制器在 `OnChanged` 中重渲染卡片主体。',
        typical=[
            ('系统日志卡片头（B06）', '`Items` 3 项：`receive` 接收日志 / `print` 打印日志 / `operation` 操作日志；`Value` 为当前日志 Tab；`MinHeight:40`（紧凑 36）'),
            ('切换处理', '`OnChanged(v)` → 控制器关闭时间字段弹层（O9）、重置查询范围与结果为全量、按 `v` 重渲染卡片主体；组件自身不重渲染内容'),
            ('外部同步', '控制器改变 Tab 时调用 `tabs.SetValue(v)`，避免重建卡头'),
        ],
        events=[
            ('`OnChanged`', '`func(value string)`', '点击非当前项时同步调用，参数为新项 `Value`；点击当前项不调用。'),
        ],
        methods_extra=[
            ('`SetValue(value string)`', '设置激活项并重绘（规格 §5 使用说明：`tabs.SetValue(logTab)`）；不触发 `OnChanged`；签名待冻结【待确认】'),
        ],
        custom=[
            ('标签集合', '`Items []TabItem{Value, Label}`', '2–5 项；每项为独立胶囊，标签文字单行'),
            ('最小高', '`MinHeight`：`36–44`，默认 40', '决定容器（内边距 4 + 标签高）的基准高度；紧凑传 36'),
            ('激活项', '`Value`', '必须是某 `Item.Value`；激活项为主色底白字'),
        ],
        notes=[
            '组件不持有内容区，也不缓存各 Tab 的内容；切换即回调，由控制器决定重渲染逻辑。',
            '`Items` 按 2–5 项设计；超出时文字会挤压，应在设计阶段拆分。',
            '`Value` 不在 `Items` 中时按首项渲染并记调试日志，不 panic；随后以 `SetValue` 或重建纠正。',
            '不使用 `Disabled`：DEMO 不存在禁用 Tab 的场景，参数表不设该字段。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌',
        deny='业务包；日志查询与渲染逻辑（由控制器处理）；`container.AppTabs`（规格 §5 实现要点明确不采用）',
        api_note='附录 A 未列出 `NewCySegmentedTabs` 与 `CySegmentedTabsOptions`：按命名规则应为 `NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs`【待确认】。`SetValue` 见 §5 使用说明，签名待冻结。',
        state=[
            '内部状态仅当前激活索引（由 `Value` 初始化）；每次点击更新索引并立即重绘容器内各项底色。',
            '命中：每个标签胶囊为热区（高 ≥36，内边距 0×18，紧凑 0×12），实现 `fyne.Tappable`；点击非当前项 → `OnChanged(new)`；点击当前项 → 无变化、不回调。',
            '按下瞬时：标签底色相对常态加深一档；无 hover 依赖、无滑动切换手势。',
            '`MinHeight` 超出 36–44 取边界值；`Items` 为空时渲染为空容器，不 panic。',
        ],
        style=[
            '容器：底 `surface2`、1px `border` 描边、圆角 9、内边距 4、项间距 6。',
            '未选标签：透明底、`text2` 字、13.5px 粗（紧凑 12.5px）；选中标签：底 `primary`、白字；标签圆角 7、水平内边距 18（紧凑 12）、高 `MinHeight`。',
            '阴影省略（与规格 §5 状态变化一致）；选中态同时由底色与文字反色双编码。',
        ],
        a11y=[
            '标签文字即语义；选中项以「主色底 + 白字」双编码，不单靠颜色。',
            '标签高 36–40、宽 ≥ 文字 + 36：虽低于 44，位于卡片头工具区且一项宽度远超 44 宽，纵向热区按容器高（内边距 4）略扩大命中范围（实现时按容器整体高度响应）。',
            '文字对比度：未选 `text2` on `surface2`、选中白字 on `primary` 均 ≥4.5:1。',
        ],
        tests=[
            ('功能', 'Given 3 项 `Value:"receive", MinHeight:40` When 布局', '容器底 `surface2` 圆角 9 内边距 4；「接收日志」为主色底白字，其余透明底 `text2`'),
            ('交互', 'Given 当前 `receive` When 点击「打印日志」', '`OnChanged("print")` 调用一次；激活胶囊移至「打印日志」'),
            ('交互', 'Given 当前 `print` When 再次点击「打印日志」', '不触发 `OnChanged`'),
            ('状态', 'Given 当前 `receive` When `SetValue("operation")`', '激活态移至「操作日志」，不触发 `OnChanged`'),
            ('边界', 'Given `Value:"unknown"` When 构造', '按首项渲染，不 panic'),
            ('边界', 'Given `MinHeight:30` / `60` When 构造', '分别钳制为 36 / 44'),
            ('布局', 'Given 3 项中文标签 When 放入 1366 宽卡片头右侧', '三标签单行完整显示，不换行、不被截断'),
        ],
        accept=[
            '容器与标签的配色、圆角、内边距、字号、最小高与 §5 C22 一致；未使用 `AppTabs`。',
            '仅点击非当前项触发一次 `OnChanged`；`SetValue` 可外部同步。',
            '3 个标签在 1920 与 1366 两档均常驻卡片头右侧、不换行。',
            '不承担内容渲染，不依赖业务包；构造与 `SetValue` 已标注待确认。',
        ],
        tbd=[
            ('构造函数 `NewCySegmentedTabs` 与 `CySegmentedTabsOptions` 未列入附录 A', '按命名规则预留 `NewCySegmentedTabs(o CySegmentedTabsOptions) *CySegmentedTabs`；开发前补录附录 A'),
            ('`SetValue` 仅在 §5 使用说明出现，签名未冻结', '按 `SetValue(value string)` 预留；开发前在附录 A 冻结'),
        ],
        demo='`styles.css` `.seg` / `.seg-btn` / `.seg-btn.active`；`app.js` `renderLogs` 卡头 Tab 模板',
        complexity='中（容器 + 子胶囊自绘、切换状态与外同步）',
        file_note='`CySegmentedTabs`、`TabItem`、`cySegTab` 子项、容器绘制、`Tappable`、`SetValue`',
    ),

    dict(
        id='C23', name='CyOptionCardGroup', layer='form', file='cy_option_card_group.go',
        ep='`el-radio-group` + `el-radio`（`border` / `disabled`）+ 卡片式自定义内容', priority='P0', interactive=True,
        pos='大选项卡组（卡片式单选）：每项由标题 + 说明/徽标组成，可禁用并显示徽标；用于「任务接收协议」3 选 1（SSE / RabbitMQ / MQTT）与「接收模式」2 选 1（全量接收 / 按账套角色），登录自检弹层右栏与设置页「运行与接收配置」卡共用同一组件，仅切换 `Compact` 与 `Columns`。',
        base='''proto := ui.NewCyOptionCardGroup(ui.CyOptionCardGroupOptions{
    Items: []ui.OptionCard{
        {Value: "sse", Label: "SSE", Note: "默认 · 服务端事件推送", CompactNote: "默认 · 当前可用"},
        {Value: "rabbitmq", Label: "RabbitMQ", Note: "二期迭代", CompactNote: "二期迭代", Disabled: true, DisabledBadge: "二期迭代"},
        {Value: "mqtt", Label: "MQTT", Note: "二期迭代", CompactNote: "二期迭代", Disabled: true, DisabledBadge: "二期迭代"},
    },
    Value: "sse",
    Columns: 3,
    OnChanged: func(v string) { ctrl.setRecvProtocol(v) },
})''',
        base_note='自检弹层右栏与设置页卡片共用同一份 `Items` 常量，仅 `Compact`（设置卡为 `true`）与 `Columns` 不同；选项切换后的日志、Toast 与配置写入由控制器在 `OnChanged` 中处理，组件本身不写业务状态。',
        typical=[
            ('任务接收协议 3 选 1（自检弹层 / 设置卡）', '`Items` 3 项：SSE 可用（`Note:"默认 · 服务端事件推送"`, `CompactNote:"默认 · 当前可用"`）；RabbitMQ、MQTT `Disabled:true` 且徽标「二期迭代」；`Columns:3`'),
            ('接收模式 2 选 1', '`全量接收（默认）` / `按账套角色`；`Columns:2`'),
            ('紧凑样式（设置页卡 B05）', '`Compact:true`：最小高 54、内边距 6×8、标题 12.5、说明 10.5、间距 6；说明使用 `CompactNote`'),
            ('非紧凑样式（自检弹层 B02 右栏）', '`Compact:false`：最小高 66、内边距 9×12、标题 14、说明 11.5、间距 9；说明使用 `Note`'),
        ],
        events=[
            ('`OnChanged`', '`func(value string)`', '点击启用且非当前项的卡片时同步调用；点击已选项或禁用项不调用。'),
        ],
        custom=[
            ('选项数据', '`Items []OptionCard`', '`{Value, Label, Note, CompactNote, Disabled, DisabledBadge}`；`Note` 为空回退 `Label`；`DisabledBadge` 默认「二期迭代」'),
            ('样式档', '`Compact`', '`true` 为设置卡紧凑样式，`false` 为自检弹层标准样式'),
            ('列数', '`Columns`：`1–4`，默认 3', '等宽网格列数；协议 3 列、模式 2 列'),
            ('禁用项', '`Disabled` / `DisabledBadge`', '禁用卡片仍参与布局但不可点，灰色虚线边框 + 「二期迭代」徽标'),
        ],
        notes=[
            '`Value` 必须是某个启用项（`Disabled=false`）的 `Value`；若指向禁用项，按首项可用值渲染并记调试日志。',
            '选中卡片右上/标题内联的「当前」徽标与禁用徽标均由组件绘制，不需要调用方额外拼装标签。',
            '禁用项不实现点击语义（`Tapped` 直接返回），但仍占据网格位置，保证列宽稳定。',
            'SSE 是唯一可选协议：RabbitMQ / MQTT 不得通过改参数变为可用，除非二期迭代并更新规格。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌',
        deny='业务包；配置读写与日志（由控制器处理）；C29（由父容器排列，本组件自带网格）',
        api_note='附录 A 未列出 `NewCyOptionCardGroup` 与 `CyOptionCardGroupOptions`：按命名规则应为 `NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup`【待确认】。规格 §5 未具名任何 setter。',
        state=[
            '无持久状态：选中、禁用、按下均由 `Options` 决定；`Items` 或 `Value` 变化默认由控制器重建实例（或调用构建新实例替换）。',
            '命中：启用卡片整块为热区（宽 = 单元格宽，高 ≥ 最小高），实现 `fyne.Tappable`；禁用卡片不注册点击或 `Tapped` 返回。',
            '点击启用且非当前项 → `OnChanged(new)`；点击已选项 → 不回调；点击禁用项 → 不回调、无视觉变化。',
            '按下瞬时：选中/未选底色加深一档；`Columns` 超出 1–4 取边界值；`Columns` 大于 `Items` 数时多余列为空。',
        ],
        style=[
            '未选：白底、1px `borderStrong`、圆角 9；选中：底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、标题 `primary`，标题内联徽标「当前」（底 `#dce9ff`、字 `primary`）。',
            '禁用：底 `#f6f7f9`、虚线 `borderStrong`、整体不透明度 0.66，内联徽标（文本取 `DisabledBadge`，默认「二期迭代」）底 `#eceff3`、字 `text3`。',
            '非紧凑：最小高 66、内边距 9×12、标题 14px、说明 11.5px、行列间距 9；紧凑：最小高 54、内边距 6×8、标题 12.5px、说明 10.5px、间距 6。',
            '徽标为小圆角胶囊（高约 18–20、10.5px 粗）；卡片宽度填满单元格，文本左对齐、标题行可换行、说明单行或按宽换行。',
        ],
        a11y=[
            '选中态同时以「浅蓝底 + 蓝边 + 标题主色 +『当前』徽标」多重编码，不单靠颜色。',
            '禁用态以「灰底虚线 + 0.66 不透明度 + 徽标文字」表达，读屏由说明文本（如「二期迭代」）传达不可选原因。',
            '卡片最小高 54（紧凑）/66（标准）满足触摸目标 ≥44；卡片间距 6（紧凑）需确保相邻热区不重叠（命中按单元格内缩绘制区域判定）。',
        ],
        tests=[
            ('功能', 'Given 协议 3 项 `Value:"sse", Columns:3, Compact:false` When 布局', '三卡等宽三列、间距 9；SSE 呈选中态（`primarySoft` 底、`#a9c3f5` 边、标题 `primary`、「当前」徽标）；RabbitMQ/MQTT 灰底虚线、徽标「二期迭代」'),
            ('状态', 'Given `Compact:true` When 布局', '卡片最小高 54、内边距 6×8、标题 12.5、说明 10.5、间距 6；说明取 `CompactNote`'),
            ('交互', 'Given 选中 `sse` When 点击 RabbitMQ（禁用）', '不触发 `OnChanged`，选中态不变'),
            ('交互', 'Given 模式组 2 项选中「全量接收」 When 点击「按账套角色」', '`OnChanged` 调用一次并传入对应 `Value`；再次点击已选项不回调'),
            ('边界', 'Given `Value:"rabbitmq"`（禁用项）When 构造', '回退为首个启用项 `sse`，记调试日志，不 panic'),
            ('边界', 'Given `Columns:0` / `9` When 构造', '分别钳制为 1 / 4；`Items` 少于列数时网格补齐空位且无 panic'),
            ('状态', 'Given `Note:""` When 布局', '说明文本回退显示 `Label`；`CompactNote` 同理'),
        ],
        accept=[
            '选中 / 未选 / 禁用三态与标准、紧凑两档尺寸逐值符合 §5 C23。',
            '协议 3 选 1 与模式 2 选 1 两种布局正确，共用同一组件；禁用项不可选、不回调。',
            '徽标「当前」「二期迭代」由组件绘制，位置与配色一致。',
            '不处理业务写入；构造与选项类型已标注待确认。',
        ],
        tbd=[
            ('构造函数 `NewCyOptionCardGroup` 与 `CyOptionCardGroupOptions` 未列入附录 A', '按命名规则预留 `NewCyOptionCardGroup(o CyOptionCardGroupOptions) *CyOptionCardGroup`；开发前补录附录 A'),
            ('`Options` 结构 `OptionCard` 未在附录 A 定义', '字段按 §5 参数表逐字：`Value/Label/Note/CompactNote/Disabled/DisabledBadge`'),
            ('无 setter：`Value/Items` 更新方式未冻结', '默认由控制器重建实例或整体替换；如需原地更新，先在附录 A 冻结 `SetValue/SetItems`'),
        ],
        demo='`styles.css` `.opt-card` / `.opt-card.active` / `.opt-card.disabled` / `.opt-card-badge`；`app.js` `renderProtocolOpts` / `renderModeOpts` / 自检右栏',
        complexity='中（卡片多态绘制 + 等权网格 + 禁用徽标）',
        file_note='`CyOptionCardGroup`、`OptionCard`、`cyOptionCard` 卡片绘制、徽标、等权网格布局、`Tappable`',
    ),

    dict(
        id='C24', name='CyOptionButtonGroup', layer='form', file='cy_option_button_group.go',
        ep='`el-radio-group` + `el-radio-button`', priority='P0', interactive=True,
        pos='选项按钮组：等高按钮单选，可带前置图标并在选中时切换为勾选图标；用于「打印机类型」（普通打印机 / 针式打印机）、「联数类型」（二联–七联 6 项，3 列×2 行）与「规格」（一等 / 二等 / 三等）。',
        base='''printerType := ui.NewCyOptionButtonGroup(ui.CyOptionButtonGroupOptions{
    Options: []ui.OptionItem{
        {Value: "dotmatrix", Label: "针式打印机", Icon: "printer", ActiveIcon: "check"},
        {Value: "normal", Label: "普通打印机", Icon: "printer", ActiveIcon: "check"},
    },
    Value: "dotmatrix",
    Columns: 0,      // 0 = 单行等宽；>0 = 固定列数换行
    MinHeight: 46,
    Gap: 10,
    OnChanged: func(v string) { ctrl.setPrinterType(v) },
})''',
        base_note='联数 6 项用 `Columns:3, MinHeight:44, Gap:8`（3 列 × 2 行）；规格 3 项用 `Columns:3, MinHeight:44`。切到「普通打印机」后，联数与规格两组由控制器整组替换为固定说明（不渲染本组件），切回针式时恢复。',
        typical=[
            ('打印机类型（B05 纸张卡）', '2 项单行等宽：`dotmatrix` 针式打印机 / `normal` 普通打印机；`Columns:0, Gap:10, MinHeight:46`；`Icon:"printer", ActiveIcon:"check"`'),
            ('联数类型（B05 纸张卡）', '6 项：二联 / 三联 / 四联 / 五联 / 六联 / 七联；`Columns:3, MinHeight:44, Gap:8`；`Value` 默认三联'),
            ('规格（B05 纸张卡）', '3 项：一等 / 二等 / 三等；`Columns:3, MinHeight:44`；`Value` 默认二等'),
            ('联动约束', '普通打印机模式下不渲染本组件（联数 / 规格整组隐藏，显示「A4 · 普通打印机固定纸张规格」及不可配置提示）；切回针式恢复记忆值'),
        ],
        events=[
            ('`OnChanged`', '`func(value string)`', '点击非当前项时同步调用，参数为新项 `Value`；点击已选项不调用。'),
        ],
        custom=[
            ('选项数据', '`Options []OptionItem`', '`{Value, Label, Icon, ActiveIcon}`；`Icon` 为未选中图标（可空），`ActiveIcon` 为选中图标（可空；打印机类型用 `ActiveIcon:"check", Icon:"printer"`）'),
            ('列数', '`Columns`：`0` 或 `1–4`', '`0` = 单行等宽均分；`>0` = 固定列数等宽网格换行（联数 3 列×2 行）'),
            ('按钮高', '`MinHeight`：`40–52`，默认 46', '按钮最小高（网格内 44、紧凑 44）'),
            ('间距', '`Gap`：`6–12`，默认 8', '行列间距（类型行 10、网格 8）'),
        ],
        notes=[
            '`Value` 必须是某 `Option.Value`；传入不存在值时按未选中渲染并记调试日志，不 panic。',
            '按钮文字单行不截断：联数 3 列在 1366 宽下每列需 ≥72px，列宽不足时应减少列数或缩短文案（不得截断）。',
            '本组件不负责「普通打印机隐藏联数/规格」的联动，也不写纸张配置；联动与写入由控制器完成（切组即替换整个按钮组实例）。',
            '选中态除底色与描边外，还需通过 `ActiveIcon`（如 `check`）做第二重编码。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标',
        deny='业务包；纸张规格计算（`paperSpec` 由控制器完成）；C29（由父容器排列，本组件自带网格）',
        api_note='附录 A 未列出 `NewCyOptionButtonGroup` 与 `CyOptionButtonGroupOptions`：按命名规则应为 `NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup`【待确认】。规格 §5 未具名 setter；与 C23 共用圆角底/边框绘制逻辑（实现要点）。',
        state=[
            '无持久状态：选中项由 `Value` 决定；`Value/Options` 变化默认由控制器重建（如切换打印机类型后整组重建纸张区）。',
            '命中：每个按钮整块为热区（高 = `MinHeight`，宽 = 单元格宽），实现 `fyne.Tappable`；点击非当前项 → `OnChanged(new)`；点击已选项 → 不回调。',
            '按下瞬时：底色加深一档；无 hover 依赖。',
            '`Columns` 负值按 0 处理、大于 4 取 4；`MinHeight` 钳制 40–52；`Gap` 钳制 6–12。',
        ],
        style=[
            '未选：白底、1px `borderStrong`、字 `text2`；选中：底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、字 `primary`，图标按 `ActiveIcon` 绘制；圆角 9。',
            '字号 14（网格 13.5，紧凑 12.5）；图标 17px，图标与文字间距 7；按钮内文字单行居中。',
            '复用 C23 `cyOptionCard` 的圆角底 / 边框绘制逻辑（简化为单行图标 + 文字），保持选中 / 未选 / 按下一套配色。',
        ],
        a11y=[
            '选中态由「浅蓝底 + 蓝边 + 主色文字 + 勾选图标」多重编码，不单靠颜色；文字即选项语义。',
            '按钮高 44–46 满足触摸目标 ≥44；列间距 8、行间距 8 满足间距要求且热区不重叠。',
            '图标为装饰或第二重编码，读屏只读 `Label` + 选中状态。',
        ],
        tests=[
            ('功能', 'Given 类型 2 项 `Columns:0, MinHeight:46, Value:"dotmatrix"` When 布局', '两按钮单行等宽、间距 10；「针式打印机」浅蓝底 + `#a9c3f5` 边 + `primary` 字 + `check` 图标'),
            ('功能', 'Given 联数 6 项 `Columns:3, MinHeight:44` When 布局', '3 列 × 2 行等宽网格、行列间距 8；每个按钮高 ≥44；文字单行不截断'),
            ('交互', 'Given 选中「三联」When 点击「四联」', '`OnChanged` 调用一次并传入四联 `Value`；再次点击「四联」不回调'),
            ('状态', 'Given 选中「针式打印机」When 控制器重建为「普通打印机」选中', '选中态移至 `normal`，图标切换为 `check`；本组件不自行处理联数隐藏'),
            ('边界', 'Given `Columns:7` / `MinHeight:20` / `Gap:20` When 构造', '`Columns` 取 4、`MinHeight` 取 40、`Gap` 取 12，不 panic'),
            ('边界', 'Given `Value:"none"` When 构造', '无选中项渲染，不 panic'),
            ('布局', 'Given 联数 3 列 When 父宽 1366（列宽 ≥72）', '按钮文字「二联」至「七联」完整显示、不截断；图标与文字间距 7'),
        ],
        accept=[
            '未选 / 选中 / 按下配色与圆角、字号、图标尺寸、间距符合 §5 C24，绘制逻辑与 C23 一致。',
            '`Columns=0` 单行等分与 `Columns>0` 等宽网格换行两种布局正确。',
            '打印机类型、联数、规格三处配置按典型参数可复现；仅值变化时回调一次。',
            '不写纸张配置、不处理联动；构造与类型已标注待确认。',
        ],
        tbd=[
            ('构造函数 `NewCyOptionButtonGroup` 与 `CyOptionButtonGroupOptions` 未列入附录 A', '按命名规则预留 `NewCyOptionButtonGroup(o CyOptionButtonGroupOptions) *CyOptionButtonGroup`；开发前补录附录 A'),
            ('`OptionItem` 未在附录 A 定义；`Icon`/`ActiveIcon` 为空时的绘制规则仅以「可空」描述', '字段按 §5 参数表：`Value/Label/Icon/ActiveIcon`；为空时不预留图标宽度与间距'),
            ('无 setter：`Value/Options/Columns` 更新方式未冻结', '默认由控制器重建实例；如需原地更新，先在附录 A 冻结 `SetValue/SetOptions/SetColumns`'),
        ],
        demo='`styles.css` `.opt-grid` / `.opt` / `.opt.active`；`app.js` 设置页 `renderPaperConfig` 中类型、联数、规格按钮组',
        complexity='中（单行等分 / 网格换行两套布局 + 图标切换）',
        file_note='`CyOptionButtonGroup`、`OptionItem`、`cyOptionBtn` 按钮绘制、等分与网格布局、`Tappable`',
    ),

    dict(
        id='C25', name='CyInput', layer='form', file='cy_input.go',
        ep='`el-input`（`type` / `placeholder` / `disabled` / `prefix-icon`）+ `el-input-number`（`min` / `max`）+ `el-form-item`（`label` / `required` / `help` / `error`）', priority='P0', interactive=True,
        pos='带外框装饰的输入框：内嵌 `widget.Entry` 负责文本编辑，自绘外框负责常态 / 聚焦 / 错误 / 禁用四态；覆盖任务数据获取接口表单（地址、凭据、间隔、超时）、SSE 推送接口地址（裸输入态）与日志搜索框（前缀放大镜）；实现 `CyField` / `CyValueField` 契约，是 C29 表单的唯一文本输入实现。',
        base='''url := ui.NewCyInput(ui.CyInputOptions{
    Key: "taskUrl", Label: "任务地址", Required: true,
    Kind: "text", MinHeight: 46, Radius: 8,
    Placeholder: "http://192.168.1.100:8080/api/print/tasks",
    Help: "必填，完整 http/https 地址；应用启动时与每次进入打印任务页前校验",
    OnChanged: func(v string) { ctrl.clearAddrError() },
})

// 搜索框：无标签 + 前缀图标
search := ui.NewCyInput(ui.CyInputOptions{
    Key: "qKeyword",
    Placeholder: "输入客户名称 / 收件人 / 联系方式模糊查询，或输入、扫描发货单号 / 创盈编码 / 快递面单（快递号）精确查询",
    PrefixIcon: "search", MinHeight: 44, Radius: 9,
    OnSubmitted: func(v string) { ctrl.runQuery() },
})''',
        base_note='`Validate()` 顺序固定：① `Required` 且去空白后为空 →「请填写{Label}」；② `Kind=="number"` 解析失败 →「请输入有效数字」；③ 配置了 `ValidateFn` → 返回其错误。`number` 的 `Min/Max` 不在输入过程中阻断键入，由控制器保存时钳制（复现 DEMO `Math.min/Max` + 非法回退默认值）；`OnChanged` 时默认自动清除已有错误（复现 DEMO 输入即移除红框）。',
        typical=[
            ('任务数据获取接口表单（B05 / C29）', '任务地址：`Key:"taskUrl", Label:"任务地址", Required:true, Kind:"text", MinHeight:46`；凭据：`Kind:"password", Placeholder:"仅在启用鉴权时填写"`；轮询间隔：`Kind:"number", Min:5, Max:600, Value:"30"`；请求超时：`Kind:"number", Min:1, Max:60, Value:"5"`'),
            ('SSE 推送接口地址（自检弹层右栏 / 设置卡）', '裸输入态（`Label` 为空隐藏标签行），`Kind:"text"`，`Placeholder` 为默认推送地址，`MinHeight` 紧凑 40 / 常规 46；旁置「保存」按钮（C19）；保存后由控制器校验并写入'),
            ('日志搜索框（B06）', '`Key:"qKeyword"`、`PrefixIcon:"search"`、`MinHeight:44, Radius:9`，无标签；`OnSubmitted` 触发查询；`OnChanged` 由控制器做扫码聚合与普通键入区分'),
            ('校验错误呈现', '控制器调用 `SetError(msg)` 后：输入框边 `blocked` + 外圈 3px `rgba(220,38,38,.09)` 聚焦环 + 下方红色错误行；`ClearError()` 或输入变化清除'),
            ('数值字段钳制', '`number` 保存时由控制器读取 `Value()` 解析并按 `[Min, Max]` 钳制；非法或空值回退默认值；`Validate()` 自身只判非数字与必填'),
        ],
        events=[
            ('`OnChanged`', '`func(value string)`', '每次键入触发，参数为当前文本；默认同时清除已有错误态；不负责数值钳制。'),
            ('`OnSubmitted`', '`func(value string)`', '在输入框内回车提交时触发（如搜索框回车查询）。'),
        ],
        methods_extra=[
            ('`ValidateFn func(value string) error`（`Options` 字段）', '§5 实现要点 8 提到的可选校验函数；附录 A `CyInputOptions` 未列出，字段与是否保留待确认【待确认】'),
        ],
        custom=[
            ('输入类型', '`Kind`：`text / password / number`', '`password` 掩码显示；`number` 仅数字并参与数值校验，`Min/Max` 仅保存时钳制'),
            ('标签区', '`Label` / `Required` / `Help`', '标签 13px 粗，`Required` 在标签后显示红色 `*`；`Label` 为空时隐藏标签行（裸输入态）；`Help` 为标签下 12px `text3` 帮助文'),
            ('前缀图标', '`PrefixIcon`', 'C02 图标名，输入框内左侧图标（搜索框 `search`），占据 38px 前缀区'),
            ('尺寸', '`MinHeight`：`38–54`，默认 46；`Radius`：`6–12`，默认 8', '输入框高与圆角；紧凑可传 42/40，搜索框 44/9'),
            ('错误态', '`Error` / `SetError(msg)` / `ClearError()`', '`Error` 非空时显示红色错误行 + 红描边 + 浅红聚焦环；错误态优先于聚焦态'),
            ('禁用', '`Disabled` / `SetDisabled(b)`', '禁用时外框底 `#f6f7f9`、文字 `#b6c0cc`，不接收输入'),
            ('值读写', '`Value()` / `SetValue(v)`', '供 `CyValueField` 与控制器统一读写字符串值'),
        ],
        notes=[
            '错误行由组件自绘（12.5px `blocked`，距输入框 6px），不得使用 `Entry.SetValidationError`，避免 Entry 在框下追加内置错误文案造成重复与错位。',
            '编辑内核必须是 `widget.Entry`（保证光标、选区、复制粘贴、中文输入法），不得自绘文本编辑器。',
            '`CyTheme.Color()` 将 `ColorNameInputBackground` 与 `ColorNameInputBorder` 映射为全透明，仅本组件与 C26 使用这两个色名；其他组件均为自绘，不受影响。',
            '聚焦光晕绘制在框外 3px 范围：控件须预留 3px 外边距，避免光晕遮挡相邻字段或文字。',
            '`number` 不在键入过程中阻断非法字符或越界值；`Min/Max` 钳制由控制器保存时完成，组件 `Validate()` 只返回「请输入有效数字」/「请填写…」。',
            '不要把 `Placeholder` 当作 `Label` 使用：无标签的搜索框/推送地址须在上下文（卡头、按钮）中已有明确语义。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`strconv`、`strings`；C01 令牌、C02 图标、`widget.Entry`',
        deny='业务包；C29（表单容器只依赖 `CyField` 接口）；URL 格式等业务校验（经 `ValidateFn` 由控制器注入）',
        api_note='附录 A 冻结 `NewCyInput(o CyInputOptions) *CyInput` 与全部方法：`FieldKey/CanvasObject/Validate/SetError/ClearError/Value/SetValue/SetDisabled`。注意：附录 A 的 `CyInputOptions` 未包含 `Error` 与 `ValidateFn`（§5 参数表有 `Error`，§5 实现要点 8 有 `ValidateFn`），且 `Min/Max` 类型在 §5 为 `float32`、在附录 A 为 `float64`，见 §10。',
        state=[
            '内部状态：外框视觉四态（常态 / 聚焦 / 错误 / 禁用）+ 文本值；状态由 `Error`、`Disabled`、当前焦点决定，错误态优先级最高。',
            '聚焦判定：`cyInputDecor.refreshFocus()` 通过 `canvas.Focused() == entry` 查询（`fyne.Canvas` 提供 `Focused() fyne.Focusable`），在 `entry.OnCursorChanged` 与控制器显式 `decor.SetFocused(true)` 时刷新；失焦时恢复常态。',
            '错误态：`SetError(msg)` 置 `Error` 并刷新 → 边 `blocked` + 外圈 3px `rgba(220,38,38,.09)` + 错误行出现；`ClearError()` / `SetError("")` 置空并刷新；`OnChanged` 默认自动清除已有错误。',
            '`Validate()`：`Required && trim(Value)==""` → `请填写{Label}`；`Kind=="number"` 且 `strconv.ParseFloat` 失败 → `请输入有效数字`；配置 `ValidateFn` → 返回其错误；否则 `nil`。空值且非必填的 `number` 字段视为使用默认值，不报错。',
            '`SetValue(v)`：同步写入 `entry.Text` 并刷新（不触发 `OnChanged`）；`SetDisabled(true)` 禁用 `entry` 并把外框切为禁用配色。',
            '`SetError/ClearError/SetValue/SetDisabled` 均不重建 `Entry`，避免丢失焦点与未完成的中文输入法组合串。',
        ],
        style=[
            '外框：`surface` 底、圆角 `Radius`（默认 8）、1px `borderStrong`；聚焦 1px `primary` + 外圈 3px `rgba(37,99,235,.11)`；错误 1px `blocked` + 外圈 3px `rgba(220,38,38,.09)`；禁用底 `#f6f7f9`、文字 `#b6c0cc`。',
            '内部布局（`cyInputDecor` 实现 `fyne.Layout`）：左内边距 12 → 可选前缀图标区（18 + 间距 8）→ `Entry` 弹性 → 右内边距 12；`Entry` 高度分配为 `MinHeight`。',
            '文本：`Entry` 仅负责文字/光标（主色）/选择（`primarySoft`）；占位文 `text3`；标签 13px 粗 + 红色 `*`；帮助 12px `text3`；错误行 12.5px `blocked` 距输入框 6px。',
            '标签行高 20、与输入框间距 7；帮助/错误行条件显示；字段整体宽度撑满父容器；单行不换行（横向滚动由 `Entry` 承担）。',
        ],
        a11y=[
            '标签文本与该输入框的关联在视觉上由「标签 → 控件」纵向相邻表达；`Label` 为空（搜索框/推送地址）时语义由上下文（卡头标题、按钮文案）提供，读屏标签由 `Key` 或外部 `A11yLabel` 补充。',
            '错误必须同时有红色描边与文字错误行（颜色 + 文字双编码），不只用红框；错误文案应可读（≥12.5px、`blocked` 在 `surface` 上对比度达标）。',
            '触摸目标：输入框高默认 46（≥44），紧凑最小 40；表单内字段间距 14，不重叠。',
            '不使用 hover 才可见的提示；`Help` 常驻显示在标签下方。',
        ],
        tests=[
            ('功能', 'Given `Label:"任务地址", Required:true, MinHeight:46, Radius:8` When 布局', '标签 13px 粗后跟红色 `*`；输入框高 46、圆角 8；标签行与输入框间距 7'),
            ('状态', 'Given 输入框未聚焦 When 点击进入', '边变 `primary` 并出现 3px 外圈 `rgba(37,99,235,.11)`；失焦恢复 1px `borderStrong`'),
            ('状态', 'Given 已聚焦 When `SetError("地址格式无效")`', '边变 `blocked`、外圈 `rgba(220,38,38,.09)`，框下 6px 出现红色错误行（错误优先于聚焦）；`ClearError()` 后恢复聚焦态'),
            ('状态', 'Given 错误态 When 再键入任意字符', '默认自动清除错误，错误行消失、描边恢复'),
            ('功能', 'Given `Key:"taskUrl", Required:true, Value:"  "` When `Validate()`', '返回错误「请填写任务地址」'),
            ('功能', 'Given `Kind:"number", Value:"abc"` When `Validate()`', '返回「请输入有效数字」；`Value:"30"` 时返回 nil'),
            ('状态', 'Given `Value:"旧"` When `SetValue("新")`', '`Entry` 文本变为「新」，`Value()` 返回「新」，不触发 `OnChanged`；焦点与光标状态保留'),
            ('状态', 'Given `Disabled:false` When `SetDisabled(true)`', '底变 `#f6f7f9`、文字 `#b6c0cc`，键入无效；`SetDisabled(false)` 恢复可输入'),
            ('功能', 'Given `Kind:"password", Value:"secret"` When 布局', '文本以掩码显示；`Value()` 仍返回明文'),
            ('布局', 'Given `PrefixIcon:"search", MinHeight:44, Radius:9` When 布局', '左侧图标区 38px、文本区自 38px 起；高 44、圆角 9'),
            ('边界', 'Given `MinHeight:20` / `80`、`Radius:2` / `30` When 构造', '`MinHeight` 钳制为 38 / 54，`Radius` 钳制为 6 / 12，不 panic'),
            ('交互', 'Given `OnSubmitted` 已设置 When 输入框内回车', '`OnSubmitted(value)` 调用一次，参数为当前文本'),
        ],
        accept=[
            '外框四态（常态 / 聚焦 / 错误 / 禁用）的描边、聚焦环、底色与 §5 C25 及实现要点 1–8 一致；错误行不使用 `Entry.SetValidationError`。',
            '`CyField` / `CyValueField` 全部方法可用；`Validate()` 三条规则顺序正确。',
            '`Entry` 原生编辑能力（光标、选区、复制粘贴、中文输入法）可用；主题透明映射仅影响输入框背景/边框色名。',
            '`number` 不在键入时阻断，钳制由控制器保存时处理；`password` 掩码正确且 `Value()` 返回明文。',
            '偏差项（`Error`/`ValidateFn` 字段、`Min/Max` 类型）已在 §10 标注待确认。',
        ],
        tbd=[
            ('附录 A `CyInputOptions` 未列 `Error` 与 `ValidateFn`（§5 参数表列 `Error`，§5 实现要点 8 提到 `ValidateFn func(value string) error`）', '`Error` 以 `SetError/ClearError` 为运行时入口；`ValidateFn` 是否进入 `CyInputOptions` 须先补录附录 A 并冻结字段名'),
            ('`Min` / `Max` 类型冲突：§5 参数表为 `float32`，附录 A 为 `float64`', '实现以附录 A `float64` 为准预留；同步修正 §5 参数表或附录 A，二者统一后再编码'),
            ('§5 参数表 `Min`/`Max` 默认值与范围描述（`Min` 间隔 5、超时 1；`Max` 间隔 600、超时 60）为业务取值，组件默认值 0 表示不限制', '组件仅在 `Max>0` 时做范围判断；具体限制值由调用方传入，不在组件内硬编码'),
            ('`OnChanged` 自动清错误的开关未参数化（§5 实现要点 8：默认清除）', '按默认清除实现；是否增加开关不在规格内，不新增参数'),
        ],
        demo='`styles.css` `.input` / `.field` / `.field-label` / `.field-help` / `.field-err` / `.search-input`；`app.js` 设置表单、推送地址行、日志搜索框',
        complexity='高（Entry 封装 + 外框自绘四态 + 聚焦判定 + 校验接口）',
        file_note='`CyInput`、`CyInputOptions`、`cyInputDecor`（装饰容器 + Layout + Renderer 四态）、聚焦/错误状态、`CyField`/`CyValueField` 实现',
        extra_files=[('cy_input_decor.go', '可选拆分：`cyInputDecor` 绘制与布局（若单文件过长）')],
    ),

    dict(
        id='C26', name='CySelect', layer='form', file='cy_select.go',
        ep='`el-select` + `el-option`（`placeholder` / `disabled`）', priority='P0', interactive=True,
        pos='下拉选择：包装 Fyne `widget.Select`，把「值 / 显示文」分离的选项映射到原生下拉菜单；用于「请求方式」（GET / POST）与「鉴权方式」（无需鉴权 / Bearer Token / API Key）；实现 `CyField` 契约，可放入 C29 表单。',
        base='''method := ui.NewCySelect(ui.CySelectOptions{
    Key: "method", Label: "请求方式",
    Options: []ui.SelectOption{
        {Value: "GET", Label: "GET"},
        {Value: "POST", Label: "POST"},
    },
    Value:  "GET",
    OnChanged: func(v string) { ctrl.setMethod(v) },
})

auth := ui.NewCySelect(ui.CySelectOptions{
    Key: "auth", Label: "鉴权方式",
    Options: []ui.SelectOption{
        {Value: "none", Label: "无需鉴权"},
        {Value: "token", Label: "Bearer Token"},
        {Value: "key", Label: "API Key"},
    },
    Value:  "none",
    OnChanged: func(v string) { ctrl.setAuth(v) },
})''',
        base_note='`Options` 的 `Label` 作为 Fyne `Select.Options` 显示；选中回调时按显示文反查回 `Value` 传给 `OnChanged`。`Value` 未指定时默认第一项；DEMO 两个下拉始终有默认值，`Placeholder` 仅作未选时的占位预留。',
        typical=[
            ('请求方式（B05 / C29 表单）', '`Key:"method", Label:"请求方式"`；`Options`：`GET` / `POST`；默认 `GET`'),
            ('鉴权方式（B05 / C29 表单）', '`Key:"auth", Label:"鉴权方式"`；`Options`：`none` 无需鉴权 / `token` Bearer Token / `key` API Key；默认 `none`；切换后凭据字段是否必填由控制器判断'),
            ('表单接入', '实现 `CyField`：`FieldKey()` 返回 `Key`，`CanvasObject()` 返回自身，`Validate()` 恒 `nil`，`SetError(msg)` 在下方显示红色错误行，`ClearError()` 清除'),
            ('默认值回填', '控制器加载配置后通过重建实例（传入 `Value`）回填，不依赖内部 setter'),
        ],
        events=[
            ('`OnChanged`', '`func(value string)`', '原生下拉菜单选中不同项时同步调用，参数为对应 `Value`（非显示文）。'),
        ],
        methods_extra=[
            ('`FieldKey() string`', '实现 `CyField`：返回 `Options.Key`；签名待冻结【待确认】'),
            ('`CanvasObject() fyne.CanvasObject`', '实现 `CyField`：返回下拉控件自身；签名待冻结【待确认】'),
            ('`Validate() error`', '实现 `CyField`：恒返回 `nil`（下拉始终有合法选中值）；签名待冻结【待确认】'),
            ('`SetError(msg string)`', '实现 `CyField`：在控件下方显示红色错误行（边框变色经外层 `cySelectFrame` 重绘，P1 视觉增强）；签名待冻结【待确认】'),
            ('`ClearError()`', '实现 `CyField`：清除错误行；签名待冻结【待确认】'),
        ],
        custom=[
            ('选项', '`Options []SelectOption{Value, Label}`', '`Value` 为业务值，`Label` 为显示文（如 `none→无需鉴权`）；顺序即下拉菜单顺序'),
            ('默认选中', '`Value`', '为某 `Option.Value`；未指定时取第一项'),
            ('占位', '`Placeholder`', '未选时的占位文案（原生 `Select.Placeholder`）'),
            ('禁用', '`Disabled`', '经 `Select.Disable()/Enable()` 控制'),
            ('高度', '`MinHeight`：`40–52`，默认 46', '控件高由布局分配（通过固定高度布局或 `GridWrap`）'),
        ],
        notes=[
            '包装而非重写：下拉菜单为 Fyne 原生弹出层（触摸可点），组件不接管弹出菜单的绘制、最大高度与滚动。',
            '组件只做「显示文 ↔ 值」映射，不校验业务合法性（`Validate()` 恒 `nil`）；如「鉴权方式为 token 时凭据必填」由控制器联动，不写在本组件内。',
            '选项为显示文反查 `Value`：不同选项的 `Label` 不应重复，否则反查结果不确定；重复时取首个匹配并记调试日志。',
            '`Disabled` 的切换请重建实例或调用 `Refresh()` 前先确认冻结的 `SetDisabled` 签名（见 §10）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`widget`（包装 `widget.Select`）；C01 令牌',
        deny='业务包；C29（表单容器只依赖 `CyField` 接口）；自定义下拉弹层（不替代原生菜单）',
        api_note='附录 A 冻结构造函数 `NewCySelect(o CySelectOptions) *CySelect`，但 `CySelectOptions` 结构体字段仅在 §5 参数表（`Key/Label/Options/Value/Placeholder/Disabled/MinHeight/OnChanged`）。`CyField` 的 5 个方法由接口契约要求，签名未逐条列入附录 A。',
        state=[
            '内部状态：原生 `widget.Select` 的当前选中索引（由 `Value` 反查 `Label` 初始化）；无错误态以外的自定义状态。',
            '选中链路：原生菜单点击 → `Select.OnChanged(displayLabel)` → 反查 `Value` → 调用 `OnChanged(value)`；仅选中变化时触发一次。',
            '错误态：`SetError(msg)` 设置非空错误文案 → 控件下方显示红色错误行（外边距由外层 `cySelectFrame` 承担）；`ClearError()` 移除；`Validate()` 恒 `nil`。',
            '禁用：`Disabled=true` 调用 `Select.Disable()`，不响应点击；`MinHeight` 超出 40–52 取边界值，高度由父布局分配。',
        ],
        style=[
            '宽度撑满所在单元格；高度默认 46（40–52）；文字左对齐 15px；右侧下拉箭头由原生 `Select` 绘制；圆角 8。',
            '配色由 `CyTheme` 的 `InputBackground / InputBorder / Primary / Placeholder` 映射；错误行 12.5px `blocked`，位置与 C25 错误行一致。',
            '错误态边框变色依赖外层 `cySelectFrame` 重绘，属 P1 视觉增强，不影响验收。',
        ],
        a11y=[
            '`Label` 由组件绘制在控件上方（13px 粗）；原生 `Select` 的按钮文本为当前选中显示文，读屏可读。',
            '下拉为 Fyne 原生弹出菜单（系统级触摸可点）；组件不削减其点击热区，控件高默认 46 ≥44。',
            '选中语义由显示文直接表达（如「Bearer Token」），不依赖颜色；错误同时有文字错误行。',
        ],
        tests=[
            ('功能', 'Given `Options:[GET, POST], Value:"GET"` When 构造并布局', '控件显示「GET」；高度 46、圆角 8；`CanvasObject()` 返回自身'),
            ('功能', 'Given 鉴权 3 项 `Value:"token"` When 原生菜单选择「API Key」', '`OnChanged("key")` 调用一次（参数为 `Value` 而非显示文）'),
            ('状态', 'Given 未传 `Value` When 构造', '默认选中第一项并以其 `Value` 为当前值'),
            ('状态', 'Given `Disabled:true` When 点击控件', '不弹出菜单、不触发 `OnChanged`'),
            ('功能', 'Given 任意配置 When `SetError("请选择")` 与 `ClearError()`', '下方出现 / 移除红色错误行；`Validate()` 始终返回 nil，`FieldKey()` 返回 `Key`'),
            ('边界', 'Given `Options` 为空 When 构造', '不 panic；`Validate()` 返回 nil'),
            ('边界', 'Given `Label` 重复的两项 When 选择第二项', '反查取首个匹配值并记录调试日志，不 panic'),
            ('布局', 'Given `MinHeight:30` / `60` When 构造', '高度分别钳制为 40 / 52'),
        ],
        accept=[
            '「显示文 ↔ 值」映射正确，`OnChanged` 只回传 `Value`。',
            '控件高 46、圆角 8、文字 15px 左对齐、右侧原生箭头；配色经 `CyTheme` 映射。',
            '`CyField` 方法齐备（签名待确认）；错误行显示/清除正确；禁用后不可交互。',
            '未自绘下拉菜单，原生弹出触摸可点；不承担业务校验。',
        ],
        tbd=[
            ('附录 A 仅列 `NewCySelect(o CySelectOptions) *CySelect`，未展开 `CySelectOptions` 字段', '字段按 §5 参数表逐字：`Key/Label/Options/Value/Placeholder/Disabled/MinHeight/OnChanged`；开发前补录附录 A'),
            ('`CyField` 的 `FieldKey/CanvasObject/Validate/SetError/ClearError` 签名未逐条列入附录 A', '按附录 A `CyField` 接口定义实现并在文档中标注；开发前冻结到 `CySelect` 方法表'),
            ('`SetValue` / `SetDisabled` 未在 §5 具名', '变更默认由控制器重建实例；如需原地更新，先在附录 A 冻结'),
            ('`SelectOption` 类型未在附录 A 定义', '字段按 §5 参数表：`Value string`、`Label string`'),
        ],
        demo='`styles.css` `.select` / `.field`；`app.js` 设置页 `renderSettingsForm` 中 `method` / `auth` 两个 `<select>`',
        complexity='低（`widget.Select` 封装与值映射）',
        file_note='`CySelect`、`CySelectOptions`、`SelectOption`、值/显示文映射、`CyField` 实现、可选 `cySelectFrame`',
    ),

    dict(
        id='C27', name='CySwitch', layer='form', file='cy_switch.go',
        ep='`el-switch`（`v-model` / `active-text` / `inactive-text` / `active-color` / `inactive-color`）', priority='P0', interactive=True,
        pos='开关：Fyne 核心无 Switch，按 DEMO 自绘轨道 + 圆形滑块；用于任务数据获取接口表单的「自动同步」（标签文「启用后按间隔拉取」），整行（轨道 + 文字）可点，切换支持 180ms 滑块位移动画。',
        base='''autoSync := ui.NewCySwitch(ui.CySwitchOptions{
    Key: "autoSync",
    Checked: true,
    Label: "启用后按间隔拉取",
    TrackWidth: 46,
    TrackHeight: 26,
    Animate: true,
    OnChanged: func(checked bool) { ctrl.setAutoSync(checked) },
})

// 表单加载配置时回填
autoSync.SetChecked(settings.autoSync)''',
        base_note='整行（轨道 + 右侧说明文）为点击热区，最小高 46；轨道宽 46、高 26，滑块直径 = 高 − 6（默认 20）。`Animate:true` 时切换播放 180ms 位移（`fyne.NewAnimation`，主线程启动）；`Animate:false` 立即跳变。',
        typical=[
            ('任务数据获取接口表单（C29 字段行）', '`Key:"autoSync", Label:"启用后按间隔拉取"`；`Fields` 中 `Wide:false`，与「请求超时」同排；`OnChanged` 写 `settings.autoSync` 并由控制器决定是否重启定时拉取'),
            ('表单回填', '加载配置后调用 `SetChecked(settings.autoSync)` 回填，不触发 `OnChanged`'),
            ('保存读取', '保存时控制器读取 `Checked`（或 `Value() string` 的 `"true"/"false"`）写入配置'),
        ],
        events=[
            ('`OnChanged`', '`func(checked bool)`', '点击整行后状态翻转并同步调用，参数为新 `Checked`；禁用时不调用；`SetChecked` 不触发。'),
        ],
        methods_extra=[
            ('`SetChecked(checked bool)`', '设置开关值并重绘（规格 §5 使用说明：`switch.SetChecked(settings.autoSync)`）；不触发 `OnChanged`；签名待冻结【待确认】'),
            ('`FieldKey() string`', '实现 `CyField`：返回 `Key`；签名待冻结【待确认】'),
            ('`CanvasObject() fyne.CanvasObject`', '实现 `CyField`：返回自身；签名待冻结【待确认】'),
            ('`Validate() error`', '实现 `CyField`：恒返回 nil；签名待冻结【待确认】'),
            ('`SetError(msg string)`', '实现 `CyField`：无操作（布尔字段无错误态）；签名待冻结【待确认】'),
            ('`ClearError()`', '实现 `CyField`：无操作；签名待冻结【待确认】'),
            ('`Value() string` / `SetValue(v string)`', '`CyValueField` 建议扩展：`"true"`/`"false"` 读写；未在规格 §5 具名【待确认】'),
        ],
        custom=[
            ('开关值', '`Checked`', '当前状态：`false` 关 / `true` 开'),
            ('说明文', '`Label`', '轨道右侧 13px `text2` 说明文；为空时仅绘制轨道'),
            ('轨道尺寸', '`TrackWidth`：`40–60`，默认 46；`TrackHeight`：`22–32`，默认 26', '滑块直径 = `TrackHeight − 6`，滑块距轨道两端各 3px'),
            ('动画', '`Animate`', '`true`（默认）切换时 180ms 滑块位移；`false` 立即跳变'),
            ('禁用', '`Disabled`', '不响应点击、无回调'),
        ],
        notes=[
            '`Key` 默认值为 `"autoSync"`（规格 §5 参数表默认值即业务字段名）；其他场景使用时请显式传入自己的 `Key`。',
            '`OnChanged` 只在用户点击导致状态变化时触发；`SetChecked` 为静默回填，不回调，避免控制器回写循环。',
            '动画只在主线程启动（`fyne.NewAnimation(180*time.Millisecond, fn)`）；连续点击时以最新目标值重新启动，不叠加多个动画实例。',
            '禁用态不要仅靠降低不透明度：应同时忽略点击且不允许键盘/编程方式误触发；`Validate()` 恒为 `nil`，布尔值本身不存在非法态。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`theme`、`animation`、`image/color`、`time`；C01 令牌',
        deny='业务包；C29（表单容器只依赖 `CyField`）；配置持久化与定时器（由控制器处理）',
        api_note='附录 A 冻结构造函数 `NewCySwitch(o CySwitchOptions) *CySwitch`；节选未展开 `CySwitchOptions` 字段，字段按 §5 参数表（`Key/Checked/Label/TrackWidth/TrackHeight/Animate/Disabled/OnChanged`）。`SetChecked` 与 `CyField` 方法见 §5 文字，签名未列入附录 A。',
        state=[
            '内部状态：`Checked`（目标值）+ 动画期间的滑块位置（插值）；`Disabled` 独立。',
            '命中：整行（轨道 + 间距 10 + 说明文）为热区，最小高 46，实现 `fyne.Tappable`；`Disabled=true` 时 `Tapped` 直接返回。',
            '点击链路：`Checked = !Checked` → 若 `Animate` 则启动 180ms 动画（关闭：滑块自右移至 3px；开启：自左移至 `TrackWidth−TrackHeight`），否则直接设置终点位置 → 重绘 → 立即回调 `OnChanged(Checked)`（回调在状态切换后同步执行，动画只影响视觉）。',
            '`SetChecked(b)`：无动画直接落到目标位置并刷新；与当前 `Checked` 相同则不重绘、不回调。',
            '`TrackWidth` 钳制 40–60、`TrackHeight` 钳制 22–32；若 `TrackHeight > TrackWidth` 不合法时以 `TrackWidth` 为上限收敛，保证滑块直径为正。',
        ],
        style=[
            '轨道：圆角 = `TrackHeight/2`；关 `#cbd5e1`，开 `primary`（`#2563eb`）。',
            '滑块：`canvas.Circle`，直径 `TrackHeight−6`（默认 20），白色，关时距左 3px，开时距右 3px；阴影省略。',
            '整体最小高 46，轨道左置、说明文右侧间距 10，文字 13px `text2`；宽度随内容，不撑满父容器时左对齐。',
        ],
        a11y=[
            '状态不能只靠轨道颜色：开/关时滑块位置左右变化，同时 `Label` 说明文字描述开启后的行为（「启用后按间隔拉取」）。',
            '整行热区高 ≥46、宽 = 轨道 + 10 + 文字宽，满足 ≥44 触摸目标。',
            '读屏语义：可将状态与 `Label` 组合为「自动同步：开/关」；若需显式读屏标签，由调用方在 `Label` 中给出完整描述。',
        ],
        tests=[
            ('功能', 'Given `Checked:false, TrackWidth:46, TrackHeight:26` When 布局', '轨道 `#cbd5e1`、滑块直径 20 距左 3px；整体最小高 46'),
            ('功能', 'Given `Checked:true` When 布局', '轨道 `primary`、滑块居右（距右 3px）'),
            ('交互', 'Given `Checked:false, Animate:false` When 点击整行（含文字）', '`Checked` 变 true，立即切换视觉，`OnChanged(true)` 调用一次'),
            ('状态', 'Given `Checked:false, Animate:true` When 点击整行', '回调立即触发一次；滑块在约 180ms 内移动到右端；期间再次点击以新目标重新启动动画且不叠加'),
            ('状态', 'Given `Checked:true` When `SetChecked(false)`', '静默变为关闭态，不触发 `OnChanged`'),
            ('状态', 'Given `Disabled:true` When 点击整行', '状态不变、不触发 `OnChanged`'),
            ('边界', 'Given `TrackWidth:20, TrackHeight:50` When 构造', '钳制为 40 / 32（并保证滑块直径为正），不 panic'),
            ('功能', 'Given 作为 `CyField` 放入 C29 When 调用 `FieldKey()/Validate()`', '`FieldKey()` 返回 `Key`（默认 `"autoSync"`）；`Validate()` 返回 nil'),
        ],
        accept=[
            '开/关配色（`#cbd5e1` / `primary`）、滑块几何（直径 = 高−6、两端 3px）、整体最小高 46 与 §5 C27 一致。',
            '整行可点、`SetChecked` 静默、`Disabled` 不响应；`OnChanged` 仅在用户切换时触发一次。',
            '`Animate=true` 为 180ms 主线程动画，可关闭且不影响验收；连续点击不产生叠加动画。',
            '`CyField` 方法齐备（签名待确认）；不依赖业务包。',
        ],
        tbd=[
            ('附录 A 仅列 `NewCySwitch(o CySwitchOptions) *CySwitch`，未展开 `CySwitchOptions` 字段', '字段按 §5 参数表逐字：`Key/Checked/Label/TrackWidth/TrackHeight/Animate/Disabled/OnChanged`；开发前补录附录 A'),
            ('`SetChecked` 仅在 §5 使用说明出现，签名未冻结', '按 `SetChecked(checked bool)` 预留；开发前冻结到附录 A'),
            ('`CyField` 方法（`FieldKey/CanvasObject/Validate/SetError/ClearError`）与 `CyValueField` 扩展未列入附录 A', '按 `CyField` 接口实现；`SetValue/Value` 是否保留待确认，控制器可直接读取 `Checked`'),
        ],
        demo='`styles.css` `.switch` / `.switch-track` / `.switch-thumb`；`app.js` `renderSettingsForm` 中 `autoSync` 开关行',
        complexity='中（自绘轨道 + 滑块 + Tappable + 180ms 动画）',
        file_note='`CySwitch`、`CySwitchOptions`、`cySwitch` 自绘（轨道/滑块/Tappable）、动画控制、`CyField` 实现',
    ),

    dict(
        id='C28', name='CyDateTrigger', layer='form', file='cy_date_trigger.go',
        ep='`el-date-picker` 的输入触发框（只读显示 + 图标）', priority='P0', interactive=True,
        pos='日期触发器：只读的日期显示框 + 日历图标 + 下拉箭头，点击只发出 `OnTapped` 由控制器打开触摸日历弹层（C34）；自身不承担日期选择。用于统计信息卡头日期（md）、日志查询起止日期（sm）、操作日志起止日期（xs）。',
        base='''statTrigger := ui.NewCyDateTrigger(ui.CyDateTriggerOptions{
    Value: "2026-12-17", // YYYY-MM-DD 或空
    Placeholder: "统计日期",
    Size: "md",          // md / sm / xs
    OnTapped: func() { ctrl.openCalendar("statDate") },
})

// 选定日期后由控制器回写
statTrigger.SetValue("2026-12-18")''',
        base_note='`Value` 只接受 `YYYY-MM-DD` 或空串：空时显示 `Placeholder`（占位短标签，如「统计日期」「起始日期」「结束日期」）；有值时显示日期并使用激活态配色。组件不解析、不校验日期合法性，选择与清空都在 C34 完成。',
        typical=[
            ('统计信息卡头（B03 统计信息卡工具区）', '`Size:"md"`、`Placeholder:"统计日期"`、`Width:0`（按内容最小宽）；点击 `OnTapped` 打开 O10（`target="statDate"`），日历 `Clearable=false`'),
            ('日志查询起止日期（B06 查询区）', '`Size:"sm"`、`Placeholder:"起始日期"` / `"结束日期"`；宽度撑满所在列（`sm` 在查询列中宽度撑满列，由父布局分配）'),
            ('操作日志起止日期（B06 操作日志工具栏）', '`Size:"xs"`、`Placeholder:"起始日期"` / `"结束日期"`；高 34（紧凑 34），由父布局排入工具栏'),
            ('回写更新', 'C34 `OnSelect(date)` → 控制器写目标字段并调用对应 `trigger.SetValue(date)`；`OnClear` → `SetValue("")` 恢复占位态'),
        ],
        events=[
            ('`OnTapped`', '`func()`', '在触发器热区内点击（抬起）时同步调用；不直接修改 `Value`，由控制器打开 C34 并在选定后回写。'),
        ],
        methods_extra=[
            ('`SetValue(date string)`', '更新显示值并重绘（`YYYY-MM-DD` 或空串；不触发 `OnTapped`）；签名待冻结【待确认】'),
        ],
        custom=[
            ('尺寸档', '`Size`：`md / sm / xs`', '`md` 高 46（紧凑 44）、字号 14.5、内边距 11；`sm` 高 44（紧凑 42）、字号 14；`xs` 高 36（紧凑 34）、字号 12.5、内边距 9'),
            ('宽度', '`Width`：`0` 或 `>0`', '`0` = 按内容最小宽；`>0` 为固定宽（查询区由父布局撑满列时传列宽或使用父布局拉伸）'),
            ('占位短标签', '`Placeholder`', '`Value` 为空时显示（`text3`），如「统计日期」「起始日期」「结束日期」'),
            ('值', '`Value`', '`YYYY-MM-DD` 或空；有值时切换为激活态配色，并以等宽数字显示'),
        ],
        notes=[
            '组件只读：不响应键盘输入、不弹出日历；日期选择、清空与范围规则全部在 C34 与控制器中实现。',
            '`Value` 不是合法 `YYYY-MM-DD` 时按原样显示或回退占位；组件不做日期校验，控制器应保证写入合法值。',
            '统计日期没有「清空」语义：不要在 `Placeholder` 里写「清空」，也不要在本组件上提供清空入口。',
            '`sm` 在查询列中需要撑满列宽：由父布局（C04 权重列或 `cySpanGridLayout`）分配宽度，而不是依赖内容最小宽。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标（`calendar`、`caretDown`/箭头）',
        deny='业务包；C34（日历弹层）与 C30（宿主）；日期解析/格式化（由控制器或 C34 处理）',
        api_note='附录 A 冻结构造函数 `NewCyDateTrigger(o CyDateTriggerOptions) *CyDateTrigger`，未展开 `CyDateTriggerOptions` 字段；字段按 §5 参数表（`Value/Placeholder/Size/Width/OnTapped`）。`SetValue` 见 §5 使用说明，签名待冻结。',
        state=[
            '内部状态：仅当前显示值（`Value`）；视觉两态：空值（白底、1px `borderStrong`、占位 `text3`、日历图标 `primary`）与有值/激活（`primarySoft` 底、边 `#a9c3f5`、内描边 `#c3d7fd`、`text` 14.5 粗等宽数字）。',
            '命中：整个触发器（宽 × 高）为热区，实现 `fyne.Tappable`；点击（含按下瞬时态）→ 调用 `OnTapped()`；组件不改变自身状态。',
            '`SetValue(date)`：写入并 `Refresh()`，不触发 `OnTapped`；由控制器在 C34 选定/清空后调用。',
            '`Size` 非 `md/sm/xs` 回退 `md`；`Width<0` 按 0 处理。',
        ],
        style=[
            '空值：白底、1px `borderStrong`、占位 `text3`、日历图标 `primary`；有值：底 `primarySoft`、边 `#a9c3f5`、内描边 `#c3d7fd`、文字 14.5px 粗等宽数字（`xs` 12.5px）。',
            '水平内边距 11（`xs` 9）；日历图标 18（`xs` 15）；下拉箭头 16（`xs` 14）；图标 / 文本 / 箭头间距 8（`xs` 6）；值区域最小宽 88（`xs` 72）左对齐。',
            '圆角按尺寸收紧（≤ md 约 9–10，与输入框体系一致）；按下瞬时底色加深一档；单行不换行。',
        ],
        a11y=[
            '读屏语义 = `Placeholder`（字段名）+ 当前 `Value`（或「未选择」）；触发后打开日历弹层的标题由 C34 提供。',
            '空值/有值两态由底色 + 边框 + 文字内容（占位 vs 日期）共同表达，不只靠颜色。',
            '高度：`md` 46 / `sm` 44 / `xs` 36（紧凑 34）；`xs` 用于操作日志工具栏的既定紧凑场景，其余场景不得低于 44。',
        ],
        tests=[
            ('功能', 'Given `Value:""`、`Placeholder:"统计日期", Size:"md"` When 布局', '显示「统计日期」（`text3`）；白底、1px `borderStrong`、`primary` 日历图标；高 46'),
            ('功能', 'Given `Value:"2026-12-17"` When 布局', '显示等宽数字日期；`primarySoft` 底、`#a9c3f5` 边、字 14.5px 粗；值区最小宽 88'),
            ('交互', 'Given 任意状态 When 点击触发器', '`OnTapped` 调用一次；组件自身 `Value` 不变'),
            ('状态', 'Given `Value:""` When `SetValue("2026-12-18")`', '占位消失、切为激活态并显示「2026-12-18」；不触发 `OnTapped`'),
            ('状态', 'Given 有值 When `SetValue("")`', '恢复占位态（`text3`），不触发 `OnTapped`'),
            ('布局', 'Given `Size:"xs"` When 布局', '高 36（紧凑 34）、字号 12.5、内边距 9、图标 15、间距 6、值区最小宽 72'),
            ('边界', 'Given `Size:"lg"`、`Width:-10` When 构造', '`Size` 回退 `md`；`Width` 按 0（内容最小宽）处理，不 panic'),
        ],
        accept=[
            '空值 / 有值 / 按下三态的配色、字号、图标尺寸、间距与 §5 C28 一致；`md/sm/xs` 三档高度正确。',
            '只读触发：仅调用 `OnTapped`，不自行改值、不弹出任何内容；`SetValue` 可回写。',
            '统计日期（md）、查询起止（sm）、操作日志起止（xs）三处按典型参数可复现。',
            '不解析日期、不依赖业务包；`SetValue` 已标注待确认。',
        ],
        tbd=[
            ('附录 A 仅列 `NewCyDateTrigger(o CyDateTriggerOptions) *CyDateTrigger`，未展开 `CyDateTriggerOptions` 字段', '字段按 §5 参数表逐字：`Value/Placeholder/Size/Width/OnTapped`；开发前补录附录 A'),
            ('`SetValue` 仅在 §5 使用说明出现，签名未冻结', '按 `SetValue(date string)` 预留；开发前冻结到附录 A'),
            ('箭头图标名未在 §5 指明（仅描述「箭头 16（xs 14）」）', '实现从 C02 已列图标中选用下箭头样式并记录常量名；若 C02 无对应图标，须先补图标清单'),
        ],
        demo='`styles.css` `.date-trigger` / `.date-trigger.active` / `.date-trigger.sm` / `.date-trigger.xs`；`app.js` `renderStats` 卡头日期、`renderLogs` 起止日期、`renderOpLogs` 起止日期',
        complexity='低（圆角底 + 图标 + 文本 + Tappable）',
        file_note='`CyDateTrigger`、`CyDateTriggerOptions`、三档尺寸绘制、`Tappable`、`SetValue`',
    ),

    dict(
        id='C29', name='CyForm', layer='form', file='cy_form.go',
        ep='`el-form`（`model` / `rules` / `label-position="top"`）+ `el-form-item`（`prop` / `required` / `error`）', priority='P0', interactive=True,
        pos='表单容器：以 `CyField` 接口统一编排 `CyInput` / `CySelect` / `CySwitch` 等字段，按 `Columns` 等权跨列网格排布（`Wide=true` 跨全行），提供 `Validate()` 校验编排、`Submit()` 提交入口与底部动作栏；用于系统设置页「打印任务数据获取接口」表单。',
        base='''var form *ui.CyForm
saveBtn := ui.NewCyButton(ui.CyButtonOptions{
    Text: "保存设置", Icon: "save", Kind: "primary",
    OnTapped: func() { form.Submit() },
})
testBtn := ui.NewCyButton(ui.CyButtonOptions{
    Text: "测试连接", Icon: "link", Kind: "ghost",
    OnTapped: func() { ctrl.testConnection() },
})
clearBtn := ui.NewCyButton(ui.CyButtonOptions{
    Text: "清空地址", Kind: "dangerGhost",
    OnTapped: func() { ctrl.clearAddress() },
})

form = ui.NewCyForm(ui.CyFormOptions{
    Columns: 2, ColumnGap: 14, RowGap: 14,
    Fields: []ui.FormField{
        {Field: urlInput, Wide: true},   // 任务地址
        {Field: methodSelect},           // 请求方式
        {Field: authSelect},             // 鉴权方式
        {Field: tokenInput},             // 凭据（可选）
        {Field: intervalInput},          // 轮询间隔（秒）
        {Field: timeoutInput},           // 请求超时（秒）
        {Field: autoSyncSwitch},         // 自动同步
    },
    Actions:      []fyne.CanvasObject{testBtn, clearBtn, nil, saveBtn}, // nil = 弹性空白
    ActionsAlign: "between",
    Padding:      [4]float32{0, 4, 0, 0}, // 上/右/下/左
    OnSubmit:     func() { ctrl.saveSettings() },
})''',
        base_note='`Fields` 顺序即布局顺序；`Validate()` 逐字段 `ClearError()` → `Validate()`，首个失败字段 `SetError(msg)` 并记录、立即返回 `false`（后续字段不再校验，也不清除其既有错误）；全部通过返回 `true`。`Submit()` 仅在 `Validate()` 通过后调用 `OnSubmit`。「测试连接」「清空地址」直接绑定控制器，不经过表单校验。',
        typical=[
            ('打印任务数据获取接口表单（B05）', '7 个字段：任务地址（`Wide:true`）→ 请求方式 → 鉴权方式 → 凭据 → 轮询间隔 → 请求超时 → 自动同步；`Columns:2, ColumnGap:16`（DEMO `gap:14px 16px`）, `RowGap:14`'),
            ('动作栏', '`Actions:[测试连接(ghost), 清空地址(dangerGhost), nil, 保存设置(primary)]`，`ActionsAlign:"between"`：`nil` 生成弹性空白，把「保存设置」推到右端；`Padding:{0,4,0,0}` 复现 DEMO `4px 16px 0` 的内边距节奏'),
            ('校验与提交', '「保存设置」的 `OnTapped` 调用 `form.Submit()`：地址必填/格式错误时字段下方出现红色错误行，`OnSubmit` 不被调用；通过后控制器写配置、Toast 并重算可用性'),
            ('错误清理', '控制器在需要时调用 `SetFieldError("taskUrl", msg)` 针对单字段置错，或 `ClearErrors()` 清空全部字段错误后再判定'),
        ],
        events=[
            ('`OnSubmit`', '`func()`', '`Submit()` 且 `Validate()` 通过后同步调用一次；校验失败时不调用。'),
        ],
        methods_extra=[
            ('`AddField(f CyField, wide bool)`', '追加字段到网格末尾（`wide=true` 跨全行）；规格 §5 实现要点/附录 A 注释列出，签名待冻结【待确认】'),
            ('`Validate() bool`', '按字段顺序校验：清错误 → 逐字段 `Validate()`；首个失败字段 `SetError` 并返回 false，全部通过返回 true【待确认】'),
            ('`Submit()`', '`Validate()` 通过则调用 `OnSubmit`，否则不调用【待确认】'),
            ('`ClearErrors()`', '清空全部字段错误态【待确认】'),
            ('`SetFieldError(key, msg string)`', '按字段 `Key` 设置单字段错误（`msg` 空串清除）【待确认】'),
        ],
        custom=[
            ('字段集', '`Fields []FormField{Field CyField, Wide bool}`', '顺序即布局顺序；`Wide:true` 跨全行（任务地址）'),
            ('网格', '`Columns`：`1–3`，默认 2；`ColumnGap` / `RowGap`：`8–20`，默认 14', '等权列网格；行 / 列间距由调用方给定（DEMO 列 16、行 14 可分别传入）'),
            ('动作栏', '`Actions` / `ActionsAlign` / `Padding`', '`Actions` 放 C19 按钮与 `nil`（弹性空白）；`ActionsAlign`：`end`（默认）/ `start` / `between`；`Padding` 为 `[4]float32{上,右,下,左}`'),
            ('错误汇总', '`ShowErrorSummary`（默认 false）', '为 true 时在动作栏上方汇总错误；DEMO 仅单字段红框 + 错误行，默认关闭'),
            ('提交', '`OnSubmit`', '校验通过后的业务回调（由控制器执行保存）'),
        ],
        notes=[
            '表单不持有数据模型：字段值由各 `CyField` 自己持有，控制器通过 `CyValueField` 或字段具体方法读写；表单只做布局与校验编排。',
            '`Validate()` 遇到首个失败字段即停止，不会一次性高亮全部错误字段；如需逐字段全部提示，应在业务允许时调整顺序或先 `ClearErrors()` 再逐字段校验（规格 §5 状态变化口径：首个失败字段 `SetError` 并记录）。',
            '`Actions` 中的 `nil` 仅在 `ActionsAlign:"between"` 时语义明确（弹性空白）；`start/end` 下传 `nil` 不产生弹性占位，只是跳过。',
            '「保存设置」按钮不要在点击回调里直接调用控制器保存，必须经 `form.Submit()`，否则会绕过校验。',
            '表格下方的错误汇总 `ShowErrorSummary` 默认关闭，保持与 DEMO 一致；开启属可选增强，需评审确认。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、`CyField` / `CyValueField` 契约（附录 A）',
        deny='业务包；C25/C26/C27 具体类型（只依赖 `CyField` 接口）；具体保存/测试连接逻辑（由 `OnSubmit` 与按钮回调交给控制器）',
        api_note='附录 A 冻结构造函数 `NewCyForm(o CyFormOptions) *CyForm`；`CyField` 接口（`FieldKey/CanvasObject/Validate/SetError/ClearError`）与 `CyValueField` 扩展在附录 A 定义；`CyFormOptions` 字段仅在 §5 参数表（`Fields/Columns/ColumnGap/RowGap/Actions/ActionsAlign/Padding/ShowErrorSummary/OnSubmit`）。`AddField/Validate/Submit/ClearErrors/SetFieldError` 列于附录 A 注释行，未给出 `func` 签名。',
        state=[
            '无数据状态：仅维护字段引用列表 `[]FormField` 与错误选中项（`key, msg`）；值全部在字段对象中。',
            '布局：`cySpanGridLayout`（复用 C12 内部跨列网格逻辑）：`Columns` 等权列、列间距 `ColumnGap`、行间距 `RowGap`；字段从第 0 列顺序放置，`Wide=true` 占满整行并换行；每行高度取该行最高字段的 `MinSize().Height`。',
            '动作栏：位于字段网格下方；上边框 1px `border`、上外边距 16、内边距 14×16；`ActionsAlign:"between"` 时 `nil` 生成权重 1 的弹性空白（等价 `C04` 行布局权重），`start/end` 时其余空间留在尾部/首部。',
            '`Validate()`：遍历 `Fields` → `f.Field.ClearError()` → 若 `err := f.Field.Validate(); err != nil` → `f.Field.SetError(err.Error())`、记录 `key,msg`、返回 `false`；遍历结束返回 `true`。注意「先清全部再校验」还是「逐字段先清后验」以规格「逐字段 ClearError() → Validate()；首个失败字段 SetError 并记录」为准。',
            '`Submit()`：`if !Validate() { return }` → 调用 `OnSubmit()`（`nil` 安全）。`ClearErrors()`：遍历字段 `ClearError()` 并清记录。`SetFieldError(key,msg)`：按 `FieldKey()` 匹配设置错误；未匹配记调试日志。',
            '`AddField(f, wide)`：追加到字段列表并重建网格；`Columns` 超出 1–3 取边界值，间距钳制 8–20，`Padding` 各分量钳制 0–20。',
        ],
        style=[
            '字段网格间距：`ColumnGap` / `RowGap` 默认 14（DEMO 列间距 16 可显式传入）；字段标签 / 错误样式由字段组件自身负责（C25/C26/C27）。',
            '动作栏：上边框 1px `border`、上外边距 16、内边距 14×16；按钮间距由 `Actions` 排布给定（默认 8–10，与 C19 约定一致）；`ActionsAlign:"end"` 右对齐、「start」左对齐、「between」两端对齐。',
            '容器本身无底色与边框（透明、无圆角），底色由所在 C05 卡片提供；`Padding` 仅作用于字段区外沿。',
        ],
        a11y=[
            '字段标签 / 必填标记 / 帮助文 / 错误行由各 `CyField` 组件呈现；表单保证顺序阅读（字段按 `Fields` 顺序、动作栏在最后）。',
            '错误以字段自身红色描边 + 文字错误行双编码；`ShowErrorSummary=true` 时汇总区同样以文字列出错误。',
            '触摸目标：字段默认高 ≥44（C25 `MinHeight:46`、C26 46、C27 46），动作栏按钮 `md`（42）或 `lg`（54）按场景选择；动作栏 `Padding` 保证按钮间 ≥8 间距。',
        ],
        tests=[
            ('功能', 'Given 7 字段 `Columns:2, ColumnGap:16, RowGap:14` When 布局', '首行「任务地址」跨两列；其后字段两列等宽排列；列间距 16、行间距 14；动作栏在字段下方'),
            ('交互', 'Given 任务地址为空且 `Required:true` When `Validate()`', '返回 false；仅任务地址字段出现错误行「请填写任务地址」；其余字段不置错；`OnSubmit` 未调用'),
            ('交互', 'Given 所有字段合法 When `Submit()`', '`Validate()` 返回 true；`OnSubmit` 调用一次'),
            ('交互', 'Given 任务地址非法（`ValidateFn` 返回错误）When `Submit()`', '`OnSubmit` 不调用；地址字段错误行显示对应错误'),
            ('状态', 'Given 已有错误 When `ClearErrors()`', '全部字段错误行清除；再次 `Validate()` 重新逐字段校验'),
            ('功能', 'Given 字段键 `taskUrl` When `SetFieldError("taskUrl", "地址无效")`', '该字段显示错误行；其他字段不受影响；`SetFieldError("taskUrl", "")` 清除'),
            ('布局', 'Given `Actions:[a, b, nil, c], ActionsAlign:"between"` When 布局', 'a、b 靠左相邻，c 靠右，`nil` 处为弹性空白；动作栏上边框 1px、上外边距 16、内边距 14×16'),
            ('状态', 'Given 已构建表单 When `AddField(newField, true)`', '新字段追加到网格末尾并独占一行；既有字段引用与值不变'),
            ('边界', 'Given `Columns:0` / `Columns:9`、`RowGap:2` / `RowGap:40` When 构造', '`Columns` 取 1 / 3，`RowGap` 取 8 / 20，不 panic'),
        ],
        accept=[
            '字段按 `Fields` 顺序与 `Columns` 等权网格排布，`Wide=true` 跨全行；动作栏位置、上边框、内边距与 `ActionsAlign` 符合 §5 C29。',
            '`Validate()` / `Submit()` 编排语义正确：首个失败字段置错并阻断提交；全部通过才调用 `OnSubmit` 一次。',
            '`ClearErrors` / `SetFieldError` / `AddField` 可用（签名待确认）；系统设置表单 7 字段 + 动作栏可按基础用法复现。',
            '仅依赖 `CyField` 接口，不引用 C25/C26/C27 具体类型；不依赖业务包。',
        ],
        tbd=[
            ('`CyFormOptions` 结构体未在附录 A 展开', '字段按 §5 参数表逐字：`Fields/Columns/ColumnGap/RowGap/Actions/ActionsAlign/Padding/ShowErrorSummary/OnSubmit`；开发前补录附录 A'),
            ('`AddField/Validate/Submit/ClearErrors/SetFieldError` 仅在附录 A 注释行与 §5 出现，未给 `func` 签名', '按 §5 语义预留：`AddField(f CyField, wide bool)`、`Validate() bool`、`Submit()`、`ClearErrors()`、`SetFieldError(key, msg string)`；开发前冻结'),
            ('`Validate()` 的清理策略存在两种读法：状态变化写「逐字段 ClearError() → Validate()」，实现要点写「逐字段 ClearError() → Validate()；首个失败字段 SetError 并记录」', '按「每个字段先 ClearError 再 Validate，遇到首个失败即停」实现：失败字段之后的既有错误保留、失败字段之前的错误被清除；如评审期望「先清全部再校验」，需在规格 §5 C29 明确后再改'),
            ('`ColumnGap` 默认 14 与 DEMO 列间距 16 不一致（§5 表内同时注明「默认 14（列间距，DEMO 16）」）', '默认值按 14；设置页由调用方显式传 `ColumnGap:16` 复现 DEMO'),
            ('`FormField` 类型与 `Actions` 中 `nil` 的弹性语义未在附录 A 定义', '`FormField{Field CyField; Wide bool}`；`nil` 仅在 `ActionsAlign:"between"` 下生成权重 1 弹性空白（规格 §5 参数表 `ActionsAlign` 行）'),
        ],
        demo='`styles.css` `.form-grid` / `.form-actions` / `.field`；`app.js` `renderSettingsForm` 表单区与动作栏',
        complexity='中（跨列网格布局 + 校验编排 + 动作栏对齐）',
        file_note='`CyForm`、`CyFormOptions`、`FormField`、`cySpanGridLayout`（跨列网格）、动作栏布局、`Validate/Submit/ClearErrors/SetFieldError/AddField`',
        extra_files=[('cy_span_grid.go', '若 `cySpanGridLayout` 同时供 C12 使用，可抽为共享布局文件')],
    ),
]
