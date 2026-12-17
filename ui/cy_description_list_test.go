package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func cyDescListTestRenderer(t *testing.T, l *CyDescriptionList) *cyDescListRenderer {
	t.Helper()
	return test.WidgetRenderer(l).(*cyDescListRenderer)
}

func cyDescListTestLayout(t *testing.T, l *CyDescriptionList, width float32) *cyDescListRenderer {
	t.Helper()
	r := cyDescListTestRenderer(t, l)
	size := fyne.NewSize(width, l.MinSize().Height)
	l.Resize(size)
	r.Layout(size)
	return r
}

func cyDescListTestHasObject(objs []fyne.CanvasObject, target fyne.CanvasObject) bool {
	for _, o := range objs {
		if o == target {
			return true
		}
	}
	return false
}

var (
	cyDescListTestText     = color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff}
	cyDescListTestText2    = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}
	cyDescListTestText3    = color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff}
	cyDescListTestSurface2 = color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}
	cyDescListTestBorder   = color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff}
	cyDescListTestPrimary  = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyDescListTestDivider  = color.NRGBA{R: 0xee, G: 0xf1, B: 0xf6, A: 0xff}
	cyDescListTestOK       = color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}
	cyDescListTestWarn     = color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
	cyDescListTestErr      = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
)

func cyDescListTestIdentityRows() []KVRow {
	return []KVRow{
		{Label: "设备厂商", Value: "EPSON"},
		{Label: "设备型号", Value: "LQ-630KII"},
		{Label: "序列号 / S/N", Value: "LQ63K2-20241108", Mono: true},
		{Label: "固件版本", Value: "1.2.3"},
		{Label: "设备 URI", Value: "usb://EPSON/LQ-630KII", Mono: true},
		{Label: "连接端口", Value: "9100"},
		{Label: "驱动程序", Value: "CUPS 2.4.6"},
		{Label: "在线起始", Value: "08:30"},
	}
}

// TC-C13-01：Variant:"kv"、8 行布局后依次渲染，值等宽对齐（右对齐 + Mono 等宽字体）；
// Dividers:true 时非末行行底有 1px #eef1f6 分隔线；两档分辨率各执行一次。
func TestCyDescriptionList_TC_C13_01(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			compact := vp.bp == BPCompact

			rows := cyDescListTestIdentityRows()
			list := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "kv", Dividers: true, Rows: rows,
			})
			width := float32(420)
			r := cyDescListTestLayout(t, list, width)

			if len(r.rows) != 8 {
				t.Fatalf("rendered rows = %d, want 8", len(r.rows))
			}
			padV := cyDescListPadVKVNorm
			if compact {
				padV = cyDescListPadVKVCompact
			}
			labelLineH := cyDescListLineHeight(cyDescListKvLabelSize, fyne.TextStyle{})
			valueLineH := cyDescListLineHeight(cyDescListKvValueSize, fyne.TextStyle{Bold: true})
			contentH := fyne.Max(labelLineH, valueLineH)
			wantRowH := 2*padV + contentH

			prevY := float32(-1)
			for i, row := range r.rows {
				item := rows[i]
				// 顺序渲染：逐行自上而下。
				if row.rowY <= prevY {
					t.Errorf("row %d y=%v not below previous %v", i, row.rowY, prevY)
				}
				prevY = row.rowY
				if row.label.Text != item.Label {
					t.Errorf("row %d label = %q, want %q", i, row.label.Text, item.Label)
				}
				if len(row.valueLines) == 0 || row.valueLines[0].Text != item.Value {
					t.Errorf("row %d value = %v, want %q", i, row.valueLines[0].Text, item.Value)
				}
				vt := row.valueLines[0]
				// 值右对齐。
				if vt.Alignment != fyne.TextAlignTrailing {
					t.Errorf("row %d value alignment = %v, want TextAlignTrailing", i, vt.Alignment)
				}
				// 值等宽字体：Mono 行使用 Monospace 常规；非 Mono 行为 12.5 粗。
				if item.Mono {
					if !vt.TextStyle.Monospace || vt.TextStyle.Bold {
						t.Errorf("row %d Mono value style = %+v, want regular monospace", i, vt.TextStyle)
					}
				} else if vt.TextStyle.Monospace || !vt.TextStyle.Bold {
					t.Errorf("row %d value style = %+v, want bold non-mono", i, vt.TextStyle)
				}
				if vt.TextSize != cyDescListKvValueSize {
					t.Errorf("row %d value size = %v, want 12.5", i, vt.TextSize)
				}
				cyDataTestAssertColor(t, "kv value color", vt.Color, cyDescListTestText)
				cyDataTestAssertColor(t, "kv label color", row.label.Color, cyDescListTestText2)
				if row.label.TextSize != cyDescListKvLabelSize {
					t.Errorf("row %d label size = %v, want 12.5", i, row.label.TextSize)
				}
				// 值列 x 在标签列之后，右对齐宽度到行右边缘。
				if !(row.valueX > row.labelX) {
					t.Errorf("row %d valueX=%v should be right of labelX=%v", i, row.valueX, row.labelX)
				}
				cyDataTestApprox(t, "kv value column right edge", row.valueX+row.valueLines[0].Size().Width, width)

				// 行高：2×上下内边距 + 内容高 + 分隔线(非末行 1px)。
				wantH := wantRowH
				if i < len(r.rows)-1 {
					wantH++
				}
				cyDataTestApprox(t, "kv row height", row.rowH, wantH)

				// 分隔线：非末行可见且为 1px #eef1f6；末行隐藏。
				if i < len(r.rows)-1 {
					if row.divider == nil || !row.divider.Visible() {
						t.Errorf("row %d divider should be visible", i)
						continue
					}
					cyDataTestAssertColor(t, "kv divider color", row.divider.FillColor, cyDescListTestDivider)
					cyDataTestApprox(t, "kv divider height", row.divider.Size().Height, 1)
					cyDataTestApprox(t, "kv divider width", row.divider.Size().Width, width)
					cyDataTestApprox(t, "kv divider y", row.divider.Position().Y, row.rowY+row.rowH-1)
				} else if row.divider != nil && row.divider.Visible() {
					t.Errorf("last row divider should be hidden")
				}
			}
			cyDataTestApprox(t, "kv total height", r.height, float32(8)*wantRowH+7)

			// Dividers:false 时所有分隔线隐藏。
			noDiv := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", Dividers: false, Rows: rows})
			nr := cyDescListTestLayout(t, noDiv, width)
			for i, row := range nr.rows {
				if row.divider != nil && row.divider.Visible() {
					t.Errorf("Dividers:false row %d divider should be hidden", i)
				}
				cyDataTestApprox(t, "no-divider row height", row.rowH, wantRowH)
			}
			cyDataTestApprox(t, "no-divider total height", nr.height, float32(8)*wantRowH)
		})
	}
}

