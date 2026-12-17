package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C08 CyAutoStatusPill 自动运行状态胶囊（规格 §5 C08 / 附录 A C08）。

const (
	cyAutoPillDefaultPausedSub = "手动模式 · 点击「开始」进入无人值守"
	cyAutoPillMainPaused       = "手动模式 · 已暂停"
	cyAutoPillMainRunning      = "无人值守 · 自动运行中"
	cyAutoPillSubReady         = "已连接 · 自动推进就绪"
	cyAutoPillSubLastPrefix    = "最近自动推进 "

	cyAutoPillMinHeight float32 = 44
	cyAutoPillPadH      float32 = 12
	cyAutoPillPadV      float32 = 8
	cyAutoPillRadius    float32 = 9
	cyAutoPillDotSize   float32 = 9
	cyAutoPillRingSize  float32 = 16
	cyAutoPillGap       float32 = 9
	cyAutoPillMainFont  float32 = 13
	cyAutoPillSubFont   float32 = 11.5

	cyAutoPillPressDuration = 110 * time.Millisecond
)

var (
	// 绿色运行态：rgba(34,197,94,.12) 叠加 bar #111a2b 的等效不透明混合色 #152c33；
	// 边框 rgba(34,197,94,.32)；主文与圆点取 DEMO `.kb-auto`（对比度 ≥4.5:1）。
	cyAutoPillRunBg        = color.NRGBA{R: 0x15, G: 0x2c, B: 0x33, A: 0xff}
	cyAutoPillRunBgPressed = color.NRGBA{R: 0x10, G: 0x23, B: 0x29, A: 0xff}
	cyAutoPillRunBorder    = color.NRGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0x52}
	cyAutoPillRunMain      = color.NRGBA{R: 0x8c, G: 0xe9, B: 0xad, A: 0xff}
	cyAutoPillRunDot       = color.NRGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0xff}
	cyAutoPillRunRing      = color.NRGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0x29}

	// 琥珀暂停态：rgba(245,158,11,.13) 叠加 bar #111a2b 的等效不透明混合色 #2f2b27；
	// 边框 rgba(245,158,11,.38)。
	cyAutoPillPausedBg        = color.NRGBA{R: 0x2f, G: 0x2b, B: 0x27, A: 0xff}
	cyAutoPillPausedBgPressed = color.NRGBA{R: 0x27, G: 0x23, B: 0x1f, A: 0xff}
	cyAutoPillPausedBorder    = color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0x61}
	cyAutoPillPausedMain      = color.NRGBA{R: 0xf8, G: 0xc3, B: 0x6a, A: 0xff}
	cyAutoPillPausedDot       = color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0xff}
	cyAutoPillPausedRing      = color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0x29}

	cyAutoPillSubColor = color.NRGBA{R: 0x9f, G: 0xb2, B: 0xcd, A: 0xff}
)

// CyAutoStatusPillOptions 是 C08 构造参数（字段与 §5 参数表一致）。
type CyAutoStatusPillOptions struct {
	Running       bool
	LastAutoAt    string
	PausedSubText string
	OnTapped      func()
}

// CyAutoStatusPill 是顶栏左侧常驻的运行模式指示胶囊，同时是自检/配置入口。
type CyAutoStatusPill struct {
	widget.BaseWidget

	running       bool
	lastAutoAt    string
	pausedSubText string
	onTapped      func()

	// stateRevision 仅在 SetState 实际改变值时递增，供同包测试验证值未变化不重绘。
	stateRevision uint64

	rend *cyAutoStatusPillRenderer
}

var _ fyne.Tappable = (*CyAutoStatusPill)(nil)

// NewCyAutoStatusPill 创建自动运行状态胶囊。
func NewCyAutoStatusPill(o CyAutoStatusPillOptions) *CyAutoStatusPill {
	sub := o.PausedSubText
	if sub == "" {
		sub = cyTr("autopill.defaultPausedSub")
	}
	p := &CyAutoStatusPill{
		running:       o.Running,
		lastAutoAt:    o.LastAutoAt,
		pausedSubText: sub,
		onTapped:      o.OnTapped,
	}
	p.ExtendBaseWidget(p)
	return p
}

