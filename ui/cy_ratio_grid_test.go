package ui

import (
	"bytes"
	"log"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type cyRatioGridTestObject struct {
	min    fyne.Size
	size   fyne.Size
	pos    fyne.Position
	hidden bool
}

func newCyRatioGridTestObject(w, h float32) *cyRatioGridTestObject {
	return &cyRatioGridTestObject{min: fyne.NewSize(w, h)}
}

func (o *cyRatioGridTestObject) MinSize() fyne.Size      { return o.min }
func (o *cyRatioGridTestObject) Resize(s fyne.Size)      { o.size = s }
func (o *cyRatioGridTestObject) Move(p fyne.Position)    { o.pos = p }
func (o *cyRatioGridTestObject) Position() fyne.Position { return o.pos }
func (o *cyRatioGridTestObject) Size() fyne.Size         { return o.size }
func (o *cyRatioGridTestObject) Visible() bool           { return !o.hidden }
func (o *cyRatioGridTestObject) Show()                   { o.hidden = false }
func (o *cyRatioGridTestObject) Hide()                   { o.hidden = true }
func (o *cyRatioGridTestObject) Refresh()                {}

func cyRatioGridTestCloseTo(t *testing.T, name string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 1 {
		t.Errorf("%s = %.2f, want %.2f (±1)", name, got, want)
	}
}

func cyRatioGridTestExact(t *testing.T, name string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.01 {
		t.Errorf("%s = %.2f, want %.2f", name, got, want)
	}
}

func cyRatioGridTestCaptureLog() (*bytes.Buffer, func()) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	return &buf, func() { log.SetOutput(prev) }
}

func TestCyRatioGridLayout_TC_C04_01(t *testing.T) {
	test.NewTempApp(t)

	t.Run("spec_width_1892", func(t *testing.T) {
		objs := []*cyRatioGridTestObject{
			newCyRatioGridTestObject(10, 10),
			newCyRatioGridTestObject(10, 10),
			newCyRatioGridTestObject(10, 10),
		}
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{0.92, 1.5, 0.92},
			Gap:     12,
			Cells: []CyGridCell{
				{Row: 0, Col: 0, Content: objs[0]},
				{Row: 0, Col: 1, Content: objs[1]},
				{Row: 0, Col: 2, Content: objs[2]},
			},
		})
		grid.Resize(fyne.NewSize(1892, 600))

		avail := float32(1892 - 24)
		wantW := []float32{
			avail * 0.92 / 3.34,
			avail * 1.5 / 3.34,
			avail * 0.92 / 3.34,
		}
		wantX := []float32{
			0,
			wantW[0] + 12,
			wantW[0] + 12 + wantW[1] + 12,
		}
		for i, obj := range objs {
			cyRatioGridTestCloseTo(t, "col width", obj.Size().Width, wantW[i])
			cyRatioGridTestCloseTo(t, "col x", obj.Position().X, wantX[i])
			cyRatioGridTestExact(t, "row height", obj.Size().Height, 600)
			cyRatioGridTestExact(t, "row y", obj.Position().Y, 0)
		}
	})

	t.Run("resolutions_1920x1080_and_1366x768", func(t *testing.T) {
		cases := []struct {
			name       string
			width      float32
			height     float32
			gap        float32
			firstRowH  float32
			secondRowH float32
		}{
			{name: "1920x1080", width: 1920 - 28, height: 900, gap: 12, firstRowH: 256, secondRowH: 900 - 256 - 12},
			{name: "1366x768_compact", width: 1366 - 20, height: 600, gap: 9, firstRowH: 242, secondRowH: 600 - 242 - 9},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				tasks := make([]*cyRatioGridTestObject, 5)
				for i := range tasks {
					tasks[i] = newCyRatioGridTestObject(10, 10)
				}
				grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
					Columns: []float32{0.92, 1.5, 0.92},
					Rows: []CyGridRow{
						{Kind: "fixed", Value: tc.firstRowH},
						{Kind: "weight", Value: 1},
					},
					Gap: tc.gap,
					Cells: []CyGridCell{
						{Row: 0, Col: 0, Content: tasks[0]},
						{Row: 1, Col: 0, Content: tasks[1]},
						{Row: 0, Col: 1, RowSpan: 2, Content: tasks[2]},
						{Row: 0, Col: 2, Content: tasks[3]},
						{Row: 1, Col: 2, Content: tasks[4]},
					},
				})
				grid.Resize(fyne.NewSize(tc.width, tc.height))

				availW := tc.width - 2*tc.gap
				wantW := []float32{
					availW * 0.92 / 3.34,
					availW * 1.5 / 3.34,
					availW * 0.92 / 3.34,
				}
				cyRatioGridTestCloseTo(t, "col0 width", tasks[0].Size().Width, wantW[0])
				cyRatioGridTestCloseTo(t, "col1 width", tasks[2].Size().Width, wantW[1])
				cyRatioGridTestCloseTo(t, "col2 width", tasks[3].Size().Width, wantW[2])
				cyRatioGridTestExact(t, "row0 height", tasks[0].Size().Height, tc.firstRowH)
				cyRatioGridTestExact(t, "row1 height", tasks[1].Size().Height, tc.secondRowH)
				cyRatioGridTestExact(t, "row1 y", tasks[1].Position().Y, tc.firstRowH+tc.gap)
				cyRatioGridTestExact(t, "queue span height", tasks[2].Size().Height, tc.height)
			})
		}
	})
}

