package db

import (
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateSession(s *Session) (int64, error) {
	query := `
	INSERT INTO sessions (title, description, labels, duration_minutes, break_minutes, started_at, status)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.Exec(query, s.Title, s.Description, s.Labels, s.DurationMinutes, s.BreakMinutes, s.StartedAt, s.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) UpdateSessionStatus(id int64, status SessionStatus, endedAt time.Time) error {
	query := `UPDATE sessions SET status = ?, ended_at = ? WHERE id = ?`
	_, err := r.db.Exec(query, status, endedAt, id)
	return err
}

func (r *Repository) ListSessions(limit int) ([]Session, error) {
	query := `SELECT id, title, description, labels, duration_minutes, break_minutes, started_at, ended_at, status FROM sessions ORDER BY started_at DESC LIMIT ?`
	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var s Session
		var endedAt sql.NullTime
		if err := rows.Scan(&s.ID, &s.Title, &s.Description, &s.Labels, &s.DurationMinutes, &s.BreakMinutes, &s.StartedAt, &endedAt, &s.Status); err != nil {
			return nil, err
		}
		if endedAt.Valid {
			t := endedAt.Time
			s.EndedAt = &t
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}
