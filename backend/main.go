package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/segmentio/kafka-go"
)

type StatusResponse struct {
	Status string `json:"status"`
}

var writer *kafka.Writer

const MaxMessageSize = 1024 * 1024 // 1MB

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StatusResponse{Status: "Service is up!"})
}

func eventHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	r.Body = http.MaxBytesReader(w, r.Body, MaxMessageSize)

	var msg json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		if err.Error() == "http: request body too large" {
			http.Error(w, "Message too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := writer.WriteMessages(ctx, kafka.Message{
		Value: msg,
		Time:  time.Now(),
	})

	if err != nil {
		log.Printf("Write to kafka failed: %v", err)
		http.Error(w, "Failed to persist event", http.StatusServiceUnavailable)
		return
	}
	log.Printf("Message received:\n %s", string(msg))
	w.WriteHeader(http.StatusOK)
}

func main() {
	writer = &kafka.Writer{
		Addr:     kafka.TCP("localhost:9094"),
		Topic:    "play-events",
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", eventHandler)
	mux.HandleFunc("GET /status", statusHandler)

	port := ":8080"
	log.Printf("Service running on %s", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
