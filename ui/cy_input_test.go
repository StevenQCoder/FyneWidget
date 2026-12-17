package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// ---------------- C25 CyInput 测试辅助 ----------------

type cyInputTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyInputTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyInputTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyInputTestTheme{Theme: test.Theme(), bp: bp})
}

func cyInputTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyInputTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyInputTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyInputTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyInputTestLayout(t *testing.T, in *CyInput, size fyne.Size) *cyInputRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(in).(*cyInputRenderer)
	if !ok {
		t.Fatalf("CyInput renderer type = %T", test.WidgetRenderer(in))
	}
	in.Resize(size)
	r.Layout(size)
	return r
}

func cyInputTestDecorRenderer(t *testing.T, in *CyInput) *cyInputDecorRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(in.decor).(*cyInputDecorRenderer)
	if !ok {
		t.Fatalf("cyInputDecor renderer type = %T", test.WidgetRenderer(in.decor))
	}
	return r
}

type cyInputTestCases []struct {
	name    string
	bp      Breakpoint
	screen  fyne.Size
	compact bool
}

func cyInputTestBothBreakpoints() cyInputTestCases {
	return cyInputTestCases{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	}
}

var (
	cyInputTestFocusGlow = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0x1c}
	cyInputTestErrorGlow = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0x17}
	cyInputTestDisabled  = color.NRGBA{R: 0xf6, G: 0xf7, B: 0xf9, A: 0xff}
	cyInputTestDisText   = color.NRGBA{R: 0xb6, G: 0xc0, B: 0xcc, A: 0xff}
)

// TC-C25-01：标签 13px 粗后跟红色 *；输入框高 46、圆角 8；标签行与输入框间距 7。
func TestCyInput_TC_C25_01(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{
				Label:     "任务地址",
				Required:  true,
				MinHeight: 46,
				Radius:    8,
			})
			const width float32 = 420
			r := cyInputTestLayout(t, in, fyne.NewSize(width, cyInputGlowMargin))

			// 标签：13px 粗、text 令牌色。
			if r.labelText.Text != "任务地址" {
				t.Errorf("label text = %q, want %q", r.labelText.Text, "任务地址")
			}
			cyInputTestApprox(t, "label font size", r.labelText.TextSize, 13)
			if !r.labelText.TextStyle.Bold {
				t.Error("label should be bold")
			}
			cyInputTestAssertColor(t, "label color", r.labelText.Color, cyInputTestNRGBA(TokenColor(Text)))
			if !r.labelText.Visible() {
				t.Error("label should be visible")
			}

			// 必填星号：紧跟标签之后的红色 *，同为 13px 粗。
			if r.requiredText.Text != "*" {
				t.Errorf("required mark text = %q, want *", r.requiredText.Text)
			}
			if !r.requiredText.Visible() {
				t.Error("required mark should be visible")
			}
			cyInputTestApprox(t, "required mark font size", r.requiredText.TextSize, 13)
			if !r.requiredText.TextStyle.Bold {
				t.Error("required mark should be bold")
			}
			cyInputTestAssertColor(t, "required mark color", r.requiredText.Color, cyInputTestNRGBA(TokenColor(StatusBlocked)))
			labelW := fyne.MeasureText("任务地址", 13, fyne.TextStyle{Bold: true}).Width
			cyInputTestApprox(t, "label width", r.labelText.Size().Width, labelW)
			cyInputTestApprox(t, "required mark x", r.requiredText.Position().X, r.labelText.Position().X+labelW+2)
			cyInputTestApprox(t, "required mark y", r.requiredText.Position().Y, 0)

			// 标签行高 20、间距 7，输入框高 46。
			cyInputTestApprox(t, "label row height", r.labelHeight, 20)
			cyInputTestApprox(t, "frame top", r.frameTop, 27)
			cyInputTestApprox(t, "frame height", r.frameH, 46)
			cyInputTestApprox(t, "decor y", in.decor.Position().Y, 27)
			cyInputTestApprox(t, "decor height", in.decor.Size().Height, 46)

			// 圆角 8 + 1px borderStrong 描边 + surface 底。
			dr := cyInputTestDecorRenderer(t, in)
			cyInputTestApprox(t, "frame corner radius", in.decor.radius, 8)
			cyInputTestApprox(t, "frame rect radius", dr.frame.CornerRadius, 8)
			cyInputTestApprox(t, "frame stroke width", dr.frame.StrokeWidth, 1)
			cyInputTestAssertColor(t, "frame fill", dr.frame.FillColor, cyInputTestNRGBA(TokenColor(Surface)))
			cyInputTestAssertColor(t, "frame stroke", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(BorderStrong)))
			if dr.glow.Visible() {
				t.Error("glow should be hidden in normal state")
			}
			if got := in.decor.state(); got != cyInputStateNormal {
				t.Errorf("decor state = %v, want normal", got)
			}

			// 预留 3px 光晕外边距：框宽 = 可用宽 - 6。
			cyInputTestApprox(t, "frame x", r.frameX, 3)
			cyInputTestApprox(t, "frame width", r.frameW, width-6)
			cyInputTestApprox(t, "decor width", in.decor.Size().Width, width-6)
		})
	}
}

