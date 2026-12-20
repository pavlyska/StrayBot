// Package assets embeds the pre-rendered Discord menu illustrations.
package assets

import "embed"

//go:generate go run ../cmd/banners
//go:embed menus/*.png
var Menus embed.FS
