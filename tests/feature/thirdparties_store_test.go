package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func thirdPartyPayload(municipalityID string) map[string]any {
	return map[string]any{
		"is_owner":        true,
		"document_type":   "CC",
		"document_number": "1001",
		"name":            "juan perez",
		"email":           "JUAN@GRETA.COM",
		"cellphone":       "3001234567",
		"municipality_id": municipalityID,
		"street":          "calle 1 # 2-3",
	}
}

// El admin crea un tercero y el texto queda normalizado
func TestAdminsCanCreateThirdParties(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated().
		AssertJSONPath("data.name", "JUAN PEREZ").
		AssertJSONPath("data.email", "juan@greta.com").
		AssertJSONPath("data.street", "CALLE 1 # 2-3").
		AssertJSONPath("data.municipality_label", municipality.Name+" - "+municipality.Department).
		AssertJSONPath("data.is_owner", true)

	client.AssertDatabaseHas("third_parties", db.Values{
		"document_number": "1001",
		"name":            "JUAN PEREZ",
		"email":           "juan@greta.com",
		"is_owner":        true,
	})
}

// Un tercero puede nacer con varios roles
func TestThirdPartiesCanBeCreatedWithSeveralRoles(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["is_owner"] = false
	payload["is_supplier"] = true
	payload["is_employee"] = true
	payload["document_number"] = "9001"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated().
		AssertJSONPath("data.is_owner", false).
		AssertJSONPath("data.is_supplier", true).
		AssertJSONPath("data.is_employee", true)
}

// Debe tener al menos un rol
func TestThirdPartiesRequireAtLeastOneRole(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["is_owner"] = false

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El tercero debe tener al menos un rol")
}

// El documento no se puede repetir
func TestThirdPartiesRejectDuplicatedDocuments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)
	client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.DocumentNumber = "1001"
	})

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = "1001"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.document_number.0", "El documento ya está registrado")
}

// El municipio debe existir
func TestThirdPartiesRejectUnknownMunicipalities(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	payload := thirdPartyPayload("00000000-0000-0000-0000-000000000000")

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.municipality_id.0", "El municipio no existe")
}

// Una persona natural no debe llenar empresa
func TestThirdPartiesRejectCompanyForNaturalPerson(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["company"] = "MI EMPRESA"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.company.0", "La empresa solo aplica para NIT")
}

// Una persona natural no debe llenar DV
func TestThirdPartiesRejectDVForNaturalPerson(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["dv"] = 5

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.dv.0", "El dígito de verificación solo aplica para NIT")
}

// Un booleano mal formado tambien debe responder en español
func TestThirdPartiesRejectInvalidBoolean(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["is_owner"] = "si"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.is_owner.0", "El campo propietario debe ser verdadero o falso")
}

// Un UUID mal formado tambien debe responder en español
func TestThirdPartiesRejectInvalidMunicipalityID(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	payload := thirdPartyPayload("no-es-un-uuid")

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.municipality_id.0", "El municipio no es válido")
}

// El DV debe ser un numero entero cuando es NIT
func TestThirdPartiesRejectInvalidDV(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_type"] = "NIT"
	payload["document_number"] = "9003"
	payload["company"] = "MI EMPRESA"
	payload["dv"] = "abc"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.dv.0", "El dígito de verificación debe ser un número entero")
}

// Un NIT sí exige empresa y DV
func TestThirdPartiesRequireCompanyAndDVForNIT(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_type"] = "NIT"
	payload["document_number"] = "9002"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.company.0", "El campo empresa es obligatorio").
		AssertJSONPath("errors.dv.0", "El campo dígito de verificación es obligatorio")

	payload["company"] = "mi empresa"
	payload["dv"] = 5

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated().
		AssertJSONPath("data.company", "MI EMPRESA").
		AssertJSONPath("data.dv", 5)
}

// Solo el admin puede crear terceros
func TestOnlyAdminsCanCreateThirdParties(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", map[string]any{}).
		AssertForbidden()
}

// Un usuario que no existe no se puede enlazar
func TestThirdPartiesRejectUnknownUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["user_id"] = "00000000-0000-0000-0000-000000000000"

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.user_id.0", "El usuario no existe")
}