func TestCyRatioGridLayout_TC_C04_02(t *testing.T) {
	test.NewTempApp(t)

	leftTop := newCyRatioGridTestObject(10, 10)
	rightTop := newCyRatioGridTestObject(10, 10)
	leftBottom := newCyRatioGridTestObject(10, 10)
	grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{0.92, 1.5, 0.92},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: 256},
			{Kind: "weight", Value: 1},
		},
		Gap: 12,
		Cells: []CyGridCell{
			{Row: 0, Col: 0, Content: leftTop},
			{Row: 0, Col: 2, Content: rightTop},
			{Row: 1, Col: 0, Content: leftBottom},
		},
	})
	grid.Resize(fyne.NewSize(1892, 900))

	cyRatioGridTestExact(t, "fixed row height", leftTop.Size().Height, 256)
	cyRatioGridTestExact(t, "fixed row right card height", rightTop.Size().Height, 256)
	cyRatioGridTestExact(t, "fixed row left top y", leftTop.Position().Y, 0)
	cyRatioGridTestExact(t, "fixed row right top y", rightTop.Position().Y, 0)
	cyRatioGridTestExact(t, "weight row height", leftBottom.Size().Height, 632)
	cyRatioGridTestExact(t, "weight row y", leftBottom.Position().Y, 256+12)
	if leftTop.Size().Height != rightTop.Size().Height || leftTop.Position().Y != rightTop.Position().Y {
		t.Errorf("fixed row cards should be top aligned and equal height: left=%v/%v right=%v/%v",
			leftTop.Position(), leftTop.Size(), rightTop.Position(), rightTop.Size())
	}
}

