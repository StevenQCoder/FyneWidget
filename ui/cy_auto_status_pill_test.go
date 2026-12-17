package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func cyAutoPillTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyAutoPillTestRenderer(t *testing.T, p *CyAutoStatusPill) *cyAutoStatusPillRenderer {
	t.Helper()
	wr := test.WidgetRenderer(p)
	r, ok := wr.(*cyAutoStatusPillRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyAutoStatusPillRenderer", wr)
	}
	return r
}

func cyAutoPillTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyAutoPillTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

// cyAutoPillTestOther 模拟点击顶栏其他区域的干扰对象。
type cyAutoPillTestOther struct {
	widget.BaseWidget
	taps int
}

func newCyAutoPillTestOther() *cyAutoPillTestOther {
	o := &cyAutoPillTestOther{}
	o.ExtendBaseWidget(o)
	return o
}

func (o *cyAutoPillTestOther) Tapped(*fyne.PointEvent) { o.taps++ }

func (o *cyAutoPillTestOther) CreateRenderer() fyne.WidgetRenderer {
	o.ExtendBaseWidget(o)
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// TC-C08-01：Running=false 构造并布局 → 琥珀底、主文「手动模式 · 已暂停」、副文为默认 PausedSubText。
func TestCyAutoStatusPill_TC_C08_01(t *testing.T) {
	test.NewTempApp(t)
	p := NewCyAutoStatusPill(CyAutoStatusPillOptions{})
	r := cyAutoPillTestRenderer(t, p)
	size := r.MinSize()
	r.Layout(size)

	cyAutoPillTestAssertColor(t, "paused bg", r.bg.FillColor, cyAutoPillPausedBg)
	cyAutoPillTestAssertColor(t, "paused border", r.bg.StrokeColor, cyAutoPillPausedBorder)
	if r.bg.CornerRadius != 9 {
		t.Errorf("corner radius = %v, want 9", r.bg.CornerRadius)
	}
	if r.bg.StrokeWidth != 1 {
		t.Errorf("border width = %v, want 1", r.bg.StrokeWidth)
	}
	if r.mainText.Text != "手动模式 · 已暂停" {
		t.Errorf("main text = %q, want 手动模式 · 已暂停", r.mainText.Text)
	}
	if r.subText.Text != "手动模式 · 点击「开始」进入无人值守" {
		t.Errorf("sub text = %q, want default PausedSubText", r.subText.Text)
	}
	if r.mainText.TextSize != 13 || !r.mainText.TextStyle.Bold {
		t.Errorf("main text style size=%v bold=%v, want 13 bold", r.mainText.TextSize, r.mainText.TextStyle.Bold)
	}
	if r.subText.TextSize != 11.5 {
		t.Errorf("sub text size = %v, want 11.5", r.subText.TextSize)
	}
	cyAutoPillTestAssertColor(t, "main color", r.mainText.Color, cyAutoPillPausedMain)
	cyAutoPillTestAssertColor(t, "sub color", r.subText.Color, cyAutoPillSubColor)
	cyAutoPillTestAssertColor(t, "dot color", r.dot.FillColor, cyAutoPillPausedDot)
	cyAutoPillTestAssertColor(t, "ring color", r.ring.FillColor, cyAutoPillPausedRing)

	// 触摸基线：高 ≥44、宽随文字（等于 MinSize）；圆点 9px、外环 16px。
	if size.Height < 44 {
		t.Errorf("pill height = %v, want >= 44", size.Height)
	}
	if r.dot.Size() != fyne.NewSize(9, 9) {
		t.Errorf("dot size = %v, want 9x9", r.dot.Size())
	}
	if r.ring.Size() != fyne.NewSize(16, 16) {
		t.Errorf("ring size = %v, want 16x16", r.ring.Size())
	}
	if r.mainText.Position().X <= r.dot.Position().X+r.dot.Size().Width {
		t.Error("main text should be laid out to the right of the dot")
	}
	if r.subText.Position().X <= r.mainText.Position().X {
		t.Error("sub text should be laid out to the right of the main text")
	}
	if r.bg.Size() != size {
		t.Errorf("bg size = %v, want %v", r.bg.Size(), size)
	}
}

// TC-C08-02：SetState(true, "15:08:30") → 绿底、主文「无人值守 · 自动运行中」、副文「最近自动推进 15:08:30」。
func TestCyAutoStatusPill_TC_C08_02(t *testing.T) {
	test.NewTempApp(t)
	p := NewCyAutoStatusPill(CyAutoStatusPillOptions{Running: false})
	r := cyAutoPillTestRenderer(t, p)
	r.Layout(r.MinSize())

	p.SetState(true, "15:08:30")
	r.Layout(r.MinSize())

	cyAutoPillTestAssertColor(t, "running bg", r.bg.FillColor, cyAutoPillRunBg)
	cyAutoPillTestAssertColor(t, "running border", r.bg.StrokeColor, cyAutoPillRunBorder)
	if r.mainText.Text != "无人值守 · 自动运行中" {
		t.Errorf("main text = %q, want 无人值守 · 自动运行中", r.mainText.Text)
	}
	if r.subText.Text != "最近自动推进 15:08:30" {
		t.Errorf("sub text = %q, want 最近自动推进 15:08:30", r.subText.Text)
	}
	cyAutoPillTestAssertColor(t, "main color", r.mainText.Color, cyAutoPillRunMain)
	cyAutoPillTestAssertColor(t, "dot color", r.dot.FillColor, cyAutoPillRunDot)
	cyAutoPillTestAssertColor(t, "ring color", r.ring.FillColor, cyAutoPillRunRing)
	if !p.running || p.lastAutoAt != "15:08:30" {
		t.Errorf("state = (%v,%q), want (true,15:08:30)", p.running, p.lastAutoAt)
	}
	if p.stateRevision != 1 {
		t.Errorf("stateRevision = %d, want 1", p.stateRevision)
	}
}

// TC-C08-03：Running=true, LastAutoAt="" → 副文「已连接 · 自动推进就绪」。
func TestCyAutoStatusPill_TC_C08_03(t *testing.T) {
	test.NewTempApp(t)
	p := NewCyAutoStatusPill(CyAutoStatusPillOptions{Running: true, LastAutoAt: ""})
	r := cyAutoPillTestRenderer(t, p)
	r.Layout(r.MinSize())
	if r.subText.Text != "已连接 · 自动推进就绪" {
		t.Errorf("sub text = %q, want 已连接 · 自动推进就绪", r.subText.Text)
	}
	if r.mainText.Text != "无人值守 · 自动运行中" {
		t.Errorf("main text = %q, want 无人值守 · 自动运行中", r.mainText.Text)
	}
	cyAutoPillTestAssertColor(t, "running bg", r.bg.FillColor, cyAutoPillRunBg)

	// 自定义 PausedSubText 覆盖默认暂停副文。
	p2 := NewCyAutoStatusPill(CyAutoStatusPillOptions{Running: false, PausedSubText: "已暂停 · 请手动开始"})
	r2 := cyAutoPillTestRenderer(t, p2)
	r2.Layout(r2.MinSize())
	if r2.subText.Text != "已暂停 · 请手动开始" {
		t.Errorf("custom paused sub = %q, want 已暂停 · 请手动开始", r2.subText.Text)
	}
}

// TC-C08-04：点击胶囊触发 OnTapped 一次；点击顶栏其他区域不触发。
func TestCyAutoStatusPill_TC_C08_04(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	var pressedDuring bool
	var pressedBg color.Color
	var pill *CyAutoStatusPill
	pill = NewCyAutoStatusPill(CyAutoStatusPillOptions{
		Running: false,
		OnTapped: func() {
			calls++
			pressedDuring = pill.rend.pressed
			pressedBg = pill.rend.bg.FillColor
		},
	})
	r := cyAutoPillTestRenderer(t, pill)
	r.Layout(r.MinSize())

	test.Tap(pill)
	if calls != 1 {
		t.Fatalf("OnTapped calls = %d, want 1", calls)
	}
	if !pressedDuring {
		t.Error("pill should be in pressed state during OnTapped")
	}
	cyAutoPillTestAssertColor(t, "pressed bg", pressedBg, cyAutoPillPausedBgPressed)
	if r.pressed {
		t.Error("pressed state should be cleared after tap animation")
	}

	// 点击顶栏其他区域（另一个可点对象）不触发胶囊回调。
	other := newCyAutoPillTestOther()
	test.Tap(other)
	if other.taps != 1 {
		t.Fatalf("other taps = %d, want 1", other.taps)
	}
	if calls != 1 {
		t.Errorf("pill OnTapped calls after other tap = %d, want 1", calls)
	}

	// 再次点击胶囊再触发一次；胶囊不自行打开/关闭任何弹层（无副作用）。
	test.Tap(pill)
	if calls != 2 {
		t.Errorf("OnTapped calls = %d, want 2", calls)
	}
	if pill.rend.pressed {
		t.Error("pressed state should be cleared after second tap")
	}
}

// TC-C08-05：SetState(true, "15:08:30") 后再次传入相同值 → 不触发重绘（值比较命中）。
func TestCyAutoStatusPill_TC_C08_05(t *testing.T) {
	test.NewTempApp(t)
	p := NewCyAutoStatusPill(CyAutoStatusPillOptions{})
	r := cyAutoPillTestRenderer(t, p)
	r.Layout(r.MinSize())

	p.SetState(true, "15:08:30")
	rev := p.stateRevision
	refreshes := r.refreshCount
	if rev != 1 {
		t.Fatalf("stateRevision after first SetState = %d, want 1", rev)
	}

	p.SetState(true, "15:08:30")
	if p.stateRevision != rev {
		t.Errorf("stateRevision after duplicate SetState = %d, want %d (no-op)", p.stateRevision, rev)
	}
	if r.refreshCount != refreshes {
		t.Errorf("renderer refreshes after duplicate SetState = %d, want %d (no redraw)", r.refreshCount, refreshes)
	}

	// 值变化时才重绘。
	p.SetState(false, "15:08:30")
	if p.stateRevision != rev+1 {
		t.Errorf("stateRevision after change = %d, want %d", p.stateRevision, rev+1)
	}
	if r.refreshCount == refreshes {
		t.Error("renderer should refresh after value change")
	}
	// 手动态忽略过期 LastAutoAt，不显示最近推进时间。
	if r.mainText.Text != "手动模式 · 已暂停" {
		t.Errorf("main text = %q, want 手动模式 · 已暂停", r.mainText.Text)
	}
	if r.subText.Text != cyAutoPillDefaultPausedSub {
		t.Errorf("sub text = %q, want default paused sub", r.subText.Text)
	}
}

// 补充：按压缩放、两态尺寸变化与文本测量一致。
func TestCyAutoStatusPill_LayoutAndSize(t *testing.T) {
	test.NewTempApp(t)
	p := NewCyAutoStatusPill(CyAutoStatusPillOptions{Running: false})
	r := cyAutoPillTestRenderer(t, p)
	r.Layout(r.MinSize())
	r.setPressed(true)
	cyAutoPillTestAssertColor(t, "pressed bg", r.bg.FillColor, cyAutoPillPausedBgPressed)
	r.setPressed(false)

	p.SetState(true, "15:08:30")
	r.Layout(r.MinSize())
	runSize := r.MinSize()
	if runSize.Width <= 0 || runSize.Width < 44 {
		t.Errorf("running MinSize = %v, want width >= 44", runSize)
	}
	if runSize.Height < 44 {
		t.Errorf("running height = %v, want >= 44", runSize.Height)
	}
	// 文本不可换行：布局后主/副文与圆点保持单行水平排布并落在胶囊内。
	if r.subText.Position().X+r.subText.Size().Width > runSize.Width+0.01 {
		t.Errorf("sub text overflows pill: right=%v width=%v", r.subText.Position().X+r.subText.Size().Width, runSize.Width)
	}
	if r.mainText.Position().Y < 0 || r.mainText.Position().Y+r.mainText.Size().Height > runSize.Height+0.01 {
		t.Errorf("main text vertical bounds out of pill: pos=%v size=%v height=%v", r.mainText.Position(), r.mainText.Size(), runSize.Height)
	}
	// 最小高 44 且高度不随断点变化。
	if runSize.Height != cyAutoPillMinHeight {
		t.Errorf("pill height = %v, want min 44 when content line fits", runSize.Height)
	}
}
