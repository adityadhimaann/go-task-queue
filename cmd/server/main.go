package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/aditya/go-task-queue/internal/api"
	"github.com/aditya/go-task-queue/internal/repository"
	"github.com/aditya/go-task-queue/internal/worker"
)

func main() {
	// Initialize Database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "queue.db"
	}
	db, err := repository.NewDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	fmt.Println("Database initialized.")

	// Initialize Worker Pool
	pool := worker.NewPool(3, 100, db)
	
	// Recover pending jobs from the database
	pendingJobs, err := db.GetPendingJobs()
	if err != nil {
		log.Printf("Failed to recover pending jobs: %v", err)
	} else {
		for _, j := range pendingJobs {
			pool.Jobs <- j
		}
		if len(pendingJobs) > 0 {
			fmt.Printf("Recovered %d pending jobs from database.\n", len(pendingJobs))
		}
	}

	// Start the pool
	pool.Start()
	defer pool.Stop()

	// Initialize API Server
	apiServer := api.NewServer(pool, db)

	// Set up routing
	mux := http.NewServeMux()
	mux.HandleFunc("/jobs", apiServer.SubmitJobHandler)
	mux.HandleFunc("/stats", apiServer.StatsHandler)

	port := ":8080"
	fmt.Printf("Server starting on port %s...\n", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
