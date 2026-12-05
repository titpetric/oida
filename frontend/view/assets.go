package view

import (
	"embed"
	"io/fs"
	"strings"
	"sync"

	"github.com/a-h/templ"
)

// assetFS holds the front end assets, and the built browser library beside
// them. The whole asset tree is embedded, so dropping a file into it serves
// without touching this file.
//
//go:embed all:assets all:dist
var assetFS embed.FS

// AssetPrefix is the route the asset tree is served under, relative to the
// mount path.
const AssetPrefix = "/assets/"

// traceAsset is the served path of the browser library built into dist.
const traceAsset = "assets/oida-trace.js"

// assetsFS serves the built browser library under the asset tree.
type assetsFS struct {
	embed.FS
}

// Open reads one served asset, mapping the browser library into dist.
func (f assetsFS) Open(name string) (fs.File, error) {
	return f.FS.Open(assetPath(name))
}

// ReadFile reads one served asset, mapping the browser library into dist.
func (f assetsFS) ReadFile(name string) ([]byte, error) {
	return f.FS.ReadFile(assetPath(name))
}

// assetPath maps a served asset to the path it is embedded under.
func assetPath(name string) string {
	if name == traceAsset {
		return "dist/oida-trace.js"
	}
	return name
}

// Assets returns the embedded tree, whose paths line up with the URLs they are
// served at.
func Assets() fs.FS {
	return assetsFS{FS: assetFS}
}

// asset reads one embedded asset, returning an empty string when it is absent.
func asset(name string) string {
	data, err := fs.ReadFile(Assets(), name)
	if err != nil {
		return ""
	}
	return string(data)
}

// styleSheet is the front end stylesheet.
var styleSheet = sync.OnceValue(func() string {
	return asset("assets/oida.css")
})

// assetMarker is the placeholder the stylesheet uses for its own asset URLs.
// The sheet is served from {OIDA_PATH}/assets/ and also inlined into a document at
// {OIDA_PATH}, so a relative URL cannot be right in both places.
const assetMarker = "asset:"

// styleSheetFor returns the stylesheet with its asset URLs pointed at base.
func styleSheetFor(base string) string {
	return strings.ReplaceAll(styleSheet(), assetMarker, base)
}

// StyleSheet returns the embedded stylesheet of the debug front end, with its
// asset URLs resolved against base, which is the mount path plus /assets/.
func StyleSheet(base string) string {
	return styleSheetFor(base)
}

// LiveScript returns the embedded live view script of the debug front end. It
// subscribes to the event stream and swaps in the section the server renders.
func LiveScript() string {
	return asset("assets/oida.js")
}

// styleElement returns the stylesheet inlined into the document head, so a page
// renders standalone when the asset route is unreachable. The content is
// embedded at compile time, never user input.
func styleElement(base string) templ.Component {
	return templ.Raw("<style>" + styleSheetFor(base) + "</style>")
}
