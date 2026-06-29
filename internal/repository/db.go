package repository

import (
	"database/sql"
	"log"
	"time"

	"github.com/aditya/go-task-queue/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	db := &DB{conn: conn}
	if err := db.initSchema(); err != nil {
		return nil, err
	}

	return db, nil
}

func (db *DB) initSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		type TEXT,
		payload TEXT,
		status TEXT,
		created_at DATETIME,
		updated_at DATETIME
	);`
	_, err := db.conn.Exec(query)
	return err
}

func (db *DB) InsertJob(job *models.Job) error {
	query := `INSERT INTO jobs (id, type, payload, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := db.conn.Exec(query, job.ID, job.Type, job.Payload, job.Status, job.CreatedAt, job.UpdatedAt)
	return err
}

func (db *DB) UpdateJobStatus(id string, status models.JobStatus, updatedAt time.Time) error {
	query := `UPDATE jobs SET status = ?, updated_at = ? WHERE id = ?`
	_, err := db.conn.Exec(query, status, updatedAt, id)
	return err
}

func (db *DB) GetPendingJobs() ([]*models.Job, error) {
	query := `SELECT id, type, payload, status, created_at, updated_at FROM jobs WHERE status = 'PENDING'`
	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.Job
	for rows.Next() {
		var j models.Job
		err := rows.Scan(&j.ID, &j.Type, &j.Payload, &j.Status, &j.CreatedAt, &j.UpdatedAt)
		if err != nil {
			log.Printf("Error scanning job: %v", err)
			continue
		}
		jobs = append(jobs, &j)
	}
	return jobs, nil
}
