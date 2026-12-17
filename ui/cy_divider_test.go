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
	"fyne.io/fyne/v2/widget"
)

type cyDividerTestViewport struct {
	name          string
	width, height float32
}

// 覆盖规格要求的 1920×1080 与 1366×768 两档容器尺寸。
var cyDividerTestViewports = [...]cyDividerTestViewport{
	{name: "1920x1080", width: 1920, height: 1080},
	{name: "1366x768", width: 1366, height: 768},
}

var cyDividerTestBorderColor = color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff}

// cyDividerTestCaptureLog 捕获标准 log 输出，返回缓冲与显式恢复函数（同时注册 Cleanup 兜底）。
func cyDividerTestCaptureLog(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	restored := false
	restore := func() {
		if restored {
			return
		}
		restored = true
		log.SetOutput(prev)
	}
	t.Cleanup(restore)
	return &buf, restore
}

func cyDividerTestRenderer(t *testing.T, d *CyDivider) *cyDividerRenderer {
	t.Helper()
	widgetRenderer := test.WidgetRenderer(d)
	r, ok := widgetRenderer.(*cyDividerRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyDividerRenderer", widgetRenderer)
	}
	return r
}

func cyDividerTestRect(t *testing.T, d *CyDivider) *canvas.Rectangle {
	t.Helper()
	r := cyDividerTestRenderer(t, d)
	objects := r.Objects()
	if len(objects) != 1 {
		t.Fatalf("renderer objects = %d, want 1", len(objects))
	}
	rect, ok := objects[0].(*canvas.Rectangle)
	if !ok {
		t.Fatalf("renderer object = %T, want *canvas.Rectangle", objects[0])
	}
	if rect != r.rect {
		t.Fatal("renderer Objects()[0] must be the renderer's own rectangle")
	}
	return rect
}

func cyDividerTestNRGBA(c color.Color) color.NRGBA {
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyDividerTestDisablePadding(win fyne.Window) {
	if padded, ok := win.Canvas().(interface{ SetPadded(bool) }); ok {
		padded.SetPadded(false)
	}
}

// cyDividerTestTapTarget 是用于验证「分割线不拦截触摸」的底层可点目标。
type cyDividerTestTapTarget struct {
	widget.BaseWidget
	taps int
}

var _ fyne.Tappable = (*cyDividerTestTapTarget)(nil)

func newCyDividerTestTapTarget() *cyDividerTestTapTarget {
	target := &cyDividerTestTapTarget{}
	target.ExtendBaseWidget(target)
	return target
}

func (target *cyDividerTestTapTarget) Tapped(*fyne.PointEvent) {
	target.taps++
}

func (target *cyDividerTestTapTarget) CreateRenderer() fyne.WidgetRenderer {
	target.ExtendBaseWidget(target)
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.NRGBA{R: 0xee, G: 0xee, B: 0xee, A: 0xff}))
}

// cyDividerTestTheme 用于验证 Refresh 读取当前主题的 border 令牌覆盖值。
type cyDividerTestTheme struct {
	fyne.Theme
	border color.Color
}

func (th *cyDividerTestTheme) TokenColor(t Token) color.Color {
	if t == Border {
		return th.border
	}
	return nil
}

// TC-C06-01：NewCyDivider(true, 1) 的 MinSize 宽 1、高 0，绘制为竖向矩形（宽 1，高由容器拉伸）。
func TestCyDivider_TC_C06_01(t *testing.T) {
	test.NewTempApp(t)

	for _, vp := range cyDividerTestViewports {
		vp := vp
		t.Run(vp.name, func(t *testing.T) {
			d := NewCyDivider(true, 1)

			min := d.MinSize()
			if min.Width != 1 || min.Height != 0 {
				t.Fatalf("MinSize = %v, want {Width:1 Height:0}", min)
			}
			if r := cyDividerTestRenderer(t, d); r.MinSize() != fyne.NewSize(1, 0) {
				t.Errorf("renderer MinSize = %v, want {1 0}", r.MinSize())
			}

			rect := cyDividerTestRect(t, d)
			if got := cyDividerTestNRGBA(rect.FillColor); got != cyDividerTestBorderColor {
				t.Errorf("FillColor = %v, want border %v", got, cyDividerTestBorderColor)
			}

			// 竖线放入容器左侧：宽度锁定 thickness=1，高度由容器拉伸。
			filler := canvas.NewRectangle(color.Transparent)
			row := container.NewBorder(nil, nil, d, nil, filler)
			row.Resize(fyne.NewSize(vp.width, vp.height))

			if got, want := d.Size(), fyne.NewSize(1, vp.height); got != want {
				t.Errorf("divider size in container = %v, want %v", got, want)
			}
			if got, want := rect.Size(), fyne.NewSize(1, vp.height); got != want {
				t.Errorf("vertical rect size = %v, want %v", got, want)
			}
			if rect.Size().Width != 1 || rect.Size().Height <= rect.Size().Width {
				t.Errorf("vertical rect should be narrow and tall, got %v", rect.Size())
			}
			if got := rect.Position(); got != fyne.NewPos(0, 0) {
				t.Errorf("vertical rect position = %v, want {0 0}", got)
			}
		})
	}
}

