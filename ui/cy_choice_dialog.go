package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C33 CyChoiceDialog 选项选择弹窗（规格 §5 C33 / 附录 A C33）。
//
// 图标块 + 标题 + 说明 + 大号纵向选项列表（当前项高亮并带「当前选中」徽标）
// + 底部「关闭」。无 setter，每次打开由控制器重建；选中项由 Value 静态高亮，
// 点击任意选项（含当前选中项）都回调 OnPick(value)，组件不自动关闭。

const (
	cyChoiceLogPrefix       = "[C33] "
	cyChoiceDefaultWidth    = float32(460)
	cyChoiceMinWidth        = float32(380)
	cyChoiceMaxWidth        = float32(600)
	cyChoiceDefaultPadding  = float32(24)
	cyChoiceMinPadding      = float32(20)
	cyChoiceMaxPadding      = float32(28)
	cyChoiceRadius          = float32(16)
	cyChoiceDefaultIcon     = "calendar"
	cyChoiceIconBlockSize   = float32(58)
	cyChoiceIconBlockRadius = float32(15)
	cyChoiceIconSize        = float32(30)
	cyChoiceTitleSize       = float32(22)
	cyChoiceDescSize        = float32(13)
	cyChoiceDescLineRatio   = float32(1.65)
	cyChoiceIconGap         = float32(18)
	cyChoiceTitleDescGap    = float32(10)
	cyChoiceDescOptsGap     = float32(16)
	cyChoiceOptsGap         = float32(10)
	cyChoiceOptsButtonGap   = float32(26)
	cyChoiceButtonHeight    = float32(54)

	cyChoiceRowHeightWide    = float32(54)
	cyChoiceRowHeightCompact = float32(48)
	cyChoiceRowRadius        = float32(10)
	cyChoiceRowPadH          = float32(16)
	cyChoiceRowIconSize      = float32(20)
	cyChoiceRowIconGap       = float32(12)
	cyChoiceRowFontWide      = float32(15)
	cyChoiceRowFontCompact   = float32(14)
	cyChoiceRowBadgeSize     = float32(11.5)
	cyChoiceRowBadgePadV     = float32(3)
	cyChoiceRowBadgePadH     = float32(9)
	cyChoiceRowBadgeRadius   = float32(99)
)

// 组件私有色值：选中项边框 #a9c3f5 与徽标底 #eaf1ff 均来自规格 §5 C33 参数表。
var (
	cyChoiceRowSelectedBorder = color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff}
	cyChoiceBadgeFill         = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
)

// ChoiceOption 是单选列表项（Value 为回调值，Label 为展示文案）。
type ChoiceOption struct {
	Value, Label string
}

// CyChoiceOptions 是 CyChoiceDialog 的构造参数（字段与规格 §5 C33 参数表、附录 A 一致）。
type CyChoiceOptions struct {
	Title       string
	Description string
	Icon        string
	Options     []ChoiceOption
	Value       string
	Width       float32
	Padding     float32
	OnPick      func(value string)
	OnClose     func()
}

// CyChoiceDialog 选项选择弹窗（无 setter，每次打开由控制器重建）。
type CyChoiceDialog struct {
	widget.BaseWidget

	title       string
	description string
	icon        string
	options     []ChoiceOption
	value       string
	width       float32
	padding     float32
	onPick      func(value string)
	onClose     func()

	content *cyChoiceBody
	surface *cyModalSurface
	rend    *cyChoiceDialogRenderer
}

// NewCyChoiceDialog 构造选项选择弹窗；越界数值钳制、越界图标回退并记调试日志。
func NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog {
	icon := o.Icon
	if icon == "" {
		icon = cyChoiceDefaultIcon
	} else if !cyIsIconName(icon) {
		log.Printf("%sunknown Icon %q, fallback to %q", cyChoiceLogPrefix, icon, "info")
		icon = "info"
	}
	d := &CyChoiceDialog{
		title:       o.Title,
		description: o.Description,
		icon:        icon,
		options:     append([]ChoiceOption(nil), o.Options...),
		value:       o.Value,
		width:       cyChoiceNormalizeWidth(o.Width),
		padding:     cyChoiceNormalizePadding(o.Padding),
		onPick:      o.OnPick,
		onClose:     o.OnClose,
	}
	d.content = newCyChoiceBody(d)
	d.ExtendBaseWidget(d)
	return d
}