// TC-C25-02：未聚焦 → 点击进入聚焦：边变 primary 并出现 3px 外圈聚焦环；失焦恢复 1px borderStrong。
func TestCyInput_TC_C25_02(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{Value: "192.168.1.20"})
			cyInputTestLayout(t, in, fyne.NewSize(360, cyInputGlowMargin+cyInputDefaultMinHeight+cyInputGlowMargin))
			w := test.NewTempWindow(t, in)
			dr := cyInputTestDecorRenderer(t, in)

			if w.Canvas().Focused() != nil {
				t.Fatalf("precondition focused = %v, want nil", w.Canvas().Focused())
			}
			if got := in.decor.state(); got != cyInputStateNormal {
				t.Fatalf("initial decor state = %v, want normal", got)
			}

			// 点击进入：画布焦点落到内部 Entry。
			w.Canvas().Focus(in.entry)
			if got := in.decor.state(); got != cyInputStateFocused {
				t.Fatalf("focused decor state = %v, want focused", got)
			}
			cyInputTestApprox(t, "focused frame stroke width", dr.frame.StrokeWidth, 1)
			cyInputTestAssertColor(t, "focused frame stroke", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(Primary)))
			if !dr.glow.Visible() {
				t.Fatal("focus glow should be visible")
			}
			cyInputTestAssertColor(t, "focus glow color", dr.glow.FillColor, cyInputTestFocusGlow)
			// 外圈 3px：光晕覆盖框外各 3px。
			cyInputTestApprox(t, "focus glow x", dr.glow.Position().X, -3)
			cyInputTestApprox(t, "focus glow y", dr.glow.Position().Y, -3)
			cyInputTestApprox(t, "focus glow width", dr.glow.Size().Width, in.decor.Size().Width+6)
			cyInputTestApprox(t, "focus glow height", dr.glow.Size().Height, in.decor.Size().Height+6)
			cyInputTestApprox(t, "focus glow radius", dr.glow.CornerRadius, in.decor.radius+3)

			// 失焦恢复 1px borderStrong。
			w.Canvas().Unfocus()
			if got := in.decor.state(); got != cyInputStateNormal {
				t.Fatalf("after unfocus state = %v, want normal", got)
			}
			cyInputTestApprox(t, "unfocused frame stroke width", dr.frame.StrokeWidth, 1)
			cyInputTestAssertColor(t, "unfocused frame stroke", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(BorderStrong)))
			if dr.glow.Visible() {
				t.Error("focus glow should be hidden after unfocus")
			}
		})
	}
}

