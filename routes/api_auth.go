package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	apiauth "app/handlers/auth"
)

func authRoutes(route *routing.Router) {
	route.Post("/auth/login", apiauth.Login).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))

	protected := authedRoutes(route)
	protected.Get("/auth/me", apiauth.Me)
	protected.Post("/auth/logout", apiauth.Logout)
}
