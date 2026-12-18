package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// C05 CyCard 卡片容器（规格 §5 C05 / 附录 A C05）。

const (
	// 卡片外框（规格 §1.3：圆角 12、描边 1px）。
	cyCardCornerRadius float32 = 12
	cyCardBorderWidth  float32 = 1

	// 卡头度量（规格 §5 C05 / §1.3 / 开发文档 §6）。
	cyCardIconSizeWide     float32 = 17
	cyCardIconSizeCompact  float32 = 15
	cyCardTitleSizeWide    float32 = 15
	cyCardTitleSizeCompact float32 = 14
	cyCardSubtitleSize     float32 = 12
	cyCardHeaderPadVWide   float32 = 12
	cyCardHeaderPadHWide   float32 = 14
	cyCardHeaderPadVSmall  float32 = 9
	cyCardHeaderPadHSmall  float32 = 12
	cyCardTitleSubGap      float32 = 3 // 标题与副标题行距 3px（规格 §1.3）
	cyCardIconTextGap      float32 = 6
	cyCardLeftToolsGap     float32 = 8
	cyCardMinTitleWidth    float32 = 48 // 标题最小可读宽度：窄列下标题优先，工具区收缩

	// 底栏度量（开发文档 §6：内边距 10×14）。
	cyCardFooterPadV float32 = 10
	cyCardFooterPadH float32 = 14

	// 强调卡顶线与阴影近似（规格 §1.5-5：低透明度偏移圆角矩形，无高斯模糊）。
	cyCardTopLineHeight float32 = 3
)

// 组件私有色值，均来自规格 §5 C05（强调描边 #c9dbfb、渐变 #f5f9ff→#fff）或
// 由主色派生的低透明度阴影近似色，集中声明，禁止散落硬编码。
var (
	cyCardEmphasizedBorder = color.NRGBA{R: 0xc9, G: 0xdb, B: 0xfb, A: 0xff}
	cyCardGradientStart    = color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff}
	cyCardGradientEnd      = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyCardShadowNear       = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0x14}
	cyCardShadowFar        = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0x0a}
)

// CyCardOptions 是 CyCard 的构造参数（字段与使用说明 §5.1 同名同类型）。
type CyCardOptions struct {
	Title          string
	Subtitle       string
	Icon           string
	HeaderTools    fyne.CanvasObject
	HeaderGradient bool
	Emphasized     bool
	Body           fyne.CanvasObject
	// Scrollable 为 Go 布尔零值：false 表示主体按原尺寸展开（不包 Scroll），
	// true 表示主体包入垂直 Scroll（规格 §5 默认 true 由调用方显式传入）。
	Scrollable    bool
	Footer        fyne.CanvasObject
	BodyMinHeight float32
}

// CyCard 是单屏看板的基本信息容器：统一卡头（图标 + 标题 + 副标题 + 工具区）、
// 主体与可选底栏；主体可按需内部滚动，Emphasized 变体用于当前操作焦点卡。
type CyCard struct {
	widget.BaseWidget

	title          string
	subtitle       string
	icon           string
	headerTools    fyne.CanvasObject
	headerGradient bool
	emphasized     bool
	body           fyne.CanvasObject
	scrollable     bool
	footer         fyne.CanvasObject
	bodyMinHeight  float32

	rend *cyCardRenderer
}

// NewCyCard 构造卡片容器。
func NewCyCard(o CyCardOptions) *CyCard {
	if o.BodyMinHeight < 0 {
		log.Printf("[C05] BodyMinHeight=%v < 0，按 0 处理", o.BodyMinHeight)
		o.BodyMinHeight = 0
	}
	c := &CyCard{
		title:          o.Title,
		subtitle:       o.Subtitle,
		icon:           o.Icon,
		headerTools:    o.HeaderTools,
		headerGradient: o.HeaderGradient,
		emphasized:     o.Emphasized,
		body:           o.Body,
		scrollable:     o.Scrollable,
		footer:         o.Footer,
		bodyMinHeight:  o.BodyMinHeight,
	}
	c.ExtendBaseWidget(c)
	return c
}

