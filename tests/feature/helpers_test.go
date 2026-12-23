package feature_test

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"

	"uuid"
)

// testPassword genera una clave distinta en cada prueba
// Asi no queda una clave fija en el codigo y GitGuardian no la marca como secreto
func testPassword() string {
	return "test-" + uuid.NewV7().String()
}

// testDocumentNumber genera un documento numerico distinto en cada prueba
// Tambien evita dejar numeros fijos que GitGuardian pueda leer como secretos
func testDocumentNumber() string {
	var b [4]byte
	_, _ = rand.Read(b[:])

	return fmt.Sprintf("10%08d", binary.BigEndian.Uint32(b[:])%100000000)
}
