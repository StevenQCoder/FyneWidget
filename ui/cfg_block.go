package ui

import (
	"log"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// CfgBlock 共享构造：运行与接收配置块（规格 §6.6 第 2 卡 / §6.8 O1 右栏，
// 确认结论 B05-3：`ui/cfg_block.go` 的 `newCfgBlock` 由 B02 与 B05 的控制器装配处共同调用）。
//
// 块内固定组成（DEMO app.js `cfgHTML`）：
//  1. 任务接收协议：C23 ×3 选项（SSE 可用且默认选中；RabbitMQ / MQTT 置灰 +「二期迭代」）；
//  2. 接收模式参数：C23 ×2 选项（全量接收（默认）/ 按账套角色）；
//  3. 状态推送接口（仅 SSE）：说明文 + C25 文本输入（默认推送地址占位）+ C19「保存接口」
//     + 校验状态行「接口地址校验通过 / 接口地址未配置或无效」；
//  4. 打印机打印协议说明（控制器传入 `PrintProtocol` 时显示）。
//
// 本构造不持有业务状态、不校验地址、不写配置：当前值/校验结果/回调全部来自控制器，
// 状态变化后由控制器重建块或重建所在视图。

const (
	cfgBlockLogPrefix = "[CfgBlock] "

	cfgBlockProtocolSSE     = "sse"
	cfgBlockReceiveAll      = "all"
	cfgBlockReceiveAccount  = "account"
	cfgBlockPushURLKey      = "statusPushUrl"
	cfgBlockSaveButtonText  = "保存接口"
	cfgBlockDefaultPushURL  = "http://192.168.1.100:8080/api/print/status/push"
	cfgBlockFallbackMinW    = float32(280)
	cfgBlockProtocolColumns = 3
	cfgBlockModeColumns     = 2
	cfgBlockInputMinHeight  = float32(46)
	cfgBlockInputRowGap     = float32(9)

	cfgBlockProtocolHint = "二期迭代项置为不可选"
	cfgBlockPushHint     = "SSE 模式专用"
	cfgBlockPushTitle    = "完成任务后的状态数据推送接口"
	cfgBlockPushDescWide = "打印任务完成后，通过该接口向业务系统推送任务状态数据；接口无效时「任务接收有效性」自检将标记为异常。"
	cfgBlockPushDescComp = "任务完成后向该接口推送状态数据；接口无效时「任务接收有效性」自检标为异常。"
	cfgBlockPushStateOK  = "接口地址校验通过"
	cfgBlockPushStateBad = "接口地址未配置或无效"
	cfgBlockProtoPrefix  = "打印机打印协议："

	// 区块标题度量（DEMO .chk-sec-t / .ga-runtimecfg .chk-sec-t）。
	cfgTitleFontWide    = float32(13)
	cfgTitleFontCompact = float32(12)
	cfgHintFontWide     = float32(11.5)
	cfgHintFontCompact  = float32(10.5)
	cfgTitleBarWidth    = float32(3)
	cfgTitleTextX       = float32(12) // border-left 3 + padding-left 9
	cfgTitleHintGap     = float32(9)
	cfgSectionGapWide   = float32(10)
	cfgSectionGapComp   = float32(8)
	cfgTitleGapWide     = float32(7)
	cfgTitleGapComp     = float32(6)

	// 推送面板度量（DEMO .chk-push / .ga-runtimecfg .chk-push）。
	cfgPushPadVWide    = float32(11)
	cfgPushPadHNWide   = float32(13)
	cfgPushPadVComp    = float32(9)
	cfgPushPadHComp    = float32(10)
	cfgPushBoxRadius   = float32(10)
	cfgPushDescWide    = float32(12.5)
	cfgPushDescComp    = float32(11.5)
	cfgPushDescGapWide = float32(9)
	cfgPushDescGapComp = float32(6)
	cfgPushDescLHWide  = float32(1.65)
	cfgPushDescLHComp  = float32(1.45)
	cfgPushStateGapW   = float32(8)
	cfgPushStateGapC   = float32(6)
	cfgPushStateFontW  = float32(12)
	cfgPushStateFontC  = float32(11.5)
	cfgPushStateIcon   = float32(15)
	cfgPushStateGap    = float32(6)

	// 协议提示条度量（DEMO .chk-proto-note / .ga-runtimecfg .chk-proto-note）。
	cfgNoteGapTopWide  = float32(12)
	cfgNoteGapTopComp  = float32(8)
	cfgNotePadVWide    = float32(9)
	cfgNotePadVCompact = float32(7)
	cfgNotePadHWide    = float32(12)
	cfgNotePadHCompact = float32(9)
	cfgNoteFontWide    = float32(12)
	cfgNoteFontCompact = float32(11)
	cfgNoteIconSize    = float32(15)
	cfgNoteIconGap     = float32(7)
	cfgNoteLHWide      = float32(1.45)
	cfgNoteLHCompact   = float32(1.4)
	cfgNoteBoxRadius   = float32(8)
)

// cfgBlockOptions 是 newCfgBlock 的构造参数（同包控制器装配处传入当前状态与回调）。
type cfgBlockOptions struct {
	Protocol      string // "sse"（空默认）；其余值回退 "sse" 并记日志
	ReceiveMode   string // "all"（空默认）| "account"；越界回退 "all" 并记日志
	PushURL       string // 当前状态推送接口地址（输入框 Value）
	PushValid     bool   // 控制器地址校验结果：true=接口地址校验通过；false=未配置或无效
	PrintProtocol string // 打印机打印协议文案（如 "CUPS / IPP"）；空不显示提示条
	Compact       bool   // 紧凑样式（B05 运行配置卡）；B02 自检弹层为 false

	OnProtocolChanged    func(protocol string)
	OnReceiveModeChanged func(mode string)
	OnPushURLChanged     func(url string)
	OnSavePush           func(url string) // 点击「保存接口」时回传输入框当前值
}

// cfgBlock 是运行与接收配置块的组合容器；无对外 setter，状态变更由控制器重建实例。
type cfgBlock struct {
	widget.BaseWidget

	protocol      string
	receiveMode   string
	pushURL       string
	printProtocol string
	pushValid     bool
	compact       bool

	protocolTitle *cfgSectionTitle
	protocolGroup *CyOptionCardGroup
	modeTitle     *cfgSectionTitle
	modeGroup     *CyOptionCardGroup
	pushTitle     *cfgSectionTitle
	pushPanel     *cfgPushPanel
	pushInput     *CyInput
	saveBtn       *CyButton
	protoNote     *cfgNote

	rend *cfgBlockRenderer
}

var _ fyne.Accessible = (*cfgBlock)(nil)

func cfgBlockNormalizeProtocol(protocol string) string {
	switch protocol {
	case "", cfgBlockProtocolSSE:
		return cfgBlockProtocolSSE
	default:
		log.Printf("%sinvalid or non-selectable Protocol %q, fallback to %q", cfgBlockLogPrefix, protocol, cfgBlockProtocolSSE)
		return cfgBlockProtocolSSE
	}
}

func cfgBlockNormalizeReceiveMode(mode string) string {
	switch mode {
	case "", cfgBlockReceiveAll:
		return cfgBlockReceiveAll
	case cfgBlockReceiveAccount:
		return cfgBlockReceiveAccount
	default:
		log.Printf("%sinvalid ReceiveMode %q, fallback to %q", cfgBlockLogPrefix, mode, cfgBlockReceiveAll)
		return cfgBlockReceiveAll
	}
}

func cfgBlockProtocolCards() []OptionCard {
	return []OptionCard{
		{Value: cfgBlockProtocolSSE, Label: "SSE", Note: cyTr("cfg.sseDefault"), CompactNote: cyTr("cfg.sseDefaultComp")},
		{Value: "rabbitmq", Label: "RabbitMQ", Note: cyTr("cfg.iter2"), CompactNote: cyTr("cfg.iter2"), Disabled: true, DisabledBadge: cyTr("cfg.iter2")},
		{Value: "mqtt", Label: "MQTT", Note: cyTr("cfg.iter2"), CompactNote: cyTr("cfg.iter2"), Disabled: true, DisabledBadge: cyTr("cfg.iter2")},
	}
}

func cfgBlockModeCards() []OptionCard {
	return []OptionCard{
		{Value: cfgBlockReceiveAll, Label: cyTr("cfg.recvAll"), Note: cyTr("cfg.recvAllNote")},
		{Value: cfgBlockReceiveAccount, Label: cyTr("cfg.recvAccount"), Note: cyTr("cfg.recvAccountNote")},
	}
}

// newCfgBlock 构造运行与接收配置块；nil 回调安全忽略，越界枚举回退默认值并记 [CfgBlock] 日志。
func newCfgBlock(o cfgBlockOptions) *cfgBlock {
	protocol := cfgBlockNormalizeProtocol(o.Protocol)
	mode := cfgBlockNormalizeReceiveMode(o.ReceiveMode)
	compact := o.Compact

	block := &cfgBlock{
		protocol:      protocol,
		receiveMode:   mode,
		pushURL:       o.PushURL,
		printProtocol: o.PrintProtocol,
		pushValid:     o.PushValid,
		compact:       compact,
	}

	block.protocolTitle = newCfgSectionTitle(cyTr("cfg.protocolTitle"), cyTr("cfg.protocolHint"), compact)
	block.protocolGroup = NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:   cfgBlockProtocolCards(),
		Value:   protocol,
		Columns: cfgBlockProtocolColumns,
		Compact: compact,
		OnChanged: func(v string) {
			v = cfgBlockNormalizeProtocol(v)
			if o.OnProtocolChanged != nil {
				o.OnProtocolChanged(v)
			}
		},
	})

	block.modeTitle = newCfgSectionTitle(cyTr("cfg.modeTitle"), "", compact)
	block.modeGroup = NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:   cfgBlockModeCards(),
		Value:   mode,
		Columns: cfgBlockModeColumns,
		Compact: compact,
		OnChanged: func(v string) {
			v = cfgBlockNormalizeReceiveMode(v)
			if o.OnReceiveModeChanged != nil {
				o.OnReceiveModeChanged(v)
			}
		},
	})

	if protocol == cfgBlockProtocolSSE {
		block.pushTitle = newCfgSectionTitle(cyTr("cfg.pushTitle"), cyTr("cfg.pushHint"), compact)
		block.pushInput = NewCyInput(CyInputOptions{
			Key:         cfgBlockPushURLKey,
			Kind:        "text",
			Value:       o.PushURL,
			Placeholder: cfgBlockDefaultPushURL,
			MinHeight:   cfgBlockInputMinHeight,
			OnChanged: func(v string) {
				if o.OnPushURLChanged != nil {
					o.OnPushURLChanged(v)
				}
			},
		})
		block.saveBtn = NewCyButton(CyButtonOptions{
			Text: cyTr("cfg.save"),
			Icon: "save",
			Kind: "primary",
			Size: "touch",
			OnTapped: func() {
				if o.OnSavePush != nil {
					o.OnSavePush(block.pushInput.Value())
				}
			},
		})
		desc := cyTr("cfg.pushDescWide")
		if compact {
			desc = cyTr("cfg.pushDescComp")
		}
		block.pushPanel = newCfgPushPanel(desc, o.PushValid, compact, block.pushInput, block.saveBtn)
	}

	if strings.TrimSpace(o.PrintProtocol) != "" {
		block.protoNote = newCfgNote(cyTr("cfg.protoPrefix")+o.PrintProtocol, compact)
	}

	block.ExtendBaseWidget(block)
	return block
}