// SetTitle 更新卡片标题并刷新卡头（不重建卡片对象）。
func (c *CyCard) SetTitle(title string) {
	if c.title == title {
		return
	}
	c.title = title
	c.Refresh()
}

// SetSubtitle 更新卡片副标题并刷新卡头（不重建卡片对象）。
func (c *CyCard) SetSubtitle(subtitle string) {
	if c.subtitle == subtitle {
		return
	}
	c.subtitle = subtitle
	c.Refresh()
}

// SetHeaderTools 替换卡头右侧工具区；传 nil 表示无工具区（主体/其余区域不变）。
func (c *CyCard) SetHeaderTools(tools fyne.CanvasObject) {
	c.headerTools = tools
	if c.rend != nil {
		c.rend.headerTools = tools
		c.rend.rebuildObjects()
	}
	c.Refresh()
}

// SetBody 替换主体；Scrollable 时重建滚动容器并把滚动偏移重置为 (0,0)，
// 旧主体不再参与布局与绘制。
func (c *CyCard) SetBody(body fyne.CanvasObject) {
	c.body = body
	if c.rend != nil {
		c.rend.replaceBody(body)
	}
	c.Refresh()
}

// SetFooter 替换底栏；传 nil 隐藏底栏并回收其高度。
func (c *CyCard) SetFooter(footer fyne.CanvasObject) {
	c.footer = footer
	if c.rend != nil {
		c.rend.footer = footer
		c.rend.rebuildObjects()
	}
	c.Refresh()
}

// CreateRenderer 创建卡片渲染器（同一 CyCard 只创建一次子对象，Refresh 不重建）。
func (c *CyCard) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := newCyCardRenderer(c)
	c.rend = r
	// 首次创建渲染器即应用初始外观（描边/可见性/文字样式），无需等待外部 Refresh。
	r.Refresh()
	return r
}

// cyCardHasHeader 判定卡头是否可见：Title/Subtitle/Icon/HeaderTools 全空时不绘制卡头。
func (c *CyCard) cyCardHasHeader() bool {
	return c.title != "" || c.subtitle != "" || c.icon != "" || c.headerTools != nil
}

// cyCardNewScroll 按规格 §5 创建垂直滚动容器并设置最小高度。
func cyCardNewScroll(body fyne.CanvasObject, minHeight float32) *container.Scroll {
	content := body
	if content == nil {
		// Fyne Scroll 要求 Content 非 nil；空主体时使用零最小尺寸空容器。
		content = container.NewWithoutLayout()
	}
	if minHeight < 0 {
		minHeight = 0
	}
	scroll := container.NewVScroll(content)
	scroll.SetMinSize(fyne.NewSize(0, minHeight))
	return scroll
}

// cyCardTruncateText 单行省略截断：宽度不足时保留末尾省略号「…」。
func cyCardTruncateText(text string, size float32, style fyne.TextStyle, maxWidth float32) string {
	if text == "" {
		return ""
	}
	if maxWidth <= 0 {
		return ""
	}
	if fyne.MeasureText(text, size, style).Width <= maxWidth {
		return text
	}
	const ellipsis = "…"
	runes := []rune(text)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + ellipsis
		if fyne.MeasureText(cand, size, style).Width <= maxWidth {
			return cand
		}
	}
	if fyne.MeasureText(ellipsis, size, style).Width <= maxWidth {
		return ellipsis
	}
	return ""
}

// cyCardSetVisible 仅在可见性变化时调用 Show/Hide，避免无意义重绘。
func cyCardSetVisible(o fyne.CanvasObject, visible bool) {
	if o == nil {
		return
	}
	if visible {
		if !o.Visible() {
			o.Show()
		}
		return
	}
	if o.Visible() {
		o.Hide()
	}
}

// cyCardHeaderMetrics 汇总当前断点下的卡头度量，供 MinSize 与 Layout 共用。
type cyCardHeaderMetrics struct {
	hasHeader    bool
	compact      bool
	padH         float32
	padV         float32
	iconSize     float32
	titleSize    float32
	titleH       float32
	subtitleSize float32
	subtitleH    float32
	showSubtitle bool
	leftTextH    float32
	contentH     float32
	toolsW       float32
	toolsH       float32
	minWidth     float32
}

