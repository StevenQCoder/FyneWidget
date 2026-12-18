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

func cyButtonTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyButtonTestRenderer(t *testing.T, b *CyButton) *cyButtonRenderer {
	t.Helper()
	wr := test.WidgetRenderer(b)
	r, ok := wr.(*cyButtonRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyButtonRenderer", wr)
	}
	return r
}

func cyButtonTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyButtonTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

func TestCyButton_TC_C19_01(t *testing.T) {
	b := NewCyButton(CyButtonOptions{Text: "保存设置", Kind: "primary", Size: "md"})
	r := cyButtonTestRenderer(t, b)
	size := fyne.NewSize(180, 42)
	r.Layout(size)
	cyButtonTestAssertColor(t, "bg", r.inner.FillColor, cyButtonTestNRGBA(cyButtonPrimary))
	if r.outer.StrokeWidth != 0 {
		t.Errorf("primary border width = %v, want 0", r.outer.StrokeWidth)
	}
	cyButtonTestAssertColor(t, "text", r.text.Color, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	if !r.text.TextStyle.Bold {
		t.Error("primary text should be bold")
	}
	if r.outer.CornerRadius != 8 {
		t.Errorf("corner radius = %v, want 8", r.outer.CornerRadius)
	}
	if r.text.TextSize != 13.5 {
		t.Errorf("font size = %v, want 13.5", r.text.TextSize)
	}
	min := r.MinSize()
	if min.Height != 42 {
		t.Errorf("MinSize height = %v, want 42", min.Height)
	}
	wantW := 14*2 + fyne.MeasureText("保存设置", 13.5, fyne.TextStyle{Bold: true}).Width
	if min.Width < wantW-0.01 || min.Width > wantW+0.01 {
		t.Errorf("MinSize width = %v, want %v", min.Width, wantW)
	}
}

// 补充：按钮圆角按尺寸分档（DEMO .btn-xs=7 / .btn=8 / .btn-lg=10）。
func TestCyButton_SizeTieredRadius(t *testing.T) {
	cases := map[string]float32{
		"xs":    7,
		"sm":    7,
		"md":    8,
		"touch": 8,
		"lg":    10,
	}
	for size, want := range cases {
		b := NewCyButton(CyButtonOptions{Text: "按钮", Size: size})
		r := cyButtonTestRenderer(t, b)
		if got := r.outer.CornerRadius; got != want {
			t.Errorf("size %s radius = %v, want %v", size, got, want)
		}
	}
}

func TestCyButton_TC_C19_02(t *testing.T) {
	cases := []struct {
		kind       string
		bg, border color.NRGBA
		text       color.NRGBA
		pressedBg  color.NRGBA
		hasBorder  bool
	}{
		{"primary", cyButtonTestNRGBA(cyButtonPrimary), color.NRGBA{}, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonPrimaryDark), false},
		{"ghost", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonBorder), cyButtonTestNRGBA(cyButtonText2), cyButtonTestNRGBA(cyButtonSurface2), true},
		{"danger", cyButtonTestNRGBA(cyButtonDanger), color.NRGBA{}, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonDangerDark), false},
		{"dangerGhost", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonBorder), cyButtonTestNRGBA(cyButtonText2), cyButtonTestNRGBA(cyButtonDGhostBg), true},
		{"block", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonBlockEdge), cyButtonTestNRGBA(cyButtonDanger), cyButtonTestNRGBA(cyButtonBlockBg), true},
		{"top", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonTopEdge), cyButtonTestNRGBA(cyButtonTopText), cyButtonTestNRGBA(cyButtonTopBg), true},
		{"reprint", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, cyButtonTestNRGBA(cyButtonReprintEdge), cyButtonTestNRGBA(cyButtonReprintText), cyButtonTestNRGBA(cyButtonReprintBg), true},
	}
	for _, tc := range cases {
		b := NewCyButton(CyButtonOptions{Text: "操作", Kind: tc.kind})
		r := cyButtonTestRenderer(t, b)
		r.Layout(fyne.NewSize(120, 42))
		cyButtonTestAssertColor(t, tc.kind+".bg", r.inner.FillColor, tc.bg)
		cyButtonTestAssertColor(t, tc.kind+".text", r.text.Color, tc.text)
		if tc.hasBorder {
			if r.outer.StrokeWidth != 1 {
				t.Errorf("%s border width = %v, want 1", tc.kind, r.outer.StrokeWidth)
			}
			cyButtonTestAssertColor(t, tc.kind+".border", r.outer.StrokeColor, tc.border)
		} else if r.outer.StrokeWidth != 0 {
			t.Errorf("%s border width = %v, want 0", tc.kind, r.outer.StrokeWidth)
		}
		r.pressed = true
		r.Refresh()
		cyButtonTestAssertColor(t, tc.kind+".pressedBg", r.inner.FillColor, tc.pressedBg)
	}
}

func TestCyButton_TC_C19_03(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	b := NewCyButton(CyButtonOptions{Text: "保存", OnTapped: func() { calls++ }})
	test.Tap(b)
	if calls != 1 {
		t.Fatalf("OnTapped calls = %d, want 1", calls)
	}
	r := cyButtonTestRenderer(t, b)
	r.pressed = true
	r.Refresh()
	cyButtonTestAssertColor(t, "pressed bg", r.inner.FillColor, cyButtonTestNRGBA(cyButtonPrimaryDark))
}