// TC-C06-02：NewCyDivider(false, 2) 放入宽 300 的容器，绘制横向 2px 线、宽 300。
func TestCyDivider_TC_C06_02(t *testing.T) {
	test.NewTempApp(t)

	for _, vp := range cyDividerTestViewports {
		vp := vp
		t.Run(vp.name, func(t *testing.T) {
			d := NewCyDivider(false, 2)

			min := d.MinSize()
			if min.Width != 0 || min.Height != 2 {
				t.Fatalf("MinSize = %v, want {Width:0 Height:2}", min)
			}
			if r := cyDividerTestRenderer(t, d); r.MinSize() != fyne.NewSize(0, 2) {
				t.Errorf("renderer MinSize = %v, want {0 2}", r.MinSize())
			}

			rect := cyDividerTestRect(t, d)

			col := container.NewVBox(d)
			col.Resize(fyne.NewSize(300, vp.height))

			if got, want := d.Size(), fyne.NewSize(300, 2); got != want {
				t.Errorf("divider size in 300-wide container = %v, want %v", got, want)
			}
			if got, want := rect.Size(), fyne.NewSize(300, 2); got != want {
				t.Errorf("horizontal rect size = %v, want %v", got, want)
			}
			if rect.Size().Height != 2 {
				t.Errorf("horizontal rect thickness = %v, want 2", rect.Size().Height)
			}
			if got := rect.Position(); got != fyne.NewPos(0, 0) {
				t.Errorf("horizontal rect position = %v, want {0 0}", got)
			}
			if got := cyDividerTestNRGBA(rect.FillColor); got != cyDividerTestBorderColor {
				t.Errorf("FillColor = %v, want border %v", got, cyDividerTestBorderColor)
			}
		})
	}
}

// TC-C06-03：thickness=0 或 7 构造时厚度归一为 1 并记调试日志，不 panic。
func TestCyDivider_TC_C06_03(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		name      string
		thickness float32
	}{
		{name: "zero", thickness: 0},
		{name: "seven", thickness: 7},
	}

	for _, vp := range cyDividerTestViewports {
		vp := vp
		for _, tc := range cases {
			tc := tc
			t.Run(vp.name+"/"+tc.name, func(t *testing.T) {
				logBuf, restore := cyDividerTestCaptureLog(t)

				var d *CyDivider
				func() {
					defer func() {
						if rec := recover(); rec != nil {
							restore()
							t.Fatalf("NewCyDivider(false, %v) panicked: %v", tc.thickness, rec)
						}
					}()
					d = NewCyDivider(false, tc.thickness)
				}()
				restore()

				logOut := logBuf.String()
				if !strings.Contains(logOut, "[C06]") {
					t.Errorf("log output = %q, want [C06] prefix", logOut)
				}
				if !strings.Contains(logOut, "thickness") {
					t.Errorf("log output = %q, want thickness debug info", logOut)
				}

				min := d.MinSize()
				if min.Width != 0 || min.Height != 1 {
					t.Errorf("MinSize = %v, want {Width:0 Height:1} after normalization", min)
				}
				rect := cyDividerTestRect(t, d)
				col := container.NewVBox(d)
				col.Resize(fyne.NewSize(300, vp.height))
				if got, want := rect.Size(), fyne.NewSize(300, 1); got != want {
					t.Errorf("horizontal rect size = %v, want %v after normalization", got, want)
				}

				// 竖线同样归一为 1。
				logBuf2, restore2 := cyDividerTestCaptureLog(t)
				var vertical *CyDivider
				func() {
					defer func() {
						if rec := recover(); rec != nil {
							restore2()
							t.Fatalf("NewCyDivider(true, %v) panicked: %v", tc.thickness, rec)
						}
					}()
					vertical = NewCyDivider(true, tc.thickness)
				}()
				restore2()
				if got, want := vertical.MinSize(), fyne.NewSize(1, 0); got != want {
					t.Errorf("vertical MinSize = %v, want %v after normalization", got, want)
				}
				if !strings.Contains(logBuf2.String(), "[C06]") {
					t.Errorf("vertical constructor log = %q, want [C06] debug log", logBuf2.String())
				}
			})
		}
	}
}

