package models

import (
	"time"
	"uuid"
)

// AppointmentStatus maneja el ciclo de vida de una cita
// Los estados terminales no se vuelven a mover
type AppointmentStatus string

const (
	AppointmentProgramada AppointmentStatus = "programada"
	AppointmentEnAtencion AppointmentStatus = "en_atencion"
	AppointmentCompletada AppointmentStatus = "completada"
	AppointmentCancelada  AppointmentStatus = "cancelada"
	AppointmentNoAsistio  AppointmentStatus = "no_asistio"
)

// Appointment es la cita de una mascota con un veterinario
// StartAt y EndAt se guardan en UTC y la respuesta los muestra en Bogota
// El motivo se guarda en mayusculas porque es texto libre
type Appointment struct {
	ID             uuid.UUID         `json:"id"`
	PetID          uuid.UUID         `json:"pet_id"`
	VeterinarianID uuid.UUID         `json:"veterinarian_id"`
	StartAt        time.Time         `json:"start_at"`
	EndAt          time.Time         `json:"end_at"`
	Reason         string            `json:"reason"`
	Status         AppointmentStatus `json:"status" db:",default"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`

	Pet          *Pet          `json:"pet,omitzero" model:"belongs_to"`
	Veterinarian *Veterinarian `json:"veterinarian,omitzero" model:"belongs_to"`
}

func (Appointment) TableName() string {
	return "appointments"
}
