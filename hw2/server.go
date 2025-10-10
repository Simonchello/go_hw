package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type DecodeRequest struct {
	InputString string `json:"inputString"`
}

type DecodeResponse struct {
	JsonString string `json:"jsonString"`
}

type VersionResponse struct {
	Version string `json:"version"`
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := VersionResponse{Version: "v1.0.0"}
	json.NewEncoder(w).Encode(response)
}

func decodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req DecodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Incorrect JSON", http.StatusBadRequest)
		return
	}

	decoded, err := base64.StdEncoding.DecodeString(req.InputString)
	if err != nil {
		http.Error(w, "Incorrect base64 string", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := DecodeResponse{JsonString: string(decoded)}
	json.NewEncoder(w).Encode(response)
}

func hardOpHandler(w http.ResponseWriter, r *http.Request) {
	sleepDuration := time.Duration(10+rand.Intn(11)) * time.Second
	time.Sleep(sleepDuration)

	if rand.Intn(2) == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	} else {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success"))
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	mux := http.NewServeMux()
	mux.HandleFunc("/version", versionHandler)
	mux.HandleFunc("/decode", decodeHandler)
	mux.HandleFunc("/hard-op", hardOpHandler)

	server := &http.Server{
		Addr:    ":8081",
		Handler: mux,
	}

	go func() {
		log.Println("Server starting on port: 8081")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server is shutting down.................")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown: %v", err)
	}

	log.Println("Server exited :)")
}