package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

func cyDescGridTestRenderer(t *testing.T, g *CyDescriptionGrid) *cyDescGridRenderer {
	t.Helper()
	return test.WidgetRenderer(g).(*cyDescGridRenderer)
}

func cyDescGridTestLayout(t *testing.T, g *CyDescriptionGrid, size fyne.Size) *cyDescGridRenderer {
	t.Helper()
	r := cyDescGridTestRenderer(t, g)
	g.Resize(size)
	r.Layout(size)
	return r
}

func cyDescGridTestCellRenderer(t *testing.T, c *cyDescCell) *cyDescCellRenderer {
	t.Helper()
	return test.WidgetRenderer(c).(*cyDescCellRenderer)
}

func cyDescGridTestBoxedGap(bp Breakpoint) float32 {
	if bp == BPCompact {
		return cyDescGridBoxedGapSmall
	}
	return cyDescGridBoxedGapNorm
}

func cyDescGridTestOverlap(a, b cySpanPlacement) bool {
	if a.X+a.W <= b.X+0.01 || b.X+b.W <= a.X+0.01 {
		return false
	}
	if a.Y+a.H <= b.Y+0.01 || b.Y+b.H <= a.Y+0.01 {
		return false
	}
	return true
}

// TC-C12-01：Columns:2、5 个 Items（含 1 个 Span:2）布局后共 3 行：第 1 行 2 格、跨列项独占第 2 行、
// 第 3 行 2 格；无重叠、无越界；boxed 小格底色/描边/圆角符合规格；两档分辨率各执行一次。
func TestCyDescriptionGrid_TC_C12_01(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			gap := cyDescGridTestBoxedGap(vp.bp)
			w := float32(480)
			if vp.bp == BPCompact {
				w = 340
			}

			items := []DescItem{
				{Label: "设备厂商", Value: "EPSON"},
				{Label: "设备型号", Value: "LQ-630KII"},
				{Label: "完整地址", Value: "广东省深圳市南山区科技园科苑路 15 号", Span: 2},
				{Label: "序列号 / S/N", Value: "LQ63K2-20241108", Mono: true},
				{Label: "固件版本", Value: "1.2.3"},
			}
			g := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 2, Items: items, Style: "boxed", Size: "normal",
			})
			min := g.MinSize()
			r := cyDescGridTestLayout(t, g, fyne.NewSize(w, min.Height))

			if len(r.cells) != 5 {
				t.Fatalf("cells = %d, want 5", len(r.cells))
			}
			p0, ok := r.grid.Placement(0)
			if !ok {
				t.Fatalf("missing placement 0")
			}
			p1, _ := r.grid.Placement(1)
			p2, _ := r.grid.Placement(2)
			p3, _ := r.grid.Placement(3)
			p4, _ := r.grid.Placement(4)

			// 行归属：A/B 第 0 行；跨列项独占第 1 行；D/E 第 2 行。
			wantRows := []int{0, 0, 1, 2, 2}
			got := []cySpanPlacement{p0, p1, p2, p3, p4}
			for i, p := range got {
				if p.Row != wantRows[i] {
					t.Errorf("item %d row = %d, want %d", i, p.Row, wantRows[i])
				}
			}
			if p0.Col != 0 || p1.Col != 1 || p3.Col != 0 || p4.Col != 1 {
				t.Errorf("unexpected columns: p0=%d p1=%d p3=%d p4=%d, want 0,1,0,1", p0.Col, p1.Col, p3.Col, p4.Col)
			}
			// 跨列项 Span=2、独占整行宽度。
			if p2.Span != 2 || p2.Col != 0 {
				t.Errorf("span item placement = {Col:%d Span:%d}, want {0,2}", p2.Col, p2.Span)
			}
			cyDataTestApprox(t, "span item width", p2.W, w)
			// 两列等宽：colW = (w - gap)/2。
			wantColW := (w - gap) / 2
			cyDataTestApprox(t, "item0 width", p0.W, wantColW)
			cyDataTestApprox(t, "item1 width", p1.W, wantColW)
			cyDataTestApprox(t, "item1 x", p1.X, wantColW+gap)
			// 无越界。
			for i, p := range got {
				if p.X < -0.01 || p.Y < -0.01 {
					t.Errorf("item %d negative position %+v", i, p)
				}
				if p.X+p.W > w+0.1 {
					t.Errorf("item %d right edge %v exceeds width %v", i, p.X+p.W, w)
				}
				if p.W <= 0 || p.H <= 0 {
					t.Errorf("item %d has non-positive size %+v", i, p)
				}
			}
			// 无重叠。
			for i := 0; i < len(got); i++ {
				for j := i + 1; j < len(got); j++ {
					if cyDescGridTestOverlap(got[i], got[j]) {
						t.Errorf("placement %d overlaps placement %d: %+v vs %+v", i, j, got[i], got[j])
					}
				}
			}

			// boxed 小格：surface2 底、1px border、圆角 8；标签 text3 11.5px、值 text 13.5px 粗。
			for i, item := range items {
				cr := cyDescGridTestCellRenderer(t, r.cells[i])
				cyDataTestAssertColor(t, "cell bg", cr.bg.FillColor, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff})
				cyDataTestAssertColor(t, "cell border", cr.bg.StrokeColor, color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff})
				if cr.bg.StrokeWidth != 1 || cr.bg.CornerRadius != cyDescGridBoxedRadius {
					t.Errorf("cell %d stroke=%v radius=%v, want 1/8", i, cr.bg.StrokeWidth, cr.bg.CornerRadius)
				}
				if cr.label.Text != item.Label {
					t.Errorf("cell %d label = %q, want %q", i, cr.label.Text, item.Label)
				}
				cyDataTestAssertColor(t, "cell label color", cr.label.Color, color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff})
				if cr.label.TextSize != 11.5 {
					t.Errorf("cell %d label size = %v, want 11.5", i, cr.label.TextSize)
				}
				if len(cr.valueTexts) == 0 || cr.valueTexts[0].Text != item.Value {
					t.Errorf("cell %d value lines = %v, want first line %q", i, cyDescGridTestValueStrings(cr.valueTexts), item.Value)
				}
				if !item.Mono {
					first := cr.valueTexts[0]
					cyDataTestAssertColor(t, "cell value color", first.Color, color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff})
					if first.TextSize != 13.5 || !first.TextStyle.Bold || first.TextStyle.Monospace {
						t.Errorf("cell %d value font = %v %+v, want 13.5 bold non-mono", i, first.TextSize, first.TextStyle)
					}
				}
			}
		})
	}
}

