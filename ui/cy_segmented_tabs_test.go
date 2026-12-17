package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type cySegTabsTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cySegTabsTestTheme) Breakpoint() Breakpoint { return t.bp }

func cySegTabsTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.NewTempApp(t)
	test.ApplyTheme(t, cySegTabsTestTheme{Theme: test.Theme(), bp: bp})
}

func cySegTabsTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cySegTabsTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cySegTabsTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cySegTabsTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.02 || diff < -0.02 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cySegTabsTestLayout(t *testing.T, g *CySegmentedTabs, size fyne.Size) *cySegmentedTabsRenderer {
	t.Helper()
	r := test.WidgetRenderer(g).(*cySegmentedTabsRenderer)
	g.Resize(size)
	r.Layout(size)
	return r
}

func cySegTabsTestTabRenderer(t *testing.T, tab *cySegTab) *cySegTabRenderer {
	t.Helper()
	return test.WidgetRenderer(tab).(*cySegTabRenderer)
}

var (
	cySegTestSurface2  = color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}
	cySegTestBorder    = color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff}
	cySegTestPrimary   = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cySegTestPrimaryDk = color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff}
	cySegTestText2     = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}
	cySegTestWhite     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

func cySegTabsTestItems() []TabItem {
	return []TabItem{
		{Value: "receive", Label: "接收日志"},
		{Value: "print", Label: "打印日志"},
		{Value: "operation", Label: "操作日志"},
	}
}

// TC-C22-01：3 项 Value:"receive", MinHeight:40 布局后容器底 surface2 圆角 9 内边距 4；
// 「接收日志」主色底白字，其余透明底 text2。
func TestCySegmentedTabs_TC_C22_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cySegTabsTestUseBreakpoint(t, tc.bp)
			g := NewCySegmentedTabs(CySegmentedTabsOptions{
				Items:     cySegTabsTestItems(),
				Value:     "receive",
				MinHeight: 40,
			})
			r := cySegTabsTestLayout(t, g, g.MinSize())

			cySegTabsTestAssertColor(t, "container.bg", r.bg.FillColor, cySegTestSurface2)
			cySegTabsTestAssertColor(t, "container.border", r.bg.StrokeColor, cySegTestBorder)
			cySegTabsTestApprox(t, "container.strokeWidth", r.bg.StrokeWidth, 1)
			cySegTabsTestApprox(t, "container.radius", r.bg.CornerRadius, 9)

			wantFont := float32(13.5)
			wantPadH := float32(18)
			if tc.compact {
				wantFont = 12.5
				wantPadH = 12
			}
			if len(g.tabs) != 3 {
				t.Fatalf("tabs = %d, want 3", len(g.tabs))
			}
			cySegTabsTestApprox(t, "first tab X (padding 4)", g.tabs[0].Position().X, 4)
			cySegTabsTestApprox(t, "first tab Y (padding 4)", g.tabs[0].Position().Y, 4)
			cySegTabsTestApprox(t, "tab height", g.tabs[0].Size().Height, 40)
			cySegTabsTestApprox(t, "MinSize.Height", r.MinSize().Height, 48)

			labels := []string{"接收日志", "打印日志", "操作日志"}
			for i, tab := range g.tabs {
				rt := cySegTabsTestTabRenderer(t, tab)
				cySegTabsTestApprox(t, "tab radius", rt.bg.CornerRadius, 7)
				cySegTabsTestApprox(t, "tab font size", rt.text.TextSize, wantFont)
				if !rt.text.TextStyle.Bold {
					t.Errorf("tab %d text should be bold", i)
				}
				if rt.text.Text != labels[i] {
					t.Errorf("tab %d text = %q, want %q", i, rt.text.Text, labels[i])
				}
				wantW := fyne.MeasureText(labels[i], wantFont, fyne.TextStyle{Bold: true}).Width + wantPadH*2
				cySegTabsTestApprox(t, "tab width", tab.Size().Width, wantW)
				if i > 0 {
					prev := g.tabs[i-1]
					gap := tab.Position().X - (prev.Position().X + prev.Size().Width)
					cySegTabsTestApprox(t, "tab gap 6", gap, 6)
				}
				if i == 0 {
					cySegTabsTestAssertColor(t, "selected bg", rt.bg.FillColor, cySegTestPrimary)
					cySegTabsTestAssertColor(t, "selected text", rt.text.Color, cySegTestWhite)
					if rt.bg.StrokeWidth != 0 {
						t.Errorf("selected tab stroke width = %v, want 0", rt.bg.StrokeWidth)
					}
				} else {
					if a := cySegTabsTestNRGBA(rt.bg.FillColor).A; a != 0 {
						t.Errorf("unselected tab %d bg alpha = %d, want transparent", i, a)
					}
					cySegTabsTestAssertColor(t, "unselected text", rt.text.Color, cySegTestText2)
				}
			}
		})
	}
}

