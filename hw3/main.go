package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hw3/handler"
	"hw3/repository"
	"hw3/service"
)

func main() {
	// Init
	dataDir := "./data"
	repo, err := repository.NewFileRepository(dataDir)
	if err != nil {
		log.Fatalf("Failed to create repository: %v", err)
	}

	balanceService := service.NewBalanceService(repo)
	httpHandler := handler.NewHTTPHandler(balanceService)

	// set http
	mux := http.NewServeMux()
	mux.HandleFunc("/balance/transfer", httpHandler.TransferHandler)
	mux.HandleFunc("/balance/", func(w http.ResponseWriter, r *http.Request) {
		// Check balance req
		if r.Method == http.MethodPost {
			httpHandler.DepositHandler(w, r)
		} else if r.Method == http.MethodGet {
			httpHandler.GetBalanceHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Create server
	server := &http.Server{
		Addr:    ":8082",
		Handler: mux,
	}

	// Start server
	go func() {
		log.Println("Server starting on port 8082")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server is shutting down...")

	// Shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server exited")
}
