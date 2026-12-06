package models

import (
	"time"
	"uuid"
)

// APIToken es el acceso stateless que usa la SPA para llamar la API
// El hash es lo unico que queda en la base y el token plano se devuelve una sola vez
// RevokedAt y ExpiresAt nos permiten invalidar un acceso sin borrar el historial
type APIToken struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

func (APIToken) TableName() string {
	return "api_tokens"
}
