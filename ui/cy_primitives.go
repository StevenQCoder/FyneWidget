package ui

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// CyInsets 四向内边距（C03 Padding、C31 BodyPadding 等）。
type CyInsets struct{ Top, Right, Bottom, Left float32 }

// CyField 表单字段契约（C25/C26/C27 实现）；C29 CyForm 只依赖此接口。
type CyField interface {
	FieldKey() string
	CanvasObject() fyne.CanvasObject
	Validate() error
	SetError(msg string)
	ClearError()
}

// CyValueField 建议扩展（非必需）：供 Controller 统一读写字符串值；C27 不实现。
type CyValueField interface {
	CyField
	Value() string
	SetValue(v string)
}

// KVRow 键值行（C13、C32 共用）；Tone/Icon/Trailing 仅 C13 使用。
type KVRow struct {
	Label, Value string
	Mono         bool
	Tone         string
	Icon         string
	Trailing     fyne.CanvasObject
}

// cyPaddedLayout 按四边固定像素为单个子对象布局并计算最小尺寸。
type cyPaddedLayout struct {
	left, top, right, bottom float32
}

func newCyPaddedLayout(insets CyInsets) cyPaddedLayout {
	return cyPaddedLayout{left: insets.Left, top: insets.Top, right: insets.Right, bottom: insets.Bottom}
}

func (l cyPaddedLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	w := size.Width - l.left - l.right
	h := size.Height - l.top - l.bottom
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	for _, o := range objects {
		if o == nil {
			continue
		}
		o.Move(fyne.NewPos(l.left, l.top))
		o.Resize(fyne.NewSize(w, h))
	}
}

func (l cyPaddedLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	for _, o := range objects {
		if o == nil {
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
	return fyne.NewSize(min.Width+l.left+l.right, min.Height+l.top+l.bottom)
}

// cyModalSurface 是弹层共享底板：圆角白底 + 1px 边，内边距按上/右/下/左，
// 实现 fyne.Tappable 吞掉内容区空白点击，避免穿透到下层遮罩（规格 §7.2 R2）。
// C32、C33 等弹层复用它作为最小宽度与内边距骨架。
type cyModalSurface struct {
	widget.BaseWidget

	width   float32
	padding [4]float32
	radius  float32
	fill    color.Color
	border  color.Color
	content fyne.CanvasObject

	rend *cyModalSurfaceRenderer
}

var _ fyne.Tappable = (*cyModalSurface)(nil)

// newCyModalSurface 创建默认白底、1px border 描边、圆角 16 的弹层底板。
func newCyModalSurface(content fyne.CanvasObject, width float32, padding [4]float32) *cyModalSurface {
	s := &cyModalSurface{
		width:   width,
		padding: padding,
		radius:  16,
		fill:    TokenColor(Surface),
		border:  TokenColor(Border),
		content: content,
	}
	s.ExtendBaseWidget(s)
	return s
}

// Tapped 为空实现：仅吞掉弹层内部空白点击，不触发任何业务行为。
func (s *cyModalSurface) Tapped(*fyne.PointEvent) {}

// SetContent 替换弹层内容（结构变化，重建子对象列表）。
func (s *cyModalSurface) SetContent(content fyne.CanvasObject) {
	s.content = content
	if s.rend != nil {
		s.rend.content = content
		s.rend.rebuildObjects()
	}
	s.Refresh()
}

func (s *cyModalSurface) CreateRenderer() fyne.WidgetRenderer {
	s.ExtendBaseWidget(s)
	r := &cyModalSurfaceRenderer{
		surface: s,
		bg:      canvas.NewRectangle(TokenColor(Surface)),
	}
	r.rebuildObjects()
	s.rend = r
	r.Refresh()
	return r
}

type cyModalSurfaceRenderer struct {
	surface *cyModalSurface
	bg      *canvas.Rectangle
	content fyne.CanvasObject
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyModalSurfaceRenderer)(nil)

func (r *cyModalSurfaceRenderer) rebuildObjects() {
	r.content = r.surface.content
	objs := []fyne.CanvasObject{r.bg}
	if r.content != nil {
		objs = append(objs, r.content)
	}
	r.objects = objs
}

func (r *cyModalSurfaceRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	if r.content == nil {
		return
	}
	p := r.surface.padding
	w := size.Width - p[1] - p[3]
	h := size.Height - p[0] - p[2]
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	r.content.Move(fyne.NewPos(p[3], p[0]))
	r.content.Resize(fyne.NewSize(w, h))
}

func (r *cyModalSurfaceRenderer) MinSize() fyne.Size {
	p := r.surface.padding
	var cw, ch float32
	if r.content != nil {
		m := r.content.MinSize()
		cw, ch = m.Width, m.Height
	}
	w := r.surface.width
	if w <= 0 {
		w = cw + p[1] + p[3]
	}
	h := ch + p[0] + p[2]
	return fyne.NewSize(w, h)
}

func (r *cyModalSurfaceRenderer) Refresh() {
	r.bg.FillColor = r.surface.fill
	if r.bg.FillColor == nil {
		r.bg.FillColor = TokenColor(Surface)
	}
	r.bg.StrokeColor = r.surface.border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = r.surface.radius
	r.bg.Refresh()
}

func (r *cyModalSurfaceRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyModalSurfaceRenderer) Destroy() {}

func cyClampFloat32(v, minV, maxV float32) float32 {
	if math.IsNaN(float64(v)) {
		return minV
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
