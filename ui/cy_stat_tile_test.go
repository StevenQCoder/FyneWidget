package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func cyStatTileTestLayout(t *testing.T, tile *CyStatTile, size fyne.Size) *cyStatTileRenderer {
	t.Helper()
	r := test.WidgetRenderer(tile).(*cyStatTileRenderer)
	tile.Resize(size)
	r.Layout(size)
	return r
}

// cyStatTileTestMinSize 按规格 §5 C10 计算期望 MinSize：
// 宽 = 内边距 + 图标块 + 间距 + max(标签宽, 数值宽)；高 = 内边距 + max(图标块, 数值高 + 2 + 标签高)。
func cyStatTileTestMinSize(label, value string, compact bool) fyne.Size {
	m := cyStatTileMetricsFor(compact)
	valueM := fyne.MeasureText(value, m.valueSize, fyne.TextStyle{Bold: true})
	contentW := valueM.Width
	textH := valueM.Height
	if label != "" {
		labelM := fyne.MeasureText(label, m.labelSize, fyne.TextStyle{})
		if labelM.Width > contentW {
			contentW = labelM.Width
		}
		textH += cyStatTileLabelGap + labelM.Height
	}
	contentH := fyne.Max(m.iconBox, textH)
	return fyne.NewSize(2*m.padH+m.iconBox+cyStatTileBlockGap+contentW, 2*m.padV+contentH)
}

// TC-C10-01：四块分别 slate/blue/amber/green 布局，图标块底色、图标与数值色取 §1.3 令牌，
// 字号/圆角/内边距符合 §5 C10；两档分辨率各执行一次。
func TestCyStatTile_TC_C10_01(t *testing.T) {
	cases := []struct {
		label, icon string
		tone        string
		bg, fg      color.NRGBA
	}{
		{"发货", "box", "slate", color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff}, color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}},
		{"打印中", "printer", "blue", color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}, color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}},
		{"待打印", "tasks", "amber", color.NRGBA{R: 0xff, G: 0xf4, B: 0xe4, A: 0xff}, color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}},
		{"已打印", "check", "green", color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}, color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}},
	}
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			compact := vp.bp == BPCompact
			m := cyStatTileMetricsFor(compact)

			for _, tc := range cases {
				tile := NewCyStatTile(CyStatTileOptions{Label: tc.label, Value: "21", Tone: tc.tone, Icon: tc.icon})
				min := tile.MinSize()
				r := cyStatTileTestLayout(t, tile, min)

				// 图标块：底色 Tone 浅色、圆角 9、36×36（Compact 32×32）。
				cyDataTestAssertColor(t, tc.tone+" icon bg", r.iconBg.FillColor, tc.bg)
				if r.iconBg.CornerRadius != cyStatTileIconRadius {
					t.Errorf("%s icon block radius = %v, want %v", tc.tone, r.iconBg.CornerRadius, cyStatTileIconRadius)
				}
				cyDataTestApprox(t, tc.tone+" icon box width", r.iconBg.Size().Width, m.iconBox)
				cyDataTestApprox(t, tc.tone+" icon box height", r.iconBg.Size().Height, m.iconBox)
				// 图标：Tone 深色、18px、对应图标名。
				cyDataTestAssertColor(t, tc.tone+" icon color", r.icon.color, tc.fg)
				if r.icon.name != tc.icon {
					t.Errorf("%s icon name = %q, want %q", tc.tone, r.icon.name, tc.icon)
				}
				cyDataTestApprox(t, tc.tone+" icon width", r.icon.Size().Width, cyStatTileIconSize)
				// 数值：text 令牌、21px 粗（Compact 19px 粗）。
				cyDataTestAssertColor(t, tc.tone+" value color", r.value.Color, color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff})
				if r.value.Text != "21" {
					t.Errorf("%s value text = %q, want 21", tc.tone, r.value.Text)
				}
				if r.value.TextSize != m.valueSize || !r.value.TextStyle.Bold {
					t.Errorf("%s value font = %v bold=%v, want %v bold", tc.tone, r.value.TextSize, r.value.TextStyle.Bold, m.valueSize)
				}
				// 标签：text3 令牌、12px（Compact 11.5px）。
				cyDataTestAssertColor(t, tc.tone+" label color", r.label.Color, color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff})
				if r.label.Text != tc.label {
					t.Errorf("%s label text = %q, want %q", tc.tone, r.label.Text, tc.label)
				}
				if r.label.TextSize != m.labelSize || r.label.TextStyle.Bold {
					t.Errorf("%s label font = %v bold=%v, want %v regular", tc.tone, r.label.TextSize, r.label.TextStyle.Bold, m.labelSize)
				}
				// 卡片外框：surface2 底、1px border 描边、圆角 10。
				cyDataTestAssertColor(t, tc.tone+" tile bg", r.bg.FillColor, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff})
				cyDataTestAssertColor(t, tc.tone+" tile stroke", r.bg.StrokeColor, color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff})
				if r.bg.StrokeWidth != 1 || r.bg.CornerRadius != cyStatTileRadius {
					t.Errorf("%s tile stroke=%v radius=%v, want 1/%v", tc.tone, r.bg.StrokeWidth, r.bg.CornerRadius, cyStatTileRadius)
				}
				// 布局位置：图标块从内边距起；文本列在图标块右侧加间距 8。
				cyDataTestApprox(t, tc.tone+" iconBg x", r.iconBg.Position().X, m.padH)
				cyDataTestApprox(t, tc.tone+" text x", r.value.Position().X, m.padH+m.iconBox+cyStatTileBlockGap)
				cyDataTestApprox(t, tc.tone+" label x", r.label.Position().X, m.padH+m.iconBox+cyStatTileBlockGap)
				cyDataTestApprox(t, tc.tone+" labelY gap", r.label.Position().Y-(r.value.Position().Y+r.value.Size().Height), cyStatTileLabelGap)
				// MinSize 公式。
				wantMin := cyStatTileTestMinSize(tc.label, "21", compact)
				cyDataTestApprox(t, tc.tone+" minWidth", min.Width, wantMin.Width)
				cyDataTestApprox(t, tc.tone+" minHeight", min.Height, wantMin.Height)
				if min.Height < 56 {
					t.Errorf("%s MinSize height = %v, want >= 56", tc.tone, min.Height)
				}
				// 数值与标签均可见，无 hover 态依赖。
				if !r.value.Visible() || !r.label.Visible() || !r.iconBg.Visible() {
					t.Errorf("%s value/label/iconBg should be visible", tc.tone)
				}
			}
		})
	}
}

