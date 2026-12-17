package ui

import (
	"image/color"
	"log"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C14 CyEmpty 空状态（规格 §5 C14 / 附录 A C14）。
//
// 空态占位：图标块 + 标题 + 说明，水平居中；无状态、无事件、无 setter，
// 内容变化由控制器重建实例或调用 Refresh()。

const (
	cyEmptyBlockSizeWide    float32 = 48
	cyEmptyBlockSizeCompact float32 = 36
	cyEmptyIconSizeWide     float32 = 40
	cyEmptyIconSizeCompact  float32 = 28
	cyEmptyPadVWide         float32 = 24
	cyEmptyPadVCompact      float32 = 14
	cyEmptyPadH             float32 = 24
	cyEmptyTitleSize        float32 = 14
	cyEmptyDescSize         float32 = 12.5
	cyEmptyIconTitleGapWide float32 = 10
	cyEmptyIconTitleGapComp float32 = 8
	cyEmptyTitleDescGapWide float32 = 6
	cyEmptyTitleDescGapComp float32 = 4
	cyEmptyMinHeightWide    float32 = 150
	cyEmptyMinHeightCompact float32 = 130
	cyEmptyBlockRadius      float32 = 12
)

// cyEmptyIconColor 取规格 §5 C14 实现要点声明的图标色 #aab5c4
// （规格 §5 参数表外部色值，集中声明，禁止散落硬编码）。
var cyEmptyIconColor = color.NRGBA{R: 0xaa, G: 0xb5, B: 0xc4, A: 0xff}

// CyEmptyOptions 是 C14 CyEmpty 的构造参数（使用说明 §5.1）。
type CyEmptyOptions struct {
	Icon        string
	Title       string
	Description string
	Compact     bool
}

// CyEmpty 是空状态占位组件。
type CyEmpty struct {
	widget.BaseWidget

	icon        string
	title       string
	description string
	compact     bool

	rend *cyEmptyRenderer
}

// NewCyEmpty 构造空状态组件。Icon 为空取默认 "box"，表外图标名回退 info 并记调试日志。
func NewCyEmpty(o CyEmptyOptions) *CyEmpty {
	icon := o.Icon
	if icon == "" {
		icon = "box"
	} else if !cyIsIconName(icon) {
		log.Printf("[C14] unknown Icon %q, fallback to %q", icon, "info")
		icon = "info"
	}
	e := &CyEmpty{
		icon:        icon,
		title:       o.Title,
		description: o.Description,
		compact:     o.Compact,
	}
	e.ExtendBaseWidget(e)
	return e
}

func cyEmptyMetrics(compact bool) (block, iconSize, padV, padH, gap1, gap2, minH float32) {
	if compact {
		return cyEmptyBlockSizeCompact, cyEmptyIconSizeCompact, cyEmptyPadVCompact, cyEmptyPadH,
			cyEmptyIconTitleGapComp, cyEmptyTitleDescGapComp, cyEmptyMinHeightCompact
	}
	return cyEmptyBlockSizeWide, cyEmptyIconSizeWide, cyEmptyPadVWide, cyEmptyPadH,
		cyEmptyIconTitleGapWide, cyEmptyTitleDescGapWide, cyEmptyMinHeightWide
}

// cyEmptyWrapLines 按可用宽度对说明文本做按字符换行（保留显式 \n）。
// maxWidth <= 0 时不做自动换行。
func cyEmptyWrapLines(text string, fontSize float32, style fyne.TextStyle, maxWidth float32) []string {
	if text == "" {
		return nil
	}
	paragraphs := strings.Split(text, "\n")
	var lines []string
	for _, para := range paragraphs {
		if para == "" {
			lines = append(lines, "")
			continue
		}
		if maxWidth <= 0 || fyne.MeasureText(para, fontSize, style).Width <= maxWidth {
			lines = append(lines, para)
			continue
		}
		runes := []rune(para)
		start := 0
		for start < len(runes) {
			end := start + 1
			for end <= len(runes) {
				if fyne.MeasureText(string(runes[start:end]), fontSize, style).Width > maxWidth {
					break
				}
				end++
			}
			// end 是首个超界的下标；至少保留一个字符，避免死循环。
			cut := end - 1
			if cut <= start {
				cut = start + 1
			}
			if cut > len(runes) {
				cut = len(runes)
			}
			lines = append(lines, string(runes[start:cut]))
			start = cut
		}
	}
	return lines
}

// CreateRenderer 创建空态渲染器。
func (e *CyEmpty) CreateRenderer() fyne.WidgetRenderer {
	e.ExtendBaseWidget(e)
	_, iconSize, _, _, _, _, _ := cyEmptyMetrics(e.compact)
	icon := canvas.NewImageFromResource(cyIconResource(e.icon, cyEmptyIconColor, cyIconDefaultStroke))
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSize(iconSize, iconSize))
	r := &cyEmptyRenderer{
		empty: e,
		block: canvas.NewRectangle(TokenColor(Surface2)),
		icon:  icon,
		title: canvas.NewText(e.title, TokenColor(Text2)),
	}
	r.title.TextStyle = fyne.TextStyle{Bold: true}
	r.title.TextSize = cyEmptyTitleSize
	r.title.Alignment = fyne.TextAlignCenter
	e.rend = r
	r.Refresh()
	return r
}