// TC-C22-02：当前 receive 时点击「打印日志」→ OnChanged("print") 调用一次；激活胶囊移至「打印日志」。
func TestCySegmentedTabs_TC_C22_02(t *testing.T) {
	cySegTabsTestUseBreakpoint(t, BPWide)
	var calls []string
	g := NewCySegmentedTabs(CySegmentedTabsOptions{
		Items:     cySegTabsTestItems(),
		Value:     "receive",
		MinHeight: 40,
		OnChanged: func(v string) { calls = append(calls, v) },
	})
	cySegTabsTestLayout(t, g, g.MinSize())

	test.Tap(g.tabs[1])

	if len(calls) != 1 || calls[0] != "print" {
		t.Fatalf("OnChanged calls = %v, want [print]", calls)
	}
	if g.selected != 1 || g.selectedValue() != "print" {
		t.Fatalf("selected = %d / %q, want 1 / print", g.selected, g.selectedValue())
	}
	cySegTabsTestAssertColor(t, "tab1.bg", cySegTabsTestTabRenderer(t, g.tabs[1]).bg.FillColor, cySegTestPrimary)
	cySegTabsTestAssertColor(t, "tab1.text", cySegTabsTestTabRenderer(t, g.tabs[1]).text.Color, cySegTestWhite)
	if a := cySegTabsTestNRGBA(cySegTabsTestTabRenderer(t, g.tabs[0]).bg.FillColor).A; a != 0 {
		t.Errorf("old selected tab bg alpha = %d, want transparent", a)
	}
	cySegTabsTestAssertColor(t, "tab0.text", cySegTabsTestTabRenderer(t, g.tabs[0]).text.Color, cySegTestText2)
}

// TC-C22-03：当前 print 时再次点击「打印日志」→ 不触发 OnChanged。
func TestCySegmentedTabs_TC_C22_03(t *testing.T) {
	cySegTabsTestUseBreakpoint(t, BPWide)
	calls := 0
	g := NewCySegmentedTabs(CySegmentedTabsOptions{
		Items:     cySegTabsTestItems(),
		Value:     "print",
		OnChanged: func(string) { calls++ },
	})
	cySegTabsTestLayout(t, g, g.MinSize())

	test.Tap(g.tabs[1])

	if calls != 0 {
		t.Fatalf("OnChanged calls = %d, want 0", calls)
	}
	if g.selected != 1 || g.selectedValue() != "print" {
		t.Fatalf("selected = %d / %q, want 1 / print", g.selected, g.selectedValue())
	}
	cySegTabsTestAssertColor(t, "tab1 selected bg", cySegTabsTestTabRenderer(t, g.tabs[1]).bg.FillColor, cySegTestPrimary)
}

