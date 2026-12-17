package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type cyChipTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyChipTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyChipTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.NewTempApp(t)
	test.ApplyTheme(t, cyChipTestTheme{Theme: test.Theme(), bp: bp})
}

func cyChipTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyChipTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyChipTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyChipTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.02 || diff < -0.02 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyChipTestLayoutGroup(t *testing.T, g *CyChipGroup, size fyne.Size) *cyChipGroupRenderer {
	t.Helper()
	r := test.WidgetRenderer(g).(*cyChipGroupRenderer)
	g.Resize(size)
	r.Layout(size)
	return r
}

func cyChipTestChipRenderer(t *testing.T, c *cyChip) *cyChipRenderer {
	t.Helper()
	return test.WidgetRenderer(c).(*cyChipRenderer)
}

var (
	cyChipTestSurface2     = color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}
	cyChipTestBorder       = color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff}
	cyChipTestBorderStrong = color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff}
	cyChipTestSurface      = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyChipTestPrimarySoft  = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
	cyChipTestPrimaryEdge  = color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff}
	cyChipTestPrimary      = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyChipTestText2        = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}
)

// TC-C21-01：3 项 Value:"all" 布局后「全部」为选中态（primarySoft 底、primary 字），
// 其余未选（surface2 底、text2 字）；三项单行排列、间距 6。
func TestCyChipGroup_TC_C21_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyChipTestUseBreakpoint(t, tc.bp)
			g := NewCyChipGroup(CyChipGroupOptions{
				Options: []ChipOption{
					{Value: "all", Label: "全部"},
					{Value: "printed", Label: "已打印"},
					{Value: "blocked", Label: "已拦截"},
				},
				Value: "all",
				Size:  "sm",
			})
			r := cyChipTestLayoutGroup(t, g, fyne.NewSize(420, 60))

			wantH := float32(36)
			if tc.compact {
				wantH = 34
			}
			if len(g.chips) != 3 {
				t.Fatalf("chips = %d, want 3", len(g.chips))
			}
			if g.selected != 0 || g.selectedValue() != "all" {
				t.Fatalf("selected = %d / %q, want 0 / all", g.selected, g.selectedValue())
			}

			// 选中项（全部）：primarySoft 底、#c3d7fd 边、primary 字，圆角 7、字号 12.5 粗。
			r0 := cyChipTestChipRenderer(t, g.chips[0])
			cyChipTestAssertColor(t, "chip0.bg", r0.bg.FillColor, cyChipTestPrimarySoft)
			cyChipTestAssertColor(t, "chip0.border", r0.bg.StrokeColor, cyChipTestPrimaryEdge)
			cyChipTestAssertColor(t, "chip0.text", r0.text.Color, cyChipTestPrimary)
			cyChipTestApprox(t, "chip0.radius", r0.bg.CornerRadius, 7)
			cyChipTestApprox(t, "chip0.strokeWidth", r0.bg.StrokeWidth, 1)
			cyChipTestApprox(t, "chip0.fontSize", r0.text.TextSize, 12.5)
			if !r0.text.TextStyle.Bold {
				t.Error("chip text should be bold")
			}

			// 未选两项：surface2 底、1px border、text2 字。
			for i := 1; i < 3; i++ {
				rc := cyChipTestChipRenderer(t, g.chips[i])
				cyChipTestAssertColor(t, "chip.bg", rc.bg.FillColor, cyChipTestSurface2)
				cyChipTestAssertColor(t, "chip.border", rc.bg.StrokeColor, cyChipTestBorder)
				cyChipTestAssertColor(t, "chip.text", rc.text.Color, cyChipTestText2)
				cyChipTestApprox(t, "chip.radius", rc.bg.CornerRadius, 7)
				cyChipTestApprox(t, "chip.strokeWidth", rc.bg.StrokeWidth, 1)
			}

			// 单行排列、间距 6、高度按 sm/断点。
			var totalW float32
			for i, c := range g.chips {
				m := c.MinSize()
				cyChipTestApprox(t, "chip.MinSize.Height", m.Height, wantH)
				cyChipTestApprox(t, "chip.Y", c.Position().Y, 0)
				cyChipTestApprox(t, "chip.Height", c.Size().Height, wantH)
				if i > 0 {
					prev := g.chips[i-1]
					gap := c.Position().X - (prev.Position().X + prev.Size().Width)
					cyChipTestApprox(t, "chip gap", gap, 6)
				}
				totalW += m.Width
				if i > 0 {
					totalW += 6
				}
			}
			min := r.MinSize()
			cyChipTestApprox(t, "MinSize.Width", min.Width, totalW)
			cyChipTestApprox(t, "MinSize.Height", min.Height, wantH)
			// 文本标签保持完整。
			for i, want := range []string{"全部", "已打印", "已拦截"} {
				if got := cyChipTestChipRenderer(t, g.chips[i]).text.Text; got != want {
					t.Errorf("chip[%d].text = %q, want %q", i, got, want)
				}
			}
		})
	}
}

