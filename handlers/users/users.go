package users

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Index lista los usuarios en paginas
// El orden es por fecha de creacion y luego por id para que la pagina sea estable
func Index(r *web.Request) *web.Response {
	page, err := model.Query[models.User]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}
