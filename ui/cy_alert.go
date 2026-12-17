package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2/widget"
)

// C15 CyAlert 提示条（规格 §5 C15 / 附录 A C15）。
//
// 左侧图标 + 标题 + 富文本说明（{b}/{code}/\n）+ 右侧行动作；无关闭按钮。
// 颜色 + 图标 + 文字三重编码，告警文案可独立传达信息。

const (
	cyAlertRadius           float32 = 9
	cyAlertSummaryRadius    float32 = 10
	cyAlertPadVNormal       float32 = 9
	cyAlertPadHNormal       float32 = 12
	cyAlertPadVSummary      float32 = 10
	cyAlertPadHSummary      float32 = 13
	cyAlertIconSizeNormal   float32 = 20
	cyAlertIconSizeSummary  float32 = 24
	cyAlertTitleSizeNormal  float32 = 14
	cyAlertTitleSizeSummary float32 = 15
	cyAlertDescSizeNormal   float32 = 12.5
	cyAlertDescSizeSummary  float32 = 13.5
	cyAlertLineHeightFactor float32 = 1.65
	cyAlertIconTextGap      float32 = 10
	cyAlertSummaryGap       float32 = 8
	cyAlertTitleDescGap     float32 = 4
	cyAlertSummaryTitleGap  float32 = 2
	cyAlertActionGap        float32 = 12
	cyAlertActionSpacing    float32 = 8
	cyAlertActionHeight     float32 = 44
	cyAlertActionVisualH    float32 = 38
	cyAlertActionRadius     float32 = 7
	cyAlertActionFontSize   float32 = 13
	cyAlertActionPadH       float32 = 12
	cyAlertMinHeight        float32 = 52
	cyAlertDescMinWidthCap  float32 = 320
)

// 规格 §5 C15 声明的 summary 变体描边色（warn/ok 同色系微调）。
var (
	cyAlertSummaryWarnBorder = color.NRGBA{R: 0xf5, G: 0xdf, B: 0xae, A: 0xff}
	cyAlertSummaryOkBorder   = color.NRGBA{R: 0xb9, G: 0xe6, B: 0xc8, A: 0xff}
	cyAlertActionBg          = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xd9} // 白 85% 底
	cyAlertWhite             = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// AlertAction 是提示条行动作（附录 A 冻结）。
type AlertAction struct {
	Label    string
	OnTapped func()
}

// AlertData 是 SetAlert 的入参（附录 A 冻结；Summary 为可选摘要文本，非空时启用 summary 紧凑样式）。
type AlertData struct {
	Type, Title, Description, Summary, Icon string
	Actions                                 []AlertAction
}

// CyAlertOptions 是 C15 CyAlert 的构造参数（使用说明 §5.1）。
type CyAlertOptions struct {
	Type        string
	Icon        string
	Title       string
	Description string
	Summary     bool
	Actions     []AlertAction
}

// CyAlert 是提示条组件。
type CyAlert struct {
	widget.BaseWidget

	typeName    string
	icon        string
	title       string
	description string
	summary     bool
	summaryText string
	actions     []AlertAction
	actionRev   uint64

	rend *cyAlertRenderer
}

// NewCyAlert 构造提示条。Type 缺省 "info"，非法值回退 info 并记日志；
// Icon 缺省按 Type 映射（warn/error→alert、ok→check、info→info），表外名称回退 info。
func NewCyAlert(o CyAlertOptions) *CyAlert {
	typ := cyAlertNormalizeType(o.Type)
	a := &CyAlert{
		typeName:    typ,
		icon:        cyAlertNormalizeIcon(o.Icon, typ),
		title:       o.Title,
		description: o.Description,
		summary:     o.Summary,
		actions:     append([]AlertAction(nil), o.Actions...),
		actionRev:   1,
	}
	a.ExtendBaseWidget(a)
	return a
}

// SetAlert 整体替换告警内容并重算布局与样式（无关闭按钮，条件解除由外层隐藏）。
func (a *CyAlert) SetAlert(data AlertData) {
	typ := cyAlertNormalizeType(data.Type)
	a.typeName = typ
	a.icon = cyAlertNormalizeIcon(data.Icon, typ)
	a.title = data.Title
	a.description = data.Description
	a.summary = data.Summary != ""
	a.summaryText = data.Summary
	a.actions = append([]AlertAction(nil), data.Actions...)
	a.actionRev++
	a.Refresh()
}

func cyAlertNormalizeType(typ string) string {
	switch typ {
	case "warn", "error", "ok", "info":
		return typ
	case "":
		return "info"
	default:
		log.Printf("[C15] invalid Type %q, fallback to %q", typ, "info")
		return "info"
	}
}

func cyAlertDefaultIcon(typ string) string {
	switch typ {
	case "warn", "error":
		return "alert"
	case "ok":
		return "check"
	default:
		return "info"
	}
}

func cyAlertNormalizeIcon(icon, typ string) string {
	if icon == "" {
		return cyAlertDefaultIcon(typ)
	}
	if !cyIsIconName(icon) {
		log.Printf("[C15] unknown Icon %q, fallback to %q", icon, "info")
		return "info"
	}
	return icon
}