// TC-C21-02：选中 all 时点击 printed → OnChanged("printed") 调用一次，选中态移至 printed。
func TestCyChipGroup_TC_C21_02(t *testing.T) {
	cyChipTestUseBreakpoint(t, BPWide)
	var calls []string
	g := NewCyChipGroup(CyChipGroupOptions{
		Options: []ChipOption{
			{Value: "all", Label: "全部"},
			{Value: "printed", Label: "已打印"},
			{Value: "blocked", Label: "已拦截"},
		},
		Value:     "all",
		OnChanged: func(v string) { calls = append(calls, v) },
	})
	cyChipTestLayoutGroup(t, g, g.MinSize())

	test.Tap(g.chips[1])

	if len(calls) != 1 || calls[0] != "printed" {
		t.Fatalf("OnChanged calls = %v, want [printed]", calls)
	}
	if g.selected != 1 {
		t.Fatalf("selected = %d, want 1", g.selected)
	}
	cyChipTestAssertColor(t, "chip0.bg after tap", cyChipTestChipRenderer(t, g.chips[0]).bg.FillColor, cyChipTestSurface2)
	cyChipTestAssertColor(t, "chip1.bg after tap", cyChipTestChipRenderer(t, g.chips[1]).bg.FillColor, cyChipTestPrimarySoft)
	cyChipTestAssertColor(t, "chip1.text after tap", cyChipTestChipRenderer(t, g.chips[1]).text.Color, cyChipTestPrimary)
}

// TC-C21-03：选中 printed 时再次点击 printed → 不触发 OnChanged，选中态不变。
func TestCyChipGroup_TC_C21_03(t *testing.T) {
	cyChipTestUseBreakpoint(t, BPWide)
	calls := 0
	g := NewCyChipGroup(CyChipGroupOptions{
		Options: []ChipOption{
			{Value: "all", Label: "全部"},
			{Value: "printed", Label: "已打印"},
			{Value: "blocked", Label: "已拦截"},
		},
		Value:     "printed",
		OnChanged: func(string) { calls++ },
	})
	cyChipTestLayoutGroup(t, g, g.MinSize())

	test.Tap(g.chips[1])

	if calls != 0 {
		t.Fatalf("OnChanged calls = %d, want 0", calls)
	}
	if g.selected != 1 || g.selectedValue() != "printed" {
		t.Fatalf("selected = %d / %q, want 1 / printed", g.selected, g.selectedValue())
	}
	cyChipTestAssertColor(t, "chip1.bg", cyChipTestChipRenderer(t, g.chips[1]).bg.FillColor, cyChipTestPrimarySoft)
}

// TC-C21-04：选中 all 时切换为 blocked → 选中态移至 blocked，不触发 OnChanged。
// 按确认结论 CONF-C21-03：C21 不新增 SetValue，由控制器重建实例传递新 Value。
func TestCyChipGroup_TC_C21_04(t *testing.T) {
	cyChipTestUseBreakpoint(t, BPWide)
	calls := 0
	opts := []ChipOption{
		{Value: "all", Label: "全部"},
		{Value: "printed", Label: "已打印"},
		{Value: "blocked", Label: "已拦截"},
	}
	oldGroup := NewCyChipGroup(CyChipGroupOptions{
		Options:   opts,
		Value:     "all",
		OnChanged: func(string) { calls++ },
	})
	cyChipTestLayoutGroup(t, oldGroup, oldGroup.MinSize())
	if oldGroup.selectedValue() != "all" {
		t.Fatalf("old selected = %q, want all", oldGroup.selectedValue())
	}

	// 控制器重建实例：新 Value = blocked，不触发 OnChanged。
	newGroup := NewCyChipGroup(CyChipGroupOptions{
		Options:   opts,
		Value:     "blocked",
		OnChanged: func(string) { calls++ },
	})
	cyChipTestLayoutGroup(t, newGroup, newGroup.MinSize())
	if calls != 0 {
		t.Fatalf("rebuild calls = %d, want 0", calls)
	}
	if newGroup.selected != 2 || newGroup.selectedValue() != "blocked" {
		t.Fatalf("selected = %d / %q, want 2 / blocked", newGroup.selected, newGroup.selectedValue())
	}
	cyChipTestAssertColor(t, "chip2.bg", cyChipTestChipRenderer(t, newGroup.chips[2]).bg.FillColor, cyChipTestPrimarySoft)
	cyChipTestAssertColor(t, "chip0.bg", cyChipTestChipRenderer(t, newGroup.chips[0]).bg.FillColor, cyChipTestSurface2)
}

