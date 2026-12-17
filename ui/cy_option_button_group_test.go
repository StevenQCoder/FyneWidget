package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type cyOptBtnTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyOptBtnTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyOptBtnTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.NewTempApp(t)
	test.ApplyTheme(t, cyOptBtnTestTheme{Theme: test.Theme(), bp: bp})
}

func cyOptBtnTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyOptBtnTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyOptBtnTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyOptBtnTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.02 || diff < -0.02 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyOptBtnTestLayout(t *testing.T, g *CyOptionButtonGroup, width float32) *cyOptionButtonGroupRenderer {
	t.Helper()
	r := test.WidgetRenderer(g).(*cyOptionButtonGroupRenderer)
	h := r.MinSize().Height
	g.Resize(fyne.NewSize(width, h))
	r.Layout(fyne.NewSize(width, h))
	return r
}

func cyOptBtnTestRenderer(t *testing.T, b *cyOptionBtn) *cyOptionBtnRenderer {
	t.Helper()
	return test.WidgetRenderer(b).(*cyOptionBtnRenderer)
}

var (
	cyOptBtnTestSurface     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyOptBtnTestBorderStr   = color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff}
	cyOptBtnTestPrimarySoft = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
	cyOptBtnTestPrimaryEdge = color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff}
	cyOptBtnTestInnerEdge   = color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff}
	cyOptBtnTestPrimary     = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyOptBtnTestText2       = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}
	cyOptBtnTestPressedFill = color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf9, A: 0xff}
)

func cyOptBtnTestPrinterOptions() []OptionItem {
	return []OptionItem{
		{Value: "normal", Label: "普通打印机", Icon: "printer", ActiveIcon: "check"},
		{Value: "dotmatrix", Label: "针式打印机", Icon: "printer", ActiveIcon: "check"},
	}
}

func cyOptBtnTestCopyOptions() []OptionItem {
	return []OptionItem{
		{Value: "two", Label: "二联"},
		{Value: "three", Label: "三联"},
		{Value: "four", Label: "四联"},
		{Value: "five", Label: "五联"},
		{Value: "six", Label: "六联"},
		{Value: "seven", Label: "七联"},
	}
}

// TC-C24-01：类型 2 项 Columns:0, MinHeight:46, Value:"dotmatrix" 布局后两按钮单行等宽、间距 10；
// 「针式打印机」浅蓝底 + #a9c3f5 边 + primary 字 + check 图标。
func TestCyOptionButtonGroup_TC_C24_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyOptBtnTestUseBreakpoint(t, tc.bp)
			g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
				Options:   cyOptBtnTestPrinterOptions(),
				Value:     "dotmatrix",
				Columns:   0,
				MinHeight: 46,
				Gap:       10,
			})
			r := cyOptBtnTestLayout(t, g, 600)

			cellW := float32((600 - 10) / 2)
			if len(r.placements) != 2 {
				t.Fatalf("placements = %d, want 2", len(r.placements))
			}
			for i, p := range r.placements {
				cyOptBtnTestApprox(t, "button.W", p.W, cellW)
				cyOptBtnTestApprox(t, "button.X", p.X, float32(i)*(cellW+10))
				cyOptBtnTestApprox(t, "button.Y", p.Y, 0)
				cyOptBtnTestApprox(t, "button.H", p.H, 46)
			}

			wantFont := float32(14)
			if tc.compact {
				wantFont = 12.5
			}

			// 选中项：针式打印机（下标 1）。
			sel := cyOptBtnTestRenderer(t, g.buttons[1])
			cyOptBtnTestAssertColor(t, "selected.bg", sel.bg.FillColor, cyOptBtnTestPrimarySoft)
			cyOptBtnTestAssertColor(t, "selected.border", sel.bg.StrokeColor, cyOptBtnTestPrimaryEdge)
			cyOptBtnTestApprox(t, "selected.borderWidth", sel.bg.StrokeWidth, 1)
			cyOptBtnTestApprox(t, "selected.radius", sel.bg.CornerRadius, 9)
			if !sel.inner.Visible() {
				t.Error("selected inner stroke should be visible")
			}
			cyOptBtnTestAssertColor(t, "selected.inner", sel.inner.StrokeColor, cyOptBtnTestInnerEdge)
			cyOptBtnTestAssertColor(t, "selected.text", sel.text.Color, cyOptBtnTestPrimary)
			cyOptBtnTestApprox(t, "selected.fontSize", sel.text.TextSize, wantFont)
			if !sel.text.TextStyle.Bold {
				t.Error("button text should be bold")
			}
			if sel.text.Text != "针式打印机" {
				t.Errorf("selected text = %q, want 针式打印机", sel.text.Text)
			}
			if sel.icon == nil || !sel.iconShown {
				t.Fatal("selected button should show ActiveIcon")
			}
			if sel.icon.name != "check" {
				t.Errorf("selected icon = %q, want check", sel.icon.name)
			}
			cyOptBtnTestApprox(t, "icon size", sel.icon.size, 17)
			cyOptBtnTestAssertColor(t, "selected icon color", sel.icon.color, cyOptBtnTestPrimary)
			// 图标文字间距 7。
			cyOptBtnTestApprox(t, "selected icon gap", sel.text.Position().X-(sel.icon.Position().X+17), 7)
			// 内容整体居中。
			contentW := 17 + 7 + fyne.MeasureText("针式打印机", wantFont, fyne.TextStyle{Bold: true}).Width
			cyOptBtnTestApprox(t, "selected content centered X", sel.icon.Position().X, (cellW-contentW)/2)

			// 未选项：普通打印机。
			unsel := cyOptBtnTestRenderer(t, g.buttons[0])
			cyOptBtnTestAssertColor(t, "unselected.bg", unsel.bg.FillColor, cyOptBtnTestSurface)
			cyOptBtnTestAssertColor(t, "unselected.border", unsel.bg.StrokeColor, cyOptBtnTestBorderStr)
			if unsel.inner.Visible() {
				t.Error("unselected inner stroke should be hidden")
			}
			cyOptBtnTestAssertColor(t, "unselected.text", unsel.text.Color, cyOptBtnTestText2)
			if unsel.icon == nil || unsel.icon.name != "printer" {
				t.Errorf("unselected icon = %v, want printer", unsel.icon)
			}
			cyOptBtnTestAssertColor(t, "unselected icon color", unsel.icon.color, cyOptBtnTestText2)
		})
	}
}

