package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// La configuracion de la clinica la puede ver cualquier usuario autenticado
func TestAnyAuthenticatedUserCanReadClinicSettings(t *testing.T) {
	client := tests.New(t)
	client.Seed("settings")
	_, token, _ := ownerUser(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/settings").
		AssertOK().
		AssertJSONPath("data.business_name", "VETERINARIA GRETA").
		AssertJSONPath("data.nit", "900123456").
		AssertJSONPath("data.organization_type", "PERSONA JURIDICA").
		AssertJSONPath("data.is_vat_responsible", true).
		AssertJSONPath("data.fiscal_responsibilities.0", "R-99-PN").
		AssertJSONPath("data.is_electronic_invoicing_enabled", true)
}

// La configuracion exige sesion y el PATCH solo es del admin
func TestClinicSettingsRequireAuthenticationAndAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("settings")

	client.GetJSON("/api/v1/settings").AssertUnauthorized()

	_, vetToken, _ := vetWithProfile(t, client)
	client.WithToken(vetToken).
		PatchJSON("/api/v1/settings", map[string]any{"business_name": "OTRA"}).
		AssertForbidden()

	_, ownerToken, _ := ownerUser(t, client)
	client.WithToken(ownerToken).
		PatchJSON("/api/v1/settings", map[string]any{"business_name": "OTRA"}).
		AssertForbidden()
}

// El admin actualiza la configuracion de la clinica
func TestAdminsCanUpdateClinicSettings(t *testing.T) {
	client := tests.New(t)
	client.Seed("settings")
	token := adminToken(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/settings", map[string]any{
			"trade_name":                      "GRETA SUR",
			"is_electronic_invoicing_enabled": false,
			"organization_type":               "persona natural",
			"is_vat_responsible":              false,
			"registration_code":               "reg-123",
			"fiscal_responsibilities":         []string{"o-13", "o-15"},
		}).
		AssertOK().
		AssertJSONPath("data.trade_name", "GRETA SUR").
		AssertJSONPath("data.is_electronic_invoicing_enabled", false).
		AssertJSONPath("data.organization_type", "PERSONA NATURAL").
		AssertJSONPath("data.is_vat_responsible", false).
		AssertJSONPath("data.registration_code", "REG-123").
		AssertJSONPath("data.fiscal_responsibilities.0", "O-13").
		AssertJSONPath("data.fiscal_responsibilities.1", "O-15").
		AssertJSONPath("data.business_name", "VETERINARIA GRETA")

	client.AssertDatabaseHas("clinic_settings", db.Values{
		"trade_name":                      "GRETA SUR",
		"is_electronic_invoicing_enabled": false,
		"organization_type":               "PERSONA NATURAL",
		"is_vat_responsible":              false,
		"registration_code":               "REG-123",
	})
}

// Las responsabilidades fiscales deben venir de la tabla de Factus
func TestClinicSettingsRejectInvalidFiscalResponsibilities(t *testing.T) {
	client := tests.New(t)
	client.Seed("settings")
	token := adminToken(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/settings", map[string]any{
			"fiscal_responsibilities": []string{"NO-EXISTE"},
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La responsabilidad fiscal no es válida")
}
