package ui

import (
	"image/color"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type cyCalendarMetrics struct {
	width      float32
	totalH     float32
	compact    bool
	headerH    float32
	navH       float32
	weekH      float32
	footerTop  float32
	footerH    float32
	btnSize    float32
	cellH      float32
	gap        float32
	colW       float32
	titleH     float32
	subtitleH  float32
	closeX     float32
	closeY     float32
	gridTopY   float32
	navTopY    float32
	weekTopY   float32
	footerBtnH float32
}

type cyCalendarPickerRenderer struct {
	picker *CyCalendarPicker

	bg         *canvas.Rectangle
	frame      *canvas.Rectangle
	headerGrad *canvas.LinearGradient
	headerLine *canvas.Rectangle
	footerBg   *canvas.Rectangle
	footerLine *canvas.Rectangle

	titleText    *canvas.Text
	subtitleText *canvas.Text
	monthText    *canvas.Text
	closeX       *cyCalCloseBtn
	prevBtn      *cyNavBtn
	nextBtn      *cyNavBtn
	weekTexts    [cyCalWeekCount]*canvas.Text
	cells        []*cyDayCell

	todayBtn *CyButton
	clearBtn *CyButton
	closeBtn *CyButton

	objects []fyne.CanvasObject
	metrics cyCalendarMetrics
}

var _ fyne.WidgetRenderer = (*cyCalendarPickerRenderer)(nil)

func cyCalFooterButtonOptions() cyButtonSizeSpec {
	spec := cyButtonSizeSpecs["md"]
	spec.height = cyCalFooterBtnH
	spec.font = cyCalFooterFont
	spec.radius = cyCalFooterRadius
	return spec
}

// cyCalNewFooterButton 用 C19 CyButton 创建底栏按钮并应用规格 §5 C34 的 48 高 / 14.5 字号。
func cyCalNewFooterButton(o CyButtonOptions) *CyButton {
	b := NewCyButton(o)
	b.spec = cyCalFooterButtonOptions()
	b.radius = cyCalFooterRadius
	return b
}

func newCyCalendarPickerRenderer(p *CyCalendarPicker) *cyCalendarPickerRenderer {
	r := &cyCalendarPickerRenderer{picker: p}

	r.bg = canvas.NewRectangle(TokenColor(Surface))
	r.bg.CornerRadius = cyCalRadius
	r.frame = canvas.NewRectangle(color.Transparent)
	r.frame.CornerRadius = cyCalRadius
	r.frame.StrokeColor = TokenColor(Border)
	r.frame.StrokeWidth = cyCalBorderW
	r.headerGrad = canvas.NewLinearGradient(cyCalHeaderGradTop, cyCalHeaderGradEnd, 0)
	r.headerLine = canvas.NewRectangle(TokenColor(Border))
	r.footerBg = canvas.NewRectangle(TokenColor(Surface2))
	r.footerLine = canvas.NewRectangle(TokenColor(Border))

	r.titleText = canvas.NewText(p.title, TokenColor(Text))
	r.titleText.TextSize = cyCalTitleSize
	r.titleText.TextStyle = fyne.TextStyle{Bold: true}
	r.subtitleText = canvas.NewText(p.subtitle, TokenColor(Text3))
	r.subtitleText.TextSize = cyCalSubtitleSize
	if p.subtitle == "" {
		r.subtitleText.Hide()
	}
	r.monthText = canvas.NewText("", TokenColor(Text))
	r.monthText.TextSize = cyCalMonthSize
	r.monthText.TextStyle = fyne.TextStyle{Bold: true}

	r.closeX = newCyCalCloseBtn(func() {
		if p.onClose != nil {
			p.onClose()
		}
	})
	r.prevBtn = newCyNavBtn("left", cyCalNavBtnWide, func() { p.stepMonth(-1) })
	r.nextBtn = newCyNavBtn("right", cyCalNavBtnWide, func() { p.stepMonth(1) })

	weekLabels := cyWeekdayLabels()
	for i := range r.weekTexts {
		t := canvas.NewText(weekLabels[i], TokenColor(Text3))
		t.TextSize = cyCalWeekFont
		t.TextStyle = fyne.TextStyle{Bold: true}
		r.weekTexts[i] = t
	}

	r.todayBtn = cyCalNewFooterButton(CyButtonOptions{Text: cyTr("calendar.today"), Icon: "calendar", Kind: "ghost", Size: "md"})
	r.todayBtn.onTapped = func() {
		if p.onSelect != nil {
			p.onSelect(p.today)
		}
	}
	if p.clearable {
		r.clearBtn = cyCalNewFooterButton(CyButtonOptions{Text: cyTr("calendar.clear"), Kind: "ghost", Size: "md"})
		r.clearBtn.onTapped = func() {
			if p.onClear != nil {
				p.onClear()
			}
		}
	}
	r.closeBtn = cyCalNewFooterButton(CyButtonOptions{Text: cyTr("common.close"), Kind: "primary", Size: "md"})
	r.closeBtn.onTapped = func() {
		if p.onClose != nil {
			p.onClose()
		}
	}
	return r
}

// rebuildCells 按当前 viewYear/viewMonth 重建 42 格日期（含跨月格，周一为首列）。
func (r *cyCalendarPickerRenderer) rebuildCells() {
	p := r.picker
	first := time.Date(p.viewYear, time.Month(p.viewMonth+1), 1, 0, 0, 0, 0, time.Local)
	offset := (int(first.Weekday()) + 6) % 7
	start := first.AddDate(0, 0, -offset)
	cells := make([]*cyDayCell, 0, cyCalCellCount)
	for i := 0; i < cyCalCellCount; i++ {
		d := start.AddDate(0, 0, i)
		date := d.Format("2006-01-02")
		other := d.Year() != p.viewYear || int(d.Month())-1 != p.viewMonth
		cell := newCyDayCell(cyDayCellData{
			Date:     date,
			Day:      d.Day(),
			Other:    other,
			Today:    date == p.today,
			Selected: date == p.selected,
		}, func() {
			if p.onSelect != nil {
				p.onSelect(date)
			}
		})
		cells = append(cells, cell)
	}
	r.cells = cells
}

func (r *cyCalendarPickerRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 16+len(r.cells))
	objs = append(objs, r.bg, r.headerGrad, r.headerLine, r.footerBg, r.footerLine)
	for i := range r.weekTexts {
		objs = append(objs, r.weekTexts[i])
	}
	objs = append(objs, r.titleText, r.subtitleText, r.monthText, r.closeX, r.prevBtn, r.nextBtn)
	for _, c := range r.cells {
		objs = append(objs, c)
	}
	objs = append(objs, r.todayBtn)
	if r.clearBtn != nil {
		objs = append(objs, r.clearBtn)
	}
	objs = append(objs, r.closeBtn, r.frame)
	r.objects = objs
}

