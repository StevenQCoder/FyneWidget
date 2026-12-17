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

// ---------------- 测试辅助 ----------------

type cyChoiceTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyChoiceTestTheme) Breakpoint() Breakpoint { return t.bp }
func (t cyChoiceTestTheme) Compact() bool          { return t.bp == BPCompact }

func cyChoiceTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyChoiceTestTheme{Theme: test.Theme(), bp: bp})
}

func cyChoiceTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyChoiceTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyChoiceTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

func cyChoiceTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyChoiceTestToken(tok Token) color.NRGBA {
	return cyChoiceTestNRGBA(TokenColor(tok))
}

func cyChoiceTestHost(t *testing.T, d *CyChoiceDialog, screen fyne.Size) *CyOverlayHost {
	t.Helper()
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{ID: "dim-picker", Z: ZModalConfirm, Mask: true, MaskClosable: true, Content: d})
	h.Resize(screen)
	return h
}

func cyChoiceTestOptions3() []ChoiceOption {
	return []ChoiceOption{
		{Value: "recv", Label: "按接收时间"},
		{Value: "print", Label: "按打印时间"},
		{Value: "ship", Label: "按发货日期"},
	}
}

func cyChoiceTestRowRenderer(t *testing.T, row *cyChoiceRow) *cyChoiceRowRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(row).(*cyChoiceRowRenderer)
	if !ok {
		t.Fatalf("row renderer type unexpected: %T", test.WidgetRenderer(row))
	}
	return r
}

func cyChoiceTestDialog3(opts CyChoiceOptions) *CyChoiceDialog {
	if opts.Title == "" {
		opts.Title = "接收日志 · 选择时间字段"
	}
	if opts.Description == "" {
		opts.Description = "选择时间范围筛选所依据的日期字段；点击选项立即生效，查询仍由「查询」按钮触发。"
	}
	if opts.Options == nil {
		opts.Options = cyChoiceTestOptions3()
	}
	if opts.Value == "" {
		opts.Value = "recv"
	}
	if opts.Width == 0 {
		opts.Width = 460
	}
	if opts.Padding == 0 {
		opts.Padding = 24
	}
	return NewCyChoiceDialog(opts)
}

