package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/StevenQCoder/FyneWidget/ui"
)

func TestPreviewEntriesCoverCompletedLayers(t *testing.T) {
	entries := previewEntries()
	wantIDs := []string{"C01", "C02", "C03", "C04", "C05", "C06", "C07", "C08", "C09", "C10", "C11", "C12", "C13", "C14", "C15", "C16", "C17", "C18", "C19", "C20", "C21", "C22", "C23", "C24", "C25", "C26", "C27", "C28", "C29", "C30", "C31", "C32", "C33", "C34", "C35", "B01", "B02", "B03", "B04", "B05", "B06", "B07", "B08"}
	wantLayers := []string{"01 基础", "01 基础", "02 布局", "02 布局", "02 布局", "02 布局", "03 导航", "03 导航", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "04 数据展示", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "05 交互表单", "06 反馈弹层", "06 反馈弹层", "06 反馈弹层", "06 反馈弹层", "06 反馈弹层", "06 反馈弹层", "07 业务", "07 业务", "07 业务", "07 业务", "07 业务", "07 业务", "07 业务", "07 业务"}
	if len(entries) != len(wantIDs) {
		t.Fatalf("preview entries = %d, want %d", len(entries), len(wantIDs))
	}
	for i, entry := range entries {
		if entry.id != wantIDs[i] {
			t.Errorf("entries[%d].id = %q, want %q", i, entry.id, wantIDs[i])
		}
		if entry.layer != wantLayers[i] {
			t.Errorf("entries[%d].layer = %q, want %q", i, entry.layer, wantLayers[i])
		}
		if entry.name == "" || entry.desc == "" || entry.build == nil {
			t.Errorf("entries[%d] incomplete: %+v", i, entry)
		}
	}
}

func TestPreviewBuildersConstruct(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	th := ui.NewCyTheme(ui.CyThemeOptions{})
	a.Settings().SetTheme(th)
	pc := &previewContext{app: a, theme: th}

	for _, entry := range previewEntries() {
		if obj := entry.build(pc); obj == nil {
			t.Fatalf("%s preview returned nil", entry.id)
		}
	}
	if root := buildPreviewUI(pc); root == nil {
		t.Fatal("buildPreviewUI returned nil")
	}
}

func TestPreviewViewsLayoutAtTargetResolutions(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	th := ui.NewCyTheme(ui.CyThemeOptions{})
	a.Settings().SetTheme(th)
	pc := &previewContext{app: a, theme: th}

	for _, size := range []fyne.Size{fyne.NewSize(1366, 768), fyne.NewSize(1920, 1080)} {
		for _, entry := range previewEntries() {
			w := test.NewWindow(entry.build(pc))
			w.Resize(size)
			w.Close()
		}
		w := test.NewWindow(buildPreviewUI(pc))
		w.Resize(size)
		w.Close()
	}
}
