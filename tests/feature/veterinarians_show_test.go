package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// Cualquier rol autenticado puede ver un veterinario del catalogo
func TestAnyAuthenticatedUserCanSeeAVeterinarian(t *testing.T) {
	client := tests.New(t)
	adminTok := adminToken(t, client)
	_, vetTok, profile := vetWithProfile(t, client)
	owner := client.Create(factories.User)
	ownerTok := tokenForUser(t, client, &owner)
	path := "/api/v1/veterinarians/" + profile.ID.String()

	client.WithToken(adminTok).
		GetJSON(path).
		AssertOK().
		AssertJSONPath("data.professional_card", profile.ProfessionalCard)

	client.WithToken(vetTok).
		GetJSON(path).
		AssertOK()

	client.WithToken(ownerTok).
		GetJSON(path).
		AssertOK()
}

// Un id inexistente responde 404
func TestVeterinariansShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver un veterinario
func TestVeterinariansShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	profile := client.Create(factories.Veterinarian)

	client.GetJSON("/api/v1/veterinarians/"+profile.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
