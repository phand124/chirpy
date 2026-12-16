package auth

import (
	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	// hash the password with argon2id.CreateHash
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {

		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	// use the argon2id.ComparePasswordAndHash
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return match, nil
}