// TC-C25-03：已聚焦时 SetError：边变 blocked、外圈错误环、框下 6px 红色错误行（错误优先于聚焦）；
// ClearError() 后恢复聚焦态。
func TestCyInput_TC_C25_03(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{Value: "abc"})
			r := cyInputTestLayout(t, in, fyne.NewSize(360, 72))
			w := test.NewTempWindow(t, in)
			w.Canvas().Focus(in.entry)
			dr := cyInputTestDecorRenderer(t, in)

			in.SetError("地址格式无效")

			if got := in.decor.state(); got != cyInputStateError {
				t.Fatalf("decor state = %v, want error (priority over focus)", got)
			}
			cyInputTestAssertColor(t, "error frame stroke", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(StatusBlocked)))
			cyInputTestApprox(t, "error frame stroke width", dr.frame.StrokeWidth, 1)
			if !dr.glow.Visible() {
				t.Fatal("error glow should be visible")
			}
			cyInputTestAssertColor(t, "error glow color", dr.glow.FillColor, cyInputTestErrorGlow)
			cyInputTestApprox(t, "error glow x", dr.glow.Position().X, -3)
			cyInputTestApprox(t, "error glow y", dr.glow.Position().Y, -3)

			r.Layout(fyne.NewSize(360, 72))
			if !r.errorText.Visible() {
				t.Fatal("error line should be visible")
			}
			if r.errorText.Text != "地址格式无效" {
				t.Errorf("error text = %q, want 地址格式无效", r.errorText.Text)
			}
			cyInputTestApprox(t, "error font size", r.errorText.TextSize, 12.5)
			cyInputTestAssertColor(t, "error text color", r.errorText.Color, cyInputTestNRGBA(TokenColor(StatusBlocked)))
			// 错误行距输入框 6px。
			frameBottom := r.frameTop + r.frameH
			cyInputTestApprox(t, "error top gap", r.errorTop, frameBottom+6)
			cyInputTestApprox(t, "error text y", r.errorText.Position().Y, frameBottom+6)
			cyInputTestApprox(t, "error text x", r.errorText.Position().X, r.frameX)
			if r.errorText.Size().Width <= 0 || r.errorText.Size().Height <= 0 {
				t.Errorf("error text size = %v, want positive", r.errorText.Size())
			}

			// ClearError 后恢复聚焦态（画布焦点仍在 Entry）。
			in.ClearError()
			if got := in.decor.state(); got != cyInputStateFocused {
				t.Fatalf("after ClearError state = %v, want focused", got)
			}
			cyInputTestAssertColor(t, "restored frame stroke", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(Primary)))
			cyInputTestAssertColor(t, "restored glow color", dr.glow.FillColor, cyInputTestFocusGlow)
			if r.errorText.Visible() {
				t.Error("error line should be hidden after ClearError")
			}
			r.Layout(fyne.NewSize(360, 72))
			cyInputTestApprox(t, "error height after clear", r.errorHeight, 0)
		})
	}
}

// TC-C25-04：错误态下再键入任意字符，默认自动清除错误：错误行消失、描边恢复。
func TestCyInput_TC_C25_04(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			var changed []string
			in := NewCyInput(CyInputOptions{
				Value:     "http://old",
				OnChanged: func(v string) { changed = append(changed, v) },
			})
			r := cyInputTestLayout(t, in, fyne.NewSize(360, 72))
			w := test.NewTempWindow(t, in)
			w.Canvas().Focus(in.entry)
			dr := cyInputTestDecorRenderer(t, in)

			in.SetError("地址格式无效")
			if !r.errorText.Visible() {
				t.Fatal("precondition: error line should be visible")
			}

			// 再键入任意字符。
			test.Type(in.entry, "x")

			if in.errorMsg != "" {
				t.Errorf("errorMsg after typing = %q, want empty", in.errorMsg)
			}
			if !strings.HasPrefix(in.Value(), "x") {
				t.Errorf("Value() after typing = %q, want prefix x", in.Value())
			}
			r.Layout(fyne.NewSize(360, 72))
			if r.errorText.Visible() {
				t.Error("error line should disappear after typing")
			}
			cyInputTestApprox(t, "error height after typing", r.errorHeight, 0)
			if got := in.decor.state(); got != cyInputStateFocused {
				t.Fatalf("decor state after typing = %v, want focused", got)
			}
			cyInputTestAssertColor(t, "frame stroke after typing", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(Primary)))
			if len(changed) == 0 || !strings.HasPrefix(changed[len(changed)-1], "x") {
				t.Errorf("OnChanged calls = %v, want last value starting with x", changed)
			}
		})
	}
}