func cyChoiceNormalizeWidth(w float32) float32 {
	switch {
	case w == 0:
		return cyChoiceDefaultWidth
	case math.IsNaN(float64(w)) || math.IsInf(float64(w), 0):
		log.Printf("%sinvalid Width=%v, fallback to %.0f", cyChoiceLogPrefix, w, cyChoiceDefaultWidth)
		return cyChoiceDefaultWidth
	case w < cyChoiceMinWidth:
		log.Printf("%sWidth=%v below minimum %.0f, clamped", cyChoiceLogPrefix, w, cyChoiceMinWidth)
		return cyChoiceMinWidth
	case w > cyChoiceMaxWidth:
		log.Printf("%sWidth=%v above maximum %.0f, clamped", cyChoiceLogPrefix, w, cyChoiceMaxWidth)
		return cyChoiceMaxWidth
	}
	return w
}

func cyChoiceNormalizePadding(p float32) float32 {
	switch {
	case p == 0:
		return cyChoiceDefaultPadding
	case math.IsNaN(float64(p)) || math.IsInf(float64(p), 0):
		log.Printf("%sinvalid Padding=%v, fallback to %.0f", cyChoiceLogPrefix, p, cyChoiceDefaultPadding)
		return cyChoiceDefaultPadding
	case p < cyChoiceMinPadding:
		log.Printf("%sPadding=%v below minimum %.0f, clamped", cyChoiceLogPrefix, p, cyChoiceMinPadding)
		return cyChoiceMinPadding
	case p > cyChoiceMaxPadding:
		log.Printf("%sPadding=%v above maximum %.0f, clamped", cyChoiceLogPrefix, p, cyChoiceMaxPadding)
		return cyChoiceMaxPadding
	}
	return p
}

func (d *CyChoiceDialog) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	if d.surface == nil {
		p := d.padding
		d.surface = newCyModalSurface(d.content, d.width, [4]float32{p, p, p, p})
		d.surface.radius = cyChoiceRadius
	}
	r := &cyChoiceDialogRenderer{
		dialog:  d,
		surface: d.surface,
		objects: []fyne.CanvasObject{d.surface},
	}
	d.rend = r
	return r
}

type cyChoiceDialogRenderer struct {
	dialog  *CyChoiceDialog
	surface *cyModalSurface
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyChoiceDialogRenderer)(nil)

func (r *cyChoiceDialogRenderer) Layout(size fyne.Size) {
	r.surface.Move(fyne.NewPos(0, 0))
	r.surface.Resize(size)
}

func (r *cyChoiceDialogRenderer) MinSize() fyne.Size           { return r.surface.MinSize() }
func (r *cyChoiceDialogRenderer) Refresh()                     { r.surface.Refresh() }
func (r *cyChoiceDialogRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyChoiceDialogRenderer) Destroy()                     {}

// ---------------- 主体内容 ----------------

type cyChoiceBody struct {
	widget.BaseWidget

	width float32

	iconBlock *cyChoiceIconBlock
	title     *canvas.Text
	titleW    float32
	titleH    float32

	desc     *cyChoiceTextBlock
	descH    float32
	list     *cyChoiceList
	listH    float32
	closeBtn *CyButton
	closeH   float32
	minSize  fyne.Size
	rend     *cyChoiceBodyRenderer
}

