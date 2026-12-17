package ui

import (
	"image/color"
	"log"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C27 CySwitch 开关（规格 §5 C27 / 附录 A C27）。
//
// 自绘轨道 + 圆形滑块；整行（轨道 + 说明文）Tappable，支持 180ms 滑块位移动画。
// Animate 在规格中默认 true，但 Go 布尔零值为 false；与仓库内 C05/C31 的约定一致，
// 调用方需显式传入 Animate:true 启用动画，false 始终按字面值即时跳变。

const (
	cySwitchDefaultKey                 = "autoSync"
	cySwitchDefaultTrackWidth  float32 = 46
	cySwitchDefaultTrackHeight float32 = 26
	cySwitchMinTrackWidth      float32 = 40
	cySwitchMaxTrackWidth      float32 = 60
	cySwitchMinTrackHeight     float32 = 22
	cySwitchMaxTrackHeight     float32 = 32
	cySwitchMinHeight          float32 = 46
	cySwitchLabelGap           float32 = 10
	cySwitchLabelSize          float32 = 13
	cySwitchThumbInset         float32 = 3
	cySwitchThumbShrink        float32 = 6
	cySwitchAnimationDuration          = 180 * time.Millisecond
)

// 规格 §5 C27 明确给出的关态轨道色 #cbd5e1 与白色滑块。
var (
	cySwitchTrackOffColor = color.NRGBA{R: 0xcb, G: 0xd5, B: 0xe1, A: 0xff}
	cySwitchThumbColor    = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// CySwitchOptions 是 C27 CySwitch 的构造参数（附录 A C27）。
type CySwitchOptions struct {
	Key         string
	Checked     bool
	Label       string
	TrackWidth  float32
	TrackHeight float32
	Animate     bool
	Disabled    bool
	OnChanged   func(checked bool)
}

// CySwitch 是自绘开关组件，实现 CyField（不实现 CyValueField）。
type CySwitch struct {
	widget.BaseWidget

	key         string
	checked     bool
	label       string
	trackWidth  float32
	trackHeight float32
	animate     bool
	disabled    bool
	onChanged   func(checked bool)

	thumbX float32
	anim   *fyne.Animation
	rend   *cySwitchRenderer
}

var (
	_ CyField       = (*CySwitch)(nil)
	_ fyne.Tappable = (*CySwitch)(nil)
)

func cySwitchNormalizeKey(key string) string {
	if key == "" {
		return cySwitchDefaultKey
	}
	return key
}

func cySwitchNormalizeWidth(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return cySwitchDefaultTrackWidth
	}
	if v < cySwitchMinTrackWidth {
		log.Printf("[C27] TrackWidth %v below minimum %v, clamped", v, cySwitchMinTrackWidth)
		return cySwitchMinTrackWidth
	}
	if v > cySwitchMaxTrackWidth {
		log.Printf("[C27] TrackWidth %v above maximum %v, clamped", v, cySwitchMaxTrackWidth)
		return cySwitchMaxTrackWidth
	}
	return v
}

func cySwitchNormalizeHeight(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return cySwitchDefaultTrackHeight
	}
	if v < cySwitchMinTrackHeight {
		log.Printf("[C27] TrackHeight %v below minimum %v, clamped", v, cySwitchMinTrackHeight)
		return cySwitchMinTrackHeight
	}
	if v > cySwitchMaxTrackHeight {
		log.Printf("[C27] TrackHeight %v above maximum %v, clamped", v, cySwitchMaxTrackHeight)
		return cySwitchMaxTrackHeight
	}
	return v
}

// NewCySwitch 构造开关。
func NewCySwitch(o CySwitchOptions) *CySwitch {
	tw := cySwitchNormalizeWidth(o.TrackWidth)
	th := cySwitchNormalizeHeight(o.TrackHeight)
	if th > tw {
		log.Printf("[C27] TrackHeight %v > TrackWidth %v, clamp TrackHeight to TrackWidth", th, tw)
		th = tw
	}
	s := &CySwitch{
		key:         cySwitchNormalizeKey(o.Key),
		checked:     o.Checked,
		label:       o.Label,
		trackWidth:  tw,
		trackHeight: th,
		animate:     o.Animate,
		disabled:    o.Disabled,
		onChanged:   o.OnChanged,
	}
	s.thumbX = s.targetThumbX(s.checked)
	s.ExtendBaseWidget(s)
	return s
}

func (s *CySwitch) thumbDiameter() float32 {
	d := s.trackHeight - cySwitchThumbShrink
	if d < 1 {
		d = 1
	}
	return d
}

// targetThumbX 返回滑块相对轨道左缘的 X：关 3px；开距右 3px（即 3 + TrackWidth − TrackHeight）。
func (s *CySwitch) targetThumbX(checked bool) float32 {
	if checked {
		x := cySwitchThumbInset + (s.trackWidth - s.trackHeight)
		if x < cySwitchThumbInset {
			x = cySwitchThumbInset
		}
		return x
	}
	return cySwitchThumbInset
}

