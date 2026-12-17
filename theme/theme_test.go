package theme

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"
)

func nrgba(c color.Color) color.NRGBA {
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func TestNewThemeOverridesSemanticColors(t *testing.T) {
	palette := DefaultPalette()
	th := New()

	cases := []struct {
		name string
		got  color.Color
		want color.Color
	}{
		{"light primary", th.Color(fynetheme.ColorNamePrimary, fynetheme.VariantLight), palette.Light.Primary},
		{"light success", th.Color(fynetheme.ColorNameSuccess, fynetheme.VariantLight), palette.Light.Success},
		{"light warning", th.Color(fynetheme.ColorNameWarning, fynetheme.VariantLight), palette.Light.Warning},
		{"light error", th.Color(fynetheme.ColorNameError, fynetheme.VariantLight), palette.Light.Danger},
		{"dark primary", th.Color(fynetheme.ColorNamePrimary, fynetheme.VariantDark), palette.Dark.Primary},
		{"dark success", th.Color(fynetheme.ColorNameSuccess, fynetheme.VariantDark), palette.Dark.Success},
		{"dark warning", th.Color(fynetheme.ColorNameWarning, fynetheme.VariantDark), palette.Dark.Warning},
		{"dark error", th.Color(fynetheme.ColorNameError, fynetheme.VariantDark), palette.Dark.Danger},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got, want := nrgba(tc.got), nrgba(tc.want); got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestNewThemeFallsBackToDefaultTheme(t *testing.T) {
	th := New()
	defaults := fynetheme.DefaultTheme()
	for _, variant := range []fyne.ThemeVariant{fynetheme.VariantLight, fynetheme.VariantDark} {
		for _, name := range []fyne.ThemeColorName{
			fynetheme.ColorNameBackground,
			fynetheme.ColorNameForeground,
			fynetheme.ColorNameSeparator,
			fynetheme.ColorNameInputBackground,
		} {
			got := nrgba(th.Color(name, variant))
			want := nrgba(defaults.Color(name, variant))
			if got != want {
				t.Errorf("%s/%v: got %+v, want %+v", name, variant, got, want)
			}
		}
	}

	if th.Size(fynetheme.SizeNamePadding) != defaults.Size(fynetheme.SizeNamePadding) {
		t.Errorf("size lookup should delegate to default theme")
	}
	if th.Icon(fynetheme.IconNameSearch) == nil {
		t.Errorf("icon lookup should delegate to default theme")
	}
}

func TestToneHelpersUseCurrentTheme(t *testing.T) {
	app := test.NewTempApp(t)
	app.Settings().SetTheme(New())

	palette := DefaultPalette()
	// 测试应用的主题变体不是深色变体，因此落到浅色调色板。
	cases := []struct {
		tone Tone
		want color.Color
	}{
		{TonePrimary, palette.Light.Primary},
		{ToneSuccess, palette.Light.Success},
		{ToneWarning, palette.Light.Warning},
		{ToneDanger, palette.Light.Danger},
		{ToneNeutral, fynetheme.Color(fynetheme.ColorNameForeground)},
	}
	for _, tc := range cases {
		if got, want := nrgba(ToneColor(tc.tone)), nrgba(tc.want); got != want {
			t.Errorf("%s tone color: got %+v, want %+v", tc.tone, got, want)
		}
	}

	if got, want := nrgba(ToneBackground(ToneNeutral)), nrgba(fynetheme.Color(fynetheme.ColorNameButton)); got != want {
		t.Errorf("neutral background: got %+v, want %+v", got, want)
	}
	bg := nrgba(ToneBackground(ToneSuccess))
	if bg.A != 0x1f {
		t.Errorf("success background alpha = %d, want %d", bg.A, 0x1f)
	}
	if bg.R != palette.Light.Success.(color.NRGBA).R {
		t.Errorf("success background should keep RGB channels")
	}
}

func TestToneString(t *testing.T) {
	if ToneNeutral.String() != "neutral" || TonePrimary.String() != "primary" ||
		ToneSuccess.String() != "success" || ToneWarning.String() != "warning" ||
		ToneDanger.String() != "danger" {
		t.Fatalf("unexpected tone names")
	}
}

func TestWithAlpha(t *testing.T) {
	base := color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	got := nrgba(WithAlpha(base, 0x40))
	want := color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x40}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if WithAlpha(nil, 10) != color.Transparent {
		t.Fatalf("nil color should map to transparent")
	}
}
