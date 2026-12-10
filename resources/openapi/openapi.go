package openapi

import _ "embed"

//go:embed openapi.yaml
var Spec string

//go:embed swagger.html
var SwaggerUI string
