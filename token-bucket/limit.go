package main

import (
	"encoding/json"
	"net/http"

	"golang.org/x/time/rate"
)
func rateLimiter(next func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	limiter := rate.NewLimiter(1, 5) // 1 request per second with a burst of 5
	
	return func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			message := Message {
				Status: "Request Failed",
				Body: "The API is at capacity, try again later.",
			}
			
			w.WriteHeader(http.StatusTooManyRequests)
			
			json.NewEncoder(w).Encode(&message)
			return
		} else {
			next(w, r)
		}
	}
}