// TC-C13-02：Variant:"summary"，某行 Tone:"warn" 且带 Trailing（C11 小条）时该行值为 warn 色，
// Trailing 绘制在值区下方右对齐（宽 110）；其余行值色默认 text；标签带 16px 图标。
func TestCyDescriptionList_TC_C13_02(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			bar := NewCyProgressBar(CyProgressBarOptions{Value: 23, Max: 100, Height: 6, Tone: "warn"})
			rows := []KVRow{
				{Label: "识别设备", Value: "EPSON LQ-630KII · USB 001", Icon: "printer"},
				{Label: "设备状态", Value: "在线 · 就绪", Icon: "activity", Tone: "ok"},
				{Label: "纸张规格", Value: "三联二等分", Icon: "box"},
				{Label: "任务数据源", Value: "已连接", Icon: "link", Tone: "ok"},
				{Label: "CUPS 作业", Value: "5 个（1 处理中）", Icon: "tasks"},
				{Label: "运行模式", Value: "手动模式", Icon: "play", Tone: "warn"},
				{Label: "碳带余量", Value: "23% · 偏低", Icon: "info", Tone: "warn", Trailing: bar},
			}
			list := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "summary", Dividers: true, Rows: rows,
			})
			width := float32(360)
			r := cyDescListTestLayout(t, list, width)
			if len(r.rows) != 7 {
				t.Fatalf("rows = %d, want 7", len(r.rows))
			}

			// 逐行值色：默认 text；ok → 绿；warn → 琥珀。
			wantColors := []color.NRGBA{
				cyDescListTestText, cyDescListTestOK, cyDescListTestText,
				cyDescListTestOK, cyDescListTestText, cyDescListTestWarn, cyDescListTestWarn,
			}
			for i, row := range r.rows {
				if len(row.valueLines) == 0 {
					t.Fatalf("row %d has no value text", i)
				}
				cyDataTestAssertColor(t, "summary value color", row.valueLines[0].Color, wantColors[i])
				if row.valueLines[0].Text != rows[i].Value {
					t.Errorf("row %d value = %q, want %q", i, row.valueLines[0].Text, rows[i].Value)
				}
				// 标签带 16px 图标（text3），标签文字 13px text2。
				if row.icon == nil {
					t.Fatalf("row %d missing icon", i)
				}
				cyDataTestApprox(t, "summary icon width", row.icon.Size().Width, cyDescListSummaryIcon)
				cyDataTestAssertColor(t, "summary icon color", row.icon.color, cyDescListTestText3)
				if row.icon.name != rows[i].Icon {
					t.Errorf("row %d icon = %q, want %q", i, row.icon.name, rows[i].Icon)
				}
				if row.label.Text != rows[i].Label || row.label.TextSize != 13 {
					t.Errorf("row %d label = %q size=%v, want %q size 13", i, row.label.Text, row.label.TextSize, rows[i].Label)
				}
				cyDataTestAssertColor(t, "summary label color", row.label.Color, cyDescListTestText2)
				// 图标在左、标签紧随其后（间隔 8）。
				cyDataTestApprox(t, "summary label x", row.labelX, row.icon.Position().X+cyDescListSummaryIcon+cyDescListSummaryGap)
				// 值右对齐。
				if row.valueLines[0].Alignment != fyne.TextAlignTrailing {
					t.Errorf("row %d value should be trailing aligned", i)
				}
			}

			// 前 6 行无 Trailing。
			for i := 0; i < 6; i++ {
				if r.rows[i].trailing != nil {
					t.Errorf("row %d should not have trailing", i)
				}
			}
			last := r.rows[6]
			if last.trailing == nil {
				t.Fatalf("last summary row should carry trailing object")
			}
			if last.trailing != bar {
				t.Errorf("trailing object identity mismatch")
			}
			// Trailing 位于值下方、右对齐，宽 110（min(110, 值列宽)）、高 6。
			cyDataTestApprox(t, "trailing width", last.trailingW, 110)
			cyDataTestApprox(t, "trailing height", last.trailingH, 6)
			cyDataTestApprox(t, "trailing x", last.trailing.Position().X, width-110)
			valueLineH := cyDescListLineHeight(cyDescListSummaryValueSize, fyne.TextStyle{Bold: true})
			cyDataTestApprox(t, "trailing y", last.trailing.Position().Y, last.valueY+valueLineH+cyDescListTrailingGap)
			cyDataTestApprox(t, "trailing resized width", last.trailing.Size().Width, 110)
			cyDataTestApprox(t, "trailing resized height", last.trailing.Size().Height, 6)
			if !last.trailing.Visible() {
				t.Errorf("trailing should be visible")
			}
			// 末行行高 = 2×padV + max(labelH, valueH + 6 + 6)（末行无分隔线）。
			padV := cyDescListPadVKVNorm
			if vp.bp == BPCompact {
				padV = cyDescListPadVKVCompact
			}
			labelLineH := cyDescListLineHeight(13, fyne.TextStyle{})
			rightH := valueLineH + cyDescListTrailingGap + 6
			wantLastH := 2*padV + fyne.Max(labelLineH, rightH)
			cyDataTestApprox(t, "trailing row height", last.rowH, wantLastH)

			// 第 1 行（无 Trailing）高度 = 2×padV + max(labelH, valueH) + 1px 分隔线。
			wantRowH := 2*padV + fyne.Max(labelLineH, valueLineH) + 1
			cyDataTestApprox(t, "plain summary row height", r.rows[0].rowH, wantRowH)
			if !(last.rowH > wantRowH) {
				t.Errorf("row with trailing height %v should exceed plain row %v", last.rowH, wantRowH)
			}

			// 非 summary 变体:Trailing 与 Icon 被忽略（仅 summary/chip 使用）。
			boxed := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "boxed", Dividers: true,
				Rows: []KVRow{{Label: "碳带余量", Value: "23%", Icon: "info", Tone: "warn", Trailing: bar}},
			})
			br := cyDescListTestLayout(t, boxed, 300)
			if br.rows[0].trailing != nil || br.rows[0].icon != nil {
				t.Errorf("boxed variant should ignore Trailing and Icon")
			}
			if cyDescListTestHasObject(br.Objects(), bar) {
				t.Errorf("boxed variant objects must not include Trailing object")
			}
			cyDataTestAssertColor(t, "boxed tone value color", br.rows[0].valueLines[0].Color, cyDescListTestWarn)
		})
	}
}

