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

func cyEmptyTestRenderer(t *testing.T, e *CyEmpty) *cyEmptyRenderer {
	t.Helper()
	wr := test.WidgetRenderer(e)
	r, ok := wr.(*cyEmptyRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyEmptyRenderer", wr)
	}
	return r
}

func cyEmptyTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

// TC-C14-01：给定发货空态参数，布局后图标 40、标题与说明居中显示，文案逐字一致。
func TestCyEmpty_TC_C14_01(t *testing.T) {
	test.NewTempApp(t)
	e := NewCyEmpty(CyEmptyOptions{
		Icon:        "box",
		Title:       "暂无发货任务",
		Description: "配置任务地址后将自动拉取",
	})
	r := cyEmptyTestRenderer(t, e)
	r.Layout(fyne.NewSize(480, 220))

	if r.icon.MinSize().Width != 40 || r.icon.MinSize().Height != 40 {
		t.Errorf("icon size = %v, want 40x40", r.icon.MinSize())
	}
	if r.icon.Resource != cyIconResource("box", cyEmptyIconColor, cyIconDefaultStroke) {
		t.Error("icon resource should use C02 box glyph with spec icon color")
	}
	if r.block.Size().Width != 48 || r.block.Size().Height != 48 {
		t.Errorf("icon block = %v, want 48x48", r.block.Size())
	}
	if r.block.CornerRadius != 12 {
		t.Errorf("icon block radius = %v, want 12", r.block.CornerRadius)
	}
	if got := cyEmptyTestNRGBA(r.block.FillColor); got != cyEmptyTestNRGBA(TokenColor(Surface2)) {
		t.Errorf("icon block fill = %+v, want surface2 %+v", got, cyEmptyTestNRGBA(TokenColor(Surface2)))
	}
	if got := cyEmptyTestNRGBA(r.block.StrokeColor); got != cyEmptyTestNRGBA(TokenColor(Border)) {
		t.Errorf("icon block stroke = %+v, want border %+v", got, cyEmptyTestNRGBA(TokenColor(Border)))
	}
	if r.block.StrokeWidth != 1 {
		t.Errorf("icon block stroke width = %v, want 1", r.block.StrokeWidth)
	}
	if r.title.Text != "暂无发货任务" || !r.title.TextStyle.Bold {
		t.Errorf("title = %q bold=%v, want 暂无发货任务 bold=true", r.title.Text, r.title.TextStyle.Bold)
	}
	if r.title.TextSize != 14 {
		t.Errorf("title size = %v, want 14", r.title.TextSize)
	}
	if r.title.Alignment != fyne.TextAlignCenter {
		t.Errorf("title alignment = %v, want center", r.title.Alignment)
	}
	if got := cyEmptyTestNRGBA(r.title.Color); got != cyEmptyTestNRGBA(TokenColor(Text2)) {
		t.Errorf("title color = %+v, want text2", got)
	}
	if len(r.desc) != 1 || r.desc[0].Text != "配置任务地址后将自动拉取" {
		t.Fatalf("desc = %v, want single line 配置任务地址后将自动拉取", r.desc)
	}
	if r.desc[0].Alignment != fyne.TextAlignCenter {
		t.Errorf("desc alignment = %v, want center", r.desc[0].Alignment)
	}
	if r.desc[0].TextSize != 12.5 {
		t.Errorf("desc size = %v, want 12.5", r.desc[0].TextSize)
	}
	if got := cyEmptyTestNRGBA(r.desc[0].Color); got != cyEmptyTestNRGBA(TokenColor(Text3)) {
		t.Errorf("desc color = %+v, want text3", got)
	}
	// 水平居中：图标块中心与容器中心一致；标题/说明中心与容器中心一致。
	if diff := (r.block.Position().X + r.block.Size().Width/2) - 240; diff > 0.5 || diff < -0.5 {
		t.Errorf("icon block center x = %v, want 240", r.block.Position().X+r.block.Size().Width/2)
	}
	titleCenter := r.title.Position().X + fyne.MeasureText(r.title.Text, r.title.TextSize, r.title.TextStyle).Width/2
	if diff := titleCenter - 240; diff > 0.5 || diff < -0.5 {
		t.Errorf("title center x = %v, want 240", titleCenter)
	}
	descCenter := r.desc[0].Position().X + fyne.MeasureText(r.desc[0].Text, r.desc[0].TextSize, r.desc[0].TextStyle).Width/2
	if diff := descCenter - 240; diff > 0.5 || diff < -0.5 {
		t.Errorf("desc center x = %v, want 240", descCenter)
	}
	if r.icon.Position().X < r.block.Position().X || r.icon.Position().Y < r.block.Position().Y {
		t.Errorf("icon should be inside block: icon=%v block=%v", r.icon.Position(), r.block.Position())
	}
	// 默认最小高约 150。
	if h := r.MinSize().Height; h < 130 {
		t.Errorf("MinSize height = %v, want >= 130", h)
	}
}

