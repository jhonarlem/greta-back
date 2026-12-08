package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin lista el catalogo de veterinarios
func TestAdminsCanListVeterinarians(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	first := client.Create(factories.Veterinarian, func(profile *models.Veterinarian) {
		profile.ProfessionalCard = "COMVEZCOL-AAA"
	})
	client.Create(factories.Veterinarian, func(profile *models.Veterinarian) {
		profile.ProfessionalCard = "COMVEZCOL-BBB"
	})

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", first.ID.String())
}

// El veterinario y el propietario tambien pueden ver el catalogo
func TestCatalogIsVisibleToEveryAuthenticatedRole(t *testing.T) {
	client := tests.New(t)
	_, vetToken, _ := vetWithProfile(t, client)
	owner := client.Create(factories.User)
	ownerToken := tokenForUser(t, client, &owner)

	client.WithToken(vetToken).
		GetJSON("/api/v1/veterinarians").
		AssertOK().
		AssertJSONCount("data", 1)

	client.WithToken(ownerToken).
		GetJSON("/api/v1/veterinarians").
		AssertOK().
		AssertJSONCount("data", 1)
}

// El catalogo se puede buscar por nombre correo tarjeta o especialidad
func TestVeterinariansCanBeSearched(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User.State(factories.Veterinario), func(user *models.User) {
		user.Name = "VALENTINA RIOS"
	})
	specialty := "CARDIOLOGIA"
	profile := client.Create(factories.Veterinarian.For("user", user), func(profile *models.Veterinarian) {
		profile.ProfessionalCard = "COMVEZCOL-BUSCAR"
		profile.Specialty = &specialty
	})

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians?search=valentina").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", profile.ID.String())

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians?search=cardiologia").
		AssertOK().
		AssertJSONCount("data", 1)

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians?search=buscar").
		AssertOK().
		AssertJSONCount("data", 1)
}

// El listado se puede filtrar por activo
func TestVeterinariansCanBeFilteredByActive(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	client.Create(factories.Veterinarian)
	client.Create(factories.Veterinarian.State(factories.InactiveVeterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians?active=true").
		AssertOK().
		AssertJSONCount("data", 1)

	client.WithToken(token).
		GetJSON("/api/v1/veterinarians?active=false").
		AssertOK().
		AssertJSONCount("data", 1)
}

// Sin token no se puede ver el catalogo
func TestVeterinariansRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/veterinarians").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