// TC-C06-04：点击分割线覆盖区域不触发任何回调（无 Tappable 实现），不拦截触摸、不聚焦。
func TestCyDivider_TC_C06_04(t *testing.T) {
	test.NewTempApp(t)

	for _, vp := range cyDividerTestViewports {
		vp := vp
		t.Run(vp.name, func(t *testing.T) {
			d := NewCyDivider(true, 2)

			// 类型断言：分割线不实现任何交互接口。
			if _, ok := any(d).(fyne.Tappable); ok {
				t.Fatal("CyDivider must not implement fyne.Tappable")
			}
			if _, ok := any(d).(fyne.SecondaryTappable); ok {
				t.Fatal("CyDivider must not implement fyne.SecondaryTappable")
			}
			if _, ok := any(d).(fyne.DoubleTappable); ok {
				t.Fatal("CyDivider must not implement fyne.DoubleTappable")
			}
			if _, ok := any(d).(fyne.Focusable); ok {
				t.Fatal("CyDivider must not implement fyne.Focusable")
			}
			rect := cyDividerTestRect(t, d)
			if _, ok := any(rect).(fyne.Tappable); ok {
				t.Fatal("divider rectangle must not implement fyne.Tappable")
			}

			// 底层可点目标 + 分割线叠放：点击分割线覆盖区域不触发分割线任何回调，
			// 且不拦截触摸，点击到达底层目标。
			target := newCyDividerTestTapTarget()
			stack := container.NewStack(target, d)
			win := test.NewTempWindow(t, stack)
			cyDividerTestDisablePadding(win)
			win.Resize(fyne.NewSize(vp.width, vp.height))

			if got, want := rect.Size(), fyne.NewSize(2, vp.height); got != want {
				t.Fatalf("vertical rect size = %v, want %v", got, want)
			}

			before := target.taps
			test.TapCanvas(win.Canvas(), fyne.NewPos(1, vp.height/2))
			if target.taps != before+1 {
				t.Errorf("tap over divider coverage should reach underlying target: taps = %d, want %d", target.taps, before+1)
			}
			if win.Canvas().Focused() != nil {
				t.Errorf("tap over divider must not focus anything, focused = %v", win.Canvas().Focused())
			}

			// 仅分割线内容时点击其覆盖区域不 panic、不改变焦点。
			solo := NewCyDivider(true, 1)
			soloWin := test.NewTempWindow(t, solo)
			cyDividerTestDisablePadding(soloWin)
			soloWin.Resize(fyne.NewSize(vp.width, vp.height))
			if got, want := cyDividerTestRect(t, solo).Size(), fyne.NewSize(1, vp.height); got != want {
				t.Fatalf("solo vertical rect size = %v, want %v", got, want)
			}
			test.TapCanvas(soloWin.Canvas(), fyne.NewPos(0.5, vp.height/2))
			if soloWin.Canvas().Focused() != nil {
				t.Errorf("tap on solo divider must not focus anything, focused = %v", soloWin.Canvas().Focused())
			}
		})
	}
}

// 额外边界：thickness 合法范围 [1,2] 原样保留且不记日志；越界（含负数、小数、NaN）一律归一 1 并记日志。
func TestCyDividerThicknessBoundaries(t *testing.T) {
	test.NewTempApp(t)

	t.Run("valid range keeps thickness without log", func(t *testing.T) {
		logBuf, restore := cyDividerTestCaptureLog(t)
		for _, thickness := range []float32{1, 1.5, 2} {
			horizontal := NewCyDivider(false, thickness)
			if got, want := horizontal.MinSize(), fyne.NewSize(0, thickness); got != want {
				t.Errorf("horizontal thickness %v MinSize = %v, want %v", thickness, got, want)
			}
			vertical := NewCyDivider(true, thickness)
			if got, want := vertical.MinSize(), fyne.NewSize(thickness, 0); got != want {
				t.Errorf("vertical thickness %v MinSize = %v, want %v", thickness, got, want)
			}
		}
		restore()
		if logOut := logBuf.String(); strings.Contains(logOut, "[C06]") {
			t.Errorf("valid thickness must not log debug output, got %q", logOut)
		}
	})

	t.Run("out of range falls back to 1 with log", func(t *testing.T) {
		for _, thickness := range []float32{-3, 0.5, 2.01, float32(math.NaN())} {
			logBuf, restore := cyDividerTestCaptureLog(t)
			horizontal := NewCyDivider(false, thickness)
			restore()
			if got, want := horizontal.MinSize(), fyne.NewSize(0, 1); got != want {
				t.Errorf("thickness %v MinSize = %v, want %v", thickness, got, want)
			}
			if logOut := logBuf.String(); !strings.Contains(logOut, "[C06]") {
				t.Errorf("thickness %v log = %q, want [C06] debug log", thickness, logOut)
			}
		}
	})
}

