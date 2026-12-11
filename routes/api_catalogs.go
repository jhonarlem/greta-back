package routes

import (
	"go.laravel.com/routing"

	"app/handlers/municipalities"
)

func catalogRoutes(route *routing.Router) {
	authenticated := authedRoutes(route)

	authenticated.Get("/municipalities", municipalities.Index)
}
