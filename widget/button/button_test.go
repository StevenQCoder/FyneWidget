package button

import (
	"testing"

	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestConstructorsSetImportance(t *testing.T) {
	cases := []struct {
		name string
		got  *widget.Button
		want widget.Importance
	}{
		{"primary", Primary("保存", nil), widget.HighImportance},
		{"secondary", Secondary("取消", nil), widget.MediumImportance},
		{"subtle", Subtle("详情", nil), widget.LowImportance},
		{"success", Success("通过", nil), widget.SuccessImportance},
		{"warning", Warning("稍后", nil), widget.WarningImportance},
		{"danger", Danger("删除", nil), widget.DangerImportance},
	}
	for _, tc := range cases {
		if tc.got.Importance != tc.want {
			t.Errorf("%s: importance = %v, want %v", tc.name, tc.got.Importance, tc.want)
		}
		if tc.got.Text == "" {
			t.Errorf("%s: text should be set", tc.name)
		}
	}
}

func TestOptions(t *testing.T) {
	test.NewTempApp(t)

	tapped := 0
	b := Primary(
		"提交",
		func() { tapped++ },
		WithIcon(fynetheme.DocumentSaveIcon()),
		WithAlignment(widget.ButtonAlignTrailing),
	)
	if b.Icon == nil {
		t.Fatal("icon should be configured")
	}
	if b.IconPlacement != widget.ButtonIconLeadingText {
		t.Fatalf("icon placement = %v, want leading", b.IconPlacement)
	}
	if b.Alignment != widget.ButtonAlignTrailing {
		t.Fatalf("alignment = %v, want trailing", b.Alignment)
	}

	test.Tap(b)
	if tapped != 1 {
		t.Fatalf("tapped = %d, want 1", tapped)
	}

	disabled := Secondary("禁用", func() { tapped++ }, WithDisabled(true))
	if !disabled.Disabled() {
		t.Fatal("button should be disabled")
	}
	test.Tap(disabled)
	if tapped != 1 {
		t.Fatalf("disabled button should not invoke callback, tapped = %d", tapped)
	}
}
