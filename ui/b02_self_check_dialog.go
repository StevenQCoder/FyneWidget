package ui

import (
	"log"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// B02 SelfCheckDialog 登录自检弹层（规格 §2.4.1 / §6.8 O1 / 开发文档 B02）。
//
// 以 C31 CyDialog 变体承载（宽 980、≤1400 时 900，MaxHeightRatio 0.94）：
// 头部标题/副标题按强制态切换，主体左右两栏（左栏 5 项自检 + 汇总 C15，右栏注入的
// 运行与接收配置块），底部「重新自检」ghost + 主按钮（强制态「完成自检，进入控制台」lg，
// 非强制态「关闭」）。组件不持有业务状态、不判定自检结果、不关闭自身、不管理宿主层。

const (
	b02LogPrefix = "[B02] "

	// 弹层度量（规格 §6.8 O1 / §6.9 / DEMO .dlg-check）。
	b02WidthWide        float32 = 980
	b02WidthCompact     float32 = 900
	b02MaxHeightRatio   float32 = 0.94
	b02MaxWidthRatio    float32 = 0.94
	b02BodyPadTop       float32 = 12
	b02BodyPadRight     float32 = 16
	b02BodyPadBottom    float32 = 14
	b02BodyPadLeft      float32 = 16
	b02ColumnGap        float32 = 16
	b02RightBorderWidth float32 = 1
	b02RightPadLeft     float32 = 16

	// 文案（规格 §2.4.1 / §6.8 O1 / DEMO renderSelfCheck / renderCheckFoot）。
	// 以下为 zh-CN 规范文案（测试参照值）；运行文案经 cyTr 按当前语言解析。
	b02TitleForce      = "登录自检"
	b02SubtitleForce   = "创盈云枢 · 云印控制台 · 登录后必须执行的启动自检"
	b02TitleNormal     = "登录自检 · 运行与接收配置"
	b02SubtitleNormal  = "创盈云枢 · 云印控制台 · 自检结果与运行接收配置"
	b02RecheckText     = "重新自检"
	b02PrimaryForceTxt = "完成自检，进入控制台"
	b02PrimaryCloseTxt = "关闭"
	b02StatusPassedTxt = "通过"
	b02StatusFailedTxt = "异常"

	b02RecheckIcon = "refresh"

	b02ToneSuccess = "success"
	b02ToneWarn    = "warn"
	b02ToneError   = "error"

	// 左栏度量（DEMO .chk-sec-t / .chk-list / .chk-row / .chk-ico / .chk-name / .chk-detail）。
	b02SectionGap      float32 = 7
	b02SummaryGap      float32 = 11
	b02ListRadius      float32 = 10
	b02ListBorder      float32 = 1
	b02RowPadVWide     float32 = 6
	b02RowPadVCompact  float32 = 8
	b02RowPadH         float32 = 11
	b02RowIconGap      float32 = 10
	b02RowIconBox      float32 = 32
	b02RowIconSize     float32 = 18
	b02RowIconRadius   float32 = 9
	b02RowNameFont     float32 = 13.5
	b02RowNameTagGap   float32 = 8
	b02RowNoteFont     float32 = 12
	b02RowNoteGap      float32 = 2
	b02RowNoteLHFactor float32 = 1.45
	b02RowDividerW     float32 = 1

	b02SummaryTypeOK    = "ok"
	b02SummaryTypeWarn  = "warn"
	b02SummaryTypeError = "error"
)

// CheckItem 是单项自检结果（规格附录 A / 开发文档 §4）。
type CheckItem struct {
	Name   string // 5 项固定名称之一
	Passed bool
	Note   string // 说明文案
}

// B02SelfCheckOptions 是 B02 SelfCheckDialog 的构造参数（规格附录 A / 使用说明 §5.1）。
type B02SelfCheckOptions struct {
	Force          bool              // true=首次强制态
	Items          []CheckItem       // 固定 5 项
	Summary        string            // 汇总 C15 文案（空则不显示）
	SummaryTone    string            // "success" | "warn" | "error"（空默认 success）
	ReceiverConfig fyne.CanvasObject // 右栏运行配置块
	OnRecheck      func()
	OnComplete     func()
	OnClose        func()
}

// B02SelfCheckDialog 是 O1 登录自检弹层复合视图。
type B02SelfCheckDialog struct {
	widget.BaseWidget

	force          bool
	items          []CheckItem
	summary        string
	summaryTone    string
	receiverConfig fyne.CanvasObject
	onRecheck      func()
	onComplete     func()
	onClose        func()

	dialog  *CyDialog
	body    *b02BodyWidget
	footer  fyne.CanvasObject
	recheck *CyButton
	primary *CyButton
	rend    *b02SelfCheckRenderer
}

var _ fyne.Accessible = (*B02SelfCheckDialog)(nil)

// NewB02SelfCheckDialog 构造登录自检弹层。
// Items 为空或非 5 项仅记 [B02] 调试日志；SummaryTone 越界回退 success 并记日志；nil 回调安全忽略。
func NewB02SelfCheckDialog(o B02SelfCheckOptions) *B02SelfCheckDialog {
	v := &B02SelfCheckDialog{
		force:          o.Force,
		items:          append([]CheckItem(nil), o.Items...),
		summary:        o.Summary,
		summaryTone:    b02NormalizeSummaryTone(o.SummaryTone),
		receiverConfig: o.ReceiverConfig,
		onRecheck:      o.OnRecheck,
		onComplete:     o.OnComplete,
		onClose:        o.OnClose,
	}
	if len(v.items) == 0 {
		log.Printf("%sItems is empty, check list rendered empty", b02LogPrefix)
	} else if len(v.items) != 5 {
		log.Printf("%sItems length = %d, expected 5 fixed self-check items", b02LogPrefix, len(v.items))
	}
	v.buildDialog()
	v.ExtendBaseWidget(v)
	return v
}

// AccessibilityLabel 返回弹层读屏入口标签（标题为主入口）。
func (v *B02SelfCheckDialog) AccessibilityLabel() string {
	if v != nil && v.force {
		return cyTr("b02.title")
	}
	return cyTr("b02.dialogTitle")
}

// AccessibilityRole 返回弹层容器语义角色。
func (v *B02SelfCheckDialog) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

func b02NormalizeSummaryTone(tone string) string {
	switch tone {
	case "", b02ToneSuccess:
		return b02ToneSuccess
	case b02ToneWarn, b02ToneError:
		return tone
	default:
		log.Printf("%sinvalid SummaryTone %q, fallback to %q", b02LogPrefix, tone, b02ToneSuccess)
		return b02ToneSuccess
	}
}

func b02SummaryAlertType(tone string) string {
	switch tone {
	case b02ToneWarn:
		return b02SummaryTypeWarn
	case b02ToneError:
		return b02SummaryTypeError
	default:
		return b02SummaryTypeOK
	}
}

func b02DialogWidth() float32 {
	if cyIsCompact() {
		return b02WidthCompact
	}
	return b02WidthWide
}

func b02BodyFallbackWidth() float32 {
	w := b02DialogWidth() - b02BodyPadLeft - b02BodyPadRight
	if w < 0 {
		w = 0
	}
	return w
}

func b02SplitSummary(summary string) (title, description string) {
	if idx := strings.Index(summary, "\n"); idx >= 0 {
		return summary[:idx], summary[idx+1:]
	}
	return summary, ""
}

// buildDialog 按当前状态（强制/非强制、Items/Summary）重建内部 C31 与两栏主体、底栏。
func (v *B02SelfCheckDialog) buildDialog() {
	if v == nil {
		return
	}
	v.body = newB02BodyWidget(v.items, v.summary, v.summaryTone, v.receiverConfig)
	v.recheck = NewCyButton(CyButtonOptions{
		Text: cyTr("b02.recheck"),
		Icon: b02RecheckIcon,
		Kind: "ghost",
		Size: "touch",
		OnTapped: func() {
			if v.onRecheck != nil {
				v.onRecheck()
			}
		},
	})
	primaryText := cyTr("common.close")
	primarySize := "touch"
	if v.force {
		primaryText = cyTr("b02.enterConsole")
		primarySize = "lg"
	}
	v.primary = NewCyButton(CyButtonOptions{
		Text: primaryText,
		Kind: "primary",
		Size: primarySize,
		OnTapped: func() {
			if v.force {
				if v.onComplete != nil {
					v.onComplete()
				}
				return
			}
			if v.onClose != nil {
				v.onClose()
			}
		},
	})
	v.footer = container.NewBorder(nil, nil, v.recheck, v.primary)

	title := cyTr("b02.dialogTitle")
	subtitle := cyTr("b02.resultTitle")
	if v.force {
		title = cyTr("b02.title")
		subtitle = cyTr("b02.subtitle")
	}
	v.dialog = NewCyDialog(CyDialogOptions{
		Title:          title,
		Subtitle:       subtitle,
		Width:          b02DialogWidth(),
		Height:         0,
		MaxHeightRatio: b02MaxHeightRatio,
		HeaderGradient: true,
		ShowHeader:     true,
		ShowClose:      !v.force,
		CloseEnabled:   !v.force,
		MaskClosable:   !v.force,
		Body:           v.body,
		BodyScroll:     true,
		BodyPadding:    [4]float32{b02BodyPadTop, b02BodyPadRight, b02BodyPadBottom, b02BodyPadLeft},
		Footer:         v.footer,
		FooterAlign:    "between",
		OnClose: func() {
			if v.onClose != nil {
				v.onClose()
			}
		},
	})
	if v.rend != nil {
		v.rend.objects = []fyne.CanvasObject{v.dialog}
	}
}

// setState 供同包测试/控制器驱动同一实例的非强制切换与自检结果更新（非追加对外 API）。
func (v *B02SelfCheckDialog) setState(force bool, items []CheckItem, summary, summaryTone string) {
	if v == nil {
		return
	}
	if len(items) == 0 {
		log.Printf("%sItems is empty, check list rendered empty", b02LogPrefix)
	} else if len(items) != 5 {
		log.Printf("%sItems length = %d, expected 5 fixed self-check items", b02LogPrefix, len(items))
	}
	v.force = force
	v.items = append([]CheckItem(nil), items...)
	v.summary = summary
	v.summaryTone = b02NormalizeSummaryTone(summaryTone)
	v.buildDialog()
	if v.rend != nil {
		if sz := v.Size(); sz.Width > 0 || sz.Height > 0 {
			v.rend.Layout(sz)
		}
	}
	v.Refresh()
}

// CreateRenderer 创建只承载内部 C31 对话框的渲染器。
func (v *B02SelfCheckDialog) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &b02SelfCheckRenderer{view: v}
	if v.dialog != nil {
		r.objects = []fyne.CanvasObject{v.dialog}
	}
	v.rend = r
	return r
}

