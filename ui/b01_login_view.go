package ui

import (
	"bytes"
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// B01 LoginView 登录层（规格 §6.3 装配蓝图 / 附录 A B01 冻结基线 / 开发文档 §4–§8）。
//
// V0 登录层：未登录时覆盖全屏（z500，由 C03 CyKioskShell 的 LoginLayer + ShowLogin 承载）的
// 深色径向渐变背景 + 居中白色面板（三段：品牌区 / 主体 / 底栏）。
// 不提供账号密码登录；不持有业务状态、不读写全局 store、不做 I/O；交互仅通过
// OnDemoLogin / OnQrTapped 回调向外抛出（nil 安全忽略）。

const (
	b01LogPrefix = "[B01] "

	b01PanelWidth    float32 = 430
	b01PanelMaxRatio float32 = 0.94 // 面板宽 ≤94vw、高 ≤94vh
	b01PanelRadius   float32 = 18

	// 主体/品牌水平内边距 26。
	b01PanelPadH float32 = 26

	// 品牌区（styles.css .login-brand：padding 20/26/15；渐变 #f5f9ff→surface；下边 1px border）。
	b01BrandPadTop    float32 = 20
	b01BrandPadBottom float32 = 15

	// Logo 区：.login-logo 高 44、margin-bottom 9；img 高 44、max-width 190；
	// 回退 C02 "printer" 30×30 primary。
	b01LogoHeight       float32 = 44
	b01LogoMaxWidth     float32 = 190
	b01LogoFallbackSize float32 = 30
	b01LogoMarginBottom float32 = 9

	b01TitleText         = "创盈云枢 · 云印控制台"
	b01SubText           = `Ubuntu · 15.6" 触摸终端 · 企业微信身份认证`
	b01TitleSize float32 = 19
	b01SubSize   float32 = 12
	b01SubGap    float32 = 5

	// 主体（.login-body：padding 16/26/18）。
	b01BodyPadTop    float32 = 16
	b01BodyPadBottom float32 = 18

	// 登录方式行（.login-method：gap 8；icon 19 primary；文字 15 粗；徽标 11 粗）。
	b01MethodText             = "企业微信扫码登录"
	b01BadgeText              = "唯一登录方式"
	b01MethodIconSize float32 = 19
	b01MethodTextSize float32 = 15
	b01MethodGap      float32 = 8
	b01BadgeTextSize  float32 = 11
	b01BadgePadV      float32 = 3
	b01BadgePadH      float32 = 7
	b01BadgeRadius    float32 = 6
	b01BadgeBorderW   float32 = 1

	// 二维码（.login-qr：190×190 热区、内边距 9、1px borderStrong、圆角 12、白底、外阴影；
	// 上下外边距 14/11；C18 Size 190）。
	b01QrSize         float32 = 190
	b01QrPad          float32 = 9
	b01QrBorderW      float32 = 1
	b01QrRadius       float32 = 12
	b01QrMarginTop    float32 = 14
	b01QrMarginBottom float32 = 11
	b01QrInset        float32 = b01QrPad + b01QrBorderW
	b01QrA11yLabel            = "企业微信登录二维码"

	// 提示行（.login-qr-tip：gap 6；icon 15 primary；文字 12.5 text2）。
	b01TipText             = "请打开企业微信「扫一扫」，扫描上方二维码完成身份认证"
	b01TipIconSize float32 = 15
	b01TipTextSize float32 = 12.5
	b01TipGap      float32 = 6

	// 说明（.login-note：margin-top 9；11.5 text3）。
	b01NoteText             = "本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。"
	b01NoteTextSize float32 = 11.5
	b01NoteGapTop   float32 = 9

	// 演示入口分隔线（.login-divider：margin 14/0/11；gap 10；11.5 粗 text3；左右 C06）。
	b01DividerText              = "DEMO 演示"
	b01DividerTextSize  float32 = 11.5
	b01DividerGap       float32 = 10
	b01DividerMarginTop float32 = 14
	b01DividerMarginBot float32 = 11

	// 主按钮（.login-demo：通栏；C19 lg primary play — 高 54）。
	b01DemoText = "直接进入"
	// 演示说明（.login-demo-tip：margin-top 8；11.5 text3）。
	b01DemoTipText             = "演示环境可跳过扫码，直接进入单屏控制台"
	b01DemoTipTextSize float32 = 11.5
	b01DemoTipGap      float32 = 8

	// 底栏（.login-foot：padding 10/20；surface2；上边 1px border；11 text3）。
	b01FooterText             = "创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据"
	b01FooterTextSize float32 = 11
	b01FooterPadV     float32 = 10
	b01FooterPadH     float32 = 20

	// 圆角边框常量派生。
	b01BrandBorderH float32 = 1
)

// 组件私有色值（规格 §6.3 / styles.css .login-*，集中声明，禁止散落硬编码）：
//   - 登录背景：#1c3054 → #0c1526 → #080f1c 径向深色；
//   - 徽标描边：#c3d7fd；
//   - 面板/二维码低透明度阴影（§1.5-5 无高斯模糊，允许两层偏移圆角矩形近似）。
var (
	b01LoginBgStart = color.NRGBA{R: 0x1c, G: 0x30, B: 0x54, A: 0xff}
	b01LoginBgMid   = color.NRGBA{R: 0x0c, G: 0x15, B: 0x26, A: 0xff}
	b01LoginBgEnd   = color.NRGBA{R: 0x08, G: 0x0f, B: 0x1c, A: 0xff}
	// 径向高亮末端使用同色全透明，叠加在 #0c1526→#080f1c 纵向底层上近似三停靠径向渐变。
	b01LoginGlowEnd = color.NRGBA{R: 0x0c, G: 0x15, B: 0x26, A: 0x00}

	b01BadgeBorder = color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff}

	// 品牌区纵向渐变起点 #f5f9ff（规格 §6.3 品牌区 #f5f9ff→surface）。
	b01BrandGradStart = color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff}

	b01PanelShadowNear = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x2e}
	b01PanelShadowFar  = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x1a}
	b01QrShadowColor   = color.NRGBA{R: 0x10, G: 0x1e, B: 0x36, A: 0x17}
)

