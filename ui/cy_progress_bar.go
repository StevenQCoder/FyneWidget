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

// C11 CyProgressBar 进度条（规格 §5 C11 / 附录 A C11 / 确认结论 CONF-C11-01）。
//
// 水平进度条：圆角轨道 + 填充；Tone=primary 为水平渐变 #3b82f6→#1d4ed8，
// Tone=auto 按目标占比阈值变色（<60 done 绿 / <80 warn 琥珀 / ≥80 err 红），
// 也可指定 done/warn/err 固定色；不显示内嵌文字、不拦截触摸。

const (
	cyProgressToneAuto    = "auto"
	cyProgressTonePrimary = "primary"
	cyProgressToneDone    = "done"
	cyProgressToneWarn    = "warn"
	cyProgressToneErr     = "err"

	cyProgressDefaultMax    float32 = 100
	cyProgressDefaultHeight float32 = 8
	cyProgressMinHeight     float32 = 5
	cyProgressMaxHeight     float32 = 12
	cyProgressMinWidth      float32 = 20

	cyProgressAnimDuration         = 450 * time.Millisecond
	cyProgressWarnPercent  float32 = 60
	cyProgressErrPercent   float32 = 80
)

// cyProgressDefaultTrackColor 为规格 §5 C11 参数表 TrackColor 的默认值 #e8eef8。
var cyProgressDefaultTrackColor = color.NRGBA{R: 0xe8, G: 0xee, B: 0xf8, A: 0xff}

// CyProgressBarOptions 是 C11 CyProgressBar 的构造参数（使用说明 §5.1）。
//
// 关于 Animate：规格默认值 true，但 Go 布尔零值为 false；与仓库内 C05 Scrollable、
// C31 Animate 的约定一致，Animate 按字面值生效——调用方需显式传 Animate:true 启用
// 450ms 补间，零值 false 表示立即跳变（P1 增强，关闭不影响验收）。
type CyProgressBarOptions struct {
	Value      float32
	Max        float32
	Height     float32
	Tone       string
	TrackColor color.Color
	Animate    bool
}

// CyProgressBar 是水平进度条组件。
type CyProgressBar struct {
	widget.BaseWidget

	value      float32     // 目标值，已钳制到 [0, max]
	max        float32     // 满值；<=0 归一为 100
	height     float32     // 条高，钳制到 [5,12]
	tone       string      // auto / primary / done / warn / err
	trackColor color.Color // 非 nil
	animate    bool

	shown     float32         // 当前显示值（动画期间线性插值）
	rendered  bool            // 渲染器是否已创建（首次绘制前 SetValue 直接落到目标值）
	anim      *fyne.Animation // 最近一次补间动画（450ms），供测试与生命周期管理
	animating bool            // 是否有补间正在播放
}

// NewCyProgressBar 创建进度条；越界参数按规格钳制/回退并记 [C11] 调试日志，不 panic。
func NewCyProgressBar(o CyProgressBarOptions) *CyProgressBar {
	maxV := cyProgressNormalizeMax(o.Max)
	b := &CyProgressBar{
		max:        maxV,
		height:     cyProgressNormalizeHeight(o.Height),
		tone:       cyProgressNormalizeTone(o.Tone),
		trackColor: cyProgressNormalizeTrackColor(o.TrackColor),
		animate:    o.Animate,
	}
	b.value = cyProgressClampValue(o.Value, maxV)
	b.shown = b.value
	b.ExtendBaseWidget(b)
	return b
}

func cyProgressNormalizeMax(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return cyProgressDefaultMax
	}
	return v
}

func cyProgressNormalizeHeight(h float32) float32 {
	if math.IsNaN(float64(h)) {
		return cyProgressDefaultHeight
	}
	if h == 0 {
		return cyProgressDefaultHeight
	}
	if h < cyProgressMinHeight {
		log.Printf("[C11] CyProgressBar: Height %v below %.0f, clamped", h, cyProgressMinHeight)
		return cyProgressMinHeight
	}
	if h > cyProgressMaxHeight {
		log.Printf("[C11] CyProgressBar: Height %v above %.0f, clamped", h, cyProgressMaxHeight)
		return cyProgressMaxHeight
	}
	return h
}

func cyProgressNormalizeTone(tone string) string {
	switch tone {
	case "":
		return cyProgressToneAuto
	case cyProgressToneAuto, cyProgressTonePrimary, cyProgressToneDone, cyProgressToneWarn, cyProgressToneErr:
		return tone
	default:
		log.Printf("[C11] CyProgressBar: unknown tone %q, fallback to %q", tone, cyProgressToneAuto)
		return cyProgressToneAuto
	}
}

func cyProgressNormalizeTrackColor(c color.Color) color.Color {
	if c == nil {
		return cyProgressDefaultTrackColor
	}
	return color.NRGBAModel.Convert(c)
}

// cyProgressClampValue 将值钳制到 [0, max]；NaN 归一为 0。
func cyProgressClampValue(v, maxV float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= maxV {
		return maxV
	}
	return v
}

// SetValue 更新目标值：越界钳制到 [0, Max]；值未变化不重绘。
// Animate=true 且已绘制过时以 450ms 补间从当前显示值过渡到新目标值；
// Animate=false 或首次绘制前直接落到目标值。
func (b *CyProgressBar) SetValue(v float32) {
	target := cyProgressClampValue(v, b.max)
	if target == b.value {
		return
	}
	b.value = target
	if !b.animate || !b.rendered {
		b.stopAnimation()
		b.shown = target
		b.Refresh()
		return
	}
	b.startAnimation(target)
}