func newCyChoiceBody(d *CyChoiceDialog) *cyChoiceBody {
	innerW := d.width - 2*d.padding
	if innerW < 0 {
		innerW = 0
	}
	b := &cyChoiceBody{
		width:     innerW,
		iconBlock: newCyChoiceIconBlock(d.icon),
		closeH:    cyChoiceButtonHeight,
	}
	titleText := canvas.NewText(d.title, TokenColor(Text))
	titleText.TextSize = cyChoiceTitleSize
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleM := fyne.MeasureText(d.title, cyChoiceTitleSize, fyne.TextStyle{Bold: true})
	b.title = titleText
	b.titleW = titleM.Width
	b.titleH = titleM.Height

	if d.description != "" {
		b.desc = newCyChoiceTextBlock(d.description, cyChoiceDescSize, cyChoiceDescSize*cyChoiceDescLineRatio, TokenColor(Text2), innerW)
		b.descH = b.desc.height
	}

	if len(d.options) > 0 {
		compact := cyIsCompact()
		rows := make([]*cyChoiceRow, 0, len(d.options))
		for _, opt := range d.options {
			rows = append(rows, newCyChoiceRow(opt, opt.Value == d.value, compact, d.onPick))
		}
		b.list = newCyChoiceList(rows, cyChoiceOptsGap)
		b.listH = b.list.minSize.Height
	}

	b.closeBtn = NewCyButton(CyButtonOptions{
		Text: cyTr("common.close"), Kind: "ghost", Size: "lg", A11yLabel: cyTr("common.close"), OnTapped: d.onClose,
	})

	totalH := cyChoiceIconBlockSize + cyChoiceIconGap + b.titleH
	if b.desc != nil {
		totalH += cyChoiceTitleDescGap + b.descH
	}
	if b.list != nil {
		totalH += cyChoiceDescOptsGap + b.listH
	}
	totalH += cyChoiceOptsButtonGap + b.closeH
	b.minSize = fyne.NewSize(innerW, totalH)
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyChoiceBody) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyChoiceBodyRenderer{body: b}
	r.objects = []fyne.CanvasObject{b.iconBlock, b.title}
	if b.desc != nil {
		r.objects = append(r.objects, b.desc)
	}
	if b.list != nil {
		r.objects = append(r.objects, b.list)
	}
	r.objects = append(r.objects, b.closeBtn)
	b.rend = r
	return r
}

type cyChoiceBodyRenderer struct {
	body    *cyChoiceBody
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyChoiceBodyRenderer)(nil)

func (r *cyChoiceBodyRenderer) Layout(size fyne.Size) {
	b := r.body
	w := size.Width
	if w <= 0 {
		w = b.width
	}
	y := float32(0)
	b.iconBlock.Move(fyne.NewPos(0, 0))
	b.iconBlock.Resize(fyne.NewSize(cyChoiceIconBlockSize, cyChoiceIconBlockSize))
	y += cyChoiceIconBlockSize + cyChoiceIconGap
	b.title.Move(fyne.NewPos(0, y))
	b.title.Resize(fyne.NewSize(b.titleW, b.titleH))
	y += b.titleH
	if b.desc != nil {
		y += cyChoiceTitleDescGap
		b.desc.Move(fyne.NewPos(0, y))
		b.desc.Resize(fyne.NewSize(w, b.descH))
		y += b.descH
	}
	if b.list != nil {
		y += cyChoiceDescOptsGap
		b.list.Move(fyne.NewPos(0, y))
		b.list.Resize(fyne.NewSize(w, b.listH))
		y += b.listH
	}
	closeY := y + cyChoiceOptsButtonGap
	if closeY+b.closeH > size.Height {
		closeY = size.Height - b.closeH
		if closeY < y {
			closeY = y
		}
	}
	b.closeBtn.Move(fyne.NewPos(0, closeY))
	b.closeBtn.Resize(fyne.NewSize(w, b.closeH))
}

func (r *cyChoiceBodyRenderer) MinSize() fyne.Size { return r.body.minSize }

func (r *cyChoiceBodyRenderer) Refresh() {
	r.body.iconBlock.Refresh()
	r.body.title.Refresh()
	if r.body.desc != nil {
		r.body.desc.Refresh()
	}
	if r.body.list != nil {
		r.body.list.Refresh()
	}
	r.body.closeBtn.Refresh()
}

func (r *cyChoiceBodyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyChoiceBodyRenderer) Destroy()                     {}

// ---------------- 图标块（固定 primary 色调） ----------------

type cyChoiceIconBlock struct {
	widget.BaseWidget
	icon *CyIcon
	rend *cyChoiceIconBlockRenderer
}