// B01LoginOptions 是 B01 LoginView 的构造参数（附录 A 冻结基线 + 已确认口径 HideDemoEntry）。
type B01LoginOptions struct {
	OnDemoLogin   func()        // 「直接进入」点击 → 控制器 doLogin("demo")
	OnQrTapped    func()        // 二维码点击 → 控制器弹 info Toast
	Logo          fyne.Resource // logo.svg；nil/不可用时回退 C02 "printer" 30×30 primary
	Compact       bool          // 断点紧凑态（面板 430 且 ≤94vw 自适应；文案不缩减）
	HideDemoEntry bool          // 默认 false 显示演示入口；正式环境传 true 隐藏（不改变结构）
}

// B01LoginView 是 V0 登录层全屏复合视图（B 层，无对外方法，结构在构造时固定装配）。
type B01LoginView struct {
	widget.BaseWidget

	onDemoLogin   func()
	onQrTapped    func()
	logo          fyne.Resource
	compact       bool
	hideDemoEntry bool

	panel *b01LoginPanel
	rend  *b01LoginRenderer
}

var _ fyne.Tappable = (*B01LoginView)(nil)

// NewB01LoginView 构造登录层。所有参数按附录 A 默认值处理；Logo 为空/不可用时
// 回退 C02 "printer" 30×30 primary 并记 [B01] 调试日志；nil 回调安全忽略。
func NewB01LoginView(o B01LoginOptions) *B01LoginView {
	v := &B01LoginView{
		onDemoLogin:   o.OnDemoLogin,
		onQrTapped:    o.OnQrTapped,
		logo:          o.Logo,
		compact:       o.Compact,
		hideDemoEntry: o.HideDemoEntry,
	}
	v.panel = newB01LoginPanel(v)
	v.ExtendBaseWidget(v)
	return v
}

// Tapped 吞掉登录层背景/面板空白区域的点击：不关闭登录层、不触发任何回调。
// （登录层不是弹层，没有遮罩点击关闭语义。）
func (v *B01LoginView) Tapped(*fyne.PointEvent) {}

// CreateRenderer 创建登录层根渲染器：深色渐变背景 → 阴影 → 居中面板。
func (v *B01LoginView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &b01LoginRenderer{
		view:       v,
		bgBase:     canvas.NewVerticalGradient(b01LoginBgMid, b01LoginBgEnd),
		bgGlow:     canvas.NewRadialGradient(b01LoginBgStart, b01LoginGlowEnd),
		shadowNear: canvas.NewRectangle(b01PanelShadowNear),
		shadowFar:  canvas.NewRectangle(b01PanelShadowFar),
	}
	// CSS radial-gradient(circle at 22% 18%, ...)：中心偏移相对画布中心为 -0.28/-0.32。
	r.bgGlow.CenterOffsetX = -0.28
	r.bgGlow.CenterOffsetY = -0.32
	r.shadowNear.CornerRadius = b01PanelRadius + 4
	r.shadowFar.CornerRadius = b01PanelRadius + 8
	r.objects = []fyne.CanvasObject{r.bgBase, r.bgGlow, r.shadowFar, r.shadowNear, v.panel}
	v.rend = r
	r.Refresh()
	return r
}

type b01LoginRenderer struct {
	view       *B01LoginView
	bgBase     *canvas.LinearGradient
	bgGlow     *canvas.RadialGradient
	shadowNear *canvas.Rectangle
	shadowFar  *canvas.Rectangle
	objects    []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01LoginRenderer)(nil)

// Layout 将全屏背景铺满并在可用区域内居中面板：面板宽 min(430, 94vw)、
// 高 min(内容自然高, 94vh)；超出 94vh 时仅面板主体滚动（由面板渲染器处理）。
func (r *b01LoginRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))

	r.bgBase.Move(fyne.NewPos(0, 0))
	r.bgBase.Resize(fyne.NewSize(w, h))
	r.bgGlow.Move(fyne.NewPos(0, 0))
	r.bgGlow.Resize(fyne.NewSize(w, h))

	panelW := float32(math.Min(float64(b01PanelWidth), float64(w*b01PanelMaxRatio)))
	naturalH := r.view.panel.MinSize().Height
	maxH := h * b01PanelMaxRatio
	panelH := float32(math.Min(float64(naturalH), float64(maxH)))
	if panelH < 0 {
		panelH = 0
	}
	if panelW < 0 {
		panelW = 0
	}
	x := (w - panelW) / 2
	y := (h - panelH) / 2

	// 两层低透明度偏移圆角矩形近似 box-shadow: 0 30px 80px rgba(0,0,0,.5)。
	r.shadowFar.Move(fyne.NewPos(x-10, y+18))
	r.shadowFar.Resize(fyne.NewSize(panelW+20, panelH+20))
	r.shadowNear.Move(fyne.NewPos(x-4, y+9))
	r.shadowNear.Resize(fyne.NewSize(panelW+8, panelH+8))

	r.view.panel.Move(fyne.NewPos(x, y))
	r.view.panel.Resize(fyne.NewSize(panelW, panelH))
}