// SetState 更新运行态与最近自动推进时间；值未变化时不重绘。
func (p *CyAutoStatusPill) SetState(running bool, lastAutoAt string) {
	if p.running == running && p.lastAutoAt == lastAutoAt {
		return
	}
	p.running = running
	p.lastAutoAt = lastAutoAt
	p.stateRevision++
	p.Refresh()
}

// Tapped 点击胶囊同步触发 OnTapped 一次；胶囊本身不打开/关闭任何弹层。
func (p *CyAutoStatusPill) Tapped(*fyne.PointEvent) {
	if p.rend != nil {
		p.rend.setPressed(true)
	}
	if p.onTapped != nil {
		p.onTapped()
	}
	if p.rend != nil {
		p.rend.releasePressed()
	}
}

func cyAutoPillMainText(running bool) string {
	if running {
		return cyTr("autopill.mainRunning")
	}
	return cyTr("autopill.mainPaused")
}

func cyAutoPillSubText(running bool, lastAutoAt, pausedSub string) string {
	if !running {
		if pausedSub == "" {
			return cyTr("autopill.defaultPausedSub")
		}
		return pausedSub
	}
	if lastAutoAt != "" {
		return cyTr("autopill.subLastPrefix") + lastAutoAt
	}
	return cyTr("autopill.subReady")
}

// CreateRenderer 创建胶囊渲染器。
func (p *CyAutoStatusPill) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := &cyAutoStatusPillRenderer{
		pill:     p,
		bg:       canvas.NewRectangle(cyAutoPillPausedBg),
		ring:     canvas.NewCircle(cyAutoPillPausedRing),
		dot:      canvas.NewCircle(cyAutoPillPausedDot),
		mainText: canvas.NewText("", cyAutoPillPausedMain),
		subText:  canvas.NewText("", cyAutoPillSubColor),
	}
	r.bg.CornerRadius = cyAutoPillRadius
	r.bg.StrokeWidth = 1
	r.mainText.TextSize = cyAutoPillMainFont
	r.mainText.TextStyle = fyne.TextStyle{Bold: true}
	r.subText.TextSize = cyAutoPillSubFont
	r.objects = []fyne.CanvasObject{r.bg, r.ring, r.dot, r.mainText, r.subText}
	p.rend = r
	r.applyState()
	return r
}

type cyAutoStatusPillRenderer struct {
	pill     *CyAutoStatusPill
	lastSize fyne.Size
	pressed  bool

	// refreshCount 记录渲染器 Refresh 次数，供同包测试验证未变化时不重绘。
	refreshCount int

	bg       *canvas.Rectangle
	ring     *canvas.Circle
	dot      *canvas.Circle
	mainText *canvas.Text
	subText  *canvas.Text

	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyAutoStatusPillRenderer)(nil)

func (r *cyAutoStatusPillRenderer) applyState() {
	p := r.pill
	main := cyAutoPillMainText(p.running)
	sub := cyAutoPillSubText(p.running, p.lastAutoAt, p.pausedSubText)
	r.mainText.Text = main
	r.subText.Text = sub

	if p.running {
		bg := cyAutoPillRunBg
		if r.pressed {
			bg = cyAutoPillRunBgPressed
		}
		r.bg.FillColor = bg
		r.bg.StrokeColor = cyAutoPillRunBorder
		r.mainText.Color = cyAutoPillRunMain
		r.dot.FillColor = cyAutoPillRunDot
		r.ring.FillColor = cyAutoPillRunRing
	} else {
		bg := cyAutoPillPausedBg
		if r.pressed {
			bg = cyAutoPillPausedBgPressed
		}
		r.bg.FillColor = bg
		r.bg.StrokeColor = cyAutoPillPausedBorder
		r.mainText.Color = cyAutoPillPausedMain
		r.dot.FillColor = cyAutoPillPausedDot
		r.ring.FillColor = cyAutoPillPausedRing
	}
	r.bg.CornerRadius = cyAutoPillRadius
	r.bg.StrokeWidth = 1
	r.subText.Color = cyAutoPillSubColor
}

