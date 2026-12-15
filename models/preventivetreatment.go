package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
)

// PreventiveTreatmentType separa vacunas desparasitaciones y otros preventivos
type PreventiveTreatmentType string

const (
	PreventiveTreatmentVacuna          PreventiveTreatmentType = "vacuna"
	PreventiveTreatmentDesparasitacion PreventiveTreatmentType = "desparasitacion"
	PreventiveTreatmentOtro            PreventiveTreatmentType = "otro"
)

// PreventiveTreatment es una vacuna o desparasitacion aplicada a una mascota
// ConsultationID es opcional porque se puede aplicar durante una consulta o aparte
// ProductID es opcional porque la vacuna tambien se puede registrar sin inventario
// ApplicationDate y NextDoseDate son fechas del calendario y las usa el carne
type PreventiveTreatment struct {
	ID                uuid.UUID               `json:"id"`
	PetID             uuid.UUID               `json:"pet_id"`
	ConsultationID    *uuid.UUID              `json:"consultation_id"`
	VeterinarianID    uuid.UUID               `json:"veterinarian_id"`
	ProductID         *uuid.UUID              `json:"product_id"`
	Type              PreventiveTreatmentType `json:"type"`
	BiologicalName    string                  `json:"biological_name"`
	Laboratory        *string                 `json:"laboratory"`
	Lot               *string                 `json:"lot"`
	LotExpirationDate *date.Date              `json:"lot_expiration_date"`
	ApplicationDate   date.Date               `json:"application_date"`
	NextDoseDate      *date.Date              `json:"next_dose_date"`
	AdministeredDose  *string                 `json:"administered_dose"`
	Notes             *string                 `json:"notes"`
	CreatedAt         time.Time               `json:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at"`

	Pet          *Pet          `json:"pet,omitzero" model:"belongs_to"`
	Consultation *Consultation `json:"consultation,omitzero" model:"belongs_to"`
	Veterinarian *Veterinarian `json:"veterinarian,omitzero" model:"belongs_to"`
	Product      *Product      `json:"product,omitzero" model:"belongs_to"`
}

func (PreventiveTreatment) TableName() string {
	return "preventive_treatments"
}