func (r *b01LoginRenderer) MinSize() fyne.Size {
	// 全屏层：高度由父容器（C03 根 Stack）决定；最小宽度按面板宽。
	return fyne.NewSize(b01PanelWidth, 0)
}

func (r *b01LoginRenderer) Refresh() {
	r.bgBase.StartColor = b01LoginBgMid
	r.bgBase.EndColor = b01LoginBgEnd
	r.bgBase.Refresh()
	r.bgGlow.StartColor = b01LoginBgStart
	r.bgGlow.EndColor = b01LoginGlowEnd
	r.bgGlow.Refresh()
	r.shadowNear.FillColor = b01PanelShadowNear
	r.shadowNear.Refresh()
	r.shadowFar.FillColor = b01PanelShadowFar
	r.shadowFar.Refresh()
	if r.view != nil && r.view.panel != nil {
		r.view.panel.Refresh()
	}
}

func (r *b01LoginRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01LoginRenderer) Destroy()                     {}

// ---------------- 面板（宽 430 / ≤94vw、高 ≤94vh、圆角 18、surface 底） ----------------

type b01LoginPanel struct {
	widget.BaseWidget

	brand  *b01Brand
	body   *b01Body
	scroll *container.Scroll
	footer *b01Footer

	rend *b01LoginPanelRenderer
}

func newB01LoginPanel(v *B01LoginView) *b01LoginPanel {
	p := &b01LoginPanel{
		brand:  newB01Brand(v.logo),
		body:   newB01Body(v),
		footer: newB01Footer(),
	}
	p.scroll = container.NewVScroll(p.body)
	p.scroll.Direction = container.ScrollVerticalOnly
	p.ExtendBaseWidget(p)
	return p
}

var _ fyne.Tappable = (*b01LoginPanel)(nil)

// Tapped 吞掉面板空白区域点击：登录层不关闭、无回调（登录层不是弹层，没有遮罩关闭语义）。
func (p *b01LoginPanel) Tapped(*fyne.PointEvent) {}

func (p *b01LoginPanel) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := &b01LoginPanelRenderer{
		panel:  p,
		bg:     canvas.NewRectangle(TokenColor(Surface)),
		brand:  p.brand,
		body:   p.body,
		scroll: p.scroll,
		footer: p.footer,
	}
	r.bg.CornerRadius = b01PanelRadius
	r.bg.StrokeWidth = 0
	r.bg.StrokeColor = color.Transparent
	r.objects = []fyne.CanvasObject{r.bg, p.brand, p.scroll, p.footer}
	p.rend = r
	r.Refresh()
	return r
}

type b01LoginPanelRenderer struct {
	panel   *b01LoginPanel
	bg      *canvas.Rectangle
	brand   *b01Brand
	body    *b01Body
	scroll  *container.Scroll
	footer  *b01Footer
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01LoginPanelRenderer)(nil)

func (r *b01LoginPanelRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))

	brandH := r.brand.MinSize().Height
	footerH := r.footer.MinSize().Height
	if footerH > h {
		footerH = h
	}
	if brandH > h-footerH {
		brandH = float32(math.Max(float64(h-footerH), 0))
	}
	bodyH := h - brandH - footerH
	if bodyH < 0 {
		bodyH = 0
	}

	r.brand.Move(fyne.NewPos(0, 0))
	r.brand.Resize(fyne.NewSize(w, brandH))
	// 仅主体可滚动：品牌区与底栏始终保留在面板内（底栏固定贴底）。
	r.scroll.Move(fyne.NewPos(0, brandH))
	r.scroll.Resize(fyne.NewSize(w, bodyH))
	r.footer.Move(fyne.NewPos(0, brandH+bodyH))
	r.footer.Resize(fyne.NewSize(w, footerH))
}

func (r *b01LoginPanelRenderer) MinSize() fyne.Size {
	brandH := r.brand.MinSize().Height
	bodyH := r.body.MinSize().Height
	footerH := r.footer.MinSize().Height
	return fyne.NewSize(b01PanelWidth, brandH+bodyH+footerH)
}

func (r *b01LoginPanelRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface)
	r.bg.Refresh()
	r.brand.Refresh()
	r.footer.Refresh()
	r.body.Refresh()
}

func (r *b01LoginPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01LoginPanelRenderer) Destroy()                     {}

// ---------------- 品牌区 ----------------

type b01Brand struct {
	widget.BaseWidget

	useLogo      bool
	logo         fyne.Resource
	logoImg      *canvas.Image
	fallbackIcon *CyIcon
	title        *canvas.Text
	subtitle     *canvas.Text

	rend *b01BrandRenderer
}

// b01LogoUsable 判定 Logo 资源是否可用：nil/空内容或无法识别的位图/SVG 视为加载失败。
func b01LogoUsable(res fyne.Resource) bool {
	if res == nil {
		return false
	}
	data := res.Content()
	if len(data) == 0 {
		return false
	}
	if bytes.Contains(data, []byte("<svg")) {
		return true
	}
	if bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G'}) ||
		bytes.HasPrefix(data, []byte{0xff, 0xd8}) ||
		bytes.HasPrefix(data, []byte("GIF8")) {
		return true
	}
	return false
}

