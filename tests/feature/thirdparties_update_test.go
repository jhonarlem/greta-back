package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func thirdPartyForUpdate(t *testing.T, client *laraveltest.Client) models.ThirdParty {
	t.Helper()

	municipality := client.Create(factories.Municipality, func(municipality *models.Municipality) {
		municipality.APIID = 41001
		municipality.Code = "41001"
		municipality.Name = "Neiva"
		municipality.Department = "Huila"
	})

	return client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.Name = "JUAN PEREZ"
		party.Email = new("juan@greta.com")
		party.Street = "CALLE 1"
		party.DocumentType = models.DocumentCC
		party.DocumentNumber = "10010"
		party.Company = nil
		party.DV = nil
	})
}

// Un PATCH parcial conserva los campos que no llegan
func TestAdminsCanUpdateThirdParties(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name":  "juan actualizado",
			"email": "NUEVO@GRETA.COM",
		}).
		AssertOK().
		AssertJSONPath("data.name", "JUAN ACTUALIZADO").
		AssertJSONPath("data.email", "nuevo@greta.com").
		AssertJSONPath("data.document_number", party.DocumentNumber).
		AssertJSONPath("data.municipality_label", "Neiva - Huila")

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":              party.ID,
		"name":            "JUAN ACTUALIZADO",
		"email":           "nuevo@greta.com",
		"document_number": party.DocumentNumber,
	})
}

// Se pueden agregar roles a un tercero existente
func TestThirdPartiesCanAddRoles(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"is_owner":    false,
			"is_supplier": true,
		}).
		AssertOK().
		AssertJSONPath("data.is_owner", false).
		AssertJSONPath("data.is_supplier", true)
}

// No se puede dejar un tercero sin roles
func TestThirdPartiesUpdateRequiresAtLeastOneRole(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"is_owner": false,
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El tercero debe tener al menos un rol")
}

// Cambiar a NIT exige empresa y DV
func TestThirdPartiesUpdateRequiresCompanyAndDVForNIT(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_type": "NIT",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La empresa es obligatoria para NIT")

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_type": "NIT",
			"company":       "mi empresa",
			"dv":            5,
		}).
		AssertOK().
		AssertJSONPath("data.document_type", "NIT").
		AssertJSONPath("data.company", "MI EMPRESA").
		AssertJSONPath("data.dv", 5)
}

// Una persona natural no puede tener empresa en el update
func TestThirdPartiesUpdateRejectsCompanyForNaturalPerson(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"company": "MI EMPRESA",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La empresa solo aplica para NIT")
}

// El documento sigue siendo unico al actualizar
func TestThirdPartiesUpdateRejectsDuplicatedDocuments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	other := client.Create(factories.ThirdParty, func(other *models.ThirdParty) {
		other.DocumentNumber = "20020"
	})

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_number": other.DocumentNumber,
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.document_number.0", "El documento ya está registrado")
}

// Un rol distinto no puede actualizar terceros
func TestOnlyAdminsCanUpdateThirdParties(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	party := thirdPartyForUpdate(t, client)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name": "no deberia",
		}).
		AssertForbidden()
}

// thirdPartyWithLinkedUserForUpdate deja un tercero con una cuenta de acceso vinculada
func thirdPartyWithLinkedUserForUpdate(t *testing.T, client *laraveltest.Client) (models.ThirdParty, models.User) {
	t.Helper()

	party := thirdPartyForUpdate(t, client)
	user := client.Create(factories.User, func(user *models.User) {
		user.Name = party.Name
		user.Email = *party.Email
		user.Role = models.RolePropietario
		user.IsActive = true
	})

	if err := model.Update(client.Context(), &party, db.Values{"user_id": user.ID}); err != nil {
		t.Fatalf("no se pudo vincular el usuario al tercero: %v", err)
	}
	party.UserID = &user.ID

	return party, user
}

// Cambiar nombre y correo del tercero sincroniza la cuenta vinculada
func TestThirdPartyUpdateSyncsLinkedUser(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party, user := thirdPartyWithLinkedUserForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name":  "juan actualizado",
			"email": "NUEVO@GRETA.COM",
		}).
		AssertOK().
		AssertJSONPath("data.name", "JUAN ACTUALIZADO").
		AssertJSONPath("data.email", "nuevo@greta.com").
		AssertJSONPath("data.user_id", user.ID.String())

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":    party.ID,
		"name":  "JUAN ACTUALIZADO",
		"email": "nuevo@greta.com",
	})
	client.AssertDatabaseHas("users", db.Values{
		"id":    user.ID,
		"name":  "JUAN ACTUALIZADO",
		"email": "nuevo@greta.com",
	})

	// El login queda con el correo nuevo y la misma contraseña
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "nuevo@greta.com",
		"password": "password",
	}).AssertOK()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "juan@greta.com",
		"password": "password",
	}).AssertUnauthorized()
}