// TC-C24-02：联数 6 项 Columns:3, MinHeight:44 布局为 3 列 × 2 行等宽网格、行列间距 8；
// 每个按钮高 ≥44；文字单行不截断。
func TestCyOptionButtonGroup_TC_C24_02(t *testing.T) {
	cyOptBtnTestUseBreakpoint(t, BPWide)
	g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options:   cyOptBtnTestCopyOptions(),
		Value:     "three",
		Columns:   3,
		MinHeight: 44,
		Gap:       8,
	})
	r := cyOptBtnTestLayout(t, g, 600)
	cellW := float32(600-2*8) / 3
	if len(r.placements) != 6 {
		t.Fatalf("placements = %d, want 6", len(r.placements))
	}
	for i, p := range r.placements {
		wantRow := i / 3
		wantCol := i % 3
		if p.Row != wantRow || p.Col != wantCol {
			t.Errorf("placement %d = row %d col %d, want row %d col %d", i, p.Row, p.Col, wantRow, wantCol)
		}
		cyOptBtnTestApprox(t, "grid.W", p.W, cellW)
		cyOptBtnTestApprox(t, "grid.X", p.X, float32(wantCol)*(cellW+8))
		cyOptBtnTestApprox(t, "grid.Y", p.Y, float32(wantRow)*(44+8))
		cyOptBtnTestApprox(t, "grid.H", p.H, 44)
	}
	for i, b := range g.buttons {
		rb := cyOptBtnTestRenderer(t, b)
		cyOptBtnTestApprox(t, "grid font 13.5", rb.text.TextSize, 13.5)
		if b.Size().Height < 44-0.01 {
			t.Errorf("button %d height = %v, want >= 44", i, b.Size().Height)
		}
		if rb.text.Text != b.item.Label {
			t.Errorf("button %d text = %q, want %q", i, rb.text.Text, b.item.Label)
		}
		measured := fyne.MeasureText(b.item.Label, rb.text.TextSize, rb.text.TextStyle).Width
		if measured > cellW+0.02 {
			t.Errorf("button %d text width %v exceeds cell width %v (would be truncated)", i, measured, cellW)
		}
	}
	cyOptBtnTestAssertColor(t, "three selected bg", cyOptBtnTestRenderer(t, g.buttons[1]).bg.FillColor, cyOptBtnTestPrimarySoft)
}