// TC-C33-01：3 项 Value:"recv" 布局：「按接收时间」行为 primarySoft 底 + #a9c3f5 边 + primary 字
// + check 图标 +「当前选中」徽标；其余行为 surface2 底 + borderStrong 边；项间距 10。
func TestCyChoiceDialog_TC_C33_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		screen  fyne.Size
		compact bool
	}{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyChoiceTestUseBreakpoint(t, tc.bp)
			d := cyChoiceTestDialog3(CyChoiceOptions{Icon: "calendar"})
			cyChoiceTestHost(t, d, tc.screen)

			cyChoiceTestApprox(t, "dialog width", d.Size().Width, 460)
			body := d.content
			if body.list == nil || len(body.list.rows) != 3 {
				t.Fatalf("rows = %v, want 3", body.list)
			}
			rows := body.list.rows
			wantH := float32(54)
			wantFont := float32(15)
			if tc.compact {
				wantH = 48
				wantFont = 14
			}
			// 当前选中行。
			selected := rows[0]
			if !selected.selected {
				t.Fatal("recv row should be selected")
			}
			sr := cyChoiceTestRowRenderer(t, selected)
			cyChoiceTestAssertColor(t, "selected bg (primarySoft)", sr.bg.FillColor, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff})
			cyChoiceTestAssertColor(t, "selected border (#a9c3f5)", sr.bg.StrokeColor, color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff})
			cyChoiceTestApprox(t, "selected stroke width", sr.bg.StrokeWidth, 1)
			cyChoiceTestApprox(t, "selected radius", sr.bg.CornerRadius, 10)
			cyChoiceTestAssertColor(t, "selected label color (primary)", sr.label.Color, cyChoiceTestToken(Primary))
			cyChoiceTestApprox(t, "selected label font size", sr.label.TextSize, wantFont)
			if !sr.label.TextStyle.Bold {
				t.Error("option label should be bold")
			}
			if sr.icon.name != "check" {
				t.Errorf("selected icon = %q, want check", sr.icon.name)
			}
			cyChoiceTestAssertColor(t, "selected icon color", sr.icon.color, cyChoiceTestToken(Primary))
			cyChoiceTestApprox(t, "selected icon size", sr.icon.size, 20)
			if sr.badgeText == nil || sr.badgeBg == nil {
				t.Fatal("selected badge missing")
			}
			if sr.badgeText.Text != "当前选中" {
				t.Errorf("badge text = %q, want 当前选中", sr.badgeText.Text)
			}
			cyChoiceTestApprox(t, "badge font size", sr.badgeText.TextSize, 11.5)
			if !sr.badgeText.TextStyle.Bold {
				t.Error("badge should be bold")
			}
			cyChoiceTestAssertColor(t, "badge text color", sr.badgeText.Color, cyChoiceTestToken(Primary))
			cyChoiceTestAssertColor(t, "badge bg (#eaf1ff)", sr.badgeBg.FillColor, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff})
			cyChoiceTestApprox(t, "badge radius", sr.badgeBg.CornerRadius, 99)
			if selected.AccessibilityLabel() != "按接收时间，当前选中" {
				t.Errorf("selected a11y label = %q", selected.AccessibilityLabel())
			}

			// 未选行（第 2、3 行）。
			for i := 1; i < 3; i++ {
				row := rows[i]
				if row.selected {
					t.Errorf("row[%d] should not be selected", i)
				}
				rr := cyChoiceTestRowRenderer(t, row)
				cyChoiceTestAssertColor(t, "unselected bg (surface2)", rr.bg.FillColor, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff})
				cyChoiceTestAssertColor(t, "unselected border (borderStrong)", rr.bg.StrokeColor, cyChoiceTestToken(BorderStrong))
				cyChoiceTestApprox(t, "unselected stroke width", rr.bg.StrokeWidth, 1)
				cyChoiceTestApprox(t, "unselected radius", rr.bg.CornerRadius, 10)
				cyChoiceTestAssertColor(t, "unselected label color (text)", rr.label.Color, cyChoiceTestToken(Text))
				cyChoiceTestApprox(t, "unselected label font size", rr.label.TextSize, wantFont)
				if !rr.label.TextStyle.Bold {
					t.Error("unselected label should be bold")
				}
				if rr.icon.name != "calendar" {
					t.Errorf("unselected icon = %q, want calendar", rr.icon.name)
				}
				cyChoiceTestAssertColor(t, "unselected icon color (text3)", rr.icon.color, cyChoiceTestToken(Text3))
				if rr.badgeText != nil || rr.badgeBg != nil {
					t.Error("unselected row must not render badge")
				}
			}

			// 高度 54（紧凑 48）、行宽撑满、项间距 10。
			for i, row := range rows {
				cyChoiceTestApprox(t, "row height", row.Size().Height, wantH)
				cyChoiceTestApprox(t, "row width", row.Size().Width, 460-2*24)
				if i > 0 {
					gap := row.Position().Y - (rows[i-1].Position().Y + rows[i-1].Size().Height)
					cyChoiceTestApprox(t, "row gap", gap, 10)
				}
			}

			// 图标块：58×58 圆角 15、蓝底 #eaf1ff、主色图标。
			ibr := test.WidgetRenderer(body.iconBlock).(*cyChoiceIconBlockRenderer)
			cyChoiceTestApprox(t, "icon block height", body.iconBlock.Size().Height, 58)
			cyChoiceTestApprox(t, "icon block width", body.iconBlock.Size().Width, 58)
			cyChoiceTestApprox(t, "icon block radius", ibr.bg.CornerRadius, 15)
			cyChoiceTestAssertColor(t, "icon block bg", ibr.bg.FillColor, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff})
			if ibr.icon.name != "calendar" {
				t.Errorf("icon = %q, want calendar", ibr.icon.name)
			}
			cyChoiceTestAssertColor(t, "icon color", ibr.icon.color, cyChoiceTestToken(Primary))
			cyChoiceTestApprox(t, "icon size", ibr.icon.size, 30)
			// 图标块下边距 18；说明距标题 10；选项列表距说明 16。
			titleBottom := body.title.Position().Y + body.title.Size().Height
			cyChoiceTestApprox(t, "title y", body.title.Position().Y, 58+18)
			if body.desc == nil || body.list == nil {
				t.Fatal("desc/list missing")
			}
			cyChoiceTestApprox(t, "desc gap", body.desc.Position().Y-titleBottom, 10)
			descBottom := body.desc.Position().Y + body.desc.Size().Height
			cyChoiceTestApprox(t, "options gap", body.list.Position().Y-descBottom, 16)
			// 说明样式：13px、行高 1.65、text2。
			dr := test.WidgetRenderer(body.desc).(*cyChoiceTextBlockRenderer)
			if len(dr.items) == 0 {
				t.Fatal("desc text missing")
			}
			cyChoiceTestApprox(t, "desc font size", dr.items[0].TextSize, 13)
			cyChoiceTestAssertColor(t, "desc color", dr.items[0].Color, cyChoiceTestToken(Text2))
			cyChoiceTestApprox(t, "desc line height", body.desc.lineHeight, 13*1.65)
		})
	}
}

