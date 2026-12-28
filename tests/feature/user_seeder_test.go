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

	client.AssertDatabaseCount("users", 40)
	client.AssertDatabaseHas("users", db.Values{"email": "admin@greta.com", "name": "ADMINISTRADOR", "role": "admin", "is_active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "laura.martinez@gmail.com", "name": "LAURA MARTINEZ", "role": "propietario", "is_active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "camila.rojas@greta.com", "name": "DRA. CAMILA ROJAS", "role": "veterinario", "is_active": true})
	client.PostJSON("/api/v1/auth/login", map[string]any{"email": "laura.martinez@gmail.com", "password": "password"}).AssertOK()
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

	client.AssertDatabaseCount("users", 40)
	client.AssertDatabaseHas("users", db.Values{
		"email": "admin@greta.com",
		"name":  "ADMINISTRADOR",
		"role":  "admin",
	})
}