func TestCyButton_TC_C19_04(t *testing.T) {
	calls := 0
	b := NewCyButton(CyButtonOptions{Text: "保存", Disabled: true, OnTapped: func() { calls++ }})
	b.Tapped(&fyne.PointEvent{})
	if calls != 0 {
		t.Fatalf("disabled OnTapped calls = %d, want 0", calls)
	}
	r := cyButtonTestRenderer(t, b)
	// 42 * 2 = 84 → alpha 0.42 * 255 ≈ 107
	factor := float32(0.42)
	wantA := uint8(float32(0xff) * factor)
	if got := cyButtonTestNRGBA(r.inner.FillColor).A; got != wantA {
		t.Errorf("disabled alpha = %d, want %d", got, wantA)
	}
}

func TestCyButton_TC_C19_05(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	b := NewCyButton(CyButtonOptions{Text: "保存设置", Kind: "primary", OnTapped: func() { calls++ }})
	r := cyButtonTestRenderer(t, b)
	oldW := r.MinSize().Width
	b.SetText("保存中…")
	if r.text.Text != "保存中…" {
		t.Errorf("text = %q, want 保存中…", r.text.Text)
	}
	newW := r.MinSize().Width
	if newW == oldW {
		t.Error("MinSize width should change after SetText")
	}
	b.SetDisabled(true)
	test.Tap(b)
	if calls != 0 {
		t.Errorf("disabled tap calls = %d, want 0", calls)
	}
	b.SetDisabled(false)
	test.Tap(b)
	if calls != 1 {
		t.Errorf("re-enabled tap calls = %d, want 1", calls)
	}
}

func TestCyButton_TC_C19_06(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	b := NewCyButton(CyButtonOptions{Text: "边界", Size: "xxl", Radius: 99})
	if b.sizeName != "md" {
		t.Errorf("size fallback = %q, want md", b.sizeName)
	}
	if b.radius != 14 {
		t.Errorf("radius = %v, want 14", b.radius)
	}
	if !strings.Contains(buf.String(), "[C19]") {
		t.Errorf("log = %q, want [C19] warning", buf.String())
	}
	if b2 := NewCyButton(CyButtonOptions{Text: "小", Radius: 1}); b2.radius != 4 {
		t.Errorf("radius clamp low = %v, want 4", b2.radius)
	}
}

func TestCyButton_TC_C19_07(t *testing.T) {
	test.NewTempApp(t)
	b1 := NewCyButton(CyButtonOptions{Text: "取消", Kind: "ghost", Size: "lg"})
	b2 := NewCyButton(CyButtonOptions{Text: "确认拦截", Kind: "danger", Size: "lg"})
	r1 := cyButtonTestRenderer(t, b1)
	r2 := cyButtonTestRenderer(t, b2)
	r1.Layout(fyne.NewSize(240, 54))
	r2.Layout(fyne.NewSize(240, 54))
	for name, r := range map[string]*cyButtonRenderer{"b1": r1, "b2": r2} {
		if got := r.MinSize().Height; got != 54 {
			t.Errorf("%s lg height = %v, want 54", name, got)
		}
		textW := fyne.MeasureText(r.text.Text, 16, fyne.TextStyle{Bold: true}).Width
		wantX := (240 - textW) / 2
		if diff := r.text.Position().X - wantX; diff > 0.01 || diff < -0.01 {
			t.Errorf("%s text x = %v, want %v", name, r.text.Position().X, wantX)
		}
	}
}

func TestCyButton_TC_C19_08(t *testing.T) {
	long := "一二三四五六七八九十一二三四五六七八九十"
	b := NewCyButton(CyButtonOptions{Text: long, Size: "md"})
	r := cyButtonTestRenderer(t, b)
	min := r.MinSize()
	measured := fyne.MeasureText(long, 13.5, fyne.TextStyle{Bold: true}).Width
	wantW := 14*2 + measured
	if min.Width < wantW-0.01 || min.Width > wantW+0.01 {
		t.Errorf("long text MinSize width = %v, want %v", min.Width, wantW)
	}
	r.Layout(fyne.NewSize(min.Width, 42))
	if strings.Contains(r.text.Text, "\n") {
		t.Error("button text must stay single line")
	}
}

func TestCyButton_IconAndA11y(t *testing.T) {
	b := NewCyButton(CyButtonOptions{Text: "保存", Icon: "save", Kind: "primary", Size: "md", A11yLabel: "保存设置"})
	r := cyButtonTestRenderer(t, b)
	if r.icon == nil {
		t.Fatal("icon should be created for save")
	}
	r.Layout(fyne.NewSize(180, 42))
	min := r.MinSize()
	wantW := 14*2 + 16 + 7 + fyne.MeasureText("保存", 13.5, fyne.TextStyle{Bold: true}).Width
	if min.Width < wantW-0.01 || min.Width > wantW+0.01 {
		t.Errorf("icon button MinSize width = %v, want %v", min.Width, wantW)
	}
	if b.a11yLabel != "保存设置" {
		t.Errorf("a11y label = %q", b.a11yLabel)
	}
	// 未知图标按空图标绘制。
	b2 := NewCyButton(CyButtonOptions{Text: "未知", Icon: "not-exist"})
	r2 := cyButtonTestRenderer(t, b2)
	if r2.icon != nil {
		t.Error("unknown icon should render as empty")
	}
	var _ fyne.Widget = b
}