// TC-C33-02：当前 recv，点击「按打印时间」：OnPick("print") 调用一次；组件不自行关闭、
// 原「接收时间」行仍为高亮。
func TestCyChoiceDialog_TC_C33_02(t *testing.T) {
	test.NewTempApp(t)
	var picked []string
	closed := 0
	d := cyChoiceTestDialog3(CyChoiceOptions{
		OnPick:  func(v string) { picked = append(picked, v) },
		OnClose: func() { closed++ },
	})
	h := cyChoiceTestHost(t, d, fyne.NewSize(1920, 1080))
	rows := d.content.list.rows
	test.Tap(rows[1])
	if len(picked) != 1 || picked[0] != "print" {
		t.Errorf("OnPick calls = %v, want [print]", picked)
	}
	if closed != 0 {
		t.Errorf("OnClose calls = %d, want 0", closed)
	}
	if !h.IsOpen("dim-picker") {
		t.Error("component must not close dialog itself")
	}
	// 原「接收时间」行仍为高亮，点击行不改变组件内选中态。
	if !rows[0].selected {
		t.Error("recv row should remain selected")
	}
	if r0 := cyChoiceTestRowRenderer(t, rows[0]); cyChoiceTestNRGBA(r0.bg.FillColor) != (color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}) {
		t.Errorf("recv row bg = %+v, want primarySoft", cyChoiceTestNRGBA(r0.bg.FillColor))
	}
	if r0 := cyChoiceTestRowRenderer(t, rows[0]); r0.badgeText == nil || r0.badgeText.Text != "当前选中" {
		t.Error("recv row badge should remain")
	}
	if rows[1].selected {
		t.Error("clicked print row should not become selected in component state")
	}
}

// TC-C33-03：当前 recv，点击已选中的「按接收时间」：同样调用 OnPick("recv") 一次。
func TestCyChoiceDialog_TC_C33_03(t *testing.T) {
	test.NewTempApp(t)
	var picked []string
	d := cyChoiceTestDialog3(CyChoiceOptions{
		OnPick: func(v string) { picked = append(picked, v) },
	})
	cyChoiceTestHost(t, d, fyne.NewSize(1920, 1080))
	test.Tap(d.content.list.rows[0])
	if len(picked) != 1 || picked[0] != "recv" {
		t.Errorf("OnPick calls = %v, want [recv]", picked)
	}
}

// TC-C33-04：OnClose 已设置，点击底部「关闭」：OnClose 调用一次；OnPick 不调用；
// 底部按钮为通栏 lg（高 54）。
func TestCyChoiceDialog_TC_C33_04(t *testing.T) {
	test.NewTempApp(t)
	closed, picked := 0, 0
	d := cyChoiceTestDialog3(CyChoiceOptions{
		OnPick:  func(string) { picked++ },
		OnClose: func() { closed++ },
	})
	cyChoiceTestHost(t, d, fyne.NewSize(1920, 1080))
	btn := d.content.closeBtn
	if btn == nil {
		t.Fatal("close button missing")
	}
	if btn.text != "关闭" || btn.kind != "ghost" || btn.sizeName != "lg" {
		t.Errorf("close button = text %q kind %q size %q, want 关闭/ghost/lg", btn.text, btn.kind, btn.sizeName)
	}
	cyChoiceTestApprox(t, "close button height", btn.Size().Height, 54)
	cyChoiceTestApprox(t, "close button width (full row)", btn.Size().Width, 460-2*24)
	// 底部按钮区距列表 26。
	rows := d.content.list.rows
	last := rows[len(rows)-1]
	listBottom := d.content.list.Position().Y + d.content.list.Size().Height
	cyChoiceTestApprox(t, "list height == last row bottom", d.content.list.Size().Height, last.Position().Y+last.Size().Height)
	cyChoiceTestApprox(t, "button gap", btn.Position().Y-listBottom, 26)
	test.Tap(btn)
	if closed != 1 {
		t.Errorf("OnClose calls = %d, want 1", closed)
	}
	if picked != 0 {
		t.Errorf("OnPick calls = %d, want 0", picked)
	}
}

