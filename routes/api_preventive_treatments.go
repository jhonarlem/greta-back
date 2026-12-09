package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/petcards"
	"app/handlers/preventivealerts"
	"app/handlers/preventivetreatments"
)

func preventiveTreatmentRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/preventive-treatments", preventivetreatments.Index)
	authed.Get("/preventive-treatments/alerts", preventivealerts.Index)
	authed.Post("/preventive-treatments", preventivetreatments.Store)
	authed.Get("/preventive-treatments/{preventiveTreatment}", preventivetreatments.Show)
	authed.Get("/pets/{pet}/card", petcards.Show)
}
