// Copyright 2026
// license that can be found in the LICENSE file.

package content

// Structured data interchange MIME content types (JSON, YAML, XML, CSV).
const (
	TypeJSON    ContentType = "application/json"
	TypeLDJSON  ContentType = "application/ld+json"
	TypeYAML    ContentType = "text/yaml"
	TypeYAMLAlt ContentType = "application/x-yaml"
	TypeXML     ContentType = "application/xml"
	TypeCSV     ContentType = "text/csv"
)
