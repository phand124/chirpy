package main

import (
	"github.com/google/uuid"
	"github.com/phand124/chirpy/internal/auth"
	"net/http"
)

func (cfg *apiConfig) authenticate(r *http.Request) (uuid.UUID, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return uuid.Nil, err
	}
	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		return uuid.Nil, err
	}
	return userID, nil

}
