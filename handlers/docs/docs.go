package docs

import (
	"go.laravel.com/web"

	"app/resources/openapi"
)

// Spec entrega el contrato OpenAPI en YAML
func Spec(_ *web.Request) *web.Response {
	return web.Text(openapi.Spec).WithHeader("Content-Type", "application/yaml; charset=utf-8")
}

// Swagger entrega la pagina de Swagger UI
func Swagger(_ *web.Request) *web.Response {
	return web.HTML(openapi.SwaggerUI)
}
