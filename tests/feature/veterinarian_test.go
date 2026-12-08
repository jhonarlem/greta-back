package feature_test

import (
	"strings"
	"testing"
	"uuid"

	"app/database/factories"
	"app/tests"
)

// Un perfil veterinario nace activo con usuario y UUID v7
func TestVeterinarianFactoryCreatesAnActiveProfile(t *testing.T) {
	client := tests.New(t)
	profile := client.Create(factories.Veterinarian)

	if profile.ID == uuid.Nil() {
		t.Fatal("el veterinario quedo sin id")
	}
	if version := profile.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if profile.UserID == uuid.Nil() {
		t.Fatal("el veterinario quedo sin usuario")
	}
	if !profile.IsActive {
		t.Fatal("el veterinario deberia estar activo")
	}
	if !strings.HasPrefix(profile.ProfessionalCard, "COMVEZCOL-") {
		t.Fatalf("la tarjeta no tiene el prefijo esperado: %s", profile.ProfessionalCard)
	}
}

// La factory permite crear perfiles inactivos
func TestVeterinarianFactorySupportsInactiveProfiles(t *testing.T) {
	client := tests.New(t)
	profile := client.Create(factories.Veterinarian.State(factories.InactiveVeterinarian))

	if profile.IsActive {
		t.Fatal("el veterinario no deberia estar activo")
	}
}
