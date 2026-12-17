package ui

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func cyProgressBarTestRenderer(t *testing.T, b *CyProgressBar) *cyProgressBarRenderer {
	t.Helper()
	return test.WidgetRenderer(b).(*cyProgressBarRenderer)
}

func cyProgressBarTestLayout(t *testing.T, b *CyProgressBar, size fyne.Size) *cyProgressBarRenderer {
	t.Helper()
	r := cyProgressBarTestRenderer(t, b)
	b.Resize(size)
	r.Layout(size)
	return r
}

var (
	cyProgressBarTestTrack = color.NRGBA{R: 0xe8, G: 0xee, B: 0xf8, A: 0xff}
	cyProgressBarTestDone  = color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}
	cyProgressBarTestWarn  = color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
	cyProgressBarTestErr   = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
	cyProgressBarTestFrom  = color.NRGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff}
	cyProgressBarTestTo    = color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff}
)

// TC-C11-01：Value:64 / Max:100 / Tone:"primary" 布局后，填充长度为轨道宽的 64%，
// 渐变自 #3b82f6 至 #1d4ed8（水平方向），轨道 #e8eef8、高 8、圆角胶囊；两档分辨率各执行一次。
func TestCyProgressBar_TC_C11_01(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			bar := NewCyProgressBar(CyProgressBarOptions{
				Value: 64, Max: 100, Height: 8, Tone: "primary",
			})
			w := vp.width * 0.5
			r := cyProgressBarTestLayout(t, bar, fyne.NewSize(w, 8))

			// 轨道：高 8、圆角胶囊、默认 #e8eef8。
			cyDataTestAssertColor(t, "track", r.track.FillColor, cyProgressBarTestTrack)
			cyDataTestApprox(t, "track radius", r.track.CornerRadius, 4)
			cyDataTestApprox(t, "track width", r.track.Size().Width, w)
			cyDataTestApprox(t, "track height", r.track.Size().Height, 8)
			cyDataTestApprox(t, "track x", r.track.Position().X, 0)
			cyDataTestApprox(t, "track y", r.track.Position().Y, 0)

			// 填充：64% 宽度；primary 使用水平渐变 #3b82f6 → #1d4ed8。
			cyDataTestApprox(t, "ratio", r.ratio, 0.64)
			cyDataTestApprox(t, "fill width", r.fillW, w*0.64)
			if !r.grad.Visible() {
				t.Errorf("gradient should be visible for primary tone")
			}
			if r.fill.Visible() {
				t.Errorf("solid fill should be hidden for primary tone")
			}
			cyDataTestAssertColor(t, "gradient start", r.grad.StartColor, cyProgressBarTestFrom)
			cyDataTestAssertColor(t, "gradient end", r.grad.EndColor, cyProgressBarTestTo)
			if r.grad.Angle != 90 {
				t.Errorf("gradient angle = %v, want 90 (horizontal)", r.grad.Angle)
			}
			cyDataTestApprox(t, "gradient width", r.grad.Size().Width, w*0.64)
			cyDataTestApprox(t, "gradient height", r.grad.Size().Height, 8)
			cyDataTestApprox(t, "gradient x", r.grad.Position().X, 0)

			// MinSize：最小宽 20、高 = Height。
			min := bar.MinSize()
			cyDataTestApprox(t, "min width", min.Width, cyProgressMinWidth)
			cyDataTestApprox(t, "min height", min.Height, 8)
		})
	}
}