func TestCyRatioGridLayout_TC_C04_03(t *testing.T) {
	test.NewTempApp(t)

	for _, tc := range []struct {
		name   string
		width  float32
		height float32
	}{
		{name: "1920x1080", width: 1892, height: 900},
		{name: "1366x768", width: 1346, height: 600},
	} {
		t.Run(tc.name, func(t *testing.T) {
			banner := newCyRatioGridTestObject(300, 96)
			left := newCyRatioGridTestObject(100, 50)
			right := newCyRatioGridTestObject(120, 60)
			grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
				Columns: []float32{1, 1.15},
				Rows: []CyGridRow{
					{Kind: "fixed", Value: 0},
					{Kind: "weight", Value: 1},
				},
				Gap: 12,
				Cells: []CyGridCell{
					{Row: 0, Col: 0, ColSpan: 2, Content: banner},
					{Row: 1, Col: 0, Content: left},
					{Row: 1, Col: 1, Content: right},
				},
			})
			grid.Resize(fyne.NewSize(tc.width, tc.height))

			cyRatioGridTestExact(t, "adaptive row height", banner.Size().Height, 96)
			cyRatioGridTestExact(t, "adaptive row banner y", banner.Position().Y, 0)
			cyRatioGridTestCloseTo(t, "banner span width", banner.Size().Width, tc.width)
			wantH := tc.height - 96 - 12
			wantCol0 := (tc.width - 12) * 1 / 2.15
			cyRatioGridTestCloseTo(t, "second row height", left.Size().Height, wantH)
			cyRatioGridTestCloseTo(t, "second row right height", right.Size().Height, wantH)
			cyRatioGridTestExact(t, "second row y", left.Position().Y, 96+12)
			cyRatioGridTestCloseTo(t, "second row col0 width", left.Size().Width, wantCol0)
			cyRatioGridTestCloseTo(t, "second row col1 x", right.Position().X, wantCol0+12)
		})
	}
}

func TestCyRatioGridLayout_TC_C04_04(t *testing.T) {
	test.NewTempApp(t)

	var mu sync.Mutex
	var got []Breakpoint
	grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1},
		Rows:    []CyGridRow{{Kind: "weight", Value: 1}},
		Gap:     12,
		Cells:   []CyGridCell{{Row: 0, Col: 0, Content: newCyRatioGridTestObject(10, 10)}},
		OnBreakpoint: func(bp Breakpoint) {
			mu.Lock()
			got = append(got, bp)
			mu.Unlock()
		},
	})

	grid.Resize(fyne.NewSize(1501, 400))
	mu.Lock()
	if len(got) != 0 {
		t.Fatalf("baseline layout should not invoke OnBreakpoint, got %v", got)
	}
	mu.Unlock()

	// 在 100ms 窗口内多次重排：只应合批为一次 compact 回调。
	grid.Resize(fyne.NewSize(1399, 400))
	grid.Refresh()
	grid.Resize(fyne.NewSize(1390, 400))
	grid.Refresh()

	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n >= 1 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(160 * time.Millisecond)

	mu.Lock()
	snapshot := append([]Breakpoint(nil), got...)
	mu.Unlock()
	if len(snapshot) != 1 || snapshot[0] != BPCompact {
		t.Fatalf("OnBreakpoint calls = %v, want [%s]", snapshot, BPCompact)
	}
}