type b02SelfCheckRenderer struct {
	view    *B02SelfCheckDialog
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b02SelfCheckRenderer)(nil)

// Layout 将内部 C31 对话框居中放置，并按 94% 屏宽 / MaxHeightRatio 或可用尺寸钳制。
func (r *b02SelfCheckRenderer) Layout(size fyne.Size) {
	d := r.view.dialog
	if d == nil {
		return
	}
	w, h := b02ClampDialogSize(r.view, d, d.MinSize(), size)
	x := (size.Width - w) / 2
	y := (size.Height - h) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	d.Move(fyne.NewPos(x, y))
	d.Resize(fyne.NewSize(w, h))
}

// MinSize 返回内部 C31 自然尺寸；已挂载到画布时按屏宽 94% / 屏高 94% 钳制。
func (r *b02SelfCheckRenderer) MinSize() fyne.Size {
	d := r.view.dialog
	if d == nil {
		return fyne.Size{}
	}
	m := d.MinSize()
	if screen, ok := b02ScreenSize(r.view); ok {
		if maxW := screen.Width * b02MaxWidthRatio; maxW > 0 && m.Width > maxW {
			m.Width = maxW
		}
		ratio := d.maxHeightRatio
		if ratio <= 0 {
			ratio = b02MaxHeightRatio
		}
		if maxH := screen.Height * ratio; maxH > 0 && m.Height > maxH {
			m.Height = maxH
		}
	}
	return m
}

