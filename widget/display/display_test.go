package display

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/triwin/TriwinFyneWidget/theme"
)

func TestCardMinSizeAndSetters(t *testing.T) {
	test.NewTempApp(t)

	card := NewCard("标题", "副标题", widget.NewLabel("内容"))
	min := card.MinSize()
	if min.Width <= 0 || min.Height <= 0 {
		t.Fatalf("card min size should be positive, got %+v", min)
	}

	// 动态更新不应触发 panic，并应重新计算最小尺寸。
	card.SetTitle("更长的卡片标题用于验证换行")
	card.SetSubtitle("新的副标题")
	card.SetAction(widget.NewButton("更多", nil))
	card.SetContent(widget.NewLabel("替换后的内容"))
	card.Refresh()

	updated := card.MinSize()
	if updated.Width <= 0 || updated.Height <= 0 {
		t.Fatalf("updated card min size should be positive, got %+v", updated)
	}

	card.SetContent(nil)
	card.SetAction(nil)
	card.SetTitle("")
	card.SetSubtitle("")
	if got := card.MinSize(); got.Width < 0 || got.Height < 0 {
		t.Fatalf("empty card min size should not be negative, got %+v", got)
	}
}

func TestCardRendererBuildsHeaderAndBody(t *testing.T) {
	test.NewTempApp(t)

	content := widget.NewLabel("正文")
	action := widget.NewButton("操作", nil)
	card := NewCardWithAction("标题", "副标题", content, action)
	card.Resize(fyne.NewSize(360, 220))

	r := card.CreateRenderer().(*cardRenderer)
	r.Layout(fyne.NewSize(360, 220))

	if len(r.Objects()) != 1 {
		t.Fatalf("card renderer should expose a single root object, got %d", len(r.Objects()))
	}
	if r.bg.FillColor != fynetheme.Color(fynetheme.ColorNameInputBackground) {
		t.Errorf("card background should use input background token")
	}
	if r.bg.CornerRadius != fynetheme.Size(fynetheme.SizeNameCardRadius) {
		t.Errorf("card corner radius should use card radius token")
	}
	if r.MinSize().Width <= 0 {
		t.Errorf("card min size should be positive")
	}
}

func TestTagSettersAndTone(t *testing.T) {
	test.NewTempApp(t)

	tag := NewTag("草稿", theme.ToneNeutral)
	initial := tag.MinSize()
	if initial.Width <= 0 || initial.Height <= 0 {
		t.Fatalf("tag min size should be positive, got %+v", initial)
	}

	r := tag.CreateRenderer().(*tagRenderer)
	if r.label.Text != "草稿" {
		t.Fatalf("label text = %q, want 草稿", r.label.Text)
	}
	if r.label.Color != theme.ToneColor(theme.ToneNeutral) {
		t.Errorf("neutral tag should use foreground tone color")
	}

	tag.SetText("更长的标签文本")
	longer := tag.MinSize()
	if longer.Width <= initial.Width {
		t.Fatalf("tag width should grow with text: %v -> %v", initial.Width, longer.Width)
	}

	tag.SetTone(theme.ToneDanger)
	// 直接使用新渲染器验证 SetTone 后的同步结果。
	r2 := tag.CreateRenderer().(*tagRenderer)
	if r2.label.Color != theme.ToneColor(theme.ToneDanger) {
		t.Errorf("danger tag color not synced")
	}
	wantBg := theme.ToneBackground(theme.ToneDanger).(color.NRGBA)
	gotBg := r2.bg.FillColor.(color.NRGBA)
	if gotBg != wantBg {
		t.Errorf("danger tag background = %+v, want %+v", gotBg, wantBg)
	}
}

func TestTagPillLayout(t *testing.T) {
	test.NewTempApp(t)

	tag := NewTag("已完成", theme.ToneSuccess)
	size := tag.MinSize()
	tag.Resize(size)

	r := tag.CreateRenderer().(*tagRenderer)
	r.Layout(size)
	if r.label.Position().X < 0 || r.label.Position().Y < 0 {
		t.Fatalf("tag label should be placed inside pill, pos=%+v", r.label.Position())
	}
	if r.bg.CornerRadius != size.Height/2 {
		t.Errorf("pill corner radius = %v, want %v", r.bg.CornerRadius, size.Height/2)
	}
}
