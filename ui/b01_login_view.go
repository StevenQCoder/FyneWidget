package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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

	b01TitleSize float32 = 19
	b01SubSize   float32 = 12
	b01SubGap    float32 = 5

	// 主体（.login-body：padding 16/26/18）。
	b01BodyPadTop    float32 = 16
	b01BodyPadBottom float32 = 18

	// 登录方式行（.login-method：gap 8；icon 19 primary；文字 15 粗；徽标 11 粗）。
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

	// 提示行（.login-qr-tip：gap 6；icon 15 primary；文字 12.5 text2）。
	b01TipIconSize float32 = 15
	b01TipTextSize float32 = 12.5
	b01TipGap      float32 = 6

	// 说明（.login-note：margin-top 9；11.5 text3）。
	b01NoteTextSize float32 = 11.5
	b01NoteGapTop   float32 = 9

	// 演示入口分隔线（.login-divider：margin 14/0/11；gap 10；11.5 粗 text3；左右 C06）。
	b01DividerTextSize  float32 = 11.5
	b01DividerGap       float32 = 10
	b01DividerMarginTop float32 = 14
	b01DividerMarginBot float32 = 11

	// 主按钮（.login-demo：通栏；C19 lg primary play — 高 54）。
	// 演示说明（.login-demo-tip：margin-top 8；11.5 text3）。
	b01DemoTipTextSize float32 = 11.5
	b01DemoTipGap      float32 = 8

	// 底栏（.login-foot：padding 10/20；surface2；上边 1px border；11 text3）。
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
