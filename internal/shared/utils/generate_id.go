package utils

import (
	crand "crypto/rand"
	"encoding/hex"
	"fmt"
	mrand "math/rand"
	"time"
)

func GenerateID() string {
	// Genera un ID único basado en el tiempo actual y un número aleatorio
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), mrand.Intn(1000000))
}

// GenerateInvitationID genera un token de invitación criptográficamente seguro
// (32 bytes / 256 bits de entropía en hexadecimal, apto para URLs e impredecible).
// A diferencia de NextRequestID (contador secuencial para trazas), este ID no puede enumerarse.
func GenerateInvitationID() (string, error) {
	var b [32]byte
	if _, err := crand.Read(b[:]); err != nil {
		return "", fmt.Errorf("error generating invitation id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}
