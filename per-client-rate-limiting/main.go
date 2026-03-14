package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Message struct {
	Status string `json:"status"`
	Body string `json:"body"`
}

type Client struct {
	limiter *rate.Limiter
	lastSeen time.Time
}

func perClientRateLimiter(next http.HandlerFunc) http.HandlerFunc {
	
	var (
		mu sync.Mutex
		clients = make(map[string]*Client)
	)
	
	go func() {
		for {
			time.Sleep(time.Second)
			mu.Lock()
			for ip, client := range clients {
				if time.Since(client.lastSeen) > time.Second * 10 {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()
	
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		
		mu.Lock()
		_, exists := clients[ip]
		if !exists {
			clients[ip] = &Client{
				limiter: rate.NewLimiter(1, 5), // 1 request per second with a burst of 5
				lastSeen: time.Now(),
			}
		}
		
		if !clients[ip].limiter.Allow() {
			mu.Unlock()
			message := Message {
				Status: "Request Failed",
				Body: "The API is at capacity, try again later.",
			}
			
			w.WriteHeader(http.StatusTooManyRequests)
			
			json.NewEncoder(w).Encode(&message)
			return
		}
		mu.Unlock()
		
		next(w, r)
	}
}

func endpointHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	message := Message{
		Status: "success",
		Body: "Hi! You've reached the API, How may I help you?",
	}
	
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(&message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func main() {
	http.HandleFunc("/ping", perClientRateLimiter(endpointHandler))
	
	port := ":8080"
	
	log.Println("Started Server on port 8080")
	
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}