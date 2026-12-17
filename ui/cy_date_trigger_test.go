package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type cyDateTrigTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyDateTrigTestTheme) Breakpoint() Breakpoint { return t.bp }

// Font：测试主题未定义「粗等宽」组合字体，退化到同名粗体/常规字体，避免测试驱动查找字体失败。
func (t cyDateTrigTestTheme) Font(s fyne.TextStyle) fyne.Resource {
	return t.Theme.Font(fyne.TextStyle{Bold: s.Bold})
}

func cyDateTrigTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.NewTempApp(t)
	test.ApplyTheme(t, cyDateTrigTestTheme{Theme: test.Theme(), bp: bp})
}

func cyDateTrigTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyDateTrigTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyDateTrigTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyDateTrigTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.02 || diff < -0.02 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyDateTrigTestLayout(t *testing.T, d *CyDateTrigger) *cyDateTriggerRenderer {
	t.Helper()
	r := test.WidgetRenderer(d).(*cyDateTriggerRenderer)
	size := d.MinSize()
	d.Resize(size)
	r.Layout(size)
	return r
}

var (
	cyDateTrigTestSurface     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyDateTrigTestBorderStr   = color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff}
	cyDateTrigTestBorder      = color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff}
	cyDateTrigTestText3       = color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff}
	cyDateTrigTestText        = color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff}
	cyDateTrigTestPrimary     = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyDateTrigTestPrimarySoft = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
	cyDateTrigTestPrimaryEdge = color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff}
	cyDateTrigTestInnerEdge   = color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff}
	cyDateTrigTestPressedBg   = color.NRGBA{R: 0xf0, G: 0xf4, B: 0xfb, A: 0xff}
)

// TC-C28-01：Value:""、Placeholder:"统计日期"、Size:"md" 布局显示「统计日期」（text3）；
// 白底、1px borderStrong、primary 日历图标；高 46（紧凑 44）。
func TestCyDateTrigger_TC_C28_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyDateTrigTestUseBreakpoint(t, tc.bp)
			d := NewCyDateTrigger(CyDateTriggerOptions{
				Value:       "",
				Placeholder: "统计日期",
				Size:        "md",
			})
			r := cyDateTrigTestLayout(t, d)
			wantH := float32(46)
			if tc.compact {
				wantH = 44
			}
			cyDateTrigTestApprox(t, "height", d.Size().Height, wantH)
			cyDateTrigTestApprox(t, "MinSize.Height", d.MinSize().Height, wantH)

			cyDateTrigTestAssertColor(t, "empty.bg", r.bg.FillColor, cyDateTrigTestSurface)
			cyDateTrigTestAssertColor(t, "empty.border", r.bg.StrokeColor, cyDateTrigTestBorderStr)
			cyDateTrigTestApprox(t, "empty.borderWidth", r.bg.StrokeWidth, 1)
			cyDateTrigTestApprox(t, "radius", r.bg.CornerRadius, 9)
			if r.inner.Visible() {
				t.Error("empty state inner stroke should be hidden")
			}

			if r.valueText.Text != "统计日期" {
				t.Errorf("placeholder text = %q, want 统计日期", r.valueText.Text)
			}
			cyDateTrigTestAssertColor(t, "placeholder color", r.valueText.Color, cyDateTrigTestText3)
			if r.valueText.TextStyle.Bold || r.valueText.TextStyle.Monospace {
				t.Error("placeholder should be normal proportional text")
			}
			cyDateTrigTestApprox(t, "placeholder font", r.valueText.TextSize, 14.5)

			if r.calIcon == nil || r.calIcon.name != "calendar" {
				t.Fatalf("calendar icon = %v, want calendar", r.calIcon)
			}
			cyDateTrigTestApprox(t, "calendar size", r.calIcon.size, 18)
			cyDateTrigTestAssertColor(t, "calendar color", r.calIcon.color, cyDateTrigTestPrimary)

			if r.caretIcon == nil || r.caretIcon.name != "caret" {
				t.Fatalf("caret icon = %v, want caret", r.caretIcon)
			}
			cyDateTrigTestApprox(t, "caret size", r.caretIcon.size, 16)
			cyDateTrigTestAssertColor(t, "caret color", r.caretIcon.color, cyDateTrigTestText3)

			// 内边距 11 / 图标 18 / 间距 8 / 值区最小宽 88 左对齐。
			cyDateTrigTestApprox(t, "calendar X", r.calIcon.Position().X, 11)
			cyDateTrigTestApprox(t, "value X", r.valueText.Position().X, 11+18+8)
			cyDateTrigTestApprox(t, "minValueW", r.minValueW, 88)
			cyDateTrigTestApprox(t, "valueAreaW", r.valueAreaW, 88)
			cyDateTrigTestApprox(t, "caret X", r.caretIcon.Position().X, d.Size().Width-11-16)
		})
	}
}

