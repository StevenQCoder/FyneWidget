package ui

import (
	"bytes"
	"image/color"
	"log"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// B04 测试辅助（均为 b04 前缀，避免与同包其它测试文件冲突）。

func b04TestBox(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b04TestCard(icon, title, subtitle string, bodyW, bodyH float32) *CyCard {
	return NewCyCard(CyCardOptions{
		Icon:       icon,
		Title:      title,
		Subtitle:   subtitle,
		Body:       b04TestBox(bodyW, bodyH),
		Scrollable: false,
	})
}

func b04TestBannerCard(bodyH float32) *CyCard {
	// 横幅卡隐藏卡头：Title/Subtitle/Icon/HeaderTools 全空（C05 约定）。
	return NewCyCard(CyCardOptions{
		Body:       b04TestBox(700, bodyH),
		Scrollable: false,
	})
}

func b04TestLayout(view *B04DeviceView, w, h float32) {
	_ = test.WidgetRenderer(view)
	view.Resize(fyne.NewSize(w, h))
}

func b04TestClose(t *testing.T, name string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.5 {
		t.Errorf("%s = %.2f, want %.2f (±0.5)", name, got, want)
	}
}

func b04TestCaptureLog() (*bytes.Buffer, func()) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	return &buf, func() { log.SetOutput(prev) }
}

type b04TestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t b04TestTheme) Breakpoint() Breakpoint { return t.bp }

func b04TestUseTheme(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, b04TestTheme{Theme: test.Theme(), bp: bp})
}

func b04TestAllCards() (banner, summary, identity, cups, sysinfo *CyCard) {
	banner = b04TestBannerCard(80)
	summary = b04TestCard("device", "设备状态摘要", "设备模块信息 · 单屏总览", 300, 90)
	identity = b04TestCard("shield", "设备身份信息", "唯一标识与驱动信息", 300, 80)
	cups = b04TestCard("tasks", "CUPS 打印队列", "系统打印服务作业列表", 300, 70)
	sysinfo = b04TestCard("activity", "当前系统信息", "12:00:00 采集 · 每 5 秒自动刷新", 500, 420)
	return
}

type b04CardSnapshot struct {
	card     *CyCard
	pos      fyne.Position
	size     fyne.Size
	rend     *cyCardRenderer
	body     fyne.CanvasObject
	title    string
	subtitle string
}

func b04TestSnapshot(c *CyCard) b04CardSnapshot {
	return b04CardSnapshot{
		card:     c,
		pos:      c.Position(),
		size:     c.Size(),
		rend:     test.WidgetRenderer(c).(*cyCardRenderer),
		body:     c.body,
		title:    c.title,
		subtitle: c.subtitle,
	}
}

func b04TestAssertSameSnapshot(t *testing.T, name string, want, got b04CardSnapshot) {
	t.Helper()
	if got.card != want.card {
		t.Errorf("%s card pointer changed", name)
	}
	if got.pos != want.pos {
		t.Errorf("%s position = %v, want %v", name, got.pos, want.pos)
	}
	if got.size != want.size {
		t.Errorf("%s size = %v, want %v", name, got.size, want.size)
	}
	if got.rend != want.rend {
		t.Errorf("%s renderer pointer changed", name)
	}
	if got.body != want.body {
		t.Errorf("%s body changed", name)
	}
	if got.title != want.title || got.subtitle != want.subtitle {
		t.Errorf("%s title/subtitle = %q/%q, want %q/%q", name, got.title, got.subtitle, want.title, want.subtitle)
	}
}

// b04TestHasScroll 递归检查视图子树中是否出现 container.Scroll（B04 不应在卡片外/内引入滚动）。
func b04TestHasScroll(obj fyne.CanvasObject, depth int) bool {
	if obj == nil || depth > 24 {
		return false
	}
	if _, ok := obj.(*container.Scroll); ok {
		return true
	}
	var children []fyne.CanvasObject
	switch o := obj.(type) {
	case fyne.Widget:
		if r := test.WidgetRenderer(o); r != nil {
			children = r.Objects()
		}
	case fyne.WidgetRenderer:
		children = o.Objects()
	}
	for _, c := range children {
		if c == nil || c == obj {
			continue
		}
		if b04TestHasScroll(c, depth+1) {
			return true
		}
	}
	return false
}