func TestCyRatioGridLayout_BreakpointReturnAndRetarget(t *testing.T) {
	test.NewTempApp(t)

	t.Run("return_to_last_notified_cancels_pending", func(t *testing.T) {
		var mu sync.Mutex
		var got []Breakpoint
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1},
			Rows:    []CyGridRow{{Kind: "weight", Value: 1}},
			Cells:   []CyGridCell{{Row: 0, Col: 0, Content: newCyRatioGridTestObject(10, 10)}},
			OnBreakpoint: func(bp Breakpoint) {
				mu.Lock()
				got = append(got, bp)
				mu.Unlock()
			},
		})
		grid.Resize(fyne.NewSize(1501, 400)) // baseline wide
		grid.Resize(fyne.NewSize(1399, 400)) // 进入 compact 防抖窗口
		grid.Resize(fyne.NewSize(1501, 400)) // 回到已通知 wide，应取消待回调
		time.Sleep(180 * time.Millisecond)

		mu.Lock()
		snapshot := append([]Breakpoint(nil), got...)
		mu.Unlock()
		if len(snapshot) != 0 {
			t.Fatalf("returning to last notified breakpoint should cancel callback, got %v", snapshot)
		}
	})

	t.Run("multiple_changes_within_window_use_final_breakpoint", func(t *testing.T) {
		var mu sync.Mutex
		var got []Breakpoint
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1},
			Rows:    []CyGridRow{{Kind: "weight", Value: 1}},
			Cells:   []CyGridCell{{Row: 0, Col: 0, Content: newCyRatioGridTestObject(10, 10)}},
			OnBreakpoint: func(bp Breakpoint) {
				mu.Lock()
				got = append(got, bp)
				mu.Unlock()
			},
		})
		grid.Resize(fyne.NewSize(1501, 400)) // baseline wide
		grid.Resize(fyne.NewSize(1399, 400)) // compact
		grid.Resize(fyne.NewSize(1450, 400)) // medium（最终断点）
		time.Sleep(180 * time.Millisecond)

		mu.Lock()
		snapshot := append([]Breakpoint(nil), got...)
		mu.Unlock()
		if len(snapshot) != 1 || snapshot[0] != BPMedium {
			t.Fatalf("OnBreakpoint calls = %v, want [%s]", snapshot, BPMedium)
		}
	})

	t.Run("set_on_breakpoint_nil_is_safe", func(t *testing.T) {
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1},
			Rows:    []CyGridRow{{Kind: "weight", Value: 1}},
			Cells:   []CyGridCell{{Row: 0, Col: 0, Content: newCyRatioGridTestObject(10, 10)}},
		})
		grid.SetOnBreakpoint(nil)
		grid.Resize(fyne.NewSize(1501, 400))
		grid.Resize(fyne.NewSize(1399, 400))
		time.Sleep(160 * time.Millisecond)
	})
}

func TestCyRatioGridLayout_TC_C04_05(t *testing.T) {
	test.NewTempApp(t)

	buf, restore := cyRatioGridTestCaptureLog()
	defer restore()

	invalid := newCyRatioGridTestObject(20, 20)
	first := newCyRatioGridTestObject(10, 10)
	second := newCyRatioGridTestObject(10, 10)
	grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1, 1, 1},
		Gap:     12,
		Cells: []CyGridCell{
			{Row: 0, Col: 0, Content: first},
			{Row: 0, Col: 5, Content: invalid},
			{Row: 0, Col: 1, Content: second},
		},
	})
	grid.Resize(fyne.NewSize(1200, 300))
	grid.Refresh()

	if invalid.Position() != fyne.NewPos(0, 0) || invalid.Size() != fyne.NewSize(0, 0) {
		t.Errorf("out-of-bounds cell should be ignored, got pos=%v size=%v", invalid.Position(), invalid.Size())
	}
	if first.Size().Width <= 0 || first.Size().Height <= 0 {
		t.Errorf("valid cell should be laid out, got %v", first.Size())
	}
	if second.Size().Width <= 0 || second.Size().Height <= 0 {
		t.Errorf("valid cell should be laid out, got %v", second.Size())
	}
	cyRatioGridTestCloseTo(t, "second cell x", second.Position().X, first.Size().Width+12)

	text := buf.String()
	lines := 0
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.Contains(line, "out of bounds") {
			lines++
		}
	}
	if lines != 1 {
		t.Fatalf("out-of-bounds log count = %d, want 1; logs:\n%s", lines, text)
	}
	if !strings.Contains(text, "[C04]") {
		t.Errorf("debug log should carry [C04] prefix, got %q", text)
	}
}

