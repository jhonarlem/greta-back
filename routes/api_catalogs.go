package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/municipalities"
)

func catalogRoutes(route *routing.Router) {
	authenticated := route.Middleware(frameworkauth.Via(apitokens.User))

	authenticated.Get("/municipalities", municipalities.Index)
}
