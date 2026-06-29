package worker

import (
	"fmt"
	"sync"
	"time"

	"github.com/aditya/go-task-queue/internal/models"
	"github.com/aditya/go-task-queue/internal/repository"
)

// Pool manages a pool of worker goroutines
type Pool struct {
	Jobs    chan *models.Job
	workers int
	wg      sync.WaitGroup
	quit    chan struct{}
	db      *repository.DB
	
	mu            sync.Mutex
	JobsProcessed int
}

// NewPool creates a new worker pool
func NewPool(workers int, queueSize int, db *repository.DB) *Pool {
	return &Pool{
		Jobs:    make(chan *models.Job, queueSize),
		workers: workers,
		quit:    make(chan struct{}),
		db:      db,
	}
}

// Start spins up the worker goroutines
func (p *Pool) Start() {
	for i := 1; i <= p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// Stop gracefully shuts down the pool
func (p *Pool) Stop() {
	close(p.quit)
	p.wg.Wait()
}

// worker is a goroutine that processes jobs from the channel
func (p *Pool) worker(id int) {
	defer p.wg.Done()
	for {
		select {
		case job := <-p.Jobs:
			if job == nil {
				continue
			}
			
			// Update status in DB
			job.Status = models.StatusProcessing
			job.UpdatedAt = time.Now()
			if p.db != nil {
				p.db.UpdateJobStatus(job.ID, job.Status, job.UpdatedAt)
			}
			
			// Simulate work
			fmt.Printf("[Worker %d] Processing Job %s (Type: %s)\n", id, job.ID, job.Type)
			time.Sleep(2 * time.Second) 
			
			// Update completed status in DB
			job.Status = models.StatusCompleted
			job.UpdatedAt = time.Now()
			if p.db != nil {
				p.db.UpdateJobStatus(job.ID, job.Status, job.UpdatedAt)
			}
			fmt.Printf("[Worker %d] Completed Job %s\n", id, job.ID)
			
			p.mu.Lock()
			p.JobsProcessed++
			p.mu.Unlock()
			
		case <-p.quit:
			fmt.Printf("[Worker %d] Shutting down\n", id)
			return
		}
	}
}