func (r *b02SelfCheckRenderer) Refresh() {
	if r.view.dialog != nil {
		r.view.dialog.Refresh()
	}
	if sz := r.view.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *b02SelfCheckRenderer) Objects() []fyne.CanvasObject {
	if r.view.dialog != nil && (len(r.objects) != 1 || r.objects[0] != r.view.dialog) {
		r.objects = []fyne.CanvasObject{r.view.dialog}
	}
	return r.objects
}

func (r *b02SelfCheckRenderer) Destroy() {}

// b02ClampDialogSize 计算给定视图尺寸下弹层实际宽高。
func b02ClampDialogSize(view fyne.CanvasObject, d *CyDialog, min, avail fyne.Size) (float32, float32) {
	w, h := min.Width, min.Height
	if w <= 0 {
		w = b02DialogWidth()
	}
	if avail.Width > 0 && w > avail.Width {
		w = avail.Width
	}
	if avail.Height > 0 && h > avail.Height {
		h = avail.Height
	}
	if screen, ok := b02ScreenSize(view); ok {
		if maxW := screen.Width * b02MaxWidthRatio; maxW > 0 && w > maxW {
			w = maxW
		}
		ratio := float32(b02MaxHeightRatio)
		if d != nil && d.maxHeightRatio > 0 {
			ratio = d.maxHeightRatio
		}
		if maxH := screen.Height * ratio; maxH > 0 && h > maxH {
			h = maxH
		}
	}
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return w, h
}

