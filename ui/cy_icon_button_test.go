package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func cyIconButtonTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyIconButtonTestRenderer(t *testing.T, b *CyIconButton) *cyIconButtonRenderer {
	t.Helper()
	wr := test.WidgetRenderer(b)
	r, ok := wr.(*cyIconButtonRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyIconButtonRenderer", wr)
	}
	return r
}

func cyIconButtonTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyIconButtonTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

func cyIconButtonTestApprox(t *testing.T, name string, got, want, tol float32) {
	t.Helper()
	if got < want-tol || got > want+tol {
		t.Errorf("%s = %v, want %v ± %v", name, got, want, tol)
	}
}

// TC-C20-01：task 配色 + 角标 3 为琥珀底白字，位于右上角外侧约 5px。
func TestCyIconButton_TC_C20_01(t *testing.T) {
	test.NewTempApp(t)
	b := NewCyIconButton(CyIconButtonOptions{
		Icon: "tasks", Kind: "task", Size: 48, Badge: 3, A11yLabel: "打印任务（3 项待打印）",
	})
	r := cyIconButtonTestRenderer(t, b)
	r.Layout(fyne.NewSize(48, 48))

	if !r.bg.Visible() || r.gradient.Visible() {
		t.Errorf("normal state visibility: bg=%v gradient=%v, want bg visible / gradient hidden", r.bg.Visible(), r.gradient.Visible())
	}
	cyIconButtonTestAssertColor(t, "task.bg", r.bg.FillColor, cyIconButtonTaskBg)
	cyIconButtonTestAssertColor(t, "task.border", r.border.StrokeColor, cyIconButtonTaskBd)
	if r.border.StrokeWidth != 1 {
		t.Errorf("border stroke width = %v, want 1", r.border.StrokeWidth)
	}
	if r.border.CornerRadius != 10 || r.bg.CornerRadius != 10 {
		t.Errorf("corner radius bg=%v border=%v, want 10", r.bg.CornerRadius, r.border.CornerRadius)
	}
	if r.icon == nil {
		t.Fatal("icon renderer is nil")
	}
	cyIconButtonTestAssertColor(t, "task.icon", r.icon.color, cyIconButtonTaskIcon)

	if !r.badgeVisible() {
		t.Fatal("badge should be visible for Badge=3")
	}
	cyIconButtonTestAssertColor(t, "badge ring", r.badgeRing.FillColor, cyIconButtonTestNRGBA(TokenColor(Bar)))
	cyIconButtonTestAssertColor(t, "badge fill", r.badgeCircle.FillColor, cyIconButtonBadgeBg)
	if r.badgeText.Text != "3" {
		t.Errorf("badge text = %q, want 3", r.badgeText.Text)
	}
	if r.badgeText.TextSize != 11 || !r.badgeText.TextStyle.Bold {
		t.Errorf("badge text style size=%v bold=%v, want 11 bold", r.badgeText.TextSize, r.badgeText.TextStyle.Bold)
	}
	cyIconButtonTestAssertColor(t, "badge text color", r.badgeText.Color, cyIconButtonWhite)

	// 半径 = max(10, textW/2+5)；单字数字为 10 → 外框右上角 = (48+5, -5)。
	radius := r.badgeRadius()
	if radius != 10 {
		t.Errorf("badge radius = %v, want 10", radius)
	}
	ringPos := r.badgeRing.Position()
	ringSize := r.badgeRing.Size()
	right := ringPos.X + ringSize.Width
	top := ringPos.Y
	cyIconButtonTestApprox(t, "badge ring right edge", right, 53, 0.01)
	cyIconButtonTestApprox(t, "badge ring top edge", top, -5, 0.01)
	cyIconButtonTestApprox(t, "badge ring diameter", ringSize.Width, 20, 0.01)

	// 外圈 2px bar 色描边：内圆半径 = 10-2 = 8。
	if got := r.badgeCircle.Size().Width / 2; got != 8 {
		t.Errorf("badge inner radius = %v, want 8", got)
	}
	// 角标对象进入渲染列表且位于图标之后（绘制在最上层）。
	objs := r.Objects()
	if len(objs) != 7 {
		t.Errorf("objects count = %d, want 7 (bg, gradient, border, icon, ring, circle, text)", len(objs))
	}
	// 图标居中：Size=48、IconSize=0 → 48*0.43=20.64。
	cyIconButtonTestApprox(t, "icon size", r.icon.size, 48*0.43, 0.01)
	cyIconButtonTestApprox(t, "icon x", r.icon.Position().X, (48-r.icon.size)/2, 0.01)
	cyIconButtonTestApprox(t, "icon y", r.icon.Position().Y, (48-r.icon.size)/2, 0.01)
	if b.a11yLabel != "打印任务（3 项待打印）" {
		t.Errorf("a11yLabel = %q", b.a11yLabel)
	}
	if got := r.MinSize(); got != fyne.NewSize(48, 48) {
		t.Errorf("MinSize = %v, want 48x48", got)
	}
}

