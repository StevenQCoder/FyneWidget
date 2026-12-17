package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// ---------------- B08 测试辅助 ----------------

type b08TestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t b08TestTheme) Breakpoint() Breakpoint { return t.bp }
func (t b08TestTheme) Compact() bool          { return t.bp == BPCompact }

func b08TestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, b08TestTheme{Theme: test.Theme(), bp: bp})
}

type b08TestScreenCase struct {
	name    string
	bp      Breakpoint
	screen  fyne.Size
	compact bool
}

func b08TestScreens() []b08TestScreenCase {
	return []b08TestScreenCase{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	}
}

var b08TestKeys = []string{
	"overview", "login", "tasks", "device", "settings", "logs", "toolbar", "common",
}

var b08TestTitles = []string{
	"应用程序总览", "登录与用户会话", "打印任务", "设备状态",
	"系统设置", "系统日志", "顶栏操作区", "状态标识与通用交互",
}

func b08TestPages() []HelpPage {
	pages := make([]HelpPage, len(b08TestKeys))
	for i, key := range b08TestKeys {
		pages[i] = HelpPage{
			Key:     key,
			Title:   b08TestTitles[i],
			Content: b08TestBox(420+float32(i)*10, 900+float32(i)*40),
		}
	}
	return pages
}

func b08TestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.NRGBA{R: 0xee, G: 0xf3, B: 0xff, A: 0xff})
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b08TestHost(t *testing.T, help *B08HelpDialog, screen fyne.Size) *CyOverlayHost {
	t.Helper()
	return b08TestHostWithOptions(t, help, screen, CyOverlayHostOptions{})
}

func b08TestHostWithOptions(t *testing.T, help *B08HelpDialog, screen fyne.Size, opt CyOverlayHostOptions) *CyOverlayHost {
	t.Helper()
	h := NewCyOverlayHost(opt)
	h.Show(OverlayLayer{ID: "help", Z: ZHelp, Mask: true, MaskClosable: true, Content: help})
	h.Resize(screen)
	// 确保各层渲染器已创建（布局后可直接读取子对象状态）。
	_ = test.WidgetRenderer(help)
	if help.dialog != nil {
		_ = test.WidgetRenderer(help.dialog)
	}
	return h
}

func b08TestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func b08TestToken(tok Token) color.NRGBA {
	return b08TestNRGBA(TokenColor(tok))
}

func b08TestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := b08TestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

func b08TestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func b08TestDialogRenderer(t *testing.T, help *B08HelpDialog) *cyDialogRenderer {
	t.Helper()
	if help.dialog == nil {
		t.Fatal("inner CyDialog is nil")
	}
	if help.dialog.rend == nil {
		_ = test.WidgetRenderer(help.dialog)
	}
	if help.dialog.rend == nil {
		t.Fatal("inner CyDialog renderer not created")
	}
	return help.dialog.rend
}

func b08TestNavItemRenderer(t *testing.T, item *cyB08NavItem) *cyB08NavItemRenderer {
	t.Helper()
	if item.rend == nil {
		_ = test.WidgetRenderer(item)
	}
	if item.rend == nil {
		t.Fatalf("nav item %d renderer not created", item.index)
	}
	return item.rend
}

func b08TestAssertActiveItem(t *testing.T, help *B08HelpDialog, want int) {
	t.Helper()
	for i, item := range help.navItems {
		if item.active != (i == want) {
			t.Errorf("navItem[%d].active = %v, want %v", i, item.active, i == want)
		}
	}
	if want < 0 || want >= len(help.navItems) {
		return
	}
	active := help.navItems[want]
	r := b08TestNavItemRenderer(t, active)
	b08TestAssertColor(t, "active item bg", r.bg.FillColor, b08TestToken(PrimarySoft))
	b08TestAssertColor(t, "active item text", r.label.Color, b08TestToken(Primary))
	b08TestApprox(t, "active item radius", r.bg.CornerRadius, cyB08NavItemRadius)
	if !strings.Contains(active.AccessibilityLabel(), "当前页") {
		t.Errorf("active AccessibilityLabel = %q, want marked current page", active.AccessibilityLabel())
	}
	for i, item := range help.navItems {
		if i == want {
			continue
		}
		ir := b08TestNavItemRenderer(t, item)
		b08TestAssertColor(t, fmt.Sprintf("inactive item[%d] bg", i), ir.bg.FillColor, color.NRGBA{R: 0, G: 0, B: 0, A: 0})
		b08TestAssertColor(t, fmt.Sprintf("inactive item[%d] text", i), ir.label.Color, b08TestToken(Text2))
		if strings.Contains(item.AccessibilityLabel(), "当前页") {
			t.Errorf("inactive item[%d] label = %q, must not be marked current", i, item.AccessibilityLabel())
		}
	}
}