func cyDescGridTestValueStrings(texts []*canvas.Text) []string {
	out := make([]string, 0, len(texts))
	for _, t := range texts {
		out = append(out, t.Text)
	}
	return out
}

// TC-C12-02：Columns:3 → SetColumns(2) 后重排为 2 列，MinSize 宽度按 2 列重算；
// 不重建 CyDescriptionGrid / 渲染器对象。
func TestCyDescriptionGrid_TC_C12_02(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			gap := cyDescGridTestBoxedGap(vp.bp)

			items := []DescItem{
				{Label: "发货单号", Value: "SF-8821-4467", Mono: true},
				{Label: "客户名称", Value: "张三"},
				{Label: "创盈编码", Value: "CY-0091", Mono: true},
				{Label: "订单类型", Value: "普通"},
			}
			g := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 3, Items: items, Style: "boxed", Size: "normal",
			})
			r := cyDescGridTestRenderer(t, g)
			oldMin := g.MinSize()
			maxCellW := float32(0)
			for _, c := range r.cells {
				if cw := c.MinSize().Width; cw > maxCellW {
					maxCellW = cw
				}
			}
			cyDataTestApprox(t, "3-col min width", oldMin.Width, maxCellW*3+gap*2)
			g.Resize(fyne.NewSize(vp.width*0.25, oldMin.Height))
			r.Layout(fyne.NewSize(vp.width*0.25, oldMin.Height))
			p2, _ := r.grid.Placement(2)
			if p2.Row != 0 || p2.Col != 2 {
				t.Errorf("with 3 columns item 2 placement = row %d col %d, want row 0 col 2", p2.Row, p2.Col)
			}

			g.SetColumns(2)
			r2 := cyDescGridTestRenderer(t, g)
			if r2 != r {
				t.Fatalf("SetColumns rebuilt the renderer")
			}
			if g.columns != 2 {
				t.Fatalf("columns = %d, want 2", g.columns)
			}
			newMin := g.MinSize()
			cyDataTestApprox(t, "2-col min width", newMin.Width, maxCellW*2+gap)
			if !(newMin.Width < oldMin.Width) {
				t.Errorf("MinSize width after SetColumns(2) = %v, want < %v (3 cols)", newMin.Width, oldMin.Width)
			}

			// 重排为 2 列：2 行 × 2 格。
			width := float32(480)
			if vp.bp == BPCompact {
				width = 340
			}
			r2 = cyDescGridTestLayout(t, g, fyne.NewSize(width, newMin.Height))
			wantRC := [][2]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
			for i, want := range wantRC {
				p, ok := r2.grid.Placement(i)
				if !ok {
					t.Fatalf("missing placement %d", i)
				}
				if p.Row != want[0] || p.Col != want[1] {
					t.Errorf("item %d placement = row %d col %d, want row %d col %d", i, p.Row, p.Col, want[0], want[1])
				}
				cyDataTestApprox(t, "2-col cell width", p.W, (width-gap)/2)
			}
			// 内容仍为原 items 顺序。
			cr := cyDescGridTestCellRenderer(t, r2.cells[0])
			if cr.label.Text != "发货单号" || len(cr.valueTexts) == 0 || cr.valueTexts[0].Text != "SF-8821-4467" {
				t.Errorf("cell 0 content changed after SetColumns: label=%q lines=%v", cr.label.Text, cr.valueTexts)
			}
		})
	}
}

