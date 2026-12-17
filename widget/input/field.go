package input

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// FormField 为任意输入控件统一添加标签、帮助文本与错误提示。
//
// 错误提示优先于帮助文本显示；两者都为空时不占位。
type FormField struct {
	widget.BaseWidget

	label   string
	helper  string
	errText string
	field   fyne.CanvasObject
}

// NewFormField 创建表单字段。label 可为空；field 通常是 Entry、Select 等输入控件。
func NewFormField(label string, field fyne.CanvasObject) *FormField {
	f := &FormField{
		label: label,
		field: field,
	}
	f.ExtendBaseWidget(f)
	return f
}

// SetLabel 更新字段标签。
func (f *FormField) SetLabel(label string) {
	f.label = label
	f.Refresh()
}

// SetHelper 设置帮助文本。错误提示存在时错误提示优先生效。
func (f *FormField) SetHelper(text string) {
	f.helper = text
	f.Refresh()
}

// SetError 设置错误提示；传入空字符串等同于 ClearError。
func (f *FormField) SetError(message string) {
	f.errText = message
	f.Refresh()
}

// ClearError 清除错误提示并恢复显示帮助文本。
func (f *FormField) ClearError() {
	f.SetError("")
}

// SetField 替换字段内部的输入控件。
func (f *FormField) SetField(field fyne.CanvasObject) {
	f.field = field
	f.Refresh()
}

// CreateRenderer 创建表单字段渲染器。
func (f *FormField) CreateRenderer() fyne.WidgetRenderer {
	r := &fieldRenderer{
		fieldWidget: f,
		root:        container.NewVBox(),
	}
	r.label = widget.NewLabelWithStyle(f.label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	r.message = widget.NewLabel("")
	r.message.SizeName = fynetheme.SizeNameCaptionText
	r.message.Wrapping = fyne.TextWrapWord
	r.Refresh()
	return r
}

type fieldRenderer struct {
	fieldWidget *FormField
	root        *fyne.Container
	label       *widget.Label
	message     *widget.Label
}

func (r *fieldRenderer) Refresh() {
	f := r.fieldWidget

	r.label.Text = f.label
	r.label.Hidden = f.label == ""
	r.label.Refresh()

	showMessage := false
	switch {
	case f.errText != "":
		r.message.Text = f.errText
		r.message.Importance = widget.DangerImportance
		showMessage = true
	case f.helper != "":
		r.message.Text = f.helper
		r.message.Importance = widget.LowImportance
		showMessage = true
	}
	r.message.Hidden = !showMessage
	r.message.Refresh()

	objects := make([]fyne.CanvasObject, 0, 3)
	if !r.label.Hidden {
		objects = append(objects, r.label)
	}
	if f.field != nil {
		objects = append(objects, f.field)
	}
	if showMessage {
		objects = append(objects, r.message)
	}
	r.root.Objects = objects
	r.root.Refresh()
}

func (r *fieldRenderer) Layout(size fyne.Size) {
	r.root.Resize(size)
}

func (r *fieldRenderer) MinSize() fyne.Size {
	return r.root.MinSize()
}

func (r *fieldRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root}
}

func (r *fieldRenderer) Destroy() {}