func b08TestFindMask(t *testing.T, obj fyne.CanvasObject) *cyMask {
	t.Helper()
	box, ok := obj.(*fyne.Container)
	if !ok {
		t.Fatalf("layer view = %T, want *fyne.Container", obj)
	}
	for _, o := range box.Objects {
		if m, ok := o.(*cyMask); ok {
			return m
		}
	}
	return nil
}

// TC-B08-01：Pages 8 项、Page 0、1920×1080 打开帮助：
// 宽 1120、高 760；左目录 8 项 order overview→common 且第 1 项高亮；右正文 overview；
// 底部分页器含上一页（禁用）、下一页、关闭、页码「第 1 / 8 页」。
func TestB08HelpDialog_TC_B08_01(t *testing.T) {
	test.NewTempApp(t)
	b08TestUseBreakpoint(t, BPWide)

	pages := b08TestPages()
	help := NewB08HelpDialog(B08HelpOptions{Pages: pages, Page: 0, Compact: false})
	host := b08TestHost(t, help, fyne.NewSize(1920, 1080))

	if len(host.view.layers) != 1 || host.view.layers[0].layer.ID != "help" || host.view.layers[0].layer.Z != ZHelp {
		t.Fatalf("host layer = %+v, want help at ZHelp(300)", host.view.layers)
	}

	// 尺寸：宽 1120、高 760（1080×0.88 > 760）。
	b08TestApprox(t, "help width", help.Size().Width, 1120)
	b08TestApprox(t, "help height", help.Size().Height, 760)
	b08TestApprox(t, "dialog width", help.dialog.Size().Width, 1120)
	b08TestApprox(t, "dialog height", help.dialog.Size().Height, 760)
	if help.dialog.width != 1120 || help.dialog.height != 760 || help.dialog.maxHeightRatio != 0.88 {
		t.Errorf("C31 config = width %v height %v ratio %v, want 1120/760/0.88",
			help.dialog.width, help.dialog.height, help.dialog.maxHeightRatio)
	}
	if !help.dialog.showHeader || !help.dialog.showClose || !help.dialog.closeEnabled {
		t.Errorf("dialog flags = showHeader:%v showClose:%v closeEnabled:%v, want all true",
			help.dialog.showHeader, help.dialog.showClose, help.dialog.closeEnabled)
	}
	if !help.dialog.headerGradient || !help.dialog.maskClosable {
		t.Errorf("dialog flags = headerGradient:%v maskClosable:%v, want all true",
			help.dialog.headerGradient, help.dialog.maskClosable)
	}
	if help.dialog.bodyScroll {
		t.Error("dialog BodyScroll = true, want false (right pane owns scroll)")
	}

	dr := b08TestDialogRenderer(t, help)
	if dr.header == nil || dr.footer == nil {
		t.Fatalf("dialog header/footer missing: %+v", dr)
	}
	if dr.scroll != nil {
		t.Error("dialog rendered its own scroll; right pane must own scroll")
	}

	// 头部：标题 19px 粗，副标题随当前页标题。
	hr := dr.header.rend
	if hr == nil {
		t.Fatal("header renderer not created")
	}
	if hr.title.Text != cyB08DialogTitle {
		t.Errorf("header title = %q, want %q", hr.title.Text, cyB08DialogTitle)
	}
	b08TestApprox(t, "title font size", hr.title.TextSize, 19)
	if hr.subtitle == nil || hr.subtitle.Text != "创盈云枢 · 云印控制台 · 应用程序总览" {
		t.Errorf("header subtitle = %v, want current page subtitle", hr.subtitle)
	}
	if dr.header.closeBtn == nil {
		t.Error("header close X button missing")
	}

	// 左目录：8 项顺序、宽 210、项高 42、项间距 ≥8，第 1 项高亮。
	if len(help.navItems) != 8 {
		t.Fatalf("nav items = %d, want 8", len(help.navItems))
	}
	b08TestApprox(t, "nav width", help.body.nav.Size().Width, 210)
	nr := help.body.nav.rend
	if nr == nil {
		t.Fatal("nav renderer not created")
	}
	b08TestAssertColor(t, "nav bg", nr.bg.FillColor, b08TestToken(Surface2))
	b08TestAssertColor(t, "nav divider", nr.divider.FillColor, b08TestToken(Border))
	b08TestApprox(t, "divider width", nr.divider.Size().Width, 1)
	for i, item := range help.navItems {
		if item.title != b08TestTitles[i] || item.index != i {
			t.Errorf("navItem[%d] = %q/#%d, want %q/#%d", i, item.title, item.index, b08TestTitles[i], i)
		}
		b08TestApprox(t, fmt.Sprintf("item[%d] width", i), item.Size().Width, 210)
		b08TestApprox(t, fmt.Sprintf("item[%d] height", i), item.Size().Height, 42)
		if item.AccessibilityRole() != fyne.AccessibleRoleButton {
			t.Errorf("item[%d] role = %v, want button", i, item.AccessibilityRole())
		}
		if i > 0 {
			prevBottom := help.navItems[i-1].Position().Y + help.navItems[i-1].Size().Height
			b08TestApprox(t, fmt.Sprintf("item[%d] gap", i), item.Position().Y-prevBottom, 8)
		}
	}
	b08TestAssertActiveItem(t, help, 0)

	// 右正文：独立 Scroll（宽 1120-210），显示 overview 的 Content。
	b08TestApprox(t, "scroll x", help.body.scroll.Position().X, 210)
	b08TestApprox(t, "scroll width", help.body.scroll.Size().Width, 1120-210)
	if help.body.scroll.Direction != container.ScrollVerticalOnly {
		t.Errorf("scroll direction = %v, want ScrollVerticalOnly", help.body.scroll.Direction)
	}
	if help.body.scroll.Content != help.body.holder {
		t.Error("scroll content must be the body holder container")
	}
	if help.body.content != pages[0].Content {
		t.Errorf("body content = %p, want pages[0].Content %p", help.body.content, pages[0].Content)
	}
	if len(help.body.holder.Objects) != 1 || help.body.holder.Objects[0] != pages[0].Content {
		t.Errorf("holder objects = %v, want [pages[0].Content]", help.body.holder.Objects)
	}
	if help.body.scroll.Offset.X != 0 || help.body.scroll.Offset.Y != 0 {
		t.Errorf("initial scroll offset = %v, want (0,0)", help.body.scroll.Offset)
	}

	// 底部分页器：上一页 ghost（禁用）、下一页 primary、关闭 ghost、页码「第 1 / 8 页」。
	f := help.footer
	if f.prev.text != "上一页" || f.prev.kind != "ghost" || !f.prev.disabled {
		t.Errorf("prev = text:%q kind:%q disabled:%v, want 上一页/ghost/true", f.prev.text, f.prev.kind, f.prev.disabled)
	}
	if f.next.text != "下一页" || f.next.kind != "primary" || f.next.disabled {
		t.Errorf("next = text:%q kind:%q disabled:%v, want 下一页/primary/false", f.next.text, f.next.kind, f.next.disabled)
	}
	if f.close.text != "关闭" || f.close.kind != "ghost" || f.close.disabled {
		t.Errorf("close = text:%q kind:%q disabled:%v, want 关闭/ghost/false", f.close.text, f.close.kind, f.close.disabled)
	}
	if f.page.Text != "第 1 / 8 页" {
		t.Errorf("page label = %q, want 第 1 / 8 页", f.page.Text)
	}
	if !f.page.TextStyle.Monospace {
		t.Errorf("page label style = %+v, want monospace digits", f.page.TextStyle)
	}
	b08TestAssertColor(t, "page label color", f.page.Color, b08TestToken(Text3))
	for name, btn := range map[string]*CyButton{"prev": f.prev, "next": f.next, "close": f.close} {
		if btn.Size().Height < 44-0.01 {
			t.Errorf("%s height = %v, want >= 44 touch target", name, btn.Size().Height)
		}
		if btn.Size().Width < 44-0.01 {
			t.Errorf("%s width = %v, want >= 44 touch target", name, btn.Size().Width)
		}
		if btn.a11yLabel == "" {
			t.Errorf("%s a11y label empty", name)
		}
	}
	b08TestApprox(t, "footer button gap", f.next.Position().X-(f.prev.Position().X+f.prev.Size().Width), 8)
	if !(f.prev.Position().X < f.next.Position().X && f.next.Position().X < f.page.Position().X && f.page.Position().X < f.close.Position().X) {
		t.Errorf("footer order x = prev:%v next:%v page:%v close:%v, want prev<next<page<close",
			f.prev.Position().X, f.next.Position().X, f.page.Position().X, f.close.Position().X)
	}
	b08TestApprox(t, "close right aligned", f.close.Position().X+f.close.Size().Width, f.Size().Width)
	b08TestApprox(t, "footer bottom", dr.footer.Position().Y+dr.footer.Size().Height, 760)

	// 三段顺序：头部置顶 → 主体中间 → 底部分页器固定贴底。
	headerH := dr.header.Size().Height
	footerH := dr.footer.Size().Height
	b08TestApprox(t, "header y", dr.header.Position().Y, 0)
	b08TestApprox(t, "body y", dr.body.Position().Y, headerH)
	b08TestApprox(t, "body height", dr.body.Size().Height, 760-headerH-footerH)
	b08TestApprox(t, "footer y", dr.footer.Position().Y, 760-footerH)
}