// TC-B04-01：Wide（1920×1080）两列 1:1.15；Row0 横幅卡跨两列；Row1 左列三卡顺序
// 摘要/身份/CUPS，右列为系统信息卡；行高均按内容。
func TestB04DeviceView_TC_B04_01_LayoutWide1920(t *testing.T) {
	test.NewTempApp(t)

	banner, summary, identity, cups, sysinfo := b04TestAllCards()
	view := NewB04DeviceView(B04DeviceOptions{
		BannerCard:   banner,
		SummaryCard:  summary,
		IdentityCard: identity,
		CupsCard:     cups,
		SysInfoCard:  sysinfo,
	})
	const w, h = float32(1892), float32(1200)
	b04TestLayout(view, w, h)

	if view.root == nil || view.leftCol == nil {
		t.Fatal("view internal grids must be initialized")
	}
	if view.bannerCard != banner || view.summaryCard != summary || view.identityCard != identity ||
		view.cupsCard != cups || view.sysInfoCard != sysinfo {
		t.Fatal("view must retain the 5 injected card pointers")
	}

	gap := float32(12)
	bannerMinH := banner.MinSize().Height
	summaryMinH := summary.MinSize().Height
	identityMinH := identity.MinSize().Height
	cupsMinH := cups.MinSize().Height
	sysMinH := sysinfo.MinSize().Height
	if bannerMinH != 80 {
		t.Errorf("hidden-header banner height = %v, want 80 (body only)", bannerMinH)
	}
	leftMinH := view.leftCol.MinSize().Height
	row1H := fyne.Max(leftMinH, sysMinH)
	if leftMinH <= 0 || sysMinH <= 0 || row1H <= 0 {
		t.Fatalf("invalid content heights: left=%v sys=%v", leftMinH, sysMinH)
	}

	// 根网格：Row0 横幅跨两列，Row1 左列/右列。
	if len(view.root.entries) != 3 {
		t.Fatalf("root entries = %d, want 3", len(view.root.entries))
	}
	bannerEntry := view.root.entries[0]
	if bannerEntry.row != 0 || bannerEntry.col != 0 || bannerEntry.colSpan != 2 || bannerEntry.rowSpan != 1 {
		t.Errorf("banner entry = row %d col %d rowSpan %d colSpan %d, want row0 col0 span 1x2",
			bannerEntry.row, bannerEntry.col, bannerEntry.rowSpan, bannerEntry.colSpan)
	}
	if view.root.entries[1].row != 1 || view.root.entries[1].col != 0 ||
		view.root.entries[2].row != 1 || view.root.entries[2].col != 1 {
		t.Errorf("row1 entries must be left col0 / right col1: %+v / %+v", view.root.entries[1], view.root.entries[2])
	}
	// 左列嵌套顺序：摘要 → 身份 → CUPS。
	if len(view.leftCol.entries) != 3 ||
		view.leftCol.entries[0].content != summary ||
		view.leftCol.entries[1].content != identity ||
		view.leftCol.entries[2].content != cups {
		t.Error("left column nested order must be summary -> identity -> cups")
	}
	if len(view.root.objects) != 3 || view.root.objects[0] != banner ||
		view.root.objects[1] != view.leftCol || view.root.objects[2] != sysinfo {
		t.Error("root reading order must be banner -> left column -> sysInfo")
	}
	if len(view.leftCol.objects) != 3 || view.leftCol.objects[0] != summary ||
		view.leftCol.objects[1] != identity || view.leftCol.objects[2] != cups {
		t.Error("left column reading order must be summary -> identity -> cups")
	}

	// 列宽比 1:1.15；横幅跨满两列。
	availW := w - gap
	wantLeftW := availW * 1 / 2.15
	wantRightW := availW * 1.15 / 2.15
	b04TestClose(t, "left col width", view.leftCol.Size().Width, wantLeftW)
	b04TestClose(t, "sys info width", sysinfo.Size().Width, wantRightW)
	b04TestClose(t, "banner width spans two cols", banner.Size().Width, w)
	if sysinfo.Position().X != view.leftCol.Position().X+view.leftCol.Size().Width+gap {
		t.Errorf("sysinfo x = %v, want left col right + gap", sysinfo.Position().X)
	}

	// Row0 横幅在首行、按内容高；Row1 从横幅下方 + gap 开始，按内容高。
	b04TestClose(t, "banner y", banner.Position().Y, 0)
	b04TestClose(t, "banner height", banner.Size().Height, bannerMinH)
	row1Y := bannerMinH + gap
	b04TestClose(t, "sysinfo y", sysinfo.Position().Y, row1Y)
	b04TestClose(t, "sysinfo height", sysinfo.Size().Height, sysMinH)
	b04TestClose(t, "left col y", view.leftCol.Position().Y, row1Y)
	b04TestClose(t, "left col height", view.leftCol.Size().Height, row1H)
	// 两行均 auto：即使视图高度 1200 大于内容高度也不拉伸（剩余区域留白，由整页滚动承接）。
	if banner.Size().Height != bannerMinH || sysinfo.Size().Height != sysMinH {
		t.Errorf("auto rows must not stretch: banner=%v/%v sysinfo=%v/%v",
			banner.Size().Height, bannerMinH, sysinfo.Size().Height, sysMinH)
	}

	// 左列三卡纵向顺序与高度（行高均按内容）。
	b04TestClose(t, "summary y", summary.Position().Y, 0)
	b04TestClose(t, "summary height", summary.Size().Height, summaryMinH)
	b04TestClose(t, "summary width", summary.Size().Width, wantLeftW)
	b04TestClose(t, "identity y", identity.Position().Y, summaryMinH+gap)
	b04TestClose(t, "identity height", identity.Size().Height, identityMinH)
	b04TestClose(t, "identity width", identity.Size().Width, wantLeftW)
	b04TestClose(t, "cups y", cups.Position().Y, summaryMinH+gap+identityMinH+gap)
	b04TestClose(t, "cups height", cups.Size().Height, cupsMinH)
	b04TestClose(t, "cups width", cups.Size().Width, wantLeftW)
}

