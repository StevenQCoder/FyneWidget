package feedback

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/triwin/TriwinFyneWidget/theme"
)

func findButtons(obj fyne.CanvasObject) []*widget.Button {
	var result []*widget.Button
	switch v := obj.(type) {
	case *widget.Button:
		result = append(result, v)
	case *fyne.Container:
		for _, child := range v.Objects {
			result = append(result, findButtons(child)...)
		}
	}
	return result
}

func TestBannerSettersAndTone(t *testing.T) {
	test.NewTempApp(t)

	banner := NewBanner("提示", "请检查输入内容", theme.TonePrimary)
	min := banner.MinSize()
	if min.Width <= 0 || min.Height <= 0 {
		t.Fatalf("banner min size should be positive, got %+v", min)
	}

	banner.SetTitle("成功")
	banner.SetMessage("保存完成")
	banner.SetTone(theme.ToneSuccess)
	banner.SetOnDismiss(nil)
	if got := banner.MinSize(); got.Width <= 0 || got.Height <= 0 {
		t.Fatalf("updated banner min size should be positive, got %+v", got)
	}

	banner.Resize(fyne.NewSize(420, 120))
	r := banner.CreateRenderer().(*bannerRenderer)
	r.Layout(fyne.NewSize(420, 120))

	gotBg, ok := r.bg.FillColor.(color.NRGBA)
	if !ok {
		t.Fatalf("unexpected background color type %T", r.bg.FillColor)
	}
	wantBg := theme.ToneBackground(theme.ToneSuccess).(color.NRGBA)
	if gotBg != wantBg {
		t.Errorf("banner background = %+v, want %+v", gotBg, wantBg)
	}
	if r.bg.CornerRadius != fynetheme.Size(fynetheme.SizeNameInputRadius) {
		t.Errorf("banner corner radius should use input radius token")
	}
	if len(findButtons(r.Objects()[0])) != 0 {
		t.Errorf("banner without dismiss handler should not render close button")
	}
}

func TestBannerDismissCallback(t *testing.T) {
	test.NewTempApp(t)

	dismissed := 0
	banner := NewBanner("提示", "确认继续？", theme.ToneWarning)
	banner.SetOnDismiss(func() { dismissed++ })

	banner.Resize(fyne.NewSize(420, 120))
	r := banner.CreateRenderer().(*bannerRenderer)
	r.Layout(fyne.NewSize(420, 120))
	buttons := findButtons(r.Objects()[0])
	if len(buttons) != 1 {
		t.Fatalf("banner with dismiss handler should render one close button, got %d", len(buttons))
	}
	test.Tap(buttons[0])
	if dismissed != 1 {
		t.Fatalf("dismissed = %d, want 1", dismissed)
	}
}

func TestEmptyStateActionAndUpdates(t *testing.T) {
	test.NewTempApp(t)

	clicks := 0
	state := NewEmptyState(fynetheme.FolderOpenIcon(), "暂无数据", "创建第一条记录后会显示在这里")
	state.SetAction("新建记录", func() { clicks++ })

	min := state.MinSize()
	if min.Width <= 0 || min.Height <= 0 {
		t.Fatalf("empty state min size should be positive, got %+v", min)
	}

	state.Resize(fyne.NewSize(480, 360))
	r := state.CreateRenderer().(*emptyStateRenderer)
	r.Layout(fyne.NewSize(480, 360))
	buttons := findButtons(r.Objects()[0])
	if len(buttons) != 1 {
		t.Fatalf("empty state should render one action button, got %d", len(buttons))
	}
	test.Tap(buttons[0])
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}

	state.SetAction("", nil)
	state.SetTitle("没有匹配的结果")
	state.SetDescription("请尝试其他关键词")
	state.SetIcon(nil)

	r2 := state.CreateRenderer().(*emptyStateRenderer)
	r2.Layout(fyne.NewSize(480, 360))
	if got := len(findButtons(r2.Objects()[0])); got != 0 {
		t.Fatalf("removed action should not render buttons, got %d", got)
	}
	if got := r2.MinSize(); got.Width <= 0 || got.Height <= 0 {
		t.Fatalf("updated empty state min size should be positive, got %+v", got)
	}
}
