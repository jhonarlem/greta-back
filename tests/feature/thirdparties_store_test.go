package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func thirdPartyPayload(municipalityID string) map[string]any {
	return map[string]any{
		"is_owner":        true,
		"document_type":   "CC",
		"document_number": "10010",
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
		"document_number": "10010",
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
	payload["document_number"] = "90010"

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
		party.DocumentNumber = "10010"
	})

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = "10010"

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
	payload["document_number"] = "90030"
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
	payload["document_number"] = "90020"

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

// Sin account el tercero se crea sin usuario igual que siempre
func TestThirdPartiesWithoutAccountDoNotCreateUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated().
		AssertJSONPath("data.user_id", nil)

	client.AssertDatabaseCount("users", 1) // solo el admin del token
	client.AssertDatabaseCount("third_parties", 1)
}

// Con account el tercero y el usuario quedan creados y vinculados
// Sin campos en account se aplican los defaults: nombre, correo, documento como contraseña y rol propietario
func TestThirdPartiesWithAccountCreateUserAndParty(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	documentNumber := testDocumentNumber()
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = documentNumber
	payload["email"] = "juan.perez@example.com"
	payload["account"] = map[string]any{}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated().
		AssertJSONPath("data.name", "JUAN PEREZ").
		AssertJSONPathWhere("data.user_id", func(id string) bool { return id != "" })

	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseHas("users", db.Values{
		"email":     "juan.perez@example.com",
		"name":      "JUAN PEREZ",
		"role":      "propietario",
		"is_active": true,
	})

	// El tercero queda vinculado al usuario recien creado
	user, err := model.Query[models.User]().
		WhereEq("email", "juan.perez@example.com").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró el usuario de la cuenta: %v", err)
	}
	party, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", documentNumber).
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró el tercero: %v", err)
	}
	if party.UserID == nil || *party.UserID != user.ID {
		t.Fatalf("el tercero no quedó vinculado al usuario de la cuenta")
	}

	// El login funciona con el documento como contraseña
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "juan.perez@example.com",
		"password": documentNumber,
	}).AssertOK()
}

// Los datos de account tienen prioridad sobre los del tercero
func TestThirdPartiesAccountFieldsOverridePartyData(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	documentNumber := testDocumentNumber()
	password := testPassword()
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = documentNumber
	payload["email"] = "party@example.com"
	payload["account"] = map[string]any{
		"name":                  "cuenta propia",
		"email":                 "cuenta@example.com",
		"password":              password,
		"password_confirmation": password,
		"role":                  "veterinario",
	}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated()

	client.AssertDatabaseHas("users", db.Values{
		"name":  "CUENTA PROPIA",
		"email": "cuenta@example.com",
		"role":  "veterinario",
	})
	client.AssertDatabaseHas("third_parties", db.Values{
		"email": "party@example.com",
	})

	// El login usa la contraseña manual y no el documento
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "cuenta@example.com",
		"password": password,
	}).AssertOK()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "cuenta@example.com",
		"password": documentNumber,
	}).AssertUnauthorized()
}

// Un NIT con DV usa el numero base sin el digito como contraseña
func TestThirdPartiesWithNITDerivePasswordWithoutDV(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	documentNumber := testDocumentNumber()
	payload := thirdPartyPayload(municipality.ID.String())
	payload["is_owner"] = false
	payload["is_supplier"] = true
	payload["document_type"] = "NIT"
	payload["document_number"] = documentNumber
	payload["dv"] = 8
	payload["company"] = "DISTRIBUIDORA SUR SAS"
	payload["email"] = "compras@distribuidorasur.com"
	payload["account"] = map[string]any{"role": "propietario"}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "compras@distribuidorasur.com",
		"password": documentNumber,
	}).AssertOK()
}

// El correo de la cuenta es obligatorio y puede venir del tercero
func TestThirdPartiesWithAccountRequireAnEmail(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	// Sin correo en ningun lado responde 422
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = testDocumentNumber()
	delete(payload, "email")
	payload["account"] = map[string]any{}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La cuenta de acceso necesita un correo: envíalo en account.email o en el correo del tercero").
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"account.email": []any{"La cuenta de acceso necesita un correo: envíalo en account.email o en el correo del tercero"}},
		})

	// Con account.email basta
	withEmail := thirdPartyPayload(municipality.ID.String())
	withEmail["document_number"] = "1020304051"
	delete(withEmail, "email")
	withEmail["account"] = map[string]any{"email": "solo.account@example.com"}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", withEmail).
		AssertCreated()

	client.AssertDatabaseHas("users", db.Values{"email": "solo.account@example.com"})
}

// No se puede enviar user_id junto con account
func TestThirdPartiesRejectUserIDWithAccount(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)
	user := client.Create(factories.User)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["user_id"] = user.ID.String()
	payload["account"] = map[string]any{"role": "propietario"}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "No puedes enviar user_id y account al mismo tiempo").
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"account": []any{"No puedes enviar user_id y account al mismo tiempo"}},
		})
}

// Un documento corto no sirve como contraseña derivada
func TestThirdPartiesRejectShortDocumentAsDerivedPassword(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = "10010"
	payload["account"] = map[string]any{}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El número de documento es demasiado corto para usarlo como contraseña: envía una contraseña manual").
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"account.password": []any{"El número de documento es demasiado corto para usarlo como contraseña: envía una contraseña manual"}},
		})
}