// TC-C13-03：Value:"" 时显示「—」，行高与普通单行值一致（不塌陷）。
func TestCyDescriptionList_TC_C13_03(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			compact := vp.bp == BPCompact
			padV := cyDescListPadVKVNorm
			if compact {
				padV = cyDescListPadVKVCompact
			}

			list := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "kv", Dividers: false,
				Rows: []KVRow{
					{Label: "拦截原因", Value: ""},
					{Label: "备注", Value: "普通值"},
				},
			})
			r := cyDescListTestLayout(t, list, 320)
			emptyRow := r.rows[0]
			if len(emptyRow.valueLines) == 0 || emptyRow.valueLines[0].Text != "—" {
				t.Fatalf("empty value rendered as %v, want —", emptyRow.valueLines)
			}
			if emptyRow.valueLines[0].Text == "" {
				t.Errorf("empty value must not render blank")
			}
			cyDataTestApprox(t, "empty value row height", emptyRow.rowH, r.rows[1].rowH)
			labelLineH := cyDescListLineHeight(cyDescListKvLabelSize, fyne.TextStyle{})
			valueLineH := cyDescListLineHeight(cyDescListKvValueSize, fyne.TextStyle{Bold: true})
			wantH := 2*padV + fyne.Max(labelLineH, valueLineH)
			cyDataTestApprox(t, "empty value row height formula", emptyRow.rowH, wantH)
		})
	}
}

