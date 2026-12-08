package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// Un tercero base nace como propietario y con municipio
func TestThirdPartyFactoryCreatesAnOwner(t *testing.T) {
	client := tests.New(t)
	party := client.Create(factories.ThirdParty)

	if party.ID == uuid.Nil() {
		t.Fatal("el tercero quedo sin id")
	}
	if version := party.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if !party.IsOwner {
		t.Fatal("el tercero deberia ser propietario")
	}
	if party.IsSupplier || party.IsEmployee {
		t.Fatal("el tercero no deberia tener otros roles")
	}
	if party.MunicipalityID == uuid.Nil() {
		t.Fatal("el tercero quedo sin municipio")
	}
	if party.DocumentNumber == "" {
		t.Fatal("el tercero quedo sin documento")
	}
}

// Un tercero puede ser propietario proveedor y empleado al mismo tiempo
func TestThirdPartySupportsMultipleRoles(t *testing.T) {
	client := tests.New(t)
	party := client.Create(
		factories.ThirdParty.
			State(factories.Supplier).
			State(factories.Employee),
	)

	if !party.IsOwner || !party.IsSupplier || !party.IsEmployee {
		t.Fatal("el tercero no quedo con los tres roles")
	}
}

// Un tercero se puede enlazar a una cuenta de usuario
func TestThirdPartyCanBeLinkedToAUser(t *testing.T) {
	client := tests.New(t)
	party := client.Create(factories.ThirdParty.For("user", factories.User))

	if party.UserID == nil {
		t.Fatal("el tercero deberia tener usuario")
	}

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":      party.ID,
		"user_id": *party.UserID,
	})
}