// TC-B04-02：内容高度 ≥1400px、视口 768 高时，整页内容自然溢出（高度不被压缩到视口），
// 视图内不创建任何内部滚动容器；PageScroll=true 由 C03 外壳设置，页面滚动到底可见系统信息全部内容。
func TestB04DeviceView_TC_B04_02_PageContentOverflow(t *testing.T) {
	test.NewTempApp(t)

	banner := b04TestBannerCard(80)
	summary := b04TestCard("device", "设备状态摘要", "设备模块信息 · 单屏总览", 300, 300)
	identity := b04TestCard("shield", "设备身份信息", "唯一标识与驱动信息", 300, 300)
	cups := b04TestCard("tasks", "CUPS 打印队列", "系统打印服务作业列表", 300, 300)
	sysinfo := b04TestCard("activity", "当前系统信息", "12:00:00 采集 · 每 5 秒自动刷新", 500, 1400)
	view := NewB04DeviceView(B04DeviceOptions{
		BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
	})

	const w, h = float32(1892), float32(768)
	b04TestLayout(view, w, h)

	bannerMinH := banner.MinSize().Height
	sysMinH := sysinfo.MinSize().Height
	if sysMinH < 1400 {
		t.Fatalf("sysinfo min height = %v, want >= 1400 (fixture content)", sysMinH)
	}
	viewMinH := view.MinSize().Height
	if viewMinH < 1400 {
		t.Errorf("view MinSize height = %v, want >= 1400 (content-driven)", viewMinH)
	}

	// 内容溢出视口而非被压缩：系统信息位于横幅下方（+12 间距）并完整展开。
	if sysinfo.Position().Y != bannerMinH+12 {
		t.Errorf("sysinfo y = %v, want banner height %v + 12", sysinfo.Position().Y, bannerMinH)
	}
	if sysinfo.Size().Height != sysMinH {
		t.Errorf("sysinfo height = %v, want full content height %v", sysinfo.Size().Height, sysMinH)
	}
	sysBottom := sysinfo.Position().Y + sysinfo.Size().Height
	if sysBottom < 1400 {
		t.Errorf("sysinfo bottom = %v, want >= 1400 (page scroll can reach all sections)", sysBottom)
	}
	leftBottom := view.leftCol.Position().Y + view.leftCol.Size().Height
	if leftBottom <= h {
		t.Errorf("left column bottom = %v, want > viewport %v", leftBottom, h)
	}
	if cups.Position().Y+cups.Size().Height <= 0 {
		t.Error("cups card must be laid out")
	}

	// B04 不在卡片内部或页面内部创建 Scroll（整页滚动由 C03 外壳承担）。
	if b04TestHasScroll(view.root, 0) {
		t.Error("B04 must not introduce internal scroll containers; page scroll belongs to shell")
	}
}

