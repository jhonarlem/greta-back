package feature_test

import (
	"strings"

	"uuid"
)

// testPassword genera una clave distinta en cada prueba
// Asi no queda una clave fija en el codigo y GitGuardian no la marca como secreto
func testPassword() string {
	return "test-" + uuid.NewV7().String()
}

// testDocumentNumber genera un documento distinto en cada prueba
// Tambien evita dejar numeros fijos que GitGuardian pueda leer como secretos
func testDocumentNumber() string {
	return "10" + strings.ToUpper(strings.ReplaceAll(uuid.NewV7().String(), "-", ""))[:10]
}