// Un correo que ya usa otro usuario responde 422 y el tercero no cambia
func TestThirdPartyUpdateRejectsEmailUsedByAnotherUser(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party, user := thirdPartyWithLinkedUserForUpdate(t, client)
	client.Create(factories.User, func(other *models.User) {
		other.Email = "ocupado@example.com"
	})

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name":  "no debería quedar",
			"email": "ocupado@example.com",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El correo ya está registrado").
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"email": []any{"El correo ya está registrado"}},
		})

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":    party.ID,
		"name":  "JUAN PEREZ",
		"email": "juan@greta.com",
	})
	client.AssertDatabaseHas("users", db.Values{
		"id":    user.ID,
		"name":  "JUAN PEREZ",
		"email": "juan@greta.com",
	})
}

// Un correo null o vacío no borra el correo de acceso del usuario
func TestThirdPartyUpdateWithNullEmailKeepsUserEmail(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party, user := thirdPartyWithLinkedUserForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"email": nil,
		}).
		AssertOK()

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":    party.ID,
		"email": nil,
	})
	client.AssertDatabaseHas("users", db.Values{
		"id":    user.ID,
		"email": "juan@greta.com",
	})

	// El correo vacío tampoco sobrescribe el del usuario
	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"email": "",
		}).
		AssertOK()

	client.AssertDatabaseHas("users", db.Values{
		"id":    user.ID,
		"email": "juan@greta.com",
	})
}

// Un tercero sin cuenta no crea ni modifica usuarios
func TestThirdPartyUpdateWithoutUserDoesNotTouchUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name":  "sin cuenta",
			"email": "sincuenta@greta.com",
		}).
		AssertOK().
		AssertJSONPath("data.user_id", nil).
		AssertJSONPath("data.name", "SIN CUENTA").
		AssertJSONPath("data.email", "sincuenta@greta.com")

	client.AssertDatabaseCount("users", 1) // solo el admin del token
	client.AssertDatabaseHas("third_parties", db.Values{
		"id":    party.ID,
		"name":  "SIN CUENTA",
		"email": "sincuenta@greta.com",
	})
}

// El PATCH no toca contraseña, rol ni is_active del usuario vinculado
func TestThirdPartyUpdateKeepsUserPasswordRoleAndActive(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)
	user := client.Create(factories.User, func(user *models.User) {
		user.Name = "JUAN PEREZ"
		user.Email = "juan@greta.com"
		user.Role = models.RoleVeterinario
		user.IsActive = false
	})

	if err := model.Update(client.Context(), &party, db.Values{"user_id": user.ID}); err != nil {
		t.Fatalf("no se pudo vincular el usuario al tercero: %v", err)
	}
	party.UserID = &user.ID

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name":  "juan actualizado",
			"email": "nuevo@greta.com",
		}).
		AssertOK()

	updated, err := model.Query[models.User]().WhereEq("id", user.ID).First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró el usuario vinculado: %v", err)
	}
	if updated.Name != "JUAN ACTUALIZADO" || updated.Email != "nuevo@greta.com" {
		t.Fatalf("no se sincronizaron nombre y correo: %s %s", updated.Name, updated.Email)
	}
	if updated.Role != models.RoleVeterinario {
		t.Fatalf("el PATCH cambió el rol del usuario: %s", updated.Role)
	}
	if updated.IsActive {
		t.Fatal("el PATCH reactivó el usuario vinculado")
	}
	if updated.Password != user.Password {
		t.Fatal("el PATCH cambió la contraseña del usuario vinculado")
	}
}

// No se puede cambiar el usuario vinculado de un tercero con cuenta
func TestThirdPartyUpdateBlocksLinkedUserChange(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party, user := thirdPartyWithLinkedUserForUpdate(t, client)
	other := client.Create(factories.User)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"user_id": other.ID.String(),
		}).
		AssertUnprocessable().
		AssertJSONFragment(map[string]any{
			"errors": map[string]any{"user_id": []any{"No puedes cambiar el usuario vinculado de un tercero que ya tiene cuenta de acceso"}},
		})

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"user_id": nil,
		}).
		AssertUnprocessable()

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":      party.ID,
		"user_id": user.ID,
	})
}

// El PATCH tambien valida que el documento sea numerico y el celular de 10 digitos
func TestThirdPartyUpdateRejectsInvalidDocumentAndPhone(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_number": "CC-123",
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.document_number.0", "El campo documento debe tener entre 5 y 15 dígitos, solo números")

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"cellphone": "30012345ab",
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.cellphone.0", "El campo celular debe tener exactamente 10 dígitos, solo números")

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":              party.ID,
		"document_number": party.DocumentNumber,
		"cellphone":       party.Cellphone,
	})

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_number": "10020",
			"cellphone":       "3011112222",
		}).
		AssertOK().
		AssertJSONPath("data.document_number", "10020").
		AssertJSONPath("data.cellphone", "3011112222")
}