func (r *cyCardRenderer) headerMetrics() cyCardHeaderMetrics {
	c := r.card
	var m cyCardHeaderMetrics
	m.hasHeader = c.cyCardHasHeader()
	if !m.hasHeader {
		return m
	}
	m.compact = cyIsCompact()
	m.padH = cyCardHeaderPadHWide
	m.padV = cyCardHeaderPadVWide
	m.iconSize = cyCardIconSizeWide
	m.titleSize = cyCardTitleSizeWide
	if m.compact {
		m.padH = cyCardHeaderPadHSmall
		m.padV = cyCardHeaderPadVSmall
		m.iconSize = cyCardIconSizeCompact
		m.titleSize = cyCardTitleSizeCompact
	}
	m.subtitleSize = cyCardSubtitleSize
	m.showSubtitle = c.subtitle != "" && !m.compact

	titleStyle := fyne.TextStyle{Bold: true}
	subStyle := fyne.TextStyle{}
	titleW := float32(0)
	if c.title != "" {
		sz := fyne.MeasureText(c.title, m.titleSize, titleStyle)
		titleW = sz.Width
		m.titleH = sz.Height
	}
	subW := float32(0)
	if m.showSubtitle {
		sz := fyne.MeasureText(c.subtitle, m.subtitleSize, subStyle)
		subW = sz.Width
		m.subtitleH = sz.Height
	}
	m.leftTextH = m.titleH + m.subtitleH
	if c.title != "" && m.showSubtitle {
		m.leftTextH += cyCardTitleSubGap
	}

	if c.headerTools != nil {
		ts := c.headerTools.MinSize()
		m.toolsW = ts.Width
		m.toolsH = ts.Height
	}

	leftTextH := m.leftTextH
	if leftTextH < m.toolsH {
		leftTextH = m.toolsH
	}
	leftTextH = fyne.Max(leftTextH, 0)
	m.contentH = leftTextH
	if c.icon != "" && m.iconSize > m.contentH {
		m.contentH = m.iconSize
	}

	maxTextW := titleW
	if subW > maxTextW {
		maxTextW = subW
	}
	leftContentW := float32(0)
	if c.icon != "" {
		leftContentW = m.iconSize
		if maxTextW > 0 {
			leftContentW += cyCardIconTextGap
		}
	}
	leftContentW += maxTextW
	m.minWidth = m.padH*2 + leftContentW
	if c.headerTools != nil {
		if leftContentW > 0 {
			m.minWidth += cyCardLeftToolsGap
		}
		m.minWidth += m.toolsW
	}
	return m
}

type cyCardRenderer struct {
	card *CyCard

	shadowFar    *canvas.Rectangle
	shadowNear   *canvas.Rectangle
	frame        *canvas.Rectangle
	headerBg     *canvas.Rectangle
	headerGrad   *canvas.LinearGradient
	footerBg     *canvas.Rectangle
	topAccent    *canvas.Rectangle
	headerLine   *canvas.Rectangle
	footerLine   *canvas.Rectangle
	icon         *CyIcon
	titleText    *canvas.Text
	subtitleText *canvas.Text

	headerTools fyne.CanvasObject
	scroll      *container.Scroll
	body        fyne.CanvasObject
	footer      fyne.CanvasObject

	objects []fyne.CanvasObject

	// 最近一次布局计算出的区域尺寸（供同包测试断言）。
	headerBlockHeight float32
	headerDividerH    float32
	bodyTop           float32
	bodyHeight        float32
	footerBlockHeight float32
	footerTop         float32
}

