// Package web встраивает шаблоны и статические файлы в бинарник.
package web

import "embed"

//go:embed templates static
var FS embed.FS
