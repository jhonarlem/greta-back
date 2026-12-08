package models

import (
	"time"
	"uuid"
)

// Veterinarian es el perfil profesional de una cuenta con rol veterinario
// UserID es unico porque una cuenta solo puede tener un perfil
// ProfessionalCard es la tarjeta profesional y tambien es unica
type Veterinarian struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	ProfessionalCard string    `json:"professional_card"`
	Specialty        *string   `json:"specialty"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Veterinarian) TableName() string {
	return "veterinarians"
}
