package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/salereturns"
	"app/handlers/sales"
)

func saleRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/sales", sales.Index)
	authed.Post("/sales", sales.Store)
	authed.Get("/sales/{sale}", sales.Show)
	authed.Post("/sales/{sale}/void", sales.Void)
	authed.Get("/sales/{sale}/returns", salereturns.Index)
	authed.Post("/sales/{sale}/returns", salereturns.Store)
	authed.Get("/sale-returns/{saleReturn}", salereturns.Show)
}
