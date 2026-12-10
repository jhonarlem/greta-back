package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
)

const apiRequestsPerMinute = 120

// authedRoutes deja el guard Bearer y el limite general por usuario
// El throttle va despues de Via para que cuente por usuario y no por IP
func authedRoutes(route *routing.Router) *routing.Router {
	return route.Middleware(
		frameworkauth.Via(apitokens.User),
		middleware.ThrottlePerMinute(apiRequestsPerMinute),
	)
}
