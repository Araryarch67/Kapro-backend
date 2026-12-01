// Package api menyematkan kontrak openapi.yaml ke dalam biner.
package api

import _ "embed"

//go:embed openapi.yaml
var OpenAPI []byte
