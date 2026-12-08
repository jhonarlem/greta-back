package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Una mascota base nace activa con dueño y UUID v7
func TestPetFactoryCreatesAnActivePet(t *testing.T) {
	client := tests.New(t)
	pet := client.Create(factories.Pet)

	if pet.ID == uuid.Nil() {
		t.Fatal("la mascota quedo sin id")
	}
	if version := pet.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if pet.OwnerID == uuid.Nil() {
		t.Fatal("la mascota quedo sin propietario")
	}
	if pet.Status != models.PetStatusActiva {
		t.Fatalf("se esperaba estado activa y llego %s", pet.Status)
	}
	if pet.Name == "" || pet.Species == "" || pet.Sex == "" {
		t.Fatal("la mascota quedo sin datos basicos")
	}
}

// La factory permite crear mascotas inactivas y fallecidas
func TestPetFactorySupportsStatuses(t *testing.T) {
	client := tests.New(t)

	inactive := client.Create(factories.Pet.State(factories.InactivePet))
	if inactive.Status != models.PetStatusInactiva {
		t.Fatalf("se esperaba estado inactiva y llego %s", inactive.Status)
	}

	deceased := client.Create(factories.Pet.State(factories.DeceasedPet))
	if deceased.Status != models.PetStatusFallecida {
		t.Fatalf("se esperaba estado fallecida y llego %s", deceased.Status)
	}
}
