package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

// Consultation es la atencion clinica de una mascota
// Es append-only: no se edita ni se borra, las correcciones van con otra consulta
// AppointmentID es opcional porque puede haber consulta sin cita
type Consultation struct {
	ID              uuid.UUID        `json:"id"`
	AppointmentID   *uuid.UUID       `json:"appointment_id"`
	PetID           uuid.UUID        `json:"pet_id"`
	VeterinarianID  uuid.UUID        `json:"veterinarian_id"`
	ConsultedAt     time.Time        `json:"consulted_at"`
	WeightKg        *numeric.Decimal `json:"weight_kg"`
	TemperatureC    *numeric.Decimal `json:"temperature_c"`
	HeartRate       *int             `json:"heart_rate"`
	RespiratoryRate *int             `json:"respiratory_rate"`
	Reason          string           `json:"reason"`
	Symptoms        *string          `json:"symptoms"`
	Diagnosis       string           `json:"diagnosis"`
	Treatment       *string          `json:"treatment"`
	Observations    *string          `json:"observations"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`

	Appointment          *Appointment          `json:"appointment,omitzero" model:"belongs_to"`
	Pet                  *Pet                  `json:"pet,omitzero" model:"belongs_to"`
	Veterinarian         *Veterinarian         `json:"veterinarian,omitzero" model:"belongs_to"`
	Products             []ConsultationProduct `json:"products,omitzero" model:"has_many"`
	PreventiveTreatments []PreventiveTreatment `json:"preventive_treatments,omitzero" model:"has_many"`
}

func (Consultation) TableName() string {
	return "consultations"
}

// ConsultationProduct es una linea de producto usada en la consulta
// UnitPrice se congela para que un cambio de precio no altere la historia
type ConsultationProduct struct {
	ID                  uuid.UUID       `json:"id"`
	ConsultationID      uuid.UUID       `json:"consultation_id"`
	ProductID           uuid.UUID       `json:"product_id"`
	Quantity            numeric.Decimal `json:"quantity"`
	UnitPrice           float64         `json:"unit_price"`
	AdministrationRoute *string         `json:"administration_route"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

func (ConsultationProduct) TableName() string {
	return "consultation_products"
}