func newB01Brand(logo fyne.Resource) *b01Brand {
	b := &b01Brand{logo: logo}
	b.title = canvas.NewText(b01TitleText, TokenColor(Text))
	b.title.TextSize = b01TitleSize
	b.title.TextStyle = fyne.TextStyle{Bold: true}
	b.subtitle = canvas.NewText(b01SubText, TokenColor(Text3))
	b.subtitle.TextSize = b01SubSize
	if b01LogoUsable(logo) {
		b.useLogo = true
		img := canvas.NewImageFromResource(logo)
		img.FillMode = canvas.ImageFillContain
		img.ScaleMode = canvas.ImageScaleSmooth
		b.logoImg = img
	} else {
		if logo == nil {
			log.Printf("%sLogo is nil, fallback to C02 \"printer\" %v×%v primary",
				b01LogPrefix, b01LogoFallbackSize, b01LogoFallbackSize)
		} else {
			log.Printf("%sLogo resource %q unavailable, fallback to C02 \"printer\" %v×%v primary",
				b01LogPrefix, logo.Name(), b01LogoFallbackSize, b01LogoFallbackSize)
		}
		b.fallbackIcon = NewCyIcon("printer", b01LogoFallbackSize, TokenColor(Primary))
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *b01Brand) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &b01BrandRenderer{
		brand:  b,
		grad:   canvas.NewVerticalGradient(b01BrandGradStart, TokenColor(Surface)),
		border: canvas.NewRectangle(TokenColor(Border)),
	}
	r.objects = []fyne.CanvasObject{r.grad, r.border}
	if b.useLogo && b.logoImg != nil {
		r.objects = append(r.objects, b.logoImg)
	} else if b.fallbackIcon != nil {
		r.objects = append(r.objects, b.fallbackIcon)
	}
	r.objects = append(r.objects, b.title, b.subtitle)
	b.rend = r
	r.Refresh()
	return r
}

type b01BrandRenderer struct {
	brand   *b01Brand
	grad    *canvas.LinearGradient
	border  *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01BrandRenderer)(nil)

func (r *b01BrandRenderer) metrics() (titleM, subM fyne.Size, contentW float32) {
	titleM = b01MeasureText(b01TitleText, b01TitleSize, true)
	subM = b01MeasureText(b01SubText, b01SubSize, false)
	logoW := b01LogoFallbackSize
	if r.brand.useLogo {
		logoW = b01LogoMaxWidth
	}
	contentW = fyne.Max(fyne.Max(titleM.Width, subM.Width), logoW)
	return
}

func (r *b01BrandRenderer) MinSize() fyne.Size {
	titleM, subM, contentW := r.metrics()
	h := b01BrandPadTop + b01LogoHeight + b01LogoMarginBottom + titleM.Height + b01SubGap + subM.Height + b01BrandPadBottom + b01BrandBorderH
	return fyne.NewSize(contentW+2*b01PanelPadH, h)
}

func (r *b01BrandRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	bgH := h - b01BrandBorderH
	if bgH < 0 {
		bgH = 0
	}
	r.grad.Move(fyne.NewPos(0, 0))
	r.grad.Resize(fyne.NewSize(w, bgH))
	r.border.Move(fyne.NewPos(0, bgH))
	r.border.Resize(fyne.NewSize(w, b01BrandBorderH))

	if r.brand.useLogo && r.brand.logoImg != nil {
		r.brand.logoImg.Move(fyne.NewPos(b01CenterStart(w, b01LogoMaxWidth), b01BrandPadTop))
		r.brand.logoImg.Resize(fyne.NewSize(b01LogoMaxWidth, b01LogoHeight))
	} else if r.brand.fallbackIcon != nil {
		x := b01CenterStart(w, b01LogoFallbackSize)
		y := b01BrandPadTop + (b01LogoHeight-b01LogoFallbackSize)/2
		r.brand.fallbackIcon.Move(fyne.NewPos(x, y))
		r.brand.fallbackIcon.Resize(fyne.NewSize(b01LogoFallbackSize, b01LogoFallbackSize))
	}

	titleM := b01MeasureText(r.brand.title.Text, r.brand.title.TextSize, true)
	subM := b01MeasureText(r.brand.subtitle.Text, r.brand.subtitle.TextSize, false)
	titleY := b01BrandPadTop + b01LogoHeight + b01LogoMarginBottom
	r.brand.title.Move(fyne.NewPos(b01CenterStart(w, titleM.Width), titleY))
	r.brand.title.Resize(fyne.NewSize(titleM.Width, titleM.Height))
	subY := titleY + titleM.Height + b01SubGap
	r.brand.subtitle.Move(fyne.NewPos(b01CenterStart(w, subM.Width), subY))
	r.brand.subtitle.Resize(fyne.NewSize(subM.Width, subM.Height))
}

func (r *b01BrandRenderer) Refresh() {
	r.grad.StartColor = b01BrandGradStart
	r.grad.EndColor = TokenColor(Surface)
	r.grad.Refresh()
	r.border.FillColor = TokenColor(Border)
	r.border.Refresh()
	r.brand.title.Color = TokenColor(Text)
	r.brand.title.TextSize = b01TitleSize
	r.brand.title.TextStyle = fyne.TextStyle{Bold: true}
	r.brand.title.Refresh()
	r.brand.subtitle.Color = TokenColor(Text3)
	r.brand.subtitle.TextSize = b01SubSize
	r.brand.subtitle.Refresh()
	if r.brand.fallbackIcon != nil {
		r.brand.fallbackIcon.SetName("printer")
		r.brand.fallbackIcon.SetColor(TokenColor(Primary))
		r.brand.fallbackIcon.SetSize(b01LogoFallbackSize)
	}
	if r.brand.logoImg != nil {
		r.brand.logoImg.Refresh()
	}
}

func (r *b01BrandRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01BrandRenderer) Destroy()                     {}

// ---------------- 主体（可滚动内容） ----------------

type b01Body struct {
	widget.BaseWidget

	method  *b01MethodRow
	qrFrame *b01QrFrame
	tip     *b01TipRow
	note    *canvas.Text
	divider *b01DividerRow
	demoBtn *CyButton
	demoTip *canvas.Text

	hideDemo bool

	rend *b01BodyRenderer
}