func newCyChoiceIconBlock(iconName string) *cyChoiceIconBlock {
	b := &cyChoiceIconBlock{
		icon: NewCyIcon(iconName, cyChoiceIconSize, TokenColor(Primary)),
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyChoiceIconBlock) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyChoiceIconBlockRenderer{
		block:   b,
		bg:      canvas.NewRectangle(TokenColor(PrimarySoft)),
		icon:    b.icon,
		objects: []fyne.CanvasObject{},
	}
	r.bg.CornerRadius = cyChoiceIconBlockRadius
	r.objects = []fyne.CanvasObject{r.bg, r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyChoiceIconBlockRenderer struct {
	block   *cyChoiceIconBlock
	bg      *canvas.Rectangle
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyChoiceIconBlockRenderer)(nil)

func (r *cyChoiceIconBlockRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.icon.Resize(fyne.NewSize(cyChoiceIconSize, cyChoiceIconSize))
	r.icon.Move(fyne.NewPos((size.Width-cyChoiceIconSize)/2, (size.Height-cyChoiceIconSize)/2))
}

func (r *cyChoiceIconBlockRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyChoiceIconBlockSize, cyChoiceIconBlockSize)
}

func (r *cyChoiceIconBlockRenderer) Refresh() {
	r.bg.FillColor = TokenColor(PrimarySoft)
	r.bg.Refresh()
	r.icon.SetColor(TokenColor(Primary))
	r.icon.Refresh()
}

func (r *cyChoiceIconBlockRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyChoiceIconBlockRenderer) Destroy()                     {}

// ---------------- 说明文本（13px、行高 1.65） ----------------

type cyChoiceTextBlock struct {
	widget.BaseWidget
	lines      []string
	lineWidths []float32
	size       float32
	lineHeight float32
	textH      float32
	color      color.Color
	width      float32
	height     float32
	rend       *cyChoiceTextBlockRenderer
}

func newCyChoiceTextBlock(text string, size, lineHeight float32, col color.Color, maxWidth float32) *cyChoiceTextBlock {
	if maxWidth < 0 {
		maxWidth = 0
	}
	b := &cyChoiceTextBlock{
		size:       size,
		lineHeight: lineHeight,
		color:      col,
		textH:      fyne.MeasureText("Ag", size, fyne.TextStyle{}).Height,
	}
	b.lines = cyChoiceWrapPlain(text, size, fyne.TextStyle{}, maxWidth)
	var maxW float32
	for _, line := range b.lines {
		w := fyne.MeasureText(line, size, fyne.TextStyle{}).Width
		b.lineWidths = append(b.lineWidths, w)
		if w > maxW {
			maxW = w
		}
	}
	b.width = maxW
	if b.width > maxWidth {
		b.width = maxWidth
	}
	b.height = float32(len(b.lines)) * lineHeight
	b.ExtendBaseWidget(b)
	return b
}

func cyChoiceWrapPlain(text string, size float32, style fyne.TextStyle, maxWidth float32) []string {
	if text == "" {
		return []string{""}
	}
	var out []string
	var cur []rune
	curW := float32(0)
	flush := func() {
		out = append(out, string(cur))
		cur = cur[:0]
		curW = 0
	}
	for _, r := range text {
		if r == '\n' {
			flush()
			continue
		}
		rw := fyne.MeasureText(string(r), size, style).Width
		if curW+rw > maxWidth && len(cur) > 0 {
			flush()
			if r == ' ' {
				continue
			}
		}
		cur = append(cur, r)
		curW += rw
	}
	flush()
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

func (b *cyChoiceTextBlock) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyChoiceTextBlockRenderer{block: b}
	for i, line := range b.lines {
		t := canvas.NewText(line, b.color)
		t.TextSize = b.size
		r.items = append(r.items, t)
		r.objects = append(r.objects, t)
		_ = i
	}
	b.rend = r
	r.Refresh()
	return r
}

type cyChoiceTextBlockRenderer struct {
	block   *cyChoiceTextBlock
	items   []*canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyChoiceTextBlockRenderer)(nil)

func (r *cyChoiceTextBlockRenderer) Layout(size fyne.Size) {
	b := r.block
	for i, t := range r.items {
		y := float32(i)*b.lineHeight + (b.lineHeight-b.textH)/2
		if y < float32(i)*b.lineHeight {
			y = float32(i) * b.lineHeight
		}
		t.Move(fyne.NewPos(0, y))
	}
}

func (r *cyChoiceTextBlockRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.block.width, r.block.height)
}

func (r *cyChoiceTextBlockRenderer) Refresh() {
	for _, t := range r.items {
		t.Color = r.block.color
		t.Refresh()
	}
}

func (r *cyChoiceTextBlockRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyChoiceTextBlockRenderer) Destroy()                     {}

// ---------------- 选项列表 ----------------

type cyChoiceList struct {
	widget.BaseWidget
	rows    []*cyChoiceRow
	gap     float32
	minSize fyne.Size
	rend    *cyChoiceListRenderer
}

