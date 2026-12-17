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

func cyAvatarTestRenderer(t *testing.T, a *CyAvatar) *cyAvatarRenderer {
	t.Helper()
	wr := test.WidgetRenderer(a)
	r, ok := wr.(*cyAvatarRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyAvatarRenderer", wr)
	}
	return r
}

func cyAvatarTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

// TC-C17-01：Text A, Size 56, Tone primary → MinSize 56×56、显示大写 A、主色底。
func TestCyAvatar_TC_C17_01(t *testing.T) {
	test.NewTempApp(t)
	a := NewCyAvatar(CyAvatarOptions{Text: "A", Size: 56, Tone: "primary"})
	r := cyAvatarTestRenderer(t, a)
	min := r.MinSize()
	if min.Width != 56 || min.Height != 56 {
		t.Fatalf("MinSize = %v, want 56x56", min)
	}
	r.Layout(fyne.NewSize(56, 56))
	if r.bg.Size().Width != 56 || r.bg.Size().Height != 56 {
		t.Errorf("bg size = %v, want 56x56", r.bg.Size())
	}
	if got := cyAvatarTestNRGBA(r.bg.FillColor); got != cyAvatarTestNRGBA(TokenColor(Primary)) {
		t.Errorf("primary bg = %+v, want primary %+v", got, cyAvatarTestNRGBA(TokenColor(Primary)))
	}
	if r.bg.StrokeWidth != 0 {
		t.Errorf("avatar should have no border, stroke = %v", r.bg.StrokeWidth)
	}
	if r.bg.CornerRadius != 14 {
		t.Errorf("radius = %v, want 14 (56*0.25)", r.bg.CornerRadius)
	}
	if !r.label.Visible() || r.label.Text != "A" {
		t.Errorf("label visible=%v text=%q, want visible A", r.label.Visible(), r.label.Text)
	}
	if r.icon.Visible() {
		t.Error("icon should be hidden in text mode")
	}
	if !r.label.TextStyle.Bold || r.label.TextSize < 22 || r.label.TextSize > 24 {
		t.Errorf("label bold=%v size=%v, want bold ~23", r.label.TextStyle.Bold, r.label.TextSize)
	}
	if got := cyAvatarTestNRGBA(r.label.Color); got != cyAvatarWhite {
		t.Errorf("label color = %+v, want white", got)
	}
	// 居中。
	labelM := fyne.MeasureText("A", r.label.TextSize, r.label.TextStyle)
	wantX := (56 - labelM.Width) / 2
	if diff := r.label.Position().X - wantX; diff > 0.5 || diff < -0.5 {
		t.Errorf("label x = %v, want %v", r.label.Position().X, wantX)
	}
	if diff := r.label.Position().Y - (56-labelM.Height)/2; diff > 0.5 || diff < -0.5 {
		t.Errorf("label y = %v, want centered", r.label.Position().Y)
	}
	// 头像不可点击。
	if _, ok := any(a).(fyne.Tappable); ok {
		t.Error("CyAvatar must not be tappable")
	}
}

// TC-C17-02：已显示 A，SetUser("", "muted") 且 Icon 为 user → 灰底图标，无残留字母。
func TestCyAvatar_TC_C17_02(t *testing.T) {
	test.NewTempApp(t)
	a := NewCyAvatar(CyAvatarOptions{Text: "A", Icon: "user", Size: 46, Tone: "primary"})
	r := cyAvatarTestRenderer(t, a)
	r.Layout(fyne.NewSize(46, 46))
	if r.label.Text != "A" {
		t.Fatalf("initial label = %q, want A", r.label.Text)
	}
	a.SetUser("", "muted")
	r.Layout(fyne.NewSize(46, 46))
	if r.label.Text != "" || r.label.Visible() {
		t.Errorf("label after SetUser empty: text=%q visible=%v, want empty hidden", r.label.Text, r.label.Visible())
	}
	if !r.icon.Visible() {
		t.Error("icon should be visible in icon mode")
	}
	if r.icon.name != "user" {
		t.Errorf("icon = %q, want user", r.icon.name)
	}
	if got := cyAvatarTestNRGBA(r.bg.FillColor); got != cyAvatarMutedBg {
		t.Errorf("muted bg = %+v, want %+v", got, cyAvatarMutedBg)
	}
	if got := cyAvatarTestNRGBA(r.icon.color); got != cyAvatarWhite {
		t.Errorf("icon color = %+v, want white", got)
	}
	if r.bg.CornerRadius != 12 {
		t.Errorf("radius at size 46 = %v, want 12", r.bg.CornerRadius)
	}
	// 再次 SetUser 切回文字态，取首字并转大写。
	a.SetUser("bob", "primary")
	r.Layout(fyne.NewSize(46, 46))
	if r.label.Text != "B" || !r.label.Visible() {
		t.Errorf("label after SetUser bob = %q visible=%v, want B", r.label.Text, r.label.Visible())
	}
	if r.icon.Visible() {
		t.Error("icon should be hidden after switching back to text mode")
	}
	if got := cyAvatarTestNRGBA(r.bg.FillColor); got != cyAvatarTestNRGBA(TokenColor(Primary)) {
		t.Errorf("primary bg after SetUser = %+v, want primary", got)
	}
}