// b02ScreenSize 返回承载对象的画布尺寸；无窗口/未挂内容时返回 false。
func b02ScreenSize(o fyne.CanvasObject) (fyne.Size, bool) {
	app := fyne.CurrentApp()
	if app == nil {
		return fyne.Size{}, false
	}
	drv := app.Driver()
	if drv == nil || len(drv.AllWindows()) == 0 {
		return fyne.Size{}, false
	}
	c := drv.CanvasForObject(o)
	if c == nil || c.Content() == nil {
		return fyne.Size{}, false
	}
	sz := c.Size()
	if sz.Width <= 0 || sz.Height <= 0 {
		return fyne.Size{}, false
	}
	return sz, true
}

// ---------------- 主体两栏 ----------------

type b02BodyWidget struct {
	widget.BaseWidget

	left    *b02LeftColumn
	right   fyne.CanvasObject
	compact bool
	rend    *b02BodyRenderer
}

func newB02BodyWidget(items []CheckItem, summary, tone string, right fyne.CanvasObject) *b02BodyWidget {
	b := &b02BodyWidget{
		left:    newB02LeftColumn(items, summary, tone, cyIsCompact()),
		right:   right,
		compact: cyIsCompact(),
	}
	b.ExtendBaseWidget(b)
	return b
}

// HeightForWidth 返回主体在给定宽度下的自然高度（两栏取高者）。
func (b *b02BodyWidget) HeightForWidth(width float32) float32 {
	if b == nil {
		return 0
	}
	if width <= 0 {
		width = b02BodyFallbackWidth()
	}
	colW, rightW, ok := b02BodyColumns(width)
	if !ok {
		return 0
	}
	leftH := b.left.HeightForWidth(colW)
	rightH := float32(0)
	if b.right != nil {
		rightH = cfgObjectHeightForWidth(b.right, rightW)
	}
	return max32(leftH, rightH)
}

func b02BodyColumns(width float32) (colW, rightW float32, ok bool) {
	if width <= 0 {
		return 0, 0, false
	}
	colW = (width - b02ColumnGap) / 2
	if colW < 0 {
		colW = 0
	}
	rightW = colW - b02RightBorderWidth - b02RightPadLeft
	if rightW < 0 {
		rightW = 0
	}
	return colW, rightW, true
}

// MinSize 宽度置 0 由 C31 主体宽度决定；高度按标准主体宽度估算换行。
func (b *b02BodyWidget) MinSize() fyne.Size {
	return fyne.NewSize(0, b.HeightForWidth(b02BodyFallbackWidth()))
}

func (b *b02BodyWidget) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &b02BodyRenderer{
		body:   b,
		border: canvas.NewRectangle(TokenColor(Border)),
	}
	r.border.Hide()
	r.rebuildObjects()
	b.rend = r
	return r
}

type b02BodyRenderer struct {
	body    *b02BodyWidget
	border  *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b02BodyRenderer)(nil)

func (r *b02BodyRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 3)
	objs = append(objs, r.body.left)
	if r.body.right != nil {
		objs = append(objs, r.border, r.body.right)
	}
	r.objects = objs
}

func (r *b02BodyRenderer) Layout(size fyne.Size) {
	b := r.body
	w := max32(size.Width, 0)
	colW, rightW, _ := b02BodyColumns(w)
	leftH := b.left.HeightForWidth(colW)
	b.left.Move(fyne.NewPos(0, 0))
	b.left.Resize(fyne.NewSize(colW, leftH))

	if b.right != nil {
		rightH := cfgObjectHeightForWidth(b.right, rightW)
		rightX := colW + b02ColumnGap
		if rightX > w {
			rightX = w
		}
		lineH := max32(rightH, 0)
		if lineH <= 0 {
			lineH = 0
		}
		r.border.FillColor = TokenColor(Border)
		r.border.Move(fyne.NewPos(rightX, 0))
		r.border.Resize(fyne.NewSize(b02RightBorderWidth, lineH))
		r.border.Show()
		r.border.Refresh()
		contentX := rightX + b02RightBorderWidth + b02RightPadLeft
		if contentX > w {
			contentX = w
		}
		b.right.Move(fyne.NewPos(contentX, 0))
		b.right.Resize(fyne.NewSize(rightW, rightH))
	}
}

