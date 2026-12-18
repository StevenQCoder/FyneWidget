package ui

import (
	"fmt"
	"log"
	"sync"
)

// 多语言支持（默认中文）。本文件提供组件库内置文案的统一翻译入口：
//   - 默认语言为 zh-CN，所有组件在未显式切换时输出中文，与规格/DEMO 文案一致；
//   - 业务项目通过 ui.SetLocale 切换语言；切换后需重建组件（或在 Refresh 中
//     重新解析文案的组件会自动跟随，如 CyStatusTag）；
//   - 组件库不接后端、不读写全局状态之外的应用配置，翻译目录为包内只读常量，
//     不产生网络/文件/打印 I/O。
//
// 线程安全：locale 为全局可写状态，读写用 RWMutex 保护；cyTr 在渲染线程取文案，
// 属高频读路径，只加读锁。SetLocale 应仅在初始化阶段或主线程调用。

// Locale 是组件库语言标识（字符串字面量传入）。
type Locale string

const (
	// LocaleZhCN 简体中文（默认语言）。
	LocaleZhCN Locale = "zh-CN"
	// LocaleEnUS 英语（美式）。
	LocaleEnUS Locale = "en-US"
)

// cyLocaleState 保存当前语言；零值默认 zh-CN。
var cyLocaleState = struct {
	mu sync.RWMutex
	l  Locale
}{l: LocaleZhCN}

// SetLocale 设置组件库当前语言（线程安全），返回之前的语言。
// 支持 "zh-CN"/"zh"（中文）与 "en-US"/"en"（英文）别名；未知取值回退 zh-CN 并记调试日志。
// 切换语言后：仅依赖 Refresh 重新取文案的组件（如 CyStatusTag）会自动跟随；
// 其余组件在构造时固化文案，需重建实例。推荐在构造任何 Cy 组件之前完成设置。
func SetLocale(l Locale) Locale {
	norm := cyNormalizeLocale(l)
	if norm == "" {
		log.Printf("[ui] i18n: unknown locale %q, fallback to %q", l, LocaleZhCN)
		norm = LocaleZhCN
	}
	cyLocaleState.mu.Lock()
	old := cyLocaleState.l
	cyLocaleState.l = norm
	cyLocaleState.mu.Unlock()
	return old
}

// CurrentLocale 返回组件库当前语言（默认 zh-CN）。
func CurrentLocale() Locale {
	cyLocaleState.mu.RLock()
	l := cyLocaleState.l
	cyLocaleState.mu.RUnlock()
	if l == "" {
		return LocaleZhCN
	}
	return l
}

// cyNormalizeLocale 将别名归一化到受支持的语言；不识别返回 ""。
func cyNormalizeLocale(l Locale) Locale {
	switch l {
	case LocaleZhCN, "zh", "zh_CN":
		return LocaleZhCN
	case LocaleEnUS, "en", "en_US":
		return LocaleEnUS
	default:
		return ""
	}
}

// cyTr 按当前语言翻译 key；args 用于格式化消息中的 %s/%d 占位符。
// 缺失时按 zh-CN → key 原文顺序回退，永不返回空串（key 为空时返回空）。
func cyTr(key string, args ...interface{}) string {
	return cyTrLocale(CurrentLocale(), key, args...)
}

// cyTrLocale 按指定语言翻译 key（供测试与内部语言无关场景使用）。
func cyTrLocale(loc Locale, key string, args ...interface{}) string {
	if key == "" {
		return ""
	}
	if m, ok := cyI18nMessages[key]; ok {
		if s := m[loc]; s != "" {
			return cyI18nFormat(s, args...)
		}
		if s := m[LocaleZhCN]; s != "" {
			return cyI18nFormat(s, args...)
		}
	}
	return key
}

