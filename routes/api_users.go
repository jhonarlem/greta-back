package routes

import (
	"go.laravel.com/routing"

	"app/handlers/userpasswords"
	"app/handlers/users"
	appmiddleware "app/middleware"
	"app/models"
)

func userRoutes(route *routing.Router) {
	admin := authedRoutes(route).Middleware(
		appmiddleware.RequireRole{Roles: []models.Role{models.RoleAdmin}},
	)

	admin.Get("/users", users.Index)
	admin.Post("/users", users.Store)
	admin.Get("/users/{user}", users.Show)
	admin.Patch("/users/{user}", users.Update)
	admin.Delete("/users/{user}", users.Destroy)
	admin.Put("/users/{user}/password", userpasswords.Update)
}