// TC-C11-02：Tone:"auto" 时 SetValue(59)/(60)/(79)/(80) 依次为 done(绿)/warn(琥珀)/warn(琥珀)/err(红)。
func TestCyProgressBar_TC_C11_02(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			bar := NewCyProgressBar(CyProgressBarOptions{Value: 0, Max: 100, Height: 8, Tone: "auto"})
			w := vp.width * 0.4
			r := cyProgressBarTestLayout(t, bar, fyne.NewSize(w, 8))

			steps := []struct {
				value float32
				token Token
				want  color.NRGBA
			}{
				{59, StatusDone, cyProgressBarTestDone},
				{60, StatusPriority, cyProgressBarTestWarn},
				{79, StatusPriority, cyProgressBarTestWarn},
				{80, StatusBlocked, cyProgressBarTestErr},
			}
			for _, step := range steps {
				bar.SetValue(step.value)
				r = cyProgressBarTestRenderer(t, bar)
				if r.grad.Visible() || !r.fill.Visible() {
					t.Errorf("value %v: auto tone should use solid fill (grad visible=%v fill visible=%v)", step.value, r.grad.Visible(), r.fill.Visible())
				}
				cyDataTestAssertColor(t, "auto fill", r.fill.FillColor, step.want)
				cyDataTestApprox(t, "auto ratio", r.ratio, step.value/100)
				cyDataTestApprox(t, "auto fill width", r.fillW, w*step.value/100)
				if got := bar.cyProgressAutoToken(); got != step.token {
					t.Errorf("value %v: auto token = %q, want %q", step.value, got, step.token)
				}
			}

			// 固定色调 done/warn/err 不受占比影响。
			for _, tc := range []struct {
				tone string
				want color.NRGBA
			}{
				{"done", cyProgressBarTestDone},
				{"warn", cyProgressBarTestWarn},
				{"err", cyProgressBarTestErr},
			} {
				fixed := NewCyProgressBar(CyProgressBarOptions{Value: 90, Max: 100, Tone: tc.tone})
				fr := cyProgressBarTestLayout(t, fixed, fyne.NewSize(w, 8))
				cyDataTestAssertColor(t, "fixed tone "+tc.tone, fr.fill.FillColor, tc.want)
			}
		})
	}
}

// TC-C11-03：Value:150 钳制为 100%（填满）；SetValue(-5) 钳制为 0%（填充宽 0、不可见），无 panic；
// Max<=0 按 100 处理。
func TestCyProgressBar_TC_C11_03(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			w := vp.width * 0.4

			bar := NewCyProgressBar(CyProgressBarOptions{Value: 150, Max: 100, Height: 8, Tone: "primary"})
			if bar.value != 100 {
				t.Fatalf("clamped value = %v, want 100", bar.value)
			}
			r := cyProgressBarTestLayout(t, bar, fyne.NewSize(w, 8))
			cyDataTestApprox(t, "full ratio", r.ratio, 1)
			cyDataTestApprox(t, "full fill width", r.fillW, w)
			cyDataTestApprox(t, "full fill width (layout)", r.fill.Size().Width, w)
			cyDataTestApprox(t, "full grad width", r.grad.Size().Width, w)
			if !r.grad.Visible() {
				t.Errorf("primary 100%% gradient should be visible")
			}

			bar.SetValue(-5)
			r = cyProgressBarTestRenderer(t, bar)
			if bar.value != 0 || bar.shown != 0 {
				t.Errorf("value after SetValue(-5) = %v shown=%v, want 0/0", bar.value, bar.shown)
			}
			cyDataTestApprox(t, "zero ratio", r.ratio, 0)
			cyDataTestApprox(t, "zero fill width", r.fillW, 0)
			if r.fill.Visible() {
				t.Errorf("fill should be hidden at value <= 0")
			}
			if r.grad.Visible() {
				t.Errorf("gradient should be hidden at value <= 0")
			}

			// 非 primary 在 0 时同样不可见。
			zeroAuto := NewCyProgressBar(CyProgressBarOptions{Value: 0, Max: 100, Tone: "auto"})
			zr := cyProgressBarTestLayout(t, zeroAuto, fyne.NewSize(w, 8))
			if zr.fill.Visible() || zr.grad.Visible() {
				t.Errorf("auto bar at 0 should not draw fill")
			}

			// Max <= 0 按 100 处理。
			for _, maxV := range []float32{0, -25} {
				def := NewCyProgressBar(CyProgressBarOptions{Value: 50, Max: maxV, Tone: "auto"})
				if def.max != 100 {
					t.Errorf("Max %v normalized to %v, want 100", maxV, def.max)
				}
				dr := cyProgressBarTestLayout(t, def, fyne.NewSize(w, 8))
				cyDataTestApprox(t, "default max ratio", dr.ratio, 0.5)
				cyDataTestApprox(t, "default max fill width", dr.fillW, w*0.5)
			}

			// NaN 输入不 panic，按 0 处理。
			nanBar := NewCyProgressBar(CyProgressBarOptions{Value: cyProgressBarTestNaN(), Max: 100, Tone: "done"})
			if nanBar.value != 0 {
				t.Errorf("NaN value normalized to %v, want 0", nanBar.value)
			}
			nanBar.SetValue(cyProgressBarTestNaN())
			if nanBar.value != 0 {
				t.Errorf("NaN SetValue normalized to %v, want 0", nanBar.value)
			}
		})
	}
}