func newB01Body(v *B01LoginView) *b01Body {
	b := &b01Body{
		method:   newB01MethodRow(),
		qrFrame:  newB01QrFrame(v),
		tip:      newB01TipRow(),
		note:     canvas.NewText(b01NoteText, TokenColor(Text3)),
		divider:  newB01DividerRow(),
		hideDemo: v.hideDemoEntry,
	}
	b.note.TextSize = b01NoteTextSize
	b.demoBtn = NewCyButton(CyButtonOptions{
		Text: b01DemoText,
		Icon: "play",
		Kind: "primary",
		Size: "lg",
		OnTapped: func() {
			if v.onDemoLogin != nil {
				v.onDemoLogin()
			}
		},
	})
	b.demoTip = canvas.NewText(b01DemoTipText, TokenColor(Text3))
	b.demoTip.TextSize = b01DemoTipTextSize
	if b.hideDemo {
		// 隐藏演示入口（分隔线 + 主按钮 + 演示说明），保留对象与结构不变。
		b.divider.Hide()
		b.demoBtn.Hide()
		b.demoTip.Hide()
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *b01Body) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &b01BodyRenderer{body: b}
	r.objects = []fyne.CanvasObject{
		b.method, b.qrFrame, b.tip, b.note, b.divider, b.demoBtn, b.demoTip,
	}
	b.rend = r
	r.Refresh()
	return r
}

type b01BodyRenderer struct {
	body    *b01Body
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01BodyRenderer)(nil)

// b01BodyContentHeight 计算主体内容（含上下内边距）的自然高度，并返回最大内容行宽。
// 主体元素顺序固定：方式行 → 二维码 → 提示行 → 说明 → 分隔线 → 直接进入 → 演示说明。
func b01BodyContentHeight(b *b01Body) (float32, float32) {
	methodM := b.method.MinSize()
	qrM := b.qrFrame.MinSize()
	tipM := b.tip.MinSize()
	noteM := b01MeasureText(b.note.Text, b.note.TextSize, false)

	maxW := fyne.Max(fyne.Max(methodM.Width, qrM.Width), fyne.Max(tipM.Width, noteM.Width))
	h := b01BodyPadTop + methodM.Height + b01QrMarginTop + qrM.Height + b01QrMarginBottom +
		tipM.Height + b01NoteGapTop + noteM.Height
	if !b.hideDemo {
		divM := b.divider.MinSize()
		btnM := b.demoBtn.MinSize()
		demoM := b01MeasureText(b.demoTip.Text, b.demoTip.TextSize, false)
		maxW = fyne.Max(maxW, fyne.Max(divM.Width, fyne.Max(btnM.Width, demoM.Width)))
		h += b01DividerMarginTop + divM.Height + b01DividerMarginBot + btnM.Height +
			b01DemoTipGap + demoM.Height
	}
	h += b01BodyPadBottom
	return h, maxW
}

func (r *b01BodyRenderer) MinSize() fyne.Size {
	h, maxW := b01BodyContentHeight(r.body)
	return fyne.NewSize(maxW+2*b01PanelPadH, h)
}

func (r *b01BodyRenderer) Layout(size fyne.Size) {
	b := r.body
	w := float32(math.Max(float64(size.Width), 0))
	innerW := float32(math.Max(float64(w-2*b01PanelPadH), 0))
	left := b01PanelPadH

	methodH := b.method.MinSize().Height
	qrM := b.qrFrame.MinSize()
	tipH := b.tip.MinSize().Height
	noteM := b01MeasureText(b.note.Text, b.note.TextSize, false)

	y := float32(b01BodyPadTop)
	b.method.Move(fyne.NewPos(left, y))
	b.method.Resize(fyne.NewSize(innerW, methodH))
	y += methodH + b01QrMarginTop

	b.qrFrame.Move(fyne.NewPos(left+b01CenterStart(innerW, qrM.Width), y))
	b.qrFrame.Resize(fyne.NewSize(qrM.Width, qrM.Height))
	y += qrM.Height + b01QrMarginBottom

	b.tip.Move(fyne.NewPos(left, y))
	b.tip.Resize(fyne.NewSize(innerW, tipH))
	y += tipH + b01NoteGapTop

	b.note.Move(fyne.NewPos(left+b01CenterStart(innerW, noteM.Width), y))
	b.note.Resize(fyne.NewSize(noteM.Width, noteM.Height))
	y += noteM.Height

	if !b.hideDemo {
		y += b01DividerMarginTop
		divH := b.divider.MinSize().Height
		b.divider.Move(fyne.NewPos(left, y))
		b.divider.Resize(fyne.NewSize(innerW, divH))
		y += divH + b01DividerMarginBot

		btnH := b.demoBtn.MinSize().Height
		b.demoBtn.Move(fyne.NewPos(left, y))
		b.demoBtn.Resize(fyne.NewSize(innerW, btnH))
		y += btnH + b01DemoTipGap

		demoM := b01MeasureText(b.demoTip.Text, b.demoTip.TextSize, false)
		b.demoTip.Move(fyne.NewPos(left+b01CenterStart(innerW, demoM.Width), y))
		b.demoTip.Resize(fyne.NewSize(demoM.Width, demoM.Height))
	}
}

func (r *b01BodyRenderer) Refresh() {
	b := r.body
	b.note.Color = TokenColor(Text3)
	b.note.TextSize = b01NoteTextSize
	b.note.Refresh()
	b.demoTip.Color = TokenColor(Text3)
	b.demoTip.TextSize = b01DemoTipTextSize
	b.demoTip.Refresh()
	b.method.Refresh()
	b.qrFrame.Refresh()
	b.tip.Refresh()
	b.divider.Refresh()
	b.demoBtn.Refresh()
}