// TC-C20-02：Badge=-1 不绘制角标，按钮区域外无溢出像素。
func TestCyIconButton_TC_C20_02(t *testing.T) {
	test.NewTempApp(t)
	b := NewCyIconButton(CyIconButtonOptions{Icon: "refresh", Kind: "blue", Size: 48, Badge: -1})
	r := cyIconButtonTestRenderer(t, b)
	r.Layout(fyne.NewSize(48, 48))
	if r.badgeVisible() {
		t.Fatal("badge must not be visible when Badge=-1")
	}
	if r.badgeRing != nil || r.badgeCircle != nil {
		t.Error("badge objects should not be created when Badge=-1")
	}
	if len(r.Objects()) != 4 {
		t.Errorf("objects count = %d, want 4", len(r.Objects()))
	}
	for _, o := range r.Objects() {
		p := o.Position()
		s := o.Size()
		if p.X < -0.01 || p.Y < -0.01 || p.X+s.Width > 48.01 || p.Y+s.Height > 48.01 {
			t.Errorf("object %T overflows button bounds: pos=%v size=%v", o, p, s)
		}
	}
}

// TC-C20-03：Badge=0 显示数字「0」的角标（与 -1 区分）。
func TestCyIconButton_TC_C20_03(t *testing.T) {
	test.NewTempApp(t)
	b := NewCyIconButton(CyIconButtonOptions{Icon: "tasks", Kind: "task", Size: 48, Badge: 0})
	r := cyIconButtonTestRenderer(t, b)
	r.Layout(fyne.NewSize(48, 48))
	if !r.badgeVisible() {
		t.Fatal("badge should be visible for Badge=0")
	}
	if r.badgeText.Text != "0" {
		t.Errorf("badge text = %q, want 0", r.badgeText.Text)
	}
}

// TC-C20-04：Selected=true 覆盖 Kind 配色为 #1e40af→#2b55c9 渐变、边 #3b6ae0、白图标。
func TestCyIconButton_TC_C20_04(t *testing.T) {
	test.NewTempApp(t)
	b := NewCyIconButton(CyIconButtonOptions{Icon: "tasks", Kind: "task", Size: 48, Selected: false})
	r := cyIconButtonTestRenderer(t, b)
	r.Layout(fyne.NewSize(48, 48))
	cyIconButtonTestAssertColor(t, "before select bg", r.bg.FillColor, cyIconButtonTaskBg)

	b.selected = true
	b.Refresh()
	r.Layout(fyne.NewSize(48, 48))

	if !r.gradient.Visible() {
		t.Fatal("gradient should be visible when Selected=true")
	}
	if r.bg.Visible() {
		t.Error("solid bg should be hidden when Selected=true")
	}
	cyIconButtonTestAssertColor(t, "selected gradient start", r.gradient.StartColor, cyIconButtonTestNRGBA(TokenColor(BarActiveFrom)))
	cyIconButtonTestAssertColor(t, "selected gradient end", r.gradient.EndColor, cyIconButtonTestNRGBA(TokenColor(BarActiveTo)))
	cyIconButtonTestAssertColor(t, "selected border", r.border.StrokeColor, cyIconButtonSelectedBorder)
	cyIconButtonTestAssertColor(t, "selected icon", r.icon.color, cyIconButtonWhite)
	if r.icon == nil {
		t.Fatal("icon is nil")
	}
}

