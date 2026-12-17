package ui

import (
	"image/color"
	"log"
	"math"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// C30 CyOverlayHost 弹层宿主（规格 §5 C30 / 附录 A C30）。

const (
	ZToast        = 150
	ZModalConfirm = 200
	ZDialog       = 210
	ZCheckDetail  = 230
	ZLinkAlert    = 240
	ZCalendar     = 260
	ZHelp         = 300
)

// DefaultMaskColor 是规格 §1.3/§5 的默认遮罩色 rgba(9,15,28,.58)。
var DefaultMaskColor = color.NRGBA{R: 9, G: 15, B: 28, A: 148}

// CyOverlayHostOptions 是 C30 构造参数。
type CyOverlayHostOptions struct {
	MaxWidthRatio  float32 // 零值回退 0.94；合法范围 0.5–1.0
	MaxHeightRatio float32 // 零值回退 0.94；合法范围 0.5–1.0
}

// OverlayLayer 描述一个叠放层。
type OverlayLayer struct {
	ID           string
	Z            int
	Mask         bool
	MaskColor    color.Color
	MaskClosable bool
	Content      fyne.CanvasObject
	OnDismiss    func()
}

type cyOverlayHostEntry struct {
	layer OverlayLayer
	seq   uint64
}

// CyOverlayHost 管理所有页面内弹层与 Toast 的层叠显示。
// 按附录 A 冻结签名提供 Show(OverlayLayer)；实际画布由内部 view 承载，
// 由 C03 外壳通过 view 挂载（Go 不允许同类型同时重载 Show() 与 Show(OverlayLayer)）。
type CyOverlayHost struct {
	maxW float32
	maxH float32
	view *cyOverlayHostView
}

// NewCyOverlayHost 创建弹层宿主。
func NewCyOverlayHost(o CyOverlayHostOptions) *CyOverlayHost {
	h := &CyOverlayHost{
		maxW: cyOverlayClampRatio(o.MaxWidthRatio, "MaxWidthRatio"),
		maxH: cyOverlayClampRatio(o.MaxHeightRatio, "MaxHeightRatio"),
	}
	v := &cyOverlayHostView{host: h}
	v.ExtendBaseWidget(v)
	h.view = v
	return h
}

func cyOverlayClampRatio(v float32, name string) float32 {
	if v == 0 {
		return 0.94
	}
	if math.IsNaN(float64(v)) {
		log.Printf("[C30] %s NaN, fallback to 0.94", name)
		return 0.94
	}
	if v < 0.5 {
		log.Printf("[C30] %s=%v < 0.5, clamp to 0.5", name, v)
		return 0.5
	}
	if v > 1.0 {
		log.Printf("[C30] %s=%v > 1.0, clamp to 1.0", name, v)
		return 1.0
	}
	return v
}

// Show 新增或覆盖同 ID 层，按 Z 升序渲染（同 Z 后加入者在上）。
func (h *CyOverlayHost) Show(l OverlayLayer) {
	if h.view == nil {
		return
	}
	h.view.show(l)
}

// Remove 移除指定 ID 层。
func (h *CyOverlayHost) Remove(id string) {
	if h.view != nil {
		h.view.remove(id)
	}
}

// RemovePrefix 移除所有以 prefix 开头的层。
func (h *CyOverlayHost) RemovePrefix(prefix string) {
	if h.view != nil {
		h.view.removePrefix(prefix)
	}
}

// IsOpen 判定指定 ID 层是否存在。
func (h *CyOverlayHost) IsOpen(id string) bool {
	return h.view != nil && h.view.isOpen(id)
}

// Clear 移除全部层。
func (h *CyOverlayHost) Clear() {
	if h.view != nil {
		h.view.clear()
	}
}

// Count 返回当前层数。
func (h *CyOverlayHost) Count() int {
	if h.view == nil {
		return 0
	}
	return h.view.count()
}

// 画布几何代理方法，供同包/测试读取宿主挂载视图的尺寸。
func (h *CyOverlayHost) Size() fyne.Size         { return h.view.Size() }
func (h *CyOverlayHost) MinSize() fyne.Size      { return h.view.MinSize() }
func (h *CyOverlayHost) Move(p fyne.Position)    { h.view.Move(p) }
func (h *CyOverlayHost) Resize(s fyne.Size)      { h.view.Resize(s) }
func (h *CyOverlayHost) Position() fyne.Position { return h.view.Position() }
func (h *CyOverlayHost) Visible() bool           { return h.view.Visible() }
func (h *CyOverlayHost) Hide()                   { h.view.Hide() }
func (h *CyOverlayHost) Refresh()                { h.view.Refresh() }

// viewObject 返回可挂载到 Fyne 容器中的画布对象。
func (h *CyOverlayHost) viewObject() fyne.CanvasObject { return h.view }

// cyOverlayHostView 是宿主的实际 Widget 渲染载体。
type cyOverlayHostView struct {
	widget.BaseWidget
	host   *CyOverlayHost
	layers []cyOverlayHostEntry
	seq    uint64
	views  []fyne.CanvasObject
	rend   *cyOverlayHostRenderer
}

func (v *cyOverlayHostView) show(l OverlayLayer) {
	for i := 0; i < len(v.layers); i++ {
		if v.layers[i].layer.ID == l.ID {
			v.layers = append(v.layers[:i], v.layers[i+1:]...)
			break
		}
	}
	v.seq++
	v.layers = append(v.layers, cyOverlayHostEntry{layer: l, seq: v.seq})
	v.sortLayers()
	v.rebuildViews()
}

func (v *cyOverlayHostView) sortLayers() {
	sort.SliceStable(v.layers, func(i, j int) bool {
		if v.layers[i].layer.Z != v.layers[j].layer.Z {
			return v.layers[i].layer.Z < v.layers[j].layer.Z
		}
		return v.layers[i].seq < v.layers[j].seq
	})
}

func (v *cyOverlayHostView) remove(id string) {
	removed := false
	out := v.layers[:0]
	for _, e := range v.layers {
		if e.layer.ID == id {
			removed = true
			continue
		}
		out = append(out, e)
	}
	v.layers = out
	if removed {
		v.rebuildViews()
	}
}

func (v *cyOverlayHostView) removePrefix(prefix string) {
	removed := false
	out := v.layers[:0]
	for _, e := range v.layers {
		if strings.HasPrefix(e.layer.ID, prefix) {
			removed = true
			continue
		}
		out = append(out, e)
	}
	v.layers = out
	if removed {
		v.rebuildViews()
	}
}

func (v *cyOverlayHostView) isOpen(id string) bool {
	for _, e := range v.layers {
		if e.layer.ID == id {
			return true
		}
	}
	return false
}

func (v *cyOverlayHostView) clear() {
	if len(v.layers) == 0 {
		return
	}
	v.layers = nil
	v.rebuildViews()
}

func (v *cyOverlayHostView) count() int { return len(v.layers) }

func (v *cyOverlayHostView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &cyOverlayHostRenderer{view: v}
	v.rend = r
	r.views = v.views
	r.Refresh()
	return r
}

func (v *cyOverlayHostView) rebuildViews() {
	v.sortLayers()
	views := make([]fyne.CanvasObject, 0, len(v.layers))
	for _, e := range v.layers {
		l := e.layer
		var objs []fyne.CanvasObject
		if l.Mask {
			mc := l.MaskColor
			if mc == nil {
				mc = DefaultMaskColor
			}
			m := newCyMask(mc, l.MaskClosable, l.OnDismiss)
			objs = append(objs, m)
		}
		if l.Content != nil {
			objs = append(objs, l.Content)
		}
		box := container.New(&cyOverlayLayerLayout{maxW: v.host.maxW, maxH: v.host.maxH}, objs...)
		views = append(views, box)
	}
	v.views = views
	if v.rend != nil {
		v.rend.views = views
		v.rend.Refresh()
	}
}

func (v *cyOverlayHostView) Refresh() {
	v.BaseWidget.Refresh()
	if v.rend != nil {
		v.rend.Refresh()
	}
}

type cyOverlayHostRenderer struct {
	view  *cyOverlayHostView
	views []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyOverlayHostRenderer)(nil)

func (r *cyOverlayHostRenderer) Layout(size fyne.Size) {
	for _, v := range r.views {
		v.Move(fyne.NewPos(0, 0))
		v.Resize(size)
	}
}

func (r *cyOverlayHostRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }

func (r *cyOverlayHostRenderer) Refresh() {
	for _, v := range r.views {
		v.Refresh()
	}
}

func (r *cyOverlayHostRenderer) Objects() []fyne.CanvasObject { return r.views }

func (r *cyOverlayHostRenderer) Destroy() {}

// cyOverlayLayerLayout 将层内对象铺满宿主，并把内容按 MinSize 居中且钳制到最大占屏比。
type cyOverlayLayerLayout struct {
	maxW, maxH float32
}

func (l *cyOverlayLayerLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		if o == nil {
			continue
		}
		if _, isMask := o.(*cyMask); isMask {
			o.Move(fyne.NewPos(0, 0))
			o.Resize(size)
			continue
		}
		m := o.MinSize()
		w := m.Width
		h := m.Height
		if maxW := size.Width * l.maxW; w > maxW {
			w = maxW
		}
		if maxH := size.Height * l.maxH; h > maxH {
			h = maxH
		}
		if w < 0 {
			w = 0
		}
		if h < 0 {
			h = 0
		}
		o.Move(fyne.NewPos((size.Width-w)/2, (size.Height-h)/2))
		o.Resize(fyne.NewSize(w, h))
	}
}

