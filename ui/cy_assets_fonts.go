package ui

import (
	"embed"

	"fyne.io/fyne/v2"
)

// cyFontAssetsFS 嵌入 ui/assets/fonts/：
//   - NotoSansSC-Regular.otf / NotoSansSC-Bold.otf（中文字形，SIL OFL 1.1）
//   - DejaVuSansMono.ttf（等宽编号，DejaVu 许可）
//   - OFL-NotoSansSC.txt / LICENSE-DejaVuSansMono.txt（许可文件随包分发）
//
//go:embed assets/fonts/*
var cyFontAssetsFS embed.FS

// cyEmbeddedFonts 持有内嵌的三套字体资源；任一资源读取失败时为 nil，
// 由 CyTheme 的调用方回退到 Fyne 默认主题，避免返回 nil 字体。
type cyEmbeddedFontSet struct {
	regular fyne.Resource
	bold    fyne.Resource
	mono    fyne.Resource
}

var cyEmbeddedFonts = loadCyEmbeddedFonts()

func loadCyEmbeddedFonts() cyEmbeddedFontSet {
	read := func(name string) fyne.Resource {
		data, err := cyFontAssetsFS.ReadFile("assets/fonts/" + name)
		if err != nil || len(data) == 0 {
			return nil
		}
		return fyne.NewStaticResource(name, data)
	}
	return cyEmbeddedFontSet{
		regular: read("NotoSansSC-Regular.otf"),
		bold:    read("NotoSansSC-Bold.otf"),
		mono:    read("DejaVuSansMono.ttf"),
	}
}
