package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El seeder de usuarios debe dejar una cuenta por rol y una cuenta inactiva
// Tambien debe poder correrse dos veces sin duplicar correos
func TestUsersSeederCreatesTheBaseAccounts(t *testing.T) {
	client := tests.New(t)

	client.Seed("users").Seed("users")

	client.AssertDatabaseCount("users", 4)
	client.AssertDatabaseHas("users", db.Values{"email": "admin@greta.com", "name": "ADMINISTRADOR", "role": "admin", "is_active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "veterinario@greta.com", "name": "VETERINARIO", "role": "veterinario", "is_active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "propietario@greta.com", "name": "PROPIETARIO", "role": "propietario", "is_active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "propietario.inactivo@greta.com", "name": "PROPIETARIO INACTIVO", "role": "propietario", "is_active": false})
}

// Si el usuario ya existe con el nombre en minuscula el seeder lo corrige
func TestUsersSeederUppercasesExistingNames(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.User, func(user *models.User) {
		user.Email = "admin@greta.com"
		user.Name = "Administrador"
		user.Role = models.RoleAdmin
		user.IsActive = true
	})

	client.Seed("users")

	client.AssertDatabaseCount("users", 4)
	client.AssertDatabaseHas("users", db.Values{
		"email": "admin@greta.com",
		"name":  "ADMINISTRADOR",
		"role":  "admin",
	})
}
