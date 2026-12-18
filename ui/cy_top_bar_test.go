package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func cyTopBarTestRenderer(t *testing.T, b *CyTopBar) *cyTopBarRenderer {
	t.Helper()
	wr := test.WidgetRenderer(b)
	r, ok := wr.(*cyTopBarRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyTopBarRenderer", wr)
	}
	return r
}

func cyTopBarTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyTopBarTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyTopBarTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

// TC-C07-01：依次点击 7 个图标按钮与状态胶囊，OnAction 依次收到 8 个固定 key 各一次。
func TestCyTopBar_TC_C07_01(t *testing.T) {
	test.NewTempApp(t)
	var got []string
	bar := NewCyTopBar(CyTopBarOptions{
		OnAction: func(action string) { got = append(got, action) },
	})
	_ = cyTopBarTestRenderer(t, bar)
	test.Tap(bar.buttons[cyTopBarIdxToggle])
	test.Tap(bar.buttons[cyTopBarIdxRefresh])
	test.Tap(bar.buttons[cyTopBarIdxTasks])
	test.Tap(bar.buttons[cyTopBarIdxDevice])
	test.Tap(bar.buttons[cyTopBarIdxLogs])
	test.Tap(bar.buttons[cyTopBarIdxSettings])
	test.Tap(bar.buttons[cyTopBarIdxHelp])
	test.Tap(bar.pill)

	want := []string{
		"toggle-auto", "resync", "view:tasks", "view:device",
		"goto-logs", "view:settings", "help-open", "check-open",
	}
	if len(got) != len(want) {
		t.Fatalf("actions = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("action[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TC-C07-02：AutoRun 置 true + ActiveView device + NavBadge tasks=7 → 启停红底 pause、
// 设备按钮选中、任务角标 7，其余按钮不选中。
func TestCyTopBar_TC_C07_02(t *testing.T) {
	test.NewTempApp(t)
	bar := NewCyTopBar(CyTopBarOptions{AutoRun: false, ActiveView: "tasks", NavBadge: 4})
	r := cyTopBarTestRenderer(t, bar)
	r.Layout(fyne.NewSize(1920, 76))

	// 初始：启停绿色 play，任务页选中。
	if bar.buttons[cyTopBarIdxToggle].kind != "green" || bar.buttons[cyTopBarIdxToggle].icon != "play" {
		t.Fatalf("initial toggle = %s/%s, want green/play", bar.buttons[cyTopBarIdxToggle].kind, bar.buttons[cyTopBarIdxToggle].icon)
	}
	if !bar.buttons[cyTopBarIdxTasks].selected {
		t.Fatal("initial tasks button should be selected")
	}

	bar.SetState(CyTopBarState{
		AutoRun:     true,
		LastAutoAt:  "15:08:30",
		SourceText:  "已连接",
		SourceTone:  "ok",
		PrinterText: "EPSON LQ-630KII · 三联二等分",
		ActiveView:  "device",
		NavBadge:    map[string]int{"tasks": 7},
	})

	toggle := bar.buttons[cyTopBarIdxToggle]
	if toggle.kind != "red" || toggle.icon != "pause" {
		t.Errorf("toggle = %s/%s, want red/pause", toggle.kind, toggle.icon)
	}
	if !strings.Contains(toggle.a11yLabel, "暂停无人值守自动运行") {
		t.Errorf("toggle a11y = %q, want 暂停无人值守自动运行…", toggle.a11yLabel)
	}
	tr := test.WidgetRenderer(toggle).(*cyIconButtonRenderer)
	cyTopBarTestAssertColor(t, "toggle red bg", tr.bg.FillColor, cyIconButtonRedBg)
	cyTopBarTestAssertColor(t, "toggle red border", tr.border.StrokeColor, cyIconButtonRedBd)

	if !bar.buttons[cyTopBarIdxDevice].selected {
		t.Error("device button should be selected after ActiveView=device")
	}
	if dr := test.WidgetRenderer(bar.buttons[cyTopBarIdxDevice]).(*cyIconButtonRenderer); !dr.gradient.Visible() {
		t.Error("device button should render selected gradient")
	}
	for _, idx := range []int{cyTopBarIdxTasks, cyTopBarIdxLogs, cyTopBarIdxSettings} {
		if bar.buttons[idx].selected {
			t.Errorf("button %d should not be selected (ActiveView=device)", idx)
		}
	}
	if bar.buttons[cyTopBarIdxTasks].badge != 7 {
		t.Errorf("tasks badge = %d, want 7", bar.buttons[cyTopBarIdxTasks].badge)
	}
	if !strings.Contains(bar.buttons[cyTopBarIdxTasks].a11yLabel, "7 项待打印") {
		t.Errorf("tasks a11y = %q, want badge count", bar.buttons[cyTopBarIdxTasks].a11yLabel)
	}
	if bar.pill.running != true || bar.pill.lastAutoAt != "15:08:30" {
		t.Errorf("pill state = (%v,%q), want (true,15:08:30)", bar.pill.running, bar.pill.lastAutoAt)
	}
	pr := test.WidgetRenderer(bar.pill).(*cyAutoStatusPillRenderer)
	if pr.mainText.Text != cyAutoPillMainRunning || pr.subText.Text != "最近自动推进 15:08:30" {
		t.Errorf("pill texts = (%q,%q)", pr.mainText.Text, pr.subText.Text)
	}
	// 新按钮已进入顶栏 Objects()。
	found := false
	for _, o := range r.Objects() {
		if o == toggle {
			found = true
			break
		}
	}
	if !found {
		t.Error("rebuilt toggle button not found in renderer objects")
	}
	// 来源/打印机摘要同步到元信息文本。
	if r.sourceText.Text != "已连接" {
		t.Errorf("sourceText = %q, want 已连接", r.sourceText.Text)
	}
	if r.printerText.Text != "EPSON LQ-630KII · 三联二等分" {
		t.Errorf("printerText = %q", r.printerText.Text)
	}
	cyTopBarTestAssertColor(t, "source dot ok", r.sourceDot.FillColor, cyTopBarToneOk)
}

// TC-C07-03：ShowMeta=false 时摘要与品牌副标题不占宽；顶栏高 76；7 个按钮完整可见。
func TestCyTopBar_TC_C07_03(t *testing.T) {
	test.NewTempApp(t)
	bar := NewCyTopBar(CyTopBarOptions{ShowMeta: false})
	r := cyTopBarTestRenderer(t, bar)
	min := r.MinSize()
	if min.Height != 76 {
		t.Errorf("MinSize height = %v, want 76", min.Height)
	}
	r.Layout(fyne.NewSize(1366, 76))
	if r.brandSub.Visible() {
		t.Error("brandSub should be hidden when ShowMeta=false")
	}
	if r.sourceDot.Visible() || r.sourceText.Visible() || r.metaSep1.Visible() || r.printerText.Visible() ||
		r.metaSep2.Visible() || r.clockIcon.Visible() || r.clockText.Visible() {
		t.Error("meta objects should be hidden when ShowMeta=false")
	}
	for i, btn := range bar.buttons {
		if btn == nil {
			t.Fatalf("button %d is nil", i)
		}
		if !btn.Visible() {
			t.Errorf("button %d should be visible", i)
		}
		if btn.Size() != fyne.NewSize(44, 44) {
			t.Errorf("button %d size = %v, want 44x44", i, btn.Size())
		}
		p := btn.Position()
		if p.X < 0 || p.Y < 0 || p.X+44 > 1366 || p.Y+44 > 76 {
			t.Errorf("button %d out of topbar bounds: pos=%v", i, p)
		}
	}

	// ShowMeta=false 的 MinSize 宽不含摘要与品牌副标题（小于 Wide 配置）。
	wide := NewCyTopBar(CyTopBarOptions{
		ShowMeta:    true,
		BrandName:   "A",
		BrandSub:    "Ubuntu · 15.6\" 触摸终端 · Extra Long Subtitle For Width",
		PrinterText: "EPSON LQ-630KII · 三联二等分",
	})
	rw := cyTopBarTestRenderer(t, wide)
	if rw.MinSize().Width <= NewCyTopBar(CyTopBarOptions{
		ShowMeta:  false,
		BrandName: "A",
		BrandSub:  "Ubuntu · 15.6\" 触摸终端 · Extra Long Subtitle For Width",
	}).MinSize().Width {
		t.Error("ShowMeta=true MinSize width should exceed ShowMeta=false (meta + brandSub occupy width)")
	}
	if r.bg.Size().Height != 76 {
		t.Errorf("topbar renderer height = %v, want 76", r.bg.Size().Height)
	}
	if r.bottomLine.Size().Height != 1 {
		t.Errorf("bottom line height = %v, want 1", r.bottomLine.Size().Height)
	}
}

// TC-C07-04：紧凑档按钮 44×44、图标 19；相邻按钮间距不小于 6px；角标不被裁剪。
func TestCyTopBar_TC_C07_04(t *testing.T) {
	test.NewTempApp(t)
	bar := NewCyTopBar(CyTopBarOptions{ShowMeta: false, NavBadge: 12})
	r := cyTopBarTestRenderer(t, bar)
	r.Layout(fyne.NewSize(1366, 76))

	for i, btn := range bar.buttons {
		if btn.size != 44 {
			t.Errorf("compact button %d size = %v, want 44", i, btn.size)
		}
		if btn.iconSize != 19 {
			t.Errorf("compact button %d iconSize = %v, want 19", i, btn.iconSize)
		}
		if btn.Size() != fyne.NewSize(44, 44) {
			t.Errorf("compact button %d laid out size = %v, want 44x44", i, btn.Size())
		}
	}
	for i := 0; i+1 < len(bar.buttons); i++ {
		cur := bar.buttons[i]
		next := bar.buttons[i+1]
		gap := next.Position().X - (cur.Position().X + cur.Size().Width)
		if gap < 6-0.01 {
			t.Errorf("gap between button %d and %d = %v, want >= 6", i, i+1, gap)
		}
	}
	// 角标完整落在顶栏可见范围内（顶部/右侧溢出 5px 不被裁剪）。
	tasks := bar.buttons[cyTopBarIdxTasks]
	tr := test.WidgetRenderer(tasks).(*cyIconButtonRenderer)
	tr.Layout(fyne.NewSize(44, 44))
	if !tr.badgeVisible() {
		t.Fatal("tasks badge should be visible")
	}
	if tr.badgeText.Text != "12" {
		t.Errorf("tasks badge text = %q, want 12", tr.badgeText.Text)
	}
	globalLeft := tasks.Position().X + tr.badgeRing.Position().X
	globalTop := tasks.Position().Y + tr.badgeRing.Position().Y
	globalRight := globalLeft + tr.badgeRing.Size().Width
	globalBottom := globalTop + tr.badgeRing.Size().Height
	if globalLeft < 0 || globalTop < 0 || globalRight > 1366 || globalBottom > 76 {
		t.Errorf("badge clipped: bounds x=[%v,%v] y=[%v,%v]", globalLeft, globalRight, globalTop, globalBottom)
	}
	if tasks.Position().X+44+5 > globalRight+0.01 {
		t.Errorf("badge right = %v, want >= button right + 5 = %v", globalRight, tasks.Position().X+44+5)
	}
}

// TC-C07-05：未知 action 字符串不崩溃、不触发 OnAction、不产生二次事件。
func TestCyTopBar_TC_C07_05(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	calls := 0
	var last string
	bar := NewCyTopBar(CyTopBarOptions{OnAction: func(action string) {
		calls++
		last = action
	}})
	_ = cyTopBarTestRenderer(t, bar)

	bar.dispatchAction("unknown-action")
	bar.dispatchAction("")
	if calls != 0 {
		t.Fatalf("OnAction calls for unknown actions = %d, want 0", calls)
	}
	if !strings.Contains(buf.String(), "[C07]") || !strings.Contains(buf.String(), "unknown action") {
		t.Errorf("log = %q, want [C07] unknown action", buf.String())
	}

	// 未知动作后正常动作仍只触发一次。
	test.Tap(bar.buttons[cyTopBarIdxRefresh])
	if calls != 1 || last != "resync" {
		t.Errorf("after unknown: calls=%d last=%q, want 1/resync", calls, last)
	}

	// 控制器未实现分支（OnAction 为 nil）时点击不崩溃。
	silent := NewCyTopBar(CyTopBarOptions{})
	_ = cyTopBarTestRenderer(t, silent)
	test.Tap(silent.buttons[cyTopBarIdxHelp])
	test.Tap(silent.pill)
}

// 补充：默认参数、A11y 标签、Wide 尺寸、SetState 分段更新与 SetClockText 不重建整栏。
func TestCyTopBar_DefaultsAndPartialUpdates(t *testing.T) {
	test.NewTempApp(t)
	bar := NewCyTopBar(CyTopBarOptions{})
	if bar.brandName != "创盈云枢 · 云印控制台" || bar.brandSub != "Ubuntu · 15.6\" 触摸终端" {
		t.Errorf("brand defaults = %q / %q", bar.brandName, bar.brandSub)
	}
	if bar.sourceText != "未配置" || bar.sourceTone != "warn" {
		t.Errorf("meta defaults = %q / %q", bar.sourceText, bar.sourceTone)
	}
	if bar.clockText != "--:--:--" {
		t.Errorf("clock default = %q, want --:--:--", bar.clockText)
	}
	if bar.activeView != "tasks" {
		t.Errorf("activeView default = %q, want tasks", bar.activeView)
	}
	if bar.tasksBadge != 0 {
		t.Errorf("NavBadge default = %d, want 0", bar.tasksBadge)
	}
	// 默认（ShowMeta=false）为紧凑档：按钮 44、图标 19。
	for i, btn := range bar.buttons {
		if btn.a11yLabel == "" {
			t.Errorf("button %d A11yLabel is empty", i)
		}
		if btn.size != 44 || btn.iconSize != 19 {
			t.Errorf("button %d size/icon = %v/%v, want 44/19", i, btn.size, btn.iconSize)
		}
	}
	if bar.buttons[cyTopBarIdxTasks].badge != 0 {
		t.Errorf("tasks badge default = %d, want 0 (always shown incl. 0)", bar.buttons[cyTopBarIdxTasks].badge)
	}
	if !strings.Contains(bar.buttons[cyTopBarIdxTasks].a11yLabel, "当前页") {
		t.Errorf("tasks a11y = %q, want 当前页 context", bar.buttons[cyTopBarIdxTasks].a11yLabel)
	}
	if bar.buttons[cyTopBarIdxToggle].kind != "green" || bar.buttons[cyTopBarIdxToggle].icon != "play" {
		t.Errorf("default toggle = %s/%s, want green/play", bar.buttons[cyTopBarIdxToggle].kind, bar.buttons[cyTopBarIdxToggle].icon)
	}
	if bar.buttons[cyTopBarIdxHelp].kind != "help" || bar.buttons[cyTopBarIdxHelp].icon != "help" {
		t.Errorf("help button = %s/%s, want help/help", bar.buttons[cyTopBarIdxHelp].kind, bar.buttons[cyTopBarIdxHelp].icon)
	}
	if bar.buttons[cyTopBarIdxRefresh].kind != "blue" || bar.buttons[cyTopBarIdxRefresh].icon != "refresh" {
		t.Errorf("refresh button = %s/%s, want blue/refresh", bar.buttons[cyTopBarIdxRefresh].kind, bar.buttons[cyTopBarIdxRefresh].icon)
	}

	r := cyTopBarTestRenderer(t, bar)
	r.Layout(fyne.NewSize(1366, 76))
	if r.bg.Size().Height != 76 {
		t.Errorf("height = %v, want 76", r.bg.Size().Height)
	}
	cyTopBarTestAssertColor(t, "bar top color", r.bg.StartColor, cyTopBarTestNRGBA(TokenColor(Bar2)))
	cyTopBarTestAssertColor(t, "bar bottom color", r.bg.EndColor, cyTopBarTestNRGBA(TokenColor(Bar)))
	cyTopBarTestAssertColor(t, "bottom line", r.bottomLine.FillColor, cyTopBarTestNRGBA(TokenColor(BarLine)))

	// SetState 值未变化：stateRevision 不变。
	rev := bar.stateRevision
	bar.SetState(CyTopBarState{
		AutoRun: false, ActiveView: "tasks", SourceText: "未配置", SourceTone: "warn",
		NavBadge: map[string]int{"tasks": 0},
	})
	if bar.stateRevision != rev {
		t.Errorf("stateRevision after no-op SetState = %d, want %d", bar.stateRevision, rev)
	}

	// 仅元信息变化：不重建按钮实例，仅更新文本。
	toggleBefore := bar.buttons[cyTopBarIdxToggle]
	printerTextObj := r.printerText
	bar.SetState(CyTopBarState{
		AutoRun: false, ActiveView: "tasks", SourceText: "地址无效", SourceTone: "err",
		PrinterText: "EPSON LQ-630KII · 三联二等分", LastAutoAt: "",
		NavBadge: map[string]int{"tasks": 0},
	})
	if bar.stateRevision != rev+1 {
		t.Errorf("stateRevision = %d, want %d", bar.stateRevision, rev+1)
	}
	if bar.buttons[cyTopBarIdxToggle] != toggleBefore {
		t.Error("toggle button should not be rebuilt when only meta changes")
	}
	if r.sourceText.Text != "地址无效" {
		t.Errorf("sourceText = %q, want 地址无效", r.sourceText.Text)
	}
	cyTopBarTestAssertColor(t, "source dot err", r.sourceDot.FillColor, cyTopBarToneErr)
	if r.printerText.Text != "EPSON LQ-630KII · 三联二等分" || r.printerText != printerTextObj {
		t.Error("printer text should update in place")
	}

	// SetClockText 只更新时钟文本，不重建整栏（stateRevision 不变、对象指针不变）。
	clockObj := r.clockText
	stateRev := bar.stateRevision
	bar.SetClockText("15:08:00")
	if r.clockText != clockObj || r.clockText.Text != "15:08:00" {
		t.Errorf("clock text = %q (same obj=%v), want 15:08:00 in place", r.clockText.Text, r.clockText == clockObj)
	}
	if bar.stateRevision != stateRev {
		t.Errorf("stateRevision changed on SetClockText: %d -> %d", stateRev, bar.stateRevision)
	}
	if bar.clockRevision != 1 {
		t.Errorf("clockRevision = %d, want 1", bar.clockRevision)
	}
	// 相同时钟文本不重复刷新。
	bar.SetClockText("15:08:00")
	if bar.clockRevision != 1 {
		t.Errorf("clockRevision after duplicate = %d, want 1", bar.clockRevision)
	}

	// AutoRun 变化：重建启停按钮并更新胶囊；ActiveView 变化：重建导航按钮。
	bar.SetState(CyTopBarState{
		AutoRun: true, ActiveView: "logs", SourceText: "已连接", SourceTone: "ok",
		PrinterText: "", NavBadge: map[string]int{"tasks": 2},
	})
	if bar.buttons[cyTopBarIdxToggle] == toggleBefore {
		t.Error("toggle button should be rebuilt when AutoRun changes")
	}
	if bar.buttons[cyTopBarIdxToggle].kind != "red" || bar.buttons[cyTopBarIdxToggle].icon != "pause" {
		t.Errorf("toggle after AutoRun=true = %s/%s, want red/pause", bar.buttons[cyTopBarIdxToggle].kind, bar.buttons[cyTopBarIdxToggle].icon)
	}
	if !bar.buttons[cyTopBarIdxLogs].selected || bar.buttons[cyTopBarIdxTasks].selected {
		t.Error("logs should be selected and tasks unselected after ActiveView=logs")
	}
	if bar.buttons[cyTopBarIdxTasks].badge != 2 {
		t.Errorf("tasks badge = %d, want 2", bar.buttons[cyTopBarIdxTasks].badge)
	}
	if !bar.pill.running {
		t.Error("pill should switch to running state")
	}
}

// 补充：Wide 布局尺寸（48 / 刷新 46，图标 21）、元信息与操作区几何、非法枚举回退日志。
func TestCyTopBar_WideLayoutAndValidation(t *testing.T) {
	test.NewTempApp(t)
	bar := NewCyTopBar(CyTopBarOptions{
		ShowMeta:    true,
		SourceText:  "已连接",
		SourceTone:  "ok",
		PrinterText: "EPSON LQ-630KII · 三联二等分",
		ClockText:   "15:08:00",
		NavBadge:    3,
	})
	r := cyTopBarTestRenderer(t, bar)
	r.Layout(fyne.NewSize(1920, 76))

	for i, btn := range bar.buttons {
		wantSize := cyTopBarWideButton
		if i == cyTopBarIdxRefresh {
			wantSize = cyTopBarRefreshWide
		}
		if btn.size != wantSize {
			t.Errorf("wide button %d size = %v, want %v", i, btn.size, wantSize)
		}
		if btn.iconSize != 21 {
			t.Errorf("wide button %d iconSize = %v, want 21", i, btn.iconSize)
		}
		if btn.Size() != fyne.NewSize(wantSize, wantSize) {
			t.Errorf("wide button %d layout size = %v, want %v", i, btn.Size(), wantSize)
		}
	}
	if !r.brandSub.Visible() {
		t.Error("brandSub should be visible when ShowMeta=true")
	}
	if !r.sourceText.Visible() || !r.printerText.Visible() || !r.clockText.Visible() || !r.sourceDot.Visible() {
		t.Error("meta objects should be visible when ShowMeta=true")
	}
	if r.sourceText.Text != "已连接" || r.printerText.Text != "EPSON LQ-630KII · 三联二等分" || r.clockText.Text != "15:08:00" {
		t.Errorf("meta texts = %q / %q / %q", r.sourceText.Text, r.printerText.Text, r.clockText.Text)
	}
	if !r.clockText.TextStyle.Monospace {
		t.Error("clock text should use monospace")
	}
	cyTopBarTestAssertColor(t, "source dot", r.sourceDot.FillColor, cyTopBarToneOk)
	cyTopBarTestAssertColor(t, "clock color", r.clockText.Color, cyTopBarTestNRGBA(TokenColor(BarClock)))
	cyTopBarTestAssertColor(t, "meta color", r.sourceText.Color, cyTopBarTestNRGBA(TokenColor(BarText)))

	// 顶栏左右内边距 14：品牌 logo 起点 = 14，帮助按钮右边界 = 1920-14。
	if got := r.logoSlot.Position().X; got != 14 {
		t.Errorf("logo left padding = %v, want 14", got)
	}
	if got := r.logoSlot.Size(); got != fyne.NewSize(120, 42) {
		t.Errorf("logo slot size = %v, want 120x42", got)
	}
	help := bar.buttons[cyTopBarIdxHelp]
	if got := help.Position().X + help.Size().Width; got != 1920-14 {
		t.Errorf("actions right edge = %v, want %v", got, 1920-14)
	}
	// 胶囊与品牌区间距 10px。
	wantPillX := 14 + r.brandWidth() + 10
	if got := bar.pill.Position().X; got != wantPillX {
		t.Errorf("pill x = %v, want %v", got, wantPillX)
	}
	// 元信息位于操作区左侧且不重叠。
	if got := r.metaSep2.Position().X; got >= help.Position().X {
		t.Errorf("meta right %v should be left of actions %v", got, help.Position().X)
	}
	// 启停组外圈：padding 4、圆角 13、1px 描边。
	toggle := bar.buttons[cyTopBarIdxToggle]
	if r.ctrlFrame.Position().X+4 != toggle.Position().X {
		t.Errorf("ctrl frame padding: frame x=%v toggle x=%v", r.ctrlFrame.Position().X, toggle.Position().X)
	}
	if r.ctrlFrame.Size().Width != toggle.Size().Width+8 {
		t.Errorf("ctrl frame width = %v, want %v", r.ctrlFrame.Size().Width, toggle.Size().Width+8)
	}
	if r.ctrlFrame.CornerRadius != 13 || r.ctrlFrame.StrokeWidth != 1 {
		t.Errorf("ctrl frame radius=%v stroke=%v, want 13/1", r.ctrlFrame.CornerRadius, r.ctrlFrame.StrokeWidth)
	}

	// 非法枚举回退并记录 [C07] 调试日志。
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	bad := NewCyTopBar(CyTopBarOptions{
		ActiveView: "bogus", SourceTone: "purple", NavBadge: -5,
	})
	if bad.activeView != "tasks" {
		t.Errorf("invalid ActiveView fallback = %q, want tasks", bad.activeView)
	}
	if bad.sourceTone != "warn" {
		t.Errorf("invalid SourceTone fallback = %q, want warn", bad.sourceTone)
	}
	if bad.tasksBadge != 0 {
		t.Errorf("negative NavBadge clamp = %d, want 0", bad.tasksBadge)
	}
	bad.SetState(CyTopBarState{ActiveView: "nope", SourceTone: "nope", NavBadge: map[string]int{"tasks": -1}})
	if bad.activeView != "tasks" || bad.sourceTone != "warn" || bad.tasksBadge != 0 {
		t.Errorf("state fallback = %q/%q/%d", bad.activeView, bad.sourceTone, bad.tasksBadge)
	}
	if !strings.Contains(buf.String(), "[C07]") {
		t.Errorf("log = %q, want [C07] warnings", buf.String())
	}

	// 未提供 BrandLogo 时回退 printer 图标；提供了可用的 Resource 图像时直接使用。
	if r.logoObj == nil {
		t.Fatal("fallback logo object is nil")
	}
	if ic, ok := r.logoObj.(*CyIcon); !ok || ic.name != "printer" {
		t.Errorf("fallback logo = %T, want *CyIcon(printer)", r.logoObj)
	}
}

// 补充：窄窗响应式折叠 —— 空间不足（元信息区右缘越过状态胶囊右缘）时隐藏 meta 与品牌副标题，
// 对齐 DEMO ≤1500px 的 .kb-meta / .brand-sub 降级；宽窗保持可见且不与胶囊/操作区重叠。
func TestCyTopBar_ResponsiveMetaCollapse(t *testing.T) {
	test.NewTempApp(t)

	opts := CyTopBarOptions{
		ShowMeta:    true,
		SourceText:  "已连接",
		SourceTone:  "ok",
		PrinterText: "EPSON LQ-630KII · 三联二等分",
		ClockText:   "15:08:00",
	}

	narrow := NewCyTopBar(opts)
	r := cyTopBarTestRenderer(t, narrow)
	r.Layout(fyne.NewSize(1200, 76))

	if !r.metaCollapsed {
		t.Error("metaCollapsed at 1200px should be true")
	}
	if r.sourceText.Visible() || r.printerText.Visible() || r.clockText.Visible() || r.sourceDot.Visible() {
		t.Error("meta objects should be hidden when collapsed")
	}
	if r.brandSub.Visible() {
		t.Error("brandSub should be hidden when collapsed")
	}
	if !r.brandName.Visible() {
		t.Error("brandName should stay visible when collapsed")
	}
	if pr := narrow.pill.Position().X + narrow.pill.Size().Width; pr > r.ctrlFrame.Position().X {
		t.Errorf("pill right edge %v overlaps actions (ctrl frame x=%v)", pr, r.ctrlFrame.Position().X)
	}

	wide := NewCyTopBar(opts)
	rw := cyTopBarTestRenderer(t, wide)
	rw.Layout(fyne.NewSize(1920, 76))

	if rw.metaCollapsed {
		t.Error("metaCollapsed at 1920px should be false")
	}
	if !rw.sourceText.Visible() || !rw.brandSub.Visible() {
		t.Error("meta and brandSub should be visible at 1920px")
	}
	if got := rw.metaSep2.Position().X; got >= rw.ctrlFrame.Position().X {
		t.Errorf("meta right %v should be left of actions %v", got, rw.ctrlFrame.Position().X)
	}
	if pr := wide.pill.Position().X + wide.pill.Size().Width; pr > rw.sourceDot.Position().X {
		t.Errorf("pill right edge %v overlaps meta (source dot x=%v)", pr, rw.sourceDot.Position().X)
	}
}