// AccessibilityLabel 返回配置块整体读屏标签。
func (c *cfgBlock) AccessibilityLabel() string { return cyTr("cfg.a11y") }

// AccessibilityRole 返回容器语义角色。
func (c *cfgBlock) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

// CreateRenderer 创建配置块渲染器（子对象在构造时已固定，Refresh 不重建）。
func (c *cfgBlock) CreateRenderer() fyne.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &cfgBlockRenderer{block: c}
	r.rebuildObjects()
	c.rend = r
	return r
}

// HeightForWidth 返回给定可用宽度下配置块的自然高度（供 C05 滚动内容与 B02 计算使用）。
func (c *cfgBlock) HeightForWidth(width float32) float32 {
	if c == nil {
		return 0
	}
	if width <= 0 {
		width = cfgBlockFallbackMinW
	}
	titleGap, sectionGap, noteGap := c.sectionMetrics()

	y := float32(0)
	y += c.protoTitleHeight() + titleGap
	y += c.protocolGroupHeight()
	if c.modeTitle != nil || c.modeGroup != nil || c.pushPanel != nil || c.protoNote != nil {
		y += sectionGap
	}
	if c.modeTitle != nil {
		y += c.modeTitle.MinSize().Height + titleGap
	}
	if c.modeGroup != nil {
		y += c.modeGroupHeight()
	}
	if c.pushPanel != nil {
		y += sectionGap
		if c.pushTitle != nil {
			y += c.pushTitle.MinSize().Height + titleGap
		}
		y += c.pushPanel.HeightForWidth(width)
	}
	if c.protoNote != nil {
		y += noteGap
		y += c.protoNote.HeightForWidth(width)
	}
	return y
}

