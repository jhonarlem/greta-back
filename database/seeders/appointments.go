package seeders

import (
	"context"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type seedAppointment struct {
	PetID    uuid.UUID
	VetIndex int
	StartAt  time.Time
	EndAt    time.Time
	Reason   string
	Status   models.AppointmentStatus
}

// appointments deja una agenda realista: dias pasados, agenda de hoy y proximos dias.
// Se puede correr varias veces porque busca por mascota y hora de inicio.
func appointments(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "pets"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "veterinarians"); err != nil {
		return err
	}

	pets, err := model.Query[models.Pet]().
		WhereEq("status", models.PetStatusActiva).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return err
	}
	if len(pets) == 0 {
		return nil
	}

	vets, err := model.Query[models.Veterinarian]().
		WhereEq("is_active", true).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}
	if len(vets) == 0 {
		return nil
	}

	reasons := []string{
		"CONSULTA GENERAL",
		"VACUNACION",
		"CONTROL",
		"DESPARASITACION",
		"BAÑO MEDICADO",
		"ESTERILIZACION",
		"CONSULTA DERMATOLOGICA",
		"CONTROL POSTQUIRURGICO",
	}

	pastOffsets := []int{-42, -35, -30, -28, -25, -21, -18, -14, -10, -7, -5, -3, -2, -1}
	pastStatuses := []models.AppointmentStatus{
		models.AppointmentCompletada,
		models.AppointmentCompletada,
		models.AppointmentCancelada,
		models.AppointmentCompletada,
		models.AppointmentNoAsistio,
		models.AppointmentCompletada,
	}
	pastSlots := [][2]int{{8, 30}, {11, 0}, {15, 0}}

	todaySlots := [][2]int{
		{8, 0}, {8, 30}, {9, 0}, {9, 30}, {10, 0}, {10, 30},
		{11, 0}, {11, 30}, {14, 0}, {14, 30}, {15, 0}, {15, 30},
	}
	todayStatuses := []models.AppointmentStatus{
		models.AppointmentCompletada,
		models.AppointmentCompletada,
		models.AppointmentCancelada,
		models.AppointmentNoAsistio,
		models.AppointmentCompletada,
		models.AppointmentEnAtencion,
		models.AppointmentProgramada,
		models.AppointmentProgramada,
		models.AppointmentCompletada,
		models.AppointmentProgramada,
		models.AppointmentProgramada,
		models.AppointmentCancelada,
	}

	futureOffsets := []int{1, 2, 3, 4, 5, 7, 10, 12, 14, 18}
	futureSlots := [][2]int{{8, 30}, {11, 30}, {15, 30}}

	var rows []seedAppointment
	addRow := func(petIndex, vetIndex, offset, hour, minute int, reason string, status models.AppointmentStatus) {
		pet := pets[petIndex%len(pets)]
		start := seedRelativeDate(ctx, offset, hour, minute)
		rows = append(rows, seedAppointment{
			PetID: pet.ID, VetIndex: vetIndex % len(vets),
			StartAt: start, EndAt: start.Add(30 * time.Minute),
			Reason: reason, Status: status,
		})
	}

	dayIndex := 0
	for _, offset := range pastOffsets {
		for slotIndex, slot := range pastSlots {
			status := pastStatuses[(dayIndex+slotIndex)%len(pastStatuses)]
			reason := reasons[(dayIndex*3+slotIndex)%len(reasons)]
			addRow(dayIndex*3+slotIndex, dayIndex+slotIndex, offset, slot[0], slot[1], reason, status)
		}
		dayIndex++
	}

	for slotIndex, slot := range todaySlots {
		reason := reasons[slotIndex%len(reasons)]
		if slotIndex == 2 {
			reason = "CONSULTA GENERAL"
		}
		addRow(slotIndex+1, slotIndex, 0, slot[0], slot[1], reason, todayStatuses[slotIndex])
	}

	for index, offset := range futureOffsets {
		for slotIndex, slot := range futureSlots {
			reason := reasons[(index*3+slotIndex+3)%len(reasons)]
			addRow(index*3+slotIndex+5, index+slotIndex+2, offset, slot[0], slot[1], reason, models.AppointmentProgramada)
		}
	}

	for _, item := range rows {
		vet := vets[item.VetIndex]
		_, _, err = model.FirstOrCreate[models.Appointment](ctx, db.Values{
			"pet_id":   item.PetID,
			"start_at": item.StartAt,
		}, db.Values{
			"veterinarian_id": vet.ID,
			"end_at":          item.EndAt,
			"reason":          item.Reason,
			"status":          item.Status,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
