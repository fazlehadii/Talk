package auth

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

func LoadPrivateKeyFromEnv(envVar string) (ed25519.PrivateKey, error) {
	rawKey, err := base64.StdEncoding.DecodeString(os.Getenv(envVar))
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", envVar, err)
	}
	if len(rawKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid %s length: got %d, want %d", envVar, len(rawKey), ed25519.PrivateKeySize)
	}
	return ed25519.PrivateKey(rawKey), nil
}

func GenerateJwtAuthToken(privKey ed25519.PrivateKey, userID, sessionID uuid.UUID) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		ID:        sessionID.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)

	tokenStr, err := token.SignedString(privKey)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return tokenStr, nil
}