// TC-C21-05：Size:"md", Height:32 → 高度按 Height 覆盖为 32；Height:60 时钳制为 46。
func TestCyChipGroup_TC_C21_05(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyChipTestUseBreakpoint(t, tc.bp)
			opts := []ChipOption{{Value: "today", Label: "今天"}, {Value: "3d", Label: "近 3 天"}}

			// 默认 md：44 / 紧凑 42，字号 13，内边距 13。
			defaultG := NewCyChipGroup(CyChipGroupOptions{Options: opts, Value: "today", Size: "md"})
			cyChipTestLayoutGroup(t, defaultG, fyne.NewSize(300, 60))
			wantDefaultH := float32(44)
			if tc.compact {
				wantDefaultH = 42
			}
			cyChipTestApprox(t, "md default height", defaultG.chips[0].Size().Height, wantDefaultH)
			cyChipTestApprox(t, "md font", cyChipTestChipRenderer(t, defaultG.chips[0]).text.TextSize, 13)

			// Height:32 显式覆盖。
			over := NewCyChipGroup(CyChipGroupOptions{Options: opts, Value: "today", Size: "md", Height: 32})
			cyChipTestLayoutGroup(t, over, fyne.NewSize(300, 60))
			cyChipTestApprox(t, "Height=32 override", over.chips[0].Size().Height, 32)
			cyChipTestApprox(t, "Height=32 MinSize", over.MinSize().Height, 32)
			cyChipTestApprox(t, "Height=32 fontSize keeps md", cyChipTestChipRenderer(t, over.chips[0]).text.TextSize, 13)
			// 宽度按文字 + 内边距 13。
			wantW := fyne.MeasureText("今天", 13, fyne.TextStyle{Bold: true}).Width + 13*2
			cyChipTestApprox(t, "Height=32 chip width (padH 13)", over.chips[0].Size().Width, wantW)

			// Height:60 钳制为 46。
			clamped := NewCyChipGroup(CyChipGroupOptions{Options: opts, Value: "today", Size: "md", Height: 60})
			if clamped.height != 46 {
				t.Errorf("clamped Height = %v, want 46", clamped.height)
			}
			cyChipTestLayoutGroup(t, clamped, fyne.NewSize(300, 60))
			cyChipTestApprox(t, "Height=60 clamped height", clamped.chips[0].Size().Height, 46)

			// 低位越界 20 钳制为 30。
			low := NewCyChipGroup(CyChipGroupOptions{Options: opts, Value: "today", Height: 20})
			if low.height != 30 {
				t.Errorf("low clamped Height = %v, want 30", low.height)
			}
			cyChipTestLayoutGroup(t, low, fyne.NewSize(300, 60))
			cyChipTestApprox(t, "Height=20 clamped height", low.chips[0].Size().Height, 30)
		})
	}
}

