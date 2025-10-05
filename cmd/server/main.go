// cmd/server/main.go
package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/api"
	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/storage"
)

func main() {
	// Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Initialize store
	store := storage.NewStore(logger)

	// Initialize handlers
	messageHandler := api.NewMessageHandler(store, logger)

	// Setup router
	mux := http.NewServeMux()
	mux.HandleFunc("POST /messages", messageHandler.HandleMessages)
	mux.HandleFunc("GET /rockets/{id}", messageHandler.HandleGetRocket)
	mux.HandleFunc("GET /rockets", messageHandler.HandleListRockets)

	addr := ":8088"
	logger.Info("server starting", "addr", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
