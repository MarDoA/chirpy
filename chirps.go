package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/MarDoA/chirpy/internal/auth"
	"github.com/MarDoA/chirpy/internal/database"
	"github.com/google/uuid"
)

type chirpRequest struct {
	Body string `json:"body"`
}
type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiconfig) handleCreateChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "unAuthorized")
		return
	}
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, 401, "unAuthorized")
		return
	}

	decoder := json.NewDecoder(r.Body)
	param := chirpRequest{}

	err = decoder.Decode(&param)
	if err != nil {
		respondWithError(w, 500, "something went wrong")
		return
	}
	filtered, valid := validChirp(param.Body)
	if !valid {
		respondWithError(w, 400, filtered)
		return
	}
	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Body:      filtered,
		UserID:    userId,
	})
	if err != nil {
		respondWithError(w, 500, "something went wrong")
		return
	}
	jsonChirp := chirpdbtoAPI(chirp)
	dat, err := json.Marshal(jsonChirp)
	if err != nil {
		respondWithError(w, 500, "something went wrong")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(dat)
}
func chirpdbtoAPI(chirp database.Chirp) Chirp {
	return Chirp{ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID}
}

func (cfg *apiconfig) handleGetChirps(w http.ResponseWriter, r *http.Request) {
	authorID := r.URL.Query().Get("author_id")
	sorting := r.URL.Query().Get("sort")

	var chirps []database.Chirp
	var err error
	if authorID != "" {
		id, err := uuid.Parse(authorID)
		if err != nil {
			respondWithError(w, 500, "parsing error")
			return
		}
		chirps, err = cfg.db.GetAllChirpsByAuthorID(r.Context(), id)
		if err != nil {
			if err == sql.ErrNoRows {
				respondWithError(w, 404, "not found")
				return
			}
			respondWithError(w, 500, "wong")
			return
		}
	} else {
		chirps, err = cfg.db.GetAllChirps(r.Context())
		if err != nil {
			respondWithError(w, 500, "something went wrong")
			return
		}
	}
	if sorting == "desc" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	}
	jsonchirps := []Chirp{}
	for _, c := range chirps {
		jsonchirps = append(jsonchirps, chirpdbtoAPI(c))
	}
	dat, err := json.Marshal(jsonchirps)
	if err != nil {
		respondWithError(w, 500, "something went wrong")
		return
	}
	w.WriteHeader(200)
	w.Write(dat)
}

func (cfg *apiconfig) handleGetChirp(w http.ResponseWriter, r *http.Request) {
	val := r.PathValue("chirpID")
	id, err := uuid.Parse(val)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid id")
		return
	}
	chirp, err := cfg.db.GetChirpByID(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, 404, "not found")
			return
		}
		respondWithError(w, 500, "something went wrong")
		return
	}
	jsonChirp := chirpdbtoAPI(chirp)
	dat, err := json.Marshal(jsonChirp)
	if err != nil {
		respondWithError(w, 500, "soemthing went wrong")
		return
	}
	w.WriteHeader(200)
	w.Write(dat)
}

func (cfg *apiconfig) handleDeleteChirp(w http.ResponseWriter, r *http.Request) {
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "unauth")
		return
	}
	userID, err := auth.ValidateJWT(accessToken, cfg.secret)
	if err != nil {
		respondWithError(w, 401, "unauth")
		return
	}
	val := r.PathValue("chirpID")
	id, err := uuid.Parse(val)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid id")
		return
	}
	chirp, err := cfg.db.GetChirpByID(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, 404, "not found")
			return
		}
		respondWithError(w, 500, "something went wrong")
		return
	}
	if chirp.UserID != userID {
		respondWithError(w, 403, "not authorized")
		return
	}
	err = cfg.db.DeleteChirpByID(r.Context(), chirp.ID)
	if err != nil {
		respondWithError(w, 500, "somefin wo")
		return
	}
	w.WriteHeader(204)

}