// cyProgressBarTestNaN 返回 float32 NaN。
func cyProgressBarTestNaN() float32 {
	var zero float32
	return zero / zero
}

// TC-C11-04：Animate:false 立即重绘到新值、不创建动画；
// Animate:true 创建 450ms 补间动画，线性过渡并在结束后到达目标值。
func TestCyProgressBar_TC_C11_04(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			w := vp.width * 0.4

			// Animate:false：立即跳变，不创建动画。
			instant := NewCyProgressBar(CyProgressBarOptions{Value: 20, Max: 100, Animate: false})
			ir := cyProgressBarTestLayout(t, instant, fyne.NewSize(w, 8))
			cyDataTestApprox(t, "initial ratio", ir.ratio, 0.2)
			instant.SetValue(80)
			ir = cyProgressBarTestRenderer(t, instant)
			if instant.anim != nil {
				t.Errorf("Animate:false should not create animation, got %+v", instant.anim)
			}
			if instant.shown != 80 {
				t.Errorf("Animate:false shown = %v, want 80", instant.shown)
			}
			cyDataTestApprox(t, "instant ratio", ir.ratio, 0.8)
			cyDataTestApprox(t, "instant fill width", ir.fillW, w*0.8)

			// 零值 Animate（未传）= false 字面值，同样立即跳变（与 C05/C31 约定一致）。
			zero := NewCyProgressBar(CyProgressBarOptions{Value: 10, Max: 100})
			cyProgressBarTestLayout(t, zero, fyne.NewSize(w, 8))
			zero.SetValue(40)
			if zero.anim != nil || zero.shown != 40 {
				t.Errorf("zero-value Animate: anim=%v shown=%v, want nil/40", zero.anim, zero.shown)
			}

			// Animate:true：450ms 补间，线性插值，到达目标值。
			animBar := NewCyProgressBar(CyProgressBarOptions{Value: 20, Max: 100, Animate: true})
			cyDataTestApplyBreakpoint(t, vp.bp)
			cyProgressBarTestLayout(t, animBar, fyne.NewSize(w, 8))
			animBar.SetValue(80)
			anim := animBar.anim
			if anim == nil {
				t.Fatalf("Animate:true should create animation")
			}
			if anim.Duration != 450*time.Millisecond {
				t.Errorf("animation duration = %v, want 450ms", anim.Duration)
			}
			// 测试驱动在 StartAnimation 时立即 Tick(1.0)，动画已到达目标值。
			if animBar.shown != 80 {
				t.Errorf("after animation tick(1.0) shown = %v, want 80", animBar.shown)
			}
			ar := cyProgressBarTestRenderer(t, animBar)
			cyDataTestApprox(t, "animated ratio after completion", ar.ratio, 0.8)

			// 线性插值：中点显示 50。
			anim.Tick(0.5)
			if animBar.shown != 50 {
				t.Errorf("at t=0.5 shown = %v, want 50 (linear midpoint)", animBar.shown)
			}
			ar = cyProgressBarTestRenderer(t, animBar)
			cyDataTestApprox(t, "animated ratio at midpoint", ar.ratio, 0.5)
			cyDataTestApprox(t, "animated fill width at midpoint", ar.fillW, w*0.5)
			anim.Tick(1.0)
			if animBar.shown != 80 {
				t.Errorf("after finishing shown = %v, want 80", animBar.shown)
			}

			// 同值 SetValue 不重启动画。
			prevAnim := animBar.anim
			animBar.SetValue(80)
			if animBar.anim != prevAnim {
				t.Errorf("SetValue with same value should not create a new animation")
			}
		})
	}
}

