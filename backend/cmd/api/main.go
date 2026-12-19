package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func main() {
	router := http.NewServeMux()

	router.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(map[string]string{
			"message": "Go backend is running!",
		}); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Backend running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
