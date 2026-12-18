package ui

import (
	"image/color"
	"log"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// 规格 §5 C01：主题私有但来自规格的界面常量。
const (
	cyThemeDefaultBaseText   float32 = 14
	cyThemeCompactBaseText   float32 = 13.5
	cyThemeBaseScaleMinRatio float32 = 0.9
	cyThemeBaseScaleMaxRatio float32 = 1.3
	cyThemeBaseScaleRatioMax float32 = 1.5 // ≤1.5 视为倍率，>1.5 视为 px 基准
)

var (
	// 以下 5 项为规格 §5 C01 Fyne 接口映射中明确列出的非 CyPalette 令牌。
	cyThemeDisabledColor  = color.NRGBA{R: 0xc2, G: 0xca, B: 0xd6, A: 0xff}
	cyThemeHoverColor     = color.NRGBA{R: 0xf8, G: 0xfb, B: 0xff, A: 0xff}
	cyThemeScrollBarColor = color.NRGBA{R: 0xc9, G: 0xd3, B: 0xe2, A: 0xff}
	cyThemeShadowColor    = color.NRGBA{R: 0x10, G: 0x1e, B: 0x36, A: 0x1a}
	cyThemeDisabledButton = color.NRGBA{R: 0xee, G: 0xf1, B: 0xf6, A: 0xff}
	cyThemeOnAccentColor  = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyThemeNeutralColor   = color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff}
)

// CyThemeOptions 是 CyTheme 的构造参数（同源规格 §5 C01 / 附录 A）。
type CyThemeOptions struct {
	Palette     CyPalette
	FontRegular fyne.Resource
	FontBold    fyne.Resource
	FontMono    fyne.Resource
	BaseScale   float32
	Compact     bool
	Breakpoint  Breakpoint
}

// CyTheme 是全局主题对象：把 §1.3 的颜色 / 字体 / 字号 / 断点令牌封装为
// fyne.Theme 实现，供全部 Cy 组件统一取色、取字与判定档位。
type CyTheme struct {
	palette     CyPalette
	fontRegular fyne.Resource
	fontBold    fyne.Resource
	fontMono    fyne.Resource

	mu         sync.RWMutex
	baseScale  float32
	compact    bool
	breakpoint Breakpoint
	listeners  []cyThemeListener
	nextID     uint64
	notifying  bool
	pending    bool

	iconMu    sync.Mutex
	iconCache map[fyne.ThemeIconName]fyne.Resource
}

type cyThemeListener struct {
	id uint64
	fn func()
}

var (
	_ fyne.Theme         = (*CyTheme)(nil)
	_ themeTokenProvider = (*CyTheme)(nil)
)

// NewCyTheme 构造主题对象；未提供的调色板字段回退 DefaultCyPalette()，
// 字体资源为空时使用内嵌字体回退。构造本身不触发 SetTheme，调用方需自行
// 交给 app.Settings().SetTheme(theme)。
func NewCyTheme(o CyThemeOptions) *CyTheme {
	t := &CyTheme{
		palette:     o.Palette.withDefaults(),
		fontRegular: o.FontRegular,
		fontBold:    o.FontBold,
		fontMono:    o.FontMono,
		baseScale:   cyThemeNormalizeBaseScale(o.BaseScale),
		iconCache:   make(map[fyne.ThemeIconName]fyne.Resource),
	}
	if t.fontRegular == nil {
		t.fontRegular = cyEmbeddedFonts.regular
	}
	if t.fontMono == nil {
		t.fontMono = cyEmbeddedFonts.mono
	}
	// FontBold 保持调用方传入值（可为 nil）：Font(Bold) 将按契约回退到 FontRegular。

	bp := o.Breakpoint
	if bp == "" {
		if o.Compact {
			bp = BPCompact
		} else {
			bp = BPWide
		}
	} else if !validBreakpoint(bp) {
		log.Printf("[ui] CyTheme: invalid Breakpoint %q, fallback to %q", bp, BPWide)
		bp = BPWide
	}
	t.breakpoint = bp
	t.compact = o.Compact || bp == BPCompact
	return t
}

