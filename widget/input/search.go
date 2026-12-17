package input

import (
	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// SearchEntry 是带搜索图标与一键清除按钮的搜索输入框。
//
// 搜索框本身不执行查询，由调用方通过 OnSearch / OnChanged 回调驱动业务逻辑。
type SearchEntry struct {
	widget.BaseWidget

	// OnSearch 在用户按下回车提交查询或点击清除按钮清空查询时触发。
	OnSearch func(query string)
	// OnChanged 在查询文本每次变化时触发（包括程序调用 SetText）。
	OnChanged func(query string)

	entry *widget.Entry
	clear *widget.Button
}

// NewSearchEntry 创建搜索输入框，placeholder 为未输入时的占位提示。
func NewSearchEntry(placeholder string) *SearchEntry {
	s := &SearchEntry{}

	entry := widget.NewEntry()
	entry.PlaceHolder = placeholder
	entry.Icon = fynetheme.SearchIcon()
	entry.OnChanged = s.handleChanged
	entry.OnSubmitted = s.handleSubmitted

	clear := widget.NewButtonWithIcon("", fynetheme.ContentClearIcon(), nil)
	clear.Importance = widget.LowImportance
	clear.OnTapped = s.clearQuery
	clear.Hidden = true
	entry.ActionItem = clear

	s.entry = entry
	s.clear = clear
	s.ExtendBaseWidget(s)
	return s
}

// Text 返回当前查询文本。
func (s *SearchEntry) Text() string {
	return s.entry.Text
}

// SetText 设置查询文本；文本变化时会触发 OnChanged，但不会触发 OnSearch。
func (s *SearchEntry) SetText(text string) {
	s.entry.SetText(text)
}

// Entry 返回底层 *widget.Entry，便于调用方按需进行焦点、禁用等原生能力控制。
func (s *SearchEntry) Entry() *widget.Entry {
	return s.entry
}

func (s *SearchEntry) handleChanged(text string) {
	if text == "" {
		s.clear.Hide()
	} else {
		s.clear.Show()
	}
	if s.OnChanged != nil {
		s.OnChanged(text)
	}
}

func (s *SearchEntry) handleSubmitted(text string) {
	if s.OnSearch != nil {
		s.OnSearch(text)
	}
}

func (s *SearchEntry) clearQuery() {
	if s.entry.Text == "" {
		return
	}
	s.entry.SetText("")
	if s.OnSearch != nil {
		s.OnSearch("")
	}
}

// CreateRenderer 创建搜索输入框渲染器。
func (s *SearchEntry) CreateRenderer() fyne.WidgetRenderer {
	return &searchRenderer{
		entry:   s.entry,
		objects: []fyne.CanvasObject{s.entry},
	}
}

type searchRenderer struct {
	entry   *widget.Entry
	objects []fyne.CanvasObject
}

func (r *searchRenderer) Layout(size fyne.Size) {
	r.entry.Resize(size)
	r.entry.Move(fyne.NewPos(0, 0))
}

func (r *searchRenderer) MinSize() fyne.Size {
	return r.entry.MinSize()
}

func (r *searchRenderer) Refresh() {
	r.entry.Refresh()
}

func (r *searchRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *searchRenderer) Destroy() {}