func (c *cfgBlock) sectionMetrics() (titleGap, sectionGap, noteGap float32) {
	if c.compact {
		return cfgTitleGapComp, cfgSectionGapComp, cfgNoteGapTopComp
	}
	return cfgTitleGapWide, cfgSectionGapWide, cfgNoteGapTopWide
}

func (c *cfgBlock) protoTitleHeight() float32 {
	if c.protocolTitle == nil {
		return 0
	}
	return c.protocolTitle.MinSize().Height
}

func (c *cfgBlock) protocolGroupHeight() float32 {
	if c.protocolGroup == nil {
		return 0
	}
	return c.protocolGroup.MinSize().Height
}

func (c *cfgBlock) modeGroupHeight() float32 {
	if c.modeGroup == nil {
		return 0
	}
	return c.modeGroup.MinSize().Height
}

// MinSize 返回最小尺寸：宽度置 0 让外层 Scroll 以视口宽度布局内容，高度按回退宽度估算换行。
func (c *cfgBlock) MinSize() fyne.Size {
	return fyne.NewSize(0, c.HeightForWidth(cfgBlockFallbackMinW))
}

type cfgBlockRenderer struct {
	block   *cfgBlock
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cfgBlockRenderer)(nil)

func (r *cfgBlockRenderer) rebuildObjects() {
	c := r.block
	objs := make([]fyne.CanvasObject, 0, 8)
	if c.protocolTitle != nil {
		objs = append(objs, c.protocolTitle)
	}
	if c.protocolGroup != nil {
		objs = append(objs, c.protocolGroup)
	}
	if c.modeTitle != nil {
		objs = append(objs, c.modeTitle)
	}
	if c.modeGroup != nil {
		objs = append(objs, c.modeGroup)
	}
	if c.pushTitle != nil {
		objs = append(objs, c.pushTitle)
	}
	if c.pushPanel != nil {
		objs = append(objs, c.pushPanel)
	}
	if c.protoNote != nil {
		objs = append(objs, c.protoNote)
	}
	r.objects = objs
}