// TC-C28-02：Value:"2026-12-17" 显示等宽数字日期；primarySoft 底、#a9c3f5 边、
// 内描边 #c3d7fd、字 14.5px 粗；值区最小宽 88。
func TestCyDateTrigger_TC_C28_02(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyDateTrigTestUseBreakpoint(t, tc.bp)
			d := NewCyDateTrigger(CyDateTriggerOptions{
				Value: "2026-12-17",
				Size:  "md",
			})
			r := cyDateTrigTestLayout(t, d)
			wantH := float32(46)
			if tc.compact {
				wantH = 44
			}
			cyDateTrigTestApprox(t, "height", d.Size().Height, wantH)
			if r.valueText.Text != "2026-12-17" {
				t.Errorf("value text = %q, want 2026-12-17", r.valueText.Text)
			}
			if !r.valueText.TextStyle.Monospace || !r.valueText.TextStyle.Bold {
				t.Errorf("filled value should be bold monospace, got %+v", r.valueText.TextStyle)
			}
			cyDateTrigTestApprox(t, "value font", r.valueText.TextSize, 14.5)
			cyDateTrigTestAssertColor(t, "value color", r.valueText.Color, cyDateTrigTestText)

			cyDateTrigTestAssertColor(t, "active.bg", r.bg.FillColor, cyDateTrigTestPrimarySoft)
			cyDateTrigTestAssertColor(t, "active.border", r.bg.StrokeColor, cyDateTrigTestPrimaryEdge)
			cyDateTrigTestApprox(t, "active.borderWidth", r.bg.StrokeWidth, 1)
			if !r.inner.Visible() {
				t.Fatal("active inner stroke should be visible")
			}
			cyDateTrigTestAssertColor(t, "active.inner", r.inner.StrokeColor, cyDateTrigTestInnerEdge)
			cyDateTrigTestApprox(t, "active.innerWidth", r.inner.StrokeWidth, 1)

			cyDateTrigTestApprox(t, "minValueW", r.minValueW, 88)
			if r.valueAreaW < 88-0.02 {
				t.Errorf("value area width = %v, want >= 88", r.valueAreaW)
			}
			cyDateTrigTestApprox(t, "value left aligned X", r.valueText.Position().X, 11+18+8)
		})
	}
}

