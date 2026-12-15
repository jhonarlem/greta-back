package veterinarians

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
)

type IndexRequest struct {
	Search string `json:"search"`
	Active *bool  `json:"active"`
}

type StoreRequest struct {
	UserID           uuid.UUID `json:"user_id"`
	ProfessionalCard string    `json:"professional_card" transform:"uppercase"`
	Specialty        *string   `json:"specialty" transform:"uppercase"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.User]().
				Where("role", string(models.RoleVeterinario)).
				Message(mensajes.UsuarioNoVeterinario),
			model.Unique[models.Veterinarian]("user_id").Message(mensajes.VeterinarioDuplicado),
		).Invalid(mensajes.UsuarioInvalido).Label("usuario"),
		rule.Field(&f.ProfessionalCard,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.Veterinarian]("professional_card").Message(mensajes.TarjetaDuplicada),
		).Label("tarjeta profesional"),
		rule.Field(&f.Specialty, rule.Max(255).Message(mensajes.Maximo)).Label("especialidad"),
	)
}

type UpdateRequest struct {
	ProfessionalCard validation.Sometimes[string]  `json:"professional_card" transform:"uppercase"`
	Specialty        validation.Sometimes[*string] `json:"specialty" transform:"uppercase"`
	IsActive         validation.Sometimes[bool]    `json:"is_active"`

	veterinarian *models.Veterinarian
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProfessionalCard,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.Veterinarian]("professional_card").Ignore(f.veterinarian).Message(mensajes.TarjetaDuplicada),
		).Label("tarjeta profesional"),
		rule.Field(&f.Specialty, rule.Max(255).Message(mensajes.Maximo)).Label("especialidad"),
		rule.Field(&f.IsActive).Invalid(mensajes.BooleanoInvalido).Label("activo"),
	)
}

type veterinarianResponse struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	UserName         string    `json:"user_name"`
	UserEmail        string    `json:"user_email"`
	UserActive       bool      `json:"user_active"`
	ProfessionalCard string    `json:"professional_card"`
	Specialty        *string   `json:"specialty"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func toResponse(veterinarian models.Veterinarian) veterinarianResponse {
	userName := ""
	userEmail := ""
	userActive := false
	if veterinarian.User != nil {
		userName = veterinarian.User.Name
		userEmail = veterinarian.User.Email
		userActive = veterinarian.User.IsActive
	}

	return veterinarianResponse{
		ID:               veterinarian.ID,
		UserID:           veterinarian.UserID,
		UserName:         userName,
		UserEmail:        userEmail,
		UserActive:       userActive,
		ProfessionalCard: veterinarian.ProfessionalCard,
		Specialty:        veterinarian.Specialty,
		IsActive:         veterinarian.IsActive,
		CreatedAt:        veterinarian.CreatedAt,
		UpdatedAt:        veterinarian.UpdatedAt,
	}
}

// Index lista el catalogo de veterinarios para cualquier usuario autenticado
// Se puede buscar por tarjeta especialidad nombre o correo
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnyVeterinarian()); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Veterinarian]().With("user")

	if filters.Active != nil {
		query = query.WhereEq("is_active", *filters.Active)
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Veterinarian]) *model.Builder[models.Veterinarian] {
			return q.WhereLike("professional_card", pattern, false).
				OrWhereLike("specialty", pattern, false).
				OrWhereHas("user", func(u *model.Builder[models.User]) *model.Builder[models.User] {
					return u.WhereLike("name", pattern, false).
						OrWhereLike("email", pattern, false)
				})
		})
	}

	page, err := query.
		OrderBy("professional_card").
		OrderBy("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(toResponse))
}

// Me devuelve el perfil del veterinario autenticado
func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	veterinarian, err := actions.VeterinarianForUser(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if veterinarian == nil {
		return web.Abortf(http.StatusForbidden, mensajes.VeterinarioNoVinculado)
	}

	loaded, err := model.Query[models.Veterinarian]().
		With("user").
		WhereEq("id", veterinarian.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(loaded)})
}

// Show devuelve un veterinario por UUID para el catalogo
func Show(r *web.Request) *web.Response {
	veterinarian, err := model.Query[models.Veterinarian]().
		With("user").
		FromRoute(r, "veterinarian")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewVeterinarian(&veterinarian)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(veterinarian)})
}

// Store crea el perfil de un usuario que ya tiene rol veterinario
// La cuenta se crea antes desde el modulo de usuarios
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateVeterinarian()); err != nil {
		return web.Fail(err)
	}

	veterinarian := models.Veterinarian{
		UserID:           form.UserID,
		ProfessionalCard: form.ProfessionalCard,
		Specialty:        form.Specialty,
		IsActive:         true,
	}
	if err := model.Create(r, &veterinarian); err != nil {
		return web.Fail(err)
	}

	user, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}
	veterinarian.User = &user

	return web.JSON(map[string]any{"data": toResponse(veterinarian)}).WithStatus(http.StatusCreated)
}

// Update cambia solo los campos que llegan en el PATCH
// El veterinario solo puede cambiar su especialidad
func Update(r *web.Request) *web.Response {
	veterinarian, err := model.Query[models.Veterinarian]().
		With("user").
		FromRoute(r, "veterinarian")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateVeterinarian(&veterinarian)); err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{veterinarian: &veterinarian}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !user.IsAdmin() && (form.ProfessionalCard.Present || form.IsActive.Present) {
		return web.Abortf(http.StatusForbidden, mensajes.SoloEspecialidad)
	}

	err = model.Update(r, &veterinarian, db.Values{
		"professional_card": form.ProfessionalCard,
		"specialty":         form.Specialty,
		"is_active":         form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	updated, err := model.Query[models.Veterinarian]().
		With("user").
		WhereEq("id", veterinarian.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(updated)})
}

// Destroy desactiva el perfil sin borrarlo
// La cuenta se desactiva aparte desde el modulo de usuarios
func Destroy(r *web.Request) *web.Response {
	veterinarian, err := model.FromRoute[models.Veterinarian](r, "veterinarian")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteVeterinarian(&veterinarian)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &veterinarian, db.Values{"is_active": false}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