func (l *cyOverlayLayerLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	for _, o := range objects {
		if o == nil {
			continue
		}
		if _, isMask := o.(*cyMask); isMask {
			continue
		}
		m := o.MinSize()
		if m.Width > min.Width {
			min.Width = m.Width
		}
		if m.Height > min.Height {
			min.Height = m.Height
		}
	}
	return min
}

// cyMask 是全屏遮罩：绘制纯色矩形，吞掉点击并按 MaskClosable 决定是否回调 OnDismiss。
type cyMask struct {
	widget.BaseWidget
	fillColor    color.Color
	maskClosable bool
	onDismiss    func()
}

var _ fyne.Tappable = (*cyMask)(nil)

func newCyMask(fill color.Color, closable bool, onDismiss func()) *cyMask {
	m := &cyMask{fillColor: fill, maskClosable: closable, onDismiss: onDismiss}
	m.ExtendBaseWidget(m)
	return m
}

func (m *cyMask) Tapped(*fyne.PointEvent) {
	if !m.maskClosable {
		return
	}
	if m.onDismiss != nil {
		m.onDismiss()
	}
}

func (m *cyMask) CreateRenderer() fyne.WidgetRenderer {
	m.ExtendBaseWidget(m)
	rect := canvas.NewRectangle(m.fillColor)
	if m.fillColor == nil {
		rect.FillColor = DefaultMaskColor
	}
	r := &cyMaskRenderer{mask: m, rect: rect}
	r.Refresh()
	return r
}

type cyMaskRenderer struct {
	mask *cyMask
	rect *canvas.Rectangle
}

var _ fyne.WidgetRenderer = (*cyMaskRenderer)(nil)

func (r *cyMaskRenderer) Layout(size fyne.Size) {
	r.rect.Move(fyne.NewPos(0, 0))
	r.rect.Resize(size)
}

func (r *cyMaskRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }

func (r *cyMaskRenderer) Refresh() {
	c := r.mask.fillColor
	if c == nil {
		c = DefaultMaskColor
	}
	r.rect.FillColor = c
	r.rect.Refresh()
}

func (r *cyMaskRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.rect}
}

func (r *cyMaskRenderer) Destroy() {}
