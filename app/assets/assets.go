// Package assets holds the built-in cat styles and the icons drawn from them.
package assets

import "embed"

// Styles holds one folder per built-in style: ten pose SVGs and style.json.
//
//go:embed styles
var Styles embed.FS

// Extensions holds the art of the extensions, grafted into every style.
//
//go:embed extensions
var Extensions embed.FS

// Props holds one folder per prop set; a style names the set it uses.
//
//go:embed props
var Props embed.FS