func (r *cyCalendarPickerRenderer) computeMetrics() cyCalendarMetrics {
	p := r.picker
	m := cyCalendarMetrics{
		width:   p.width,
		compact: cyIsCompact(),
	}
	titleStyle := fyne.TextStyle{Bold: true}
	if p.title != "" {
		m.titleH = fyne.MeasureText(p.title, cyCalTitleSize, titleStyle).Height
	}
	subStyle := fyne.TextStyle{}
	contentH := m.titleH
	if p.subtitle != "" {
		m.subtitleH = fyne.MeasureText(p.subtitle, cyCalSubtitleSize, subStyle).Height
		contentH += cyCalSubtitleGap + m.subtitleH
	}
	if contentH < cyCalCloseBtnSize {
		contentH = cyCalCloseBtnSize
	}
	m.headerH = cyCalHeaderPadTop + contentH + cyCalHeaderPadBot

	m.btnSize = cyCalNavBtnWide
	m.cellH = cyCalCellHWide
	m.gap = cyCalGridGapWide
	if m.compact {
		m.btnSize = cyCalNavBtnCmp
		m.cellH = cyCalCellHCmp
		m.gap = cyCalGridGapCmp
	}
	m.navH = cyCalNavPadTop + m.btnSize + cyCalNavPadBot
	m.weekH = cyCalWeekPadTop + cyCalWeekHeight + cyCalWeekPadBot

	innerW := m.width - 2*cyCalGridPadH
	m.colW = (innerW - float32(cyCalWeekCount-1)*m.gap) / float32(cyCalWeekCount)

	m.closeX = m.width - cyCalHeaderPadH - cyCalCloseBtnSize
	m.closeY = cyCalHeaderPadTop + (contentH-cyCalCloseBtnSize)/2

	m.navTopY = m.headerH
	m.weekTopY = m.headerH + m.navH
	m.gridTopY = m.weekTopY + m.weekH + cyCalGridPadTop
	gridH := float32(6)*m.cellH + float32(5)*m.gap
	m.footerTop = m.gridTopY + gridH + cyCalGridPadBot
	m.footerH = cyCalBorderW + cyCalFooterPadV + cyCalFooterBtnH + cyCalFooterPadV
	m.footerBtnH = cyCalFooterBtnH
	m.totalH = m.footerTop + m.footerH
	return m
}