// TC-B08-02：1366×768（Compact）打开帮助：
// 目录宽 190、弹层配置高 700 / MaxHeightRatio 0.90（宿主钳制取小）；右正文独立滚动；分页器固定可见。
func TestB08HelpDialog_TC_B08_02(t *testing.T) {
	test.NewTempApp(t)
	b08TestUseBreakpoint(t, BPCompact)

	pages := b08TestPages()
	help := NewB08HelpDialog(B08HelpOptions{Pages: pages, Page: 0, Compact: true})
	host := b08TestHost(t, help, fyne.NewSize(1366, 768))
	if len(host.view.layers) != 1 {
		t.Fatalf("host layers = %d, want 1", len(host.view.layers))
	}

	if help.dialog.width != 1120 || help.dialog.height != 700 || help.dialog.maxHeightRatio != 0.90 {
		t.Errorf("C31 compact config = width %v height %v ratio %v, want 1120/700/0.90",
			help.dialog.width, help.dialog.height, help.dialog.maxHeightRatio)
	}
	// 宿主默认 0.94 → 768×0.94=721.92 > 700，弹层保持 700。
	b08TestApprox(t, "help width", help.Size().Width, 1120)
	b08TestApprox(t, "help height", help.Size().Height, 700)
	b08TestApprox(t, "dialog width", help.dialog.Size().Width, 1120)
	b08TestApprox(t, "dialog height", help.dialog.Size().Height, 700)

	// 紧凑目录宽 190、项宽 190、项高 42，目录项总高可容纳。
	b08TestApprox(t, "nav width", help.body.nav.Size().Width, 190)
	b08TestApprox(t, "scroll x", help.body.scroll.Position().X, 190)
	b08TestApprox(t, "scroll width", help.body.scroll.Size().Width, 1120-190)
	if len(help.navItems) != 8 {
		t.Fatalf("nav items = %d, want 8", len(help.navItems))
	}
	for i, item := range help.navItems {
		b08TestApprox(t, fmt.Sprintf("item[%d] width", i), item.Size().Width, 190)
		b08TestApprox(t, fmt.Sprintf("item[%d] height", i), item.Size().Height, 42)
	}
	last := help.navItems[len(help.navItems)-1]
	if last.Position().Y+last.Size().Height > help.body.nav.Size().Height+0.01 {
		t.Errorf("nav items overflow: bottom=%v nav height=%v", last.Position().Y+last.Size().Height, help.body.nav.Size().Height)
	}

	// 右正文独立滚动：dialog 不包滚动，右栏为单列纵向 Scroll，内容高于视口。
	if help.dialog.bodyScroll {
		t.Error("dialog BodyScroll = true, want false")
	}
	dr := b08TestDialogRenderer(t, help)
	if dr.scroll != nil {
		t.Error("dialog must not wrap body in scroll; right pane scrolls independently")
	}
	if help.body.scroll.Direction != container.ScrollVerticalOnly {
		t.Errorf("scroll direction = %v, want ScrollVerticalOnly", help.body.scroll.Direction)
	}
	if help.body.scroll.Content != help.body.holder {
		t.Error("scroll content must be body holder")
	}
	if help.body.scroll.Size().Height <= 0 {
		t.Errorf("scroll height = %v, want > 0", help.body.scroll.Size().Height)
	}
	if pages[0].Content.MinSize().Height <= help.body.scroll.Size().Height {
		t.Errorf("content min height %v <= scroll viewport %v, test fixture should overflow",
			pages[0].Content.MinSize().Height, help.body.scroll.Size().Height)
	}

	// 分页器固定贴底且可见（不随正文滚动）。
	if dr.footer == nil || dr.header == nil {
		t.Fatalf("header/footer missing: %+v", dr)
	}
	b08TestApprox(t, "footer bottom", dr.footer.Position().Y+dr.footer.Size().Height, 700)
	if dr.footer.Position().Y < dr.body.Position().Y+dr.body.Size().Height-0.01 {
		t.Errorf("footer overlaps body: footer.y=%v body.bottom=%v", dr.footer.Position().Y, dr.body.Position().Y+dr.body.Size().Height)
	}
	b08TestApprox(t, "body height", dr.body.Size().Height, 700-dr.header.Size().Height-dr.footer.Size().Height)

	// 宿主 MaxHeightRatio 0.90：768×0.90=691.2 < 700，宿主钳制取更小值且不溢出。
	help2 := NewB08HelpDialog(B08HelpOptions{Pages: b08TestPages(), Page: 0, Compact: true})
	b08TestHostWithOptions(t, help2, fyne.NewSize(1366, 768), CyOverlayHostOptions{MaxHeightRatio: 0.90})
	wantClamped := float32(768) * 0.90
	b08TestApprox(t, "host-clamped height", help2.dialog.Size().Height, wantClamped)
	if help2.dialog.Size().Height > 700+0.01 {
		t.Errorf("clamped height = %v, want <= 700", help2.dialog.Size().Height)
	}
	dr2 := b08TestDialogRenderer(t, help2)
	b08TestApprox(t, "clamped footer bottom", dr2.footer.Position().Y+dr2.footer.Size().Height, wantClamped)
	if dr2.body.Size().Height <= 0 {
		t.Errorf("clamped body height = %v, want > 0", dr2.body.Size().Height)
	}
	if dr2.scroll != nil {
		t.Error("clamped dialog must not wrap body in scroll")
	}
}

