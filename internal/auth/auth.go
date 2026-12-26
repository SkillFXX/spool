// Package auth : mots de passe (bcrypt) et jetons de session.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const MinPassword = 8

func ValidatePassword(p string) error {
	if len([]rune(p)) < MinPassword {
		return errors.New("le mot de passe doit faire au moins 8 caractères")
	}
	if len(p) > 72 { // limite de bcrypt
		return errors.New("le mot de passe est trop long (72 caractères maximum)")
	}
	return nil
}

func HashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

// NewToken renvoie un jeton aléatoire (à mettre dans le cookie) et son empreinte (à stocker en base :
// une fuite de la base ne permet pas de se faire passer pour quelqu'un).
func NewToken() (token, hash string) {
	b := make([]byte, 32)
	rand.Read(b)
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
