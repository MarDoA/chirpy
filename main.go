package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/MarDoA/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiconfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	secret         string
	polkaKey       string
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
		return
	}
	dbQueries := database.New(db)

	apicfg := apiconfig{db: dbQueries,
		platform: os.Getenv("PLATFORM"),
		secret:   os.Getenv("SECRET"),
		polkaKey: os.Getenv("POLKA_KEY")}
	sMux := http.NewServeMux()
	sMux.HandleFunc("POST /api/users", apicfg.handleCreateUser)
	sMux.HandleFunc("POST /api/login", apicfg.handleLogin)
	sMux.HandleFunc("POST /api/refresh", apicfg.handleRefresh)
	sMux.HandleFunc("POST /api/chirps", apicfg.handleCreateChirp)
	sMux.HandleFunc("POST /api/revoke", apicfg.handleRevoke)
	sMux.HandleFunc("GET /api/chirps", apicfg.handleGetChirps)
	sMux.HandleFunc("GET /api/chirps/{chirpID}", apicfg.handleGetChirp)
	sMux.HandleFunc("DELETE /api/chirps/{chirpID}", apicfg.handleDeleteChirp)
	sMux.HandleFunc("PUT /api/users", apicfg.handleChangeUserCredentials)

	sMux.HandleFunc("POST /api/polka/webhooks", apicfg.handleUpgradeUser)

	sMux.HandleFunc("GET /api/healthz", handleReady)
	sMux.HandleFunc("GET /admin/metrics", apicfg.handleMetrics)
	sMux.HandleFunc("POST /admin/reset", apicfg.handleReset)

	sMux.Handle("/app/", http.StripPrefix("/app", apicfg.middlewareMetricsInc(http.FileServer(http.Dir(".")))))
	server := &http.Server{Handler: sMux, Addr: ":8080"}
	log.Fatal(server.ListenAndServe())
}