// TC-B08-03：第 1 页点击禁用「上一页」无响应；点击「下一页」→ 第 2 页且上一页启用。
func TestB08HelpDialog_TC_B08_03(t *testing.T) {
	for _, sc := range b08TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b08TestUseBreakpoint(t, sc.bp)
			pages := b08TestPages()
			var changes []int
			help := NewB08HelpDialog(B08HelpOptions{
				Pages: pages, Page: 0, Compact: sc.compact,
				OnPageChange: func(p int) { changes = append(changes, p) },
			})
			b08TestHost(t, help, sc.screen)

			// 第 1 页「上一页」禁用：点击无响应。
			test.Tap(help.footer.prev)
			if help.page != 0 {
				t.Errorf("page after disabled prev = %d, want 0", help.page)
			}
			if len(changes) != 0 {
				t.Errorf("OnPageChange calls after disabled prev = %v, want none", changes)
			}
			if help.footer.page.Text != "第 1 / 8 页" {
				t.Errorf("page label after disabled prev = %q, want 第 1 / 8 页", help.footer.page.Text)
			}

			// 点击「下一页」→ 第 2 页、上一页启用。
			test.Tap(help.footer.next)
			if help.page != 1 {
				t.Fatalf("page after next = %d, want 1", help.page)
			}
			if len(changes) != 1 || changes[0] != 1 {
				t.Errorf("OnPageChange calls = %v, want [1]", changes)
			}
			if help.footer.page.Text != "第 2 / 8 页" {
				t.Errorf("page label = %q, want 第 2 / 8 页", help.footer.page.Text)
			}
			if help.footer.prev.disabled {
				t.Error("prev disabled = true on page 2, want enabled")
			}
			if help.footer.next.disabled {
				t.Error("next disabled = true on page 2, want enabled")
			}
			if help.body.content != pages[1].Content {
				t.Errorf("body content = %p, want pages[1].Content %p", help.body.content, pages[1].Content)
			}
			if len(help.body.holder.Objects) != 1 || help.body.holder.Objects[0] != pages[1].Content {
				t.Errorf("holder objects = %v, want [pages[1].Content]", help.body.holder.Objects)
			}
			b08TestAssertActiveItem(t, help, 1)
			dr := b08TestDialogRenderer(t, help)
			if dr.header == nil || dr.header.rend == nil || dr.header.rend.subtitle == nil {
				t.Fatal("header subtitle not rendered after page change")
			}
			if want := "创盈云枢 · 云印控制台 · " + b08TestTitles[1]; dr.header.rend.subtitle.Text != want {
				t.Errorf("subtitle = %q, want %q", dr.header.rend.subtitle.Text, want)
			}
		})
	}
}

