package button

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Option 用于定制按钮的外观或初始状态。
type Option func(*widget.Button)

// WithIcon 为按钮设置前置图标。
func WithIcon(icon fyne.Resource) Option {
	return func(b *widget.Button) {
		b.Icon = icon
		b.IconPlacement = widget.ButtonIconLeadingText
	}
}

// WithAlignment 设置按钮内容（图标与文字）的对齐方式。
func WithAlignment(alignment widget.ButtonAlign) Option {
	return func(b *widget.Button) {
		b.Alignment = alignment
	}
}

// WithDisabled 设置按钮初始是否禁用。
func WithDisabled(disabled bool) Option {
	return func(b *widget.Button) {
		if disabled {
			b.Disable()
			return
		}
		b.Enable()
	}
}

func newButton(text string, importance widget.Importance, tapped func(), opts ...Option) *widget.Button {
	b := widget.NewButton(text, tapped)
	b.Importance = importance
	for _, opt := range opts {
		if opt != nil {
			opt(b)
		}
	}
	return b
}

// Primary 创建主操作按钮（高强调，通常用于确认、保存、提交等主要动作）。
func Primary(text string, tapped func(), opts ...Option) *widget.Button {
	return newButton(text, widget.HighImportance, tapped, opts...)
}

// Secondary 创建次操作按钮（标准强调，用于取消、返回等常规动作）。
func Secondary(text string, tapped func(), opts ...Option) *widget.Button {
	return newButton(text, widget.MediumImportance, tapped, opts...)
}

// Subtle 创建低强调按钮（幽灵按钮，用于弱化展示的辅助操作）。
func Subtle(text string, tapped func(), opts ...Option) *widget.Button {
	return newButton(text, widget.LowImportance, tapped, opts...)
}

// Success 创建成功语义按钮（用于完成、通过等正向操作）。
func Success(text string, tapped func(), opts ...Option) *widget.Button {
	return newButton(text, widget.SuccessImportance, tapped, opts...)
}

// Warning 创建警告语义按钮（用于需要用户留意的操作）。
func Warning(text string, tapped func(), opts ...Option) *widget.Button {
	return newButton(text, widget.WarningImportance, tapped, opts...)
}

// Danger 创建危险语义按钮（用于删除、清空、撤销等不可逆操作）。
func Danger(text string, tapped func(), opts ...Option) *widget.Button {
	return newButton(text, widget.DangerImportance, tapped, opts...)
}