// TC-C20-05：点击触发 OnTapped 一次；按下期间底色加深一档（plain → #223454）。
func TestCyIconButton_TC_C20_05(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	var pressedDuring bool
	var pressedBg color.Color
	var pressedBorder color.Color
	var btn *CyIconButton
	btn = NewCyIconButton(CyIconButtonOptions{
		Icon: "settings", Kind: "plain", Size: 48,
		OnTapped: func() {
			calls++
			pressedDuring = btn.rend.pressed
			pressedBg = btn.rend.bg.FillColor
			pressedBorder = btn.rend.border.StrokeColor
		},
	})
	r := cyIconButtonTestRenderer(t, btn)
	r.Layout(fyne.NewSize(48, 48))

	test.Tap(btn)
	if calls != 1 {
		t.Fatalf("OnTapped calls = %d, want 1", calls)
	}
	if !pressedDuring {
		t.Error("renderer should be in pressed state during OnTapped")
	}
	cyIconButtonTestAssertColor(t, "pressed bg", pressedBg, cyIconButtonPlainPressBg)
	cyIconButtonTestAssertColor(t, "pressed border", pressedBorder, cyIconButtonPlainPressBd)
	// 点击完成后按下态恢复。
	if r.pressed {
		t.Error("pressed state should be cleared after tap animation")
	}
	cyIconButtonTestAssertColor(t, "normal bg after tap", r.bg.FillColor, cyIconButtonTestNRGBA(TokenColor(Bar2)))

	// 其它 Kind 按下态同样加深一档。
	for _, tc := range []struct {
		kind string
		want color.NRGBA
	}{
		{"blue", cyIconButtonBluePressBg},
		{"red", cyIconButtonRedPressBg},
		{"green", cyIconButtonGreenPressBg},
		{"task", cyIconButtonTaskPressBg},
		{"help", cyIconButtonHelpPressBg},
		{"reprint", cyIconButtonReprintPBg},
		{"logout", cyIconButtonLogoutPBg},
	} {
		bb := NewCyIconButton(CyIconButtonOptions{Icon: "settings", Kind: tc.kind, Size: 48})
		rr := cyIconButtonTestRenderer(t, bb)
		rr.Layout(fyne.NewSize(48, 48))
		rr.setPressed(true)
		cyIconButtonTestAssertColor(t, tc.kind+".pressedBg", rr.bg.FillColor, tc.want)
	}
}

// TC-C20-06：Disabled=true 时点击不回调；整体透明度 0.42。
func TestCyIconButton_TC_C20_06(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	b := NewCyIconButton(CyIconButtonOptions{
		Icon: "settings", Kind: "task", Size: 48, Disabled: true,
		OnTapped: func() { calls++ },
	})
	r := cyIconButtonTestRenderer(t, b)
	r.Layout(fyne.NewSize(48, 48))

	test.Tap(b)
	if calls != 0 {
		t.Fatalf("disabled OnTapped calls = %d, want 0", calls)
	}
	fade := float32(0.42)
	wantAlpha := uint8(float32(0xff) * fade)
	if got := cyIconButtonTestNRGBA(r.bg.FillColor).A; got != wantAlpha {
		t.Errorf("disabled bg alpha = %d, want %d", got, wantAlpha)
	}
	if got := cyIconButtonTestNRGBA(r.border.StrokeColor).A; got != wantAlpha {
		t.Errorf("disabled border alpha = %d, want %d", got, wantAlpha)
	}
	if cyIconButtonTestNRGBA(r.icon.color).A != 0xff {
		t.Error("disabled icon blend should remain renderable (opaque blended color)")
	}
	// 禁用实例的 MinSize 与触摸目标不变。
	if r.MinSize() != fyne.NewSize(48, 48) {
		t.Errorf("disabled MinSize = %v, want 48x48", r.MinSize())
	}
}