// cyThemeNormalizeBaseScale 校验 BaseScale：接受倍率（0.9–1.3）或 px 基准
// （13.5 / 14 / 15，支持 0.9–1.3 倍率对应的 12.6–18.2），非法值回退默认。
func cyThemeNormalizeBaseScale(base float32) float32 {
	if math.IsNaN(float64(base)) || math.IsInf(float64(base), 0) || base < 0 {
		log.Printf("[ui] CyTheme: invalid BaseScale %v, fallback to default", base)
		return 0
	}
	return base
}

func validBreakpoint(bp Breakpoint) bool {
	return bp == BPCompact || bp == BPMedium || bp == BPWide
}

// Color 返回主题颜色。规格 §5 C01 要求只使用浅色变体，variant 参数被忽略。
// 未知色名返回稳定中性色（text3），永不返回 nil。
func (t *CyTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	p := t.effectivePalette()
	switch n {
	case theme.ColorNameBackground:
		return p.Bg
	case theme.ColorNameForeground:
		return p.Text
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.Primary
	case theme.ColorNameButton:
		return p.Surface
	// C25/C26 自绘输入框外框，Entry 原生底/边必须透明（规格 §5 C25 实现要点 3）。
	case theme.ColorNameInputBackground, theme.ColorNameInputBorder:
		return color.Transparent
	case theme.ColorNamePlaceHolder:
		return p.Text3
	case theme.ColorNameError:
		return p.StBlocked
	case theme.ColorNameSuccess:
		return p.StDone
	case theme.ColorNameWarning:
		return p.StPriority
	case theme.ColorNameDisabled:
		return cyThemeDisabledColor
	case theme.ColorNameDisabledButton:
		return cyThemeDisabledButton
	case theme.ColorNameFocus:
		return p.Primary
	case theme.ColorNameHover:
		return cyThemeHoverColor
	case theme.ColorNamePressed:
		return p.PrimarySoft
	case theme.ColorNameSeparator:
		return p.Border
	case theme.ColorNameScrollBar:
		return cyThemeScrollBarColor
	case theme.ColorNameScrollBarBackground:
		return color.Transparent
	case theme.ColorNameSelection:
		return p.PrimarySoft
	case theme.ColorNameShadow:
		return cyThemeShadowColor
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return p.Surface
	case theme.ColorNameHeaderBackground:
		return p.Surface2
	case theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return p.Border
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnSuccess,
		theme.ColorNameForegroundOnWarning, theme.ColorNameForegroundOnError:
		return cyThemeOnAccentColor
	default:
		return cyThemeNeutralColor
	}
}

// Font 返回字体资源：Monospace→FontMono，Bold→FontBold，否则 FontRegular。
// 资源为空时按契约回退（Bold → FontRegular → 内嵌常规字体 → Fyne 默认主题），
// 永不返回 nil。
func (t *CyTheme) Font(s fyne.TextStyle) fyne.Resource {
	if s.Monospace {
		if t.fontMono != nil {
			return t.fontMono
		}
		if t.fontRegular != nil {
			return t.fontRegular
		}
		if cyEmbeddedFonts.mono != nil {
			return cyEmbeddedFonts.mono
		}
		return theme.DefaultTheme().Font(s)
	}
	if s.Bold {
		if t.fontBold != nil {
			return t.fontBold
		}
		return t.regularFont()
	}
	return t.regularFont()
}

func (t *CyTheme) regularFont() fyne.Resource {
	if t.fontRegular != nil {
		return t.fontRegular
	}
	if cyEmbeddedFonts.regular != nil {
		return cyEmbeddedFonts.regular
	}
	return theme.DefaultTheme().Font(fyne.TextStyle{})
}

// Icon 返回内嵌图标的着色资源；未知图标名回退 info，永不返回 nil。
func (t *CyTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	t.iconMu.Lock()
	if res, ok := t.iconCache[n]; ok && res != nil {
		t.iconMu.Unlock()
		return res
	}
	t.iconMu.Unlock()

	name := cyThemeIconName(n)
	res := cyIconResource(name, cyIconResolveColor(t.effectivePalette().Text2), cyIconDefaultStroke)
	if res != nil {
		t.iconMu.Lock()
		if existing, ok := t.iconCache[n]; ok && existing != nil {
			res = existing
		} else {
			t.iconCache[n] = res
		}
		t.iconMu.Unlock()
	}
	return res
}

