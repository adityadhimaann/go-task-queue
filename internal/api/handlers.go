package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aditya/go-task-queue/internal/models"
	"github.com/aditya/go-task-queue/internal/repository"
	"github.com/aditya/go-task-queue/internal/worker"
)

type Server struct {
	pool *worker.Pool
	db   *repository.DB
}

func NewServer(pool *worker.Pool, db *repository.DB) *Server {
	return &Server{pool: pool, db: db}
}

// SubmitJobRequest is the payload for creating a new job
type SubmitJobRequest struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

// SubmitJobHandler handles POST /jobs
func (s *Server) SubmitJobHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SubmitJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	job := &models.Job{
		ID:        generateID(),
		Type:      req.Type,
		Payload:   req.Payload,
		Status:    models.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save to database first
	if s.db != nil {
		if err := s.db.InsertJob(job); err != nil {
			http.Error(w, "Failed to persist job", http.StatusInternalServerError)
			return
		}
	}

	// Enqueue the job
	select {
	case s.pool.Jobs <- job:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(job)
	default:
		// Queue is full (in a real app, you might leave it in the DB to be picked up later)
		http.Error(w, "Service unavailable (Queue is full)", http.StatusServiceUnavailable)
	}
}

// StatsHandler handles GET /stats
func (s *Server) StatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := map[string]interface{}{
		"queue_length": len(s.pool.Jobs),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func generateID() string {
	return fmt.Sprintf("job_%d", time.Now().UnixNano())
}
