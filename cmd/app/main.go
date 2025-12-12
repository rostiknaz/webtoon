package main

import (
	"log"
	"net/http"
	"os"

	"go-video-player-starter/internal/config"
	"go-video-player-starter/internal/server"
)

func main() {
	cfg := config.LoadFromEnv()

	h := server.New(cfg)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("Starting server on %s (mock=%v)", addr, cfg.UseMock)
	if err := http.ListenAndServe(addr, h); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
