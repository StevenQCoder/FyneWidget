package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
)

// Token 是规格书 §1.3 设计令牌的标识。
type Token string

// 规格书 §1.3 颜色令牌（字段名为令牌的驼峰写法）。
const (
	Bg Token = "bg"

	Surface      Token = "surface"
	Surface2     Token = "surface2"
	Border       Token = "border"
	BorderStrong Token = "borderStrong"

	Text  Token = "text"
	Text2 Token = "text2"
	Text3 Token = "text3"

	Primary           Token = "primary"
	PrimaryDark       Token = "primaryDark"
	PrimarySoft       Token = "primarySoft"
	PrimaryBorder     Token = "primaryBorder"
	PrimaryBorderSoft Token = "primaryBorderSoft"

	Bar      Token = "bar"
	Bar2     Token = "bar2"
	BarLine  Token = "barLine"
	BarText  Token = "barText"
	BarClock Token = "barClock"
	BarMeta  Token = "barMeta"

	StatusRunning    Token = "statusRunning"
	StatusRunningBg  Token = "statusRunningBg"
	StatusQueued     Token = "statusQueued"
	StatusQueuedBg   Token = "statusQueuedBg"
	StatusPriority   Token = "statusPriority"
	StatusPriorityBg Token = "statusPriorityBg"
	StatusDone       Token = "statusDone"
	StatusDoneBg     Token = "statusDoneBg"
	StatusBlocked    Token = "statusBlocked"
	StatusBlockedBg  Token = "statusBlockedBg"

	AlertWarnBg      Token = "alertWarnBg"
	AlertWarnBorder  Token = "alertWarnBorder"
	AlertWarnText    Token = "alertWarnText"
	AlertErrorBg     Token = "alertErrorBg"
	AlertErrorBorder Token = "alertErrorBorder"
	AlertErrorText   Token = "alertErrorText"
	AlertOkBg        Token = "alertOkBg"
	AlertOkBorder    Token = "alertOkBorder"
	AlertOkText      Token = "alertOkText"
	AlertInfoBg      Token = "alertInfoBg"
	AlertInfoBorder  Token = "alertInfoBorder"
	AlertInfoText    Token = "alertInfoText"

	Mask          Token = "mask"
	ScrollBar     Token = "scrollBar"
	Disabled      Token = "disabled"
	Hover         Token = "hover"
	Selection     Token = "selection"
	ProgressFrom  Token = "progressFrom"
	ProgressTo    Token = "progressTo"
	BarActiveFrom Token = "barActiveFrom"
	BarActiveTo   Token = "barActiveTo"
)

var defaultCyTokenColors = map[Token]color.Color{
	Bg: color.NRGBA{R: 0xf4, G: 0xf6, B: 0xfa, A: 0xff},

	Surface:      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
	Surface2:     color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff},
	Border:       color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff},
	BorderStrong: color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff},

	Text:  color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff},
	Text2: color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff},
	Text3: color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff},

	Primary:           color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff},
	PrimaryDark:       color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff},
	PrimarySoft:       color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff},
	PrimaryBorder:     color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff},
	PrimaryBorderSoft: color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff},

	Bar:      color.NRGBA{R: 0x11, G: 0x1a, B: 0x2b, A: 0xff},
	Bar2:     color.NRGBA{R: 0x1a, G: 0x27, B: 0x3e, A: 0xff},
	BarLine:  color.NRGBA{R: 0x26, G: 0x35, B: 0x5a, A: 0xff},
	BarText:  color.NRGBA{R: 0xb6, G: 0xc4, B: 0xda, A: 0xff},
	BarClock: color.NRGBA{R: 0xcb, G: 0xd5, B: 0xe1, A: 0xff},
	BarMeta:  color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0xff},

	StatusRunning:    color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff},
	StatusRunningBg:  color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff},
	StatusQueued:     color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff},
	StatusQueuedBg:   color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff},
	StatusPriority:   color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff},
	StatusPriorityBg: color.NRGBA{R: 0xff, G: 0xf4, B: 0xe4, A: 0xff},
	StatusDone:       color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff},
	StatusDoneBg:     color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff},
	StatusBlocked:    color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff},
	StatusBlockedBg:  color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff},

	AlertWarnBg:      color.NRGBA{R: 0xff, G: 0xf7, B: 0xe8, A: 0xff},
	AlertWarnBorder:  color.NRGBA{R: 0xf4, G: 0xd9, B: 0xa6, A: 0xff},
	AlertWarnText:    color.NRGBA{R: 0x8a, G: 0x54, B: 0x08, A: 0xff},
	AlertErrorBg:     color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff},
	AlertErrorBorder: color.NRGBA{R: 0xf3, G: 0xc4, B: 0xc4, A: 0xff},
	AlertErrorText:   color.NRGBA{R: 0x9c, G: 0x1c, B: 0x1c, A: 0xff},
	AlertOkBg:        color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff},
	AlertOkBorder:    color.NRGBA{R: 0xbf, G: 0xe6, B: 0xc9, A: 0xff},
	AlertOkText:      color.NRGBA{R: 0x16, G: 0x6b, B: 0x37, A: 0xff},
	AlertInfoBg:      color.NRGBA{R: 0xee, G: 0xf7, B: 0xfa, A: 0xff},
	AlertInfoBorder:  color.NRGBA{R: 0xbc, G: 0xdc, B: 0xe8, A: 0xff},
	AlertInfoText:    color.NRGBA{R: 0x0e, G: 0x6d, B: 0x86, A: 0xff},

	Mask:          color.NRGBA{R: 9, G: 15, B: 28, A: 148},
	ScrollBar:     color.NRGBA{R: 0xc9, G: 0xd3, B: 0xe2, A: 0xff},
	Disabled:      color.NRGBA{R: 0xc2, G: 0xca, B: 0xd6, A: 0xff},
	Hover:         color.NRGBA{R: 0xf8, G: 0xfb, B: 0xff, A: 0xff},
	Selection:     color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff},
	ProgressFrom:  color.NRGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff},
	ProgressTo:    color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff},
	BarActiveFrom: color.NRGBA{R: 0x1e, G: 0x40, B: 0xaf, A: 0xff},
	BarActiveTo:   color.NRGBA{R: 0x2b, G: 0x55, B: 0xc9, A: 0xff},
}

type themeTokenProvider interface {
	TokenColor(Token) color.Color
}

// TokenColor 取 §1.3 颜色令牌：优先读取当前应用主题提供的覆盖值，否则回退内置令牌表。
func TokenColor(t Token) color.Color {
	if c, ok := lookupThemeToken(t); ok && c != nil {
		return c
	}
	if c, ok := defaultCyTokenColors[t]; ok {
		return c
	}
	return defaultCyTokenColors[Text]
}

func lookupThemeToken(t Token) (color.Color, bool) {
	app := fyne.CurrentApp()
	if app == nil {
		return nil, false
	}
	settings := app.Settings()
	if settings == nil {
		return nil, false
	}
	th := settings.Theme()
	if th == nil {
		return nil, false
	}
	if p, ok := th.(themeTokenProvider); ok {
		if c := p.TokenColor(t); c != nil {
			return c, true
		}
	}
	return nil, false
}