// TC-C24-03：选中「三联」时点击「四联」→ OnChanged 调用一次并传入 four；再次点击「四联」不回调。
func TestCyOptionButtonGroup_TC_C24_03(t *testing.T) {
	cyOptBtnTestUseBreakpoint(t, BPWide)
	var calls []string
	g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options:   cyOptBtnTestCopyOptions(),
		Value:     "three",
		Columns:   3,
		MinHeight: 44,
		Gap:       8,
		OnChanged: func(v string) { calls = append(calls, v) },
	})
	cyOptBtnTestLayout(t, g, 600)

	test.Tap(g.buttons[2])

	if len(calls) != 1 || calls[0] != "four" {
		t.Fatalf("OnChanged calls = %v, want [four]", calls)
	}
	if g.selected != 2 || g.selectedValue() != "four" {
		t.Fatalf("selected = %d / %q, want 2 / four", g.selected, g.selectedValue())
	}
	cyOptBtnTestAssertColor(t, "four selected bg", cyOptBtnTestRenderer(t, g.buttons[2]).bg.FillColor, cyOptBtnTestPrimarySoft)
	cyOptBtnTestAssertColor(t, "three unselected bg", cyOptBtnTestRenderer(t, g.buttons[1]).bg.FillColor, cyOptBtnTestSurface)

	test.Tap(g.buttons[2])
	if len(calls) != 1 {
		t.Fatalf("second tap OnChanged calls = %d, want 1", len(calls))
	}
}

// TC-C24-04：选中「针式打印机」后控制器重建为「普通打印机」选中时，选中态移至 normal、图标切换为 check；
// 本组件不自行处理联数隐藏。
func TestCyOptionButtonGroup_TC_C24_04(t *testing.T) {
	cyOptBtnTestUseBreakpoint(t, BPWide)
	opts := cyOptBtnTestPrinterOptions()
	oldGroup := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: opts, Value: "dotmatrix", Columns: 0, MinHeight: 46, Gap: 10,
	})
	cyOptBtnTestLayout(t, oldGroup, 600)
	if oldGroup.selectedValue() != "dotmatrix" {
		t.Fatalf("old selected = %q, want dotmatrix", oldGroup.selectedValue())
	}

	// 重建为 normal 选中（C24 无 setter，确认结论 CONF-C24-03）。
	newGroup := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: opts, Value: "normal", Columns: 0, MinHeight: 46, Gap: 10,
	})
	cyOptBtnTestLayout(t, newGroup, 600)
	if newGroup.selected != 0 || newGroup.selectedValue() != "normal" {
		t.Fatalf("new selected = %d / %q, want 0 / normal", newGroup.selected, newGroup.selectedValue())
	}
	rn := cyOptBtnTestRenderer(t, newGroup.buttons[0])
	cyOptBtnTestAssertColor(t, "normal selected bg", rn.bg.FillColor, cyOptBtnTestPrimarySoft)
	if rn.icon == nil || rn.icon.name != "check" {
		t.Errorf("normal selected icon = %v, want check", rn.icon)
	}
	cyOptBtnTestAssertColor(t, "normal selected text", rn.text.Color, cyOptBtnTestPrimary)
	// 旧实例不自行变化。
	if oldGroup.selectedValue() != "dotmatrix" {
		t.Errorf("old group should stay unchanged, got %q", oldGroup.selectedValue())
	}
	cyOptBtnTestAssertColor(t, "old dotmatrix icon still check", cyOptBtnTestRenderer(t, oldGroup.buttons[1]).text.Color, cyOptBtnTestPrimary)
}