func (r *b01BodyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01BodyRenderer) Destroy()                     {}

// ---------------- 登录方式行 ----------------

type b01MethodRow struct {
	widget.BaseWidget

	icon      *CyIcon
	text      *canvas.Text
	badgeBg   *canvas.Rectangle
	badgeText *canvas.Text

	rend *b01MethodRowRenderer
}

func newB01MethodRow() *b01MethodRow {
	m := &b01MethodRow{
		icon:      NewCyIcon("qr", b01MethodIconSize, TokenColor(Primary)),
		text:      canvas.NewText(b01MethodText, TokenColor(Text)),
		badgeBg:   canvas.NewRectangle(TokenColor(PrimarySoft)),
		badgeText: canvas.NewText(b01BadgeText, TokenColor(Primary)),
	}
	m.text.TextSize = b01MethodTextSize
	m.text.TextStyle = fyne.TextStyle{Bold: true}
	m.badgeText.TextSize = b01BadgeTextSize
	m.badgeText.TextStyle = fyne.TextStyle{Bold: true}
	m.badgeBg.CornerRadius = b01BadgeRadius
	m.badgeBg.StrokeColor = b01BadgeBorder
	m.badgeBg.StrokeWidth = b01BadgeBorderW
	m.ExtendBaseWidget(m)
	return m
}

func (m *b01MethodRow) CreateRenderer() fyne.WidgetRenderer {
	m.ExtendBaseWidget(m)
	r := &b01MethodRowRenderer{
		row:     m,
		objects: []fyne.CanvasObject{m.icon, m.text, m.badgeBg, m.badgeText},
	}
	m.rend = r
	r.Refresh()
	return r
}

type b01MethodRowRenderer struct {
	row     *b01MethodRow
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01MethodRowRenderer)(nil)

type b01MethodMetrics struct {
	textM, badgeM fyne.Size
	badgeW        float32
	badgeH        float32
	contentW      float32
	contentH      float32
}

func b01MethodRowMetrics(row *b01MethodRow) b01MethodMetrics {
	textM := b01MeasureText(row.text.Text, row.text.TextSize, true)
	badgeM := b01MeasureText(row.badgeText.Text, row.badgeText.TextSize, true)
	badgeW := badgeM.Width + 2*b01BadgePadH + 2*b01BadgeBorderW
	badgeH := badgeM.Height + 2*b01BadgePadV + 2*b01BadgeBorderW
	contentW := b01MethodIconSize + b01MethodGap + textM.Width + b01MethodGap + badgeW
	contentH := fyne.Max(fyne.Max(b01MethodIconSize, textM.Height), badgeH)
	return b01MethodMetrics{textM: textM, badgeM: badgeM, badgeW: badgeW, badgeH: badgeH, contentW: contentW, contentH: contentH}
}

func (r *b01MethodRowRenderer) MinSize() fyne.Size {
	m := b01MethodRowMetrics(r.row)
	return fyne.NewSize(m.contentW, m.contentH)
}

func (r *b01MethodRowRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	m := b01MethodRowMetrics(r.row)
	x := b01CenterStart(w, m.contentW)

	r.row.icon.Move(fyne.NewPos(x, (h-b01MethodIconSize)/2))
	r.row.icon.Resize(fyne.NewSize(b01MethodIconSize, b01MethodIconSize))
	x += b01MethodIconSize + b01MethodGap

	r.row.text.Move(fyne.NewPos(x, (h-m.textM.Height)/2))
	r.row.text.Resize(fyne.NewSize(m.textM.Width, m.textM.Height))
	x += m.textM.Width + b01MethodGap

	badgeY := (h - m.badgeH) / 2
	r.row.badgeBg.Move(fyne.NewPos(x, badgeY))
	r.row.badgeBg.Resize(fyne.NewSize(m.badgeW, m.badgeH))
	r.row.badgeText.Move(fyne.NewPos(x+b01BadgeBorderW+b01BadgePadH, badgeY+b01BadgeBorderW+b01BadgePadV))
	r.row.badgeText.Resize(fyne.NewSize(m.badgeM.Width, m.badgeM.Height))
}

func (r *b01MethodRowRenderer) Refresh() {
	m := r.row
	m.icon.SetName("qr")
	m.icon.SetColor(TokenColor(Primary))
	m.icon.SetSize(b01MethodIconSize)
	m.text.Color = TokenColor(Text)
	m.text.TextSize = b01MethodTextSize
	m.text.TextStyle = fyne.TextStyle{Bold: true}
	m.text.Refresh()
	m.badgeBg.FillColor = TokenColor(PrimarySoft)
	m.badgeBg.StrokeColor = b01BadgeBorder
	m.badgeBg.StrokeWidth = b01BadgeBorderW
	m.badgeBg.CornerRadius = b01BadgeRadius
	m.badgeBg.Refresh()
	m.badgeText.Color = TokenColor(Primary)
	m.badgeText.TextSize = b01BadgeTextSize
	m.badgeText.TextStyle = fyne.TextStyle{Bold: true}
	m.badgeText.Refresh()
}

func (r *b01MethodRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01MethodRowRenderer) Destroy()                     {}

// ---------------- 二维码白框（Tappable + 读屏标签；内嵌 C18 CyQrCode） ----------------

type b01QrFrame struct {
	widget.BaseWidget

	qr         *CyQrCode
	onQrTapped func()

	rend *b01QrFrameRenderer
}