// TC-C17-03：Text "Admin" → 只显示首字 A，不溢出、不换行。
func TestCyAvatar_TC_C17_03(t *testing.T) {
	test.NewTempApp(t)
	a := NewCyAvatar(CyAvatarOptions{Text: "Admin"})
	r := cyAvatarTestRenderer(t, a)
	r.Layout(fyne.NewSize(56, 56))
	if r.label.Text != "A" {
		t.Errorf("label = %q, want A only", r.label.Text)
	}
	if strings.Contains(r.label.Text, "\n") {
		t.Error("label must not wrap")
	}
	m := fyne.MeasureText(r.label.Text, r.label.TextSize, r.label.TextStyle)
	if m.Width > 56 || m.Height > 56 {
		t.Errorf("label %v overflows 56x56", m)
	}
	// 中文首字原样保留。
	a2 := NewCyAvatar(CyAvatarOptions{Text: "张三"})
	r2 := cyAvatarTestRenderer(t, a2)
	if r2.label.Text != "张" {
		t.Errorf("chinese first rune = %q, want 张", r2.label.Text)
	}
}

// TC-C17-04：Text "" 且 Icon "" → 回退 user 图标，不空白、不 panic。
func TestCyAvatar_TC_C17_04(t *testing.T) {
	test.NewTempApp(t)
	a := NewCyAvatar(CyAvatarOptions{Text: "", Icon: ""})
	r := cyAvatarTestRenderer(t, a)
	r.Layout(fyne.NewSize(56, 56))
	if !r.icon.Visible() {
		t.Fatal("icon should be visible for empty text")
	}
	if r.icon.name != "user" {
		t.Errorf("fallback icon = %q, want user", r.icon.name)
	}
	if r.label.Text != "" || r.label.Visible() {
		t.Errorf("label should be empty/hidden, got %q visible=%v", r.label.Text, r.label.Visible())
	}
	if r.icon.MinSize().Width <= 0 {
		t.Errorf("icon size = %v, want > 0", r.icon.MinSize())
	}
}

// 边界：非法 Size 夹取、非法 Tone 回退并记日志。
func TestCyAvatar_InvalidOptions(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	a := NewCyAvatar(CyAvatarOptions{Text: "X", Size: 100, Tone: "rainbow"})
	if a.size != 64 {
		t.Errorf("size clamped = %v, want 64", a.size)
	}
	if a.tone != "primary" {
		t.Errorf("tone fallback = %q, want primary", a.tone)
	}
	if !strings.Contains(buf.String(), "[C17]") {
		t.Errorf("log = %q, want [C17] warnings", buf.String())
	}
	small := NewCyAvatar(CyAvatarOptions{Text: "X", Size: 10})
	if small.size != 40 {
		t.Errorf("size clamped low = %v, want 40", small.size)
	}
	// 紧凑未登录态：46px 灰底 user 图标。
	guest := NewCyAvatar(CyAvatarOptions{Icon: "user", Size: 46, Tone: "muted"})
	gr := cyAvatarTestRenderer(t, guest)
	if gr.MinSize().Width != 46 || gr.bg.CornerRadius != 12 {
		t.Errorf("guest avatar min=%v radius=%v, want 46/12", gr.MinSize(), gr.bg.CornerRadius)
	}
}
