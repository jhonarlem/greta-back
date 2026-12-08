package municipalities

import (
	"fmt"
	"strings"
	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type IndexRequest struct {
	Search string `json:"search"`
}

type municipalityResponse struct {
	ID         uuid.UUID `json:"id"`
	APIID      int64     `json:"api_id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Department string    `json:"department"`
	Label      string    `json:"label"`
}

// Index busca municipios por nombre o departamento
// El label sale listo para que el frontend lo muestre como Neiva - Huila
// La busqueda parte el texto por espacios y guiones para aceptar Neiva Huila o Neiva - Huila
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Municipality]()

	search := strings.ReplaceAll(filters.Search, "-", " ")
	for _, term := range strings.Fields(search) {
		pattern := "%" + term + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Municipality]) *model.Builder[models.Municipality] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("department", pattern, false)
		})
	}

	page, err := query.
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(municipality models.Municipality) municipalityResponse {
		return municipalityResponse{
			ID:         municipality.ID,
			APIID:      municipality.APIID,
			Code:       municipality.Code,
			Name:       municipality.Name,
			Department: municipality.Department,
			Label:      fmt.Sprintf("%s - %s", municipality.Name, municipality.Department),
		}
	}))
}
