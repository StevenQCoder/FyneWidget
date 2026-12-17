package ui

import "embed"

// cyAssets embeds the shared UI assets. Icons live in assets/icons as
// 24x24 line-art SVG templates with a 1.8 default stroke width.
//
//go:embed assets/icons/*.svg
var cyAssets embed.FS