// TC-C28-03：点击触发器时 OnTapped 调用一次；组件自身 Value 不变。
func TestCyDateTrigger_TC_C28_03(t *testing.T) {
	cyDateTrigTestUseBreakpoint(t, BPWide)
	calls := 0
	d := NewCyDateTrigger(CyDateTriggerOptions{
		Value: "",
		Size:  "md",
		OnTapped: func() {
			calls++
		},
	})
	cyDateTrigTestLayout(t, d)

	test.Tap(d)
	if calls != 1 {
		t.Fatalf("OnTapped calls = %d, want 1", calls)
	}
	if d.value != "" {
		t.Errorf("value after tap = %q, want empty", d.value)
	}

	// 有值态点击同样不改变值。
	active := NewCyDateTrigger(CyDateTriggerOptions{
		Value: "2026-12-17",
		OnTapped: func() {
			calls++
		},
	})
	cyDateTrigTestLayout(t, active)
	test.Tap(active)
	if calls != 2 {
		t.Fatalf("OnTapped calls = %d, want 2", calls)
	}
	if active.value != "2026-12-17" {
		t.Errorf("active value after tap = %q, want unchanged", active.value)
	}

	// OnTapped 为 nil 时不 panic。
	nilCb := NewCyDateTrigger(CyDateTriggerOptions{})
	cyDateTrigTestLayout(t, nilCb)
	test.Tap(nilCb)
}

// TC-C28-04：Value:"" 时 SetValue("2026-12-18")：占位消失、切为激活态并显示日期；不触发 OnTapped。
func TestCyDateTrigger_TC_C28_04(t *testing.T) {
	cyDateTrigTestUseBreakpoint(t, BPWide)
	calls := 0
	d := NewCyDateTrigger(CyDateTriggerOptions{
		Value:       "",
		Placeholder: "选择日期",
		Size:        "md",
		OnTapped:    func() { calls++ },
	})
	r := cyDateTrigTestLayout(t, d)
	if r.valueText.Text != "选择日期" {
		t.Fatalf("initial placeholder = %q", r.valueText.Text)
	}

	d.SetValue("2026-12-18")

	if calls != 0 {
		t.Fatalf("SetValue triggered OnTapped %d times, want 0", calls)
	}
	if r.valueText.Text != "2026-12-18" {
		t.Errorf("text after SetValue = %q, want 2026-12-18", r.valueText.Text)
	}
	if !r.valueText.TextStyle.Monospace || !r.valueText.TextStyle.Bold {
		t.Error("value should switch to bold monospace")
	}
	cyDateTrigTestAssertColor(t, "value color", r.valueText.Color, cyDateTrigTestText)
	cyDateTrigTestAssertColor(t, "active bg", r.bg.FillColor, cyDateTrigTestPrimarySoft)
	cyDateTrigTestAssertColor(t, "active border", r.bg.StrokeColor, cyDateTrigTestPrimaryEdge)
	if !r.inner.Visible() {
		t.Error("inner stroke should become visible in active state")
	}
}

// TC-C28-05：有值时 SetValue("") 恢复占位态（text3），不触发 OnTapped。
func TestCyDateTrigger_TC_C28_05(t *testing.T) {
	cyDateTrigTestUseBreakpoint(t, BPWide)
	calls := 0
	d := NewCyDateTrigger(CyDateTriggerOptions{
		Value:       "2026-12-17",
		Placeholder: "结束日期",
		Size:        "md",
		OnTapped:    func() { calls++ },
	})
	r := cyDateTrigTestLayout(t, d)
	if r.valueText.Text != "2026-12-17" {
		t.Fatalf("initial value = %q", r.valueText.Text)
	}

	d.SetValue("")

	if calls != 0 {
		t.Fatalf("SetValue triggered OnTapped %d times, want 0", calls)
	}
	if r.valueText.Text != "结束日期" {
		t.Errorf("text after clear = %q, want 结束日期", r.valueText.Text)
	}
	cyDateTrigTestAssertColor(t, "placeholder color", r.valueText.Color, cyDateTrigTestText3)
	if r.valueText.TextStyle.Bold || r.valueText.TextStyle.Monospace {
		t.Error("placeholder should be normal proportional text")
	}
	cyDateTrigTestAssertColor(t, "empty bg", r.bg.FillColor, cyDateTrigTestSurface)
	cyDateTrigTestAssertColor(t, "empty border", r.bg.StrokeColor, cyDateTrigTestBorderStr)
	if r.inner.Visible() {
		t.Error("inner stroke should hide in empty state")
	}
}

