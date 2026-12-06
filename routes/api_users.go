package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/userpasswords"
	"app/handlers/users"
	appmiddleware "app/middleware"
	"app/models"
)

func userRoutes(route *routing.Router) {
	admin := route.Middleware(
		frameworkauth.Via(apitokens.User),
		appmiddleware.RequireRole{Roles: []models.Role{models.RoleAdmin}},
	)

	admin.Get("/users", users.Index)
	admin.Post("/users", users.Store)
	admin.Get("/users/{user}", users.Show)
	admin.Patch("/users/{user}", users.Update)
	admin.Delete("/users/{user}", users.Destroy)
	admin.Put("/users/{user}/password", userpasswords.Update)
}
