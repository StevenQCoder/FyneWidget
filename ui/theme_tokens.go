package ui

import (
	"image/color"
)

// CyPalette 与规格 §1.3 颜色令牌一一对应（字段名为令牌的驼峰写法）。
type CyPalette struct {
	Bg, Surface, Surface2, Border, BorderStrong  color.Color
	Text, Text2, Text3                           color.Color
	Primary, PrimaryDark, PrimarySoft            color.Color
	Bar, Bar2, BarLine                           color.Color
	StRunning, StRunningBg, StQueued, StQueuedBg color.Color
	StPriority, StPriorityBg, StDone, StDoneBg   color.Color
	StBlocked, StBlockedBg, StWarn, StWarnBg     color.Color
}

// DefaultCyPalette 返回 §1.3 表内十六进制常量组成的默认调色板。
func DefaultCyPalette() CyPalette {
	return CyPalette{
		Bg:           color.NRGBA{R: 0xf4, G: 0xf6, B: 0xfa, A: 0xff},
		Surface:      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Surface2:     color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff},
		Border:       color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff},
		BorderStrong: color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff},
		Text:         color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff},
		Text2:        color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff},
		Text3:        color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff},
		Primary:      color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff},
		PrimaryDark:  color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff},
		PrimarySoft:  color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff},
		Bar:          color.NRGBA{R: 0x11, G: 0x1a, B: 0x2b, A: 0xff},
		Bar2:         color.NRGBA{R: 0x1a, G: 0x27, B: 0x3e, A: 0xff},
		BarLine:      color.NRGBA{R: 0x26, G: 0x35, B: 0x5a, A: 0xff},
		StRunning:    color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff},
		StRunningBg:  color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff},
		StQueued:     color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff},
		StQueuedBg:   color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff},
		StPriority:   color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff},
		StPriorityBg: color.NRGBA{R: 0xff, G: 0xf4, B: 0xe4, A: 0xff},
		StDone:       color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff},
		StDoneBg:     color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff},
		StBlocked:    color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff},
		StBlockedBg:  color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff},
		StWarn:       color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff},
		StWarnBg:     color.NRGBA{R: 0xff, G: 0xf7, B: 0xe8, A: 0xff},
	}
}

// withDefaults 返回补齐空字段后的调色板：未提供（nil）的令牌回退内置表。
func (p CyPalette) withDefaults() CyPalette {
	d := DefaultCyPalette()
	fill := func(dst *color.Color, fallback color.Color) {
		if *dst == nil {
			*dst = fallback
		}
	}
	fill(&p.Bg, d.Bg)
	fill(&p.Surface, d.Surface)
	fill(&p.Surface2, d.Surface2)
	fill(&p.Border, d.Border)
	fill(&p.BorderStrong, d.BorderStrong)
	fill(&p.Text, d.Text)
	fill(&p.Text2, d.Text2)
	fill(&p.Text3, d.Text3)
	fill(&p.Primary, d.Primary)
	fill(&p.PrimaryDark, d.PrimaryDark)
	fill(&p.PrimarySoft, d.PrimarySoft)
	fill(&p.Bar, d.Bar)
	fill(&p.Bar2, d.Bar2)
	fill(&p.BarLine, d.BarLine)
	fill(&p.StRunning, d.StRunning)
	fill(&p.StRunningBg, d.StRunningBg)
	fill(&p.StQueued, d.StQueued)
	fill(&p.StQueuedBg, d.StQueuedBg)
	fill(&p.StPriority, d.StPriority)
	fill(&p.StPriorityBg, d.StPriorityBg)
	fill(&p.StDone, d.StDone)
	fill(&p.StDoneBg, d.StDoneBg)
	fill(&p.StBlocked, d.StBlocked)
	fill(&p.StBlockedBg, d.StBlockedBg)
	fill(&p.StWarn, d.StWarn)
	fill(&p.StWarnBg, d.StWarnBg)
	return p
}

// tokenColor 将 §1.3 颜色令牌映射为调色板字段值；表外令牌回退内置令牌表，
// 永不返回 nil。CyPalette 的 26 项覆盖附录 A 冻结字段，其余 §1.3 令牌
// （alert*/progress*/mask 等）沿用 cy_tokens.go 的内置表。
func (p CyPalette) tokenColor(tok Token) color.Color {
	if p.Bg == nil {
		p = p.withDefaults()
	}
	var c color.Color
	switch tok {
	case Bg:
		c = p.Bg
	case Surface:
		c = p.Surface
	case Surface2:
		c = p.Surface2
	case Border:
		c = p.Border
	case BorderStrong:
		c = p.BorderStrong
	case Text:
		c = p.Text
	case Text2:
		c = p.Text2
	case Text3:
		c = p.Text3
	case Primary:
		c = p.Primary
	case PrimaryDark:
		c = p.PrimaryDark
	case PrimarySoft:
		c = p.PrimarySoft
	case Bar:
		c = p.Bar
	case Bar2:
		c = p.Bar2
	case BarLine:
		c = p.BarLine
	case StatusRunning:
		c = p.StRunning
	case StatusRunningBg:
		c = p.StRunningBg
	case StatusQueued:
		c = p.StQueued
	case StatusQueuedBg:
		c = p.StQueuedBg
	case StatusPriority:
		c = p.StPriority
	case StatusPriorityBg:
		c = p.StPriorityBg
	case StatusDone:
		c = p.StDone
	case StatusDoneBg:
		c = p.StDoneBg
	case StatusBlocked:
		c = p.StBlocked
	case StatusBlockedBg:
		c = p.StBlockedBg
	case AlertWarnBg:
		c = p.StWarnBg
	}
	if c != nil {
		return c
	}
	if def, ok := defaultCyTokenColors[tok]; ok && def != nil {
		return def
	}
	return p.Text3
}