// TC-C13-04：5 行 → SetRows(3 行) 后高度缩为 3 行，旧行对象不再绘制；不重建列表/渲染器对象。
func TestCyDescriptionList_TC_C13_04(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			rows5 := []KVRow{
				{Label: "行一", Value: "A1"},
				{Label: "行二", Value: "A2"},
				{Label: "行三", Value: "A3"},
				{Label: "行四", Value: "A4"},
				{Label: "行五", Value: "A5"},
			}
			list := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "boxed", Dividers: true, Rows: rows5,
			})
			width := float32(400)
			r := cyDescListTestLayout(t, list, width)
			oldHeight := r.height
			oldRows := append([]*cyDescListRow(nil), r.rows...)
			oldLabels := []fyne.CanvasObject{oldRows[3].label, oldRows[4].label, oldRows[3].valueLines[0]}
			if len(r.rows) != 5 {
				t.Fatalf("rows = %d, want 5", len(r.rows))
			}

			list.SetRows([]KVRow{
				{Label: "新一", Value: "B1"},
				{Label: "新二", Value: "B2"},
				{Label: "新三", Value: "B3"},
			})
			r2 := cyDescListTestRenderer(t, list)
			if r2 != r {
				t.Fatalf("SetRows rebuilt the renderer")
			}
			if len(r2.rows) != 3 {
				t.Fatalf("rows after SetRows = %d, want 3", len(r2.rows))
			}
			newHeight := r2.height
			if !(newHeight < oldHeight) {
				t.Errorf("height after SetRows(3) = %v, want < %v (5 rows)", newHeight, oldHeight)
			}
			// 3 行高度 = 3 行内容（前两行各多 1px 分隔线）。
			single := cyDescListTestLayout(t, NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "boxed", Dividers: false, Rows: []KVRow{{Label: "新一", Value: "B1"}}},
			), width)
			cyDataTestApprox(t, "3-row height", newHeight, float32(3)*single.rows[0].rowH+2)
			cyDataTestApprox(t, "3-row MinSize height", list.MinSize().Height, newHeight)

			// 旧行不再绘制（不在 objects 中，且文本不再更新）。
			for _, oldObj := range oldLabels {
				if cyDescListTestHasObject(r2.Objects(), oldObj) {
					t.Errorf("old row object still present in renderer objects after SetRows")
				}
			}
			for i, want := range []KVRow{{Label: "新一", Value: "B1"}, {Label: "新二", Value: "B2"}, {Label: "新三", Value: "B3"}} {
				row := r2.rows[i]
				if row.label.Text != want.Label || row.valueLines[0].Text != want.Value {
					t.Errorf("row %d after SetRows = %q/%q, want %q/%q", i, row.label.Text, row.valueLines[0].Text, want.Label, want.Value)
				}
			}
			for _, row := range oldRows {
				if row.label.Text == "行四" || row.label.Text == "行五" {
					if cyDescListTestHasObject(r2.Objects(), row.label) || cyDescListTestHasObject(r2.Objects(), row.valueLines[0]) {
						t.Errorf("old row %q still drawn after SetRows", row.label.Text)
					}
				}
			}
			// 清空行：高度归 0，不 panic。
			list.SetRows(nil)
			r3 := cyDescListTestRenderer(t, list)
			if len(r3.rows) != 0 || r3.height != 0 {
				t.Errorf("empty rows: rows=%d height=%v, want 0/0", len(r3.rows), r3.height)
			}
			if m := list.MinSize(); m.Width != 0 || m.Height != 0 {
				t.Errorf("empty rows MinSize = %v, want 0x0", m)
			}
		})
	}
}

// C13 boxed 变体：圆角 9 外框 + surface2 底 + 1px border；行内边距 6×12、标签 13 text2、
// 值 13.5 粗右对齐；行间 1px border 分隔线；外框高度覆盖全部行。
func TestCyDescriptionList_BoxedVariant(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			rows := []KVRow{
				{Label: "打印任务号", Value: "PT-2418"},
				{Label: "发货单号", Value: "SF-8821-4467", Mono: true},
				{Label: "客户名称", Value: "张三"},
			}
			list := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "boxed", Dividers: true, Rows: rows,
			})
			width := float32(360)
			r := cyDescListTestLayout(t, list, width)

			// 外框：objects[0] 为 frame；surface2 底、1px border、圆角 9。
			cyDataTestAssertColor(t, "boxed frame bg", r.frame.FillColor, cyDescListTestSurface2)
			cyDataTestAssertColor(t, "boxed frame stroke", r.frame.StrokeColor, cyDescListTestBorder)
			if r.frame.StrokeWidth != 1 || r.frame.CornerRadius != cyDescListBoxedRadius {
				t.Errorf("boxed frame stroke=%v radius=%v, want 1/9", r.frame.StrokeWidth, r.frame.CornerRadius)
			}
			if len(r.Objects()) == 0 || r.Objects()[0] != r.frame {
				t.Errorf("boxed frame should be first renderer object")
			}
			cyDataTestApprox(t, "boxed frame width", r.frame.Size().Width, width)
			cyDataTestApprox(t, "boxed frame height", r.frame.Size().Height, r.height)

			labelLineH := cyDescListLineHeight(cyDescListBoxedLabelSize, fyne.TextStyle{})
			boldValueLineH := cyDescListLineHeight(cyDescListBoxedValueSize, fyne.TextStyle{Bold: true})
			monoValueLineH := cyDescListLineHeight(cyDescListBoxedValueSize, fyne.TextStyle{Monospace: true})
			rowHeights := func(mono bool) float32 {
				vh := boldValueLineH
				if mono {
					vh = monoValueLineH
				}
				return 2*cyDescListPadVBoxed + fyne.Max(labelLineH, vh)
			}
			totalH := float32(0)
			for i, row := range r.rows {
				// 每行内边距 6×12：标签 x=12、垂直居中；值右边缘距行右 12。
				vh := boldValueLineH
				if rows[i].Mono {
					vh = monoValueLineH
				}
				contentH := fyne.Max(labelLineH, vh)
				cyDataTestApprox(t, "boxed label x", row.label.Position().X, 12)
				cyDataTestApprox(t, "boxed label y", row.label.Position().Y, row.rowY+6+(contentH-labelLineH)/2)
				cyDataTestApprox(t, "boxed value right edge", row.valueX+row.valueLines[0].Size().Width, width-12)
				if row.label.TextSize != 13 {
					t.Errorf("boxed label size = %v, want 13", row.label.TextSize)
				}
				cyDataTestAssertColor(t, "boxed label color", row.label.Color, cyDescListTestText2)
				vt := row.valueLines[0]
				if vt.TextSize != 13.5 {
					t.Errorf("boxed value size = %v, want 13.5", vt.TextSize)
				}
				if rows[i].Mono {
					if !vt.TextStyle.Monospace || vt.TextStyle.Bold {
						t.Errorf("boxed Mono row %d style = %+v, want regular monospace", i, vt.TextStyle)
					}
				} else if !vt.TextStyle.Bold || vt.TextStyle.Monospace {
					t.Errorf("boxed non-Mono row %d style = %+v, want bold non-mono", i, vt.TextStyle)
				}
				cyDataTestAssertColor(t, "boxed value color", vt.Color, cyDescListTestText)
				baseH := rowHeights(rows[i].Mono)
				totalH += baseH
				if i < len(r.rows)-1 {
					wantH := baseH + 1
					totalH++
					cyDataTestApprox(t, "boxed row height with divider", row.rowH, wantH)
					if row.divider == nil || !row.divider.Visible() {
						t.Errorf("boxed row %d divider should be visible", i)
						continue
					}
					cyDataTestAssertColor(t, "boxed divider color", row.divider.FillColor, cyDescListTestBorder)
					cyDataTestApprox(t, "boxed divider height", row.divider.Size().Height, 1)
				} else {
					cyDataTestApprox(t, "boxed last row height", row.rowH, baseH)
					if row.divider != nil && row.divider.Visible() {
						t.Errorf("boxed last row divider should be hidden")
					}
				}
			}
			cyDataTestApprox(t, "boxed total height", r.height, totalH)

			// Dividers:false：无行间分隔线，总高 = 各行内容高之和。
			noDiv := NewCyDescriptionList(CyDescriptionListOptions{Variant: "boxed", Dividers: false, Rows: rows})
			nr := cyDescListTestLayout(t, noDiv, width)
			wantNoDivH := float32(0)
			for i, row := range nr.rows {
				wantNoDivH += rowHeights(rows[i].Mono)
				if row.divider != nil && row.divider.Visible() {
					t.Errorf("boxed Dividers:false row %d divider should be hidden", i)
				}
			}
			cyDataTestApprox(t, "boxed no-divider height", nr.height, wantNoDivH)
		})
	}
}