func TestCyRatioGridLayout_SpansAndNoOverlap(t *testing.T) {
	test.NewTempApp(t)

	current := newCyRatioGridTestObject(10, 10)
	shipment := newCyRatioGridTestObject(10, 10)
	queue := newCyRatioGridTestObject(10, 10)
	stats := newCyRatioGridTestObject(10, 10)
	history := newCyRatioGridTestObject(10, 10)
	grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{0.92, 1.5, 0.92},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: 256},
			{Kind: "weight", Value: 1},
		},
		Gap: 12,
		Cells: []CyGridCell{
			{Row: 0, Col: 0, Content: current},
			{Row: 1, Col: 0, Content: shipment},
			{Row: 0, Col: 1, RowSpan: 2, Content: queue},
			{Row: 0, Col: 2, Content: stats},
			{Row: 1, Col: 2, Content: history},
		},
	})
	grid.Resize(fyne.NewSize(1892, 900))

	// 跨两行的队列卡占满整高，不与同列其他卡重叠。
	cyRatioGridTestExact(t, "queue y", queue.Position().Y, 0)
	cyRatioGridTestExact(t, "queue height", queue.Size().Height, 900)
	cyRatioGridTestExact(t, "current y", current.Position().Y, 0)
	cyRatioGridTestExact(t, "current height", current.Size().Height, 256)
	cyRatioGridTestExact(t, "stats y", stats.Position().Y, 0)
	cyRatioGridTestExact(t, "stats height", stats.Size().Height, 256)
	cyRatioGridTestExact(t, "shipment y", shipment.Position().Y, 256+12)
	cyRatioGridTestExact(t, "shipment height", shipment.Size().Height, 632)
	cyRatioGridTestExact(t, "history y", history.Position().Y, 256+12)
	cyRatioGridTestExact(t, "history height", history.Size().Height, 632)

	cyRatioGridTestCloseTo(t, "queue-to-stats gap", stats.Position().X-(queue.Position().X+queue.Size().Width), 12)
	cyRatioGridTestCloseTo(t, "current-to-queue gap", queue.Position().X-(current.Position().X+current.Size().Width), 12)
	cyRatioGridTestCloseTo(t, "left bottom edge", shipment.Position().Y+shipment.Size().Height, 900)
	cyRatioGridTestCloseTo(t, "right bottom edge", history.Position().Y+history.Size().Height, 900)

	r := grid.CreateRenderer()
	objs := r.Objects()
	if len(objs) != 5 {
		t.Fatalf("renderer objects = %d, want 5", len(objs))
	}
	wantOrder := []fyne.CanvasObject{current, shipment, queue, stats, history}
	for i, obj := range wantOrder {
		if objs[i] != obj {
			t.Errorf("renderer object %d order mismatch", i)
		}
	}
}

func TestCyRatioGridLayout_SettersPreserveObjectsAndRelayout(t *testing.T) {
	test.NewTempApp(t)

	a := newCyRatioGridTestObject(10, 10)
	b := newCyRatioGridTestObject(10, 10)
	c := newCyRatioGridTestObject(10, 10)
	grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1, 1},
		Rows: []CyGridRow{
			{Kind: "fixed", Value: 100},
			{Kind: "weight", Value: 1},
		},
		Gap: 12,
		Cells: []CyGridCell{
			{Row: 0, Col: 0, Content: a},
			{Row: 0, Col: 1, Content: b},
			{Row: 1, Col: 0, Content: c},
		},
	})
	grid.Resize(fyne.NewSize(1200, 400))
	cyRatioGridTestExact(t, "initial row0 height", a.Size().Height, 100)
	cyRatioGridTestExact(t, "initial row1 y", c.Position().Y, 112)
	cyRatioGridTestExact(t, "initial row1 height", c.Size().Height, 288)

	before := grid.CreateRenderer().Objects()
	objPtrs := make([]fyne.CanvasObject, len(before))
	copy(objPtrs, before)

	grid.SetRows([]CyGridRow{
		{Kind: "fixed", Value: 150},
		{Kind: "weight", Value: 1},
	})
	cyRatioGridTestExact(t, "row0 height after SetRows", a.Size().Height, 150)
	cyRatioGridTestExact(t, "row1 y after SetRows", c.Position().Y, 162)
	cyRatioGridTestExact(t, "row1 height after SetRows", c.Size().Height, 238)

	grid.SetGap(0)
	cyRatioGridTestExact(t, "row0 height after SetGap(0)", a.Size().Height, 150)
	cyRatioGridTestExact(t, "row1 y after SetGap(0)", c.Position().Y, 150)
	cyRatioGridTestCloseTo(t, "col0 width after SetGap(0)", a.Size().Width, 600)
	cyRatioGridTestCloseTo(t, "col1 x after SetGap(0)", b.Position().X, 600)

	grid.SetGap(30)
	cyRatioGridTestExact(t, "row1 y after SetGap(30) clamp", c.Position().Y, 150+24)
	cyRatioGridTestCloseTo(t, "col0 width after SetGap(30) clamp", a.Size().Width, (1200-24)/2.0)
	cyRatioGridTestCloseTo(t, "col1 x after SetGap(30) clamp", b.Position().X, (1200-24)/2.0+24)

	grid.SetGap(-5)
	cyRatioGridTestCloseTo(t, "col0 width after SetGap(-5) clamp", a.Size().Width, 600)

	grid.SetColumns([]float32{1, 2})
	cyRatioGridTestCloseTo(t, "col0 width after SetColumns", a.Size().Width, 400)
	cyRatioGridTestCloseTo(t, "col1 width after SetColumns", b.Size().Width, 800)
	cyRatioGridTestCloseTo(t, "col1 x after SetColumns", b.Position().X, 400)

	after := grid.CreateRenderer().Objects()
	if len(after) != len(objPtrs) {
		t.Fatalf("object count changed after setters: %d -> %d", len(objPtrs), len(after))
	}
	for i := range after {
		if after[i] != objPtrs[i] {
			t.Errorf("object %d was recreated by setters", i)
		}
	}
}

