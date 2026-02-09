package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Message struct {
	Message string `json:"message"`
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := Message{Message: "Service is up!"}
	json.NewEncoder(w).Encode(resp)

}

func eventHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var msg Message
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	resp := Message{Message: "Hello, world!"}
	json.NewEncoder(w).Encode(resp)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", eventHandler)
	mux.HandleFunc("GET /status", statusHandler)

	port := ":8080"
	log.Printf("Service running on %s", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