func (r *cfgBlockRenderer) Layout(size fyne.Size) {
	c := r.block
	w := max32(size.Width, 0)
	titleGap, sectionGap, noteGap := c.sectionMetrics()

	y := float32(0)
	place := func(obj fyne.CanvasObject, h float32) {
		if obj == nil {
			return
		}
		obj.Move(fyne.NewPos(0, y))
		obj.Resize(fyne.NewSize(w, max32(h, 0)))
		y += h
	}

	if c.protocolTitle != nil {
		place(c.protocolTitle, c.protocolTitle.MinSize().Height)
		y += titleGap
	}
	if c.protocolGroup != nil {
		place(c.protocolGroup, c.protocolGroup.MinSize().Height)
	}
	if c.modeTitle != nil || c.modeGroup != nil || c.pushPanel != nil || c.protoNote != nil {
		y += sectionGap
	}
	if c.modeTitle != nil {
		place(c.modeTitle, c.modeTitle.MinSize().Height)
		y += titleGap
	}
	if c.modeGroup != nil {
		place(c.modeGroup, c.modeGroup.MinSize().Height)
	}
	if c.pushPanel != nil {
		y += sectionGap
		if c.pushTitle != nil {
			place(c.pushTitle, c.pushTitle.MinSize().Height)
			y += titleGap
		}
		place(c.pushPanel, c.pushPanel.HeightForWidth(w))
	}
	if c.protoNote != nil {
		y += noteGap
		place(c.protoNote, c.protoNote.HeightForWidth(w))
	}
}

func (r *cfgBlockRenderer) MinSize() fyne.Size {
	return r.block.MinSize()
}

func (r *cfgBlockRenderer) Refresh() {
	c := r.block
	if c.protocolTitle != nil {
		c.protocolTitle.Refresh()
	}
	if c.protocolGroup != nil {
		c.protocolGroup.Refresh()
	}
	if c.modeTitle != nil {
		c.modeTitle.Refresh()
	}
	if c.modeGroup != nil {
		c.modeGroup.Refresh()
	}
	if c.pushTitle != nil {
		c.pushTitle.Refresh()
	}
	if c.pushPanel != nil {
		c.pushPanel.Refresh()
	}
	if c.protoNote != nil {
		c.protoNote.Refresh()
	}
	if sz := c.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *cfgBlockRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cfgBlockRenderer) Destroy() {}

// ---------------- 区块标题 ----------------

type cfgSectionTitle struct {
	widget.BaseWidget

	title   string
	hint    string
	compact bool
	rend    *cfgSectionTitleRenderer
}

func newCfgSectionTitle(title, hint string, compact bool) *cfgSectionTitle {
	t := &cfgSectionTitle{title: title, hint: hint, compact: compact}
	t.ExtendBaseWidget(t)
	return t
}

func (t *cfgSectionTitle) fontSize() float32 {
	if t.compact {
		return cfgTitleFontCompact
	}
	return cfgTitleFontWide
}

func (t *cfgSectionTitle) hintSize() float32 {
	if t.compact {
		return cfgHintFontCompact
	}
	return cfgHintFontWide
}

func (t *cfgSectionTitle) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &cfgSectionTitleRenderer{
		title: t,
		bar:   canvas.NewRectangle(TokenColor(Primary)),
		text:  canvas.NewText(t.title, TokenColor(Primary)),
		hint:  canvas.NewText(t.hint, TokenColor(Text3)),
	}
	r.bar.CornerRadius = cfgTitleBarWidth / 2
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bar, r.text, r.hint}
	t.rend = r
	r.Refresh()
	return r
}

type cfgSectionTitleRenderer struct {
	title   *cfgSectionTitle
	bar     *canvas.Rectangle
	text    *canvas.Text
	hint    *canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cfgSectionTitleRenderer)(nil)

