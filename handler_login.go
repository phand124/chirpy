package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/phand124/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type parameters struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds *int   `json:"expires_in_seconds"`
	}

	type loginResponse struct {
		User
		Token string `json:"token"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "Error decoding parameters:", err)
		return
	}

	user, err := cfg.db.GetUserByEmail(ctx, params.Email)
	if err != nil {
		respondWithError(w, 401, "Incorrect email or password", err)
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil || !match {
		respondWithError(w, 401, "Incorrect email or password", err)
		return
	}

	//Check for token expiry time and set to maximum/default of 1 hour
	secs := 3600
	if params.ExpiresInSeconds != nil {
		secs = *params.ExpiresInSeconds
	}
	if secs <= 0 || secs > 3600 {
		secs = 3600
	}
	d := time.Duration(secs) * time.Second
	token, err := auth.MakeJWT(user.ID, cfg.jwtSecret, d)
	if err != nil {
		respondWithError(w, 500, "Error creating token", err)
	}

	respondWithJSON(w, 200, loginResponse{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
		Token: token,
	})
}