func newCyCardRenderer(c *CyCard) *cyCardRenderer {
	r := &cyCardRenderer{card: c}

	r.shadowFar = canvas.NewRectangle(cyCardShadowFar)
	r.shadowFar.CornerRadius = cyCardCornerRadius
	r.shadowFar.Hide()
	r.shadowNear = canvas.NewRectangle(cyCardShadowNear)
	r.shadowNear.CornerRadius = cyCardCornerRadius
	r.shadowNear.Hide()

	r.frame = canvas.NewRectangle(TokenColor(Surface))
	r.frame.CornerRadius = cyCardCornerRadius
	r.frame.StrokeWidth = cyCardBorderWidth
	r.frame.StrokeColor = TokenColor(Border)

	r.headerBg = canvas.NewRectangle(TokenColor(Surface))
	r.headerBg.CornerRadius = cyCardCornerRadius
	r.headerGrad = canvas.NewLinearGradient(cyCardGradientStart, cyCardGradientEnd, 0)
	r.footerBg = canvas.NewRectangle(TokenColor(Surface2))
	r.topAccent = canvas.NewRectangle(TokenColor(PrimarySoft))
	r.topAccent.CornerRadius = 2
	r.topAccent.Hide()
	r.headerLine = canvas.NewRectangle(TokenColor(Border))
	r.footerLine = canvas.NewRectangle(TokenColor(Border))

	if c.icon != "" {
		r.icon = NewCyIcon(c.icon, cyCardIconSizeWide, TokenColor(Primary))
	}
	r.titleText = canvas.NewText(c.title, TokenColor(Text))
	r.titleText.TextSize = cyCardTitleSizeWide
	r.titleText.TextStyle = fyne.TextStyle{Bold: true}
	r.subtitleText = canvas.NewText(c.subtitle, TokenColor(Text3))
	r.subtitleText.TextSize = cyCardSubtitleSize

	r.headerTools = c.headerTools
	r.body = c.body
	if c.scrollable {
		r.scroll = cyCardNewScroll(c.body, c.bodyMinHeight)
	}
	r.footer = c.footer

	r.rebuildObjects()
	return r
}

// replaceBody 替换主体并刷新对象列表；滚动模式下重建 Scroll，滚动偏移归零。
func (r *cyCardRenderer) replaceBody(body fyne.CanvasObject) {
	r.body = body
	if r.card.scrollable {
		r.scroll = cyCardNewScroll(body, r.card.bodyMinHeight)
	}
	r.rebuildObjects()
}

// rebuildObjects 重新组装顶层绘制对象列表（顺序即层级，后绘制者在上）。
// 仅在构造与 Set* 替换区域时调用，Refresh/Layout 不重建子对象。
func (r *cyCardRenderer) rebuildObjects() {
	objs := []fyne.CanvasObject{
		r.shadowFar,
		r.shadowNear,
		r.frame,
		r.headerBg,
		r.headerGrad,
		r.footerBg,
		r.topAccent,
		r.headerLine,
		r.footerLine,
	}
	if r.icon != nil {
		objs = append(objs, r.icon)
	}
	objs = append(objs, r.titleText, r.subtitleText)
	if r.headerTools != nil {
		objs = append(objs, r.headerTools)
	}
	if r.card.scrollable {
		if r.scroll != nil {
			objs = append(objs, r.scroll)
		}
	} else if r.body != nil {
		objs = append(objs, r.body)
	}
	if r.footer != nil {
		objs = append(objs, r.footer)
	}
	r.objects = objs
}

