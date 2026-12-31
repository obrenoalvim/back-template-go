package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/obrenoalvim/back-template-go/internal/apierror"
)

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return "", apierror.Validation([]string{"password: must have at most 72 bytes"})
	}
	return string(hash), err
}

func VerifyPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
