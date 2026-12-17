// Package theme 提供 TriwinFyneWidget 的设计令牌（Design Tokens）与可选品牌主题。
//
// 组件库中的组件默认跟随应用当前主题；如希望统一主色、成功色、警告色和错误色，
// 可在创建应用后调用：
//
//	app.Settings().SetTheme(theme.New())
package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// Tone 表示组件的语义色调，用于标签、提示横幅等需要表达状态的元素。
type Tone int

const (
	// ToneNeutral 中性色，用于无明确语义的状态。
	ToneNeutral Tone = iota
	// TonePrimary 主色，用于信息提示或强调内容。
	TonePrimary
	// ToneSuccess 成功状态。
	ToneSuccess
	// ToneWarning 警告状态。
	ToneWarning
	// ToneDanger 错误或危险状态。
	ToneDanger
)

// String 返回 Tone 的可读名称，便于日志与测试输出。
func (t Tone) String() string {
	switch t {
	case TonePrimary:
		return "primary"
	case ToneSuccess:
		return "success"
	case ToneWarning:
		return "warning"
	case ToneDanger:
		return "danger"
	default:
		return "neutral"
	}
}

// ColorSet 定义某一主题变体（浅色或深色）下的语义色。
type ColorSet struct {
	Primary color.Color
	Success color.Color
	Warning color.Color
	Danger  color.Color
}

// Palette 定义浅色与深色两套语义色。
type Palette struct {
	Light ColorSet
	Dark  ColorSet
}

// DefaultPalette 返回组件库内置调色板（兼顾浅色与深色背景上的可读性）。
func DefaultPalette() Palette {
	return Palette{
		Light: ColorSet{
			Primary: color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff},
			Success: color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff},
			Warning: color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff},
			Danger:  color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff},
		},
		Dark: ColorSet{
			Primary: color.NRGBA{R: 0x60, G: 0xa5, B: 0xfa, A: 0xff},
			Success: color.NRGBA{R: 0x4a, G: 0xde, B: 0x80, A: 0xff},
			Warning: color.NRGBA{R: 0xfb, G: 0xbf, B: 0x24, A: 0xff},
			Danger:  color.NRGBA{R: 0xf8, G: 0x71, B: 0x71, A: 0xff},
		},
	}
}

type appTheme struct {
	fyne.Theme
	palette Palette
}

// New 返回基于 Fyne 默认主题、使用内置调色板的主题。
func New() fyne.Theme {
	return NewWithPalette(DefaultPalette())
}

// NewWithPalette 返回使用自定义调色板的主题，其余令牌（字体、图标、尺寸、中性色）沿用 Fyne 默认主题。
func NewWithPalette(p Palette) fyne.Theme {
	return &appTheme{
		Theme:   fynetheme.DefaultTheme(),
		palette: p,
	}
}

// Color 覆盖 Fyne 主题中的语义色，其余颜色委托给底层主题。
func (t *appTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	colors := t.palette.Light
	if variant == fynetheme.VariantDark {
		colors = t.palette.Dark
	}

	switch name {
	case fynetheme.ColorNamePrimary, fynetheme.ColorNameHyperlink:
		return colors.Primary
	case fynetheme.ColorNameSuccess:
		return colors.Success
	case fynetheme.ColorNameWarning:
		return colors.Warning
	case fynetheme.ColorNameError:
		return colors.Danger
	default:
		return t.Theme.Color(name, variant)
	}
}

// ToneColor 返回语义色调在当前主题下的前景色。
func ToneColor(tone Tone) color.Color {
	switch tone {
	case TonePrimary:
		return fynetheme.Color(fynetheme.ColorNamePrimary)
	case ToneSuccess:
		return fynetheme.Color(fynetheme.ColorNameSuccess)
	case ToneWarning:
		return fynetheme.Color(fynetheme.ColorNameWarning)
	case ToneDanger:
		return fynetheme.Color(fynetheme.ColorNameError)
	default:
		return fynetheme.Color(fynetheme.ColorNameForeground)
	}
}

// ToneBackground 返回语义色调的浅色背景，用于标签、横幅等容器。
// 中性色使用主题的按钮背景色，其余色调使用前景色约 12% 不透明度的叠加色。
func ToneBackground(tone Tone) color.Color {
	if tone == ToneNeutral {
		return fynetheme.Color(fynetheme.ColorNameButton)
	}
	return WithAlpha(ToneColor(tone), 0x1f)
}

// WithAlpha 返回保留原 RGB 通道、替换 Alpha 通道（0-255）的颜色。
func WithAlpha(c color.Color, alpha uint8) color.Color {
	if c == nil {
		return color.Transparent
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = alpha
	return n
}