// TC-C12-03：Span:9 越界归 1（记日志）；Columns:0 归 1（记日志）；越界 Columns 上限钳制到 6；不 panic。
func TestCyDescriptionGrid_TC_C12_03(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			logBuf, _ := cyDataTestCaptureLog(t)

			// Span:9（Columns:2）→ Span 归 1 并记日志；后续项应与其同行第 2 列。
			gSpan := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 2,
				Items: []DescItem{
					{Label: "A", Value: "1", Span: 9},
					{Label: "B", Value: "2"},
				},
			})
			// Columns:0 → 归 1 并记日志。
			gZero := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 0,
				Items:   []DescItem{{Label: "A", Value: "1"}},
			})
			// Columns:9 → 钳制到 6 并记日志。
			gMax := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 9,
				Items:   []DescItem{{Label: "A", Value: "1"}},
			})

			if gZero.columns != 1 {
				t.Errorf("Columns:0 → %d, want 1", gZero.columns)
			}
			if gMax.columns != cyDescGridMaxColumns {
				t.Errorf("Columns:9 → %d, want %d", gMax.columns, cyDescGridMaxColumns)
			}
			if gSpan.columns != 2 {
				t.Errorf("Columns:2 → %d, want 2", gSpan.columns)
			}
			rs := cyDescGridTestLayout(t, gSpan, fyne.NewSize(360, gSpan.MinSize().Height))
			if rs.cells[0].span != 1 {
				t.Errorf("Span:9 normalized to %d, want 1", rs.cells[0].span)
			}
			if rs.cells[1].span != 1 {
				t.Errorf("second item span = %d, want 1", rs.cells[1].span)
			}
			p0, _ := rs.grid.Placement(0)
			p1, _ := rs.grid.Placement(1)
			if p0.Span != 1 || p0.Row != 0 || p0.Col != 0 {
				t.Errorf("span-out-of-range item placement = %+v, want span1 row0 col0", p0)
			}
			if p1.Row != 0 || p1.Col != 1 {
				t.Errorf("following item placement = row %d col %d, want row 0 col 1", p1.Row, p1.Col)
			}

			if got := cyDataTestLogCount(logBuf, "[C12]"); got < 3 {
				t.Errorf("[C12] log lines = %d, want >= 3 (span, columns low, columns high); log=%q", got, logBuf.String())
			}
			if !strings.Contains(logBuf.String(), "Span 9") {
				t.Errorf("log = %q, want mention of Span 9", logBuf.String())
			}
			if !strings.Contains(logBuf.String(), "Columns 0") {
				t.Errorf("log = %q, want mention of Columns 0", logBuf.String())
			}

			// Columns:1 时 Span:2 同样越界归 1；默认列数常量保持规格值 2。
			logBuf.Reset()
			gOne := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 1,
				Items:   []DescItem{{Label: "A", Value: "1", Span: 2}},
			})
			r1 := cyDescGridTestLayout(t, gOne, fyne.NewSize(200, gOne.MinSize().Height))
			if r1.cells[0].span != 1 {
				t.Errorf("Span:2 with Columns:1 = %d, want 1", r1.cells[0].span)
			}
			if got := cyDataTestLogCount(logBuf, "Span 2"); got != 1 {
				t.Errorf("Span 2 log lines = %d, want 1", got)
			}
			if cyDescGridDefaultColumns != 2 {
				t.Errorf("default columns constant = %d, want 2", cyDescGridDefaultColumns)
			}
		})
	}
}