// cyThemeIconName 将 Fyne 主题图标名映射到内置 32 图标名；未知名称回退 info。
func cyThemeIconName(n fyne.ThemeIconName) string {
	switch n {
	case theme.IconNameCancel, theme.IconNameDelete, theme.IconNameContentClear:
		return "x"
	case theme.IconNameConfirm, theme.IconNameCheckButtonChecked,
		theme.IconNameCheckButtonFill, theme.IconNameCheckButtonPartial:
		return "check"
	case theme.IconNameSearch, theme.IconNameSearchReplace:
		return "search"
	case theme.IconNameInfo:
		return "info"
	case theme.IconNameQuestion:
		return "help"
	case theme.IconNameWarning, theme.IconNameError:
		return "alert"
	case theme.IconNameMenu:
		return "log"
	case theme.IconNameMenuExpand, theme.IconNameArrowDropDown:
		return "caret"
	default:
		if name := string(n); cyIsIconName(name) {
			return name
		}
		return "info"
	}
}

// cyIsIconName 判断 name 是否为内置 32 个图标名之一。
func cyIsIconName(name string) bool {
	_, ok := cyIconNameSet[name]
	return ok
}

// Size 返回字号/间距令牌。BaseScale 三档（13.5 / 14 / 15）与 Compact 切换后
// 所有字号与间距令牌随基准字号等比缩放（边线与圆角保持固定）。
func (t *CyTheme) Size(n fyne.ThemeSizeName) float32 {
	baseText := t.effectiveBaseText()
	scale := baseText / cyThemeDefaultBaseText
	switch n {
	case theme.SizeNameText:
		return baseText
	case theme.SizeNameSubHeadingText:
		return 12.5 * scale
	case theme.SizeNameCaptionText:
		return 11.5 * scale
	case theme.SizeNameHeadingText:
		return 19 * scale
	case theme.SizeNamePadding:
		return 12 * scale
	case theme.SizeNameInnerPadding:
		return 8 * scale
	case theme.SizeNameInlineIcon:
		return 18 * scale
	case theme.SizeNameInputBorder, theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameScrollBar, theme.SizeNameScrollBarRadius:
		return 9
	case theme.SizeNameScrollBarSmall:
		return 6
	case theme.SizeNameButtonRadius:
		return 9
	case theme.SizeNameCardRadius:
		return 12
	case theme.SizeNameDialogRadius:
		return 16
	case theme.SizeNameLineSpacing:
		return 4
	default:
		if def := theme.DefaultTheme(); def != nil {
			return def.Size(n)
		}
		return 0
	}
}

// effectiveBaseText 计算当前生效的正文字号（默认 14，紧凑 13.5）。
func (t *CyTheme) effectiveBaseText() float32 {
	t.mu.RLock()
	base := t.baseScale
	compact := t.compact
	t.mu.RUnlock()

	switch {
	case base == 0 || base == 1:
		if compact {
			return cyThemeCompactBaseText
		}
		return cyThemeDefaultBaseText
	case base <= cyThemeBaseScaleRatioMax:
		ratio := base
		if ratio < cyThemeBaseScaleMinRatio {
			ratio = cyThemeBaseScaleMinRatio
		} else if ratio > cyThemeBaseScaleMaxRatio {
			ratio = cyThemeBaseScaleMaxRatio
		}
		if compact {
			ratio *= cyThemeCompactBaseText / cyThemeDefaultBaseText
		}
		return cyThemeDefaultBaseText * ratio
	default:
		if compact && base == cyThemeDefaultBaseText {
			return cyThemeCompactBaseText
		}
		minBase := cyThemeBaseScaleMinRatio * cyThemeDefaultBaseText
		maxBase := cyThemeBaseScaleMaxRatio * cyThemeDefaultBaseText
		if base < minBase {
			return minBase
		}
		if base > maxBase {
			return maxBase
		}
		return base
	}
}

