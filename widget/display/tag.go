package display

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/triwin/TriwinFyneWidget/theme"
)

// Tag 是用于展示状态、分类或标签的胶囊样式小组件。
type Tag struct {
	widget.BaseWidget

	text string
	tone theme.Tone
}

// NewTag 创建标签；tone 决定前景色与浅色背景。
func NewTag(text string, tone theme.Tone) *Tag {
	t := &Tag{text: text, tone: tone}
	t.ExtendBaseWidget(t)
	return t
}

// SetText 更新标签文本。
func (t *Tag) SetText(text string) {
	t.text = text
	t.Refresh()
}

// SetTone 更新标签语义色调。
func (t *Tag) SetTone(tone theme.Tone) {
	t.tone = tone
	t.Refresh()
}

// CreateRenderer 创建标签渲染器。
func (t *Tag) CreateRenderer() fyne.WidgetRenderer {
	r := &tagRenderer{
		tag:   t,
		bg:    canvas.NewRectangle(color.Transparent),
		label: canvas.NewText("", color.Black),
	}
	r.objects = []fyne.CanvasObject{r.bg, r.label}
	r.Refresh()
	return r
}

type tagRenderer struct {
	tag     *Tag
	bg      *canvas.Rectangle
	label   *canvas.Text
	objects []fyne.CanvasObject
}

func (r *tagRenderer) Refresh() {
	r.label.Text = r.tag.text
	r.label.TextSize = fynetheme.Size(fynetheme.SizeNameCaptionText)
	r.label.Color = theme.ToneColor(r.tag.tone)
	r.bg.FillColor = theme.ToneBackground(r.tag.tone)

	r.label.Refresh()
	r.bg.Refresh()
	r.Layout(r.tag.Size())
}

func (r *tagRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.CornerRadius = size.Height / 2

	textSize := r.label.MinSize()
	r.label.Resize(textSize)
	r.label.Move(fyne.NewPos(
		float32(math.Max(float64(size.Width-textSize.Width)/2, 0)),
		float32(math.Max(float64(size.Height-textSize.Height)/2, 0)),
	))
}

func (r *tagRenderer) MinSize() fyne.Size {
	textSize := r.label.MinSize()
	hPad := fynetheme.Size(fynetheme.SizeNamePadding) * 2
	vPad := fynetheme.Size(fynetheme.SizeNamePadding) / 2
	return fyne.NewSize(textSize.Width+hPad*2, textSize.Height+vPad*2)
}

func (r *tagRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *tagRenderer) Destroy() {}
