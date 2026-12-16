package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"wallet-api/internal/config"
	"wallet-api/internal/db"
	"wallet-api/internal/handlers"
)

func main() {
	configPath := os.Getenv("CONFIG_FILE")
	if configPath == "" {
		configPath = "config.env"
	}
	if err := config.LoadEnvFile(configPath); err != nil {
		if !os.IsNotExist(err) {
			log.Fatalf("failed to load config file %s: %v", configPath, err)
		}
	}

	if err := db.InitDB(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.CloseDB()

	h := handlers.New(db.NewStore())

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/wallet", h.WalletOperation)
	mux.HandleFunc("GET /api/v1/wallets/{uuid}", h.WalletItem)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("server listening on http://localhost:%s/api/v1/", port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(fmt.Errorf("http server error: %w", err))
	}
}