func (r *cyCardRenderer) Layout(size fyne.Size) {
	c := r.card
	w := fyne.Max(size.Width, 0)
	h := fyne.Max(size.Height, 0)

	r.frame.Move(fyne.NewPos(0, 0))
	r.frame.Resize(fyne.NewSize(w, h))

	if c.emphasized {
		r.shadowFar.Move(fyne.NewPos(2, 3))
		r.shadowFar.Resize(fyne.NewSize(w, h))
		r.shadowNear.Move(fyne.NewPos(1, 2))
		r.shadowNear.Resize(fyne.NewSize(w, h))
	} else {
		r.shadowFar.Move(fyne.NewPos(0, 0))
		r.shadowFar.Resize(fyne.NewSize(0, 0))
		r.shadowNear.Move(fyne.NewPos(0, 0))
		r.shadowNear.Resize(fyne.NewSize(0, 0))
	}

	m := r.headerMetrics()
	r.headerBlockHeight = 0
	r.headerDividerH = 0
	if m.hasHeader {
		cyCardSetVisible(r.headerLine, true)
		if c.headerGradient {
			cyCardSetVisible(r.headerBg, false)
			cyCardSetVisible(r.headerGrad, true)
		} else {
			cyCardSetVisible(r.headerBg, true)
			cyCardSetVisible(r.headerGrad, false)
		}
		if r.icon != nil {
			if c.icon != "" {
				r.icon.SetSize(m.iconSize)
				cyCardSetVisible(r.icon, true)
			} else {
				cyCardSetVisible(r.icon, false)
			}
		}
		cyCardSetVisible(r.titleText, c.title != "")
		if c.title != "" {
			r.titleText.TextSize = m.titleSize
		}
		cyCardSetVisible(r.subtitleText, m.showSubtitle)
		if m.showSubtitle {
			r.subtitleText.TextSize = m.subtitleSize
		}
		if r.headerTools != nil {
			cyCardSetVisible(r.headerTools, true)
		}
		r.headerBlockHeight = m.contentH + 2*m.padV
		r.headerDividerH = 1
		innerW := fyne.Max(w-2, 0)
		headerBgSize := fyne.NewSize(innerW, fyne.Max(r.headerBlockHeight-1, 0))
		r.headerBg.Move(fyne.NewPos(1, 1))
		r.headerBg.Resize(headerBgSize)
		r.headerGrad.Move(fyne.NewPos(1, 1))
		r.headerGrad.Resize(headerBgSize)
		r.headerLine.Move(fyne.NewPos(1, r.headerBlockHeight))
		r.headerLine.Resize(fyne.NewSize(innerW, cyCardBorderWidth))

		// 标题优先：先算标题起点（含图标偏移），为标题保留最小可读宽度，工具区在剩余空间内分配（可收缩）。
		textX := m.padH
		if r.icon != nil && c.icon != "" {
			iconY := m.padV + (m.contentH-m.iconSize)/2
			r.icon.Move(fyne.NewPos(m.padH, iconY))
			r.icon.Resize(fyne.NewSize(m.iconSize, m.iconSize))
			textX += m.iconSize + cyCardIconTextGap
		}

		toolsW := float32(0)
		toolsH := float32(0)
		if c.headerTools != nil {
			tm := c.headerTools.MinSize()
			toolsH = fyne.Min(tm.Height, m.contentH)
			// 工具区最多占用到「标题最小宽」为止的剩余宽度，标题优先，减少窄列截断。
			maxToolsW := w - m.padH - (textX + cyCardMinTitleWidth) - cyCardLeftToolsGap
			if maxToolsW < 0 {
				maxToolsW = 0
			}
			toolsW = fyne.Min(tm.Width, maxToolsW)
		}
		toolsX := w - m.padH - toolsW
		leftLimit := w - m.padH
		if c.headerTools != nil {
			leftLimit = toolsX - cyCardLeftToolsGap
			if leftLimit < m.padH {
				leftLimit = m.padH
			}
		}
		textW := fyne.Max(leftLimit-textX, 0)

		y0 := m.padV + (m.contentH-m.leftTextH)/2
		titleStyle := r.titleText.TextStyle
		if c.title != "" {
			if textW > 0 {
				r.titleText.Text = cyCardTruncateText(c.title, m.titleSize, titleStyle, textW)
			} else {
				r.titleText.Text = c.title
			}
			r.titleText.Move(fyne.NewPos(textX, y0))
			r.titleText.Resize(fyne.NewSize(textW, m.titleH))
		}
		if m.showSubtitle {
			subY := y0 + m.titleH
			if c.title != "" {
				subY += cyCardTitleSubGap
			}
			if textW > 0 {
				r.subtitleText.Text = cyCardTruncateText(c.subtitle, m.subtitleSize, fyne.TextStyle{}, textW)
			} else {
				r.subtitleText.Text = c.subtitle
			}
			r.subtitleText.Move(fyne.NewPos(textX, subY))
			r.subtitleText.Resize(fyne.NewSize(textW, m.subtitleH))
		}
		if r.headerTools != nil {
			ty := m.padV + (m.contentH-toolsH)/2
			r.headerTools.Move(fyne.NewPos(toolsX, ty))
			r.headerTools.Resize(fyne.NewSize(toolsW, toolsH))
		}
	} else {
		cyCardSetVisible(r.headerBg, false)
		cyCardSetVisible(r.headerGrad, false)
		cyCardSetVisible(r.headerLine, false)
		cyCardSetVisible(r.titleText, false)
		cyCardSetVisible(r.subtitleText, false)
		if r.icon != nil {
			cyCardSetVisible(r.icon, false)
		}
		if r.headerTools != nil {
			cyCardSetVisible(r.headerTools, false)
		}
	}
	if c.emphasized {
		r.topAccent.Move(fyne.NewPos(1, 1))
		r.topAccent.Resize(fyne.NewSize(fyne.Max(w-2, 0), cyCardTopLineHeight))
	}

	r.footerBlockHeight = 0
	r.footerTop = h
	if c.footer != nil {
		cyCardSetVisible(r.footerBg, true)
		cyCardSetVisible(r.footerLine, true)
		if r.footer != nil {
			cyCardSetVisible(r.footer, true)
		}
		fm := c.footer.MinSize()
		r.footerBlockHeight = fm.Height + 2*cyCardFooterPadV
		r.footerTop = h - r.footerBlockHeight
		r.footerLine.Move(fyne.NewPos(1, r.footerTop-cyCardBorderWidth))
		r.footerLine.Resize(fyne.NewSize(fyne.Max(w-2, 0), cyCardBorderWidth))
		r.footerBg.Move(fyne.NewPos(1, r.footerTop))
		r.footerBg.Resize(fyne.NewSize(fyne.Max(w-2, 0), r.footerBlockHeight))

		fw := fyne.Max(w-2*cyCardFooterPadH, 0)
		fh := fyne.Max(fm.Height, 0)
		c.footer.Move(fyne.NewPos(cyCardFooterPadH, r.footerTop+cyCardFooterPadV))
		c.footer.Resize(fyne.NewSize(fw, fh))
	} else {
		cyCardSetVisible(r.footerBg, false)
		cyCardSetVisible(r.footerLine, false)
	}

	r.bodyTop = r.headerBlockHeight + r.headerDividerH
	bodyEnd := h - r.footerBlockHeight
	if c.footer != nil {
		bodyEnd -= cyCardBorderWidth
	}
	r.bodyHeight = fyne.Max(bodyEnd-r.bodyTop, 0)
	bodyW := w

	if c.scrollable {
		if r.scroll != nil {
			r.scroll.Move(fyne.NewPos(0, r.bodyTop))
			r.scroll.Resize(fyne.NewSize(bodyW, r.bodyHeight))
		}
	} else if r.body != nil {
		r.body.Move(fyne.NewPos(0, r.bodyTop))
		r.body.Resize(fyne.NewSize(bodyW, r.bodyHeight))
	}
}