// C13 chip 变体：3 个 32px 高胶囊按等宽列横向排布（gap 7），surface2 底、1px border、圆角 8；
// 图标 15px 主色；小标签仅 Wide 显示（Compact 隐藏）；超长值单行省略（保留「…」）；Dividers 忽略。
func TestCyDescriptionList_ChipVariant(t *testing.T) {
	t.Run("wide_1920x1080_labels_visible", func(t *testing.T) {
		test.NewTempApp(t)
		cyDataTestApplyBreakpoint(t, BPWide)

		rows := []KVRow{
			{Icon: "printer", Label: "打印份数", Value: "14 份"},
			{Icon: "box", Label: "纸张规格", Value: "三联二等分"},
			{Icon: "clock", Label: "开始时间", Value: "10:21:05", Mono: true},
		}
		list := NewCyDescriptionList(CyDescriptionListOptions{
			Variant: "chip", Dividers: true, Rows: rows,
		})
		width := float32(900)
		r := cyDescListTestLayout(t, list, width)
		if len(r.rows) != 3 {
			t.Fatalf("chip rows = %d, want 3", len(r.rows))
		}
		chipW := (width - 2*cyDescListChipGap) / 3
		for i, row := range r.rows {
			wantX := float32(i) * (chipW + cyDescListChipGap)
			cyDataTestApprox(t, "chip x", row.rowX, wantX)
			cyDataTestApprox(t, "chip width", row.rowW, chipW)
			cyDataTestApprox(t, "chip bg width", row.bg.Size().Width, chipW)
			cyDataTestApprox(t, "chip bg height", row.bg.Size().Height, 32)
			cyDataTestAssertColor(t, "chip bg", row.bg.FillColor, cyDescListTestSurface2)
			cyDataTestAssertColor(t, "chip border", row.bg.StrokeColor, cyDescListTestBorder)
			if row.bg.StrokeWidth != 1 || row.bg.CornerRadius != cyDescListChipRadius {
				t.Errorf("chip stroke=%v radius=%v, want 1/8", row.bg.StrokeWidth, row.bg.CornerRadius)
			}
			// Dividers 对 chip 忽略。
			if row.divider != nil {
				t.Errorf("chip row should not create divider")
			}
			// 图标 15px 主色。
			if row.icon == nil {
				t.Fatalf("chip row %d missing icon", i)
			}
			cyDataTestApprox(t, "chip icon size", row.icon.Size().Width, 15)
			cyDataTestAssertColor(t, "chip icon color", row.icon.color, cyDescListTestPrimary)
			cyDataTestApprox(t, "chip icon x", row.icon.Position().X, wantX+10)
			// Wide 下小标签可见：10.5px 粗 text3。
			if !row.label.Visible() || row.label.Text != rows[i].Label {
				t.Errorf("wide chip label = %q visible=%v, want %q visible", row.label.Text, row.label.Visible(), rows[i].Label)
			}
			if row.label.TextSize != 10.5 || !row.label.TextStyle.Bold {
				t.Errorf("chip label font = %v bold=%v, want 10.5 bold", row.label.TextSize, row.label.TextStyle.Bold)
			}
			cyDataTestAssertColor(t, "chip label color", row.label.Color, cyDescListTestText3)
			// 值 12px 粗、单行。
			vt := row.valueLines[0]
			if vt.Text != rows[i].Value {
				t.Errorf("chip value = %q, want %q", vt.Text, rows[i].Value)
			}
			if vt.TextSize != 12 {
				t.Errorf("chip value size = %v, want 12", vt.TextSize)
			}
			cyDataTestAssertColor(t, "chip value color", vt.Color, cyDescListTestText)
			if rows[i].Mono {
				if !vt.TextStyle.Monospace || vt.TextStyle.Bold {
					t.Errorf("chip Mono row %d style = %+v, want regular monospace", i, vt.TextStyle)
				}
			} else if !vt.TextStyle.Bold || vt.TextStyle.Monospace {
				t.Errorf("chip non-Mono row %d style = %+v, want bold non-mono", i, vt.TextStyle)
			}
			// 顺序：icon → label → value。
			if !(row.icon.Position().X < row.label.Position().X && row.label.Position().X < vt.Position().X) {
				t.Errorf("chip row %d element order invalid: icon=%v label=%v value=%v", i,
					row.icon.Position().X, row.label.Position().X, vt.Position().X)
			}
			for k := 1; k < len(row.valueLines); k++ {
				if row.valueLines[k].Visible() {
					t.Errorf("chip row %d extra value line visible", i)
				}
			}
		}
		cyDataTestApprox(t, "chip height", r.height, 32)
	})

	t.Run("compact_1366x768_labels_hidden_and_ellipsis", func(t *testing.T) {
		test.NewTempApp(t)
		cyDataTestApplyBreakpoint(t, BPCompact)

		rows := []KVRow{
			{Icon: "printer", Label: "打印份数", Value: "14 份"},
			{Icon: "box", Label: "纸张规格", Value: "三联二等分超长规格文本"},
			{Icon: "clock", Label: "开始时间", Value: "10:21:05"},
		}
		list := NewCyDescriptionList(CyDescriptionListOptions{Variant: "chip", Dividers: true, Rows: rows})
		width := float32(300)
		r := cyDescListTestLayout(t, list, width)
		chipW := (width - 2*cyDescListChipGap) / 3
		for i, row := range r.rows {
			if row.label.Visible() {
				t.Errorf("compact chip row %d label should be hidden", i)
			}
			// Compact 胶囊水平内边距 8：图标 x = 行 x + 8。
			cyDataTestApprox(t, "compact chip icon x", row.icon.Position().X, float32(i)*(chipW+cyDescListChipGap)+8)
			// 值紧随图标之后（gap 6）。
			cyDataTestApprox(t, "compact chip value x", row.valueLines[0].Position().X, row.icon.Position().X+15+6)
		}
		// 第 2 行超长值单行省略。
		longVT := r.rows[1].valueLines[0]
		if !strings.HasSuffix(longVT.Text, "…") {
			t.Errorf("long chip value = %q, want trailing ellipsis", longVT.Text)
		}
		if strings.HasPrefix(longVT.Text, "三联二等分超长规格文本") {
			t.Errorf("long chip value should be truncated, got %q", longVT.Text)
		}
		if longVT.Size().Width <= 0 {
			t.Errorf("chip value available width = %v, want > 0", longVT.Size().Width)
		}
		// 右侧不超出胶囊。
		listRight := float32(2)*(chipW+cyDescListChipGap) + chipW
		if longVT.Position().X+longVT.Size().Width > listRight-8+0.1 {
			t.Errorf("chip value right edge %v exceeds capsule inner right %v", longVT.Position().X+longVT.Size().Width, listRight-8)
		}
	})
}

