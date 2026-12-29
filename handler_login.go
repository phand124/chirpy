package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/phand124/chirpy/internal/auth"
	"github.com/phand124/chirpy/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type loginResponse struct {
		User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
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

	secs := 3600
	d := time.Duration(secs) * time.Second
	token, err := auth.MakeJWT(user.ID, cfg.jwtSecret, d)
	if err != nil {
		respondWithError(w, 500, "Error creating token", err)
	}

	// Make refresh token and store in database
	refreshToken := auth.MakeRefreshToken()
	_, err = cfg.db.CreateRefreshToken(ctx, database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, 500, "Error saving refresh token", err)
		return
	}

	respondWithJSON(w, 200, loginResponse{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
		Token:        token,
		RefreshToken: refreshToken,
	})
}
