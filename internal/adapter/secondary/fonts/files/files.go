// Package files holds the font files Xdraw comes with.
package files

import "embed"

// Files are the fonts, and faces.json, which says what each file is.
//
//go:embed */*.woff2 faces.json
var Files embed.FS
