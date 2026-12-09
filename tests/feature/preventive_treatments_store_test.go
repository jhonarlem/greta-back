package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// El veterinario crea un tratamiento con su propio perfil
func TestVetsCanCreatePreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", preventiveTreatmentPayload(pet.ID.String())).
		AssertCreated().
		AssertJSONPath("data.biological_name", "VACUNA ANTIRRABICA").
		AssertJSONPath("data.laboratory", "MSD").
		AssertJSONPath("data.lot", "RAB-2026-01").
		AssertJSONPath("data.type", "vacuna").
		AssertJSONPath("data.application_date", "2026-12-01").
		AssertJSONPath("data.next_dose_date", "2027-12-01").
		AssertJSONPath("data.administered_dose", "1 ML").
		AssertJSONPath("data.notes", "SIN REACCIONES").
		AssertJSONPath("data.consultation_id", nil).
		AssertJSONPath("data.veterinarian_id", profile.ID.String())

	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"pet_id":            pet.ID,
		"veterinarian_id":   profile.ID,
		"biological_name":   "VACUNA ANTIRRABICA",
		"application_date":  "2026-12-01",
		"next_dose_date":    "2027-12-01",
		"administered_dose": "1 ML",
	})
}

// El tratamiento se puede ligar a una consulta de la misma mascota
func TestPreventiveTreatmentsCanLinkAConsultation(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	consultation := client.Create(factories.Consultation.For("pet", pet).For("veterinarian", profile))

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["consultation_id"] = consultation.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertCreated().
		AssertJSONPath("data.consultation_id", consultation.ID.String())
}

// La consulta de otra mascota responde 422
func TestPreventiveTreatmentsRejectConsultationOfAnotherPet(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	otherPet := client.Create(factories.Pet)
	consultation := client.Create(factories.Consultation.For("pet", otherPet).For("veterinarian", profile))

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["consultation_id"] = consultation.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La consulta no corresponde a la mascota")
}

// La proxima dosis debe ser mayor que la fecha de aplicacion
func TestPreventiveTreatmentsRejectPreviousNextDose(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["next_dose_date"] = "2026-11-01"

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha de la próxima dosis debe ser mayor que la fecha de aplicación")
}

// La proxima dosis no puede ser el mismo dia
func TestPreventiveTreatmentsRejectSameDayNextDose(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["next_dose_date"] = "2026-12-01"

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha de la próxima dosis debe ser mayor que la fecha de aplicación")
}

// Un tipo que no existe responde 422
func TestPreventiveTreatmentsRejectInvalidType(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["type"] = "cirugia"

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El tipo debe ser vacuna, desparasitación u otro")
}

// El nombre del biologico es obligatorio
func TestPreventiveTreatmentsRequireBiologicalName(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	delete(payload, "biological_name")

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo nombre del biológico es obligatorio")
}

// La fecha de aplicacion es obligatoria
func TestPreventiveTreatmentsRequireApplicationDate(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	delete(payload, "application_date")

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo fecha de aplicación es obligatorio")
}

// El propietario no crea tratamientos
func TestOwnersCannotCreatePreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", preventiveTreatmentPayload(pet.ID.String())).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El veterinario no puede registrar con el perfil de otro
func TestVetsCannotRegisterTreatmentsWithOtherProfiles(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["veterinarian_id"] = other.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes registrar tratamientos con tu propio perfil")
}

// El admin puede elegir al veterinario
func TestAdminsCanChooseTheVeterinarian(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["veterinarian_id"] = veterinarian.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertCreated().
		AssertJSONPath("data.veterinarian_id", veterinarian.ID.String())

	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"pet_id":          pet.ID,
		"veterinarian_id": veterinarian.ID,
	})
}

// Si el admin tiene perfil veterinario puede usarlo sin mandar veterinarian_id
func TestAdminsCanUseTheirOwnVetProfileForTreatments(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	token := tokenForUser(t, client, &admin)
	profile := client.Create(factories.Veterinarian.For("user", admin))
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", preventiveTreatmentPayload(pet.ID.String())).
		AssertCreated().
		AssertJSONPath("data.veterinarian_id", profile.ID.String())
}

// Un admin sin perfil veterinario debe mandar veterinarian_id
func TestAdminsWithoutVetProfileNeedAVeterinarianForTreatments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", preventiveTreatmentPayload(pet.ID.String())).
		AssertUnprocessable().
		AssertJSONPath("message", "El veterinario es obligatorio")
}

// Un usuario con rol veterinario pero sin perfil no crea tratamientos
func TestVetsWithoutProfileCannotCreateTreatments(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", preventiveTreatmentPayload(pet.ID.String())).
		AssertForbidden().
		AssertJSONPath("message", "Tu usuario no tiene un perfil de veterinario")
}

// La fecha de aplicacion no puede ser futura
func TestPreventiveTreatmentsRejectFutureApplicationDate(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := preventiveTreatmentPayload(pet.ID.String())
	payload["application_date"] = "2999-01-01"
	payload["next_dose_date"] = "3000-01-01"

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha de aplicación no puede ser futura")
}

// Un UUID de mascota mal formado responde 422 en español
func TestPreventiveTreatmentsRejectInvalidPetID(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)

	client.WithToken(token).
		PostJSON("/api/v1/preventive-treatments", preventiveTreatmentPayload("no-es-uuid")).
		AssertUnprocessable().
		AssertJSONPath("message", "La mascota no es válida")
}

// Sin token no se puede crear
func TestPreventiveTreatmentsStoreRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/preventive-treatments", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