// TC-C33-05：Width:460, Padding:24, Options 5 项布局于 768 高屏幕：总高 < 屏高；
// 不出现滚动条；按钮与最后一项间距 26。
func TestCyChoiceDialog_TC_C33_05(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen fyne.Size
	}{
		{"compact_1366x768", fyne.NewSize(1366, 768)},
		{"wide_1920x1080", fyne.NewSize(1920, 1080)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			opts := []ChoiceOption{
				{Value: "1", Label: "按接收时间"},
				{Value: "2", Label: "按打印时间"},
				{Value: "3", Label: "按发货日期"},
				{Value: "4", Label: "按任务编号"},
				{Value: "5", Label: "按客户名称"},
			}
			d := cyChoiceTestDialog3(CyChoiceOptions{Options: opts, Value: "1"})
			cyChoiceTestHost(t, d, tc.screen)

			if d.Size().Height >= tc.screen.Height {
				t.Errorf("dialog height = %v, want < screen height %v", d.Size().Height, tc.screen.Height)
			}
			// 不出现组件内滚动：surface 内容直接是 body 且弹层高度等于内容最小高 + 内边距。
			if d.surface.content != d.content {
				t.Errorf("surface content = %T, want *cyChoiceBody (no scroll)", d.surface.content)
			}
			cyChoiceTestApprox(t, "dialog height", d.Size().Height, d.content.minSize.Height+2*24)
			// 5 项全部渲染。
			if d.content.list == nil || len(d.content.list.rows) != 5 {
				t.Fatalf("rows = %v, want 5", d.content.list)
			}
			rows := d.content.list.rows
			last := rows[4]
			lastBottom := d.content.list.Position().Y + last.Position().Y + last.Size().Height
			cyChoiceTestApprox(t, "button gap after last option", d.content.closeBtn.Position().Y-lastBottom, 26)
			// 项间距 10。
			for i := 1; i < len(rows); i++ {
				gap := rows[i].Position().Y - (rows[i-1].Position().Y + rows[i-1].Size().Height)
				cyChoiceTestApprox(t, "row gap", gap, 10)
			}
		})
	}
}

// TC-C33-06：Options 为空构造并布局：不 panic；仅图标块、标题、说明与「关闭」按钮。
func TestCyChoiceDialog_TC_C33_06(t *testing.T) {
	test.NewTempApp(t)
	d := cyChoiceTestDialog3(CyChoiceOptions{Options: []ChoiceOption{}, Value: "recv"})
	cyChoiceTestHost(t, d, fyne.NewSize(1366, 768))
	body := d.content
	if body.list != nil {
		t.Errorf("list should be nil for empty options, got %+v", body.list)
	}
	if body.iconBlock == nil || body.desc == nil || body.closeBtn == nil {
		t.Fatal("icon block / description / close button should still render")
	}
	if body.title.Text == "" {
		t.Error("title should render")
	}
	if body.Size().Height <= 0 || d.Size().Height <= 0 {
		t.Errorf("invalid sizes: content=%v dialog=%v", body.Size(), d.Size())
	}
	wantH := 58 + 18 + body.titleH + 10 + body.descH + 26 + 54
	cyChoiceTestApprox(t, "content height", body.minSize.Height, wantH)
	cyChoiceTestApprox(t, "dialog height", d.Size().Height, wantH+2*24)
	if !body.closeBtn.Visible() {
		t.Error("close button should be visible")
	}
	// 渲染对象仅为图标块、标题、说明、关闭按钮。
	br := test.WidgetRenderer(body).(*cyChoiceBodyRenderer)
	if len(br.Objects()) != 4 {
		t.Errorf("body objects = %d, want 4 (icon, title, desc, close)", len(br.Objects()))
	}
}