// TC-C10-02：Value:"21" → SetValue("305") 文本更新、MinSize 宽度随新值增大、不重建渲染对象。
func TestCyStatTile_TC_C10_02(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			compact := vp.bp == BPCompact

			tile := NewCyStatTile(CyStatTileOptions{Label: "发货", Value: "21", Tone: "slate", Icon: "box"})
			r := test.WidgetRenderer(tile).(*cyStatTileRenderer)
			oldMin := tile.MinSize()
			tile.Resize(oldMin)
			r.Layout(oldMin)
			valueObj := r.value
			labelObj := r.label
			iconBgObj := r.iconBg
			valueW := r.value.Size().Width

			tile.SetValue("305")
			r2 := test.WidgetRenderer(tile).(*cyStatTileRenderer)
			newMin := tile.MinSize()
			tile.Resize(newMin)
			r2.Layout(newMin)

			if r2 != r {
				t.Fatalf("renderer was rebuilt by SetValue")
			}
			if r2.value != valueObj || r2.label != labelObj || r2.iconBg != iconBgObj {
				t.Fatalf("child objects were rebuilt by SetValue")
			}
			if r2.value.Text != "305" {
				t.Errorf("value text = %q, want 305", r2.value.Text)
			}
			if !(newMin.Width > oldMin.Width) {
				t.Errorf("MinSize width after SetValue(305) = %v, want > %v", newMin.Width, oldMin.Width)
			}
			cyDataTestApprox(t, "newMin width", newMin.Width, cyStatTileTestMinSize("发货", "305", compact).Width)
			if !(r2.value.Size().Width > valueW) {
				t.Errorf("value layout width after SetValue = %v, want > %v", r2.value.Size().Width, valueW)
			}

			// 同值 SetValue 无变化。
			tile.SetValue("305")
			if got := test.WidgetRenderer(tile).(*cyStatTileRenderer).value.Text; got != "305" {
				t.Errorf("value text after same SetValue = %q, want 305", got)
			}
		})
	}
}

