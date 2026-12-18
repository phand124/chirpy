package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"errors"
	"github.com/google/uuid"
	"github.com/phand124/chirpy/internal/database"
)

// filter and censor chirps
func censorPottyMouth(body string) string {
	naughtyList := [3]string{"kerfuffle", "sharbert", "fornax"}

	words := strings.Split(body, " ")
	for i, word := range words {
		for _, naughty := range naughtyList {
			if strings.ToLower(word) == naughty {
				words[i] = "****"
			}
		}

	}
	cleanedBody := strings.Join(words, " ")
	return cleanedBody
}

func (cfg *apiConfig) handlerChirpCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type parameters struct {
		Body string `json:"body"`
	}
	authUserID, err := cfg.authenticate(r)
	if err != nil {
		respondWithError(w, 401, "Error unauthorized", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Error decoding parameters:", err)
		return
	}

	// Length check
	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", nil)
		return
	}
	cleanedBody := censorPottyMouth(params.Body)

	chirp, err := cfg.db.CreateChirp(ctx, database.CreateChirpParams{Body: cleanedBody, UserID: authUserID})
	if err != nil {
		respondWithError(w, 500, "Error creating chirp:", err)
		return
	}

	respondWithJSON(w, 201, Chirp(chirp))

}
func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	dbChirps, err := cfg.db.GetChirps(ctx)
	if err != nil {
		respondWithError(w, 500, "Error retrieving chirps:", err)
		return
	}
	chirps := []Chirp{}
	for _, dbChirp := range dbChirps {
		chirps = append(chirps, Chirp(dbChirp))
	}

	respondWithJSON(w, 200, chirps)

}

func (cfg *apiConfig) handlerGetChirpByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idString := r.PathValue("chirpID")

	chirpID, err := uuid.Parse(idString)
	if err != nil {
		respondWithError(w, 400, "Error bad ID format", err)
		return
	}

	chirp, err := cfg.db.GetChirpByID(ctx, chirpID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, 404, "Error no chirp with that ID", err)
			return
		}
		respondWithError(w, 500, "Error retrieving chirp", err)
		return
	}

	respondWithJSON(w, 200, Chirp(chirp))

}
