package models

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/auth"
)

// Role define los tres perfiles que maneja la clinica
// Se usa un tipo propio para que el compilador nos ayude si escribimos mal un rol
type Role string

const (
	RoleAdmin       Role = "admin"
	RoleVeterinario Role = "veterinario"
	RolePropietario Role = "propietario"
)

// User es la cuenta con la que alguien entra al sistema
// El perfil de propietario o veterinario se conecta despues desde su propia tabla
// El ID es UUID v7 y Laravel Go lo genera solo cuando creamos el registro
type User struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	Role            Role       `json:"role" db:",default"`
	IsActive        bool       `json:"is_active"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// IsAdmin nos sirve para las reglas que solo puede hacer el administrador
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsVeterinario lo usamos cuando la accion depende de la agenda del veterinario
func (u *User) IsVeterinario() bool {
	return u.Role == RoleVeterinario
}

// IsPropietario lo usamos para limitar el acceso a las mascotas y recibos propios
func (u *User) IsPropietario() bool {
	return u.Role == RolePropietario
}
