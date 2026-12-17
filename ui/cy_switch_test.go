package ui

import (
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// ---------------- C27 CySwitch 测试辅助 ----------------

type cySwitchTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cySwitchTestTheme) Breakpoint() Breakpoint { return t.bp }

func cySwitchTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cySwitchTestTheme{Theme: test.Theme(), bp: bp})
}

func cySwitchTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cySwitchTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cySwitchTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cySwitchTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cySwitchTestLayout(t *testing.T, sw *CySwitch, size fyne.Size) *cySwitchRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(sw).(*cySwitchRenderer)
	if !ok {
		t.Fatalf("CySwitch renderer type = %T", test.WidgetRenderer(sw))
	}
	sw.Resize(size)
	r.Layout(size)
	return r
}

type cySwitchTestCases []struct {
	name    string
	bp      Breakpoint
	screen  fyne.Size
	compact bool
}

func cySwitchTestBothBreakpoints() cySwitchTestCases {
	return cySwitchTestCases{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	}
}

var (
	cySwitchTestOffColor = color.NRGBA{R: 0xcb, G: 0xd5, B: 0xe1, A: 0xff}
	cySwitchTestThumb    = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// TC-C27-01：Checked=false, TrackWidth=46, TrackHeight=26：轨道 #cbd5e1、滑块直径 20 距左 3px；最小高 46。
func TestCySwitch_TC_C27_01(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			sw := NewCySwitch(CySwitchOptions{Checked: false, TrackWidth: 46, TrackHeight: 26})
			r := cySwitchTestLayout(t, sw, fyne.NewSize(200, 46))

			if sw.checked {
				t.Fatal("Checked = true, want false")
			}
			// 轨道 46×26，#cbd5e1，圆角 13，整行垂直居中 y=(46-26)/2=10。
			cySwitchTestApprox(t, "track width", r.track.Size().Width, 46)
			cySwitchTestApprox(t, "track height", r.track.Size().Height, 26)
			cySwitchTestApprox(t, "track x", r.track.Position().X, 0)
			cySwitchTestApprox(t, "track y", r.track.Position().Y, 10)
			cySwitchTestApprox(t, "track corner radius", r.track.CornerRadius, 13)
			cySwitchTestAssertColor(t, "track off color", r.track.FillColor, cySwitchTestOffColor)

			// 滑块直径 26-6=20，距轨道左 3px、垂直居中于轨道内（y=10+3=13）。
			cySwitchTestApprox(t, "thumb diameter", sw.thumbDiameter(), 20)
			cySwitchTestApprox(t, "thumb width", r.thumb.Size().Width, 20)
			cySwitchTestApprox(t, "thumb height", r.thumb.Size().Height, 20)
			cySwitchTestApprox(t, "thumb x", r.thumb.Position().X, 3)
			cySwitchTestApprox(t, "thumb y", r.thumb.Position().Y, 13)
			cySwitchTestAssertColor(t, "thumb color", r.thumb.FillColor, cySwitchTestThumb)

			// 整体最小高 46；无 Label 时宽 = TrackWidth，标签隐藏。
			cySwitchTestApprox(t, "MinSize height", r.MinSize().Height, 46)
			cySwitchTestApprox(t, "MinSize width", r.MinSize().Width, 46)
			if r.label.Visible() {
				t.Error("label should be hidden when Label empty")
			}
		})
	}
}

// TC-C27-02：Checked=true：轨道 primary、滑块居右（距右 3px）。
func TestCySwitch_TC_C27_02(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			sw := NewCySwitch(CySwitchOptions{Checked: true, TrackWidth: 46, TrackHeight: 26})
			r := cySwitchTestLayout(t, sw, fyne.NewSize(200, 46))

			cySwitchTestAssertColor(t, "track on color", r.track.FillColor, cySwitchTestNRGBA(TokenColor(Primary)))
			// 滑块 X = 46 - 3 - 20 = 23，右缘距轨道右 3px。
			cySwitchTestApprox(t, "thumb x", r.thumb.Position().X, 23)
			cySwitchTestApprox(t, "thumb right inset", 46-(r.thumb.Position().X+r.thumb.Size().Width), 3)
			cySwitchTestApprox(t, "thumb y", r.thumb.Position().Y, 13)
			cySwitchTestApprox(t, "thumb diameter", r.thumb.Size().Width, 20)
			cySwitchTestAssertColor(t, "thumb color on", r.thumb.FillColor, cySwitchTestThumb)
		})
	}
}

