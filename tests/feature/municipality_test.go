package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/tests"
)

// La factory de municipios crea un registro valido
func TestMunicipalitiesFactoryCreatesAValidRecord(t *testing.T) {
	client := tests.New(t)
	municipality := client.Create(factories.Municipality)

	if municipality.ID == uuid.Nil() {
		t.Fatal("el municipio quedo sin id")
	}
	if version := municipality.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if municipality.APIID == 0 {
		t.Fatal("el municipio quedo sin api_id")
	}
	if municipality.Code == "" {
		t.Fatal("el municipio quedo sin codigo")
	}
}

// El seeder carga los 1122 municipios y se puede correr dos veces
func TestMunicipalitiesSeederLoadsTheCatalog(t *testing.T) {
	client := tests.New(t)

	client.Seed("municipalities").Seed("municipalities")

	client.AssertDatabaseCount("municipalities", 1122)
}
