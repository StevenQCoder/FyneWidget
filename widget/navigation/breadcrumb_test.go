package navigation

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func findNavigationButtons(obj fyne.CanvasObject) []*widget.Button {
	var result []*widget.Button
	switch v := obj.(type) {
	case *widget.Button:
		result = append(result, v)
	case *fyne.Container:
		for _, child := range v.Objects {
			result = append(result, findNavigationButtons(child)...)
		}
	}
	return result
}

func TestBreadcrumbItemsAndCallbacks(t *testing.T) {
	test.NewTempApp(t)

	tapped := 0
	items := []Crumb{
		{Text: "首页", OnTapped: func() { tapped++ }},
		{Text: "项目管理"},
		{Text: "详情"},
	}
	breadcrumb := NewBreadcrumb(items...)

	if min := breadcrumb.MinSize(); min.Width <= 0 || min.Height <= 0 {
		t.Fatalf("breadcrumb min size should be positive, got %+v", min)
	}

	breadcrumb.Resize(fyne.NewSize(420, 40))
	r := breadcrumb.CreateRenderer().(*breadcrumbRenderer)
	r.Layout(fyne.NewSize(420, 40))
	if got := len(r.root.Objects); got != 5 {
		t.Fatalf("3 crumbs + 2 separators should produce 5 objects, got %d", got)
	}

	buttons := findNavigationButtons(r.Objects()[0])
	if len(buttons) != 1 {
		t.Fatalf("only clickable crumbs should be buttons, got %d", len(buttons))
	}
	test.Tap(buttons[0])
	if tapped != 1 {
		t.Fatalf("tapped = %d, want 1", tapped)
	}

	// 修改传入的切片不应影响已经设置的路径。
	items[0].OnTapped = nil
	r2 := breadcrumb.CreateRenderer().(*breadcrumbRenderer)
	if got := len(findNavigationButtons(r2.Objects()[0])); got != 1 {
		t.Fatalf("breadcrumb should keep a copy of items, buttons = %d", got)
	}
}

func TestBreadcrumbSetItems(t *testing.T) {
	test.NewTempApp(t)

	breadcrumb := NewBreadcrumb(Crumb{Text: "首页"})
	breadcrumb.SetItems(
		Crumb{Text: "工作台", OnTapped: func() {}},
		Crumb{Text: "设置", OnTapped: func() {}},
	)

	r := breadcrumb.CreateRenderer().(*breadcrumbRenderer)
	if got := len(r.root.Objects); got != 3 {
		t.Fatalf("2 crumbs + 1 separator should produce 3 objects, got %d", got)
	}
	buttons := findNavigationButtons(r.Objects()[0])
	if len(buttons) != 2 {
		t.Fatalf("both crumbs are clickable, buttons = %d", len(buttons))
	}
	if buttons[0].Text != "工作台" || buttons[1].Text != "设置" {
		t.Errorf("unexpected button texts: %q / %q", buttons[0].Text, buttons[1].Text)
	}

	breadcrumb.SetItems()
	r2 := breadcrumb.CreateRenderer().(*breadcrumbRenderer)
	if len(r2.root.Objects) != 0 {
		t.Fatalf("empty breadcrumb should have no objects, got %d", len(r2.root.Objects))
	}
}