func (r *cfgSectionTitleRenderer) Layout(size fyne.Size) {
	t := r.title
	barColor := TokenColor(Primary)
	if barColor == nil {
		barColor = r.bar.FillColor
	}
	r.bar.FillColor = barColor
	r.bar.Refresh()

	titleSize := t.fontSize()
	titleStyle := fyne.TextStyle{Bold: true}
	titleM := fyne.MeasureText(t.title, titleSize, titleStyle)
	lineH := max32(titleM.Height, t.fontSize()*1.3)
	r.text.Text = t.title
	r.text.TextSize = titleSize
	r.text.Color = TokenColor(Primary)
	r.text.Move(fyne.NewPos(cfgTitleTextX, 0))
	r.text.Resize(fyne.NewSize(titleM.Width, lineH))
	r.text.Refresh()

	r.bar.Move(fyne.NewPos(0, 0))
	r.bar.Resize(fyne.NewSize(cfgTitleBarWidth, lineH))

	hintSize := t.hintSize()
	hintStyle := fyne.TextStyle{}
	hintM := fyne.MeasureText(t.hint, hintSize, hintStyle)
	hintX := cfgTitleTextX + titleM.Width + cfgTitleHintGap
	if t.hint == "" || hintX >= max32(size.Width, 0) {
		r.hint.Hide()
	} else {
		r.hint.Show()
		r.hint.Text = t.hint
		r.hint.TextSize = hintSize
		r.hint.Color = TokenColor(Text3)
		r.hint.Move(fyne.NewPos(hintX, (lineH-hintM.Height)/2))
		r.hint.Resize(fyne.NewSize(hintM.Width, hintM.Height))
		r.hint.Refresh()
	}
}

func (r *cfgSectionTitleRenderer) MinSize() fyne.Size {
	t := r.title
	titleM := fyne.MeasureText(t.title, t.fontSize(), fyne.TextStyle{Bold: true})
	w := cfgTitleTextX + titleM.Width
	h := max32(titleM.Height, t.fontSize()*1.3)
	if t.hint != "" {
		hintM := fyne.MeasureText(t.hint, t.hintSize(), fyne.TextStyle{})
		w += cfgTitleHintGap + hintM.Width
		if hintM.Height > h {
			h = hintM.Height
		}
	}
	return fyne.NewSize(w, h)
}

func (r *cfgSectionTitleRenderer) Refresh() {
	r.hint.Text = r.title.hint
	r.text.Text = r.title.title
	if sz := r.title.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	} else {
		r.hint.Hide()
		r.bar.FillColor = TokenColor(Primary)
		r.bar.Refresh()
		r.text.Color = TokenColor(Primary)
		r.text.Refresh()
		r.hint.Color = TokenColor(Text3)
		r.hint.Refresh()
	}
}

func (r *cfgSectionTitleRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cfgSectionTitleRenderer) Destroy()                     {}

// ---------------- 状态推送面板 ----------------

type cfgPushPanel struct {
	widget.BaseWidget

	desc    string
	valid   bool
	compact bool
	input   *CyInput
	saveBtn *CyButton
	rend    *cfgPushPanelRenderer
}

func newCfgPushPanel(desc string, valid, compact bool, input *CyInput, saveBtn *CyButton) *cfgPushPanel {
	p := &cfgPushPanel{desc: desc, valid: valid, compact: compact, input: input, saveBtn: saveBtn}
	p.ExtendBaseWidget(p)
	return p
}

func (p *cfgPushPanel) metrics() (padV, padH, descSize, descGap, stateGap, stateFont float32) {
	if p.compact {
		return cfgPushPadVComp, cfgPushPadHComp, cfgPushDescComp, cfgPushDescGapComp, cfgPushStateGapC, cfgPushStateFontC
	}
	return cfgPushPadVWide, cfgPushPadHNWide, cfgPushDescWide, cfgPushDescGapWide, cfgPushStateGapW, cfgPushStateFontW
}

func (p *cfgPushPanel) descLineHeight() float32 {
	if p.compact {
		return cfgPushDescComp * cfgPushDescLHComp
	}
	return cfgPushDescWide * cfgPushDescLHWide
}

func (p *cfgPushPanel) stateLabel() string {
	if p.valid {
		return cyTr("cfg.pushStateOK")
	}
	return cyTr("cfg.pushStateBad")
}

// HeightForWidth 返回给定宽度下推送面板所需高度（说明文换行 + 输入行 + 状态行）。
func (p *cfgPushPanel) HeightForWidth(width float32) float32 {
	if p == nil {
		return 0
	}
	if width <= 0 {
		width = cfgBlockFallbackMinW
	}
	_, padH, descSize, descGap, stateGap, stateFont := p.metrics()
	innerW := max32(width-2*padH, 0)
	lines := cyOptionWrapText(p.desc, descSize, fyne.TextStyle{}, innerW)
	descH := float32(len(lines)) * p.descLineHeight()

	inputH := float32(0)
	if p.input != nil {
		inputH = p.input.MinSize().Height
	}
	saveH := float32(0)
	if p.saveBtn != nil {
		saveH = p.saveBtn.MinSize().Height
	}
	rowH := max32(inputH, saveH)
	stateH := fyne.MeasureText(p.stateLabel(), stateFont, fyne.TextStyle{Bold: true}).Height
	if cfgPushStateIcon > stateH {
		stateH = cfgPushStateIcon
	}
	padV, _, _, _, _, _ := p.metrics()
	return padV*2 + descH + descGap + rowH + stateGap + stateH
}