// TC-B08-04：第 8 页「下一页」禁用；点击「上一页」→ 第 7 页。
func TestB08HelpDialog_TC_B08_04(t *testing.T) {
	for _, sc := range b08TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b08TestUseBreakpoint(t, sc.bp)
			pages := b08TestPages()
			var changes []int
			help := NewB08HelpDialog(B08HelpOptions{
				Pages: pages, Page: 7, Compact: sc.compact,
				OnPageChange: func(p int) { changes = append(changes, p) },
			})
			b08TestHost(t, help, sc.screen)

			if help.page != 7 {
				t.Fatalf("initial page = %d, want 7", help.page)
			}
			if !help.footer.next.disabled {
				t.Error("next disabled = false on page 8, want true")
			}
			if help.footer.prev.disabled {
				t.Error("prev disabled = true on page 8, want false")
			}
			if help.footer.page.Text != "第 8 / 8 页" {
				t.Errorf("page label = %q, want 第 8 / 8 页", help.footer.page.Text)
			}
			b08TestAssertActiveItem(t, help, 7)
			if help.body.content != pages[7].Content {
				t.Errorf("body content = %p, want pages[7].Content %p", help.body.content, pages[7].Content)
			}

			// 第 8 页点击禁用「下一页」无响应。
			test.Tap(help.footer.next)
			if help.page != 7 {
				t.Errorf("page after disabled next = %d, want 7", help.page)
			}
			if len(changes) != 0 {
				t.Errorf("OnPageChange calls after disabled next = %v, want none", changes)
			}
			if help.footer.page.Text != "第 8 / 8 页" {
				t.Errorf("page label after disabled next = %q, want 第 8 / 8 页", help.footer.page.Text)
			}

			// 点击「上一页」→ 第 7 页。
			test.Tap(help.footer.prev)
			if help.page != 6 {
				t.Fatalf("page after prev = %d, want 6", help.page)
			}
			if len(changes) != 1 || changes[0] != 6 {
				t.Errorf("OnPageChange calls = %v, want [6]", changes)
			}
			if help.footer.page.Text != "第 7 / 8 页" {
				t.Errorf("page label = %q, want 第 7 / 8 页", help.footer.page.Text)
			}
			if help.footer.next.disabled {
				t.Error("next disabled = true on page 7, want enabled")
			}
			if help.footer.prev.disabled {
				t.Error("prev disabled = true on page 7, want enabled")
			}
			if help.body.content != pages[6].Content {
				t.Errorf("body content = %p, want pages[6].Content %p", help.body.content, pages[6].Content)
			}
			b08TestAssertActiveItem(t, help, 6)
		})
	}
}

