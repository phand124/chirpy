package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/phand124/chirpy/internal/database"
)

// handler to validate max length of "Chirps" and censor for language
//func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
//	type parameters struct {
//		Body string `json:"body"`
//	}
//
//	decoder := json.NewDecoder(r.Body)
//	params := parameters{}
//	err := decoder.Decode(&params)
//	if err != nil {
//		respondWithError(w, 500, "Error decoding parameters:", err)
//		return
//	}
//
//	type returnVal struct {
//		Body string `json:"cleaned_body"`
//	}
//
//
//}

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
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "Error decoding parameters:", err)
		return
	}

	// Length check
	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", nil)
		return
	}
	cleanedBody := censorPottyMouth(params.Body)

	chirp, err := cfg.db.CreateChirp(ctx, database.CreateChirpParams{Body: cleanedBody, UserID: params.UserID})
	if err != nil {
		respondWithError(w, 500, "Error creating chirp:", err)
		return
	}

	respondWithJSON(w, 201, Chirp(chirp))

}
