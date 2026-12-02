package web

import "embed"

//go:embed app.css app.js fonts hw.js icons.js img index.html logo.js
var Files embed.FS