// 额外覆盖：默认色为 §1.3 border 令牌（#e5e9f0）、矩形无描边无圆角、Refresh 安全且不重建子对象。
func TestCyDividerDefaultColorAndRefresh(t *testing.T) {
	app := test.NewTempApp(t)

	if got := cyDividerTestNRGBA(TokenColor(Border)); got != cyDividerTestBorderColor {
		t.Fatalf("TokenColor(Border) = %v, want %v", got, cyDividerTestBorderColor)
	}

	for _, vertical := range []bool{false, true} {
		d := NewCyDivider(vertical, 1)
		rect := cyDividerTestRect(t, d)
		if rect.FillColor == nil {
			t.Fatalf("vertical=%v FillColor is nil", vertical)
		}
		if got := cyDividerTestNRGBA(rect.FillColor); got != cyDividerTestBorderColor {
			t.Errorf("vertical=%v FillColor = %v, want border %v", vertical, got, cyDividerTestBorderColor)
		}
		if rect.StrokeWidth != 0 || rect.StrokeColor != nil {
			t.Errorf("vertical=%v rectangle must have no stroke, got width=%v color=%v", vertical, rect.StrokeWidth, rect.StrokeColor)
		}
		if rect.CornerRadius != 0 || rect.TopLeftCornerRadius != 0 || rect.TopRightCornerRadius != 0 ||
			rect.BottomLeftCornerRadius != 0 || rect.BottomRightCornerRadius != 0 {
			t.Errorf("vertical=%v rectangle must have square corners without radius", vertical)
		}
	}

	d := NewCyDivider(false, 2)
	rectBefore := cyDividerTestRect(t, d)

	// 无画布场景下 Refresh 安全：复用既有矩形、尺寸与颜色不变。
	d.Refresh()
	rectAfter := cyDividerTestRect(t, d)
	if rectAfter != rectBefore {
		t.Fatal("Refresh must reuse existing rectangle instead of rebuilding it")
	}
	if got := cyDividerTestNRGBA(rectAfter.FillColor); got != cyDividerTestBorderColor {
		t.Errorf("FillColor after Refresh = %v, want border %v", got, cyDividerTestBorderColor)
	}
	if got, want := d.MinSize(), fyne.NewSize(0, 2); got != want {
		t.Errorf("MinSize after Refresh = %v, want %v", got, want)
	}

	// 挂载画布后 Refresh 仍安全且不破坏布局尺寸。
	win := test.NewTempWindow(t, d)
	cyDividerTestDisablePadding(win)
	win.Resize(fyne.NewSize(300, 100))
	if got, want := rectAfter.Size(), fyne.NewSize(300, 2); got != want {
		t.Fatalf("rect size after window layout = %v, want %v", got, want)
	}
	d.Refresh()
	if got, want := rectAfter.Size(), fyne.NewSize(300, 2); got != want {
		t.Errorf("rect size after Refresh on canvas = %v, want %v", got, want)
	}
	if cyDividerTestRect(t, d) != rectBefore {
		t.Error("Refresh on canvas must not rebuild rectangle")
	}

	// 主题覆盖 border 令牌时，Refresh 增量读取新令牌色。
	customBorder := color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	origTheme := app.Settings().Theme()
	t.Cleanup(func() { app.Settings().SetTheme(origTheme) })
	app.Settings().SetTheme(&cyDividerTestTheme{Theme: origTheme, border: customBorder})

	d.Refresh()
	if got := cyDividerTestNRGBA(rectAfter.FillColor); got != customBorder {
		t.Errorf("FillColor after theme override = %v, want %v", got, customBorder)
	}
	if got := cyDividerTestNRGBA(TokenColor(Border)); got != customBorder {
		t.Errorf("TokenColor(Border) with override = %v, want %v", got, customBorder)
	}
	if cyDividerTestRect(t, d) != rectBefore {
		t.Error("Refresh after theme change must not rebuild rectangle")
	}

	// 还原主题后 Refresh 回到默认 border 色。
	app.Settings().SetTheme(origTheme)
	d.Refresh()
	if got := cyDividerTestNRGBA(rectAfter.FillColor); got != cyDividerTestBorderColor {
		t.Errorf("FillColor after theme restore = %v, want border %v", got, cyDividerTestBorderColor)
	}
}
