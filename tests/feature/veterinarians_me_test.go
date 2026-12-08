package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El veterinario ve su propio perfil en /me
func TestVetsCanSeeTheirOwnProfile(t *testing.T) {
	client := tests.New(t)
	user, token, profile := vetWithProfile(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians/me").
		AssertOK().
		AssertJSONPath("data.id", profile.ID.String()).
		AssertJSONPath("data.user_id", user.ID.String()).
		AssertJSONPath("data.user_email", user.Email)
}

// Una cuenta sin perfil veterinario recibe 403
func TestUsersWithoutVetProfileCannotUseMe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tokenForUser(t, client, &user)

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians/me").
		AssertForbidden().
		AssertJSONPath("message", "Tu usuario no tiene un perfil de veterinario")
}

// Sin token no se puede entrar a /me
func TestVeterinariansMeRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/veterinarians/me").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