func (r *cyAutoStatusPillRenderer) Refresh() {
	r.refreshCount++
	r.applyState()
	r.bg.Refresh()
	r.ring.Refresh()
	r.dot.Refresh()
	r.mainText.Refresh()
	r.subText.Refresh()
	if r.lastSize.Width > 0 || r.lastSize.Height > 0 {
		r.Layout(r.lastSize)
	} else if s := r.pill.Size(); s.Width > 0 || s.Height > 0 {
		r.Layout(s)
	}
}

func (r *cyAutoStatusPillRenderer) setPressed(pressed bool) {
	if r.pressed == pressed {
		return
	}
	r.pressed = pressed
	r.Refresh()
}

func (r *cyAutoStatusPillRenderer) releasePressed() {
	app := fyne.CurrentApp()
	if app == nil || app.Settings() == nil || !app.Settings().ShowAnimations() {
		r.setPressed(false)
		return
	}
	anim := fyne.NewAnimation(cyAutoPillPressDuration, func(t float32) {
		if t >= 1 {
			r.setPressed(false)
		}
	})
	anim.Start()
}

func cyAutoPillWidth(main, sub string) float32 {
	mainW := fyne.MeasureText(main, cyAutoPillMainFont, fyne.TextStyle{Bold: true}).Width
	subW := fyne.MeasureText(sub, cyAutoPillSubFont, fyne.TextStyle{}).Width
	return cyAutoPillPadH + cyAutoPillRingSize + cyAutoPillGap + mainW + cyAutoPillGap + subW + cyAutoPillPadH
}

func cyAutoPillHeight(main, sub string) float32 {
	mainH := fyne.MeasureText(main, cyAutoPillMainFont, fyne.TextStyle{Bold: true}).Height
	subH := fyne.MeasureText(sub, cyAutoPillSubFont, fyne.TextStyle{}).Height
	h := mainH
	if subH > h {
		h = subH
	}
	h += 2 * cyAutoPillPadV
	if h < cyAutoPillMinHeight {
		h = cyAutoPillMinHeight
	}
	return h
}

func (r *cyAutoStatusPillRenderer) MinSize() fyne.Size {
	p := r.pill
	main := cyAutoPillMainText(p.running)
	sub := cyAutoPillSubText(p.running, p.lastAutoAt, p.pausedSubText)
	return fyne.NewSize(cyAutoPillWidth(main, sub), cyAutoPillHeight(main, sub))
}

func (r *cyAutoStatusPillRenderer) Layout(size fyne.Size) {
	r.lastSize = size
	p := r.pill
	main := cyAutoPillMainText(p.running)
	sub := cyAutoPillSubText(p.running, p.lastAutoAt, p.pausedSubText)
	mainSize := fyne.MeasureText(main, cyAutoPillMainFont, fyne.TextStyle{Bold: true})
	subSize := fyne.MeasureText(sub, cyAutoPillSubFont, fyne.TextStyle{})

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	cy := size.Height / 2
	// 左侧圆点与 16px 半透明外环同心，环心位于内边距 + 环半径处。
	cx := cyAutoPillPadH + cyAutoPillRingSize/2
	r.ring.Move(fyne.NewPos(cx-cyAutoPillRingSize/2, cy-cyAutoPillRingSize/2))
	r.ring.Resize(fyne.NewSize(cyAutoPillRingSize, cyAutoPillRingSize))
	r.dot.Move(fyne.NewPos(cx-cyAutoPillDotSize/2, cy-cyAutoPillDotSize/2))
	r.dot.Resize(fyne.NewSize(cyAutoPillDotSize, cyAutoPillDotSize))

	mainX := cyAutoPillPadH + cyAutoPillRingSize + cyAutoPillGap
	r.mainText.Move(fyne.NewPos(mainX, (size.Height-mainSize.Height)/2))
	r.mainText.Resize(mainSize)
	subX := mainX + mainSize.Width + cyAutoPillGap
	r.subText.Move(fyne.NewPos(subX, (size.Height-subSize.Height)/2))
	r.subText.Resize(subSize)
}

func (r *cyAutoStatusPillRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyAutoStatusPillRenderer) Destroy() {}