// TC-B04-03：ActiveView=="device" 时控制器触发一次 5s 采样，只替换系统信息卡内容
// （时间文本更新、指标变化），其余 4 卡不重建/不重绘、位置尺寸不变。
func TestB04DeviceView_TC_B04_03_SysInfoRefreshKeepsShell(t *testing.T) {
	test.NewTempApp(t)

	banner, summary, identity, cups, sysinfo := b04TestAllCards()
	view := NewB04DeviceView(B04DeviceOptions{
		BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
	})
	b04TestLayout(view, 1892, 1200)

	others := []struct {
		name string
		card *CyCard
	}{
		{"banner", banner}, {"summary", summary}, {"identity", identity}, {"cups", cups},
	}
	beforeOthers := make([]b04CardSnapshot, len(others))
	for i, o := range others {
		beforeOthers[i] = b04TestSnapshot(o.card)
	}
	sysBefore := b04TestSnapshot(sysinfo)
	if !strings.HasPrefix(sysBefore.subtitle, "12:00:00 采集") {
		t.Fatalf("initial sysinfo subtitle = %q", sysBefore.subtitle)
	}

	// 模拟控制器 5s 采样：仅调用 SysInfoCard 的 C05 冻结方法写入新内容。
	newBody := b04TestBox(500, 420)
	sysinfo.SetSubtitle("12:00:05 采集 · 每 5 秒自动刷新")
	sysinfo.SetBody(newBody)
	view.Refresh()

	// 系统信息卡片外壳保留（同一卡片/渲染器），内容已替换。
	if view.sysInfoCard != sysinfo {
		t.Fatal("SysInfoCard pointer must be retained across refresh")
	}
	if sysinfo.body != newBody || sysinfo.body == sysBefore.body {
		t.Errorf("sysinfo body not replaced: got %p want %p", sysinfo.body, newBody)
	}
	sysRend := test.WidgetRenderer(sysinfo).(*cyCardRenderer)
	if sysRend != sysBefore.rend {
		t.Error("sysinfo card renderer must be retained (shell not rebuilt)")
	}
	if sysinfo.subtitle != "12:00:05 采集 · 每 5 秒自动刷新" {
		t.Errorf("sysinfo subtitle = %q, want updated timestamp", sysinfo.subtitle)
	}
	if sysRend.subtitleText.Text != "12:00:05 采集 · 每 5 秒自动刷新" {
		t.Errorf("rendered sysinfo subtitle = %q, want updated timestamp", sysRend.subtitleText.Text)
	}
	if len(view.root.objects) != 3 || view.root.objects[2] != sysinfo {
		t.Error("root objects must keep the same SysInfoCard shell")
	}

	// 其余 4 卡：指针/渲染器/主体/位置/尺寸均不变。
	for i, o := range others {
		b04TestAssertSameSnapshot(t, o.name, beforeOthers[i], b04TestSnapshot(o.card))
	}

	// 系统信息卡保留原尺寸（同最小高度主体替换），页面布局不跳动。
	if sysinfo.Size() != sysBefore.size {
		t.Errorf("sysinfo size changed on same-height refresh: %v -> %v", sysBefore.size, sysinfo.Size())
	}
	if sysinfo.Position() != sysBefore.pos {
		t.Errorf("sysinfo position changed: %v -> %v", sysBefore.pos, sysinfo.Position())
	}
}

