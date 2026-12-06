package tokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// Generate crea un token aleatorio de 32 bytes y lo devuelve en base64 url safe
// 32 bytes son suficientes para que no se pueda adivinar
func Generate() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// Hash guarda el token en la base como sha256 en hexadecimal
// Es suficiente porque el token es largo y aleatorio y no necesitamos bcrypt para esto
func Hash(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
