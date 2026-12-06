package feature_test

import (
	"uuid"
)

// testPassword genera una clave distinta en cada prueba
// Asi no queda una clave fija en el codigo y GitGuardian no la marca como secreto
func testPassword() string {
	return "test-" + uuid.NewV7().String()
}