func (r *cyCardRenderer) MinSize() fyne.Size {
	m := r.headerMetrics()
	height := float32(0)
	width := float32(0)
	if m.hasHeader {
		height += m.contentH + 2*m.padV
		height += cyCardBorderWidth // 卡头下分隔线
		width = m.minWidth
	}

	bodyMin := r.bodyMinSize()
	height += bodyMin.Height
	width = fyne.Max(width, bodyMin.Width)

	if r.card.footer != nil {
		fm := r.card.footer.MinSize()
		height += fm.Height + 2*cyCardFooterPadV
		height += cyCardBorderWidth // 底栏上分隔线
		width = fyne.Max(width, fm.Width+2*cyCardFooterPadH)
	}
	return fyne.NewSize(width, height)
}

func (r *cyCardRenderer) bodyMinSize() fyne.Size {
	if r.card.scrollable {
		var m fyne.Size
		if r.scroll != nil {
			m = r.scroll.MinSize()
		}
		if m.Height < r.card.bodyMinHeight {
			m.Height = r.card.bodyMinHeight
		}
		return m
	}
	var m fyne.Size
	if r.body != nil {
		m = r.body.MinSize()
	}
	if m.Height < r.card.bodyMinHeight {
		m.Height = r.card.bodyMinHeight
	}
	return m
}