func TestCyRatioGridLayout_DefaultsNormalizationAndMinSize(t *testing.T) {
	test.NewTempApp(t)

	t.Run("defaults_and_constructor_gap", func(t *testing.T) {
		a := newCyRatioGridTestObject(10, 10)
		b := newCyRatioGridTestObject(10, 10)
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1, 1},
			Gap:     0, // 构造时 0 视为默认 12
			Cells: []CyGridCell{
				{Row: 0, Col: 0, Content: a},
				{Row: 0, Col: 1, Content: b},
			},
		})
		grid.Resize(fyne.NewSize(200, 300))
		cyRatioGridTestCloseTo(t, "default gap width", a.Size().Width, (200-12)/2.0)
		cyRatioGridTestCloseTo(t, "default gap x", b.Position().X, (200-12)/2.0+12)
		cyRatioGridTestExact(t, "nil rows single weight height", a.Size().Height, 300)

		empty := NewCyRatioGridLayout(CyRatioGridLayoutOptions{Cells: []CyGridCell{{Content: a}}})
		empty.Resize(fyne.NewSize(300, 200))
		cyRatioGridTestExact(t, "nil columns single column width", a.Size().Width, 300)
		cyRatioGridTestExact(t, "nil columns single column height", a.Size().Height, 200)
	})

	t.Run("invalid_columns_rows_and_spans_do_not_panic", func(t *testing.T) {
		buf, restore := cyRatioGridTestCaptureLog()
		defer restore()

		objs := make([]*cyRatioGridTestObject, 4)
		for i := range objs {
			objs[i] = newCyRatioGridTestObject(10, 10)
		}
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1, 0, -2, 2, 3, 4},
			Rows: []CyGridRow{
				{Kind: "bogus", Value: 0},
				{Kind: "fixed", Value: -10},
			},
			Gap: 100,
			Cells: []CyGridCell{
				{Row: 0, Col: 0, RowSpan: 0, ColSpan: -1, Content: objs[0]},
				{Row: 0, Col: 1, Content: objs[1]},
				{Row: 0, Col: 2, Content: objs[2]},
				{Row: 0, Col: 3, Content: objs[3]},
			},
		})
		grid.Resize(fyne.NewSize(1200, 400))
		for i, obj := range objs {
			if obj.Size().Width <= 0 || obj.Size().Height <= 0 {
				t.Errorf("object %d should be laid out with positive size, got %v", i, obj.Size())
			}
		}
		// gap 100 越界夹取到 24；4 列宽度和为 1200-3*24。
		total := objs[0].Size().Width + objs[1].Size().Width + objs[2].Size().Width + objs[3].Size().Width
		cyRatioGridTestCloseTo(t, "clamped gap total width", total, 1200-3*24)
		if !strings.Contains(buf.String(), "[C04]") {
			t.Errorf("invalid inputs should log debug messages, got %q", buf.String())
		}
	})

	t.Run("minsize_formula", func(t *testing.T) {
		cell := newCyRatioGridTestObject(100, 40)
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1, 1},
			Gap:     12,
			Cells: []CyGridCell{
				{Row: 0, Col: 0, Content: cell},
			},
		})
		min := grid.MinSize()
		cyRatioGridTestCloseTo(t, "MinSize width", min.Width, 200+12)
		cyRatioGridTestCloseTo(t, "MinSize height", min.Height, 40)
	})
}