// TC-C27-03：Checked=false, Animate=false，点击整行（含文字）：Checked 变 true、立即切换视觉、OnChanged(true) 一次。
func TestCySwitch_TC_C27_03(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			var calls []bool
			sw := NewCySwitch(CySwitchOptions{
				Checked:    false,
				Label:      "自动同步",
				TrackWidth: 46, TrackHeight: 26,
				Animate:   false,
				OnChanged: func(b bool) { calls = append(calls, b) },
			})
			r := cySwitchTestLayout(t, sw, fyne.NewSize(240, 46))
			w := test.NewTempWindow(t, sw)
			w.Resize(fyne.NewSize(800, 600))

			// 点击文字区（x = 46+10+8 在说明文上），整行均可点。
			test.TapAt(sw, fyne.NewPos(46+10+8, 20))

			if !sw.checked {
				t.Fatal("Checked = false after tap, want true")
			}
			if len(calls) != 1 || calls[0] != true {
				t.Fatalf("OnChanged calls = %v, want [true] once", calls)
			}
			if sw.anim != nil {
				t.Error("Animate=false should not create animation")
			}
			cySwitchTestApprox(t, "thumb x after tap", r.thumb.Position().X, 23)
			cySwitchTestAssertColor(t, "track color after tap", r.track.FillColor, cySwitchTestNRGBA(TokenColor(Primary)))
			cySwitchTestAssertColor(t, "thumb color after tap", r.thumb.FillColor, cySwitchTestThumb)

			// 行内任意位置（轨道左侧）同样可点，立即切回关闭态。
			test.TapAt(sw, fyne.NewPos(5, 40))
			if sw.checked {
				t.Fatal("Checked = true after second tap, want false")
			}
			if len(calls) != 2 || calls[1] != false {
				t.Fatalf("OnChanged calls = %v, want [true false]", calls)
			}
			cySwitchTestApprox(t, "thumb x after second tap", r.thumb.Position().X, 3)
			cySwitchTestAssertColor(t, "track color after second tap", r.track.FillColor, cySwitchTestOffColor)
		})
	}
}

// TC-C27-04：Checked=false, Animate=true：回调立即触发一次；滑块约 180ms 内移动到右端；
// 期间再次点击以新目标重新启动动画且不叠加。
func TestCySwitch_TC_C27_04(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			var calls []bool
			sw := NewCySwitch(CySwitchOptions{
				Checked:    false,
				Label:      "自动同步",
				TrackWidth: 46, TrackHeight: 26,
				Animate:   true,
				OnChanged: func(b bool) { calls = append(calls, b) },
			})
			r := cySwitchTestLayout(t, sw, fyne.NewSize(240, 46))
			w := test.NewTempWindow(t, sw)
			w.Resize(fyne.NewSize(800, 600))

			test.TapAt(sw, fyne.NewPos(70, 20))

			// 回调在点击时同步触发一次。
			if len(calls) != 1 || calls[0] != true {
				t.Fatalf("OnChanged calls = %v, want [true] once", calls)
			}
			if !sw.checked {
				t.Fatal("Checked should flip immediately to true")
			}
			anim1 := sw.anim
			if anim1 == nil {
				t.Fatal("Animate=true should register an animation")
			}
			if anim1.Duration != 180*time.Millisecond {
				t.Errorf("animation duration = %v, want 180ms", anim1.Duration)
			}
			// 测试驱动立即推进到终点 1.0。
			cySwitchTestApprox(t, "thumb x at animation end", sw.thumbX, 23)
			cySwitchTestApprox(t, "renderer thumb x at end", r.thumb.Position().X, 23)

			// 逐帧校验：p=0.5 时滑块位于中点 (3+23)/2=13。
			anim1.Tick(0.5)
			cySwitchTestApprox(t, "thumb x mid animation", sw.thumbX, 13)
			cySwitchTestApprox(t, "renderer thumb x mid animation", r.thumb.Position().X, 13)

			// 动画期间再次点击：目标翻转回 false，从当前位置（中点）重新启动新动画。
			test.TapAt(sw, fyne.NewPos(70, 20))
			if len(calls) != 2 || calls[1] != false {
				t.Fatalf("OnChanged calls after second tap = %v, want [true false]", calls)
			}
			if sw.checked {
				t.Fatal("Checked should flip back to false")
			}
			anim2 := sw.anim
			if anim2 == nil {
				t.Fatal("second animation should be registered")
			}
			if anim2 == anim1 {
				t.Error("second tap should replace the animation instance, not reuse it")
			}
			if anim2.Duration != 180*time.Millisecond {
				t.Errorf("second animation duration = %v, want 180ms", anim2.Duration)
			}
			// 只有一个当前动画指针（不叠加）：覆盖后再次 Tick 旧动画不会影响组件状态。
			cySwitchTestApprox(t, "thumb x after restart end", sw.thumbX, 3)
			anim1.Tick(1.0)
			if sw.thumbX != 3 {
				t.Errorf("stale animation mutated thumbX = %v, want 3 (no stacking)", sw.thumbX)
			}
			// 新动画从 13 → 3 插值：p=0.5 得 8。
			anim2.Tick(0.5)
			cySwitchTestApprox(t, "thumb x mid second animation", sw.thumbX, 8)
			cySwitchTestApprox(t, "renderer thumb x mid second animation", r.thumb.Position().X, 8)
			cySwitchTestAssertColor(t, "track color while closing", r.track.FillColor, cySwitchTestOffColor)
		})
	}
}