// TC-C20-07：7 个顶栏按钮间距 6 时，两位角标完整绘制在按钮边界外且不被相邻按钮遮挡。
func TestCyIconButton_TC_C20_07(t *testing.T) {
	test.NewTempApp(t)
	const gap = float32(6)
	const size = float32(48)
	buttons := make([]fyne.CanvasObject, 0, 7)
	icons := []string{"pause", "refresh", "tasks", "device", "log", "settings", "help"}
	kinds := []string{"red", "blue", "task", "plain", "plain", "plain", "help"}
	var tasks *CyIconButton
	for i := range icons {
		o := CyIconButtonOptions{Icon: icons[i], Kind: kinds[i], Size: size}
		if icons[i] == "tasks" {
			o.Badge = 12
		}
		btn := NewCyIconButton(o)
		if icons[i] == "tasks" {
			tasks = btn
		}
		btn.Move(fyne.NewPos(float32(i)*(size+gap), 10))
		btn.Resize(fyne.NewSize(size, size))
		buttons = append(buttons, btn)
	}
	// 父容器为普通容器而非 Scroll/Clip。
	row := container.NewWithoutLayout(buttons...)
	if _, isScroll := any(row).(*container.Scroll); isScroll {
		t.Fatal("parent container must be a plain container, not Scroll")
	}
	if len(row.Objects) != 7 {
		t.Fatalf("buttons count = %d, want 7", len(row.Objects))
	}

	r := cyIconButtonTestRenderer(t, tasks)
	r.Layout(fyne.NewSize(size, size))

	if !r.badgeVisible() {
		t.Fatal("tasks badge should be visible")
	}
	if r.badgeText.Text != "12" {
		t.Errorf("badge text = %q, want 12", r.badgeText.Text)
	}
	radius := r.badgeRadius()
	if radius <= 10 {
		t.Errorf("two-digit badge radius = %v, want > 10", radius)
	}
	ringPos := r.badgeRing.Position()
	ringSize := r.badgeRing.Size()
	localRight := ringPos.X + ringSize.Width
	localLeft := ringPos.X
	right := taskBadgeAbsRight(tasks, localRight)
	nextLeft := taskBadgeNextLeft(tasks)
	if right > nextLeft+0.01 {
		t.Errorf("badge right edge %v overlaps next button left %v", right, nextLeft)
	}
	if localRight < 48+4.99 || localRight > 48+5.01 {
		t.Errorf("badge overflow right = %v, want 5", localRight-48)
	}
	if localLeft <= 0 {
		t.Errorf("badge left = %v, want inside button bounds", localLeft)
	}
	if top := ringPos.Y; top < -5.01 || top > -4.99 {
		t.Errorf("badge top overflow = %v, want -5", top)
	}
	// 角标文字完整落在内圆内（不裁切）。
	tw := fyne.MeasureText(r.badgeText.Text, 11, fyne.TextStyle{Bold: true}).Width
	if tw/2 > radius-2+0.01 && radius > 10 {
		// 仅当文字宽超过内圆直径时才失败。
		if tw > 2*(radius-2) {
			t.Errorf("badge text width %v exceeds inner diameter %v", tw, 2*(radius-2))
		}
	}
}

func taskBadgeAbsRight(btn *CyIconButton, localRight float32) float32 {
	return btn.Position().X + localRight
}

func taskBadgeNextLeft(btn *CyIconButton) float32 {
	return btn.Position().X + 48 + 6
}

// TC-C20-08：Size=48、IconSize=0 时图标约 21px 居中；IconSize=40 钳制为 32。
func TestCyIconButton_TC_C20_08(t *testing.T) {
	test.NewTempApp(t)
	b := NewCyIconButton(CyIconButtonOptions{Icon: "tasks", Kind: "task", Size: 48, IconSize: 0})
	r := cyIconButtonTestRenderer(t, b)
	r.Layout(fyne.NewSize(48, 48))
	cyIconButtonTestApprox(t, "auto icon size", r.icon.size, 21, 0.5)
	cyIconButtonTestApprox(t, "icon center x", r.icon.Position().X+r.icon.size/2, 24, 0.01)
	cyIconButtonTestApprox(t, "icon center y", r.icon.Position().Y+r.icon.size/2, 24, 0.01)

	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	b2 := NewCyIconButton(CyIconButtonOptions{Icon: "tasks", Kind: "task", Size: 48, IconSize: 40})
	if b2.iconSize != 32 {
		t.Errorf("IconSize 40 clamped = %v, want 32", b2.iconSize)
	}
	r2 := cyIconButtonTestRenderer(t, b2)
	r2.Layout(fyne.NewSize(48, 48))
	if r2.icon.size != 32 {
		t.Errorf("renderer icon size = %v, want 32", r2.icon.size)
	}
	if !strings.Contains(buf.String(), "[C20]") {
		t.Errorf("expected [C20] clamp log, got %q", buf.String())
	}
}

