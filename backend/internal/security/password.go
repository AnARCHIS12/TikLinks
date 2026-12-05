// Package security regroupe les primitives d'authentification et de validation.
package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// MaxPassword est la limite de bcrypt, en octets.
const MaxPassword = 72

// HashPassword produit un hachage bcrypt lisible par password_verify de PHP.
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hachage du mot de passe : %w", err)
	}
	return string(hashed), nil
}

// VerifyPassword vérifie les hachages créés ici et ceux créés par PHP.
func VerifyPassword(password, hashed string) bool {
	input := []byte(password)
	if len(input) > MaxPassword {
		input = input[:MaxPassword] // PHP tronque silencieusement.
	}
	return bcrypt.CompareHashAndPassword([]byte(hashed), input) == nil
}

// NewToken retourne un jeton aléatoire de 256 bits.
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("génération d'un jeton : %w", err)
	}
	return hex.EncodeToString(b), nil
}

// TokenDigest condense un jeton avant stockage.
func TokenDigest(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
