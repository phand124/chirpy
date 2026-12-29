package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"net/http"
	"strings"
	"time"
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

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		Issuer:    "chirpy-access",
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return ss, nil

}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, err
	}

	return userID, nil

}

func GetBearerToken(headers http.Header) (string, error) {
	bt := headers.Get("Authorization")
	if bt == "" {
		return "", errors.New("Missing Bearer Token")
	}
	if !strings.HasPrefix(bt, "Bearer") {
		return "", errors.New("Malformed Authorization header")
	}

	token := strings.TrimSpace(strings.TrimPrefix(bt, "Bearer"))
	if token == "" {
		return "", errors.New("No token found after prefix")
	}

	return token, nil

}

func MakeRefreshToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	refreshToken := hex.EncodeToString(bytes)
	return refreshToken

}
