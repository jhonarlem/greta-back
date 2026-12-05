package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder de usuarios debe dejar una cuenta por rol y una cuenta inactiva
// Tambien debe poder correrse dos veces sin duplicar correos
func TestUsersSeederCreatesTheBaseAccounts(t *testing.T) {
	client := tests.New(t)

	client.Seed("users").Seed("users")

	client.AssertDatabaseCount("users", 4)
	client.AssertDatabaseHas("users", db.Values{"email": "admin@greta.com", "role": "admin", "active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "veterinario@greta.com", "role": "veterinario", "active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "propietario@greta.com", "role": "propietario", "active": true})
	client.AssertDatabaseHas("users", db.Values{"email": "propietario.inactivo@greta.com", "role": "propietario", "active": false})
}