// TC-C25-05：必填空值（含纯空白）Validate 返回「请填写任务地址」。
func TestCyInput_TC_C25_05(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{
				Key:      "taskUrl",
				Label:    "任务地址",
				Required: true,
				Value:    "  ",
			})
			err := in.Validate()
			if err == nil {
				t.Fatal("Validate() = nil, want error")
			}
			if err.Error() != "请填写任务地址" {
				t.Errorf("Validate() error = %q, want 请填写任务地址", err.Error())
			}
			if in.FieldKey() != "taskUrl" {
				t.Errorf("FieldKey() = %q, want taskUrl", in.FieldKey())
			}
			if in.CanvasObject() != fyne.CanvasObject(in) {
				t.Error("CanvasObject() should return the input itself")
			}

			in.SetValue("https://print.local")
			if err := in.Validate(); err != nil {
				t.Errorf("Validate() with value = %v, want nil", err)
			}
		})
	}
}

// TC-C25-06：Kind=number 非数字返回「请输入有效数字」，合法数字返回 nil；Min/Max 仅正数生效。
func TestCyInput_TC_C25_06(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{Kind: "number", Value: "abc"})
			err := in.Validate()
			if err == nil || err.Error() != "请输入有效数字" {
				t.Fatalf("Validate(abc) = %v, want 请输入有效数字", err)
			}

			in.SetValue("30")
			if err := in.Validate(); err != nil {
				t.Errorf("Validate(30) = %v, want nil", err)
			}

			// 非必填空值 number 视为使用默认值，不报错。
			in.SetValue("")
			if err := in.Validate(); err != nil {
				t.Errorf("Validate(empty optional number) = %v, want nil", err)
			}

			// Min/Max 默认 0 不限制；>0 时分别作为下限/上限。
			unbounded := NewCyInput(CyInputOptions{Kind: "number", Value: "-5"})
			if err := unbounded.Validate(); err != nil {
				t.Errorf("default Min/Max should not restrict, got %v", err)
			}
			ranged := NewCyInput(CyInputOptions{Kind: "number", Min: 1, Max: 60, Value: "0"})
			if err := ranged.Validate(); err == nil {
				t.Error("Value 0 with Min 1 should fail")
			}
			ranged.SetValue("61")
			if err := ranged.Validate(); err == nil {
				t.Error("Value 61 with Max 60 should fail")
			}
			ranged.SetValue("30")
			if err := ranged.Validate(); err != nil {
				t.Errorf("Value 30 within range = %v, want nil", err)
			}

			// ValidateFn 在数值校验通过后生效。
			fn := NewCyInput(CyInputOptions{
				Value:      "12",
				ValidateFn: func(v string) error { return &cyInputTestErr{msg: "自定义错误"} },
			})
			if err := fn.Validate(); err == nil || err.Error() != "自定义错误" {
				t.Errorf("ValidateFn error = %v, want 自定义错误", err)
			}
		})
	}
}

type cyInputTestErr struct{ msg string }

func (e *cyInputTestErr) Error() string { return e.msg }