// 补充：8 种 Kind 配色、圆角、尺寸/图标尺寸钳制与非法枚举回退。
func TestCyIconButton_KindPaletteAndBounds(t *testing.T) {
	test.NewTempApp(t)
	cases := []struct {
		kind         string
		bg, bd, icon color.NRGBA
		radius       float32
	}{
		{"plain", cyIconButtonTestNRGBA(TokenColor(Bar2)), cyIconButtonTestNRGBA(TokenColor(BarLine)), cyIconButtonTestNRGBA(TokenColor(BarText)), 10},
		{"blue", cyIconButtonBlueBg, cyIconButtonBlueBd, cyIconButtonBlueIcon, 10},
		{"red", cyIconButtonRedBg, cyIconButtonRedBd, cyIconButtonRedIcon, 10},
		{"green", cyIconButtonGreenBg, cyIconButtonGreenBd, cyIconButtonGreenIcon, 10},
		{"task", cyIconButtonTaskBg, cyIconButtonTaskBd, cyIconButtonTaskIcon, 10},
		{"help", cyIconButtonHelpBg, cyIconButtonHelpBd, cyIconButtonHelpIcon, 10},
		{"reprint", cyIconButtonReprintBg, cyIconButtonReprintBd, cyIconButtonReprintIc, 8},
		{"logout", cyIconButtonLogoutBg, cyIconButtonLogoutBd, cyIconButtonLogoutIc, 10},
	}
	for _, tc := range cases {
		b := NewCyIconButton(CyIconButtonOptions{Icon: "settings", Kind: tc.kind, Size: 48})
		r := cyIconButtonTestRenderer(t, b)
		r.Layout(fyne.NewSize(48, 48))
		cyIconButtonTestAssertColor(t, tc.kind+".bg", r.bg.FillColor, tc.bg)
		cyIconButtonTestAssertColor(t, tc.kind+".border", r.border.StrokeColor, tc.bd)
		cyIconButtonTestAssertColor(t, tc.kind+".icon", r.icon.color, tc.icon)
		if r.border.CornerRadius != tc.radius {
			t.Errorf("%s radius = %v, want %v", tc.kind, r.border.CornerRadius, tc.radius)
		}
	}

	// Size 圆角：48→10、44→9。
	b44 := NewCyIconButton(CyIconButtonOptions{Icon: "reprint", Kind: "task", Size: 44})
	r44 := cyIconButtonTestRenderer(t, b44)
	r44.Layout(fyne.NewSize(44, 44))
	if r44.border.CornerRadius != 9 {
		t.Errorf("Size 44 radius = %v, want 9", r44.border.CornerRadius)
	}
	// Size 越界取边界值。
	if got := NewCyIconButton(CyIconButtonOptions{Size: 10}).size; got != 36 {
		t.Errorf("Size 10 clamped = %v, want 36", got)
	}
	if got := NewCyIconButton(CyIconButtonOptions{Size: 99}).size; got != 56 {
		t.Errorf("Size 99 clamped = %v, want 56", got)
	}
	if got := NewCyIconButton(CyIconButtonOptions{}).size; got != 48 {
		t.Errorf("zero Size = %v, want 48", got)
	}

	// 未知 Kind 回退 plain 并记 [C20]；未知图标按空图标绘制。
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	bUnknown := NewCyIconButton(CyIconButtonOptions{Icon: "nope", Kind: "warp", Size: 48})
	if bUnknown.kind != "plain" {
		t.Errorf("unknown Kind fallback = %q, want plain", bUnknown.kind)
	}
	if bUnknown.icon != "" {
		t.Errorf("unknown Icon = %q, want empty", bUnknown.icon)
	}
	rUnknown := cyIconButtonTestRenderer(t, bUnknown)
	if rUnknown.icon != nil {
		t.Error("unknown icon should not create renderer icon")
	}
	rUnknown.Layout(fyne.NewSize(48, 48))
	if !strings.Contains(buf.String(), "[C20]") {
		t.Errorf("expected [C20] log, got %q", buf.String())
	}
	// 图标尺寸显式下限钳制。
	bMinIcon := NewCyIconButton(CyIconButtonOptions{Icon: "help", Kind: "help", Size: 48, IconSize: 5})
	if bMinIcon.iconSize != 13 {
		t.Errorf("IconSize 5 clamped = %v, want 13", bMinIcon.iconSize)
	}
}
