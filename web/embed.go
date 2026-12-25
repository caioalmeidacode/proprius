package web

import (
	"embed"
	"io/fs"
)

//go:embed app.css app.js fonts img index.html logo.js plan.js
var raw embed.FS

var Files fs.FS = stampedFS{raw}