// TC-C25-07：SetValue 同步写入 Entry，不触发 OnChanged，不重建 Entry，焦点与光标状态保留。
func TestCyInput_TC_C25_07(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			changed := 0
			in := NewCyInput(CyInputOptions{
				Value:     "旧",
				OnChanged: func(string) { changed++ },
			})
			cyInputTestLayout(t, in, fyne.NewSize(300, 60))
			w := test.NewTempWindow(t, in)
			w.Canvas().Focus(in.entry)
			entryBefore := in.entry
			if got := in.decor.state(); got != cyInputStateFocused {
				t.Fatalf("precondition decor state = %v, want focused", got)
			}

			in.SetValue("新")

			if in.entry != entryBefore {
				t.Error("SetValue should not rebuild the Entry instance")
			}
			if changed != 0 {
				t.Errorf("OnChanged called %d times by SetValue, want 0", changed)
			}
			if in.Value() != "新" || in.entry.Text != "新" {
				t.Errorf("Value() = %q, Entry.Text = %q, want 新", in.Value(), in.entry.Text)
			}
			if w.Canvas().Focused() != fyne.Focusable(in.entry) {
				t.Error("focus should remain on the Entry after SetValue")
			}
			if got := in.decor.state(); got != cyInputStateFocused {
				t.Errorf("decor state after SetValue = %v, want focused", got)
			}
			// 光标状态保留：Entry 仍持有焦点渲染并继续接受键入。
			test.Type(in.entry, "!")
			if in.Value() != "!新" {
				t.Errorf("Value() after typing = %q, want !新", in.Value())
			}
			if changed != 1 {
				t.Errorf("OnChanged calls after typing = %d, want 1", changed)
			}
		})
	}
}

// TC-C25-08：SetDisabled(true) 底变 #f6f7f9、文字色 #b6c0cc（图标），键入无效；SetDisabled(false) 恢复。
func TestCyInput_TC_C25_08(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{
				Value:      "keep",
				PrefixIcon: "link",
				Disabled:   false,
			})
			r := cyInputTestLayout(t, in, fyne.NewSize(320, 60))
			w := test.NewTempWindow(t, in)
			w.Canvas().Focus(in.entry)
			dr := cyInputTestDecorRenderer(t, in)
			_ = r

			in.SetDisabled(true)

			if got := in.decor.state(); got != cyInputStateDisabled {
				t.Fatalf("decor state = %v, want disabled", got)
			}
			cyInputTestAssertColor(t, "disabled fill", dr.frame.FillColor, cyInputTestDisabled)
			cyInputTestAssertColor(t, "disabled stroke", dr.frame.StrokeColor, cyInputTestNRGBA(TokenColor(BorderStrong)))
			if dr.glow.Visible() {
				t.Error("disabled should not show glow")
			}
			if !in.entry.Disabled() {
				t.Error("Entry should be disabled")
			}
			if in.decor.icon == nil {
				t.Fatal("prefix icon should exist")
			}
			cyInputTestAssertColor(t, "disabled icon color", in.decor.icon.color, cyInputTestDisText)

			// 键入无效：文本与回调均不变。
			before := in.Value()
			changed := 0
			in.onChanged = func(string) { changed++ }
			test.Type(in.entry, "zzz")
			if in.Value() != before {
				t.Errorf("Value() after typing while disabled = %q, want %q", in.Value(), before)
			}
			if changed != 0 {
				t.Errorf("OnChanged called %d times while disabled, want 0", changed)
			}

			in.SetDisabled(false)
			if got := in.decor.state(); got != cyInputStateFocused {
				t.Errorf("decor state after re-enable = %v, want focused", got)
			}
			if in.entry.Disabled() {
				t.Error("Entry should be enabled after SetDisabled(false)")
			}
			cyInputTestAssertColor(t, "re-enabled fill", dr.frame.FillColor, cyInputTestNRGBA(TokenColor(Surface)))
			cyInputTestAssertColor(t, "re-enabled icon color", in.decor.icon.color, cyInputTestNRGBA(TokenColor(Text3)))
			test.Type(in.entry, "z")
			if in.Value() != "z"+before {
				t.Errorf("Value() after re-enable typing = %q, want %q", in.Value(), "z"+before)
			}
			if changed != 1 {
				t.Errorf("OnChanged calls after re-enable typing = %d, want 1", changed)
			}
		})
	}
}

