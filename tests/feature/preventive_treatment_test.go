package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/tests"
)

// Un tratamiento base nace con mascota veterinario y fecha de aplicacion
func TestPreventiveTreatmentFactoryCreatesARecord(t *testing.T) {
	client := tests.New(t)
	treatment := client.Create(factories.PreventiveTreatment)

	if treatment.ID == uuid.Nil() {
		t.Fatal("el tratamiento quedo sin id")
	}
	if version := treatment.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if treatment.PetID == uuid.Nil() || treatment.VeterinarianID == uuid.Nil() {
		t.Fatal("el tratamiento quedo sin mascota o sin veterinario")
	}
	if treatment.BiologicalName == "" || treatment.ApplicationDate.IsZero() {
		t.Fatal("el tratamiento quedo sin biologico o sin fecha de aplicacion")
	}
	if treatment.NextDoseDate != nil && !treatment.NextDoseDate.After(treatment.ApplicationDate) {
		t.Fatal("la proxima dosis quedo antes de la aplicacion")
	}
}
