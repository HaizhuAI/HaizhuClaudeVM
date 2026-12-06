package haizhuclaudevm

import (
	"embed"
	"io/fs"
)

// WebDistFS holds the compiled frontend SPA built from web/.
//
//go:embed all:web/dist
var WebDistFS embed.FS

// DistSubFS returns the embedded web/dist subtree ready for http.FileServer.
func DistSubFS() (fs.FS, error) {
	return fs.Sub(WebDistFS, "web/dist")
}
