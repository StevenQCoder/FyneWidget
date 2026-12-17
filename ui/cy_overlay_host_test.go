package ui

import (
	"bytes"
	"image/color"
	"log"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

type cyOverlayTestTap struct {
	widget.BaseWidget
	taps int
}

func (t *cyOverlayTestTap) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := canvas.NewRectangle(color.NRGBA{R: 0xee, G: 0xee, B: 0xee, A: 0xff})
	return widget.NewSimpleRenderer(r)
}

func (t *cyOverlayTestTap) Tapped(*fyne.PointEvent) { t.taps++ }

func cyOverlayTestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.White)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func cyOverlayTestRenderer(t *testing.T, h *CyOverlayHost) *cyOverlayHostRenderer {
	t.Helper()
	vr := test.WidgetRenderer(h.viewObject().(*cyOverlayHostView))
	r, ok := vr.(*cyOverlayHostRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyOverlayHostRenderer", vr)
	}
	return r
}

func cyOverlayTestFindMask(t *testing.T, obj fyne.CanvasObject) *cyMask {
	t.Helper()
	box, ok := obj.(*fyne.Container)
	if !ok {
		t.Fatalf("layer view = %T, want *fyne.Container", obj)
	}
	for _, o := range box.Objects {
		if m, ok := o.(*cyMask); ok {
			return m
		}
	}
	return nil
}

func TestCyOverlayHost_TC_C30_01(t *testing.T) {
	test.NewTempApp(t)
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{ID: "help", Z: ZHelp, Mask: true, Content: cyOverlayTestBox(200, 100)})
	h.Show(OverlayLayer{ID: "toasts", Z: ZToast, Content: cyOverlayTestBox(100, 50)})
	h.Show(OverlayLayer{ID: "check", Z: ZCheckDetail, Mask: true, Content: cyOverlayTestBox(150, 80)})
	if h.Count() != 3 {
		t.Fatalf("Count = %d, want 3", h.Count())
	}
	r := cyOverlayTestRenderer(t, h)
	r.Layout(fyne.NewSize(1920, 1080))
	gotZ := []int{}
	for _, e := range h.view.layers {
		gotZ = append(gotZ, e.layer.Z)
	}
	wantZ := []int{ZToast, ZCheckDetail, ZHelp}
	for i := range wantZ {
		if gotZ[i] != wantZ[i] {
			t.Errorf("layer[%d].Z = %d, want %d", i, gotZ[i], wantZ[i])
		}
	}
	if len(r.Objects()) != 3 {
		t.Fatalf("renderer objects = %d, want 3", len(r.Objects()))
	}
	h.view.Refresh()
	gotZ2 := []int{}
	for _, e := range h.view.layers {
		gotZ2 = append(gotZ2, e.layer.Z)
	}
	for i := range wantZ {
		if gotZ2[i] != wantZ[i] {
			t.Errorf("after Refresh layer[%d].Z = %d, want %d", i, gotZ2[i], wantZ[i])
		}
	}
}

func TestCyOverlayHost_TC_C30_02(t *testing.T) {
	test.NewTempApp(t)
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{ID: "block-modal", Z: ZModalConfirm, Mask: true, Content: cyOverlayTestBox(400, 300)})
	h.Show(OverlayLayer{ID: "block-modal", Z: ZCheckDetail, Mask: true, Content: cyOverlayTestBox(400, 300)})
	if h.Count() != 1 {
		t.Fatalf("Count = %d, want 1", h.Count())
	}
	if h.view.layers[0].layer.Z != ZCheckDetail {
		t.Errorf("replaced Z = %d, want %d", h.view.layers[0].layer.Z, ZCheckDetail)
	}
}

func TestCyOverlayHost_TC_C30_03(t *testing.T) {
	test.NewTempApp(t)
	dismissed := 0
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "m", Z: ZModalConfirm, Mask: true, MaskClosable: true,
		Content: cyOverlayTestBox(300, 200), OnDismiss: func() { dismissed++ },
	})
	r := cyOverlayTestRenderer(t, h)
	r.Layout(fyne.NewSize(1920, 1080))
	mask := cyOverlayTestFindMask(t, r.Objects()[0])
	if mask == nil {
		t.Fatal("mask not found")
	}
	mask.Tapped(&fyne.PointEvent{})
	if dismissed != 1 {
		t.Errorf("OnDismiss calls = %d, want 1", dismissed)
	}
	if !h.IsOpen("m") {
		t.Error("layer should not be auto-removed after dismiss")
	}
}