// TC-B04-04：ActiveView!="device" 时 5s 采样不更新设备页（B04 自身无定时器/采样，不自行改写卡片）；
// 切回 device 时控制器立即写入一次，内容即时生效。
func TestB04DeviceView_TC_B04_04_InactiveViewNoUpdate(t *testing.T) {
	test.NewTempApp(t)

	banner, summary, identity, cups, sysinfo := b04TestAllCards()
	view := NewB04DeviceView(B04DeviceOptions{
		BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
	})
	b04TestLayout(view, 1892, 1200)

	originalSubtitle := sysinfo.subtitle
	originalBody := sysinfo.body
	originalSizes := []fyne.Size{banner.Size(), summary.Size(), identity.Size(), cups.Size(), sysinfo.Size()}

	// 视图自身刷新/重排不会自动采样（没有内部 ticker / 不修改卡片业务内容）。
	view.Refresh()
	b04TestLayout(view, 1892, 1200)
	if sysinfo.subtitle != originalSubtitle || sysinfo.body != originalBody {
		t.Fatalf("B04 must not mutate SysInfoCard without controller write: subtitle=%q", sysinfo.subtitle)
	}
	for i, c := range []*CyCard{banner, summary, identity, cups, sysinfo} {
		if c.Size() != originalSizes[i] {
			t.Errorf("card %d size changed on view refresh without sampling: %v -> %v", i, originalSizes[i], c.Size())
		}
	}

	// 控制器门控模拟：ActiveView=="tasks" 时采样不落盘；切回 "device" 立即写入。
	activeView := "tasks"
	sample := func(ts string) {
		if activeView != "device" {
			return
		}
		sysinfo.SetSubtitle(ts + " 采集 · 每 5 秒自动刷新")
	}
	sample("12:00:05")
	if sysinfo.subtitle != originalSubtitle {
		t.Fatalf("inactive view sample should not update card, got %q", sysinfo.subtitle)
	}
	activeView = "device"
	sample("12:00:05")
	if sysinfo.subtitle != "12:00:05 采集 · 每 5 秒自动刷新" {
		t.Errorf("immediate sample on switching back: subtitle = %q", sysinfo.subtitle)
	}
	if view.sysInfoCard != sysinfo {
		t.Error("view must keep same SysInfoCard pointer")
	}
}

// TC-B04-05：横幅「模拟断开」点击由卡片内 C19 回调直接进入 simLink，B04 不拦截；
// 控制器写入新文案/状态后视图保留横幅卡并即时反映（离线标签 + 模拟恢复文案）。
func TestB04DeviceView_TC_B04_05_BannerSimLinkPassThrough(t *testing.T) {
	test.NewTempApp(t)

	taps := 0
	simBtn := NewCyButton(CyButtonOptions{
		Text: "模拟断开", Icon: "alert", Kind: "ghost", Size: "xs",
		OnTapped: func() { taps++ },
	})
	onlineTag := NewCyStatusTag("online")
	driverTag := NewCyStatusTag("")
	driverTag.SetLabel("CUPS 驱动")
	driverTag.SetTone("plain")

	banner := NewCyCard(CyCardOptions{
		// 隐藏卡头：Title/Subtitle/Icon/HeaderTools 全空。
		Body:       container.NewHBox(simBtn, onlineTag, driverTag),
		Scrollable: false,
	})
	summary, identity, cups, sysinfo := b04TestCard("device", "设备状态摘要", "设备模块信息 · 单屏总览", 300, 90),
		b04TestCard("shield", "设备身份信息", "唯一标识与驱动信息", 300, 80),
		b04TestCard("tasks", "CUPS 打印队列", "系统打印服务作业列表", 300, 70),
		b04TestCard("activity", "当前系统信息", "12:00:00 采集 · 每 5 秒自动刷新", 500, 120)
	view := NewB04DeviceView(B04DeviceOptions{
		BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
	})
	b04TestLayout(view, 1892, 1200)

	if taps != 0 {
		t.Fatalf("sim callback fired before tap: %d", taps)
	}
	if banner.Size().Width != 1892 {
		t.Errorf("banner width = %v, want full view width 1892", banner.Size().Width)
	}
	simBtn.Tapped(&fyne.PointEvent{})
	if taps != 1 {
		t.Fatalf("sim callback count = %d, want 1 (B04 must not intercept)", taps)
	}

	// 控制器写入离线态与恢复文案（模拟 simLink），视图保留外壳并反映新内容。
	onlineTag.SetStatus("offline")
	simBtn.SetText("模拟恢复")
	view.Refresh()
	if onlineTag.status != "offline" || onlineTag.effectiveLabel() != "离线" {
		t.Errorf("status tag after simulated disconnect = status %q label %q, want offline/离线",
			onlineTag.status, onlineTag.effectiveLabel())
	}
	if simBtn.text != "模拟恢复" {
		t.Errorf("sim button text = %q, want 模拟恢复", simBtn.text)
	}
	if view.bannerCard != banner || banner.body == nil {
		t.Error("banner card shell/body must be retained after state update")
	}
	if banner.title != "" || banner.subtitle != "" || banner.icon != "" || banner.headerTools != nil {
		t.Error("banner card header must stay hidden (all header fields empty)")
	}
	// 恢复后再次点击仍由子组件回调直接消费。
	simBtn.Tapped(&fyne.PointEvent{})
	if taps != 2 {
		t.Errorf("sim callback count after second tap = %d, want 2", taps)
	}
}

