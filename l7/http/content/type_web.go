// Copyright 2026
// license that can be found in the LICENSE file.

package content

// Web frontend, form, and WebAssembly MIME content types.
const (
	TypeForm        ContentType = "multipart/form-data"
	TypeHTML        ContentType = "text/html"
	TypeXHTML       ContentType = "application/xhtml+xml"
	TypeCSS         ContentType = "text/css"
	TypeJS          ContentType = "text/javascript"
	TypeJSModule    ContentType = TypeJS
	TypeWebManifest ContentType = "application/manifest+json"
	TypeWasm        ContentType = "application/wasm"
)