var (
	_ fyne.Tappable   = (*b01QrFrame)(nil)
	_ fyne.Accessible = (*b01QrFrame)(nil)
)

func newB01QrFrame(v *B01LoginView) *b01QrFrame {
	f := &b01QrFrame{onQrTapped: v.onQrTapped}
	// C18 使用 Size=190；Matrix 留空由 C18 按内置演示矩阵规则生成，视图只负责摆放。
	f.qr = NewCyQrCode(CyQrCodeOptions{
		Size:     b01QrSize,
		OnTapped: f.invokeTap,
	})
	f.ExtendBaseWidget(f)
	return f
}

func (f *b01QrFrame) invokeTap() {
	if f.onQrTapped != nil {
		f.onQrTapped()
	}
}

// Tapped 二维码白框热区（210×210，覆盖 190×190 C18 及 9px 内边距环）命中时转发回调。
func (f *b01QrFrame) Tapped(*fyne.PointEvent) {
	f.invokeTap()
}

// AccessibilityLabel 返回二维码读屏标签（规格 §7：可点对象需读屏语义）。
func (f *b01QrFrame) AccessibilityLabel() string { return b01QrA11yLabel }

// AccessibilityRole 返回按钮语义角色（可点击热区）。
func (f *b01QrFrame) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (f *b01QrFrame) CreateRenderer() fyne.WidgetRenderer {
	f.ExtendBaseWidget(f)
	r := &b01QrFrameRenderer{
		frame:  f,
		shadow: canvas.NewRectangle(b01QrShadowColor),
		bg:     canvas.NewRectangle(TokenColor(Surface)),
	}
	r.shadow.CornerRadius = b01QrRadius
	r.bg.CornerRadius = b01QrRadius
	r.bg.StrokeColor = TokenColor(BorderStrong)
	r.bg.StrokeWidth = b01QrBorderW
	r.objects = []fyne.CanvasObject{r.shadow, r.bg, f.qr}
	f.rend = r
	r.Refresh()
	return r
}

type b01QrFrameRenderer struct {
	frame   *b01QrFrame
	shadow  *canvas.Rectangle
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01QrFrameRenderer)(nil)

func b01QrFrameSide() float32 {
	return b01QrSize + 2*b01QrInset
}

func (r *b01QrFrameRenderer) MinSize() fyne.Size {
	side := b01QrFrameSide()
	return fyne.NewSize(side, side)
}

func (r *b01QrFrameRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	// 外阴影（CSS 0 4px 18px rgba(16,30,54,.09) 近似：同尺寸下移 3px 低透明度圆角矩形）。
	r.shadow.Move(fyne.NewPos(0, 3))
	r.shadow.Resize(fyne.NewSize(w, h))
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	innerW := w - 2*b01QrInset
	innerH := h - 2*b01QrInset
	if innerW < 0 {
		innerW = 0
	}
	if innerH < 0 {
		innerH = 0
	}
	r.frame.qr.Move(fyne.NewPos(b01QrInset, b01QrInset))
	r.frame.qr.Resize(fyne.NewSize(innerW, innerH))
}

func (r *b01QrFrameRenderer) Refresh() {
	r.shadow.FillColor = b01QrShadowColor
	r.shadow.CornerRadius = b01QrRadius
	r.shadow.Refresh()
	r.bg.FillColor = TokenColor(Surface)
	r.bg.StrokeColor = TokenColor(BorderStrong)
	r.bg.StrokeWidth = b01QrBorderW
	r.bg.CornerRadius = b01QrRadius
	r.bg.Refresh()
	r.frame.qr.Refresh()
}

func (r *b01QrFrameRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01QrFrameRenderer) Destroy()                     {}

// ---------------- 提示行 ----------------

type b01TipRow struct {
	widget.BaseWidget

	icon *CyIcon
	text *canvas.Text

	rend *b01TipRowRenderer
}

func newB01TipRow() *b01TipRow {
	t := &b01TipRow{
		icon: NewCyIcon("info", b01TipIconSize, TokenColor(Primary)),
		text: canvas.NewText(b01TipText, TokenColor(Text2)),
	}
	t.text.TextSize = b01TipTextSize
	t.ExtendBaseWidget(t)
	return t
}

func (t *b01TipRow) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &b01TipRowRenderer{
		row:     t,
		objects: []fyne.CanvasObject{t.icon, t.text},
	}
	t.rend = r
	r.Refresh()
	return r
}

type b01TipRowRenderer struct {
	row     *b01TipRow
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01TipRowRenderer)(nil)

func (r *b01TipRowRenderer) metrics() (textM fyne.Size, contentW, contentH float32) {
	textM = b01MeasureText(r.row.text.Text, r.row.text.TextSize, false)
	contentW = b01TipIconSize + b01TipGap + textM.Width
	contentH = fyne.Max(b01TipIconSize, textM.Height)
	return
}

func (r *b01TipRowRenderer) MinSize() fyne.Size {
	_, w, h := r.metrics()
	return fyne.NewSize(w, h)
}

func (r *b01TipRowRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	textM, contentW, _ := r.metrics()
	x := b01CenterStart(w, contentW)
	r.row.icon.Move(fyne.NewPos(x, (h-b01TipIconSize)/2))
	r.row.icon.Resize(fyne.NewSize(b01TipIconSize, b01TipIconSize))
	x += b01TipIconSize + b01TipGap
	r.row.text.Move(fyne.NewPos(x, (h-textM.Height)/2))
	r.row.text.Resize(fyne.NewSize(textM.Width, textM.Height))
}

