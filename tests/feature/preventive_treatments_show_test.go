package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin ve cualquier tratamiento
func TestAdminsCanSeePreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	treatment := client.Create(factories.PreventiveTreatment)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/"+treatment.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", treatment.ID.String())
}

// El veterinario ve cualquier tratamiento
func TestVetsCanSeePreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	treatment := client.Create(factories.PreventiveTreatment)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/" + treatment.ID.String()).
		AssertOK()
}

// El propietario ve los tratamientos de su mascota
func TestOwnersCanSeeTheirPetsPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)
	treatment := client.Create(factories.PreventiveTreatment.For("pet", pet).For("veterinarian", veterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/" + treatment.ID.String()).
		AssertOK()
}

// El tratamiento de otra mascota responde 404
func TestOwnersCannotSeeOtherPetsPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	treatment := client.Create(factories.PreventiveTreatment)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/"+treatment.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Un tratamiento inexistente responde 404
func TestPreventiveTreatmentsShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver
func TestPreventiveTreatmentsShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	treatment := client.Create(factories.PreventiveTreatment)

	client.GetJSON("/api/v1/preventive-treatments/"+treatment.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