// Breakpoint 返回当前窗口断点档位（compact / medium / wide）。
func (t *CyTheme) Breakpoint() Breakpoint {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.breakpoint
}

// Compact 返回当前是否处于紧凑档；组件据此决定是否隐藏副标题等紧凑规则。
func (t *CyTheme) Compact() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.compact
}

// SetCompact 切换紧凑档并广播刷新：由控制器在 C04.OnBreakpoint 回调中调用。
func (t *CyTheme) SetCompact(compact bool) {
	t.mu.Lock()
	oldCompact := t.compact
	oldBP := t.breakpoint
	t.compact = compact
	if compact {
		t.breakpoint = BPCompact
	} else if t.breakpoint == BPCompact {
		t.breakpoint = BPWide
	}
	changed := oldCompact != t.compact || oldBP != t.breakpoint
	t.mu.Unlock()
	if changed {
		t.notifyListeners()
	}
}

// SetBreakpoint 设置当前断点档位并联动 Compact（规格 §5 状态变化）。
// 非法取值忽略并记调试日志。
func (t *CyTheme) SetBreakpoint(bp Breakpoint) {
	if !validBreakpoint(bp) {
		log.Printf("[ui] CyTheme: invalid Breakpoint %q ignored", bp)
		return
	}
	t.mu.Lock()
	oldCompact := t.compact
	oldBP := t.breakpoint
	t.breakpoint = bp
	t.compact = bp == BPCompact
	changed := oldCompact != t.compact || oldBP != t.breakpoint
	t.mu.Unlock()
	if changed {
		t.notifyListeners()
	}
}

// TokenColor 实现 themeTokenProvider，供包级 TokenColor 从当前主题取令牌色。
func (t *CyTheme) TokenColor(tok Token) color.Color {
	if t == nil {
		return DefaultCyPalette().tokenColor(tok)
	}
	return t.effectivePalette().tokenColor(tok)
}

// effectivePalette 返回补齐默认值的调色板；构造后的主题已是完整调色板，
// 零值 CyTheme 才需要补默认，避免取色热路径反复填充 26 个字段。
func (t *CyTheme) effectivePalette() CyPalette {
	p := t.palette
	if p.Bg == nil || p.Surface == nil || p.Text == nil || p.Primary == nil || p.StBlockedBg == nil {
		return p.withDefaults()
	}
	return p
}

// addThemeListener 注册主题状态变化监听；返回可用于注销的 ID。
func (t *CyTheme) addThemeListener(fn func()) uint64 {
	if fn == nil {
		return 0
	}
	t.mu.Lock()
	t.nextID++
	id := t.nextID
	t.listeners = append(t.listeners, cyThemeListener{id: id, fn: fn})
	t.mu.Unlock()
	return id
}

// removeThemeListener 注销指定 ID 的监听。
func (t *CyTheme) removeThemeListener(id uint64) {
	if id == 0 {
		return
	}
	t.mu.Lock()
	for i, l := range t.listeners {
		if l.id == id {
			t.listeners = append(t.listeners[:i], t.listeners[i+1:]...)
			break
		}
	}
	t.mu.Unlock()
}

// notifyListeners 广播主题状态变化；回调内再次触发时合批并在当前轮次结束后补发，
// 避免递归重入。
func (t *CyTheme) notifyListeners() {
	for {
		t.mu.Lock()
		if t.notifying {
			t.pending = true
			t.mu.Unlock()
			return
		}
		callbacks := make([]func(), 0, len(t.listeners))
		for _, l := range t.listeners {
			if l.fn != nil {
				callbacks = append(callbacks, l.fn)
			}
		}
		t.notifying = true
		t.mu.Unlock()

		for _, fn := range callbacks {
			fn()
		}

		t.mu.Lock()
		t.notifying = false
		if !t.pending {
			t.mu.Unlock()
			return
		}
		t.pending = false
		t.mu.Unlock()
	}
}