// TC-B04-06：系统信息卡「刷新」按钮点击由卡片内 C19 回调直接执行（立即采样 + Toast 由控制器负责），
// B04 不拦截且不残留定时器；视图保留同一卡片外壳。
func TestB04DeviceView_TC_B04_06_SysRefreshButtonPassThrough(t *testing.T) {
	test.NewTempApp(t)

	refreshCalls := 0
	refreshBtn := NewCyButton(CyButtonOptions{
		Text: "刷新", Icon: "refresh", Kind: "ghost", Size: "xs",
		OnTapped: func() { refreshCalls++ },
	})
	sysinfo := NewCyCard(CyCardOptions{
		Icon:        "activity",
		Title:       "当前系统信息",
		Subtitle:    "12:00:00 采集 · 每 5 秒自动刷新",
		HeaderTools: refreshBtn,
		Body:        b04TestBox(500, 300),
		Scrollable:  false,
	})
	banner, summary, identity, cups := b04TestBannerCard(80),
		b04TestCard("device", "设备状态摘要", "设备模块信息 · 单屏总览", 300, 90),
		b04TestCard("shield", "设备身份信息", "唯一标识与驱动信息", 300, 80),
		b04TestCard("tasks", "CUPS 打印队列", "系统打印服务作业列表", 300, 70)
	view := NewB04DeviceView(B04DeviceOptions{
		BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
	})
	b04TestLayout(view, 1892, 1200)

	rendBefore := test.WidgetRenderer(sysinfo).(*cyCardRenderer)
	if refreshCalls != 0 {
		t.Fatalf("refresh callback fired before tap: %d", refreshCalls)
	}
	refreshBtn.Tapped(&fyne.PointEvent{})
	if refreshCalls != 1 {
		t.Fatalf("refresh callback count = %d, want 1 (B04 must not intercept)", refreshCalls)
	}
	// 控制器在回调内刷新内容后视图仍复用同一外壳。
	sysinfo.SetSubtitle("12:00:05 采集 · 每 5 秒自动刷新")
	sysinfo.SetBody(b04TestBox(500, 300))
	view.Refresh()
	if test.WidgetRenderer(sysinfo).(*cyCardRenderer) != rendBefore {
		t.Error("sysinfo card shell renderer must be retained across manual refresh")
	}
	if view.sysInfoCard != sysinfo || sysinfo.headerTools != refreshBtn {
		t.Error("sysinfo card and refresh button must be retained")
	}
	refreshBtn.Tapped(&fyne.PointEvent{})
	if refreshCalls != 2 {
		t.Errorf("refresh callback count after second tap = %d, want 2", refreshCalls)
	}
}

// 边界：任一卡片为 nil 构造/布局不 panic，对应单元格留空，其余卡片照常布局，并记录 [B04] 日志。
func TestB04DeviceView_NilCards(t *testing.T) {
	type cardField struct {
		name string
		set  func(o *B04DeviceOptions)
	}
	allCards := func() B04DeviceOptions {
		banner, summary, identity, cups, sysinfo := b04TestAllCards()
		return B04DeviceOptions{
			BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
		}
	}
	fields := []cardField{
		{"BannerCard", func(o *B04DeviceOptions) { o.BannerCard = nil }},
		{"SummaryCard", func(o *B04DeviceOptions) { o.SummaryCard = nil }},
		{"IdentityCard", func(o *B04DeviceOptions) { o.IdentityCard = nil }},
		{"CupsCard", func(o *B04DeviceOptions) { o.CupsCard = nil }},
		{"SysInfoCard", func(o *B04DeviceOptions) { o.SysInfoCard = nil }},
	}
	for _, f := range fields {
		f := f
		t.Run(f.name+"_nil", func(t *testing.T) {
			test.NewTempApp(t)
			buf, restore := b04TestCaptureLog()
			defer restore()

			o := allCards()
			f.set(&o)
			view := NewB04DeviceView(o)
			b04TestLayout(view, 1892, 1200)

			logged := buf.String()
			if !strings.Contains(logged, "[B04]") || !strings.Contains(logged, f.name) {
				t.Errorf("expected [B04] nil log mentioning %s, got %q", f.name, logged)
			}
			for name, c := range map[string]*CyCard{
				"BannerCard": o.BannerCard, "SummaryCard": o.SummaryCard, "IdentityCard": o.IdentityCard,
				"CupsCard": o.CupsCard, "SysInfoCard": o.SysInfoCard,
			} {
				if c == nil {
					continue
				}
				if c.Size().Width <= 0 || c.Size().Height <= 0 {
					t.Errorf("remaining card %s size = %v, want non-zero", name, c.Size())
				}
			}
		})
	}

	t.Run("all_nil", func(t *testing.T) {
		test.NewTempApp(t)
		buf, restore := b04TestCaptureLog()
		defer restore()

		view := NewB04DeviceView(B04DeviceOptions{})
		b04TestLayout(view, 1892, 1200)
		if got := strings.Count(buf.String(), "[B04]"); got != 5 {
			t.Errorf("all-nil log entries = %d, want 5; log=%q", got, buf.String())
		}
	})
}