func (p *cfgPushPanel) MinSize() fyne.Size {
	return fyne.NewSize(0, p.HeightForWidth(cfgBlockFallbackMinW))
}

func (p *cfgPushPanel) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := &cfgPushPanelRenderer{
		panel: p,
		box:   canvas.NewRectangle(TokenColor(Surface2)),
	}
	r.box.CornerRadius = cfgPushBoxRadius
	r.box.StrokeWidth = 1
	r.objects = nil
	r.stateIcon = NewCyIcon("check", cfgPushStateIcon, TokenColor(StatusDone))
	r.stateText = canvas.NewText("", TokenColor(StatusDone))
	r.stateText.TextStyle = fyne.TextStyle{Bold: true}
	p.rend = r
	r.Refresh()
	return r
}

type cfgPushPanelRenderer struct {
	panel     *cfgPushPanel
	box       *canvas.Rectangle
	descTexts []*canvas.Text
	stateIcon *CyIcon
	stateText *canvas.Text
	objects   []fyne.CanvasObject
	descLines []string
}

var _ fyne.WidgetRenderer = (*cfgPushPanelRenderer)(nil)

func (r *cfgPushPanelRenderer) ensureDescTexts(n int) []*canvas.Text {
	for len(r.descTexts) < n {
		r.descTexts = append(r.descTexts, canvas.NewText("", TokenColor(Text2)))
	}
	if len(r.descTexts) > n {
		r.descTexts = r.descTexts[:n]
	}
	return r.descTexts
}

func (r *cfgPushPanelRenderer) rebuildObjects() {
	p := r.panel
	objs := make([]fyne.CanvasObject, 0, 5+len(r.descTexts))
	objs = append(objs, r.box)
	for _, t := range r.descTexts {
		objs = append(objs, t)
	}
	objs = append(objs, r.stateIcon, r.stateText)
	if p.input != nil {
		objs = append(objs, p.input)
	}
	if p.saveBtn != nil {
		objs = append(objs, p.saveBtn)
	}
	r.objects = objs
}

func (r *cfgPushPanelRenderer) styleState() {
	p := r.panel
	iconName := "alert"
	col := TokenColor(StatusBlocked)
	if p.valid {
		iconName = "check"
		col = TokenColor(StatusDone)
	}
	if col == nil {
		col = TokenColor(StatusBlocked)
	}
	_, _, _, _, _, stateFont := p.metrics()
	r.stateIcon.SetName(iconName)
	r.stateIcon.SetColor(col)
	r.stateIcon.SetSize(cfgPushStateIcon)
	r.stateText.Text = p.stateLabel()
	r.stateText.TextSize = stateFont
	r.stateText.Color = col
	r.stateText.TextStyle = fyne.TextStyle{Bold: true}
	r.stateText.Refresh()
}

