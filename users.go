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

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}
type TokenBody struct {
	Token string `json:"token"`
}

type userRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (cfg *apiconfig) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := userRequest{}
	w.Header().Set("Content-Type", "application/json")

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "something went wrong (email)")
		//fmt.Println("request decode gone wrong")
		return
	}
	hash, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, "something went wrong with password")
	}
	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hash,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now(),
		ID:             uuid.New()})
	if err != nil {
		respondWithError(w, 500, "something went wrong with creating a user")
		return
	}
	jsonUser := apiToJson(user)
	dat, err := json.Marshal(jsonUser)
	if err != nil {
		respondWithError(w, 500, "someting went wrong")
		return
	}
	w.WriteHeader(200)
	w.Write(dat)
}

func (cfg *apiconfig) handleLogin(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	userRequest := userRequest{}
	w.Header().Set("Content-Type", "application/json")

	err := decoder.Decode(&userRequest)
	if err != nil {
		respondWithError(w, 500, "something went wrong (email)")
		//fmt.Println("request decode gone wrong")
		return
	}
	user, err := cfg.db.GetUserFromEmail(r.Context(), userRequest.Email)
	if err != nil {
		respondWithError(w, 401, "unAuthorized email")
		return
	}
	match, err := auth.CheckPasswordHash(userRequest.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, 401, "unAuthorized")
		return
	}
	if !match {
		respondWithError(w, 401, "unAuthorized")
		return
	}
	token, err := auth.MakeJWT(user.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, 500, "something went wrong token")
	}
	refreshTokenString, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, 500, "wrong not possible")
		return
	}
	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshTokenString,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(time.Hour * 24 * 60).UTC()})
	if err != nil {
		respondWithError(w, 500, "something went wrong")
		return
	}
	jsonUser := apiToJson(user)
	jsonUser.Token = token
	jsonUser.RefreshToken = refreshTokenString
	dat, err := json.Marshal(jsonUser)
	if err != nil {
		respondWithError(w, 500, "someting went wrong")
		return
	}
	w.WriteHeader(200)
	w.Write(dat)
}

func (cfg *apiconfig) handleChangeUserCredentials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "unAuth")
		return
	}
	newCredentials := userRequest{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&newCredentials)
	if err != nil {
		respondWithError(w, 500, "wong")
		return
	}
	if newCredentials.Email == "" || newCredentials.Password == "" {
		respondWithError(w, 500, "missing credentials")
		return
	}
	id, err := auth.ValidateJWT(accessToken, cfg.secret)
	if err != nil {
		respondWithError(w, 401, "unAuth")
		return
	}
	hashedPass, err := auth.HashPassword(newCredentials.Password)
	if err != nil {
		respondWithError(w, 500, "wong hashie")
		return
	}
	user, err := cfg.db.ChangeUserEmailPassword(r.Context(),
		database.ChangeUserEmailPasswordParams{
			Email:          newCredentials.Email,
			HashedPassword: hashedPass,
			UpdatedAt:      time.Now().UTC(),
			ID:             id,
		})
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, 401, "unAuth")
			return
		}
		respondWithError(w, 500, "wong happ dba")
		return
	}
	jsonUser := apiToJson(user)
	jsonUser.Token = accessToken
	dat, err := json.Marshal(jsonUser)
	if err != nil {
		respondWithError(w, 500, "someting went wrong")
		return
	}
	w.WriteHeader(200)
	w.Write(dat)
}

func apiToJson(user database.User) User {
	jsonUser := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed}
	return jsonUser

}

func (cfg *apiconfig) handleRefresh(w http.ResponseWriter, r *http.Request) {
	rt, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "unAuth")
		return
	}
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(),
		database.GetUserFromRefreshTokenParams{Token: rt, ExpiresAt: time.Now().UTC()})
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, 401, "unAuth")
			return
		}
		respondWithError(w, 500, "somethin wrong")
		return
	}
	accessToken, err := auth.MakeJWT(user.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, 401, "forbidden")
		return
	}
	dat, err := json.Marshal(TokenBody{Token: accessToken})
	if err != nil {
		respondWithError(w, 500, "wong")
		return
	}
	w.WriteHeader(200)
	w.Write(dat)
}

func (cfg *apiconfig) handleRevoke(w http.ResponseWriter, r *http.Request) {
	rt, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "unAuth")
		return
	}
	err = cfg.db.RevokeRefreshToken(r.Context(),
		database.RevokeRefreshTokenParams{RevokedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true}, Token: rt})
	if err != nil {
		respondWithError(w, 500, "something wong")
		return
	}
	w.WriteHeader(204)
}