func (r *cyCardRenderer) Refresh() {
	c := r.card
	m := r.headerMetrics()

	// 颜色每次 Refresh 从当前主题令牌读取（主题切换后即时生效）。
	r.frame.FillColor = TokenColor(Surface)
	r.frame.StrokeColor = TokenColor(Border)
	r.frame.StrokeWidth = cyCardBorderWidth
	r.frame.CornerRadius = cyCardCornerRadius
	if c.emphasized {
		r.frame.StrokeColor = cyCardEmphasizedBorder
		r.shadowNear.Show()
		r.shadowFar.Show()
		r.topAccent.Show()
	} else {
		r.shadowNear.Hide()
		r.shadowFar.Hide()
		r.topAccent.Hide()
	}
	r.shadowNear.FillColor = cyCardShadowNear
	r.shadowNear.CornerRadius = cyCardCornerRadius
	r.shadowFar.FillColor = cyCardShadowFar
	r.shadowFar.CornerRadius = cyCardCornerRadius
	r.topAccent.FillColor = TokenColor(PrimarySoft)

	r.headerBg.FillColor = TokenColor(Surface)
	r.headerGrad.StartColor = cyCardGradientStart
	r.headerGrad.EndColor = cyCardGradientEnd
	r.footerBg.FillColor = TokenColor(Surface2)
	r.headerLine.FillColor = TokenColor(Border)
	r.footerLine.FillColor = TokenColor(Border)

	if m.hasHeader {
		if c.headerGradient {
			r.headerBg.Hide()
			r.headerGrad.Show()
		} else {
			r.headerBg.Show()
			r.headerGrad.Hide()
		}
		r.headerLine.Show()
	} else {
		r.headerBg.Hide()
		r.headerGrad.Hide()
		r.headerLine.Hide()
	}

	titleVisible := m.hasHeader && c.title != ""
	if titleVisible {
		r.titleText.Text = c.title
		r.titleText.TextSize = m.titleSize
		r.titleText.TextStyle = fyne.TextStyle{Bold: true}
		r.titleText.Color = TokenColor(Text)
		r.titleText.Show()
	} else {
		r.titleText.Text = c.title
		r.titleText.TextSize = m.titleSize
		r.titleText.Hide()
	}

	subVisible := m.hasHeader && m.showSubtitle
	if subVisible {
		r.subtitleText.Text = c.subtitle
		r.subtitleText.TextSize = m.subtitleSize
		r.subtitleText.Color = TokenColor(Text3)
		r.subtitleText.Show()
	} else {
		r.subtitleText.Text = c.subtitle
		r.subtitleText.TextSize = m.subtitleSize
		r.subtitleText.Hide()
	}

	if r.icon != nil {
		r.icon.SetColor(TokenColor(Primary))
		r.icon.SetSize(m.iconSize)
		if m.hasHeader && c.icon != "" {
			r.icon.Show()
		} else {
			r.icon.Hide()
		}
	}

	if r.headerTools != nil {
		if m.hasHeader {
			r.headerTools.Show()
		} else {
			r.headerTools.Hide()
		}
	}

	if c.footer != nil {
		r.footerBg.Show()
		r.footerLine.Show()
		if r.footer != nil {
			r.footer.Show()
		}
	} else {
		r.footerBg.Hide()
		r.footerLine.Hide()
	}

	// 布局会根据当前断点与尺寸重新计算文本截断与各区域位置。
	r.Layout(c.Size())

	// 触发底层画布刷新，但不重建子对象。
	for _, o := range r.objects {
		if o != nil {
			canvas.Refresh(o)
		}
	}
}

func (r *cyCardRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyCardRenderer) Destroy() {}