// TC-C25-09：Kind=password 文本以掩码显示，Value() 仍返回明文。
func TestCyInput_TC_C25_09(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{Kind: "password", Value: "secret"})
			r := cyInputTestLayout(t, in, fyne.NewSize(300, 60))

			if !in.entry.Password {
				t.Error("Entry.Password = false, want true (masked display)")
			}
			if in.Value() != "secret" {
				t.Errorf("Value() = %q, want plaintext secret", in.Value())
			}
			if in.entry.Text != "secret" {
				t.Errorf("Entry.Text = %q, want secret", in.entry.Text)
			}
			if in.kind != "password" {
				t.Errorf("kind = %q, want password", in.kind)
			}
			_ = r
			// 掩码渲染不改变组件高度等外框约束。
			dr := cyInputTestDecorRenderer(t, in)
			cyInputTestApprox(t, "password frame height", dr.frame.Size().Height, 46)
		})
	}
}

// TC-C25-10：PrefixIcon=search、MinHeight 44、Radius 9：左侧图标区 38px、文本区自 38px 起；高 44、圆角 9。
func TestCyInput_TC_C25_10(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			in := NewCyInput(CyInputOptions{
				PrefixIcon: "search",
				MinHeight:  44,
				Radius:     9,
			})
			const width float32 = 420
			r := cyInputTestLayout(t, in, fyne.NewSize(width, 60))

			if in.decor.icon == nil {
				t.Fatal("prefix icon should be created")
			}
			if in.decor.icon.name != "search" {
				t.Errorf("icon name = %q, want search", in.decor.icon.name)
			}
			// 图标在装饰框内：左 12px、垂直居中，尺寸 18。
			cyInputTestApprox(t, "icon x", in.decor.icon.Position().X, 12)
			cyInputTestApprox(t, "icon y", in.decor.icon.Position().Y, (44-18)/2)
			cyInputTestApprox(t, "icon width", in.decor.icon.Size().Width, 18)
			cyInputTestApprox(t, "icon height", in.decor.icon.Size().Height, 18)

			// 文本区自 38px 起（12 + 18 + 8），右侧留 12px。
			decorW := width - 2*cyInputGlowMargin
			cyInputTestApprox(t, "entry x", in.entry.Position().X, 38)
			cyInputTestApprox(t, "entry y", in.entry.Position().Y, 0)
			cyInputTestApprox(t, "entry width", in.entry.Size().Width, decorW-38-12)
			cyInputTestApprox(t, "entry height", in.entry.Size().Height, 44)

			cyInputTestApprox(t, "frame height", r.frameH, 44)
			cyInputTestApprox(t, "decor height", in.decor.Size().Height, 44)
			dr := cyInputTestDecorRenderer(t, in)
			cyInputTestApprox(t, "frame radius", dr.frame.CornerRadius, 9)
			cyInputTestApprox(t, "frame height rect", dr.frame.Size().Height, 44)
		})
	}
}