func newCyChoiceList(rows []*cyChoiceRow, gap float32) *cyChoiceList {
	l := &cyChoiceList{rows: rows, gap: gap}
	var h, maxW float32
	for i, row := range rows {
		if i > 0 {
			h += gap
		}
		h += row.height
		if mw := row.MinSize().Width; mw > maxW {
			maxW = mw
		}
	}
	l.minSize = fyne.NewSize(maxW, h)
	l.ExtendBaseWidget(l)
	return l
}

func (l *cyChoiceList) CreateRenderer() fyne.WidgetRenderer {
	l.ExtendBaseWidget(l)
	r := &cyChoiceListRenderer{list: l, objects: make([]fyne.CanvasObject, 0, len(l.rows))}
	for _, row := range l.rows {
		r.objects = append(r.objects, row)
	}
	l.rend = r
	return r
}

type cyChoiceListRenderer struct {
	list    *cyChoiceList
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyChoiceListRenderer)(nil)

func (r *cyChoiceListRenderer) Layout(size fyne.Size) {
	y := float32(0)
	for _, row := range r.list.rows {
		row.Move(fyne.NewPos(0, y))
		row.Resize(fyne.NewSize(size.Width, row.height))
		y += row.height + r.list.gap
	}
}

func (r *cyChoiceListRenderer) MinSize() fyne.Size { return r.list.minSize }

func (r *cyChoiceListRenderer) Refresh() {
	for _, row := range r.list.rows {
		row.Refresh()
	}
}

func (r *cyChoiceListRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyChoiceListRenderer) Destroy()                     {}

// ---------------- 选项行 cyChoiceRow ----------------

type cyChoiceRow struct {
	widget.BaseWidget
	value    string
	label    string
	selected bool
	compact  bool
	height   float32
	fontSize float32
	onTap    func(value string)
	rend     *cyChoiceRowRenderer
}

var (
	_ fyne.Tappable   = (*cyChoiceRow)(nil)
	_ fyne.Accessible = (*cyChoiceRow)(nil)
)

func newCyChoiceRow(opt ChoiceOption, selected, compact bool, onTap func(value string)) *cyChoiceRow {
	row := &cyChoiceRow{
		value:    opt.Value,
		label:    opt.Label,
		selected: selected,
		compact:  compact,
		height:   cyChoiceRowHeightWide,
		fontSize: cyChoiceRowFontWide,
		onTap:    onTap,
	}
	if compact {
		row.height = cyChoiceRowHeightCompact
		row.fontSize = cyChoiceRowFontCompact
	}
	row.ExtendBaseWidget(row)
	return row
}

// Tapped 点击任意选项（含当前选中项）都同步回调 OnPick(value)；组件不自动关闭、不改选中态。
func (r *cyChoiceRow) Tapped(*fyne.PointEvent) {
	if r.onTap != nil {
		r.onTap(r.value)
	}
}

// AccessibilityLabel 返回选项文字与选中态语义。
func (r *cyChoiceRow) AccessibilityLabel() string {
	if r.selected {
		return r.label + "，" + cyTr("choice.current")
	}
	return r.label
}

// AccessibilityRole 返回按钮语义角色。
func (r *cyChoiceRow) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (r *cyChoiceRow) CreateRenderer() fyne.WidgetRenderer {
	r.ExtendBaseWidget(r)
	rend := &cyChoiceRowRenderer{row: r}
	rend.bg = canvas.NewRectangle(TokenColor(Surface2))
	rend.bg.CornerRadius = cyChoiceRowRadius
	rend.bg.StrokeWidth = 1
	iconName := cyChoiceDefaultIcon
	iconColor := TokenColor(Text3)
	if r.selected {
		iconName = "check"
		iconColor = TokenColor(Primary)
	}
	rend.icon = NewCyIcon(iconName, cyChoiceRowIconSize, iconColor)
	labelColor := TokenColor(Text)
	if r.selected {
		labelColor = TokenColor(Primary)
	}
	rend.label = canvas.NewText(r.label, labelColor)
	rend.label.TextSize = r.fontSize
	rend.label.TextStyle = fyne.TextStyle{Bold: true}
	rend.objects = []fyne.CanvasObject{rend.bg, rend.icon, rend.label}
	if r.selected {
		badgeText := canvas.NewText(cyTr("choice.current"), TokenColor(Primary))
		badgeText.TextSize = cyChoiceRowBadgeSize
		badgeText.TextStyle = fyne.TextStyle{Bold: true}
		badgeBg := canvas.NewRectangle(cyChoiceBadgeFill)
		badgeBg.CornerRadius = cyChoiceRowBadgeRadius
		rend.badgeBg = badgeBg
		rend.badgeText = badgeText
		rend.objects = append(rend.objects, badgeBg, badgeText)
	}
	r.rend = rend
	rend.Refresh()
	return rend
}