// TC-C12-04：Mono:true 的值使用主题等宽字体（TextStyle.Monospace，字号 12/12.5），
// 非 Mono 值为粗体；compact 与 normal 两档字字号正确。
func TestCyDescriptionGrid_TC_C12_04(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			// 主题确有独立等宽字体资源（C01 CyTheme），canvas.Text 通过 TextStyle.Monospace 取用。
			monoFont := test.Theme().Font(fyne.TextStyle{Monospace: true})
			regFont := test.Theme().Font(fyne.TextStyle{})
			if monoFont == nil || regFont == nil {
				t.Fatalf("theme fonts missing: mono=%v regular=%v", monoFont, regFont)
			}

			for _, size := range []string{"compact", "normal"} {
				wantMonoSize := float32(12)
				wantValueSize := float32(13)
				wantLabelSize := float32(11)
				if size == "normal" {
					wantMonoSize = 12.5
					wantValueSize = 13.5
					wantLabelSize = 11.5
				}
				g := NewCyDescriptionGrid(CyDescriptionGridOptions{
					Columns: 2,
					Size:    size,
					Items: []DescItem{
						{Label: "URI", Value: "usb://EPSON/LQ-630KII", Mono: true},
						{Label: "状态", Value: "在线"},
					},
				})
				r := cyDescGridTestLayout(t, g, fyne.NewSize(420, g.MinSize().Height))

				mcr := cyDescGridTestCellRenderer(t, r.cells[0])
				if len(mcr.valueTexts) == 0 {
					t.Fatalf("mono cell has no value text")
				}
				mt := mcr.valueTexts[0]
				if !mt.TextStyle.Monospace {
					t.Errorf("%s mono value TextStyle.Monospace = false, want true", size)
				}
				if mt.TextSize != wantMonoSize {
					t.Errorf("%s mono value size = %v, want %v", size, mt.TextSize, wantMonoSize)
				}
				if mt.TextStyle.Bold {
					t.Errorf("%s mono value should be regular monospace, not bold", size)
				}
				if mt.Text != "usb://EPSON/LQ-630KII" {
					t.Errorf("%s mono value text = %q", size, mt.Text)
				}
				if mcr.label.TextSize != wantLabelSize {
					t.Errorf("%s label size = %v, want %v", size, mcr.label.TextSize, wantLabelSize)
				}

				ncr := cyDescGridTestCellRenderer(t, r.cells[1])
				if len(ncr.valueTexts) == 0 {
					t.Fatalf("regular cell has no value text")
				}
				nt := ncr.valueTexts[0]
				if nt.TextStyle.Monospace || !nt.TextStyle.Bold {
					t.Errorf("%s non-mono value style = %+v, want bold non-mono", size, nt.TextStyle)
				}
				if nt.TextSize != wantValueSize {
					t.Errorf("%s non-mono value size = %v, want %v", size, nt.TextSize, wantValueSize)
				}
			}
		})
	}
}

