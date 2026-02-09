package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Message struct {
	Message json.RawMessage `json:"message"`
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := Message{Message: json.RawMessage(`"Service is up!"`)}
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
	if len(msg.Message) == 0 || string(msg.Message) == "null" {
		http.Error(w, "Message cannot be empty", http.StatusBadRequest)
	}

	w.WriteHeader(http.StatusOK)
	log.Printf("Message received: %s", string(msg.Message))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", eventHandler)
	mux.HandleFunc("GET /status", statusHandler)

	port := ":8080"
	log.Printf("Service running on %s", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
