package db

import (
	"time"
)

type SessionStatus string

const (
	StatusRunning   SessionStatus = "running"
	StatusCompleted SessionStatus = "completed"
	StatusCancelled SessionStatus = "cancelled"
)

type Session struct {
	ID              int64         `json:"id"`
	Title           string        `json:"title"`
	Description     string        `json:"description"`
	Labels          string        `json:"labels"` // Stored as comma-separated string
	DurationMinutes int           `json:"duration_minutes"`
	BreakMinutes    int           `json:"break_minutes"`
	StartedAt       time.Time     `json:"started_at"`
	EndedAt         *time.Time    `json:"ended_at"` // Nullable
	Status          SessionStatus `json:"status"`
}
