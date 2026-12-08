package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin crea el perfil de un usuario con rol veterinario
func TestAdminsCanCreateVeterinarians(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User.State(factories.Veterinario))

	client.WithToken(token).
		PostJSON("/api/v1/veterinarians", veterinarianPayload(user.ID.String())).
		AssertCreated().
		AssertJSONPath("data.user_id", user.ID.String()).
		AssertJSONPath("data.user_name", user.Name).
		AssertJSONPath("data.user_email", user.Email).
		AssertJSONPath("data.professional_card", "COMVEZCOL-999").
		AssertJSONPath("data.specialty", "DERMATOLOGIA").
		AssertJSONPath("data.is_active", true)
}

// El usuario debe tener rol veterinario
func TestVeterinariansRequireAVetUser(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)

	client.WithToken(token).
		PostJSON("/api/v1/veterinarians", veterinarianPayload(user.ID.String())).
		AssertUnprocessable().
		AssertJSONPath("message", "El usuario no existe o no tiene rol de veterinario")
}

// Un usuario no puede tener dos perfiles
func TestVeterinariansRejectDuplicateUser(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	profile := client.Create(factories.Veterinarian)

	payload := veterinarianPayload(profile.UserID.String())
	payload["professional_card"] = "COMVEZCOL-OTRA"

	client.WithToken(token).
		PostJSON("/api/v1/veterinarians", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El usuario ya tiene un perfil de veterinario")
}

// La tarjeta profesional no se puede repetir
func TestVeterinariansRejectDuplicateProfessionalCard(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	profile := client.Create(factories.Veterinarian)
	user := client.Create(factories.User.State(factories.Veterinario))

	payload := veterinarianPayload(user.ID.String())
	payload["professional_card"] = profile.ProfessionalCard

	client.WithToken(token).
		PostJSON("/api/v1/veterinarians", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La tarjeta profesional ya está registrada")
}

// Solo el admin crea perfiles
func TestOnlyAdminsCanCreateVeterinarians(t *testing.T) {
	client := tests.New(t)
	_, vetToken, _ := vetWithProfile(t, client)
	target := client.Create(factories.User.State(factories.Veterinario))
	owner := client.Create(factories.User)
	ownerToken := tokenForUser(t, client, &owner)

	payload := veterinarianPayload(target.ID.String())

	client.WithToken(vetToken).
		PostJSON("/api/v1/veterinarians", payload).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")

	client.WithToken(ownerToken).
		PostJSON("/api/v1/veterinarians", payload).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token no se puede crear
func TestVeterinariansStoreRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/veterinarians", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