// 断点间距：Wide/Medium 12，Compact（主题紧凑或宽度 ≤1400）9；动态 Resize 时切换。
func TestB04DeviceView_BreakpointGap(t *testing.T) {
	cases := []struct {
		name    string
		width   float32
		bp      Breakpoint
		wantGap float32
	}{
		{"wide_1892", 1892, BPWide, 12},
		{"wide_1501", 1501, BPWide, 12},
		{"medium_1401", 1401, BPMedium, 12},
		{"compact_width_1400", 1400, BPWide, 9},
		{"compact_theme_at_wide", 1892, BPCompact, 9},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b04TestUseTheme(t, tc.bp)
			banner, summary, identity, cups, sysinfo := b04TestAllCards()
			view := NewB04DeviceView(B04DeviceOptions{
				BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
			})
			// 固定内容高度，不依赖视口高度。
			b04TestLayout(view, tc.width, 1200)

			if view.root.gap != tc.wantGap || view.leftCol.gap != tc.wantGap {
				t.Errorf("gap root=%v left=%v, want %v", view.root.gap, view.leftCol.gap, tc.wantGap)
			}
			bannerMinH := banner.MinSize().Height
			if sysinfo.Position().Y != bannerMinH+tc.wantGap {
				t.Errorf("row1 y = %v, want banner %v + gap %v", sysinfo.Position().Y, bannerMinH, tc.wantGap)
			}
			if summary.Position().Y != 0 {
				t.Errorf("summary y = %v, want 0", summary.Position().Y)
			}
			if identity.Position().Y != summary.MinSize().Height+tc.wantGap {
				t.Errorf("identity y = %v, want summary height + gap %v", identity.Position().Y, tc.wantGap)
			}
		})
	}

	t.Run("dynamic_resize_wide_to_compact", func(t *testing.T) {
		test.NewTempApp(t)
		banner, summary, identity, cups, sysinfo := b04TestAllCards()
		view := NewB04DeviceView(B04DeviceOptions{
			BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
		})
		b04TestLayout(view, 1892, 1200)
		if view.root.gap != 12 {
			t.Fatalf("wide gap = %v, want 12", view.root.gap)
		}
		b04TestLayout(view, 1346, 1200)
		if view.root.gap != 9 || view.leftCol.gap != 9 {
			t.Errorf("compact resize gap root=%v left=%v, want 9", view.root.gap, view.leftCol.gap)
		}
		bannerMinH := banner.MinSize().Height
		if sysinfo.Position().Y != bannerMinH+9 {
			t.Errorf("row1 y after compact resize = %v, want %v", sysinfo.Position().Y, bannerMinH+9)
		}
	})

	t.Run("min_size_reports_content_height", func(t *testing.T) {
		test.NewTempApp(t)
		banner, summary, identity, cups, sysinfo := b04TestAllCards()
		view := NewB04DeviceView(B04DeviceOptions{
			BannerCard: banner, SummaryCard: summary, IdentityCard: identity, CupsCard: cups, SysInfoCard: sysinfo,
		})
		// 首次布局以获得稳定断点，再读 MinSize。
		b04TestLayout(view, 1892, 1200)
		bannerMinH := banner.MinSize().Height
		leftMinH := view.leftCol.MinSize().Height
		sysMinH := sysinfo.MinSize().Height
		wantH := bannerMinH + 12 + fyne.Max(leftMinH, sysMinH)
		got := view.MinSize().Height
		if math.Abs(float64(got-wantH)) > 0.5 {
			t.Errorf("view MinSize height = %v, want %v (content-driven auto rows)", got, wantH)
		}
	})
}
