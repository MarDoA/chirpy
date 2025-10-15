package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	errResp := ErrorResponse{Error: msg}
	json.NewEncoder(w).Encode(errResp)
}

func validChirp(msg string) (string, bool) {
	if len(msg) > 140 {
		//respondWithError(w, 400, "Chirp is too long")
		//fmt.Println("too long a chirp")
		return "chirp too long", false
	}
	return profaneFilter(msg), true
}

func profaneFilter(msg string) string {
	bads := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Split(msg, " ")
	for i, word := range words {
		word = strings.ToLower(word)
		for _, p := range bads {
			if word == p {
				words[i] = "****"
				break
			}
		}
	}
	return strings.Join(words, " ")
}
