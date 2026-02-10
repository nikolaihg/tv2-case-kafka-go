package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/segmentio/kafka-go"
)

type Message struct {
	json.RawMessage
}

var writer *kafka.Writer

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := Message{json.RawMessage(`"Service is up!"`)}
	json.NewEncoder(w).Encode(resp)

}

func eventHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var msg Message
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// check if message field is empty
	if len(msg.RawMessage) == 0 || string(msg.RawMessage) == "null" {
		http.Error(w, "Message cannot be empty", http.StatusBadRequest)
		return
	}

	ctx, deadline := context.WithTimeout(context.Background(), 5*time.Second)
	defer deadline()

	err := writer.WriteMessages(ctx, kafka.Message{
		Value: msg.RawMessage,
		Time:  time.Now(),
	})

	if err != nil {
		log.Printf("Write to kafka failed: %v", err)
		http.Error(w, "Failed to persist event", http.StatusInternalServerError)
		return
	}
	log.Printf("Message received:\n %s", string(msg.RawMessage))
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