type cyEmptyRenderer struct {
	empty *CyEmpty

	block *canvas.Rectangle
	icon  *canvas.Image
	title *canvas.Text
	desc  []*canvas.Text

	lines   []string
	objects []fyne.CanvasObject
}

func (r *cyEmptyRenderer) ensureDesc(lines []string) {
	same := len(lines) == len(r.lines)
	if same {
		for i := range lines {
			if lines[i] != r.lines[i] {
				same = false
				break
			}
		}
	}
	if same && r.objects != nil && len(r.desc) == len(lines) {
		return
	}
	r.lines = append([]string(nil), lines...)
	r.desc = make([]*canvas.Text, len(lines))
	r.objects = make([]fyne.CanvasObject, 0, 3+len(lines))
	r.objects = append(r.objects, r.block, r.icon, r.title)
	for i, line := range lines {
		t := canvas.NewText(line, TokenColor(Text3))
		t.TextSize = cyEmptyDescSize
		t.Alignment = fyne.TextAlignCenter
		r.desc[i] = t
		r.objects = append(r.objects, t)
	}
}

func (r *cyEmptyRenderer) Refresh() {
	e := r.empty
	r.block.FillColor = TokenColor(Surface2)
	r.block.StrokeColor = TokenColor(Border)
	r.block.StrokeWidth = 1
	r.block.CornerRadius = cyEmptyBlockRadius
	if r.block.FillColor == nil {
		r.block.FillColor = color.White
	}
	if r.block.StrokeColor == nil {
		r.block.StrokeColor = color.Black
	}
	iconSize := cyEmptyIconSizeWide
	if e.compact {
		iconSize = cyEmptyIconSizeCompact
	}
	res := cyIconResource(e.icon, cyEmptyIconColor, cyIconDefaultStroke)
	if r.icon.Resource != res {
		r.icon.Resource = res
		r.icon.Image = nil
	}
	r.icon.FillMode = canvas.ImageFillContain
	r.icon.SetMinSize(fyne.NewSize(iconSize, iconSize))
	r.title.Text = e.title
	r.title.Color = TokenColor(Text2)
	if r.title.Color == nil {
		r.title.Color = color.Black
	}
	r.title.TextSize = cyEmptyTitleSize
	r.title.TextStyle = fyne.TextStyle{Bold: true}
	r.title.Alignment = fyne.TextAlignCenter

	width := e.Size().Width
	maxTextW := float32(0)
	if width > 0 {
		maxTextW = width - 2*cyEmptyPadH
		if maxTextW < 0 {
			maxTextW = 0
		}
	}
	lines := cyEmptyWrapLines(e.description, cyEmptyDescSize, fyne.TextStyle{}, maxTextW)
	r.ensureDesc(lines)
	for _, t := range r.desc {
		t.Color = TokenColor(Text3)
		if t.Color == nil {
			t.Color = color.Black
		}
		t.TextSize = cyEmptyDescSize
		t.Alignment = fyne.TextAlignCenter
	}
	r.block.Refresh()
	r.icon.Refresh()
	r.title.Refresh()
	for _, t := range r.desc {
		t.Refresh()
	}
	if width > 0 || e.Size().Height > 0 {
		r.Layout(e.Size())
	}
}