// TC-C28-06：Size:"xs" 时高 36（紧凑 34）、字号 12.5、内边距 9、图标 15、间距 6、
// 值区最小宽 72；同时验证 sm 档高度/字号。
func TestCyDateTrigger_TC_C28_06(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyDateTrigTestUseBreakpoint(t, tc.bp)
			d := NewCyDateTrigger(CyDateTriggerOptions{
				Value:       "",
				Placeholder: "起始日期",
				Size:        "xs",
			})
			r := cyDateTrigTestLayout(t, d)
			wantH := float32(36)
			if tc.compact {
				wantH = 34
			}
			cyDateTrigTestApprox(t, "xs height", d.Size().Height, wantH)
			cyDateTrigTestApprox(t, "xs MinSize.Height", d.MinSize().Height, wantH)
			cyDateTrigTestApprox(t, "xs padH", r.metrics.padH, 9)
			cyDateTrigTestApprox(t, "xs font", r.metrics.font, 12.5)
			cyDateTrigTestApprox(t, "xs cal icon", r.metrics.calIcon, 15)
			cyDateTrigTestApprox(t, "xs caret icon", r.metrics.caretIcon, 14)
			cyDateTrigTestApprox(t, "xs gap", r.metrics.gap, 6)
			cyDateTrigTestApprox(t, "xs minValueW", r.metrics.minValueW, 72)
			cyDateTrigTestApprox(t, "xs radius", r.metrics.radius, 8)
			cyDateTrigTestApprox(t, "xs text font", r.valueText.TextSize, 12.5)
			cyDateTrigTestApprox(t, "xs calIcon size", r.calIcon.size, 15)
			cyDateTrigTestApprox(t, "xs caret size", r.caretIcon.size, 14)
			cyDateTrigTestApprox(t, "xs calIcon X", r.calIcon.Position().X, 9)
			cyDateTrigTestApprox(t, "xs value X", r.valueText.Position().X, 9+15+6)
			cyDateTrigTestApprox(t, "xs caret X", r.caretIcon.Position().X, d.Size().Width-9-14)
			cyDateTrigTestApprox(t, "xs valueAreaW", r.valueAreaW, 72)
			cyDateTrigTestApprox(t, "xs MinSize.Width", d.MinSize().Width, 9*2+15+6+72+6+14)
			cyDateTrigTestApprox(t, "xs radius bg", r.bg.CornerRadius, 8)

			// sm 档：44/42，字号 14，内边距 11，图标 18/16，间距 8，值区最小宽 88。
			sm := NewCyDateTrigger(CyDateTriggerOptions{Value: "", Placeholder: "起始日期", Size: "sm"})
			rs := cyDateTrigTestLayout(t, sm)
			wantSmH := float32(44)
			if tc.compact {
				wantSmH = 42
			}
			cyDateTrigTestApprox(t, "sm height", sm.Size().Height, wantSmH)
			cyDateTrigTestApprox(t, "sm font", rs.valueText.TextSize, 14)
			cyDateTrigTestApprox(t, "sm padH", rs.metrics.padH, 11)
			cyDateTrigTestApprox(t, "sm cal icon", rs.metrics.calIcon, 18)
			cyDateTrigTestApprox(t, "sm caret", rs.metrics.caretIcon, 16)
			cyDateTrigTestApprox(t, "sm gap", rs.metrics.gap, 8)
			cyDateTrigTestApprox(t, "sm minValueW", rs.metrics.minValueW, 88)
		})
	}
}