// TC-B08-05：当前第 2 页点击目录第 6 项（logs）：
// OnPageChange(5) 调用一次；高亮移至 logs；右正文切换为对应内容；页码「第 6 / 8 页」；滚动置顶。
func TestB08HelpDialog_TC_B08_05(t *testing.T) {
	for _, sc := range b08TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b08TestUseBreakpoint(t, sc.bp)
			pages := b08TestPages()
			var changes []int
			help := NewB08HelpDialog(B08HelpOptions{
				Pages: pages, Page: 1, Compact: sc.compact,
				OnPageChange: func(p int) { changes = append(changes, p) },
			})
			b08TestHost(t, help, sc.screen)

			if pages[5].Key != "logs" {
				t.Fatalf("fixture page[5].Key = %q, want logs", pages[5].Key)
			}
			b08TestAssertActiveItem(t, help, 1)

			// 先把右正文滚到非零位置，验证切换目录后重置到顶。
			help.body.scroll.Offset = fyne.NewPos(0, 120)

			test.Tap(help.navItems[5])
			if help.page != 5 {
				t.Fatalf("page after nav click = %d, want 5", help.page)
			}
			if len(changes) != 1 || changes[0] != 5 {
				t.Errorf("OnPageChange calls = %v, want [5]", changes)
			}
			b08TestAssertActiveItem(t, help, 5)
			if help.body.content != pages[5].Content {
				t.Errorf("body content = %p, want pages[5].Content %p", help.body.content, pages[5].Content)
			}
			if len(help.body.holder.Objects) != 1 || help.body.holder.Objects[0] != pages[5].Content {
				t.Errorf("holder objects = %v, want [pages[5].Content]", help.body.holder.Objects)
			}
			if help.footer.page.Text != "第 6 / 8 页" {
				t.Errorf("page label = %q, want 第 6 / 8 页", help.footer.page.Text)
			}
			if help.footer.prev.disabled || help.footer.next.disabled {
				t.Errorf("pager disabled states = prev:%v next:%v, want both enabled", help.footer.prev.disabled, help.footer.next.disabled)
			}
			if help.body.scroll.Offset.X != 0 || help.body.scroll.Offset.Y != 0 {
				t.Errorf("scroll offset after switch = %v, want (0,0)", help.body.scroll.Offset)
			}
			dr := b08TestDialogRenderer(t, help)
			if dr.header == nil || dr.header.rend == nil || dr.header.rend.subtitle == nil {
				t.Fatal("header subtitle missing after nav jump")
			}
			if want := "创盈云枢 · 云印控制台 · " + b08TestTitles[5]; dr.header.rend.subtitle.Text != want {
				t.Errorf("subtitle = %q, want %q", dr.header.rend.subtitle.Text, want)
			}

			// 再点当前目录项：页面未变化，不重复回调。
			test.Tap(help.navItems[5])
			if len(changes) != 1 || changes[0] != 5 {
				t.Errorf("OnPageChange calls after clicking current item = %v, want [5] only", changes)
			}
		})
	}
}