// TC-C22-04：当前 receive 时 SetValue("operation") → 激活态移至「操作日志」，不触发 OnChanged。
func TestCySegmentedTabs_TC_C22_04(t *testing.T) {
	cySegTabsTestUseBreakpoint(t, BPWide)
	calls := 0
	g := NewCySegmentedTabs(CySegmentedTabsOptions{
		Items:     cySegTabsTestItems(),
		Value:     "receive",
		OnChanged: func(string) { calls++ },
	})
	cySegTabsTestLayout(t, g, g.MinSize())

	g.SetValue("operation")

	if calls != 0 {
		t.Fatalf("SetValue triggered OnChanged %d times, want 0", calls)
	}
	if g.selected != 2 || g.selectedValue() != "operation" {
		t.Fatalf("selected = %d / %q, want 2 / operation", g.selected, g.selectedValue())
	}
	cySegTabsTestAssertColor(t, "tab2.bg", cySegTabsTestTabRenderer(t, g.tabs[2]).bg.FillColor, cySegTestPrimary)
	cySegTabsTestAssertColor(t, "tab2.text", cySegTabsTestTabRenderer(t, g.tabs[2]).text.Color, cySegTestWhite)
	if a := cySegTabsTestNRGBA(cySegTabsTestTabRenderer(t, g.tabs[0]).bg.FillColor).A; a != 0 {
		t.Errorf("tab0 bg alpha = %d, want transparent", a)
	}

	// 未知值忽略、不改变选中态。
	g.SetValue("unknown")
	if g.selectedValue() != "operation" {
		t.Errorf("SetValue(unknown) changed selection to %q", g.selectedValue())
	}
}

// TC-C22-05：Value:"unknown" 构造按首项渲染不 panic；Items 为空时渲染为空容器不 panic。
func TestCySegmentedTabs_TC_C22_05(t *testing.T) {
	cySegTabsTestUseBreakpoint(t, BPWide)
	g := NewCySegmentedTabs(CySegmentedTabsOptions{
		Items: cySegTabsTestItems(),
		Value: "unknown",
	})
	if g.selected != 0 || g.selectedValue() != "receive" {
		t.Fatalf("selected = %d / %q, want 0 / receive", g.selected, g.selectedValue())
	}
	r := cySegTabsTestLayout(t, g, g.MinSize())
	cySegTabsTestAssertColor(t, "fallback first tab bg", cySegTabsTestTabRenderer(t, g.tabs[0]).bg.FillColor, cySegTestPrimary)
	cySegTabsTestAssertColor(t, "container bg", r.bg.FillColor, cySegTestSurface2)

	empty := NewCySegmentedTabs(CySegmentedTabsOptions{Value: "x", MinHeight: 40})
	if empty.selected != -1 {
		t.Fatalf("empty selected = %d, want -1", empty.selected)
	}
	re := cySegTabsTestLayout(t, empty, empty.MinSize())
	if re.MinSize().Width <= 0 || re.MinSize().Height <= 0 {
		t.Errorf("empty container MinSize = %v, want positive", re.MinSize())
	}
	if len(re.Objects()) != 1 {
		t.Errorf("empty container objects = %d, want 1 (bg only)", len(re.Objects()))
	}
}

// TC-C22-06：MinHeight:30 / 60 分别钳制为 36 / 44。
func TestCySegmentedTabs_TC_C22_06(t *testing.T) {
	cySegTabsTestUseBreakpoint(t, BPWide)
	low := NewCySegmentedTabs(CySegmentedTabsOptions{Items: cySegTabsTestItems(), Value: "receive", MinHeight: 30})
	if low.minHeight != 36 {
		t.Errorf("MinHeight 30 clamped = %v, want 36", low.minHeight)
	}
	cySegTabsTestLayout(t, low, low.MinSize())
	cySegTabsTestApprox(t, "low tab height", low.tabs[0].Size().Height, 36)
	cySegTabsTestApprox(t, "low container height", low.MinSize().Height, 44)

	high := NewCySegmentedTabs(CySegmentedTabsOptions{Items: cySegTabsTestItems(), Value: "receive", MinHeight: 60})
	if high.minHeight != 44 {
		t.Errorf("MinHeight 60 clamped = %v, want 44", high.minHeight)
	}
	cySegTabsTestLayout(t, high, high.MinSize())
	cySegTabsTestApprox(t, "high tab height", high.tabs[0].Size().Height, 44)
	cySegTabsTestApprox(t, "high container height", high.MinSize().Height, 52)

	// 零值默认 40。
	def := NewCySegmentedTabs(CySegmentedTabsOptions{Items: cySegTabsTestItems(), Value: "receive"})
	if def.minHeight != 40 {
		t.Errorf("default MinHeight = %v, want 40", def.minHeight)
	}
}