func (r *cyCalendarPickerRenderer) MinSize() fyne.Size {
	m := r.computeMetrics()
	return fyne.NewSize(m.width, m.totalH)
}

func (r *cyCalendarPickerRenderer) Layout(size fyne.Size) {
	p := r.picker
	m := r.computeMetrics()
	r.metrics = m
	w := m.width
	h := m.totalH

	// 卡片底与描边
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	r.frame.Move(fyne.NewPos(0, 0))
	r.frame.Resize(fyne.NewSize(w, h))

	// 头部渐变（#f5f9ff → #fff）与下分隔线
	gradH := m.headerH - cyCalBorderW - 1
	if gradH < 0 {
		gradH = 0
	}
	r.headerGrad.Move(fyne.NewPos(1, 1))
	r.headerGrad.Resize(fyne.NewSize(fyne.Max(w-2, 0), gradH))
	r.headerLine.Move(fyne.NewPos(1, m.headerH-1))
	r.headerLine.Resize(fyne.NewSize(fyne.Max(w-2, 0), 1))

	// 头部文字与关闭 X
	titleStyle := fyne.TextStyle{Bold: true}
	textLimit := m.closeX - 8
	if textLimit < cyCalHeaderPadH {
		textLimit = cyCalHeaderPadH
	}
	titleText := p.title
	if maxW := textLimit - cyCalHeaderPadH; maxW > 0 {
		titleText = cyCalendarTruncate(p.title, cyCalTitleSize, titleStyle, maxW)
	}
	r.titleText.Text = titleText
	r.titleText.Move(fyne.NewPos(cyCalHeaderPadH, cyCalHeaderPadTop))
	if p.subtitle != "" {
		subY := cyCalHeaderPadTop + m.titleH
		if m.titleH > 0 {
			subY += cyCalSubtitleGap
		}
		subText := p.subtitle
		if maxW := textLimit - cyCalHeaderPadH; maxW > 0 {
			subText = cyCalendarTruncate(p.subtitle, cyCalSubtitleSize, fyne.TextStyle{}, maxW)
		}
		r.subtitleText.Text = subText
		r.subtitleText.Move(fyne.NewPos(cyCalHeaderPadH, subY))
	}
	r.closeX.Move(fyne.NewPos(m.closeX, m.closeY))
	r.closeX.Resize(fyne.NewSize(cyCalCloseBtnSize, cyCalCloseBtnSize))

	// 月份导航
	navY := m.navTopY + cyCalNavPadTop
	r.prevBtn.Resize(fyne.NewSize(m.btnSize, m.btnSize))
	r.prevBtn.Move(fyne.NewPos(cyCalGridPadH, navY))
	r.nextBtn.Resize(fyne.NewSize(m.btnSize, m.btnSize))
	r.nextBtn.Move(fyne.NewPos(w-cyCalGridPadH-m.btnSize, navY))
	r.monthText.Text = cyTrMonth(p.viewYear, p.viewMonth)
	monthM := fyne.MeasureText(r.monthText.Text, cyCalMonthSize, fyne.TextStyle{Bold: true})
	r.monthText.Move(fyne.NewPos((w-monthM.Width)/2, navY+(m.btnSize-monthM.Height)/2))

	// 星期头（一 二 三 四 五 六 日；六日 blocked 红）
	weekTextY := m.weekTopY + cyCalWeekPadTop
	weekLabels := cyWeekdayLabels()
	for i := range r.weekTexts {
		label := weekLabels[i]
		tw := fyne.MeasureText(label, cyCalWeekFont, fyne.TextStyle{Bold: true})
		colX := cyCalGridPadH + float32(i)*(m.colW+m.gap)
		r.weekTexts[i].Text = label
		r.weekTexts[i].Move(fyne.NewPos(colX+(m.colW-tw.Width)/2, weekTextY+(cyCalWeekHeight-tw.Height)/2))
		if i >= 5 {
			r.weekTexts[i].Color = TokenColor(StatusBlocked)
		} else {
			r.weekTexts[i].Color = TokenColor(Text3)
		}
	}

	// 42 格日期矩阵（7 列 × 6 行）
	for i, cell := range r.cells {
		row := i / cyCalWeekCount
		col := i % cyCalWeekCount
		x := cyCalGridPadH + float32(col)*(m.colW+m.gap)
		y := m.gridTopY + float32(row)*(m.cellH+m.gap)
		cell.Move(fyne.NewPos(x, y))
		cell.Resize(fyne.NewSize(m.colW, m.cellH))
	}

	// 底栏
	r.footerBg.Move(fyne.NewPos(1, m.footerTop+1))
	r.footerBg.Resize(fyne.NewSize(fyne.Max(w-2, 0), fyne.Max(h-(m.footerTop+1), 0)))
	r.footerLine.Move(fyne.NewPos(1, m.footerTop))
	r.footerLine.Resize(fyne.NewSize(fyne.Max(w-2, 0), cyCalBorderW))

	buttons := []*CyButton{r.todayBtn}
	if r.clearBtn != nil {
		buttons = append(buttons, r.clearBtn)
	}
	buttons = append(buttons, r.closeBtn)
	n := float32(len(buttons))
	footerBtnY := m.footerTop + cyCalBorderW + cyCalFooterPadV
	availW := w - 2*cyCalFooterPadH - (n-1)*cyCalFooterGap
	btnW := availW / n
	for i, b := range buttons {
		if b == nil {
			continue
		}
		b.Move(fyne.NewPos(cyCalFooterPadH+float32(i)*(btnW+cyCalFooterGap), footerBtnY))
		b.Resize(fyne.NewSize(btnW, m.footerBtnH))
	}
}