// C12 外观与边界：grid 风格（白底格 + 1px border 间隙拼合）、compact 内边距、
// 空值渲染「—」、Tone 值色、LabelTone 覆盖、长值按字符换行不省略、未知 Style/Size/Tone 回退并记日志。
func TestCyDescriptionGrid_GridStyleWrapAndFallbacks(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			// grid 风格：normal 内边距 12×14；外框 Border；单元格 Surface；gap 1。
			grid := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 2, Style: "grid", Size: "normal",
				Items: []DescItem{
					{Label: "设备名称", Value: "EPSON LQ-630KII"},
					{Label: "型号", Value: ""},
				},
			})
			w := float32(480)
			gr := cyDescGridTestLayout(t, grid, fyne.NewSize(w, grid.MinSize().Height))
			cyDataTestAssertColor(t, "grid outer", gr.outer.FillColor, color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff})
			if !gr.outer.Visible() {
				t.Errorf("grid style outer border rect should be visible")
			}
			cyDataTestApprox(t, "grid outer width", gr.outer.Size().Width, w)
			p0, _ := gr.grid.Placement(0)
			p1, _ := gr.grid.Placement(1)
			cyDataTestApprox(t, "grid cell width", p0.W, (w-1)/2)
			cyDataTestApprox(t, "grid gap", p1.X-p0.X-p0.W, 1)
			c0 := cyDescGridTestCellRenderer(t, gr.cells[0])
			cyDataTestAssertColor(t, "grid cell bg", c0.bg.FillColor, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
			if c0.bg.StrokeWidth != 0 {
				t.Errorf("grid cell stroke width = %v, want 0", c0.bg.StrokeWidth)
			}
			// grid normal 内边距 12×14：标签起点 (14, 12)。
			cyDataTestApprox(t, "grid cell label x", c0.label.Position().X, 14)
			cyDataTestApprox(t, "grid cell label y", c0.label.Position().Y, 12)
			// 空值显示「—」。
			c1 := cyDescGridTestCellRenderer(t, gr.cells[1])
			if len(c1.valueTexts) == 0 || c1.valueTexts[0].Text != "—" {
				t.Errorf("empty value lines = %v, want [—]", c1.valueTexts)
			}
			// 外框高度覆盖整行内容。
			cyDataTestApprox(t, "grid outer height", gr.outer.Size().Height, p0.Y+p0.H)
			// 值顶部 = padV + 标签行高 + gap(4)。
			labelH := cyDescGridLineHeight(11.5, fyne.TextStyle{})
			cyDataTestApprox(t, "grid value y", c0.valueTexts[0].Position().Y, 12+labelH+4)

			// boxed compact：内边距 6×8、标签 11 / 值 13，小格高度 = 2*6 + 标签行高 + 2 + 值行高。
			boxedCompact := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 1, Style: "boxed", Size: "compact",
				Items: []DescItem{{Label: "标签", Value: "值"}},
			})
			bm := boxedCompact.MinSize()
			br := cyDescGridTestLayout(t, boxedCompact, fyne.NewSize(200, bm.Height))
			bcr := cyDescGridTestCellRenderer(t, br.cells[0])
			cyDataTestApprox(t, "compact boxed label x", bcr.label.Position().X, 8)
			cyDataTestApprox(t, "compact boxed label y", bcr.label.Position().Y, 6)
			if bcr.label.TextSize != 11 || bcr.valueTexts[0].TextSize != 13 {
				t.Errorf("compact fonts label=%v value=%v, want 11/13", bcr.label.TextSize, bcr.valueTexts[0].TextSize)
			}
			wantCellH := 2*6 + cyDescGridLineHeight(11, fyne.TextStyle{}) + 2 + cyDescGridLineHeight(13, fyne.TextStyle{Bold: true})
			cyDataTestApprox(t, "compact boxed height", bm.Height, wantCellH)
			cyDataTestApprox(t, "compact boxed cell height", bcr.bg.Size().Height, wantCellH)

			// 长值换行：Columns:1、窄宽下按字符换行且不省略，行高增大。
			longVal := "广东省深圳市南山区科技园科苑路十五号创盈科技园三栋五楼打印中心"
			wrapG := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 1, Size: "normal",
				Items: []DescItem{{Label: "收货地址", Value: longVal}},
			})
			wr := cyDescGridTestLayout(t, wrapG, fyne.NewSize(150, wrapG.MinSize().Height))
			wcr := cyDescGridTestCellRenderer(t, wr.cells[0])
			if wr.cells[0].lineCount <= 1 {
				t.Fatalf("long value lineCount = %d, want > 1 at width 150", wr.cells[0].lineCount)
			}
			var joined strings.Builder
			for i, tline := range wcr.valueTexts {
				if !tline.Visible() {
					continue
				}
				if i < wr.cells[0].lineCount {
					joined.WriteString(tline.Text)
				}
			}
			if joined.String() != longVal {
				t.Errorf("wrapped lines joined = %q, want full value %q (no ellipsis)", joined.String(), longVal)
			}
			if got := strings.Count(joined.String(), "…"); got != 0 {
				t.Errorf("wrapped value must not ellipsize, found %d ellipsis", got)
			}
			// 第二次布局行高大于单行高度。
			singleG := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 1, Size: "normal", Items: []DescItem{{Label: "收货地址", Value: "短"}},
			})
			_ = cyDescGridTestLayout(t, singleG, fyne.NewSize(150, singleG.MinSize().Height))
			if wr.cells[0].Size().Height <= singleG.rend.cells[0].Size().Height {
				t.Errorf("wrapped cell height %v should exceed single-line %v", wr.cells[0].Size().Height, singleG.rend.cells[0].Size().Height)
			}

			// Tone 与 LabelTone。
			labelTone := color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
			toneG := NewCyDescriptionGrid(CyDescriptionGridOptions{
				Columns: 1, LabelTone: labelTone,
				Items: []DescItem{
					{Label: "正常", Value: "文本", Tone: ""},
					{Label: "成功", Value: "在线", Tone: "ok"},
					{Label: "注意", Value: "偏低", Tone: "warn"},
					{Label: "错误", Value: "断开", Tone: "err"},
				},
			})
			tr := cyDescGridTestLayout(t, toneG, fyne.NewSize(300, toneG.MinSize().Height))
			wantTones := []color.NRGBA{
				{R: 0x1a, G: 0x24, B: 0x34, A: 0xff},
				{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff},
				{R: 0xd9, G: 0x77, B: 0x06, A: 0xff},
				{R: 0xdc, G: 0x26, B: 0x26, A: 0xff},
			}
			for i, c := range tr.cells {
				cr := cyDescGridTestCellRenderer(t, c)
				cyDataTestAssertColor(t, "tone value color", cr.valueTexts[0].Color, wantTones[i])
				cyDataTestAssertColor(t, "LabelTone override", cr.label.Color, labelTone)
			}
		})
	}
}

