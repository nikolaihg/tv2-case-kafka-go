package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/segmentio/kafka-go"
)

type Message struct {
	json.RawMessage
}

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

	w.WriteHeader(http.StatusOK)
	log.Printf("Message received:\n %s", string(msg.RawMessage))
}

func main() {
	// to produce messages
	topic := "my-topic"
	partition := 0

	conn, err := kafka.DialLeader(context.Background(), "tcp", "localhost:9094", topic, partition)
	if err != nil {
		log.Fatal("failed to dial leader:", err)
	}

	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err = conn.WriteMessages(
		kafka.Message{Value: []byte("one!")},
		kafka.Message{Value: []byte("two!")},
		kafka.Message{Value: []byte("three!")},
	)
	if err != nil {
		log.Fatal("failed to write messages:", err)
	}

	if err := conn.Close(); err != nil {
		log.Fatal("failed to close writer:", err)
	}

	showAllTopics()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", eventHandler)
	mux.HandleFunc("GET /status", statusHandler)

	port := ":8080"
	log.Printf("Service running on %s", port)
	log.Fatal(http.ListenAndServe(port, mux))
}

func showAllTopics() {
	conn, err := kafka.Dial("tcp", "localhost:9094")
	if err != nil {
		panic(err.Error())
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions()
	if err != nil {
		panic(err.Error())
	}

	m := map[string]struct{}{}

	for _, p := range partitions {
		m[p.Topic] = struct{}{}
	}
	for k := range m {
		fmt.Println(k)
	}
}