func (r *cyCalendarPickerRenderer) Refresh() {
	p := r.picker

	r.bg.FillColor = TokenColor(Surface)
	r.bg.CornerRadius = cyCalRadius
	r.frame.FillColor = color.Transparent
	r.frame.StrokeColor = TokenColor(Border)
	r.frame.StrokeWidth = cyCalBorderW
	r.frame.CornerRadius = cyCalRadius
	r.headerGrad.StartColor = cyCalHeaderGradTop
	r.headerGrad.EndColor = cyCalHeaderGradEnd
	r.headerLine.FillColor = TokenColor(Border)
	r.footerBg.FillColor = TokenColor(Surface2)
	r.footerLine.FillColor = TokenColor(Border)

	r.titleText.Text = p.title
	r.titleText.TextSize = cyCalTitleSize
	r.titleText.TextStyle = fyne.TextStyle{Bold: true}
	r.titleText.Color = TokenColor(Text)
	r.subtitleText.Text = p.subtitle
	r.subtitleText.TextSize = cyCalSubtitleSize
	r.subtitleText.Color = TokenColor(Text3)
	if p.subtitle == "" {
		r.subtitleText.Hide()
	} else {
		r.subtitleText.Show()
	}
	r.monthText.Text = cyTrMonth(p.viewYear, p.viewMonth)
	r.monthText.TextSize = cyCalMonthSize
	r.monthText.TextStyle = fyne.TextStyle{Bold: true}
	r.monthText.Color = TokenColor(Text)

	for i := range r.weekTexts {
		r.weekTexts[i].TextSize = cyCalWeekFont
		r.weekTexts[i].TextStyle = fyne.TextStyle{Bold: true}
		if i >= 5 {
			r.weekTexts[i].Color = TokenColor(StatusBlocked)
		} else {
			r.weekTexts[i].Color = TokenColor(Text3)
		}
	}
	for _, cell := range r.cells {
		cell.Refresh()
	}
	r.closeX.Refresh()
	r.prevBtn.Refresh()
	r.nextBtn.Refresh()
	if r.todayBtn != nil {
		r.todayBtn.Refresh()
	}
	if r.clearBtn != nil {
		r.clearBtn.Refresh()
	}
	if r.closeBtn != nil {
		r.closeBtn.Refresh()
	}

	r.Layout(p.Size())

	for _, o := range []fyne.CanvasObject{
		r.bg, r.frame, r.headerGrad, r.headerLine, r.footerBg, r.footerLine,
		r.titleText, r.subtitleText, r.monthText,
	} {
		if o != nil {
			o.Refresh()
		}
	}
	for i := range r.weekTexts {
		r.weekTexts[i].Refresh()
	}
}