// TC-C27-05：Checked=true 时 SetChecked(false)：静默变为关闭态，不触发 OnChanged。
func TestCySwitch_TC_C27_05(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			calls := 0
			sw := NewCySwitch(CySwitchOptions{
				Checked:    true,
				TrackWidth: 46, TrackHeight: 26,
				OnChanged: func(bool) { calls++ },
			})
			r := cySwitchTestLayout(t, sw, fyne.NewSize(200, 46))
			if r.thumb.Position().X != 23 {
				t.Fatalf("precondition thumb x = %v, want 23", r.thumb.Position().X)
			}

			sw.SetChecked(false)

			if sw.checked {
				t.Error("Checked = true after SetChecked(false), want false")
			}
			if calls != 0 {
				t.Errorf("OnChanged calls = %d, want 0", calls)
			}
			cySwitchTestApprox(t, "thumb x", r.thumb.Position().X, 3)
			cySwitchTestAssertColor(t, "track color", r.track.FillColor, cySwitchTestOffColor)

			// 值相同不重绘、不回调、不产生动画。
			sw.SetChecked(false)
			if calls != 0 || sw.anim != nil {
				t.Errorf("no-op SetChecked changed state: calls=%d anim=%v", calls, sw.anim)
			}

			// 动画进行中被 SetChecked 打断：静默落到目标、取消动画、不回调。
			sw2 := NewCySwitch(CySwitchOptions{
				Checked:    false,
				TrackWidth: 46, TrackHeight: 26,
				Animate:   true,
				OnChanged: func(bool) { calls++ },
			})
			r2 := cySwitchTestLayout(t, sw2, fyne.NewSize(200, 46))
			w := test.NewTempWindow(t, sw2)
			w.Resize(fyne.NewSize(800, 600))
			test.TapAt(sw2, fyne.NewPos(10, 20))
			if sw2.anim == nil {
				t.Fatal("precondition: animation should be running")
			}
			sw2.SetChecked(false)
			if sw2.checked {
				t.Error("SetChecked(false) during animation should set Checked false")
			}
			if sw2.anim != nil {
				t.Error("SetChecked should cancel active animation")
			}
			if calls != 1 {
				t.Errorf("OnChanged calls = %d, want 1 (only tap)", calls)
			}
			cySwitchTestApprox(t, "thumb x after interrupt", r2.thumb.Position().X, 3)
		})
	}
}

// TC-C27-06：Disabled=true 时点击整行：状态不变、不触发 OnChanged。
func TestCySwitch_TC_C27_06(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			calls := 0
			sw := NewCySwitch(CySwitchOptions{
				Checked:    false,
				Label:      "自动同步",
				TrackWidth: 46, TrackHeight: 26,
				Disabled:  true,
				OnChanged: func(bool) { calls++ },
			})
			r := cySwitchTestLayout(t, sw, fyne.NewSize(240, 46))
			w := test.NewTempWindow(t, sw)
			w.Resize(fyne.NewSize(800, 600))

			test.TapAt(sw, fyne.NewPos(20, 20))
			test.TapAt(sw, fyne.NewPos(80, 20))

			if sw.checked {
				t.Error("Checked changed while disabled")
			}
			if calls != 0 {
				t.Errorf("OnChanged calls = %d, want 0", calls)
			}
			cySwitchTestApprox(t, "thumb x", r.thumb.Position().X, 3)
			cySwitchTestAssertColor(t, "track color", r.track.FillColor, cySwitchTestOffColor)
			if sw.anim != nil {
				t.Error("disabled tap should not start animation")
			}
		})
	}
}

