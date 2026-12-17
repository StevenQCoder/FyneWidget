package input

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestFormFieldHelperAndError(t *testing.T) {
	test.NewTempApp(t)

	field := NewFormField("邮箱", widget.NewEntry())
	field.SetHelper("请输入常用邮箱")
	if min := field.MinSize(); min.Width <= 0 || min.Height <= 0 {
		t.Fatalf("form field min size should be positive, got %+v", min)
	}

	r := field.CreateRenderer().(*fieldRenderer)
	if r.message.Hidden {
		t.Fatal("helper message should be visible")
	}
	if r.message.Text != "请输入常用邮箱" {
		t.Fatalf("helper text = %q", r.message.Text)
	}
	if r.message.Importance != widget.LowImportance {
		t.Errorf("helper importance = %v, want low", r.message.Importance)
	}

	field.SetError("邮箱格式不正确")
	r2 := field.CreateRenderer().(*fieldRenderer)
	if r2.message.Text != "邮箱格式不正确" {
		t.Fatalf("error text = %q", r2.message.Text)
	}
	if r2.message.Importance != widget.DangerImportance {
		t.Errorf("error importance = %v, want danger", r2.message.Importance)
	}

	field.ClearError()
	r3 := field.CreateRenderer().(*fieldRenderer)
	if r3.message.Text != "请输入常用邮箱" {
		t.Fatalf("helper should be restored after ClearError, got %q", r3.message.Text)
	}

	field.SetLabel("")
	field.SetField(nil)
	r4 := field.CreateRenderer().(*fieldRenderer)
	if len(r4.root.Objects) != 1 {
		t.Fatalf("empty label and field should leave only helper message, got %d objects", len(r4.root.Objects))
	}
}

func TestSearchEntryCallbacksAndClear(t *testing.T) {
	test.NewTempApp(t)

	var changed []string
	var searched []string
	search := NewSearchEntry("搜索")
	search.OnChanged = func(query string) { changed = append(changed, query) }
	search.OnSearch = func(query string) { searched = append(searched, query) }

	if search.clear.Visible() {
		t.Fatal("clear button should be hidden for empty query")
	}

	search.SetText("abc")
	if search.Text() != "abc" {
		t.Fatalf("text = %q, want abc", search.Text())
	}
	if len(changed) != 1 || changed[0] != "abc" {
		t.Fatalf("OnChanged calls = %v, want [abc]", changed)
	}
	if !search.clear.Visible() {
		t.Fatal("clear button should be visible after typing")
	}

	if search.entry.OnSubmitted == nil {
		t.Fatal("entry submit handler should be wired")
	}
	search.entry.OnSubmitted("abc")
	if len(searched) != 1 || searched[0] != "abc" {
		t.Fatalf("OnSearch calls = %v, want [abc]", searched)
	}

	test.Tap(search.clear)
	if search.Text() != "" {
		t.Fatalf("query should be cleared, got %q", search.Text())
	}
	if search.clear.Visible() {
		t.Fatal("clear button should be hidden after clearing")
	}
	if len(changed) != 2 || changed[1] != "" {
		t.Fatalf("OnChanged calls after clear = %v, want [abc \"\"]", changed)
	}
	if len(searched) != 2 || searched[1] != "" {
		t.Fatalf("OnSearch calls after clear = %v, want [abc \"\"]", searched)
	}

	// 空文本再次触发清除不应重复回调。
	test.Tap(search.clear)
	if len(searched) != 2 {
		t.Fatalf("clearing empty query should not trigger OnSearch, got %v", searched)
	}

	search.Resize(fyne.NewSize(280, 40))
	r := search.CreateRenderer().(*searchRenderer)
	r.Layout(fyne.NewSize(280, 40))
	if min := r.MinSize(); min.Width <= 0 || min.Height <= 0 {
		t.Fatalf("search entry min size should be positive, got %+v", min)
	}
	if len(r.Objects()) != 1 {
		t.Fatalf("search renderer should expose one root object")
	}
	if search.Entry() != search.entry {
		t.Fatal("Entry() should expose underlying entry")
	}
}
