package auth

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/mensajes"
)

type LoginRequest struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *LoginRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message(mensajes.Requerido),
			rule.Email.Message(mensajes.EmailInvalido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("correo"),
		rule.Field(&f.Password,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("contraseña"),
	)
}

type loginData struct {
	Token     string      `json:"token"`
	TokenType string      `json:"token_type"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      models.User `json:"user"`
}

type loginResponse struct {
	Data loginData `json:"data"`
}

// Login valida email y password y devuelve un token nuevo
// Si el usuario esta inactivo no lo deja entrar aunque la clave sea correcta
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abortf(http.StatusUnauthorized, "Credenciales inválidas")
		}

		return web.Fail(err)
	}

	if !user.IsActive {
		return web.Abortf(http.StatusForbidden, "El usuario está inactivo")
	}
	if !hash.Check(form.Password, user.Password) {
		return web.Abortf(http.StatusUnauthorized, "Credenciales inválidas")
	}

	token, record, err := actions.IssueToken(r, &user, "login")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loginResponse{
		Data: loginData{
			Token:     token,
			TokenType: "Bearer",
			ExpiresAt: record.ExpiresAt.In(services.From(r).Location),
			User:      user,
		},
	})
}

// Me devuelve el usuario que el guard encontro con el token
// Si la ruta no tuviera el guard esto no deberia usarse
func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	return web.JSON(map[string]any{"data": user})
}

// Logout revoca el token actual para que no se pueda volver a usar
func Logout(r *web.Request) *web.Response {
	if err := actions.RevokeCurrentToken(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
