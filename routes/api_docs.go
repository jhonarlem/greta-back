package routes

import (
	"go.laravel.com/routing"

	"app/handlers/docs"
)

func docsRoutes(route *routing.Router) {
	route.Get("/docs", docs.Swagger)
	route.Get("/openapi.yaml", docs.Spec)
}