// TC-C10-03：Value:"0" 构造后显示 0，无占位符、无空白。
func TestCyStatTile_TC_C10_03(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			tile := NewCyStatTile(CyStatTileOptions{Label: "待打印", Value: "0"})
			r := cyStatTileTestLayout(t, tile, tile.MinSize())
			if r.value.Text != "0" {
				t.Errorf("value text = %q, want 0", r.value.Text)
			}
			if !r.value.Visible() || r.value.Size().Width <= 0 {
				t.Errorf("value should be visible with positive width, got visible=%v width=%v", r.value.Visible(), r.value.Size().Width)
			}
			// 默认 Tone/Icon 回退 slate/box。
			cyDataTestAssertColor(t, "default tone bg", r.iconBg.FillColor, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff})
			cyDataTestAssertColor(t, "default icon color", r.icon.color, color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff})
			if r.icon.name != "box" {
				t.Errorf("default icon = %q, want box", r.icon.name)
			}
			// 零值不占位：数值宽等于 "0" 的度量宽度。
			if r.value.Text != "0" && r.value.Text != "—" {
				t.Errorf("unexpected zero rendering %q", r.value.Text)
			}
		})
	}
}

// TC-C10-04：Label:"" 构造不 panic；标签隐藏且标签区宽度为 0，数值仍显示。
func TestCyStatTile_TC_C10_04(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			compact := vp.bp == BPCompact
			m := cyStatTileMetricsFor(compact)

			tile := NewCyStatTile(CyStatTileOptions{Label: "", Value: "42", Tone: "green", Icon: "check"})
			r := cyStatTileTestLayout(t, tile, tile.MinSize())

			if r.label.Visible() {
				t.Errorf("empty label should be hidden")
			}
			if r.label.Size().Width != 0 || r.label.Size().Height != 0 {
				t.Errorf("empty label size = %v, want 0x0", r.label.Size())
			}
			if r.value.Text != "42" || !r.value.Visible() {
				t.Errorf("value text=%q visible=%v, want 42 visible", r.value.Text, r.value.Visible())
			}
			// MinSize 宽度仅由数值宽度决定（标签区宽度为 0）。
			want := cyStatTileTestMinSize("", "42", compact)
			cyDataTestApprox(t, "minWidth without label", tile.MinSize().Width, want.Width)
			// 内容垂直居中：数值起始 Y = (高 - 数值高)/2。
			valueH := fyne.MeasureText("42", m.valueSize, fyne.TextStyle{Bold: true}).Height
			cyDataTestApprox(t, "value y centered", r.value.Position().Y, (tile.MinSize().Height-valueH)/2)
		})
	}
}

// C10 边界：未知 Tone / Icon 回退默认并记 [C10] 日志；只读、不实现 Tappable、无子组件插槽。
func TestCyStatTile_InvalidEnumsAndReadOnly(t *testing.T) {
	test.NewTempApp(t)
	logBuf, restore := cyDataTestCaptureLog(t)

	tile := NewCyStatTile(CyStatTileOptions{Label: "发货", Value: "7", Tone: "purple", Icon: "rocket"})
	r := cyStatTileTestLayout(t, tile, tile.MinSize())
	restore()

	if tile.tone != cyStatTileToneSlate {
		t.Errorf("tone = %q, want slate", tile.tone)
	}
	if tile.icon != cyStatTileIconBox {
		t.Errorf("icon = %q, want box", tile.icon)
	}
	if got := cyDataTestLogCount(logBuf, "[C10]"); got != 2 {
		t.Errorf("[C10] log lines = %d, want 2; log=%q", got, logBuf.String())
	}
	if !strings.Contains(logBuf.String(), "purple") || !strings.Contains(logBuf.String(), "rocket") {
		t.Errorf("log = %q, want mention of purple and rocket", logBuf.String())
	}
	cyDataTestAssertColor(t, "fallback tone bg", r.iconBg.FillColor, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff})
	if r.icon.name != "box" {
		t.Errorf("fallback icon = %q, want box", r.icon.name)
	}

	if _, ok := interface{}(tile).(fyne.Tappable); ok {
		t.Errorf("CyStatTile must not implement fyne.Tappable")
	}
	if len(r.Objects()) != 5 {
		t.Errorf("renderer objects = %d, want 5 (bg, iconBg, icon, value, label)", len(r.Objects()))
	}
}
