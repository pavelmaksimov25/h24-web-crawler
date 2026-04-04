package templates

import "embed"

//go:embed *.html
var Files embed.FS

//go:embed *.js
var StaticFiles embed.FS
