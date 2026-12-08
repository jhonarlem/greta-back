package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/appointments"
)

func appointmentRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/appointments", appointments.Index)
	authed.Post("/appointments", appointments.Store)
	authed.Get("/appointments/{appointment}", appointments.Show)
	authed.Patch("/appointments/{appointment}", appointments.Update)
}
