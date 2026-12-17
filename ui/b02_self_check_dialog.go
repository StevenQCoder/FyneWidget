package ui

import (
	"log"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// B02 SelfCheckDialog 登录自检弹层（规格 §2.4.1 / §6.8 O1 / 开发文档 B02）。
//
// 以 C31 CyDialog 变体承载（宽 980、≤1400 时 900，MaxHeightRatio 0.94）：
// 头部标题/副标题按强制态切换，主体左右两栏（左栏 5 项自检 + 汇总 C15，右栏注入的
// 运行与接收配置块），底部「重新自检」ghost + 主按钮（强制态「完成自检，进入控制台」lg，
// 非强制态「关闭」）。组件不持有业务状态、不判定自检结果、不关闭自身、不管理宿主层。

const (
	b02LogPrefix = "[B02] "

	// 弹层度量（规格 §6.8 O1 / §6.9 / DEMO .dlg-check）。
	b02WidthWide        float32 = 980
	b02WidthCompact     float32 = 900
	b02MaxHeightRatio   float32 = 0.94
	b02MaxWidthRatio    float32 = 0.94
	b02BodyPadTop       float32 = 12
	b02BodyPadRight     float32 = 16
	b02BodyPadBottom    float32 = 14
	b02BodyPadLeft      float32 = 16
	b02ColumnGap        float32 = 16
	b02RightBorderWidth float32 = 1
	b02RightPadLeft     float32 = 16

	// 文案（规格 §2.4.1 / §6.8 O1 / DEMO renderSelfCheck / renderCheckFoot）。
	// 以下为 zh-CN 规范文案（测试参照值）；运行文案经 cyTr 按当前语言解析。
	b02TitleForce      = "登录自检"
	b02SubtitleForce   = "创盈云枢 · 云印控制台 · 登录后必须执行的启动自检"
	b02TitleNormal     = "登录自检 · 运行与接收配置"
	b02SubtitleNormal  = "创盈云枢 · 云印控制台 · 自检结果与运行接收配置"
	b02RecheckText     = "重新自检"
	b02PrimaryForceTxt = "完成自检，进入控制台"
	b02PrimaryCloseTxt = "关闭"
	b02StatusPassedTxt = "通过"
	b02StatusFailedTxt = "异常"

	b02RecheckIcon = "refresh"

	b02ToneSuccess = "success"
	b02ToneWarn    = "warn"
	b02ToneError   = "error"

	// 左栏度量（DEMO .chk-sec-t / .chk-list / .chk-row / .chk-ico / .chk-name / .chk-detail）。
	b02SectionGap      float32 = 7
	b02SummaryGap      float32 = 11
	b02ListRadius      float32 = 10
	b02ListBorder      float32 = 1
	b02RowPadVWide     float32 = 6
	b02RowPadVCompact  float32 = 8
	b02RowPadH         float32 = 11
	b02RowIconGap      float32 = 10
	b02RowIconBox      float32 = 32
	b02RowIconSize     float32 = 18
	b02RowIconRadius   float32 = 9
	b02RowNameFont     float32 = 13.5
	b02RowNameTagGap   float32 = 8
	b02RowNoteFont     float32 = 12
	b02RowNoteGap      float32 = 2
	b02RowNoteLHFactor float32 = 1.45
	b02RowDividerW     float32 = 1

	b02SummaryTypeOK    = "ok"
	b02SummaryTypeWarn  = "warn"
	b02SummaryTypeError = "error"
)

// CheckItem 是单项自检结果（规格附录 A / 开发文档 §4）。
type CheckItem struct {
	Name   string // 5 项固定名称之一
	Passed bool
	Note   string // 说明文案
}

// B02SelfCheckOptions 是 B02 SelfCheckDialog 的构造参数（规格附录 A / 使用说明 §5.1）。
type B02SelfCheckOptions struct {
	Force          bool              // true=首次强制态
	Items          []CheckItem       // 固定 5 项
	Summary        string            // 汇总 C15 文案（空则不显示）
	SummaryTone    string            // "success" | "warn" | "error"（空默认 success）
	ReceiverConfig fyne.CanvasObject // 右栏运行配置块
	OnRecheck      func()
	OnComplete     func()
	OnClose        func()
}

// B02SelfCheckDialog 是 O1 登录自检弹层复合视图。
type B02SelfCheckDialog struct {
	widget.BaseWidget

	force          bool
	items          []CheckItem
	summary        string
	summaryTone    string
	receiverConfig fyne.CanvasObject
	onRecheck      func()
	onComplete     func()
	onClose        func()

	dialog  *CyDialog
	body    *b02BodyWidget
	footer  fyne.CanvasObject
	recheck *CyButton
	primary *CyButton
	rend    *b02SelfCheckRenderer
}

var _ fyne.Accessible = (*B02SelfCheckDialog)(nil)

// NewB02SelfCheckDialog 构造登录自检弹层。
// Items 为空或非 5 项仅记 [B02] 调试日志；SummaryTone 越界回退 success 并记日志；nil 回调安全忽略。
func NewB02SelfCheckDialog(o B02SelfCheckOptions) *B02SelfCheckDialog {
	v := &B02SelfCheckDialog{
		force:          o.Force,
		items:          append([]CheckItem(nil), o.Items...),
		summary:        o.Summary,
		summaryTone:    b02NormalizeSummaryTone(o.SummaryTone),
		receiverConfig: o.ReceiverConfig,
		onRecheck:      o.OnRecheck,
		onComplete:     o.OnComplete,
		onClose:        o.OnClose,
	}
	if len(v.items) == 0 {
		log.Printf("%sItems is empty, check list rendered empty", b02LogPrefix)
	} else if len(v.items) != 5 {
		log.Printf("%sItems length = %d, expected 5 fixed self-check items", b02LogPrefix, len(v.items))
	}
	v.buildDialog()
	v.ExtendBaseWidget(v)
	return v
}

// AccessibilityLabel 返回弹层读屏入口标签（标题为主入口）。
func (v *B02SelfCheckDialog) AccessibilityLabel() string {
	if v != nil && v.force {
		return cyTr("b02.title")
	}
	return cyTr("b02.dialogTitle")
}

// AccessibilityRole 返回弹层容器语义角色。
func (v *B02SelfCheckDialog) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

func b02NormalizeSummaryTone(tone string) string {
	switch tone {
	case "", b02ToneSuccess:
		return b02ToneSuccess
	case b02ToneWarn, b02ToneError:
		return tone
	default:
		log.Printf("%sinvalid SummaryTone %q, fallback to %q", b02LogPrefix, tone, b02ToneSuccess)
		return b02ToneSuccess
	}
}

func b02SummaryAlertType(tone string) string {
	switch tone {
	case b02ToneWarn:
		return b02SummaryTypeWarn
	case b02ToneError:
		return b02SummaryTypeError
	default:
		return b02SummaryTypeOK
	}
}

func b02DialogWidth() float32 {
	if cyIsCompact() {
		return b02WidthCompact
	}
	return b02WidthWide
}

func b02BodyFallbackWidth() float32 {
	w := b02DialogWidth() - b02BodyPadLeft - b02BodyPadRight
	if w < 0 {
		w = 0
	}
	return w
}

func b02SplitSummary(summary string) (title, description string) {
	if idx := strings.Index(summary, "\n"); idx >= 0 {
		return summary[:idx], summary[idx+1:]
	}
	return summary, ""
}

// buildDialog 按当前状态（强制/非强制、Items/Summary）重建内部 C31 与两栏主体、底栏。
func (v *B02SelfCheckDialog) buildDialog() {
	if v == nil {
		return
	}
	v.body = newB02BodyWidget(v.items, v.summary, v.summaryTone, v.receiverConfig)
	v.recheck = NewCyButton(CyButtonOptions{
		Text: cyTr("b02.recheck"),
		Icon: b02RecheckIcon,
		Kind: "ghost",
		Size: "touch",
		OnTapped: func() {
			if v.onRecheck != nil {
				v.onRecheck()
			}
		},
	})
	primaryText := cyTr("common.close")
	primarySize := "touch"
	if v.force {
		primaryText = cyTr("b02.enterConsole")
		primarySize = "lg"
	}
	v.primary = NewCyButton(CyButtonOptions{
		Text: primaryText,
		Kind: "primary",
		Size: primarySize,
		OnTapped: func() {
			if v.force {
				if v.onComplete != nil {
					v.onComplete()
				}
				return
			}
			if v.onClose != nil {
				v.onClose()
			}
		},
	})
	v.footer = container.NewBorder(nil, nil, v.recheck, v.primary)

	title := cyTr("b02.dialogTitle")
	subtitle := cyTr("b02.resultTitle")
	if v.force {
		title = cyTr("b02.title")
		subtitle = cyTr("b02.subtitle")
	}
	v.dialog = NewCyDialog(CyDialogOptions{
		Title:          title,
		Subtitle:       subtitle,
		Width:          b02DialogWidth(),
		Height:         0,
		MaxHeightRatio: b02MaxHeightRatio,
		HeaderGradient: true,
		ShowHeader:     true,
		ShowClose:      !v.force,
		CloseEnabled:   !v.force,
		MaskClosable:   !v.force,
		Body:           v.body,
		BodyScroll:     true,
		BodyPadding:    [4]float32{b02BodyPadTop, b02BodyPadRight, b02BodyPadBottom, b02BodyPadLeft},
		Footer:         v.footer,
		FooterAlign:    "between",
		OnClose: func() {
			if v.onClose != nil {
				v.onClose()
			}
		},
	})
	if v.rend != nil {
		v.rend.objects = []fyne.CanvasObject{v.dialog}
	}
}

// setState 供同包测试/控制器驱动同一实例的非强制切换与自检结果更新（非追加对外 API）。
func (v *B02SelfCheckDialog) setState(force bool, items []CheckItem, summary, summaryTone string) {
	if v == nil {
		return
	}
	if len(items) == 0 {
		log.Printf("%sItems is empty, check list rendered empty", b02LogPrefix)
	} else if len(items) != 5 {
		log.Printf("%sItems length = %d, expected 5 fixed self-check items", b02LogPrefix, len(items))
	}
	v.force = force
	v.items = append([]CheckItem(nil), items...)
	v.summary = summary
	v.summaryTone = b02NormalizeSummaryTone(summaryTone)
	v.buildDialog()
	if v.rend != nil {
		if sz := v.Size(); sz.Width > 0 || sz.Height > 0 {
			v.rend.Layout(sz)
		}
	}
	v.Refresh()
}

// CreateRenderer 创建只承载内部 C31 对话框的渲染器。
func (v *B02SelfCheckDialog) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &b02SelfCheckRenderer{view: v}
	if v.dialog != nil {
		r.objects = []fyne.CanvasObject{v.dialog}
	}
	v.rend = r
	return r
}
