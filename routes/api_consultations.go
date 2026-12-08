package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/consultations"
)

func consultationRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/consultations", consultations.Index)
	authed.Post("/consultations", consultations.Store)
	authed.Get("/consultations/{consultation}", consultations.Show)
}
