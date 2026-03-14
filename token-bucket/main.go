package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Message struct {
	Status string `json:"status"`
	Body string `json:"body"`
}

func endpointHandler(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	
	message := Message{
		Status: "success",
		Body: "Hi! You've reached the API, How may I help you?",
	}
	
	err := json.NewEncoder(writer).Encode(&message)
	
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
}

func main() {
	http.HandleFunc("/ping", rateLimiter(endpointHandler))
	
	port := ":8080"
	log.Printf("Server starting on %s\n", port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("ListenAndServe error: %v", err)
	}
}