func (r *cfgPushPanelRenderer) Layout(size fyne.Size) {
	p := r.panel
	w := max32(size.Width, 0)
	padV, padH, descSize, descGap, stateGap, stateFont := p.metrics()
	innerW := max32(w-2*padH, 0)
	r.styleState()

	// 外框
	r.box.FillColor = TokenColor(Surface2)
	r.box.StrokeColor = TokenColor(Border)
	r.box.StrokeWidth = 1
	r.box.CornerRadius = cfgPushBoxRadius
	r.box.Move(fyne.NewPos(0, 0))
	r.box.Resize(fyne.NewSize(w, max32(size.Height, 0)))
	r.box.Refresh()

	// 说明文（按宽度换行）
	lineH := p.descLineHeight()
	descLines := cyOptionWrapText(p.desc, descSize, fyne.TextStyle{}, innerW)
	r.descLines = descLines
	texts := r.ensureDescTexts(len(descLines))
	for i, t := range texts {
		t.Text = descLines[i]
		t.TextSize = descSize
		t.Color = TokenColor(Text2)
		t.TextStyle = fyne.TextStyle{}
		t.Move(fyne.NewPos(padH, padV+float32(i)*lineH))
		tw := fyne.MeasureText(descLines[i], descSize, fyne.TextStyle{}).Width
		t.Resize(fyne.NewSize(tw, lineH))
		t.Refresh()
	}

	y := padV + float32(len(descLines))*lineH + descGap

	// 输入框 + 保存接口
	if p.input != nil && p.saveBtn != nil {
		inputMin := p.input.MinSize()
		saveMin := p.saveBtn.MinSize()
		rowH := max32(inputMin.Height, saveMin.Height)
		inputW := max32(innerW-saveMin.Width-cfgBlockInputRowGap, 0)
		p.input.Move(fyne.NewPos(padH, y))
		p.input.Resize(fyne.NewSize(inputW, inputMin.Height))
		saveX := padH + innerW - saveMin.Width
		if saveX < padH {
			saveX = padH
		}
		saveY := y + (rowH-saveMin.Height)/2
		p.saveBtn.Move(fyne.NewPos(saveX, saveY))
		p.saveBtn.Resize(fyne.NewSize(saveMin.Width, saveMin.Height))
		y += rowH
	} else if p.input != nil {
		inputMin := p.input.MinSize()
		p.input.Move(fyne.NewPos(padH, y))
		p.input.Resize(fyne.NewSize(innerW, inputMin.Height))
		y += inputMin.Height
	} else if p.saveBtn != nil {
		saveMin := p.saveBtn.MinSize()
		p.saveBtn.Move(fyne.NewPos(padH, y))
		p.saveBtn.Resize(fyne.NewSize(saveMin.Width, saveMin.Height))
		y += saveMin.Height
	}

	y += stateGap

	// 校验状态行
	stateTextH := fyne.MeasureText(p.stateLabel(), stateFont, fyne.TextStyle{Bold: true}).Height
	stateH := max32(stateTextH, cfgPushStateIcon)
	r.stateIcon.Move(fyne.NewPos(padH, y+(stateH-cfgPushStateIcon)/2))
	r.stateIcon.Resize(fyne.NewSize(cfgPushStateIcon, cfgPushStateIcon))
	stateW := fyne.MeasureText(p.stateLabel(), stateFont, fyne.TextStyle{Bold: true}).Width
	r.stateText.Move(fyne.NewPos(padH+cfgPushStateIcon+cfgPushStateGap, y+(stateH-stateTextH)/2))
	r.stateText.Resize(fyne.NewSize(stateW, stateTextH))

	r.rebuildObjects()
}

func (r *cfgPushPanelRenderer) MinSize() fyne.Size {
	return r.panel.MinSize()
}

func (r *cfgPushPanelRenderer) Refresh() {
	p := r.panel
	if p.input != nil {
		p.input.Refresh()
	}
	if p.saveBtn != nil {
		p.saveBtn.Refresh()
	}
	r.styleState()
	if sz := p.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	} else {
		// 尚未布局时也建立说明文行与对象列表，便于绘制/测试检查。
		_, padH, descSize, _, _, _ := p.metrics()
		lines := cyOptionWrapText(p.desc, descSize, fyne.TextStyle{}, max32(cfgBlockFallbackMinW-2*padH, 0))
		r.descLines = lines
		texts := r.ensureDescTexts(len(lines))
		for i, t := range texts {
			t.Text = lines[i]
			t.TextSize = descSize
			t.Color = TokenColor(Text2)
			t.Refresh()
		}
		r.box.FillColor = TokenColor(Surface2)
		r.box.StrokeColor = TokenColor(Border)
		r.box.StrokeWidth = 1
		r.box.CornerRadius = cfgPushBoxRadius
		r.box.Refresh()
		r.rebuildObjects()
	}
}

func (r *cfgPushPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cfgPushPanelRenderer) Destroy()                     {}

// ---------------- 协议提示条 ----------------

type cfgNote struct {
	widget.BaseWidget

	text    string
	compact bool
	rend    *cfgNoteRenderer
}

func newCfgNote(text string, compact bool) *cfgNote {
	n := &cfgNote{text: text, compact: compact}
	n.ExtendBaseWidget(n)
	return n
}

func (n *cfgNote) metrics() (padV, padH, fontSize float32) {
	if n.compact {
		return cfgNotePadVCompact, cfgNotePadHCompact, cfgNoteFontCompact
	}
	return cfgNotePadVWide, cfgNotePadHWide, cfgNoteFontWide
}

func (n *cfgNote) lineHeight() float32 {
	if n.compact {
		return cfgNoteFontCompact * cfgNoteLHCompact
	}
	return cfgNoteFontWide * cfgNoteLHWide
}

// HeightForWidth 返回给定宽度下提示条高度（文本自动换行）。
func (n *cfgNote) HeightForWidth(width float32) float32 {
	if n == nil {
		return 0
	}
	if width <= 0 {
		width = cfgBlockFallbackMinW
	}
	padV, padH, fontSize := n.metrics()
	textW := max32(width-2*padH-cfgNoteIconSize-cfgNoteIconGap, 0)
	lines := cyOptionWrapText(n.text, fontSize, fyne.TextStyle{}, textW)
	textH := float32(len(lines)) * n.lineHeight()
	if cfgNoteIconSize > textH {
		textH = cfgNoteIconSize
	}
	return padV*2 + textH
}