// TC-C27-07：TrackWidth=20、TrackHeight=50：钳制为 40 / 32 并保证滑块直径为正，不 panic。
func TestCySwitch_TC_C27_07(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			sw := NewCySwitch(CySwitchOptions{TrackWidth: 20, TrackHeight: 50})
			cySwitchTestApprox(t, "clamped TrackWidth", sw.trackWidth, 40)
			cySwitchTestApprox(t, "clamped TrackHeight", sw.trackHeight, 32)
			if d := sw.thumbDiameter(); d <= 0 {
				t.Fatalf("thumb diameter = %v, want > 0", d)
			}
			r := cySwitchTestLayout(t, sw, fyne.NewSize(200, 46))
			cySwitchTestApprox(t, "track width", r.track.Size().Width, 40)
			cySwitchTestApprox(t, "track height", r.track.Size().Height, 32)
			cySwitchTestApprox(t, "thumb diameter", r.thumb.Size().Width, 26)
			cySwitchTestApprox(t, "track y", r.track.Position().Y, (46-32)/2)

			// 开启态右侧位置仍在轨道内（距右 3px），直径为正。
			sw2 := NewCySwitch(CySwitchOptions{Checked: true, TrackWidth: 20, TrackHeight: 50})
			r2 := cySwitchTestLayout(t, sw2, fyne.NewSize(200, 46))
			cySwitchTestApprox(t, "on thumb diameter", r2.thumb.Size().Width, 26)
			cySwitchTestApprox(t, "on thumb x", r2.thumb.Position().X, 11)
			cySwitchTestApprox(t, "on thumb right inset", 40-(r2.thumb.Position().X+r2.thumb.Size().Width), 3)

			// 上界钳制：TrackWidth 100→60，TrackHeight 10→22，零值回退 46/26。
			high := NewCySwitch(CySwitchOptions{TrackWidth: 100, TrackHeight: 10})
			cySwitchTestApprox(t, "high TrackWidth", high.trackWidth, 60)
			cySwitchTestApprox(t, "high TrackHeight", high.trackHeight, 22)
			def := NewCySwitch(CySwitchOptions{})
			cySwitchTestApprox(t, "default TrackWidth", def.trackWidth, 46)
			cySwitchTestApprox(t, "default TrackHeight", def.trackHeight, 26)
		})
	}
}

// TC-C27-08：作为 CyField 放入 C29：FieldKey() 返回 Key（默认 autoSync）；Validate() 返回 nil。
func TestCySwitch_TC_C27_08(t *testing.T) {
	for _, tc := range cySwitchTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySwitchTestUseBreakpoint(t, tc.bp)

			sw := NewCySwitch(CySwitchOptions{Label: "自动同步", Checked: true})
			var field CyField = sw
			if got := field.FieldKey(); got != "autoSync" {
				t.Errorf("FieldKey() = %q, want autoSync", got)
			}
			if err := field.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
			if field.CanvasObject() != fyne.CanvasObject(sw) {
				t.Error("CanvasObject() should return sw itself")
			}
			field.SetError("不应出现")
			field.ClearError()
			if sw.checked != true {
				t.Error("SetError/ClearError should not mutate Checked")
			}

			explicit := NewCySwitch(CySwitchOptions{Key: "autoSyncSetting"})
			if got := explicit.FieldKey(); got != "autoSyncSetting" {
				t.Errorf("explicit FieldKey() = %q, want autoSyncSetting", got)
			}

			// 放入 C29 表单：Validate 通过、Submit 调用 OnSubmit。
			submitted := 0
			form := NewCyForm(CyFormOptions{
				Fields:   []FormField{{Field: sw, Wide: false}},
				OnSubmit: func() { submitted++ },
			})
			r := test.WidgetRenderer(form).(*cyFormRenderer)
			form.Resize(fyne.NewSize(360, 120))
			r.Layout(fyne.NewSize(360, 120))
			if !form.Validate() {
				t.Error("CyForm.Validate() with CySwitch = false, want true")
			}
			form.Submit()
			if submitted != 1 {
				t.Errorf("OnSubmit calls = %d, want 1", submitted)
			}
		})
	}
}

// 额外核对：Label 13px text2、距轨道 10px、垂直居中；_ fyne.Tappable 契约可用。
func TestCySwitch_Extra_LabelStyle(t *testing.T) {
	test.NewTempApp(t)
	cySwitchTestUseBreakpoint(t, BPCompact)

	sw := NewCySwitch(CySwitchOptions{Label: "自动同步", TrackWidth: 46, TrackHeight: 26})
	r := cySwitchTestLayout(t, sw, fyne.NewSize(240, 46))

	if !r.label.Visible() {
		t.Fatal("label should be visible when Label set")
	}
	if r.label.Text != "自动同步" {
		t.Errorf("label text = %q, want 自动同步", r.label.Text)
	}
	cySwitchTestApprox(t, "label font size", r.label.TextSize, 13)
	cySwitchTestAssertColor(t, "label color", r.label.Color, cySwitchTestNRGBA(TokenColor(Text2)))
	cySwitchTestApprox(t, "label x", r.label.Position().X, 46+10)
	m := fyne.MeasureText("自动同步", 13, fyne.TextStyle{})
	cySwitchTestApprox(t, "label y", r.label.Position().Y, (46-m.Height)/2)
	cySwitchTestApprox(t, "MinSize width with label", r.MinSize().Width, 46+10+m.Width)
	cySwitchTestApprox(t, "MinSize height with label", r.MinSize().Height, 46)
	var _ fyne.Tappable = sw
}