// TC-B08-06：已打开时点击「关闭」/ X / 遮罩：OnClose 调用一次（遮罩经宿主 OnDismiss）；
// 控制器移除 help 层；关闭前页码保持不变。
func TestB08HelpDialog_TC_B08_06(t *testing.T) {
	for _, sc := range b08TestScreens() {
		for _, how := range []string{"close_button", "header_x", "mask"} {
			t.Run(sc.name+"/"+how, func(t *testing.T) {
				test.NewTempApp(t)
				b08TestUseBreakpoint(t, sc.bp)
				pages := b08TestPages()

				closeCalls := 0
				var host *CyOverlayHost
				closeHelp := func() {
					closeCalls++
					if host != nil {
						host.Remove("help")
					}
				}
				help := NewB08HelpDialog(B08HelpOptions{
					Pages: pages, Page: 3, Compact: sc.compact, OnClose: closeHelp,
				})

				switch how {
				case "close_button":
					b08TestHost(t, help, sc.screen)
					test.Tap(help.footer.close)
				case "header_x":
					b08TestHost(t, help, sc.screen)
					dr := b08TestDialogRenderer(t, help)
					if dr.header == nil || dr.header.closeBtn == nil {
						t.Fatal("header close X button missing")
					}
					test.Tap(dr.header.closeBtn)
				case "mask":
					host = NewCyOverlayHost(CyOverlayHostOptions{})
					host.Show(OverlayLayer{
						ID: "help", Z: ZHelp, Mask: true, MaskClosable: true,
						Content: help, OnDismiss: closeHelp,
					})
					host.Resize(sc.screen)
					if len(host.view.views) != 1 {
						t.Fatalf("host views = %d, want 1", len(host.view.views))
					}
					mask := b08TestFindMask(t, host.view.views[0])
					if mask == nil {
						t.Fatal("mask not found in help layer")
					}
					test.Tap(mask)
					if host.IsOpen("help") {
						t.Error("controller OnDismiss should remove help layer")
					}
				}

				if closeCalls != 1 {
					t.Errorf("OnClose calls = %d, want 1 via %s", closeCalls, how)
				}
				if help.page != 3 {
					t.Errorf("page after close = %d, want kept 3", help.page)
				}
				if help.footer.page.Text != "第 4 / 8 页" {
					t.Errorf("page label after close = %q, want 第 4 / 8 页", help.footer.page.Text)
				}
				if help.body.content != pages[3].Content {
					t.Errorf("content changed after close: %p, want pages[3].Content %p", help.body.content, pages[3].Content)
				}
			})
		}
	}
}

// TC-B08-07：Page:99 / -3 构造分别钳制为 7 / 0，不 panic 并记 [B08] 日志。
func TestB08HelpDialog_TC_B08_07(t *testing.T) {
	for _, sc := range b08TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b08TestUseBreakpoint(t, sc.bp)
			pages := b08TestPages()

			var buf bytes.Buffer
			prev := log.Writer()
			var high, low *B08HelpDialog
			func() {
				log.SetOutput(&buf)
				defer log.SetOutput(prev)
				high = NewB08HelpDialog(B08HelpOptions{Pages: pages, Page: 99, Compact: sc.compact})
				low = NewB08HelpDialog(B08HelpOptions{Pages: pages, Page: -3, Compact: sc.compact})
			}()

			if high.page != 7 {
				t.Errorf("Page:99 clamped page = %d, want 7", high.page)
			}
			if low.page != 0 {
				t.Errorf("Page:-3 clamped page = %d, want 0", low.page)
			}
			if high.footer.page.Text != "第 8 / 8 页" {
				t.Errorf("Page:99 label = %q, want 第 8 / 8 页", high.footer.page.Text)
			}
			if low.footer.page.Text != "第 1 / 8 页" {
				t.Errorf("Page:-3 label = %q, want 第 1 / 8 页", low.footer.page.Text)
			}
			if len(high.navItems) != 8 || len(low.navItems) != 8 {
				t.Errorf("nav items = %d/%d, want 8/8", len(high.navItems), len(low.navItems))
			}
			if !high.footer.next.disabled || high.footer.prev.disabled {
				t.Errorf("Page:99 pager states = prev:%v next:%v, want prev enabled / next disabled", high.footer.prev.disabled, high.footer.next.disabled)
			}
			if low.footer.next.disabled || !low.footer.prev.disabled {
				t.Errorf("Page:-3 pager states = prev:%v next:%v, want prev disabled / next enabled", low.footer.prev.disabled, low.footer.next.disabled)
			}
			logs := buf.String()
			if !strings.Contains(logs, "[B08]") {
				t.Errorf("logs = %q, want [B08] clamp log", logs)
			}
			if !strings.Contains(logs, "Page=99") || !strings.Contains(logs, "Page=-3") {
				t.Errorf("logs = %q, want clamped Page=99 and Page=-3 records", logs)
			}
		})
	}
}