func TestCyOverlayHost_TC_C30_04(t *testing.T) {
	test.NewTempApp(t)
	dismissed := 0
	lower := &cyOverlayTestTap{}
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "m", Z: ZModalConfirm, Mask: true, MaskClosable: false,
		Content: cyOverlayTestBox(300, 200), OnDismiss: func() { dismissed++ },
	})
	root := container.NewStack(lower, h.viewObject())
	w := test.NewWindow(root)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 800))
	// 内容居中区域之外、屏幕左上角点击遮罩。
	test.TapCanvas(w.Canvas(), fyne.NewPos(10, 10))
	if dismissed != 0 {
		t.Errorf("OnDismiss calls = %d, want 0", dismissed)
	}
	if lower.taps != 0 {
		t.Errorf("lower taps = %d, want 0 (mask must swallow)", lower.taps)
	}
}

func TestCyOverlayHost_TC_C30_05(t *testing.T) {
	test.NewTempApp(t)
	dismissed := 0
	inner := newCyModalSurface(cyOverlayTestBox(240, 160), 300, [4]float32{20, 20, 20, 20})
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "m", Z: ZModalConfirm, Mask: true, MaskClosable: true,
		Content: inner, OnDismiss: func() { dismissed++ },
	})
	root := container.NewStack(h.viewObject())
	w := test.NewWindow(root)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 800))
	test.TapCanvas(w.Canvas(), fyne.NewPos(500, 400))
	if dismissed != 0 {
		t.Errorf("OnDismiss calls = %d, want 0 when tapping content surface", dismissed)
	}
	test.TapCanvas(w.Canvas(), fyne.NewPos(5, 5))
	if dismissed != 1 {
		t.Errorf("OnDismiss calls after mask tap = %d, want 1", dismissed)
	}
}

func TestCyOverlayHost_TC_C30_06(t *testing.T) {
	test.NewTempApp(t)
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{ID: "calendar:statDate", Z: ZCalendar, Content: cyOverlayTestBox(100, 100)})
	h.Show(OverlayLayer{ID: "calendar:qFrom", Z: ZCalendar, Content: cyOverlayTestBox(100, 100)})
	h.Show(OverlayLayer{ID: "help", Z: ZHelp, Content: cyOverlayTestBox(100, 100)})
	h.RemovePrefix("calendar:")
	if h.IsOpen("calendar:statDate") || h.IsOpen("calendar:qFrom") {
		t.Error("calendar layers should be removed by RemovePrefix")
	}
	if !h.IsOpen("help") || h.Count() != 1 {
		t.Errorf("remaining layers = %d, need help only", h.Count())
	}
}

func TestCyOverlayHost_TC_C30_07(t *testing.T) {
	test.NewTempApp(t)
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	// 宿主初始尺寸随挂载容器拉伸；Empty Clear 不 panic。
	h.Show(OverlayLayer{ID: "a", Z: ZModalConfirm, Content: cyOverlayTestBox(10, 10)})
	h.Clear()
	if h.Count() != 0 || h.IsOpen("a") {
		t.Error("Clear must remove all layers")
	}
	r := cyOverlayTestRenderer(t, h)
	if len(r.Objects()) != 0 {
		t.Errorf("renderer objects = %d, want 0", len(r.Objects()))
	}
}

func TestCyOverlayHost_TC_C30_08(t *testing.T) {
	test.NewTempApp(t)
	content := cyOverlayTestBox(2000, 1200)
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{ID: "big", Z: ZDialog, Mask: true, MaskClosable: false, Content: content})
	r := cyOverlayTestRenderer(t, h)
	size := fyne.NewSize(1920, 1080)
	r.Layout(size)
	maxW := float32(1920) * 0.94
	maxH := float32(1080) * 0.94
	if content.Size().Width > maxW+0.01 || content.Size().Height > maxH+0.01 {
		t.Errorf("content size = %v, want within %v x %v", content.Size(), maxW, maxH)
	}
	wantPos := fyne.NewPos((1920-content.Size().Width)/2, (1080-content.Size().Height)/2)
	if d := content.Position().X - wantPos.X; d > 0.01 || d < -0.01 {
		t.Errorf("content x = %v, want %v", content.Position().X, wantPos.X)
	}
	if d := content.Position().Y - wantPos.Y; d > 0.01 || d < -0.01 {
		t.Errorf("content y = %v, want %v", content.Position().Y, wantPos.Y)
	}
}

func TestCyOverlayHost_TC_C30_09(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	h := NewCyOverlayHost(CyOverlayHostOptions{MaxWidthRatio: 0.1, MaxHeightRatio: 9})
	if h.Count() != 0 {
		t.Errorf("empty host Count = %d, want 0", h.Count())
	}
	h.Refresh()
	if h.maxW != 0.5 || h.maxH != 1.0 {
		t.Errorf("ratio clamp = %v/%v, want 0.5/1.0", h.maxW, h.maxH)
	}
}
