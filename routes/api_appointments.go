package routes

import (
	"go.laravel.com/routing"

	"app/handlers/appointments"
)

func appointmentRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/appointments", appointments.Index)
	authed.Get("/appointments/availability", appointments.Availability)
	authed.Post("/appointments", appointments.Store)
	authed.Get("/appointments/{appointment}", appointments.Show)
	authed.Patch("/appointments/{appointment}", appointments.Update)
}
