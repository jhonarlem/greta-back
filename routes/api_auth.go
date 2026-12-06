package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	apiauth "app/handlers/auth"
)

func authRoutes(route *routing.Router) {
	route.Post("/auth/login", apiauth.Login)

	protected := route.Middleware(frameworkauth.Via(apitokens.User))
	protected.Get("/auth/me", apiauth.Me)
	protected.Post("/auth/logout", apiauth.Logout)
}