func TestCyRatioGridLayout_MinSizeRowsAndSpan(t *testing.T) {
	test.NewTempApp(t)

	t.Run("fixed_plus_weight_rows", func(t *testing.T) {
		cell := newCyRatioGridTestObject(100, 30)
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1, 1},
			Rows: []CyGridRow{
				{Kind: "fixed", Value: 50},
				{Kind: "weight", Value: 1},
			},
			Gap: 12,
			Cells: []CyGridCell{
				{Row: 1, Col: 0, Content: cell},
			},
		})
		min := grid.MinSize()
		cyRatioGridTestCloseTo(t, "MinSize width", min.Width, 200+12)
		cyRatioGridTestCloseTo(t, "MinSize height", min.Height, 50+30+12)
	})

	t.Run("banner_span_width_and_adaptive_height", func(t *testing.T) {
		banner := newCyRatioGridTestObject(500, 96)
		grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
			Columns: []float32{1, 1.15},
			Rows: []CyGridRow{
				{Kind: "fixed", Value: 0},
				{Kind: "weight", Value: 1},
			},
			Gap: 12,
			Cells: []CyGridCell{
				{Row: 0, Col: 0, ColSpan: 2, Content: banner},
			},
		})
		min := grid.MinSize()
		cyRatioGridTestCloseTo(t, "banner span MinSize width", min.Width, 500)
		cyRatioGridTestCloseTo(t, "adaptive row MinSize height", min.Height, 96+12)
	})
}

func TestCyRatioGridLayout_DuplicateOccupancy(t *testing.T) {
	test.NewTempApp(t)

	buf, restore := cyRatioGridTestCaptureLog()
	defer restore()

	first := newCyRatioGridTestObject(10, 10)
	second := newCyRatioGridTestObject(10, 10)
	grid := NewCyRatioGridLayout(CyRatioGridLayoutOptions{
		Columns: []float32{1, 1},
		Gap:     12,
		Cells: []CyGridCell{
			{Row: 0, Col: 0, Content: first},
			{Row: 0, Col: 0, Content: second},
		},
	})
	grid.Resize(fyne.NewSize(400, 200))
	grid.Refresh()

	cyRatioGridTestCloseTo(t, "later cell width", second.Size().Width, (400-12)/2.0)
	cyRatioGridTestCloseTo(t, "later cell height", second.Size().Height, 200)
	cyRatioGridTestCloseTo(t, "later cell x", second.Position().X, 0)

	text := buf.String()
	if strings.Count(text, "overlaps") != 1 {
		t.Fatalf("overlap log count = %d, want 1; logs:\n%s", strings.Count(text, "overlaps"), text)
	}
	if !strings.Contains(text, "[C04]") {
		t.Errorf("overlap log should carry [C04] prefix, got %q", text)
	}

	r := grid.CreateRenderer()
	objs := r.Objects()
	if len(objs) != 2 || objs[0] != first || objs[1] != second {
		t.Fatalf("later duplicate should follow earlier cell in render order, got %d objects", len(objs))
	}
}
