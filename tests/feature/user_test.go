package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Este test nos confirma que el usuario nace con UUID v7 y con el perfil base de propietario
// Si alguien vuelve a cambiar la llave a un entero esto se cae de una
func TestUsersUseUUIDV7AndDefaultRole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if user.ID == uuid.Nil() {
		t.Fatal("el usuario quedo sin id")
	}
	if version := user.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if user.Role != models.RolePropietario {
		t.Fatalf("se esperaba rol propietario y llego %s", user.Role)
	}
	if !user.IsActive {
		t.Fatal("el usuario deberia quedar activo por defecto")
	}
}

// Con estos estados probamos que el rol y el estado activo si se pueden cambiar de forma explicita
func TestUsersAcceptRoleAndActiveStates(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User.State(factories.Admin))
	if admin.Role != models.RoleAdmin {
		t.Fatalf("se esperaba rol admin y llego %s", admin.Role)
	}

	inactive := client.Create(factories.User.State(factories.Inactive))
	if inactive.IsActive {
		t.Fatal("el usuario inactivo quedo activo")
	}
}