func (r *b01TipRowRenderer) Refresh() {
	r.row.icon.SetName("info")
	r.row.icon.SetColor(TokenColor(Primary))
	r.row.icon.SetSize(b01TipIconSize)
	r.row.text.Color = TokenColor(Text2)
	r.row.text.TextSize = b01TipTextSize
	r.row.text.Refresh()
}

func (r *b01TipRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01TipRowRenderer) Destroy()                     {}

// ---------------- 分隔线行（C06 ─ 文案 ─ C06） ----------------

type b01DividerRow struct {
	widget.BaseWidget

	left  *CyDivider
	text  *canvas.Text
	right *CyDivider

	rend *b01DividerRowRenderer
}

func newB01DividerRow() *b01DividerRow {
	d := &b01DividerRow{
		left:  NewCyDivider(false, 1),
		text:  canvas.NewText(b01DividerText, TokenColor(Text3)),
		right: NewCyDivider(false, 1),
	}
	d.text.TextSize = b01DividerTextSize
	d.text.TextStyle = fyne.TextStyle{Bold: true}
	d.ExtendBaseWidget(d)
	return d
}

func (d *b01DividerRow) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	r := &b01DividerRowRenderer{
		row:     d,
		objects: []fyne.CanvasObject{d.left, d.right, d.text},
	}
	d.rend = r
	r.Refresh()
	return r
}

type b01DividerRowRenderer struct {
	row     *b01DividerRow
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01DividerRowRenderer)(nil)

func (r *b01DividerRowRenderer) textSize() fyne.Size {
	return b01MeasureText(r.row.text.Text, r.row.text.TextSize, true)
}

func (r *b01DividerRowRenderer) MinSize() fyne.Size {
	tm := r.textSize()
	return fyne.NewSize(tm.Width+2*b01DividerGap, fyne.Max(tm.Height, 1))
}

func (r *b01DividerRowRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	tm := r.textSize()
	lineW := (w - tm.Width - 2*b01DividerGap) / 2
	if lineW < 0 {
		lineW = 0
	}
	lineY := (h - 1) / 2
	r.row.left.Move(fyne.NewPos(0, lineY))
	r.row.left.Resize(fyne.NewSize(lineW, 1))
	r.row.right.Move(fyne.NewPos(w-lineW, lineY))
	r.row.right.Resize(fyne.NewSize(lineW, 1))
	r.row.text.Move(fyne.NewPos(b01CenterStart(w, tm.Width), (h-tm.Height)/2))
	r.row.text.Resize(fyne.NewSize(tm.Width, tm.Height))
}

func (r *b01DividerRowRenderer) Refresh() {
	r.row.text.Color = TokenColor(Text3)
	r.row.text.TextSize = b01DividerTextSize
	r.row.text.TextStyle = fyne.TextStyle{Bold: true}
	r.row.text.Refresh()
	if r.row.left != nil {
		r.row.left.Refresh()
	}
	if r.row.right != nil {
		r.row.right.Refresh()
	}
}

func (r *b01DividerRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01DividerRowRenderer) Destroy()                     {}

// ---------------- 底栏 ----------------

type b01Footer struct {
	widget.BaseWidget

	text *canvas.Text

	rend *b01FooterRenderer
}

func newB01Footer() *b01Footer {
	f := &b01Footer{text: canvas.NewText(b01FooterText, TokenColor(Text3))}
	f.text.TextSize = b01FooterTextSize
	f.ExtendBaseWidget(f)
	return f
}

func (f *b01Footer) CreateRenderer() fyne.WidgetRenderer {
	f.ExtendBaseWidget(f)
	r := &b01FooterRenderer{
		footer: f,
		bg:     canvas.NewRectangle(TokenColor(Surface2)),
		border: canvas.NewRectangle(TokenColor(Border)),
	}
	r.objects = []fyne.CanvasObject{r.bg, r.border, f.text}
	f.rend = r
	r.Refresh()
	return r
}

type b01FooterRenderer struct {
	footer  *b01Footer
	bg      *canvas.Rectangle
	border  *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b01FooterRenderer)(nil)

func (r *b01FooterRenderer) metrics() fyne.Size {
	return b01MeasureText(r.footer.text.Text, r.footer.text.TextSize, false)
}

func (r *b01FooterRenderer) MinSize() fyne.Size {
	tm := r.metrics()
	return fyne.NewSize(tm.Width+2*b01FooterPadH, tm.Height+2*b01FooterPadV+1)
}

func (r *b01FooterRenderer) Layout(size fyne.Size) {
	w := float32(math.Max(float64(size.Width), 0))
	h := float32(math.Max(float64(size.Height), 0))
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	r.border.Move(fyne.NewPos(0, 0))
	r.border.Resize(fyne.NewSize(w, 1))
	tm := r.metrics()
	r.footer.text.Move(fyne.NewPos(b01CenterStart(w, tm.Width), 1+b01FooterPadV))
	r.footer.text.Resize(fyne.NewSize(tm.Width, tm.Height))
}

func (r *b01FooterRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface2)
	r.bg.Refresh()
	r.border.FillColor = TokenColor(Border)
	r.border.Refresh()
	r.footer.text.Color = TokenColor(Text3)
	r.footer.text.TextSize = b01FooterTextSize
	r.footer.text.Refresh()
}

func (r *b01FooterRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b01FooterRenderer) Destroy()                     {}

// ---------------- 内部工具 ----------------

func b01MeasureText(text string, size float32, bold bool) fyne.Size {
	return fyne.MeasureText(text, size, fyne.TextStyle{Bold: bold})
}

func b01CenterStart(containerW, contentW float32) float32 {
	if containerW <= contentW {
		return 0
	}
	return (containerW - contentW) / 2
}