func cyI18nFormat(s string, args ...interface{}) string {
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// cyTrMonth 按当前语言格式化日历月份标题；month 为 0 基月份。
// zh-CN："2026 年 12 月"；en-US："December 2026"。
func cyTrMonth(year, month int) string {
	if CurrentLocale() == LocaleEnUS {
		if month >= 0 && month < len(cyI18nEnMonths) {
			return fmt.Sprintf("%s %d", cyI18nEnMonths[month], year)
		}
		return fmt.Sprintf("%d-%02d", year, month+1)
	}
	return fmt.Sprintf("%d 年 %d 月", year, month+1)
}

// cyWeekdayLabels 按当前语言返回周一开头的星期标签（7 项）。
func cyWeekdayLabels() [7]string {
	if CurrentLocale() == LocaleEnUS {
		return [7]string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	}
	return [7]string{"一", "二", "三", "四", "五", "六", "日"}
}

var cyI18nEnMonths = [...]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// cyI18nMessages 是组件库内置文案目录：key → 各语言译文。
// zh-CN 为默认语言；en-US 为第二语言。新增语言在此补一列即可。
var cyI18nMessages = map[string]map[Locale]string{
	// ---- 通用 ----
	"common.close":       {LocaleZhCN: "关闭", LocaleEnUS: "Close"},
	"common.confirm":     {LocaleZhCN: "确认", LocaleEnUS: "Confirm"},
	"common.cancel":      {LocaleZhCN: "取消", LocaleEnUS: "Cancel"},
	"common.closeDialog": {LocaleZhCN: "关闭弹窗", LocaleEnUS: "Close dialog"},

	// ---- C34 日历 ----
	"calendar.title": {LocaleZhCN: "选择日期", LocaleEnUS: "Select date"},
	"calendar.today": {LocaleZhCN: "今天", LocaleEnUS: "Today"},
	"calendar.clear": {LocaleZhCN: "清空", LocaleEnUS: "Clear"},

	// ---- C26 下拉选择 ----
	"select.placeholder": {LocaleZhCN: "请选择", LocaleEnUS: "Select"},

	// ---- C25 输入框校验 ----
	"input.required":      {LocaleZhCN: "请填写%s", LocaleEnUS: "Please fill in %s"},
	"input.invalidNumber": {LocaleZhCN: "请输入有效数字", LocaleEnUS: "Please enter a valid number"},
	"input.min":           {LocaleZhCN: "不能小于 %s", LocaleEnUS: "Must not be less than %s"},
	"input.max":           {LocaleZhCN: "不能大于 %s", LocaleEnUS: "Must not be greater than %s"},

	// ---- C09 状态标签默认文案 ----
	"status.running":    {LocaleZhCN: "打印中", LocaleEnUS: "Printing"},
	"status.queued":     {LocaleZhCN: "待打印", LocaleEnUS: "Queued"},
	"status.priority":   {LocaleZhCN: "优先", LocaleEnUS: "Priority"},
	"status.normal":     {LocaleZhCN: "普通", LocaleEnUS: "Normal"},
	"status.printed":    {LocaleZhCN: "已打印", LocaleEnUS: "Printed"},
	"status.blocked":    {LocaleZhCN: "已拦截", LocaleEnUS: "Blocked"},
	"status.processing": {LocaleZhCN: "处理中", LocaleEnUS: "Processing"},
	"status.pending":    {LocaleZhCN: "等待中", LocaleEnUS: "Pending"},
	"status.completed":  {LocaleZhCN: "已完成", LocaleEnUS: "Completed"},
	"status.held":       {LocaleZhCN: "已暂停", LocaleEnUS: "Paused"},
	"status.received":   {LocaleZhCN: "已接收", LocaleEnUS: "Received"},
	"status.enabled":    {LocaleZhCN: "已启用", LocaleEnUS: "Enabled"},
	"status.authed":     {LocaleZhCN: "已登录", LocaleEnUS: "Signed in"},
	"status.online":     {LocaleZhCN: "在线", LocaleEnUS: "Online"},
	"status.offline":    {LocaleZhCN: "离线", LocaleEnUS: "Offline"},
	"status.idle":       {LocaleZhCN: "空闲", LocaleEnUS: "Idle"},

	// ---- C08 自动运行状态胶囊 ----
	"autopill.defaultPausedSub": {LocaleZhCN: "手动模式 · 点击「开始」进入无人值守", LocaleEnUS: "Manual mode · tap \"Start\" to enter unattended"},
	"autopill.mainPaused":       {LocaleZhCN: "手动模式 · 已暂停", LocaleEnUS: "Manual mode · Paused"},
	"autopill.mainRunning":      {LocaleZhCN: "无人值守 · 自动运行中", LocaleEnUS: "Unattended · Running"},
	"autopill.subReady":         {LocaleZhCN: "已连接 · 自动推进就绪", LocaleEnUS: "Connected · Ready to auto-advance"},
	"autopill.subLastPrefix":    {LocaleZhCN: "最近自动推进 ", LocaleEnUS: "Last auto-advance "},

	// ---- C23 大选项卡组 ----
	"optioncard.disabledBadge": {LocaleZhCN: "二期迭代", LocaleEnUS: "Phase 2"},
	"optioncard.currentBadge":  {LocaleZhCN: "当前", LocaleEnUS: "Current"},

	// ---- C33 选项选择弹窗 ----
	"choice.current": {LocaleZhCN: "当前选中", LocaleEnUS: "Selected"},

	// ---- C16 数据表格 ----
	"table.empty": {LocaleZhCN: "暂无数据", LocaleEnUS: "No data"},

	// ---- C28 日期触发器 ----
	"date.unset": {LocaleZhCN: "未选择", LocaleEnUS: "Not selected"},

	// ---- C07 顶栏 ----
	"topbar.title":             {LocaleZhCN: "创盈云枢 · 云印控制台", LocaleEnUS: "Triwin Cloud Hub · Cloud Print Console"},
	"topbar.brandSub":          {LocaleZhCN: "Ubuntu · 15.6\" 触摸终端", LocaleEnUS: "Ubuntu · 15.6\" Touch Terminal"},
	"topbar.unconfigured":      {LocaleZhCN: "未配置", LocaleEnUS: "Not configured"},
	"topbar.currentPage":       {LocaleZhCN: "当前页", LocaleEnUS: "Current page"},
	"topbar.currentPageSuffix": {LocaleZhCN: "（当前页）", LocaleEnUS: " (current page)"},
	"topbar.pendingCount":      {LocaleZhCN: "%d 项待打印", LocaleEnUS: "%d pending"},
	"topbar.tasks":             {LocaleZhCN: "打印任务", LocaleEnUS: "Print tasks"},
	"topbar.tasksOpen":         {LocaleZhCN: "打印任务（", LocaleEnUS: "Print tasks ("},
	"topbar.pause":             {LocaleZhCN: "暂停无人值守自动运行（需二次确认）", LocaleEnUS: "Pause unattended auto-run (confirmation required)"},
	"topbar.start":             {LocaleZhCN: "启动无人值守自动运行（需二次确认）", LocaleEnUS: "Start unattended auto-run (confirmation required)"},
	"topbar.refresh":           {LocaleZhCN: "刷新并重新同步任务数据", LocaleEnUS: "Refresh and resync task data"},
	"topbar.device":            {LocaleZhCN: "设备状态", LocaleEnUS: "Device status"},
	"topbar.logs":              {LocaleZhCN: "系统日志", LocaleEnUS: "System logs"},
	"topbar.settings":          {LocaleZhCN: "系统设置", LocaleEnUS: "Settings"},
	"topbar.help":              {LocaleZhCN: "帮助文档", LocaleEnUS: "Help"},

	// ---- B02/B05 运行与接收配置块 ----
	"cfg.save":            {LocaleZhCN: "保存接口", LocaleEnUS: "Save endpoint"},
	"cfg.protocolHint":    {LocaleZhCN: "二期迭代项置为不可选", LocaleEnUS: "Phase 2 items are disabled"},
	"cfg.pushHint":        {LocaleZhCN: "SSE 模式专用", LocaleEnUS: "SSE mode only"},
	"cfg.pushTitle":       {LocaleZhCN: "完成任务后的状态数据推送接口", LocaleEnUS: "Status push endpoint after task completion"},
	"cfg.pushDescWide":    {LocaleZhCN: "打印任务完成后，通过该接口向业务系统推送任务状态数据；接口无效时「任务接收有效性」自检将标记为异常。", LocaleEnUS: "After a print task completes, status data is pushed to the business system through this endpoint; if the endpoint is invalid, the \"task reception validity\" self-check is marked as abnormal."},
	"cfg.pushDescComp":    {LocaleZhCN: "任务完成后向该接口推送状态数据；接口无效时「任务接收有效性」自检标为异常。", LocaleEnUS: "Status data is pushed to this endpoint after task completion; if invalid, the \"task reception validity\" check is marked abnormal."},
	"cfg.pushStateOK":     {LocaleZhCN: "接口地址校验通过", LocaleEnUS: "Endpoint address is valid"},
	"cfg.pushStateBad":    {LocaleZhCN: "接口地址未配置或无效", LocaleEnUS: "Endpoint address is missing or invalid"},
	"cfg.protoPrefix":     {LocaleZhCN: "打印机打印协议：", LocaleEnUS: "Printer protocol: "},
	"cfg.sseDefault":      {LocaleZhCN: "默认 · 服务端事件推送", LocaleEnUS: "Default · Server-Sent Events"},
	"cfg.sseDefaultComp":  {LocaleZhCN: "默认 · 当前可用", LocaleEnUS: "Default · Available"},
	"cfg.iter2":           {LocaleZhCN: "二期迭代", LocaleEnUS: "Phase 2"},
	"cfg.recvAll":         {LocaleZhCN: "全量接收", LocaleEnUS: "Receive all"},
	"cfg.recvAllNote":     {LocaleZhCN: "默认 · 接收全部账套发货单", LocaleEnUS: "Default · receive all account-set delivery orders"},
	"cfg.recvAccount":     {LocaleZhCN: "按账套角色", LocaleEnUS: "By account-set role"},
	"cfg.recvAccountNote": {LocaleZhCN: "按账套角色过滤接收范围", LocaleEnUS: "Filter reception scope by account-set role"},
	"cfg.protocolTitle":   {LocaleZhCN: "任务接收协议", LocaleEnUS: "Task reception protocol"},
	"cfg.modeTitle":       {LocaleZhCN: "接收模式参数", LocaleEnUS: "Reception mode parameters"},
	"cfg.a11y":            {LocaleZhCN: "运行与接收配置", LocaleEnUS: "Run & reception config"},

	// ---- B01 登录层 ----
	"b01.title":         {LocaleZhCN: "创盈云枢 · 云印控制台", LocaleEnUS: "Triwin Cloud Hub · Cloud Print Console"},
	"b01.sub":           {LocaleZhCN: "Ubuntu · 15.6\" 触摸终端 · 企业微信身份认证", LocaleEnUS: "Ubuntu · 15.6\" Touch Terminal · WeCom authentication"},
	"b01.wechatLogin":   {LocaleZhCN: "企业微信扫码登录", LocaleEnUS: "Sign in with WeCom QR code"},
	"b01.wechatOnly":    {LocaleZhCN: "唯一登录方式", LocaleEnUS: "Only sign-in method"},
	"b01.wechatQrTitle": {LocaleZhCN: "企业微信登录二维码", LocaleEnUS: "WeCom sign-in QR code"},
	"b01.wechatQrHint":  {LocaleZhCN: "请打开企业微信「扫一扫」，扫描上方二维码完成身份认证", LocaleEnUS: "Open WeCom \"Scan\", then scan the QR code above to authenticate"},
	"b01.wechatQrNote":  {LocaleZhCN: "本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。", LocaleEnUS: "This terminal only supports WeCom QR sign-in; no account/password or other methods."},
	"b01.demoEntry":     {LocaleZhCN: "DEMO 演示", LocaleEnUS: "DEMO"},
	"b01.demoEnter":     {LocaleZhCN: "直接进入", LocaleEnUS: "Enter"},
	"b01.demoHint":      {LocaleZhCN: "演示环境可跳过扫码，直接进入单屏控制台", LocaleEnUS: "In the demo environment you can skip scanning and enter the single-screen console directly"},
	"b01.footerNote":    {LocaleZhCN: "创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据", LocaleEnUS: "Triwin Cloud Hub · Print management terminal | Tasks and device data are unavailable before sign-in"},

	// ---- B02 登录自检 ----
	"b02.title":         {LocaleZhCN: "登录自检", LocaleEnUS: "Sign-in self-check"},
	"b02.subtitle":      {LocaleZhCN: "创盈云枢 · 云印控制台 · 登录后必须执行的启动自检", LocaleEnUS: "Triwin Cloud Hub · Cloud Print Console · Mandatory startup self-check after sign-in"},
	"b02.dialogTitle":   {LocaleZhCN: "登录自检 · 运行与接收配置", LocaleEnUS: "Sign-in self-check · Run & reception config"},
	"b02.resultTitle":   {LocaleZhCN: "创盈云枢 · 云印控制台 · 自检结果与运行接收配置", LocaleEnUS: "Triwin Cloud Hub · Cloud Print Console · Self-check results & config"},
	"b02.recheck":       {LocaleZhCN: "重新自检", LocaleEnUS: "Re-run check"},
	"b02.enterConsole":  {LocaleZhCN: "完成自检，进入控制台", LocaleEnUS: "Finish check, enter console"},
	"b02.close":         {LocaleZhCN: "关闭", LocaleEnUS: "Close"},
	"b02.pass":          {LocaleZhCN: "通过", LocaleEnUS: "Pass"},
	"b02.fail":          {LocaleZhCN: "异常", LocaleEnUS: "Failed"},
	"b02.checkTitle":    {LocaleZhCN: "启动前自检项", LocaleEnUS: "Pre-startup checks"},
	"b02.checkSubtitle": {LocaleZhCN: "5 类检测 · 颜色 + 文字双编码", LocaleEnUS: "5 checks · color + text dual coding"},

	// ---- B07 单条详情弹层 ----
	"b07.taskTitle":     {LocaleZhCN: "打印任务 · 完整详细信息", LocaleEnUS: "Print task · Full details"},
	"b07.doneTitle":     {LocaleZhCN: "已完成 / 已拦截 · 完整详细信息", LocaleEnUS: "Completed / Blocked · Full details"},
	"b07.receivedTitle": {LocaleZhCN: "已接收发货任务 · 完整详细信息", LocaleEnUS: "Received delivery task · Full details"},
	"b07.setPriority":   {LocaleZhCN: "设为优先", LocaleEnUS: "Set priority"},
	"b07.block":         {LocaleZhCN: "拦截该任务", LocaleEnUS: "Block this task"},
	"b07.reprint":       {LocaleZhCN: "重新打印", LocaleEnUS: "Reprint"},
	"b07.close":         {LocaleZhCN: "关闭", LocaleEnUS: "Close"},

	// ---- B08 帮助弹层 ----
	"b08.docTitle":    {LocaleZhCN: "应用程序完整说明文档", LocaleEnUS: "Complete application documentation"},
	"b08.title":       {LocaleZhCN: "创盈云枢 · 云印控制台", LocaleEnUS: "Triwin Cloud Hub · Cloud Print Console"},
	"b08.prev":        {LocaleZhCN: "上一页", LocaleEnUS: "Previous"},
	"b08.next":        {LocaleZhCN: "下一页", LocaleEnUS: "Next"},
	"b08.close":       {LocaleZhCN: "关闭", LocaleEnUS: "Close"},
	"b08.closeDoc":    {LocaleZhCN: "关闭文档", LocaleEnUS: "Close document"},
	"b08.page":        {LocaleZhCN: "第 %d / %d 页", LocaleEnUS: "Page %d / %d"},
	"b08.currentPage": {LocaleZhCN: "（当前页）", LocaleEnUS: " (current page)"},
}
