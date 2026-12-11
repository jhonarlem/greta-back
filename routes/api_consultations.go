package routes

import (
	"go.laravel.com/routing"

	"app/handlers/consultations"
)

func consultationRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/consultations", consultations.Index)
	authed.Post("/consultations", consultations.Store)
	authed.Get("/consultations/{consultation}", consultations.Show)
}