func (r *b02BodyRenderer) MinSize() fyne.Size { return r.body.MinSize() }

func (r *b02BodyRenderer) Refresh() {
	b := r.body
	r.border.FillColor = TokenColor(Border)
	r.border.Refresh()
	b.left.Refresh()
	if b.right != nil {
		if w, ok := b.right.(fyne.Widget); ok {
			w.Refresh()
		}
	}
	if sz := b.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *b02BodyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b02BodyRenderer) Destroy()                     {}

// ---------------- 左栏：标题 + 5 项自检 + 汇总 C15 ----------------

type b02LeftColumn struct {
	widget.BaseWidget

	title   *cfgSectionTitle
	list    *b02ListWidget
	summary *CyAlert
	compact bool
	rend    *b02LeftRenderer
}

func newB02LeftColumn(items []CheckItem, summary, tone string, compact bool) *b02LeftColumn {
	c := &b02LeftColumn{
		title:   newCfgSectionTitle(cyTr("b02.checkTitle"), cyTr("b02.checkSubtitle"), false),
		list:    newB02ListWidget(items, compact),
		compact: compact,
	}
	if strings.TrimSpace(summary) != "" {
		title, desc := b02SplitSummary(summary)
		c.summary = NewCyAlert(CyAlertOptions{
			Type:        b02SummaryAlertType(tone),
			Summary:     true,
			Title:       title,
			Description: desc,
		})
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *b02LeftColumn) HeightForWidth(width float32) float32 {
	if c == nil {
		return 0
	}
	if width <= 0 {
		width = b02FallbackLeftWidth()
	}
	y := float32(0)
	if c.title != nil {
		y += c.title.MinSize().Height + b02SectionGap
	}
	if c.list != nil {
		y += c.list.HeightForWidth(width)
	}
	if c.summary != nil {
		y += b02SummaryGap
		y += b02AlertHeightForWidth(c.summary, width)
	}
	return y
}

func b02FallbackLeftWidth() float32 {
	colW, _, _ := b02BodyColumns(b02BodyFallbackWidth())
	return colW
}

func (c *b02LeftColumn) MinSize() fyne.Size {
	return fyne.NewSize(0, c.HeightForWidth(b02FallbackLeftWidth()))
}

func (c *b02LeftColumn) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &b02LeftRenderer{col: c}
	objs := make([]fyne.CanvasObject, 0, 3)
	if c.title != nil {
		objs = append(objs, c.title)
	}
	if c.list != nil {
		objs = append(objs, c.list)
	}
	if c.summary != nil {
		objs = append(objs, c.summary)
	}
	r.objects = objs
	c.rend = r
	return r
}

type b02LeftRenderer struct {
	col     *b02LeftColumn
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b02LeftRenderer)(nil)

func (r *b02LeftRenderer) Layout(size fyne.Size) {
	c := r.col
	w := max32(size.Width, 0)
	y := float32(0)
	if c.title != nil {
		h := c.title.MinSize().Height
		c.title.Move(fyne.NewPos(0, y))
		c.title.Resize(fyne.NewSize(w, h))
		y += h + b02SectionGap
	}
	if c.list != nil {
		h := c.list.HeightForWidth(w)
		c.list.Move(fyne.NewPos(0, y))
		c.list.Resize(fyne.NewSize(w, h))
		y += h
	}
	if c.summary != nil {
		y += b02SummaryGap
		h := b02AlertHeightForWidth(c.summary, w)
		c.summary.Move(fyne.NewPos(0, y))
		c.summary.Resize(fyne.NewSize(w, h))
	}
}

func (r *b02LeftRenderer) MinSize() fyne.Size { return r.col.MinSize() }

func (r *b02LeftRenderer) Refresh() {
	c := r.col
	if c.title != nil {
		c.title.Refresh()
	}
	if c.list != nil {
		c.list.Refresh()
	}
	if c.summary != nil {
		c.summary.Refresh()
	}
	if sz := c.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *b02LeftRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b02LeftRenderer) Destroy()                     {}