func (n *cfgNote) MinSize() fyne.Size {
	return fyne.NewSize(0, n.HeightForWidth(cfgBlockFallbackMinW))
}

func (n *cfgNote) CreateRenderer() fyne.WidgetRenderer {
	n.ExtendBaseWidget(n)
	r := &cfgNoteRenderer{
		note: n,
		box:  canvas.NewRectangle(TokenColor(Surface2)),
		icon: NewCyIcon("info", cfgNoteIconSize, TokenColor(Primary)),
	}
	r.box.CornerRadius = cfgNoteBoxRadius
	r.note.rend = r
	r.Refresh()
	return r
}

type cfgNoteRenderer struct {
	note      *cfgNote
	box       *canvas.Rectangle
	icon      *CyIcon
	texts     []*canvas.Text
	objects   []fyne.CanvasObject
	textLines []string
}

var _ fyne.WidgetRenderer = (*cfgNoteRenderer)(nil)

func (r *cfgNoteRenderer) ensureTexts(n int) []*canvas.Text {
	for len(r.texts) < n {
		r.texts = append(r.texts, canvas.NewText("", TokenColor(Text2)))
	}
	if len(r.texts) > n {
		r.texts = r.texts[:n]
	}
	return r.texts
}

func (r *cfgNoteRenderer) rebuildObjects() {
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.box, r.icon)
	for _, t := range r.texts {
		r.objects = append(r.objects, t)
	}
}

func (r *cfgNoteRenderer) Layout(size fyne.Size) {
	n := r.note
	w := max32(size.Width, 0)
	padV, padH, fontSize := n.metrics()
	lineH := n.lineHeight()
	textX := padH + cfgNoteIconSize + cfgNoteIconGap
	textW := max32(w-padH-textX, 0)

	r.box.FillColor = TokenColor(Surface2)
	r.box.Move(fyne.NewPos(0, 0))
	r.box.Resize(fyne.NewSize(w, max32(size.Height, 0)))
	r.box.Refresh()

	r.icon.SetName("info")
	r.icon.SetColor(TokenColor(Primary))
	r.icon.SetSize(cfgNoteIconSize)
	iconY := padV
	r.icon.Move(fyne.NewPos(padH, iconY))
	r.icon.Resize(fyne.NewSize(cfgNoteIconSize, cfgNoteIconSize))

	lines := cyOptionWrapText(n.text, fontSize, fyne.TextStyle{}, textW)
	r.textLines = lines
	texts := r.ensureTexts(len(lines))
	for i, t := range texts {
		t.Text = lines[i]
		t.TextSize = fontSize
		t.Color = TokenColor(Text2)
		t.TextStyle = fyne.TextStyle{}
		t.Move(fyne.NewPos(textX, padV+float32(i)*lineH))
		lw := fyne.MeasureText(lines[i], fontSize, fyne.TextStyle{}).Width
		t.Resize(fyne.NewSize(lw, lineH))
		t.Refresh()
	}
	r.rebuildObjects()
}

func (r *cfgNoteRenderer) MinSize() fyne.Size {
	return r.note.MinSize()
}

func (r *cfgNoteRenderer) Refresh() {
	n := r.note
	r.box.FillColor = TokenColor(Surface2)
	r.box.CornerRadius = cfgNoteBoxRadius
	r.box.Refresh()
	r.icon.SetColor(TokenColor(Primary))
	if sz := n.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
		return
	}
	_, padH, fontSize := n.metrics()
	textW := max32(cfgBlockFallbackMinW-2*padH-cfgNoteIconSize-cfgNoteIconGap, 0)
	lines := cyOptionWrapText(n.text, fontSize, fyne.TextStyle{}, textW)
	r.textLines = lines
	texts := r.ensureTexts(len(lines))
	for i, t := range texts {
		t.Text = lines[i]
		t.TextSize = fontSize
		t.Color = TokenColor(Text2)
		t.Refresh()
	}
	r.rebuildObjects()
}

func (r *cfgNoteRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cfgNoteRenderer) Destroy()                     {}

// ---------------- 共享小工具 ----------------

// cfgObjectHeightForWidth 返回对象在给定宽度下的高度：优先 HeightForWidth，否则 MinSize。
func cfgObjectHeightForWidth(obj fyne.CanvasObject, width float32) float32 {
	if obj == nil {
		return 0
	}
	if h, ok := obj.(interface{ HeightForWidth(float32) float32 }); ok {
		return h.HeightForWidth(width)
	}
	return obj.MinSize().Height
}

func max32(a, b float32) float32 {
	if math.IsNaN(float64(a)) {
		return b
	}
	if a < b {
		return b
	}
	return a
}
