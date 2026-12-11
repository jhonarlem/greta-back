package userpasswords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/mensajes"
)

type UpdateRequest struct {
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password,
			rule.Required.Message(mensajes.Requerido),
			rule.Min(8).Message(mensajes.PasswordCorta),
			hash.Password.Message(mensajes.PasswordLarga),
			rule.Confirmed.Message(mensajes.PasswordNoCoincide),
		).Label("contraseña"),
	)
}

// Update cambia la contraseña de un usuario
// La contraseña nueva se hashea y nunca se devuelve en la respuesta
func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