func b02AlertHeightForWidth(a *CyAlert, width float32) float32 {
	if a == nil {
		return 0
	}
	m := cyAlertMetricsFor(a.summary)
	if width <= 0 {
		return a.MinSize().Height
	}
	textX := m.padH + m.iconSize + m.iconGap
	textW := width - m.padH - textX
	if textW < 0 {
		textW = 0
	}
	titleM := fyne.MeasureText(a.title, m.titleSize, fyne.TextStyle{Bold: true})
	textH := titleM.Height
	lines := cyAlertWrapLines(cyAlertParseRichText(a.description), m.descSize, textW)
	if len(lines) > 0 {
		textH += m.titleDescGap + float32(len(lines))*cyAlertLineHeight(m.descSize)
	}
	contentH := textH
	if m.iconSize > contentH {
		contentH = m.iconSize
	}
	h := contentH + 2*m.padV
	if m.minHeight > 0 && h < m.minHeight {
		h = m.minHeight
	}
	return h
}

// ---------------- 自检项列表 ----------------

type b02ListWidget struct {
	widget.BaseWidget

	rows    []*b02CheckRow
	compact bool
	rend    *b02ListRenderer
}

func newB02ListWidget(items []CheckItem, compact bool) *b02ListWidget {
	l := &b02ListWidget{compact: compact}
	l.rows = make([]*b02CheckRow, 0, len(items))
	for i, it := range items {
		l.rows = append(l.rows, newB02CheckRow(it, compact, i < len(items)-1))
	}
	l.ExtendBaseWidget(l)
	return l
}

func (l *b02ListWidget) innerWidth(listW float32) float32 {
	return max32(listW-2*b02ListBorder, 0)
}

func (l *b02ListWidget) HeightForWidth(width float32) float32 {
	if l == nil {
		return 0
	}
	if width <= 0 {
		width = b02FallbackLeftWidth()
	}
	innerW := l.innerWidth(width)
	h := 2 * b02ListBorder
	for _, row := range l.rows {
		h += row.HeightForWidth(innerW)
	}
	return h
}

func (l *b02ListWidget) MinSize() fyne.Size {
	return fyne.NewSize(0, l.HeightForWidth(b02FallbackLeftWidth()))
}

func (l *b02ListWidget) CreateRenderer() fyne.WidgetRenderer {
	l.ExtendBaseWidget(l)
	r := &b02ListRenderer{
		list: l,
		box:  canvas.NewRectangle(TokenColor(Surface)),
	}
	r.box.CornerRadius = b02ListRadius
	r.box.StrokeWidth = b02ListBorder
	r.box.StrokeColor = TokenColor(Border)
	objs := make([]fyne.CanvasObject, 0, 1+len(l.rows))
	objs = append(objs, r.box)
	for _, row := range l.rows {
		objs = append(objs, row)
	}
	r.objects = objs
	l.rend = r
	return r
}

type b02ListRenderer struct {
	list    *b02ListWidget
	box     *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b02ListRenderer)(nil)

func (r *b02ListRenderer) Layout(size fyne.Size) {
	l := r.list
	w := max32(size.Width, 0)
	h := l.HeightForWidth(w)
	r.box.FillColor = TokenColor(Surface)
	r.box.StrokeColor = TokenColor(Border)
	r.box.StrokeWidth = b02ListBorder
	r.box.CornerRadius = b02ListRadius
	r.box.Move(fyne.NewPos(0, 0))
	r.box.Resize(fyne.NewSize(w, max32(size.Height, h)))
	innerW := l.innerWidth(w)
	y := b02ListBorder
	for _, row := range l.rows {
		rh := row.HeightForWidth(innerW)
		row.Move(fyne.NewPos(b02ListBorder, y))
		row.Resize(fyne.NewSize(innerW, rh))
		y += rh
	}
}

func (r *b02ListRenderer) MinSize() fyne.Size { return r.list.MinSize() }

func (r *b02ListRenderer) Refresh() {
	r.box.FillColor = TokenColor(Surface)
	r.box.StrokeColor = TokenColor(Border)
	r.box.Refresh()
	for _, row := range r.list.rows {
		row.Refresh()
	}
	if sz := r.list.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *b02ListRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b02ListRenderer) Destroy()                     {}

// b02CheckRow 是单行自检项：状态图标盒 + 名称 + C09 徽标 + 说明。
type b02CheckRow struct {
	widget.BaseWidget

	name       string
	passed     bool
	note       string
	compact    bool
	showDivide bool

	tag  *CyStatusTag
	rend *b02CheckRowRenderer
}