// TC-C21-06：Variant:"outline" 8 项，父容器按 4+4 两行布局：
// 各项白底描边圆角 7、选中项 primarySoft；两行均不超出 1366 宽。
func TestCyChipGroup_TC_C21_06(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyChipTestUseBreakpoint(t, tc.bp)
			all := []ChipOption{
				{Value: "all", Label: "全部"}, {Value: "auto", Label: "自动"},
				{Value: "priority", Label: "优先"}, {Value: "block", Label: "拦截"},
				{Value: "reprint", Label: "重打"}, {Value: "printer", Label: "打印机设置"},
				{Value: "auth", Label: "登录退出"}, {Value: "other", Label: "其他"},
			}
			row1 := NewCyChipGroup(CyChipGroupOptions{Options: all[:4], Value: "auto", Variant: "outline", Wrap: true})
			row2 := NewCyChipGroup(CyChipGroupOptions{Options: all[4:], Value: "printer", Variant: "outline", Wrap: true})

			// 父容器按 4+4 两行布局：模拟父宽 1366，每行独立单行不换行。
			r1 := cyChipTestLayoutGroup(t, row1, fyne.NewSize(1366, 40))
			r2 := cyChipTestLayoutGroup(t, row2, fyne.NewSize(1366, 40))
			if r1.MinSize().Width > 1366 {
				t.Errorf("row1 width = %v, want <= 1366", r1.MinSize().Width)
			}
			if r2.MinSize().Width > 1366 {
				t.Errorf("row2 width = %v, want <= 1366", r2.MinSize().Width)
			}

			wantH := float32(36)
			if tc.compact {
				wantH = 34
			}
			for gi, g := range []*CyChipGroup{row1, row2} {
				for i, c := range g.chips {
					rc := cyChipTestChipRenderer(t, c)
					cyChipTestApprox(t, "outline chip height", c.Size().Height, wantH)
					cyChipTestApprox(t, "outline chip Y (single line)", c.Position().Y, 0)
					cyChipTestApprox(t, "outline radius", rc.bg.CornerRadius, 7)
					cyChipTestApprox(t, "outline strokeWidth", rc.bg.StrokeWidth, 1)
					cyChipTestApprox(t, "outline fontSize", rc.text.TextSize, 12.5)
					if c.selected {
						cyChipTestAssertColor(t, "outline selected bg", rc.bg.FillColor, cyChipTestPrimarySoft)
						cyChipTestAssertColor(t, "outline selected border", rc.bg.StrokeColor, cyChipTestPrimaryEdge)
						cyChipTestAssertColor(t, "outline selected text", rc.text.Color, cyChipTestPrimary)
					} else {
						cyChipTestAssertColor(t, "outline bg", rc.bg.FillColor, cyChipTestSurface)
						cyChipTestAssertColor(t, "outline border", rc.bg.StrokeColor, cyChipTestBorderStrong)
						cyChipTestAssertColor(t, "outline text", rc.text.Color, cyChipTestText2)
					}
					_ = gi
					_ = i
				}
			}
			// row1 中 auto 选中；row2 中 printer 选中。
			if row1.selectedValue() != "auto" {
				t.Errorf("row1 selected = %q, want auto", row1.selectedValue())
			}
			if row2.selectedValue() != "printer" {
				t.Errorf("row2 selected = %q, want printer", row2.selectedValue())
			}
		})
	}
}

// TC-C21-07：Value:"unknown" 构造时无选中项渲染、不 panic；随后重建为合法值恢复正常。
func TestCyChipGroup_TC_C21_07(t *testing.T) {
	cyChipTestUseBreakpoint(t, BPWide)
	opts := []ChipOption{
		{Value: "all", Label: "全部"},
		{Value: "printed", Label: "已打印"},
		{Value: "blocked", Label: "已拦截"},
	}
	g := NewCyChipGroup(CyChipGroupOptions{Options: opts, Value: "unknown"})
	if g.selected != -1 {
		t.Fatalf("selected = %d, want -1", g.selected)
	}
	cyChipTestLayoutGroup(t, g, g.MinSize())
	for i, c := range g.chips {
		rc := cyChipTestChipRenderer(t, c)
		cyChipTestAssertColor(t, "no-selection bg", rc.bg.FillColor, cyChipTestSurface2)
		cyChipTestAssertColor(t, "no-selection text", rc.text.Color, cyChipTestText2)
		_ = i
	}

	// 按确认结论重建为合法值 all 后恢复正常选中渲染。
	restored := NewCyChipGroup(CyChipGroupOptions{Options: opts, Value: "all"})
	cyChipTestLayoutGroup(t, restored, restored.MinSize())
	if restored.selected != 0 {
		t.Fatalf("restored selected = %d, want 0", restored.selected)
	}
	cyChipTestAssertColor(t, "restored selected bg", cyChipTestChipRenderer(t, restored.chips[0]).bg.FillColor, cyChipTestPrimarySoft)
	cyChipTestAssertColor(t, "restored selected text", cyChipTestChipRenderer(t, restored.chips[0]).text.Color, cyChipTestPrimary)
}