// TC-C33-07：Width:300/800、Padding:10/40 构造：Width 钳制 380/600；Padding 钳制 20/28。
func TestCyChoiceDialog_TC_C33_07(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	dSmall := NewCyChoiceDialog(CyChoiceOptions{Title: "t", Options: cyChoiceTestOptions3(), Value: "recv", Width: 300, Padding: 10})
	if dSmall.width != 380 || dSmall.padding != 20 {
		t.Errorf("clamp low = width %v padding %v, want 380/20", dSmall.width, dSmall.padding)
	}
	cyChoiceTestApprox(t, "small MinSize width", dSmall.MinSize().Width, 380)
	dBig := NewCyChoiceDialog(CyChoiceOptions{Title: "t", Options: cyChoiceTestOptions3(), Value: "recv", Width: 800, Padding: 40})
	if dBig.width != 600 || dBig.padding != 28 {
		t.Errorf("clamp high = width %v padding %v, want 600/28", dBig.width, dBig.padding)
	}
	cyChoiceTestApprox(t, "big MinSize width", dBig.MinSize().Width, 600)
	dDef := NewCyChoiceDialog(CyChoiceOptions{Title: "t"})
	if dDef.width != 460 || dDef.padding != 24 {
		t.Errorf("defaults = width %v padding %v, want 460/24", dDef.width, dDef.padding)
	}
	if dDef.icon != "calendar" {
		t.Errorf("default icon = %q, want calendar", dDef.icon)
	}
	dIcon := NewCyChoiceDialog(CyChoiceOptions{Title: "t", Icon: "nope"})
	if dIcon.icon != "info" {
		t.Errorf("unknown icon fallback = %q, want info", dIcon.icon)
	}
	logs := buf.String()
	for _, want := range []string{"[C33]", "Width=300", "Width=800", "Padding=40", `unknown Icon "nope"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("log missing %q; got %q", want, logs)
		}
	}
}

// TC-C33-08：Description:"" 布局：说明区域不占位；选项列表与标题间距按规则收紧无重叠。
func TestCyChoiceDialog_TC_C33_08(t *testing.T) {
	test.NewTempApp(t)
	d := NewCyChoiceDialog(CyChoiceOptions{
		Title: "选择时间字段", Description: "", Icon: "calendar",
		Options: cyChoiceTestOptions3(), Value: "recv", Width: 460, Padding: 24,
	})
	cyChoiceTestHost(t, d, fyne.NewSize(1920, 1080))
	body := d.content
	if body.desc != nil {
		t.Fatal("description object should not exist when Description empty")
	}
	if body.descH != 0 {
		t.Errorf("descH = %v, want 0", body.descH)
	}
	if body.list == nil {
		t.Fatal("options list missing")
	}
	titleBottom := body.title.Position().Y + body.title.Size().Height
	listTop := body.list.Position().Y
	cyChoiceTestApprox(t, "options gap after title (tightened)", listTop-titleBottom, 16)
	if listTop < titleBottom {
		t.Errorf("options overlap title: list y=%v title bottom=%v", listTop, titleBottom)
	}
	// 说明省略后整体高度相应减少。
	wantContentH := 58 + 18 + body.titleH + 16 + body.listH + 26 + 54
	cyChoiceTestApprox(t, "content height", body.Size().Height, wantContentH)
	// 列表第一行顶到列表顶部。
	first := body.list.rows[0]
	cyChoiceTestApprox(t, "first row y", first.Position().Y, 0)
	// 读屏语义：未选中行标签。
	if first.AccessibilityLabel() != "按接收时间，当前选中" {
		t.Errorf("selected a11y label = %q", first.AccessibilityLabel())
	}
	if got := body.list.rows[1].AccessibilityLabel(); got != "按打印时间" {
		t.Errorf("unselected a11y label = %q, want 按打印时间", got)
	}
}
