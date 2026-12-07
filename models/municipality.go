package models

import (
	"time"
	"uuid"
)

// Municipality es un municipio de Colombia tomado del catalogo DANE
// APIID conserva el id original del JSON para poder sembrar sin perder la referencia
type Municipality struct {
	ID         uuid.UUID `json:"id"`
	APIID      int64     `json:"api_id" db:"api_id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Department string    `json:"department"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Municipality) TableName() string {
	return "municipalities"
}