// Tapped 整行点击切换：翻转状态、即时/动画更新视觉，并同步回调一次。
func (s *CySwitch) Tapped(*fyne.PointEvent) {
	if s.disabled {
		return
	}
	target := !s.checked
	from := s.thumbX
	to := s.targetThumbX(target)
	s.checked = target

	if s.animate && from != to {
		if s.anim != nil {
			s.anim.Stop()
		}
		var anim *fyne.Animation
		anim = fyne.NewAnimation(cySwitchAnimationDuration, func(p float32) {
			// 已被新动画/SetChecked 取代的旧动画帧直接丢弃，避免叠加。
			if s.anim != anim {
				return
			}
			if p < 0 {
				p = 0
			} else if p > 1 {
				p = 1
			}
			s.thumbX = from + (to-from)*p
			if s.rend != nil {
				s.rend.positionThumb()
			} else {
				s.Refresh()
			}
		})
		s.anim = anim
		s.Refresh()
		anim.Start()
	} else {
		if s.anim != nil {
			s.anim.Stop()
			s.anim = nil
		}
		s.thumbX = to
		s.Refresh()
	}
	if s.onChanged != nil {
		s.onChanged(s.checked)
	}
}

// SetChecked 静默设置开关值（无动画、不触发 OnChanged）；值相同且无动画时不重绘。
func (s *CySwitch) SetChecked(checked bool) {
	if s.checked == checked && s.anim == nil {
		return
	}
	if s.anim != nil {
		s.anim.Stop()
		s.anim = nil
	}
	s.checked = checked
	s.thumbX = s.targetThumbX(checked)
	s.Refresh()
}

// FieldKey 返回表单字段键（默认 autoSync）。
func (s *CySwitch) FieldKey() string { return s.key }

// CanvasObject 返回自身作为表单字段控件对象。
func (s *CySwitch) CanvasObject() fyne.CanvasObject { return s }

// Validate 恒返回 nil（布尔值不存在非法态）。
func (s *CySwitch) Validate() error { return nil }

// SetError 无操作（布尔字段无错误态）。
func (s *CySwitch) SetError(string) {}

// ClearError 无操作。
func (s *CySwitch) ClearError() {}

// CreateRenderer 创建开关渲染器（轨道 + 滑块 + 说明文）。
func (s *CySwitch) CreateRenderer() fyne.WidgetRenderer {
	s.ExtendBaseWidget(s)
	r := &cySwitchRenderer{
		sw:    s,
		track: canvas.NewRectangle(cySwitchTrackOffColor),
		thumb: canvas.NewCircle(cySwitchThumbColor),
		label: canvas.NewText(s.label, TokenColor(Text2)),
	}
	r.objects = []fyne.CanvasObject{r.track, r.thumb, r.label}
	s.rend = r
	r.Refresh()
	return r
}

type cySwitchRenderer struct {
	sw    *CySwitch
	track *canvas.Rectangle
	thumb *canvas.Circle
	label *canvas.Text

	objects []fyne.CanvasObject
	trackY  float32
}

var _ fyne.WidgetRenderer = (*cySwitchRenderer)(nil)

func (r *cySwitchRenderer) thumbPosY() float32 {
	h := r.sw.Size().Height
	y := (h - r.sw.trackHeight) / 2
	if y < 0 {
		y = 0
	}
	return y
}

func (r *cySwitchRenderer) positionThumb() {
	s := r.sw
	y := r.thumbPosY()
	d := s.thumbDiameter()
	r.trackY = y
	r.thumb.Move(fyne.NewPos(s.thumbX, y+cySwitchThumbInset))
	r.thumb.Resize(fyne.NewSize(d, d))
	canvas.Refresh(r.thumb)
}

func (r *cySwitchRenderer) Refresh() {
	s := r.sw
	if s.checked {
		r.track.FillColor = TokenColor(Primary)
	} else {
		r.track.FillColor = cySwitchTrackOffColor
	}
	r.track.StrokeWidth = 0
	r.track.CornerRadius = s.trackHeight / 2
	r.track.Refresh()

	r.thumb.FillColor = cySwitchThumbColor
	r.thumb.Refresh()

	r.label.Text = s.label
	r.label.TextSize = cySwitchLabelSize
	r.label.Color = TokenColor(Text2)
	r.label.TextStyle = fyne.TextStyle{}
	cySwitchSetVisible(r.label, s.label != "")
	r.Layout(s.Size())
}

func cySwitchSetVisible(o fyne.CanvasObject, visible bool) {
	if o == nil {
		return
	}
	if visible {
		o.Show()
	} else {
		o.Hide()
	}
}

func (r *cySwitchRenderer) Layout(size fyne.Size) {
	s := r.sw
	trackY := (size.Height - s.trackHeight) / 2
	if trackY < 0 {
		trackY = 0
	}
	r.trackY = trackY
	r.track.Move(fyne.NewPos(0, trackY))
	r.track.Resize(fyne.NewSize(s.trackWidth, s.trackHeight))

	d := s.thumbDiameter()
	r.thumb.Move(fyne.NewPos(s.thumbX, trackY+cySwitchThumbInset))
	r.thumb.Resize(fyne.NewSize(d, d))

	if s.label != "" {
		m := fyne.MeasureText(s.label, cySwitchLabelSize, fyne.TextStyle{})
		lx := s.trackWidth + cySwitchLabelGap
		ly := (size.Height - m.Height) / 2
		if ly < 0 {
			ly = 0
		}
		r.label.Move(fyne.NewPos(lx, ly))
		r.label.Resize(m)
	}
}

func (r *cySwitchRenderer) MinSize() fyne.Size {
	s := r.sw
	w := s.trackWidth
	if s.label != "" {
		m := fyne.MeasureText(s.label, cySwitchLabelSize, fyne.TextStyle{})
		w += cySwitchLabelGap + m.Width
	}
	return fyne.NewSize(w, cySwitchMinHeight)
}

func (r *cySwitchRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cySwitchRenderer) Destroy() {}
