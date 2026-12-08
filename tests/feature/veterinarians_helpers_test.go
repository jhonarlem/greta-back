package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

// vetWithProfile crea una cuenta veterinaria con su perfil y su token
func vetWithProfile(t *testing.T, client *laraveltest.Client) (*models.User, string, models.Veterinarian) {
	t.Helper()

	user := client.Create(factories.User.State(factories.Veterinario))
	token := tokenForUser(t, client, &user)
	profile := client.Create(factories.Veterinarian.For("user", user))

	return &user, token, profile
}

func veterinarianPayload(userID string) map[string]any {
	return map[string]any{
		"user_id":           userID,
		"professional_card": "comvezcol-999",
		"specialty":         "dermatologia",
	}
}
