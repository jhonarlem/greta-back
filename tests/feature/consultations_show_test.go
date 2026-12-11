package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin ve cualquier consulta
func TestAdminsCanSeeConsultations(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	consultation := client.Create(factories.Consultation)

	client.WithToken(token).
		GetJSON("/api/v1/consultations/"+consultation.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", consultation.ID.String())
}

// El veterinario ve cualquier consulta
func TestVetsCanSeeConsultations(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	consultation := client.Create(factories.Consultation)

	client.WithToken(token).
		GetJSON("/api/v1/consultations/" + consultation.ID.String()).
		AssertOK()
}

// El propietario ve la consulta de su mascota
func TestOwnersCanSeeTheirPetsConsultations(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)
	consultation := client.Create(factories.Consultation.For("pet", pet).For("veterinarian", veterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/consultations/" + consultation.ID.String()).
		AssertOK()
}

// La consulta de otra mascota responde 404
func TestOwnersCannotSeeOtherPetsConsultations(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	consultation := client.Create(factories.Consultation)

	client.WithToken(token).
		GetJSON("/api/v1/consultations/"+consultation.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Una consulta inexistente responde 404
func TestConsultationsShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/consultations/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver
func TestConsultationsShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	consultation := client.Create(factories.Consultation)

	client.GetJSON("/api/v1/consultations/"+consultation.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