// TC-C24-05：Columns:7 / MinHeight:20 / Gap:20 构造时分别钳制为 4 / 40 / 12，不 panic。
func TestCyOptionButtonGroup_TC_C24_05(t *testing.T) {
	cyOptBtnTestUseBreakpoint(t, BPWide)
	g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options:   cyOptBtnTestCopyOptions(),
		Value:     "three",
		Columns:   7,
		MinHeight: 20,
		Gap:       20,
	})
	if g.columns != 4 {
		t.Errorf("Columns 7 clamped = %d, want 4", g.columns)
	}
	if g.minHeight != 40 {
		t.Errorf("MinHeight 20 clamped = %v, want 40", g.minHeight)
	}
	if g.gap != 12 {
		t.Errorf("Gap 20 clamped = %v, want 12", g.gap)
	}
	r := cyOptBtnTestLayout(t, g, 600)
	for _, p := range r.placements {
		cyOptBtnTestApprox(t, "clamped button H", p.H, 40)
	}

	// 负列数按 0 处理；高位 MinHeight / 低位 Gap 钳制。
	neg := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: cyOptBtnTestPrinterOptions(), Value: "normal", Columns: -3, MinHeight: 100, Gap: 2,
	})
	if neg.columns != 0 {
		t.Errorf("Columns -3 treated = %d, want 0", neg.columns)
	}
	if neg.minHeight != 52 {
		t.Errorf("MinHeight 100 clamped = %v, want 52", neg.minHeight)
	}
	if neg.gap != 6 {
		t.Errorf("Gap 2 clamped = %v, want 6", neg.gap)
	}
	cyOptBtnTestLayout(t, neg, 400)

	// 零值默认：MinHeight 46、Gap 8。
	def := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: cyOptBtnTestPrinterOptions(), Value: "normal",
	})
	if def.minHeight != 46 || def.gap != 8 {
		t.Errorf("defaults = minHeight %v gap %v, want 46 / 8", def.minHeight, def.gap)
	}
}

// TC-C24-06：Value:"none" 构造时无选中项渲染，不 panic。
func TestCyOptionButtonGroup_TC_C24_06(t *testing.T) {
	cyOptBtnTestUseBreakpoint(t, BPWide)
	g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: cyOptBtnTestPrinterOptions(),
		Value:   "none",
		Columns: 0,
	})
	if g.selected != -1 || g.selectedValue() != "" {
		t.Fatalf("selected = %d / %q, want -1 / empty", g.selected, g.selectedValue())
	}
	cyOptBtnTestLayout(t, g, 400)
	for i, b := range g.buttons {
		rb := cyOptBtnTestRenderer(t, b)
		cyOptBtnTestAssertColor(t, "no-selection bg", rb.bg.FillColor, cyOptBtnTestSurface)
		if rb.inner.Visible() {
			t.Errorf("button %d inner stroke should be hidden", i)
		}
		cyOptBtnTestAssertColor(t, "no-selection text", rb.text.Color, cyOptBtnTestText2)
		if rb.icon == nil || rb.icon.name != "printer" {
			t.Errorf("button %d should use unselected Icon printer, got %v", i, rb.icon)
		}
	}

	// 空 Options 不 panic。
	empty := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{Value: "x"})
	cyOptBtnTestLayout(t, empty, 300)
	if empty.MinSize() != (fyne.Size{}) {
		t.Errorf("empty MinSize = %v, want zero", empty.MinSize())
	}
}

// TC-C24-07：联数 3 列、父宽 1366（列宽 ≥72）时按钮文字完整显示、不截断；图标与文字间距 7。
func TestCyOptionButtonGroup_TC_C24_07(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyOptBtnTestUseBreakpoint(t, tc.bp)
			items := make([]OptionItem, 0, 6)
			for _, it := range cyOptBtnTestCopyOptions() {
				it.Icon = "printer"
				it.ActiveIcon = "check"
				items = append(items, it)
			}
			g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
				Options:   items,
				Value:     "three",
				Columns:   3,
				MinHeight: 44,
				Gap:       8,
			})
			r := cyOptBtnTestLayout(t, g, 1366)
			cellW := float32(1366-2*8) / 3
			if cellW < 72 {
				t.Fatalf("cell width = %v, want >= 72", cellW)
			}
			wantFont := float32(13.5)
			if tc.compact {
				wantFont = 12.5
			}
			for i, b := range g.buttons {
				rb := cyOptBtnTestRenderer(t, b)
				cyOptBtnTestApprox(t, "grid font", rb.text.TextSize, wantFont)
				if rb.text.Text != b.item.Label {
					t.Errorf("button %d label = %q, want %q", i, rb.text.Text, b.item.Label)
				}
				measured := fyne.MeasureText(b.item.Label, wantFont, fyne.TextStyle{Bold: true}).Width
				if measured > cellW+0.02 {
					t.Errorf("button %d text width %v > cell width %v", i, measured, cellW)
				}
				if rb.icon == nil || !rb.iconShown {
					t.Fatalf("button %d icon should be shown", i)
				}
				cyOptBtnTestApprox(t, "icon size 17", rb.icon.size, 17)
				cyOptBtnTestApprox(t, "icon-text gap 7", rb.text.Position().X-(rb.icon.Position().X+17), 7)
				// 内容不超出按钮边界。
				textRight := rb.text.Position().X + measured
				if textRight > cellW+0.02 {
					t.Errorf("button %d text right edge %v exceeds cell width %v", i, textRight, cellW)
				}
			}
			// 选中项使用 ActiveIcon check；联数 6 项 3 列×2 行。
			cyOptBtnTestAssertColor(t, "selected bg", cyOptBtnTestRenderer(t, g.buttons[1]).bg.FillColor, cyOptBtnTestPrimarySoft)
			if got := cyOptBtnTestRenderer(t, g.buttons[1]).icon.name; got != "check" {
				t.Errorf("selected icon = %q, want check", got)
			}
			if len(r.placements) != 6 {
				t.Fatalf("placements = %d, want 6", len(r.placements))
			}
		})
	}
}