// TC-C22-07：3 项中文标签放入 1366 宽卡片头右侧时三标签单行完整显示，不换行、不被截断。
func TestCySegmentedTabs_TC_C22_07(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cySegTabsTestUseBreakpoint(t, tc.bp)
			g := NewCySegmentedTabs(CySegmentedTabsOptions{
				Items:     cySegTabsTestItems(),
				Value:     "receive",
				MinHeight: 40,
			})
			// 模拟放入 1366 宽卡片头右侧：父容器按组 MinSize 布局。
			min := g.MinSize()
			if min.Width > 1366 {
				t.Fatalf("segmented tabs width = %v, exceeds 1366", min.Width)
			}
			r := cySegTabsTestLayout(t, g, fyne.NewSize(min.Width, min.Height))
			if r.MinSize().Width != min.Width && r.MinSize().Width > 1366 {
				t.Fatalf("renderer width = %v, exceeds 1366", r.MinSize().Width)
			}

			wantPadH := float32(18)
			if tc.compact {
				wantPadH = 12
			}
			rightEdge := float32(0)
			for i, tab := range g.tabs {
				rt := cySegTabsTestTabRenderer(t, tab)
				// 单行：所有标签 Y 相同（容器内边距 4）。
				cySegTabsTestApprox(t, "tab Y", tab.Position().Y, 4)
				// 不截断：渲染文字与标签一致，标签宽 = 文字测量宽 + 2×水平内边距。
				if rt.text.Text != tab.item.Label {
					t.Errorf("tab %d text = %q, want %q", i, rt.text.Text, tab.item.Label)
				}
				measured := fyne.MeasureText(tab.item.Label, rt.text.TextSize, rt.text.TextStyle).Width
				if measured > tab.Size().Width-2*wantPadH+0.02 {
					t.Errorf("tab %d text truncated: measured %v, available %v", i, measured, tab.Size().Width-2*wantPadH)
				}
				cySegTabsTestApprox(t, "tab width", tab.Size().Width, measured+wantPadH*2)
				if end := tab.Position().X + tab.Size().Width; end <= rightEdge {
					t.Errorf("tab %d overlaps previous tab", i)
				} else {
					rightEdge = end
				}
			}
			if tc.compact {
				cySegTabsTestApprox(t, "compact font", cySegTabsTestTabRenderer(t, g.tabs[0]).text.TextSize, 12.5)
			}
		})
	}
}

// 按下瞬时态与未知值回退。
func TestCySegmentedTabs_PressedAndDefaults(t *testing.T) {
	cySegTabsTestUseBreakpoint(t, BPWide)
	g := NewCySegmentedTabs(CySegmentedTabsOptions{Items: cySegTabsTestItems(), Value: "receive"})
	cySegTabsTestLayout(t, g, g.MinSize())

	// 按下选中项：底色加深一档 PrimaryDark。
	rSel := cySegTabsTestTabRenderer(t, g.tabs[0])
	rSel.pressed = true
	rSel.Refresh()
	cySegTabsTestAssertColor(t, "pressed selected bg", rSel.bg.FillColor, cySegTestPrimaryDk)
	rSel.pressed = false
	rSel.Refresh()
	cySegTabsTestAssertColor(t, "released selected bg", rSel.bg.FillColor, cySegTestPrimary)

	// 按下未选项：底色加深一档 Border。
	rUnsel := cySegTabsTestTabRenderer(t, g.tabs[1])
	rUnsel.pressed = true
	rUnsel.Refresh()
	cySegTabsTestAssertColor(t, "pressed unselected bg", rUnsel.bg.FillColor, cySegTestBorder)
	rUnsel.pressed = false
	rUnsel.Refresh()
	if a := cySegTabsTestNRGBA(rUnsel.bg.FillColor).A; a != 0 {
		t.Errorf("released unselected bg alpha = %d, want transparent", a)
	}
}
