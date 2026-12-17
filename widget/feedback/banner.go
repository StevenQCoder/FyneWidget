package feedback

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/triwin/TriwinFyneWidget/theme"
)

const bannerAccentWidth float32 = 4

// Banner 是内联反馈横幅，用于在页面或表单内展示信息、成功、警告或错误提示。
//
// Banner 不自行管理显隐；如提供 SetOnDismiss 回调，由调用方在回调中决定隐藏或移除它。
type Banner struct {
	widget.BaseWidget

	title     string
	message   string
	tone      theme.Tone
	onDismiss func()
}

// NewBanner 创建横幅。title 与 message 均可为空；tone 决定图标、强调条与背景色。
func NewBanner(title, message string, tone theme.Tone) *Banner {
	b := &Banner{
		title:   title,
		message: message,
		tone:    tone,
	}
	b.ExtendBaseWidget(b)
	return b
}

// SetTitle 更新横幅标题。
func (b *Banner) SetTitle(title string) {
	b.title = title
	b.Refresh()
}

// SetMessage 更新横幅正文。
func (b *Banner) SetMessage(message string) {
	b.message = message
	b.Refresh()
}

// SetTone 更新横幅语义色调。
func (b *Banner) SetTone(tone theme.Tone) {
	b.tone = tone
	b.Refresh()
}

// SetOnDismiss 设置关闭按钮回调；传入 nil 表示不显示关闭按钮。
func (b *Banner) SetOnDismiss(fn func()) {
	b.onDismiss = fn
	b.Refresh()
}

// CreateRenderer 创建横幅渲染器。
func (b *Banner) CreateRenderer() fyne.WidgetRenderer {
	r := &bannerRenderer{
		banner: b,
		bg:     canvas.NewRectangle(color.Transparent),
	}
	r.root = container.NewStack(r.bg)
	r.Refresh()
	return r
}

type bannerRenderer struct {
	banner *Banner
	bg     *canvas.Rectangle
	root   *fyne.Container
}

func (r *bannerRenderer) Refresh() {
	b := r.banner
	r.bg.FillColor = theme.ToneBackground(b.tone)
	r.bg.CornerRadius = fynetheme.Size(fynetheme.SizeNameInputRadius)

	title := widget.NewLabelWithStyle(b.title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.Wrapping = fyne.TextWrapWord
	title.Hidden = b.title == ""

	message := widget.NewLabel(b.message)
	message.Wrapping = fyne.TextWrapWord
	message.Hidden = b.message == ""

	labels := container.NewVBox(title, message)

	icon := widget.NewIcon(toneIcon(b.tone))
	iconBox := container.NewVBox(container.NewPadded(icon), layout.NewSpacer())

	var right fyne.CanvasObject
	if b.onDismiss != nil {
		closeBtn := widget.NewButtonWithIcon("", fynetheme.CancelIcon(), func() {
			if fn := b.onDismiss; fn != nil {
				fn()
			}
		})
		closeBtn.Importance = widget.LowImportance
		right = container.NewVBox(closeBtn, layout.NewSpacer())
	}

	header := container.NewBorder(nil, nil, iconBox, right, labels)

	accent := canvas.NewRectangle(theme.ToneColor(b.tone))
	accent.CornerRadius = bannerAccentWidth / 2
	accent.SetMinSize(fyne.NewSize(bannerAccentWidth, 1))

	body := container.NewBorder(nil, nil, accent, nil, header)
	pad := fynetheme.Size(fynetheme.SizeNameInnerPadding)
	padded := container.New(layout.NewCustomPaddedLayout(pad, pad, pad, pad), body)

	r.root.Objects = []fyne.CanvasObject{r.bg, padded}
	r.root.Refresh()
}

func toneIcon(tone theme.Tone) fyne.Resource {
	switch tone {
	case theme.ToneSuccess:
		return fynetheme.ConfirmIcon()
	case theme.ToneWarning:
		return fynetheme.WarningIcon()
	case theme.ToneDanger:
		return fynetheme.ErrorIcon()
	default:
		return fynetheme.InfoIcon()
	}
}

func (r *bannerRenderer) Layout(size fyne.Size) {
	r.root.Resize(size)
}

func (r *bannerRenderer) MinSize() fyne.Size {
	return r.root.MinSize()
}

func (r *bannerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root}
}

func (r *bannerRenderer) Destroy() {}