// 按下瞬时态、图标为空不预留宽度、未知图标回退为空、选中态 ActiveIcon 为空时不显示图标。
func TestCyOptionButtonGroup_PressedAndIconRules(t *testing.T) {
	cyOptBtnTestUseBreakpoint(t, BPWide)
	opts := []OptionItem{
		{Value: "a", Label: "甲", Icon: "printer", ActiveIcon: "check"},
		{Value: "b", Label: "乙", Icon: "printer", ActiveIcon: "check"},
	}
	g := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{Options: opts, Value: "a", Columns: 0, MinHeight: 46, Gap: 8})
	cyOptBtnTestLayout(t, g, 400)

	// 按下瞬时：选中态加深为 primaryBorderSoft；未选态加深按下底色。
	rSel := cyOptBtnTestRenderer(t, g.buttons[0])
	rSel.pressed = true
	rSel.Refresh()
	cyOptBtnTestAssertColor(t, "selected pressed bg", rSel.bg.FillColor, cyOptBtnTestInnerEdge)
	rSel.pressed = false
	rSel.Refresh()
	cyOptBtnTestAssertColor(t, "selected released bg", rSel.bg.FillColor, cyOptBtnTestPrimarySoft)

	rUnsel := cyOptBtnTestRenderer(t, g.buttons[1])
	rUnsel.pressed = true
	rUnsel.Refresh()
	cyOptBtnTestAssertColor(t, "unselected pressed bg", rUnsel.bg.FillColor, cyOptBtnTestPressedFill)
	rUnsel.pressed = false
	rUnsel.Refresh()
	cyOptBtnTestAssertColor(t, "unselected released bg", rUnsel.bg.FillColor, cyOptBtnTestSurface)

	// Icon/ActiveIcon 为空时不预留图标宽度与间距。
	noIcon := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: []OptionItem{{Value: "x", Label: "无图标"}, {Value: "y", Label: "也无图标"}},
		Value:   "x",
	})
	rNo := cyOptBtnTestLayout(t, noIcon, 400)
	rb := cyOptBtnTestRenderer(t, noIcon.buttons[0])
	if rb.icon != nil || rb.iconShown {
		t.Error("empty Icon/ActiveIcon should not create icon or reserve width")
	}
	wantMinW := fyne.MeasureText("无图标", 14, fyne.TextStyle{Bold: true}).Width + cyOptionBtnPadH*2
	cyOptBtnTestApprox(t, "no-icon MinSize width", noIcon.buttons[0].MinSize().Width, wantMinW)
	cyOptBtnTestApprox(t, "no-icon text centered", rb.text.Position().X, (rNo.placements[0].W-fyne.MeasureText("无图标", 14, fyne.TextStyle{Bold: true}).Width)/2)

	// 未知图标名回退为空（不预留宽度、不 panic）。
	unknown := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: []OptionItem{{Value: "x", Label: "甲", Icon: "not-an-icon", ActiveIcon: "also-bad"}},
		Value:   "x",
	})
	cyOptBtnTestLayout(t, unknown, 200)
	ru := cyOptBtnTestRenderer(t, unknown.buttons[0])
	if ru.icon != nil || ru.iconShown {
		t.Error("unknown icon names should be treated as empty")
	}

	// 选中态 ActiveIcon 为空时不显示图标（即使 Icon 非空）。
	activeEmpty := NewCyOptionButtonGroup(CyOptionButtonGroupOptions{
		Options: []OptionItem{{Value: "x", Label: "甲", Icon: "printer"}},
		Value:   "x",
	})
	cyOptBtnTestLayout(t, activeEmpty, 200)
	ra := cyOptBtnTestRenderer(t, activeEmpty.buttons[0])
	if ra.iconShown {
		t.Error("selected state with empty ActiveIcon should not show icon")
	}
}