// C13 chip 断点：Medium（1401–1500）与 Compact 一样隐藏小标签；Wide 显示（规格 §1.4）。
func TestCyDescriptionList_ChipLabelByBreakpoint(t *testing.T) {
	for _, tc := range []struct {
		name      string
		bp        Breakpoint
		wantLabel bool
	}{
		{"wide", BPWide, true},
		{"medium", BPMedium, false},
		{"compact", BPCompact, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, tc.bp)
			list := NewCyDescriptionList(CyDescriptionListOptions{
				Variant: "chip",
				Rows:    []KVRow{{Icon: "printer", Label: "打印份数", Value: "14 份"}},
			})
			r := cyDescListTestLayout(t, list, 400)
			if got := r.rows[0].label.Visible(); got != tc.wantLabel {
				t.Errorf("breakpoint %s: chip label visible = %v, want %v", tc.name, got, tc.wantLabel)
			}
			if !tc.wantLabel && r.rows[0].label.Visible() {
				t.Errorf("label should be hidden")
			}
		})
	}
}

// C13 定制项：RowPadding 覆盖（钳制 0–16 并记日志）、LabelWidth 固定标签列宽、
// kv-mono 别名（§6 B04 蓝图）使全部值等宽、空/未知枚举回退、空行与只读约束。
func TestCyDescriptionList_OptionsAndFallbacks(t *testing.T) {
	t.Run("row_padding_and_label_width", func(t *testing.T) {
		test.NewTempApp(t)
		cyDataTestApplyBreakpoint(t, BPWide)

		rows := []KVRow{
			{Label: "标签一", Value: "值一"},
			{Label: "标签二", Value: "值二"},
		}
		base := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", Rows: rows})
		br := cyDescListTestLayout(t, base, 400)
		labelLineH := cyDescListLineHeight(cyDescListKvLabelSize, fyne.TextStyle{})
		valueLineH := cyDescListLineHeight(cyDescListKvValueSize, fyne.TextStyle{Bold: true})
		contentH := fyne.Max(labelLineH, valueLineH)
		cyDataTestApprox(t, "default kv row height", br.rows[0].rowH, 2*cyDescListPadVKVNorm+contentH)

		// RowPadding:10 → 行高 +4（2×10）。
		padded := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", RowPadding: 10, Rows: rows})
		pr := cyDescListTestLayout(t, padded, 400)
		cyDataTestApprox(t, "RowPadding 10 row height", pr.rows[0].rowH, 2*10+contentH)
		cyDataTestApprox(t, "RowPadding 10 label y", pr.rows[0].labelY, 10)

		// LabelWidth:120 → 固定标签列宽，值列起点 = 120 + 14。
		fixed := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", LabelWidth: 120, Rows: rows})
		fr := cyDescListTestLayout(t, fixed, 400)
		cyDataTestApprox(t, "LabelWidth value x", fr.rows[0].valueX, 120+cyDescListGapKV)

		// 越界 RowPadding：>16 钳制 16 并记日志；<0 回退 0 并记日志。
		logBuf, _ := cyDataTestCaptureLog(t)
		high := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", RowPadding: 40, Rows: rows})
		low := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", RowPadding: -3, Rows: rows})
		negLabel := NewCyDescriptionList(CyDescriptionListOptions{Variant: "kv", LabelWidth: -5, Rows: rows})
		if high.rowPadding != 16 {
			t.Errorf("RowPadding 40 → %v, want 16", high.rowPadding)
		}
		if low.rowPadding != 0 {
			t.Errorf("RowPadding -3 → %v, want 0", low.rowPadding)
		}
		if negLabel.labelWidth != 0 {
			t.Errorf("LabelWidth -5 → %v, want 0", negLabel.labelWidth)
		}
		if got := cyDataTestLogCount(logBuf, "[C13]"); got != 3 {
			t.Errorf("[C13] log lines = %d, want 3; log=%q", got, logBuf.String())
		}
	})

	t.Run("kv_mono_alias", func(t *testing.T) {
		test.NewTempApp(t)
		cyDataTestApplyBreakpoint(t, BPWide)
		logBuf, _ := cyDataTestCaptureLog(t)
		list := NewCyDescriptionList(CyDescriptionListOptions{
			Variant: "kv-mono",
			Rows: []KVRow{
				{Label: "设备厂商", Value: "EPSON"},
				{Label: "序列号", Value: "LQ63K2-20241108"},
			},
		})
		r := cyDescListTestLayout(t, list, 360)
		if list.variant != cyDescListVariantKV || !list.monoAll {
			t.Errorf("kv-mono normalized to variant=%q monoAll=%v, want kv/true", list.variant, list.monoAll)
		}
		for i, row := range r.rows {
			if !row.valueLines[0].TextStyle.Monospace {
				t.Errorf("kv-mono row %d value should be monospace", i)
			}
		}
		if got := cyDataTestLogCount(logBuf, "[C13]"); got != 0 {
			t.Errorf("kv-mono alias should not log, got %q", logBuf.String())
		}
	})

	t.Run("fallbacks_and_empty", func(t *testing.T) {
		test.NewTempApp(t)
		cyDataTestApplyBreakpoint(t, BPWide)
		logBuf, _ := cyDataTestCaptureLog(t)

		list := NewCyDescriptionList(CyDescriptionListOptions{
			Variant: "timeline",
			Rows:    []KVRow{{Label: "A", Value: "1", Tone: "danger"}},
		})
		if list.variant != cyDescListVariantKV {
			t.Errorf("unknown variant → %q, want kv", list.variant)
		}
		r := cyDescListTestLayout(t, list, 300)
		cyDataTestAssertColor(t, "unknown tone falls back to text", r.rows[0].valueLines[0].Color, cyDescListTestText)
		if got := cyDataTestLogCount(logBuf, "[C13]"); got != 2 {
			t.Errorf("[C13] log lines = %d, want 2 (variant + tone); log=%q", got, logBuf.String())
		}
		if !strings.Contains(logBuf.String(), "timeline") || !strings.Contains(logBuf.String(), "danger") {
			t.Errorf("log = %q, want mention of timeline and danger", logBuf.String())
		}

		// 空 Rows：MinSize 0×0，不 panic。
		empty := NewCyDescriptionList(CyDescriptionListOptions{Variant: "summary"})
		em := empty.MinSize()
		if em.Width != 0 || em.Height != 0 {
			t.Errorf("empty list MinSize = %v, want 0x0", em)
		}
		er := cyDescListTestRenderer(t, empty)
		if len(er.rows) != 0 || er.height != 0 {
			t.Errorf("empty list rows=%d height=%v, want 0/0", len(er.rows), er.height)
		}

		// 只读：不实现 Tappable；全部变体都不响应点击。
		for _, variant := range []string{"kv", "boxed", "summary", "chip"} {
			l := NewCyDescriptionList(CyDescriptionListOptions{Variant: variant, Rows: []KVRow{{Label: "A", Value: "1"}}})
			if _, ok := interface{}(l).(fyne.Tappable); ok {
				t.Errorf("variant %q must not implement fyne.Tappable", variant)
			}
		}
	})
}