// C11 边界：Height 钳制 5–12（0 取默认 8）、未知 Tone 回退 auto、TrackColor 定制、
// 未知 Height 越界记 [C11] 日志；不实现 Tappable，只读。
func TestCyProgressBar_OptionsAndReadOnly(t *testing.T) {
	test.NewTempApp(t)
	logBuf, restore := cyDataTestCaptureLog(t)

	low := NewCyProgressBar(CyProgressBarOptions{Value: 50, Height: 2, Tone: "accent"})
	high := NewCyProgressBar(CyProgressBarOptions{Value: 50, Height: 30})
	restore()

	if low.height != cyProgressMinHeight {
		t.Errorf("Height 2 clamped to %v, want 5", low.height)
	}
	if high.height != cyProgressMaxHeight {
		t.Errorf("Height 30 clamped to %v, want 12", high.height)
	}
	if low.tone != cyProgressToneAuto {
		t.Errorf("unknown tone = %q, want auto", low.tone)
	}
	if got := cyDataTestLogCount(logBuf, "[C11]"); got != 3 {
		t.Errorf("[C11] log lines = %d, want 3 (height low + tone + height high); log=%q", got, logBuf.String())
	}
	if !strings.Contains(logBuf.String(), "accent") {
		t.Errorf("log = %q, want mention of accent", logBuf.String())
	}

	// Height 0 取默认 8，不记日志。
	logBuf.Reset()
	def := NewCyProgressBar(CyProgressBarOptions{Value: 50})
	if def.height != cyProgressDefaultHeight {
		t.Errorf("Height 0 default = %v, want 8", def.height)
	}
	if def.tone != cyProgressToneAuto {
		t.Errorf("Tone \"\" default = %q, want auto", def.tone)
	}
	if logBuf.Len() != 0 {
		t.Errorf("default construction should not log, got %q", logBuf.String())
	}

	// TrackColor 定制（如内存条的 #edf1f6）。
	custom := color.NRGBA{R: 0xed, G: 0xf1, B: 0xf6, A: 0xff}
	trackBar := NewCyProgressBar(CyProgressBarOptions{Value: 23, Height: 6, Tone: "warn", TrackColor: custom})
	r := cyProgressBarTestLayout(t, trackBar, fyne.NewSize(110, 6))
	cyDataTestAssertColor(t, "custom track", r.track.FillColor, custom)
	cyDataTestAssertColor(t, "warn fill", r.fill.FillColor, cyProgressBarTestWarn)
	cyDataTestApprox(t, "track height 6", r.track.Size().Height, 6)
	cyDataTestApprox(t, "track radius 3", r.track.CornerRadius, 3)
	cyDataTestApprox(t, "custom track ratio", r.ratio, 0.23)
	cyDataTestApprox(t, "custom track fill width", r.fillW, 110*0.23)
	cyDataTestApprox(t, "min height 6", trackBar.MinSize().Height, 6)

	if _, ok := interface{}(trackBar).(fyne.Tappable); ok {
		t.Errorf("CyProgressBar must not implement fyne.Tappable")
	}
	if len(r.Objects()) != 3 {
		t.Errorf("renderer objects = %d, want 3 (track, fill, grad)", len(r.Objects()))
	}
}
