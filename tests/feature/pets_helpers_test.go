package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func tokenForUser(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()

	token, _, err := actions.IssueToken(client.Context(), user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	return token
}

// ownerUser crea una cuenta de propietario con su tercero ya enlazado
func ownerUser(t *testing.T, client *laraveltest.Client) (*models.User, string, models.ThirdParty) {
	t.Helper()

	user := client.Create(factories.User)
	token := tokenForUser(t, client, &user)
	party := client.Create(factories.ThirdParty, func(party *models.ThirdParty) {
		party.UserID = &user.ID
		party.IsOwner = true
		party.IsSupplier = false
		party.IsEmployee = false
		party.IsActive = true
		party.DocumentType = models.DocumentCC
		party.DV = nil
		party.Company = nil
	})

	return &user, token, party
}

func vetToken(t *testing.T, client *laraveltest.Client) string {
	t.Helper()

	vet := client.Create(factories.User.State(factories.Veterinario))

	return tokenForUser(t, client, &vet)
}

func petPayload(ownerID string) map[string]any {
	return map[string]any{
		"owner_id":          ownerID,
		"name":              "luna",
		"species":           "perro",
		"breed":             "labrador",
		"sex":               "hembra",
		"birth_date_approx": "2021-03-14",
		"color":             "dorado",
		"neutered":          true,
		"microchip_number":  "MCH-001",
		"current_weight_kg": 12.5,
	}
}