// C13 边界：LabelWidth 超过可用宽度时钳制，值列仍有空间；空标签行不 panic；
// summary 的 Trailing 在窄宽度下宽度收缩但仍右对齐；kv 标签换行（长值）按字符换行。
func TestCyDescriptionList_WrapAndEdgeCases(t *testing.T) {
	test.NewTempApp(t)
	cyDataTestApplyBreakpoint(t, BPWide)

	// 长值按字符换行（右对齐多行），行高为多行高度。
	longVal := "广东省深圳市南山区科技园科苑路十五号创盈科技园三栋五楼"
	list := NewCyDescriptionList(CyDescriptionListOptions{
		Variant: "kv", Dividers: false,
		Rows: []KVRow{{Label: "地址", Value: longVal}},
	})
	r := cyDescListTestLayout(t, list, 180)
	row := r.rows[0]
	if row.valueLineN <= 1 {
		t.Fatalf("long value line count = %d, want > 1 at width 180", row.valueLineN)
	}
	var joined strings.Builder
	for i := 0; i < row.valueLineN; i++ {
		joined.WriteString(row.valueLines[i].Text)
		if row.valueLines[i].Alignment != fyne.TextAlignTrailing {
			t.Errorf("wrapped line %d alignment = %v, want trailing", i, row.valueLines[i].Alignment)
		}
	}
	if joined.String() != longVal {
		t.Errorf("wrapped value joined = %q, want %q (no ellipsis)", joined.String(), longVal)
	}
	lineH := cyDescListLineHeight(cyDescListKvValueSize, fyne.TextStyle{Bold: true})
	labelLineH := cyDescListLineHeight(cyDescListKvLabelSize, fyne.TextStyle{})
	wantH := 2*cyDescListPadVKVNorm + fyne.Max(labelLineH, float32(row.valueLineN)*lineH)
	cyDataTestApprox(t, "wrapped row height", row.rowH, wantH)

	// 空标签：不 panic，标签隐藏，值仍显示。
	noLabel := NewCyDescriptionList(CyDescriptionListOptions{
		Variant: "kv", Rows: []KVRow{{Label: "", Value: "仅值"}},
	})
	nlr := cyDescListTestLayout(t, noLabel, 200)
	if nlr.rows[0].label.Visible() {
		t.Errorf("empty label should be hidden")
	}
	if nlr.rows[0].valueLines[0].Text != "仅值" {
		t.Errorf("value with empty label = %q, want 仅值", nlr.rows[0].valueLines[0].Text)
	}

	// LabelWidth 超过可用宽度时钳制，保证值列非负并有空间。
	wideLabel := NewCyDescriptionList(CyDescriptionListOptions{
		Variant: "kv", LabelWidth: 500, Rows: []KVRow{{Label: "标签", Value: "值"}},
	})
	wlr := cyDescListTestLayout(t, wideLabel, 200)
	if wlr.rows[0].valueX > 200 || wlr.rows[0].valueX < cyDescListGapKV {
		t.Errorf("valueX = %v with LabelWidth 500 in width 200, want within [gap, width]", wlr.rows[0].valueX)
	}
	if wlr.rows[0].rowH <= 0 {
		t.Errorf("row height = %v with oversized LabelWidth, want > 0", wlr.rows[0].rowH)
	}
	if len(wlr.rows[0].valueLines) == 0 || wlr.rows[0].valueLines[0].Text == "" {
		t.Errorf("value text missing with oversized LabelWidth")
	}

	// summary Trailing 在窄宽度下宽度收缩到 min(110, 值列宽) 且不越界。
	bar := NewCyProgressBar(CyProgressBarOptions{Value: 50, Max: 100, Height: 6, Tone: "done"})
	sum := NewCyDescriptionList(CyDescriptionListOptions{
		Variant: "summary",
		Rows:    []KVRow{{Label: "碳带余量", Value: "50%", Trailing: bar}},
	})
	sr := cyDescListTestLayout(t, sum, 160)
	srow := sr.rows[0]
	if srow.trailingW <= 0 || srow.trailingW > cyDescListTrailingW {
		t.Errorf("narrow trailing width = %v, want in (0, 110]", srow.trailingW)
	}
	cyDataTestApprox(t, "narrow trailing right edge", srow.trailing.Position().X+srow.trailing.Size().Width, 160)
	cyDataTestApprox(t, "narrow trailing width applied", srow.trailing.Size().Width, srow.trailingW)

	// 单行 summary 高度不因无 Trailing 而增长。
	sumPlain := NewCyDescriptionList(CyDescriptionListOptions{
		Variant: "summary", Rows: []KVRow{{Label: "识别设备", Value: "EPSON", Icon: "printer"}},
	})
	spr := cyDescListTestLayout(t, sumPlain, 300)
	valueLineH := cyDescListLineHeight(cyDescListSummaryValueSize, fyne.TextStyle{Bold: true})
	labelLineH13 := cyDescListLineHeight(13, fyne.TextStyle{})
	cyDataTestApprox(t, "summary plain row height", spr.rows[0].rowH, 2*cyDescListPadVKVNorm+fyne.Max(labelLineH13, valueLineH))
}