func newB02CheckRow(it CheckItem, compact, showDivider bool) *b02CheckRow {
	row := &b02CheckRow{
		name:       it.Name,
		passed:     it.Passed,
		note:       it.Note,
		compact:    compact,
		showDivide: showDivider,
		tag:        NewCyStatusTag(""),
	}
	if row.passed {
		row.tag.SetTone("done")
		row.tag.SetLabel(cyTr("b02.pass"))
	} else {
		row.tag.SetTone("blocked")
		row.tag.SetLabel(cyTr("b02.fail"))
	}
	row.tag.SetSize("mini")
	row.ExtendBaseWidget(row)
	return row
}

func (r *b02CheckRow) padV() float32 {
	if r.compact {
		return b02RowPadVCompact
	}
	return b02RowPadVWide
}

func (r *b02CheckRow) noteLineHeight() float32 {
	return b02RowNoteFont * b02RowNoteLHFactor
}

func (r *b02CheckRow) textX() float32 {
	return b02RowPadH + b02RowIconBox + b02RowIconGap
}

func (r *b02CheckRow) noteWidth(rowW float32) float32 {
	return max32(rowW-r.textX()-b02RowPadH, 1)
}

func (r *b02CheckRow) nameLineHeight() float32 {
	nameH := fyne.MeasureText(r.name, b02RowNameFont, fyne.TextStyle{Bold: true}).Height
	tagH := r.tag.MinSize().Height
	if tagH > nameH {
		return tagH
	}
	return nameH
}

func (r *b02CheckRow) HeightForWidth(width float32) float32 {
	if r == nil {
		return 0
	}
	if width <= 0 {
		width = b02FallbackLeftWidth() - 2*b02ListBorder
	}
	innerH := max32(b02RowIconBox, r.nameLineHeight())
	if r.note != "" {
		lines := cyOptionWrapText(r.note, b02RowNoteFont, fyne.TextStyle{}, r.noteWidth(width))
		innerH = r.nameLineHeight() + b02RowNoteGap + float32(len(lines))*r.noteLineHeight()
		if b02RowIconBox > innerH {
			innerH = b02RowIconBox
		}
	}
	return 2*r.padV() + innerH
}

func (r *b02CheckRow) MinSize() fyne.Size {
	return fyne.NewSize(0, r.HeightForWidth(b02FallbackLeftWidth()-2*b02ListBorder))
}

func (r *b02CheckRow) CreateRenderer() fyne.WidgetRenderer {
	r.ExtendBaseWidget(r)
	iconName := "alert"
	iconColor := TokenColor(StatusBlocked)
	iconBg := TokenColor(StatusBlockedBg)
	if r.passed {
		iconName = "check"
		iconColor = TokenColor(StatusDone)
		iconBg = TokenColor(StatusDoneBg)
	}
	if iconBg == nil {
		iconBg = TokenColor(Surface2)
	}
	rend := &b02CheckRowRenderer{
		row:      r,
		divider:  canvas.NewRectangle(TokenColor(Border)),
		iconBox:  canvas.NewRectangle(iconBg),
		icon:     NewCyIcon(iconName, b02RowIconSize, iconColor),
		nameText: canvas.NewText(r.name, TokenColor(Text)),
		tag:      r.tag,
	}
	rend.iconBox.CornerRadius = b02RowIconRadius
	rend.nameText.TextSize = b02RowNameFont
	rend.nameText.TextStyle = fyne.TextStyle{Bold: true}
	rend.rebuildObjects()
	r.rend = rend
	return rend
}

type b02CheckRowRenderer struct {
	row       *b02CheckRow
	divider   *canvas.Rectangle
	iconBox   *canvas.Rectangle
	icon      *CyIcon
	nameText  *canvas.Text
	tag       *CyStatusTag
	noteTexts []*canvas.Text
	objects   []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b02CheckRowRenderer)(nil)

func (r *b02CheckRowRenderer) ensureNoteTexts(n int) []*canvas.Text {
	for len(r.noteTexts) < n {
		t := canvas.NewText("", TokenColor(Text2))
		t.TextSize = b02RowNoteFont
		r.noteTexts = append(r.noteTexts, t)
	}
	if len(r.noteTexts) > n {
		r.noteTexts = r.noteTexts[:n]
	}
	return r.noteTexts
}

func (r *b02CheckRowRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 5+len(r.noteTexts))
	objs = append(objs, r.iconBox, r.icon, r.nameText, r.tag)
	for _, t := range r.noteTexts {
		objs = append(objs, t)
	}
	if r.row.showDivide {
		objs = append(objs, r.divider)
	}
	r.objects = objs
}

