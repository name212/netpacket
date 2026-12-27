// Copyright 2026
// license that can be found in the LICENSE file.

package content

import (
	"fmt"
	"net/http"
	"strings"
)

// ContentTypeHeader is the canonical HTTP Content-Type header name.
const ContentTypeHeader = "Content-Type"

// ContentType aliases string to represent a MIME media type.
type ContentType = string

// Core generic MIME content types.
const (
	TypeNo ContentType = ""

	TypeBytes ContentType = "application/octet-stream"
	TypeText  ContentType = "text/plain"
)

var textTypes = map[string]struct{}{
	TypeText:      {},
	TypeDocMD:     {},
	TypeScriptSh:  {},
	TypeScriptPHP: {},
	TypeJSON:      {},
	TypeYAML:      {},
	TypeYAMLAlt:   {},
	TypeXML:       {},
	TypeCSV:       {},
	TypeHTML:      {},
	TypeXHTML:     {},
	TypeCSS:       {},
	TypeJS:        {},
}

// CustomContentType returns t as a [ContentType].
func CustomContentType(t string) ContentType {
	return t
}

// ResponseContentType extracts the base MIME media type (without parameters such as charset) from r.
func ResponseContentType(r *http.Response) ContentType {
	if r == nil || len(r.Header) == 0 {
		return TypeNo
	}

	ctFull := r.Header.Get(ContentTypeHeader)
	if ctFull == "" {
		return TypeNo
	}

	return strings.TrimSpace(strings.Split(ctFull, ";")[0])
}

// SetTypeHeader sets the Content-Type header on w, appending charset (defaulting to utf-8) for textual types.
func SetTypeHeader(w http.ResponseWriter, ct ContentType, encoding ...string) {
	w.Header().Add(ContentTypeHeader, getContentTypeHeader(ct, encoding))
}

// AppendContentType writes the formatted Content-Type header value into dest.
func AppendContentType(dest map[string]string, ct ContentType, encoding ...string) {
	dest[ContentTypeHeader] = getContentTypeHeader(ct, encoding)
}

// IsText reports whether t is a textual MIME type that accepts a charset parameter.
func IsText(t ContentType) bool {
	_, ok := textTypes[t]
	return ok
}

func getContentTypeHeader(ct ContentType, encoding []string) string {
	if ct == TypeNo {
		ct = TypeBytes
	}

	res := ct
	if IsText(ct) {
		enc := "utf-8"
		if len(encoding) > 0 && encoding[0] != "" {
			enc = encoding[0]
		}
		res = fmt.Sprintf("%s; charset=%s", res, enc)
	}

	return res
}