// C12 边界：未知 Style/Size/条目 Tone 回退并记 [C12] 日志；SetItems 替换条目；
// Columns 缺省（零值）按 TC-C12-03 归 1；只读、不实现 Tappable。
func TestCyDescriptionGrid_FallbacksAndSetItems(t *testing.T) {
	test.NewTempApp(t)
	logBuf, _ := cyDataTestCaptureLog(t)

	g := NewCyDescriptionGrid(CyDescriptionGridOptions{
		Columns: 2,
		Style:   "shadow",
		Size:    "huge",
		Items:   []DescItem{{Label: "A", Value: "1", Tone: "danger"}},
	})

	if g.style != cyDescGridStyleBoxed {
		t.Errorf("style fallback = %q, want boxed", g.style)
	}
	if g.size != cyDescGridSizeCompact {
		t.Errorf("size fallback = %q, want compact", g.size)
	}
	if g.rend != nil {
		t.Errorf("renderer should not exist before first layout")
	}
	if got := cyDataTestLogCount(logBuf, "[C12]"); got != 2 {
		t.Errorf("[C12] log lines = %d, want 2 (style, size); log=%q", got, logBuf.String())
	}

	r := cyDescGridTestLayout(t, g, fyne.NewSize(300, g.MinSize().Height))
	if got := cyDataTestLogCount(logBuf, "danger"); got != 1 {
		t.Errorf("item tone log lines = %d, want 1; log=%q", got, logBuf.String())
	}
	cr := cyDescGridTestCellRenderer(t, r.cells[0])
	cyDataTestAssertColor(t, "unknown item tone falls back to text", cr.valueTexts[0].Color, color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff})

	// SetItems：替换全部条目，旧内容不再渲染，渲染器对象不变。
	g.SetItems([]DescItem{{Label: "B", Value: "2"}, {Label: "C", Value: "3"}})
	r2 := cyDescGridTestRenderer(t, g)
	if r2 != r {
		t.Fatalf("SetItems rebuilt the renderer")
	}
	r2 = cyDescGridTestLayout(t, g, fyne.NewSize(300, g.MinSize().Height))
	if len(r2.cells) != 2 {
		t.Fatalf("cells after SetItems = %d, want 2", len(r2.cells))
	}
	c0 := cyDescGridTestCellRenderer(t, r2.cells[0])
	c1 := cyDescGridTestCellRenderer(t, r2.cells[1])
	if c0.label.Text != "B" || c0.valueTexts[0].Text != "2" {
		t.Errorf("cell 0 after SetItems = %q/%q, want B/2", c0.label.Text, c0.valueTexts[0].Text)
	}
	if c1.label.Text != "C" || c1.valueTexts[0].Text != "3" {
		t.Errorf("cell 1 after SetItems = %q/%q, want C/3", c1.label.Text, c1.valueTexts[0].Text)
	}
	for _, cell := range r2.cells {
		ccr := cyDescGridTestCellRenderer(t, cell)
		for _, vt := range ccr.valueTexts {
			if vt.Text == "A" || vt.Text == "1" {
				t.Errorf("old item text %q still rendered after SetItems", vt.Text)
			}
		}
	}

	// 空 Items：MinSize 0，不 panic。
	empty := NewCyDescriptionGrid(CyDescriptionGridOptions{Columns: 2})
	em := empty.MinSize()
	if em.Width != 0 || em.Height != 0 {
		t.Errorf("empty grid MinSize = %v, want 0x0", em)
	}
	er := cyDescGridTestLayout(t, empty, fyne.NewSize(300, 0))
	if len(er.cells) != 0 {
		t.Errorf("empty grid cells = %d, want 0", len(er.cells))
	}

	// SetColumns 越界钳制并记日志。
	logBuf.Reset()
	g.SetColumns(0)
	if g.columns != 1 {
		t.Errorf("SetColumns(0) → %d, want 1", g.columns)
	}
	g.SetColumns(99)
	if g.columns != cyDescGridMaxColumns {
		t.Errorf("SetColumns(99) → %d, want %d", g.columns, cyDescGridMaxColumns)
	}
	if got := cyDataTestLogCount(logBuf, "[C12]"); got != 2 {
		t.Errorf("[C12] log lines from SetColumns = %d, want 2", got)
	}

	if _, ok := interface{}(g).(fyne.Tappable); ok {
		t.Errorf("CyDescriptionGrid must not implement fyne.Tappable")
	}
}
