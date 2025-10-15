package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/MarDoA/chirpy/internal/auth"
	"github.com/MarDoA/chirpy/internal/database"
	"github.com/google/uuid"
)

type userUpgradeRequest struct {
	Event string `json:"event"`
	Data  struct {
		UserID uuid.UUID `json:"user_id"`
	} `json:"data"`
}

func (cfg *apiconfig) handleUpgradeUser(w http.ResponseWriter, r *http.Request) {
	key, err := auth.GetAPIKey(r.Header)
	if err != nil || key != cfg.polkaKey {
		respondWithError(w, 401, "no auth")
		return
	}

	upRequest := userUpgradeRequest{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&upRequest)
	if err != nil {
		respondWithError(w, 500, "wong")
		return
	}
	if upRequest.Event != "user.upgrade" {
		w.WriteHeader(204)
		return
	}
	err = cfg.db.UpgradeUserToChirpyRed(r.Context(), database.UpgradeUserToChirpyRedParams{
		ID:        upRequest.Data.UserID,
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, 404, "Not found")
			return
		}
	}
}
