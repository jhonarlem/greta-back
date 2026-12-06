package routes

import (
	"go.laravel.com/routing"

	"app/handlers/auth"
)

func authRoutes(route *routing.Router) {
	route.Post("/auth/login", auth.Login)
}