// startAnimation 从当前显示值线性补间到目标值；已运行的动画先停止。
func (b *CyProgressBar) startAnimation(target float32) {
	b.stopAnimation()
	from := b.shown
	if from == target {
		b.shown = target
		b.Refresh()
		return
	}
	var anim *fyne.Animation
	anim = fyne.NewAnimation(cyProgressAnimDuration, func(t float32) {
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		b.shown = from + (target-from)*t
		if t >= 1 {
			b.shown = target
			if b.anim == anim {
				b.animating = false
			}
		}
		b.Refresh()
	})
	b.anim = anim
	b.animating = true
	anim.Start()
}

func (b *CyProgressBar) stopAnimation() {
	if b.animating && b.anim != nil {
		b.anim.Stop()
	}
	b.animating = false
}

// cyProgressRatio 返回当前显示值占满值的比例（0–1）。
func (b *CyProgressBar) cyProgressRatio() float32 {
	r := b.shown / b.max
	if r < 0 || math.IsNaN(float64(r)) {
		return 0
	}
	if r > 1 {
		return 1
	}
	return r
}

// cyProgressAutoToken 按目标值占比（pct = Value/Max*100）映射 auto 阈值色：
// <60 → done（StatusDone 绿）；<80 → warn（StatusPriority 琥珀）；其余 → err（StatusBlocked 红）。
func (b *CyProgressBar) cyProgressAutoToken() Token {
	pct := b.value / b.max * 100
	switch {
	case pct < cyProgressWarnPercent:
		return StatusDone
	case pct < cyProgressErrPercent:
		return StatusPriority
	default:
		return StatusBlocked
	}
}

// cyProgressSolidToken 返回非 primary 色调的填充令牌。
func (b *CyProgressBar) cyProgressSolidToken() Token {
	switch b.tone {
	case cyProgressToneDone:
		return StatusDone
	case cyProgressToneWarn:
		return StatusPriority
	case cyProgressToneErr:
		return StatusBlocked
	case cyProgressToneAuto:
		return b.cyProgressAutoToken()
	default:
		return StatusRunning
	}
}

// CreateRenderer 创建进度条渲染器：轨道圆角矩形 + 圆角填充矩形 + primary 渐变对象。
func (b *CyProgressBar) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	b.rendered = true
	r := &cyProgressBarRenderer{
		bar:   b,
		track: canvas.NewRectangle(b.trackColor),
		fill:  canvas.NewRectangle(TokenColor(StatusRunning)),
		grad:  canvas.NewLinearGradient(TokenColor(ProgressFrom), TokenColor(ProgressTo), 90),
	}
	r.objects = []fyne.CanvasObject{r.track, r.fill, r.grad}
	r.Refresh()
	return r
}

type cyProgressBarRenderer struct {
	bar     *CyProgressBar
	track   *canvas.Rectangle
	fill    *canvas.Rectangle
	grad    *canvas.LinearGradient
	ratio   float32 // 最近一次布局的填充比例（0–1）
	fillW   float32 // 最近一次布局的填充宽度
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyProgressBarRenderer)(nil)

// Refresh 从当前主题令牌与目标值更新填充色/轨道色，不重建子对象。
func (r *cyProgressBarRenderer) Refresh() {
	b := r.bar
	radius := b.height / 2

	r.track.FillColor = b.trackColor
	r.track.CornerRadius = radius
	r.track.StrokeWidth = 0

	r.fill.CornerRadius = radius
	r.fill.StrokeWidth = 0

	if b.tone == cyProgressTonePrimary {
		r.grad.StartColor = TokenColor(ProgressFrom)
		r.grad.EndColor = TokenColor(ProgressTo)
		r.grad.Angle = 90 // Fyne：90 为水平方向（Start 在左、End 在右）
	} else {
		r.fill.FillColor = TokenColor(b.cyProgressSolidToken())
	}

	r.track.Refresh()
	r.fill.Refresh()
	r.grad.Refresh()
	r.Layout(b.Size())
	canvas.Refresh(b)
}

func (r *cyProgressBarRenderer) Layout(size fyne.Size) {
	b := r.bar
	w := fyne.Max(size.Width, 0)
	h := b.height

	r.track.Move(fyne.NewPos(0, 0))
	r.track.Resize(fyne.NewSize(w, h))

	ratio := b.cyProgressRatio()
	fillW := ratio * w
	if fillW < 0 {
		fillW = 0
	}
	r.ratio = ratio
	r.fillW = fillW

	if ratio <= 0 || fillW <= 0 {
		r.fill.Hide()
		r.grad.Hide()
		r.fill.Resize(fyne.NewSize(0, h))
		r.grad.Resize(fyne.NewSize(0, h))
		return
	}

	r.fill.Move(fyne.NewPos(0, 0))
	r.fill.Resize(fyne.NewSize(fillW, h))
	r.fill.CornerRadius = fyne.Min(h/2, fillW/2)

	r.grad.Move(fyne.NewPos(0, 0))
	r.grad.Resize(fyne.NewSize(fillW, h))

	if b.tone == cyProgressTonePrimary {
		r.fill.Hide()
		r.grad.Show()
		return
	}
	r.grad.Hide()
	r.fill.Show()
}

func (r *cyProgressBarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyProgressMinWidth, r.bar.height)
}

func (r *cyProgressBarRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyProgressBarRenderer) Destroy() {
	r.bar.stopAnimation()
}
