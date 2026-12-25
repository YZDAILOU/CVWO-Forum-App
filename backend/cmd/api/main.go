package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/routes"
)

func main() {
	// Load local configuration. Deployed environments can set variables directly.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Could not read .env")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is missing")
	}

	// Configure a small pool of reusable database connections.
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Fatal("Invalid DATABASE_URL: check the connection URI and password encoding")
	}

	config.MaxConns = 4
	config.ConnConfig.ConnectTimeout = 10 * time.Second

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal("Could not create database connection pool")
	}
	defer db.Close()

	// Pool creation alone does not confirm connectivity; Ping does.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err = db.Ping(ctx)
	cancel()

	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	log.Println("Connected to Supabase PostgreSQL")

	router := http.NewServeMux()
	//using RegisterRoutes to register all routes. (Main route)
	routes.RegisterRoutes(router, db)

	//API to test if the backend is running
	router.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(map[string]string{
			"message": "Go backend is running!",
		}); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	//API to test if the database is connected
	router.HandleFunc("GET /api/health/db", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		var result int
		err := db.QueryRow(ctx, "SELECT 1").Scan(&result)
		if err != nil {
			log.Printf("Database health query failed: %v", err)
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(map[string]any{
			"message": "Supabase database connected!",
			"result":  result,
		}); err != nil {
			log.Printf("Write response: %v", err)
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