// TC-B08-08：Pages 仅 3 项构造：目录显示 3 项、页码「第 N / 3 页」，第 3 页下一页禁用，不 panic 并记日志。
func TestB08HelpDialog_TC_B08_08(t *testing.T) {
	for _, sc := range b08TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b08TestUseBreakpoint(t, sc.bp)
			pages := b08TestPages()[:3]
			var changes []int

			var buf bytes.Buffer
			prev := log.Writer()
			var help *B08HelpDialog
			func() {
				log.SetOutput(&buf)
				defer log.SetOutput(prev)
				help = NewB08HelpDialog(B08HelpOptions{
					Pages: pages, Page: 0, Compact: sc.compact,
					OnPageChange: func(p int) { changes = append(changes, p) },
				})
			}()

			if len(help.navItems) != 3 {
				t.Fatalf("nav items = %d, want 3", len(help.navItems))
			}
			for i := range pages {
				if help.navItems[i].title != b08TestTitles[i] {
					t.Errorf("navItem[%d] title = %q, want %q", i, help.navItems[i].title, b08TestTitles[i])
				}
			}
			if help.footer.page.Text != "第 1 / 3 页" {
				t.Errorf("page label = %q, want 第 1 / 3 页", help.footer.page.Text)
			}
			if help.footer.prev.disabled != true || help.footer.next.disabled != false {
				t.Errorf("page 1 pager states = prev:%v next:%v, want disabled/enabled", help.footer.prev.disabled, help.footer.next.disabled)
			}
			if logs := buf.String(); !strings.Contains(logs, "[B08]") {
				t.Errorf("logs = %q, want [B08] page count warning", logs)
			}

			// 布局不 panic；目录仅 3 项，列宽仍按宽度档位。
			b08TestHost(t, help, sc.screen)
			if len(help.navItems) != 3 || help.body.nav.Size().Width <= 0 {
				t.Errorf("3-page layout invalid: items=%d navWidth=%v", len(help.navItems), help.body.nav.Size().Width)
			}

			// 翻到第 3 页：页码「第 3 / 3 页」，下一页禁用；再点下一页无响应。
			test.Tap(help.footer.next)
			test.Tap(help.footer.next)
			if help.page != 2 {
				t.Fatalf("page after two next taps = %d, want 2", help.page)
			}
			if len(changes) != 2 || changes[0] != 1 || changes[1] != 2 {
				t.Errorf("OnPageChange calls = %v, want [1 2]", changes)
			}
			if help.footer.page.Text != "第 3 / 3 页" {
				t.Errorf("page label = %q, want 第 3 / 3 页", help.footer.page.Text)
			}
			if !help.footer.next.disabled {
				t.Error("next disabled = false on page 3/3, want true")
			}
			if help.footer.prev.disabled {
				t.Error("prev disabled = true on page 3/3, want false")
			}
			test.Tap(help.footer.next)
			if help.page != 2 || len(changes) != 2 {
				t.Errorf("tap disabled next changed state: page=%d changes=%v", help.page, changes)
			}
		})
	}
}

// 边界补充：Pages 为空与当前页 Content 为 nil 不 panic，记 [B08] 日志并渲染空正文。
func TestB08HelpDialog_EmptyAndNilContent(t *testing.T) {
	test.NewTempApp(t)
	b08TestUseBreakpoint(t, BPWide)

	var buf bytes.Buffer
	prev := log.Writer()
	var empty *B08HelpDialog
	var nilContent *B08HelpDialog
	func() {
		log.SetOutput(&buf)
		defer log.SetOutput(prev)
		empty = NewB08HelpDialog(B08HelpOptions{Page: 5})
		pages := b08TestPages()
		pages[0].Content = nil
		nilContent = NewB08HelpDialog(B08HelpOptions{Pages: pages, Page: 0})
	}()

	if empty.page != 0 || len(empty.navItems) != 0 {
		t.Errorf("empty help state = page:%d items:%d, want 0/0", empty.page, len(empty.navItems))
	}
	if empty.footer.page.Text != "第 0 / 0 页" {
		t.Errorf("empty page label = %q, want 第 0 / 0 页", empty.footer.page.Text)
	}
	if !empty.footer.prev.disabled || !empty.footer.next.disabled {
		t.Errorf("empty pager states = prev:%v next:%v, want both disabled", empty.footer.prev.disabled, empty.footer.next.disabled)
	}
	b08TestHost(t, empty, fyne.NewSize(1920, 1080))

	if nilContent.page != 0 || nilContent.body.content != nil {
		t.Errorf("nil content help = page:%d content:%v, want 0/nil", nilContent.page, nilContent.body.content)
	}
	if len(nilContent.body.holder.Objects) != 0 {
		t.Errorf("nil content holder objects = %d, want 0", len(nilContent.body.holder.Objects))
	}
	if nilContent.footer.page.Text != "第 1 / 8 页" {
		t.Errorf("nil content page label = %q, want 第 1 / 8 页", nilContent.footer.page.Text)
	}
	b08TestHost(t, nilContent, fyne.NewSize(1920, 1080))

	logs := buf.String()
	if !strings.Contains(logs, "[B08]") {
		t.Errorf("logs = %q, want [B08] diagnostics", logs)
	}
	if strings.Count(logs, "Pages is empty") < 1 {
		t.Errorf("logs = %q, want empty Pages log", logs)
	}
	if strings.Count(logs, "nil Content") < 1 {
		t.Errorf("logs = %q, want nil Content log", logs)
	}
}