func (r *cyCalendarPickerRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyCalendarPickerRenderer) Destroy() {}

// ---------------- 日期格 ----------------

type cyDayCellData struct {
	Date     string
	Day      int
	Other    bool
	Today    bool
	Selected bool
}

type cyDayCell struct {
	widget.BaseWidget
	date     string
	day      int
	other    bool
	today    bool
	selected bool
	pressed  bool
	onTapped func()

	rend *cyDayCellRenderer
}

var _ fyne.Tappable = (*cyDayCell)(nil)

func newCyDayCell(data cyDayCellData, onTapped func()) *cyDayCell {
	c := &cyDayCell{
		date:     data.Date,
		day:      data.Day,
		other:    data.Other,
		today:    data.Today,
		selected: data.Selected,
		onTapped: onTapped,
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *cyDayCell) Tapped(*fyne.PointEvent) {
	if c.onTapped != nil {
		c.onTapped()
	}
}

func (c *cyDayCell) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &cyDayCellRenderer{
		cell:  c,
		bg:    canvas.NewRectangle(TokenColor(Surface2)),
		label: canvas.NewText(strconv.Itoa(c.day), TokenColor(Text)),
		dot:   canvas.NewCircle(TokenColor(Primary)),
	}
	r.bg.CornerRadius = cyCalCellRadius
	r.bg.StrokeWidth = 1
	r.label.TextSize = cyCalCellFont
	r.label.TextStyle = fyne.TextStyle{Bold: true}
	r.dot.Hide()
	r.objects = []fyne.CanvasObject{r.bg, r.label, r.dot}
	c.rend = r
	r.Refresh()
	return r
}

type cyDayCellRenderer struct {
	cell    *cyDayCell
	bg      *canvas.Rectangle
	label   *canvas.Text
	dot     *canvas.Circle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDayCellRenderer)(nil)

func (r *cyDayCellRenderer) colorState() (bg, border, text color.Color, bold, dotVisible bool, dotColor color.Color) {
	c := r.cell
	switch {
	case c.selected:
		bg = TokenColor(Primary)
		border = TokenColor(Primary)
		text = cyCalWhite
		bold = true
		if c.today {
			dotVisible = true
			dotColor = cyCalWhite
		}
	case c.today:
		bg = cyCalTodayBg
		border = TokenColor(PrimaryBorder)
		text = TokenColor(Primary)
		bold = true
		dotVisible = true
		dotColor = TokenColor(Primary)
	case c.other:
		bg = color.Transparent
		border = color.Transparent
		text = cyCalOtherText
		bold = false
	default:
		bg = TokenColor(Surface2)
		border = color.Transparent
		text = TokenColor(Text)
		bold = true
	}
	// 按下优先级最高（仅覆盖底色；规格 §5 C34 格子状态优先级）。
	if c.pressed {
		bg = cyCalPressedBg
	}
	return
}

func (r *cyDayCellRenderer) Refresh() {
	c := r.cell
	bg, border, text, bold, dotVisible, dotColor := r.colorState()
	r.bg.FillColor = bg
	r.bg.StrokeColor = border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyCalCellRadius
	r.label.Text = strconv.Itoa(c.day)
	r.label.Color = text
	r.label.TextSize = cyCalCellFont
	r.label.TextStyle = fyne.TextStyle{Bold: bold}
	if dotVisible {
		r.dot.FillColor = dotColor
		r.dot.StrokeWidth = 0
		r.dot.Show()
	} else {
		r.dot.Hide()
	}
	r.Layout(c.Size())
}

func (r *cyDayCellRenderer) Layout(size fyne.Size) {
	w := fyne.Max(size.Width, 0)
	h := fyne.Max(size.Height, 0)
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))

	labelM := fyne.MeasureText(r.label.Text, r.label.TextSize, r.label.TextStyle)
	r.label.Move(fyne.NewPos((w-labelM.Width)/2, (h-labelM.Height)/2))

	r.dot.Resize(fyne.NewSize(cyCalDotSize, cyCalDotSize))
	r.dot.Move(fyne.NewPos((w-cyCalDotSize)/2, h-cyCalDotBottom-cyCalDotSize))
}