func (r *cyEmptyRenderer) Layout(size fyne.Size) {
	e := r.empty
	blockSize, iconSize, padV, padH, gap1, gap2, _ := cyEmptyMetrics(e.compact)

	textWidth := size.Width - 2*padH
	if textWidth < 0 {
		textWidth = 0
	}
	lines := cyEmptyWrapLines(e.description, cyEmptyDescSize, fyne.TextStyle{}, textWidth)
	r.ensureDesc(lines)

	titleStyle := fyne.TextStyle{Bold: true}
	titleM := fyne.MeasureText(e.title, cyEmptyTitleSize, titleStyle)
	descM := fyne.MeasureText("国", cyEmptyDescSize, fyne.TextStyle{})
	lineH := descM.Height
	if lineH <= 0 {
		lineH = cyEmptyDescSize * 1.4
	}

	descBlockH := float32(0)
	if len(lines) > 0 {
		descBlockH = float32(len(lines)) * lineH
	}
	contentH := blockSize + gap1 + titleM.Height
	if len(lines) > 0 {
		contentH += gap2 + descBlockH
	}
	top := padV
	_ = contentH

	bx := (size.Width - blockSize) / 2
	r.block.Move(fyne.NewPos(bx, top))
	r.block.Resize(fyne.NewSize(blockSize, blockSize))

	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.icon.Move(fyne.NewPos(bx+(blockSize-iconSize)/2, top+(blockSize-iconSize)/2))

	y := top + blockSize + gap1
	r.title.Move(fyne.NewPos((size.Width-titleM.Width)/2, y))
	r.title.Resize(fyne.NewSize(titleM.Width, titleM.Height))
	y += titleM.Height
	if len(lines) > 0 {
		y += gap2
		for i, line := range lines {
			t := r.desc[i]
			w := fyne.MeasureText(line, cyEmptyDescSize, fyne.TextStyle{}).Width
			t.Move(fyne.NewPos((size.Width-w)/2, y+float32(i)*lineH))
			t.Resize(fyne.NewSize(w, lineH))
		}
	}
}

func (r *cyEmptyRenderer) MinSize() fyne.Size {
	e := r.empty
	blockSize, _, padV, padH, gap1, gap2, minH := cyEmptyMetrics(e.compact)
	titleM := fyne.MeasureText(e.title, cyEmptyTitleSize, fyne.TextStyle{Bold: true})
	maxW := blockSize
	if titleM.Width > maxW {
		maxW = titleM.Width
	}
	lines := cyEmptyWrapLines(e.description, cyEmptyDescSize, fyne.TextStyle{}, 0)
	descM := fyne.MeasureText("国", cyEmptyDescSize, fyne.TextStyle{})
	lineH := descM.Height
	if lineH <= 0 {
		lineH = cyEmptyDescSize * 1.4
	}
	for _, line := range lines {
		if w := fyne.MeasureText(line, cyEmptyDescSize, fyne.TextStyle{}).Width; w > maxW {
			maxW = w
		}
	}
	w := maxW + 2*padH
	h := 2*padV + blockSize + gap1 + titleM.Height
	if len(lines) > 0 {
		h += gap2 + float32(len(lines))*lineH
	}
	if h < minH {
		h = minH
	}
	return fyne.NewSize(w, h)
}

func (r *cyEmptyRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyEmptyRenderer) Destroy() {}
