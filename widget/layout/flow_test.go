package layout

import (
	"testing"

	"fyne.io/fyne/v2"
)

type testObject struct {
	min    fyne.Size
	size   fyne.Size
	pos    fyne.Position
	hidden bool
}

func (o *testObject) MinSize() fyne.Size      { return o.min }
func (o *testObject) Resize(size fyne.Size)   { o.size = size }
func (o *testObject) Size() fyne.Size         { return o.size }
func (o *testObject) Move(pos fyne.Position)  { o.pos = pos }
func (o *testObject) Position() fyne.Position { return o.pos }
func (o *testObject) Visible() bool           { return !o.hidden }
func (o *testObject) Show()                   { o.hidden = false }
func (o *testObject) Hide()                   { o.hidden = true }
func (o *testObject) Refresh()                {}

func newTestObject(w, h float32) *testObject {
	return &testObject{min: fyne.NewSize(w, h)}
}

func TestFlowLayoutWrapsAndPositions(t *testing.T) {
	objs := []fyne.CanvasObject{
		newTestObject(100, 30),
		newTestObject(100, 30),
		newTestObject(100, 30),
		newTestObject(100, 30),
	}
	flow := NewFlowLayout(10, 10)

	flow.Layout(objs, fyne.NewSize(250, 300))

	want := []fyne.Position{
		fyne.NewPos(0, 0),
		fyne.NewPos(110, 0),
		fyne.NewPos(0, 40),
		fyne.NewPos(110, 40),
	}
	for i, obj := range objs {
		if got := obj.Position(); got != want[i] {
			t.Errorf("obj %d position = %+v, want %+v", i, got, want[i])
		}
		if got := obj.Size(); got != fyne.NewSize(100, 30) {
			t.Errorf("obj %d size = %+v, want 100x30", i, got)
		}
	}

	// 两行、每行宽 210、高 30，行间距 10。
	if got, want := flow.MinSize(objs), fyne.NewSize(210, 70); got != want {
		t.Errorf("min size = %+v, want %+v", got, want)
	}
}

func TestFlowLayoutAlignment(t *testing.T) {
	cases := []struct {
		name      string
		alignment FlowAlignment
		wantFirst float32
	}{
		{"leading", FlowAlignLeading, 0},
		{"center", FlowAlignCenter, 45},
		{"trailing", FlowAlignTrailing, 90},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			objs := []fyne.CanvasObject{
				newTestObject(100, 30),
				newTestObject(100, 30),
			}
			flow := NewFlowLayout(10, 8)
			flow.Alignment = tc.alignment

			// 容器宽 300，单行内容宽 210。
			flow.Layout(objs, fyne.NewSize(300, 100))

			if got := objs[0].Position().X; got != tc.wantFirst {
				t.Errorf("first item x = %v, want %v", got, tc.wantFirst)
			}
			if got := objs[1].Position().X; got != tc.wantFirst+110 {
				t.Errorf("second item x = %v, want %v", got, tc.wantFirst+110)
			}
			if got, want := flow.MinSize(objs), fyne.NewSize(210, 30); got != want {
				t.Errorf("min size = %+v, want %+v", got, want)
			}
		})
	}
}

func TestFlowLayoutSkipsHiddenObjects(t *testing.T) {
	first := newTestObject(80, 24)
	hidden := newTestObject(80, 24)
	hidden.Hide()
	last := newTestObject(80, 24)

	flow := NewFlowLayout(8, 6)
	flow.Layout([]fyne.CanvasObject{first, hidden, last}, fyne.NewSize(200, 100))

	if got := last.Position(); got != fyne.NewPos(88, 0) {
		t.Errorf("hidden object should not take space, last pos = %+v", got)
	}
	if got, want := flow.MinSize([]fyne.CanvasObject{first, hidden, last}), fyne.NewSize(168, 24); got != want {
		t.Errorf("min size = %+v, want %+v", got, want)
	}
}

func TestFlowLayoutMinSizeBeforeLayout(t *testing.T) {
	objs := []fyne.CanvasObject{newTestObject(120, 20), newTestObject(80, 30)}
	flow := NewFlowLayout(4, 5)

	// 尚未 Layout：最宽 120，每项独占一行时高度 20+5+30=55。
	if got, want := flow.MinSize(objs), fyne.NewSize(120, 55); got != want {
		t.Errorf("initial min size = %+v, want %+v", got, want)
	}
	if got := flow.MinSize(nil); got != (fyne.Size{}) {
		t.Errorf("empty min size = %+v, want zero", got)
	}
}

func TestNewFlowLayoutClampsNegativeGaps(t *testing.T) {
	flow := NewFlowLayout(-4, -2)
	if flow.HorizontalGap != 0 || flow.VerticalGap != 0 {
		t.Fatalf("negative gaps should be clamped to 0, got %v/%v", flow.HorizontalGap, flow.VerticalGap)
	}
}
