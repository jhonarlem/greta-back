package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/actions"
	"app/models"
)

// ViewAnyAppointment deja que cada rol vea su alcance
// El handler filtra admin veterinario y propietario
func ViewAnyAppointment() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

func CreateAppointment() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

func ViewAppointment(appointment *models.Appointment) auth.Ability[models.User] {
	return appointmentScope(appointment)
}

func UpdateAppointment(appointment *models.Appointment) auth.Ability[models.User] {
	return appointmentScope(appointment)
}

// appointmentScope deja pasar al admin
// El veterinario solo entra a su agenda y el propietario a las citas de sus mascotas
// Un acceso ajeno responde 404 para no revelar que existe
func appointmentScope(appointment *models.Appointment) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		if user.IsVeterinario() {
			veterinarian, err := actions.VeterinarianForUser(ctx, user)
			if err != nil {
				return err
			}
			if veterinarian == nil || veterinarian.ID != appointment.VeterinarianID {
				return auth.DenyAsNotFound()
			}

			return nil
		}

		owner, err := actions.OwnerForUser(ctx, user)
		if err != nil {
			return err
		}
		if owner == nil || appointment.Pet == nil || owner.ID != appointment.Pet.OwnerID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