type cyChoiceRowRenderer struct {
	row       *cyChoiceRow
	bg        *canvas.Rectangle
	icon      *CyIcon
	label     *canvas.Text
	badgeBg   *canvas.Rectangle
	badgeText *canvas.Text
	objects   []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyChoiceRowRenderer)(nil)

func (r *cyChoiceRowRenderer) badgeSize() (float32, float32) {
	if r.badgeText == nil {
		return 0, 0
	}
	m := fyne.MeasureText(cyTr("choice.current"), cyChoiceRowBadgeSize, fyne.TextStyle{Bold: true})
	return m.Width + 2*cyChoiceRowBadgePadH, m.Height + 2*cyChoiceRowBadgePadV
}

func (r *cyChoiceRowRenderer) Layout(size fyne.Size) {
	row := r.row
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	iconY := (size.Height - cyChoiceRowIconSize) / 2
	r.icon.Resize(fyne.NewSize(cyChoiceRowIconSize, cyChoiceRowIconSize))
	r.icon.Move(fyne.NewPos(cyChoiceRowPadH, iconY))
	labelX := cyChoiceRowPadH + cyChoiceRowIconSize + cyChoiceRowIconGap
	labelM := fyne.MeasureText(row.label, row.fontSize, fyne.TextStyle{Bold: true})
	r.label.Move(fyne.NewPos(labelX, (size.Height-labelM.Height)/2))
	r.label.Resize(fyne.NewSize(labelM.Width, labelM.Height))
	if r.badgeBg != nil {
		bw, bh := r.badgeSize()
		bx := size.Width - cyChoiceRowPadH - bw
		by := (size.Height - bh) / 2
		r.badgeBg.Move(fyne.NewPos(bx, by))
		r.badgeBg.Resize(fyne.NewSize(bw, bh))
		r.badgeText.Move(fyne.NewPos(bx+cyChoiceRowBadgePadH, by+cyChoiceRowBadgePadV))
	}
}

func (r *cyChoiceRowRenderer) MinSize() fyne.Size {
	row := r.row
	labelM := fyne.MeasureText(row.label, row.fontSize, fyne.TextStyle{Bold: true})
	w := cyChoiceRowPadH + cyChoiceRowIconSize + cyChoiceRowIconGap + labelM.Width + cyChoiceRowPadH
	if row.selected {
		bw, _ := r.badgeSize()
		w += cyChoiceRowIconGap + bw
	}
	return fyne.NewSize(w, row.height)
}

func (r *cyChoiceRowRenderer) Refresh() {
	row := r.row
	if row.selected {
		r.bg.FillColor = TokenColor(PrimarySoft)
		r.bg.StrokeColor = cyChoiceRowSelectedBorder
		r.icon.SetName("check")
		r.icon.SetColor(TokenColor(Primary))
		r.label.Color = TokenColor(Primary)
		r.label.TextSize = row.fontSize
		r.label.TextStyle = fyne.TextStyle{Bold: true}
	} else {
		r.bg.FillColor = TokenColor(Surface2)
		r.bg.StrokeColor = TokenColor(BorderStrong)
		r.icon.SetName(cyChoiceDefaultIcon)
		r.icon.SetColor(TokenColor(Text3))
		r.label.Color = TokenColor(Text)
		r.label.TextSize = row.fontSize
		r.label.TextStyle = fyne.TextStyle{Bold: true}
	}
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyChoiceRowRadius
	r.bg.Refresh()
	r.icon.Refresh()
	r.label.Refresh()
	if r.badgeBg != nil {
		r.badgeBg.FillColor = cyChoiceBadgeFill
		r.badgeBg.Refresh()
	}
	if r.badgeText != nil {
		r.badgeText.Color = TokenColor(Primary)
		r.badgeText.Refresh()
	}
}

func (r *cyChoiceRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyChoiceRowRenderer) Destroy()                     {}