func (r *b02CheckRowRenderer) applyColors() {
	row := r.row
	iconName := "alert"
	iconColor := TokenColor(StatusBlocked)
	iconBg := TokenColor(StatusBlockedBg)
	if row.passed {
		iconName = "check"
		iconColor = TokenColor(StatusDone)
		iconBg = TokenColor(StatusDoneBg)
		row.tag.SetTone("done")
		row.tag.SetLabel(cyTr("b02.pass"))
	} else {
		row.tag.SetTone("blocked")
		row.tag.SetLabel(cyTr("b02.fail"))
	}
	row.tag.SetSize("mini")
	if iconColor == nil {
		iconColor = TokenColor(Text2)
	}
	if iconBg == nil {
		iconBg = TokenColor(Surface2)
	}
	r.iconBox.FillColor = iconBg
	r.iconBox.Refresh()
	r.icon.SetName(iconName)
	r.icon.SetColor(iconColor)
	r.icon.SetSize(b02RowIconSize)
	r.nameText.Text = row.name
	r.nameText.TextSize = b02RowNameFont
	r.nameText.TextStyle = fyne.TextStyle{Bold: true}
	r.nameText.Color = TokenColor(Text)
	r.nameText.Refresh()
	r.divider.FillColor = TokenColor(Border)
	r.divider.Refresh()
}

func (r *b02CheckRowRenderer) Layout(size fyne.Size) {
	row := r.row
	w := max32(size.Width, 0)
	r.applyColors()
	padV := row.padV()
	textX := row.textX()

	// 图标盒 32×32 + 居中 18px 图标。
	r.iconBox.Move(fyne.NewPos(b02RowPadH, padV))
	r.iconBox.Resize(fyne.NewSize(b02RowIconBox, b02RowIconBox))
	r.iconBox.Refresh()
	r.icon.Move(fyne.NewPos(b02RowPadH+(b02RowIconBox-b02RowIconSize)/2, padV+(b02RowIconBox-b02RowIconSize)/2))
	r.icon.Resize(fyne.NewSize(b02RowIconSize, b02RowIconSize))

	// 名称 + C09 徽标。
	nameM := fyne.MeasureText(row.name, b02RowNameFont, fyne.TextStyle{Bold: true})
	nameLineH := row.nameLineHeight()
	nameY := padV + (nameLineH-nameM.Height)/2
	r.nameText.Move(fyne.NewPos(textX, nameY))
	r.nameText.Resize(fyne.NewSize(nameM.Width, nameM.Height))
	r.nameText.Refresh()

	tagSize := row.tag.MinSize()
	tagX := textX + nameM.Width + b02RowNameTagGap
	tagY := padV + (nameLineH-tagSize.Height)/2
	row.tag.Move(fyne.NewPos(tagX, tagY))
	row.tag.Resize(tagSize)

	// 说明文本（按宽度换行）。
	var lines []string
	if row.note != "" {
		lines = cyOptionWrapText(row.note, b02RowNoteFont, fyne.TextStyle{}, row.noteWidth(w))
	}
	texts := r.ensureNoteTexts(len(lines))
	lineH := row.noteLineHeight()
	y := padV + nameLineH + b02RowNoteGap
	for i, t := range texts {
		t.Text = lines[i]
		t.TextSize = b02RowNoteFont
		t.Color = TokenColor(Text2)
		t.TextStyle = fyne.TextStyle{}
		tw := fyne.MeasureText(lines[i], b02RowNoteFont, fyne.TextStyle{}).Width
		t.Move(fyne.NewPos(textX, y+float32(i)*lineH))
		t.Resize(fyne.NewSize(tw, lineH))
		t.Refresh()
	}

	// 行间分隔线。
	if row.showDivide {
		r.divider.Move(fyne.NewPos(0, max32(size.Height, row.HeightForWidth(w))-b02RowDividerW))
		r.divider.Resize(fyne.NewSize(w, b02RowDividerW))
	}
	r.rebuildObjects()
}

func (r *b02CheckRowRenderer) MinSize() fyne.Size { return r.row.MinSize() }

func (r *b02CheckRowRenderer) Refresh() {
	row := r.row
	r.applyColors()
	r.iconBox.CornerRadius = b02RowIconRadius
	r.iconBox.Refresh()
	row.tag.Refresh()
	if sz := row.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
		return
	}
	r.Layout(fyne.NewSize(row.MinSize().Width, row.MinSize().Height))
}

func (r *b02CheckRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *b02CheckRowRenderer) Destroy()                     {}
