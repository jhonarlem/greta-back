package routes

import (
	"go.laravel.com/routing"

	"app/handlers/products"
)

func productRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/products", products.Index)
	authed.Post("/products", products.Store)
	authed.Get("/products/{product}", products.Show)
	authed.Patch("/products/{product}", products.Update)
	authed.Delete("/products/{product}", products.Destroy)
}