func (r *cyDayCellRenderer) MinSize() fyne.Size {
	if r.cell != nil && r.cell.Size().Height > 0 {
		return fyne.NewSize(0, r.cell.Size().Height)
	}
	return fyne.NewSize(0, cyCalCellHWide)
}

func (r *cyDayCellRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyDayCellRenderer) Destroy() {}

// ---------------- 导航按钮 ----------------

type cyNavBtn struct {
	widget.BaseWidget
	iconName string
	size     float32
	pressed  bool
	onTapped func()

	rend *cyNavBtnRenderer
}

var _ fyne.Tappable = (*cyNavBtn)(nil)

func newCyNavBtn(icon string, size float32, onTapped func()) *cyNavBtn {
	b := &cyNavBtn{iconName: icon, size: size, onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyNavBtn) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyNavBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyNavBtnRenderer{
		btn:  b,
		bg:   canvas.NewRectangle(TokenColor(Surface2)),
		icon: NewCyIcon(b.iconName, cyCalNavIcon, TokenColor(Text2)),
	}
	r.objects = []fyne.CanvasObject{r.bg, r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyNavBtnRenderer struct {
	btn     *cyNavBtn
	bg      *canvas.Rectangle
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyNavBtnRenderer)(nil)

func (r *cyNavBtnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.btn.size, r.btn.size)
}

func (r *cyNavBtnRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.icon.Resize(fyne.NewSize(cyCalNavIcon, cyCalNavIcon))
	r.icon.Move(fyne.NewPos((size.Width-cyCalNavIcon)/2, (size.Height-cyCalNavIcon)/2))
}

func (r *cyNavBtnRenderer) Refresh() {
	r.bg.CornerRadius = 10
	r.bg.StrokeWidth = 1
	if r.btn.pressed {
		r.bg.FillColor = cyCalPressedBg
		r.bg.StrokeColor = TokenColor(PrimaryBorder)
		r.icon.SetColor(TokenColor(Primary))
	} else {
		r.bg.FillColor = TokenColor(Surface2)
		r.bg.StrokeColor = TokenColor(BorderStrong)
		r.icon.SetColor(TokenColor(Text2))
	}
	r.bg.Refresh()
	r.icon.SetStroke(cyIconDefaultStroke)
	r.icon.SetSize(cyCalNavIcon)
	r.icon.Refresh()
	r.Layout(r.btn.Size())
}

func (r *cyNavBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyNavBtnRenderer) Destroy() {}

// ---------------- 头部 X 关闭按钮 ----------------

type cyCalCloseBtn struct {
	widget.BaseWidget
	pressed  bool
	onTapped func()

	rend *cyCalCloseBtnRenderer
}

var _ fyne.Tappable = (*cyCalCloseBtn)(nil)

func newCyCalCloseBtn(onTapped func()) *cyCalCloseBtn {
	b := &cyCalCloseBtn{onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyCalCloseBtn) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyCalCloseBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyCalCloseBtnRenderer{
		btn:  b,
		bg:   canvas.NewRectangle(color.Transparent),
		icon: NewCyIcon("x", cyCalCloseIconSize, TokenColor(Text3)),
	}
	r.bg.CornerRadius = 9
	r.objects = []fyne.CanvasObject{r.bg, r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyCalCloseBtnRenderer struct {
	btn     *cyCalCloseBtn
	bg      *canvas.Rectangle
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyCalCloseBtnRenderer)(nil)

func (r *cyCalCloseBtnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyCalCloseBtnSize, cyCalCloseBtnSize)
}

func (r *cyCalCloseBtnRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.icon.Resize(fyne.NewSize(cyCalCloseIconSize, cyCalCloseIconSize))
	r.icon.Move(fyne.NewPos((size.Width-cyCalCloseIconSize)/2, (size.Height-cyCalCloseIconSize)/2))
}

func (r *cyCalCloseBtnRenderer) Refresh() {
	if r.btn.pressed {
		r.bg.FillColor = TokenColor(Surface2)
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
	r.icon.SetColor(TokenColor(Text3))
	r.icon.SetSize(cyCalCloseIconSize)
	r.icon.Refresh()
	r.Layout(r.btn.Size())
}

func (r *cyCalCloseBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyCalCloseBtnRenderer) Destroy() {}
