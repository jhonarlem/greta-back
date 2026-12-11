package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/tests"
)

// Una consulta base nace con mascota veterinario motivo y diagnostico
func TestConsultationFactoryCreatesARecord(t *testing.T) {
	client := tests.New(t)
	consultation := client.Create(factories.Consultation)

	if consultation.ID == uuid.Nil() {
		t.Fatal("la consulta quedo sin id")
	}
	if version := consultation.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if consultation.PetID == uuid.Nil() || consultation.VeterinarianID == uuid.Nil() {
		t.Fatal("la consulta quedo sin mascota o sin veterinario")
	}
	if consultation.Reason == "" || consultation.Diagnosis == "" {
		t.Fatal("la consulta quedo sin motivo o sin diagnostico")
	}
}
