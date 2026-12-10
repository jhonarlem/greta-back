package routes

import (
	"go.laravel.com/routing"

	"app/handlers/pethistories"
)

func medicalHistoryRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/pets/{pet}/history", pethistories.Show)
}
