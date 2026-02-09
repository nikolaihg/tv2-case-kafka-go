package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Message struct {
	Message string `json:"message"`
}

func eventHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	resp := Message{Message: "Hello, world!"}
	json.NewEncoder(w).Encode(resp)
}

func main() {
	port := ":8080"
	http.HandleFunc("/events", eventHandler)
	log.Printf("Service running on %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