// TC-C14-02：Compact 时图标 28、上下留白 14，高度较普通态明显减小。
func TestCyEmpty_TC_C14_02(t *testing.T) {
	test.NewTempApp(t)
	normal := NewCyEmpty(CyEmptyOptions{Icon: "tasks", Title: "打印队列为空", Description: "可通过「重新打印」把历史任务重新加入队列"})
	compact := NewCyEmpty(CyEmptyOptions{Icon: "tasks", Title: "打印队列为空", Description: "可通过「重新打印」把历史任务重新加入队列", Compact: true})
	rn := cyEmptyTestRenderer(t, normal)
	rc := cyEmptyTestRenderer(t, compact)
	rn.Layout(rn.MinSize())
	rc.Layout(rc.MinSize())

	if rn.icon.MinSize().Width != 40 {
		t.Errorf("normal icon size = %v, want 40", rn.icon.MinSize().Width)
	}
	if rc.icon.MinSize().Width != 28 {
		t.Errorf("compact icon size = %v, want 28", rc.icon.MinSize().Width)
	}
	if rc.block.Size().Width != 36 {
		t.Errorf("compact block size = %v, want 36", rc.block.Size().Width)
	}
	// 上下留白：normal 24，compact 14，紧凑态高度显著减小。
	normalTop := rn.block.Position().Y
	compactTop := rc.block.Position().Y
	if normalTop != 24 {
		t.Errorf("normal top padding = %v, want 24", normalTop)
	}
	if compactTop != 14 {
		t.Errorf("compact top padding = %v, want 14", compactTop)
	}
	normalH := rn.MinSize().Height
	compactH := rc.MinSize().Height
	if normalH < 150-0.01 {
		t.Errorf("normal MinSize height = %v, want >= 150", normalH)
	}
	if compactH < 130-0.01 {
		t.Errorf("compact MinSize height = %v, want >= 130", compactH)
	}
	if compactH >= normalH {
		t.Errorf("compact MinSize height %v should be smaller than normal %v", compactH, normalH)
	}
}

// TC-C14-03：6 组空态文案与规格 §5 C14 原文逐字一致（含标点「。」），无改写。
func TestCyEmpty_TC_C14_03(t *testing.T) {
	test.NewTempApp(t)
	cases := []struct {
		icon, title, desc string
	}{
		{"box", "暂无发货任务", "配置任务地址后将自动拉取"},
		{"check", "设备当前空闲", "队列中的任务将自动开始打印"},
		{"tasks", "打印队列为空", "可通过「重新打印」把历史任务重新加入队列"},
		{"clock", "暂无相关记录", "切换上方筛选条件查看其他状态"},
		{"search", "未查询到匹配记录", "请调整时间范围或关键字；扫码查询支持发货单号、创盈编码、快递面单（快递号）。"},
		{"log", "暂无操作记录", "执行相关操作后会自动记录在此处。"},
	}
	for i, tc := range cases {
		e := NewCyEmpty(CyEmptyOptions{Icon: tc.icon, Title: tc.title, Description: tc.desc})
		r := cyEmptyTestRenderer(t, e)
		r.Layout(fyne.NewSize(600, 220))
		if e.icon != tc.icon {
			t.Errorf("case %d icon = %q, want %q", i+1, e.icon, tc.icon)
		}
		if r.title.Text != tc.title {
			t.Errorf("case %d title = %q, want %q", i+1, r.title.Text, tc.title)
		}
		var got strings.Builder
		for _, d := range r.desc {
			got.WriteString(d.Text)
		}
		if got.String() != tc.desc {
			t.Errorf("case %d desc = %q, want %q", i+1, got.String(), tc.desc)
		}
	}
}

// TC-C14-04：Description 为空时只显示图标与标题，不 panic。
func TestCyEmpty_TC_C14_04(t *testing.T) {
	test.NewTempApp(t)
	e := NewCyEmpty(CyEmptyOptions{Icon: "search", Title: "未查询到匹配记录"})
	r := cyEmptyTestRenderer(t, e)
	r.Layout(fyne.NewSize(400, 180))
	if len(r.desc) != 0 {
		t.Errorf("desc lines = %d, want 0", len(r.desc))
	}
	if r.title.Text != "未查询到匹配记录" {
		t.Errorf("title = %q", r.title.Text)
	}
	if r.icon == nil {
		t.Fatal("icon should still be rendered")
	}
	if len(r.Objects()) != 3 {
		t.Errorf("objects = %d, want 3 (block, icon, title)", len(r.Objects()))
	}
	// 说明可换行：长文本在有限宽度内折行且不溢出。
	long := NewCyEmpty(CyEmptyOptions{Icon: "log", Title: "暂无操作记录", Description: "执行相关操作后会自动记录在此处。请调整时间范围或关键字；扫码查询支持发货单号、创盈编码、快递面单（快递号）。"})
	rl := cyEmptyTestRenderer(t, long)
	rl.Layout(fyne.NewSize(220, 200))
	if len(rl.desc) < 2 {
		t.Errorf("long desc lines = %d, want wrapped multiple lines", len(rl.desc))
	}
	for _, d := range rl.desc {
		w := fyne.MeasureText(d.Text, d.TextSize, d.TextStyle).Width
		if w > 220-2*cyEmptyPadH+0.5 {
			t.Errorf("desc line %q width %v exceeds available width %v", d.Text, w, 220-2*cyEmptyPadH)
		}
	}
}

// 边界：未知图标回退 info 并记录含组件号的日志；组件不实现 Tappable。
func TestCyEmpty_InvalidIconAndNotTappable(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	e := NewCyEmpty(CyEmptyOptions{Icon: "no-such-icon", Title: "空"})
	if e.icon != "info" {
		t.Errorf("invalid icon fallback = %q, want info", e.icon)
	}
	if !strings.Contains(buf.String(), "[C14]") {
		t.Errorf("log = %q, want [C14] warning", buf.String())
	}
	if _, ok := any(e).(fyne.Tappable); ok {
		t.Error("CyEmpty must not be tappable")
	}
}