// Si la cuenta falla el rollback deja la base sin usuarios ni terceros
func TestThirdPartiesWithAccountRollbackOnFailure(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	// Correo ya usado por otro usuario
	client.Create(factories.User, func(user *models.User) {
		user.Email = "ocupado@example.com"
	})

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = testDocumentNumber()
	payload["email"] = "ocupado@example.com"
	payload["account"] = map[string]any{}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El correo ya está registrado")

	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseCount("third_parties", 0)
}

// La contraseña manual corta tambien se valida y revierte todo
func TestThirdPartiesWithManualShortPasswordRollback(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	shortPassword := testPassword()[:7]
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = testDocumentNumber()
	payload["email"] = "corta@example.com"
	payload["account"] = map[string]any{
		"password":              shortPassword,
		"password_confirmation": shortPassword,
	}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable()

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("third_parties", 0)
}

// La confirmacion de la contraseña manual debe coincidir
func TestThirdPartiesWithAccountRequireMatchingConfirmation(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	password := testPassword()
	other := testPassword()
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = testDocumentNumber()
	payload["email"] = "distinta@example.com"
	payload["account"] = map[string]any{
		"password":              password,
		"password_confirmation": other,
	}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable()

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("third_parties", 0)
}

// Con documento duplicado tampoco se crea el usuario de la cuenta
func TestThirdPartiesWithAccountRollbackOnDuplicatedDocument(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)
	documentNumber := testDocumentNumber()
	client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.DocumentNumber = documentNumber
	})

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = documentNumber
	payload["email"] = "nuevo@example.com"
	payload["account"] = map[string]any{}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONPath("errors.document_number.0", "El documento ya está registrado")

	client.AssertDatabaseCount("users", 1) // solo el admin del token
	client.AssertDatabaseCount("third_parties", 1)
}

// Con contraseña manual un documento corto es válido
func TestThirdPartiesWithManualPasswordAllowShortDocument(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	password := testPassword()
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = "10010"
	payload["email"] = "clave.manual@example.com"
	payload["account"] = map[string]any{
		"password":              password,
		"password_confirmation": password,
	}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertCreated()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "clave.manual@example.com",
		"password": password,
	}).AssertOK()
}

// El rol de la cuenta solo acepta los roles de usuario del sistema
func TestThirdPartiesWithAccountRejectInvalidRole(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = testDocumentNumber()
	payload["email"] = "rol.invalido@example.com"
	payload["account"] = map[string]any{"role": "empleado"}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"account.role": []any{"El rol debe ser admin, veterinario o propietario"}},
		})

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("third_parties", 0)
}

// Con contraseña manual la confirmacion tambien es obligatoria
func TestThirdPartiesWithAccountRequirePasswordConfirmation(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	password := testPassword()
	payload := thirdPartyPayload(municipality.ID.String())
	payload["document_number"] = testDocumentNumber()
	payload["email"] = "sin.confirmacion@example.com"
	payload["account"] = map[string]any{
		"password": password,
	}

	client.WithToken(token).
		PostJSON("/api/v1/third-parties", payload).
		AssertUnprocessable().
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"account.password": []any{"La confirmación de la contraseña no coincide"}},
		})

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("third_parties", 0)
}

// El documento solo acepta digitos y entre 5 y 15 caracteres
func TestThirdPartiesRejectInvalidDocumentNumber(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	for _, documentNumber := range []string{"ABC12345", "1234", "1234567890123456", "10203 4050"} {
		payload := thirdPartyPayload(municipality.ID.String())
		payload["document_number"] = documentNumber

		client.WithToken(token).
			PostJSON("/api/v1/third-parties", payload).
			AssertUnprocessable().
			AssertJSONPath("errors.document_number.0", "El campo documento debe tener entre 5 y 15 dígitos, solo números")
	}

	client.AssertDatabaseCount("third_parties", 0)

	// Los bordes de 5 y 15 digitos son validos
	short := thirdPartyPayload(municipality.ID.String())
	short["document_number"] = "12345"
	short["email"] = "corto@example.com"
	client.WithToken(token).PostJSON("/api/v1/third-parties", short).AssertCreated()

	long := thirdPartyPayload(municipality.ID.String())
	long["document_number"] = "123456789012345"
	long["email"] = "largo@example.com"
	client.WithToken(token).PostJSON("/api/v1/third-parties", long).AssertCreated()
}

// El celular debe tener exactamente 10 digitos y sin letras
func TestThirdPartiesRejectInvalidCellphone(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	municipality := client.Create(factories.Municipality)

	for _, cellphone := range []string{"30012345ab", "300123456", "30012345678", "300-123-4567"} {
		payload := thirdPartyPayload(municipality.ID.String())
		payload["cellphone"] = cellphone

		client.WithToken(token).
			PostJSON("/api/v1/third-parties", payload).
			AssertUnprocessable().
			AssertJSONPath("errors.cellphone.0", "El campo celular debe tener exactamente 10 dígitos, solo números")
	}

	client.AssertDatabaseCount("third_parties", 0)
}
