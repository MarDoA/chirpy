package main

import "net/http"

func (cfg *apiconfig) handleReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	err := cfg.db.DeleteUSers(r.Context())
	if err != nil {
		respondWithError(w, 500, "something went wrong with reset")
		return
	}
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hits have been reset!"))
}