// TC-C25-11：MinHeight 20/80、Radius 2/30 越界钳制为 38/54、6/12，不 panic。
func TestCyInput_TC_C25_11(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			low := NewCyInput(CyInputOptions{MinHeight: 20, Radius: 2})
			rLow := cyInputTestLayout(t, low, fyne.NewSize(300, 80))
			cyInputTestApprox(t, "low MinHeight", low.minHeight, 38)
			cyInputTestApprox(t, "low Radius", low.radius, 6)
			cyInputTestApprox(t, "low frame height", rLow.frameH, 38)
			cyInputTestApprox(t, "low frame radius", cyInputTestDecorRenderer(t, low).frame.CornerRadius, 6)

			high := NewCyInput(CyInputOptions{MinHeight: 80, Radius: 30})
			rHigh := cyInputTestLayout(t, high, fyne.NewSize(300, 100))
			cyInputTestApprox(t, "high MinHeight", high.minHeight, 54)
			cyInputTestApprox(t, "high Radius", high.radius, 12)
			cyInputTestApprox(t, "high frame height", rHigh.frameH, 54)
			cyInputTestApprox(t, "high frame radius", cyInputTestDecorRenderer(t, high).frame.CornerRadius, 12)

			// 未知 Kind / 未知 PrefixIcon 回退不 panic。
			fallback := NewCyInput(CyInputOptions{Kind: "weird", PrefixIcon: "no-such-icon", Value: "x"})
			cyInputTestLayout(t, fallback, fyne.NewSize(300, 80))
			if fallback.kind != "text" {
				t.Errorf("unknown Kind fallback = %q, want text", fallback.kind)
			}
			if fallback.decor.icon == nil || fallback.decor.icon.name != "info" {
				t.Error("unknown PrefixIcon should fall back to info")
			}
		})
	}
}

// TC-C25-12：输入框内回车触发 OnSubmitted(value) 一次，参数为当前文本。
func TestCyInput_TC_C25_12(t *testing.T) {
	for _, tc := range cyInputTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyInputTestUseBreakpoint(t, tc.bp)

			var submitted []string
			in := NewCyInput(CyInputOptions{
				Key:         "taskUrl",
				OnSubmitted: func(v string) { submitted = append(submitted, v) },
			})
			cyInputTestLayout(t, in, fyne.NewSize(360, 60))

			test.Type(in.entry, "http://192.168.1.9")
			in.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})

			if len(submitted) != 1 {
				t.Fatalf("OnSubmitted called %d times, want 1", len(submitted))
			}
			if submitted[0] != "http://192.168.1.9" {
				t.Errorf("OnSubmitted arg = %q, want http://192.168.1.9", submitted[0])
			}
			if in.Value() != submitted[0] {
				t.Errorf("Value() = %q, want %q", in.Value(), submitted[0])
			}
		})
	}
}

// 额外边界：OnSubmitted 为 nil 时回车安全忽略；无帮助/标签时最小尺寸含上下 3px 光晕边距。
func TestCyInput_Extra_EdgeCases(t *testing.T) {
	test.NewTempApp(t)
	cyInputTestUseBreakpoint(t, BPCompact)

	in := NewCyInput(CyInputOptions{})
	r := cyInputTestLayout(t, in, fyne.NewSize(300, 60))
	if r.labelText.Visible() {
		t.Error("empty label should be hidden")
	}
	if r.requiredText.Visible() {
		t.Error("required mark should be hidden when Label empty")
	}
	if r.helpText.Visible() {
		t.Error("empty help should be hidden")
	}
	if r.errorText.Visible() {
		t.Error("empty error should be hidden")
	}
	m := r.MinSize()
	cyInputTestApprox(t, "min height no label/help/error", m.Height, cyInputGlowMargin+46+cyInputGlowMargin)
	// 无窗口/无输入法回调时回车不 panic。
	in.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	// 帮助文本在框下 6px 显示。
	withHelp := NewCyInput(CyInputOptions{Help: "例如 http://192.168.1.20"})
	rh := cyInputTestLayout(t, withHelp, fyne.NewSize(360, 100))
	if !rh.helpText.Visible() {
		t.Fatal("help text should be visible")
	}
	cyInputTestApprox(t, "help font size", rh.helpText.TextSize, 12)
	cyInputTestAssertColor(t, "help color", rh.helpText.Color, cyInputTestNRGBA(TokenColor(Text3)))
	cyInputTestApprox(t, "help top gap", rh.helpTop, rh.frameTop+rh.frameH+cyInputHelpGap)
	// renderer 输出对象集合包含装饰框与文本行。
	objs := r.Objects()
	if len(objs) != 5 {
		t.Errorf("renderer objects len = %d, want 5", len(objs))
	}
}