// TC-C21-08：4 项 Size:"sm", Gap:4 时总宽 = 4 项宽 + 3×4，单行不换行。
func TestCyChipGroup_TC_C21_08(t *testing.T) {
	for _, tc := range []struct {
		name string
		bp   Breakpoint
	}{
		{"wide_1920x1080", BPWide},
		{"compact_1366x768", BPCompact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyChipTestUseBreakpoint(t, tc.bp)
			g := NewCyChipGroup(CyChipGroupOptions{
				Options: []ChipOption{
					{Value: "today", Label: "今天"},
					{Value: "3d", Label: "近 3 天"},
					{Value: "7d", Label: "近 7 天"},
					{Value: "all", Label: "全部时间"},
				},
				Value: "today",
				Size:  "sm",
				Gap:   4,
			})
			r := cyChipTestLayoutGroup(t, g, fyne.NewSize(600, 60))

			var sum float32
			for i, c := range g.chips {
				w := c.MinSize().Width
				sum += w
				cyChipTestApprox(t, "Y", c.Position().Y, 0)
				if i == 0 {
					cyChipTestApprox(t, "first X", c.Position().X, 0)
				} else {
					prev := g.chips[i-1]
					cyChipTestApprox(t, "chip width equals MinSize", c.Size().Width, w)
					cyChipTestApprox(t, "gap", c.Position().X-(prev.Position().X+prev.Size().Width), 4)
				}
			}
			wantW := sum + 3*4
			cyChipTestApprox(t, "MinSize.Width", r.MinSize().Width, wantW)
			// 单行不换行：全部 chip 的 Y 均为 0 且 Layout 后 X 单调递增。
			for i := 1; i < len(g.chips); i++ {
				if g.chips[i].Position().X <= g.chips[i-1].Position().X {
					t.Errorf("chips should be laid out in a single row")
				}
			}
		})
	}
}

// 按下瞬时态：底色相对常态加深/变浅一档，抬起后恢复；Gap 越界钳制 4–8。
func TestCyChipGroup_PressedAndGapBounds(t *testing.T) {
	cyChipTestUseBreakpoint(t, BPWide)
	g := NewCyChipGroup(CyChipGroupOptions{
		Options: []ChipOption{{Value: "all", Label: "全部"}, {Value: "printed", Label: "已打印"}},
		Value:   "all",
		Gap:     20,
	})
	if g.gap != 8 {
		t.Errorf("Gap 20 clamped = %v, want 8", g.gap)
	}
	g2 := NewCyChipGroup(CyChipGroupOptions{
		Options: []ChipOption{{Value: "all", Label: "全部"}, {Value: "printed", Label: "已打印"}},
		Value:   "all",
		Gap:     1,
	})
	if g2.gap != 4 {
		t.Errorf("Gap 1 clamped = %v, want 4", g2.gap)
	}
	cyChipTestLayoutGroup(t, g, g.MinSize())
	rc := cyChipTestChipRenderer(t, g.chips[1])
	normalBg := cyChipTestNRGBA(rc.bg.FillColor)
	rc.pressed = true
	rc.Refresh()
	pressedBg := cyChipTestNRGBA(rc.bg.FillColor)
	if pressedBg == normalBg {
		t.Errorf("pressed fill should differ from normal %+v", normalBg)
	}
	rc.pressed = false
	rc.Refresh()
	cyChipTestAssertColor(t, "restored bg", rc.bg.FillColor, cyChipTestSurface2)

	// 未知 Size/Variant 回退默认值不 panic。
	fallback := NewCyChipGroup(CyChipGroupOptions{
		Options: []ChipOption{{Value: "all", Label: "全部"}, {Value: "x", Label: "X"}},
		Value:   "all",
		Size:    "xl",
		Variant: "weird",
	})
	if fallback.sizeName != "sm" || fallback.variant != "chip" {
		t.Errorf("fallback size/variant = %q/%q, want sm/chip", fallback.sizeName, fallback.variant)
	}
	cyChipTestLayoutGroup(t, fallback, fallback.MinSize())
	cyChipTestApprox(t, "fallback height", fallback.chips[0].Size().Height, 36)
}
