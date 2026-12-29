package users

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/mensajes"
)

type IndexRequest struct {
	Role   string `json:"role"`
	Active *bool  `json:"active"`
	Search string `json:"search"`
}

type StoreRequest struct {
	Name                 string      `json:"name" transform:"uppercase"`
	Email                string      `json:"email" transform:"lowercase"`
	Password             string      `json:"password"`
	PasswordConfirmation string      `json:"password_confirmation"`
	Role                 models.Role `json:"role"`
	IsActive             *bool       `json:"is_active"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Email,
			rule.Required.Message(mensajes.Requerido),
			rule.Email.Message(mensajes.EmailInvalido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.User]().Message(mensajes.CorreoDuplicado),
		).Label("correo"),
		rule.Field(&f.Password,
			rule.Required.Message(mensajes.Requerido),
			rule.Min(8).Message(mensajes.PasswordCorta),
			hash.Password.Message(mensajes.PasswordLarga),
			rule.Confirmed.Message(mensajes.PasswordNoCoincide),
		).Label("contraseña"),
		rule.Field(&f.Role,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.RoleAdmin, models.RoleVeterinario, models.RolePropietario).Message(mensajes.RolInvalido),
		).Label("rol"),
		rule.Field(&f.IsActive).Invalid(mensajes.BooleanoInvalido).Label("activo"),
	)
}

type UpdateRequest struct {
	Name     validation.Sometimes[string]      `json:"name" transform:"uppercase"`
	Email    validation.Sometimes[string]      `json:"email" transform:"lowercase"`
	Role     validation.Sometimes[models.Role] `json:"role"`
	IsActive validation.Sometimes[bool]        `json:"is_active"`

	user *models.User
}

func (f *UpdateRequest) Rules() validation.Rules {
	uniqueEmail := model.Unique[models.User]().Message(mensajes.CorreoDuplicado).Ignore(f.user)

	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Email,
			rule.Required.Message(mensajes.Requerido),
			rule.Email.Message(mensajes.EmailInvalido),
			rule.Max(255).Message(mensajes.Maximo),
			uniqueEmail,
		).Label("correo"),
		rule.Field(&f.Role,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.RoleAdmin, models.RoleVeterinario, models.RolePropietario).Message(mensajes.RolInvalido),
		).Label("rol"),
		rule.Field(&f.IsActive).Invalid(mensajes.BooleanoInvalido).Label("activo"),
	)
}

// Index lista los usuarios en paginas y permite filtrar por rol estado y busqueda
// El orden es por fecha de creacion y luego por id para que la pagina sea estable
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]()

	if filters.Role != "" {
		switch models.Role(filters.Role) {
		case models.RoleAdmin, models.RoleVeterinario, models.RolePropietario:
			query = query.WhereEq("role", filters.Role)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.RolInvalido)
		}
	}

	if filters.Active != nil {
		query = query.WhereEq("is_active", *filters.Active)
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false)
		})
	}

	page, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}

// Show devuelve un usuario por el id de la ruta
// Si el id no existe o no es un UUID valido el framework responde 404
func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": user})
}

// Update cambia solo los campos que llegan en el PATCH
// El correo se valida como unico pero ignora el usuario que estamos editando
func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{user: &user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &user, db.Values{
		"name":      form.Name,
		"email":     form.Email,
		"role":      form.Role,
		"is_active": form.IsActive,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CorreoDuplicado)
		}

		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": user})
}

// Destroy desactiva el usuario en vez de borrarlo
// No se borra fisicamente porque puede tener historial clinico o recibos
// Tambien revoca sus tokens para que no pueda volver a entrar
// Tampoco dejamos que un admin se desactive a si mismo
func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == user.ID {
		return web.Abortf(http.StatusConflict, "No puedes desactivar tu propio usuario")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, db.Values{"is_active": false}); err != nil {
			return err
		}

		_, err := db.Exec(ctx,
			"update api_tokens set revoked_at = now() where user_id = ? and revoked_at is null",
			user.ID,
		)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Store crea un usuario con la clave hasheada
// Si el rol viene vacio la validacion falla antes de tocar la base
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	active := true
	if form.IsActive != nil {
		active = *form.IsActive
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
		Role:     form.Role,
		IsActive: active,
	}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CorreoDuplicado)
		}

		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": user}).WithStatus(http.StatusCreated)
}