// TC-C28-07：Size:"lg"、Width:-10 构造时 Size 回退 md、Width 按 0（内容最小宽）处理，不 panic。
func TestCyDateTrigger_TC_C28_07(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyDateTrigTestUseBreakpoint(t, tc.bp)
			d := NewCyDateTrigger(CyDateTriggerOptions{
				Value:       "",
				Placeholder: "统计日期",
				Size:        "lg",
				Width:       -10,
			})
			if d.sizeName != "md" {
				t.Fatalf("size fallback = %q, want md", d.sizeName)
			}
			if d.width != 0 {
				t.Fatalf("negative width treated = %v, want 0", d.width)
			}
			r := cyDateTrigTestLayout(t, d)
			wantH := float32(46)
			if tc.compact {
				wantH = 44
			}
			cyDateTrigTestApprox(t, "fallback md height", d.Size().Height, wantH)
			// 宽度按内容最小宽（非负、有限）。
			wantW := float32(11*2 + 18 + 8 + 88 + 8 + 16)
			cyDateTrigTestApprox(t, "content min width", d.MinSize().Width, wantW)
			cyDateTrigTestApprox(t, "laid out width", d.Size().Width, wantW)
			cyDateTrigTestApprox(t, "caret X", r.caretIcon.Position().X, wantW-11-16)

			// 未传 Placeholder 时默认值为「选择日期」。
			defPh := NewCyDateTrigger(CyDateTriggerOptions{Value: ""})
			if defPh.placeholder != "选择日期" {
				t.Errorf("default placeholder = %q, want 选择日期", defPh.placeholder)
			}

			// Width > 0 为固定宽。
			fixed := NewCyDateTrigger(CyDateTriggerOptions{
				Value:       "2026-12-17",
				Placeholder: "统计日期",
				Size:        "md",
				Width:       240,
			})
			rf := cyDateTrigTestLayout(t, fixed)
			cyDateTrigTestApprox(t, "fixed MinSize.Width", fixed.MinSize().Width, 240)
			cyDateTrigTestApprox(t, "fixed laid out width", fixed.Size().Width, 240)
			cyDateTrigTestApprox(t, "fixed caret X", rf.caretIcon.Position().X, 240-11-16)
			if rf.valueAreaW <= 88 {
				t.Errorf("fixed wide value area = %v, want > 88", rf.valueAreaW)
			}
		})
	}
}

// 按下瞬时态、读屏语义。
func TestCyDateTrigger_PressedAndAccessibility(t *testing.T) {
	cyDateTrigTestUseBreakpoint(t, BPWide)
	empty := NewCyDateTrigger(CyDateTriggerOptions{Placeholder: "统计日期", Size: "md"})
	re := cyDateTrigTestLayout(t, empty)
	re.pressed = true
	re.Refresh()
	cyDateTrigTestAssertColor(t, "empty pressed bg", re.bg.FillColor, cyDateTrigTestPressedBg)
	re.pressed = false
	re.Refresh()
	cyDateTrigTestAssertColor(t, "empty released bg", re.bg.FillColor, cyDateTrigTestSurface)

	active := NewCyDateTrigger(CyDateTriggerOptions{Value: "2026-12-17", Placeholder: "统计日期", Size: "md"})
	ra := cyDateTrigTestLayout(t, active)
	ra.pressed = true
	ra.Refresh()
	cyDateTrigTestAssertColor(t, "active pressed bg", ra.bg.FillColor, cyDateTrigTestInnerEdge)
	ra.pressed = false
	ra.Refresh()
	cyDateTrigTestAssertColor(t, "active released bg", ra.bg.FillColor, cyDateTrigTestPrimarySoft)

	// 读屏语义 = Placeholder + 当前 Value（或「未选择」）。
	if got := empty.AccessibilityLabel(); !strings.Contains(got, "统计日期") || !strings.Contains(got, "未选择") {
		t.Errorf("empty AccessibilityLabel = %q, want contains 统计日期 and 未选择", got)
	}
	if got := active.AccessibilityLabel(); !strings.Contains(got, "统计日期") || !strings.Contains(got, "2026-12-17") {
		t.Errorf("active AccessibilityLabel = %q, want contains 统计日期 and 2026-12-17", got)
	}
	if empty.AccessibilityRole() != fyne.AccessibleRoleButton {
		t.Errorf("AccessibilityRole = %q, want button", empty.AccessibilityRole())
	}
}
