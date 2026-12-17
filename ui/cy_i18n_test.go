package ui

import (
	"sync"
	"testing"
)

// TC-i18n-01：默认语言为 zh-CN，内置文案输出中文。
func TestI18nDefaultLocaleIsZhCN(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	SetLocale(LocaleZhCN)
	if got := CurrentLocale(); got != LocaleZhCN {
		t.Fatalf("default locale = %q, want zh-CN", got)
	}
	if got := cyTr("common.close"); got != "关闭" {
		t.Fatalf("common.close = %q, want 关闭", got)
	}
}

// TC-i18n-02：SetLocale 切换到 en-US 后文案输出英文，并返回旧语言。
func TestI18nSetLocaleSwitch(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	old := SetLocale(LocaleEnUS)
	if old != LocaleZhCN {
		t.Fatalf("SetLocale returned %q, want zh-CN (previous default)", old)
	}
	if got := CurrentLocale(); got != LocaleEnUS {
		t.Fatalf("current locale = %q, want en-US", got)
	}
	if got := cyTr("common.close"); got != "Close" {
		t.Fatalf("common.close = %q, want Close", got)
	}
}

// TC-i18n-03：语言别名（zh / en）归一化到受支持语言。
func TestI18nLocaleAliases(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	SetLocale("zh")
	if got := CurrentLocale(); got != LocaleZhCN {
		t.Fatalf("alias zh normalized to %q, want zh-CN", got)
	}
	SetLocale("en")
	if got := CurrentLocale(); got != LocaleEnUS {
		t.Fatalf("alias en normalized to %q, want en-US", got)
	}
}

// TC-i18n-04：未知语言回退 zh-CN 并保持默认中文。
func TestI18nUnknownLocaleFallsBack(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	old := SetLocale("fr-FR")
	if old != LocaleZhCN {
		t.Fatalf("previous locale = %q, want zh-CN", old)
	}
	if got := CurrentLocale(); got != LocaleZhCN {
		t.Fatalf("unknown locale fell back to %q, want zh-CN", got)
	}
}

// TC-i18n-05：占位符格式化（%s / %d）按语言输出。
func TestI18nFormatting(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	SetLocale(LocaleZhCN)
	if got := cyTr("input.required", "任务地址"); got != "请填写任务地址" {
		t.Fatalf("input.required = %q, want 请填写任务地址", got)
	}
	if got := cyTr("topbar.pendingCount", 12); got != "12 项待打印" {
		t.Fatalf("topbar.pendingCount = %q, want 12 项待打印", got)
	}
	SetLocale(LocaleEnUS)
	if got := cyTr("input.required", "Task URL"); got != "Please fill in Task URL" {
		t.Fatalf("input.required(en) = %q", got)
	}
}

// TC-i18n-06：缺失 key 回退 key 原文，未知语言的译文回退 zh-CN。
func TestI18nFallback(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	if got := cyTr("not.a.real.key"); got != "not.a.real.key" {
		t.Fatalf("missing key = %q, want key itself", got)
	}
	if got := cyTr(""); got != "" {
		t.Fatalf("empty key = %q, want empty", got)
	}
	// 无 args 时不触发 fmt 格式化（含 % 的文案原样返回）。
	got := cyTrLocale("xx-XX", "input.required", "x")
	if got != "请填写x" {
		t.Fatalf("unknown-locale fallback = %q, want 请填写x", got)
	}
}

// TC-i18n-07：月份标题按语言格式化（zh-CN 与 en-US）。
func TestI18nMonthFormat(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	SetLocale(LocaleZhCN)
	if got := cyTrMonth(2026, 11); got != "2026 年 12 月" {
		t.Fatalf("month zh = %q, want 2026 年 12 月", got)
	}
	SetLocale(LocaleEnUS)
	if got := cyTrMonth(2026, 11); got != "December 2026" {
		t.Fatalf("month en = %q, want December 2026", got)
	}
	if got := cyTrMonth(2026, 0); got != "January 2026" {
		t.Fatalf("month en Jan = %q, want January 2026", got)
	}
}

// TC-i18n-08：星期标签按语言返回周一开头的 7 项。
func TestI18nWeekdayLabels(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	SetLocale(LocaleZhCN)
	wantZh := [7]string{"一", "二", "三", "四", "五", "六", "日"}
	if got := cyWeekdayLabels(); got != wantZh {
		t.Fatalf("weekday zh = %v, want %v", got, wantZh)
	}
	SetLocale(LocaleEnUS)
	wantEn := [7]string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	if got := cyWeekdayLabels(); got != wantEn {
		t.Fatalf("weekday en = %v, want %v", got, wantEn)
	}
}

// TC-i18n-09：并发读写语言状态不产生数据竞争（配合 -race 验证）。
func TestI18nConcurrentAccess(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if n%2 == 0 {
					SetLocale(LocaleEnUS)
					_ = cyTr("common.close")
					_ = cyTrMonth(2026, 5)
					_ = cyWeekdayLabels()
				} else {
					SetLocale(LocaleZhCN)
					_ = cyTr("status.online")
				}
			}
		}(i)
	}
	wg.Wait()
	SetLocale(LocaleZhCN)
}

// TC-i18n-10：全部目录键在 zh-CN 与 en-US 均非空，避免遗漏译文。
func TestI18nCatalogComplete(t *testing.T) {
	if len(cyI18nMessages) == 0 {
		t.Fatal("message catalog is empty")
	}
	for key, m := range cyI18nMessages {
		if m[LocaleZhCN] == "" {
			t.Errorf("key %q missing zh-CN translation", key)
		}
		if m[LocaleEnUS] == "" {
			t.Errorf("key %q missing en-US translation", key)
		}
	}
	// 抽样校验状态键与目录一一对应。
	for status := range cyStatusTagSpecs {
		key := cyStatusTagSpecs[status].labelKey
		if _, ok := cyI18nMessages[key]; !ok {
			t.Errorf("status %q label key %q not in catalog", status, key)
		}
	}
}
