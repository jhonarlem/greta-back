package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/products"
)

func productRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/products", products.Index)
	authed.Post("/products", products.Store)
	authed.Get("/products/{product}", products.Show)
	authed.Patch("/products/{product}", products.Update)
	authed.Delete("/products/{product}", products.Destroy)
}
