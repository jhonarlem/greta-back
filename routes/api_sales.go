package routes

import (
	"go.laravel.com/routing"

	"app/handlers/salereturns"
	"app/handlers/sales"
)

func saleRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/sales", sales.Index)
	authed.Post("/sales", sales.Store)
	authed.Get("/sales/{sale}", sales.Show)
	authed.Post("/sales/{sale}/void", sales.Void)
	authed.Get("/sales/{sale}/returns", salereturns.Index)
	authed.Post("/sales/{sale}/returns", salereturns.Store)
	authed.Get("/sale-returns/{saleReturn}", salereturns.Show)
}
