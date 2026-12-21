// Package openapi embeds the committed OpenAPI specification served by the app.
package openapi

import _ "embed"

//go:embed openapi.yaml
var Specification []byte
