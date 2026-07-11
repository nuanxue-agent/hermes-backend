package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type Session struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Source       string `json:"source"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	MessageCount int    `json:"message_count"`
}

type SessionsReader struct {
	db *sql.DB
}

func NewSessionsReader(path string) (*SessionsReader, error) {
	db, err := sql.Open("sqlite3", path+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("failed to open state.db: %w", err)
	}
	db.SetMaxOpenConns(1)
	return &SessionsReader{db: db}, nil
}

// NewSessionsReaderDisk creates a SessionsReader from an already-open *sql.DB.
// Used for testing with in-memory or pre-populated databases.
func NewSessionsReaderDisk(db *sql.DB) *SessionsReader {
	db.SetMaxOpenConns(1)
	return &SessionsReader{db: db}
}

func (r *SessionsReader) List(limit int) ([]Session, error) {
	if limit < 1 {
		limit = 50
	}
	rows, err := r.db.Query(`
		SELECT session_id, title, source, created_at, updated_at
		FROM sessions ORDER BY updated_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var s Session
		var ca, ua string
		if err := rows.Scan(&s.ID, &s.Title, &s.Source, &ca, &ua); err != nil {
			continue
		}
		s.CreatedAt = ca
		s.UpdatedAt = ua
		sessions = append(sessions, s)
	}
	for i := range sessions {
		r.db.QueryRow(
			"SELECT COUNT(*) FROM messages WHERE session_id = ?",
			sessions[i].ID,
		).Scan(&sessions[i].MessageCount)
	}
	return sessions, nil
}

func (r *SessionsReader) Get(id string) (*Session, error) {
	var s Session
	var ca, ua string
	err := r.db.QueryRow(
		"SELECT session_id, title, source, created_at, updated_at FROM sessions WHERE session_id = ?",
		id,
	).Scan(&s.ID, &s.Title, &s.Source, &ca, &ua)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	s.CreatedAt = ca
	s.UpdatedAt = ua
	return &s, nil
}

func (r *SessionsReader) Messages(sessionID string, limit int) ([]map[string]any, error) {
	if limit < 1 {
		limit = 100
	}
	rows, err := r.db.Query(
		"SELECT role, content, created_at FROM messages WHERE session_id = ? ORDER BY created_at ASC LIMIT ?",
		sessionID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []map[string]any
	for rows.Next() {
		var role, content, ca string
		rows.Scan(&role, &content, &ca)
		msgs = append(msgs, map[string]any{
			"role": role, "content": content, "created_at": ca,
		})
	}
	return msgs, nil
}

func (r *SessionsReader) Close() {
	r.db.Close()
}
