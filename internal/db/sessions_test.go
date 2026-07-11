package db

import (
    "database/sql"
    "os"
    "testing"
    _ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) string {
    f, err := os.CreateTemp("", "test-state-*.db")
    if err != nil {
        t.Fatal(err)
    }
    path := f.Name()
    f.Close()

    db, err := sql.Open("sqlite3", path)
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
        session_id TEXT PRIMARY KEY,
        title TEXT,
        source TEXT,
        created_at TEXT,
        updated_at TEXT
    )`)
    db.Exec(`CREATE TABLE IF NOT EXISTS messages (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        session_id TEXT,
        role TEXT,
        content TEXT,
        created_at TEXT
    )`)

    db.Exec(`INSERT INTO sessions VALUES ('s1', 'Test Session', 'telegram', '2026-01-01', '2026-01-02')`)
    db.Exec(`INSERT INTO sessions VALUES ('s2', 'Another', 'cli', '2026-01-03', '2026-01-04')`)
    db.Exec(`INSERT INTO messages VALUES (1, 's1', 'user', 'hello', '2026-01-01')`)
    db.Exec(`INSERT INTO messages VALUES (2, 's1', 'assistant', 'hi there', '2026-01-01')`)
    db.Exec(`INSERT INTO messages VALUES (3, 's1', 'user', 'help', '2026-01-02')`)

    return path
}

func TestListSessions(t *testing.T) {
    path := setupTestDB(t)
    defer os.Remove(path)

    r, err := NewSessionsReader(path)
    if err != nil {
        t.Fatalf("failed to open: %v", err)
    }
    defer r.Close()

    sessions, err := r.List(50)
    if err != nil {
        t.Fatalf("List failed: %v", err)
    }
    if len(sessions) != 2 {
        t.Fatalf("expected 2 sessions, got %d", len(sessions))
    }
    // s2 should be first (updated_at DESC)
    if sessions[0].ID != "s2" {
        t.Errorf("expected s2 first, got %s", sessions[0].ID)
    }
    if sessions[1].ID != "s1" {
        t.Errorf("expected s1 second, got %s", sessions[1].ID)
    }
    // s1 has 3 messages
    if sessions[1].MessageCount != 3 {
        t.Errorf("expected 3 messages for s1, got %d", sessions[1].MessageCount)
    }
}

func TestGetSession(t *testing.T) {
    path := setupTestDB(t)
    defer os.Remove(path)

    r, _ := NewSessionsReader(path)
    defer r.Close()

    s, err := r.Get("s1")
    if err != nil {
        t.Fatalf("Get failed: %v", err)
    }
    if s.Title != "Test Session" {
        t.Errorf("expected 'Test Session', got %q", s.Title)
    }
    if s.Source != "telegram" {
        t.Errorf("expected telegram, got %s", s.Source)
    }
}

func TestGetSessionNotFound(t *testing.T) {
    path := setupTestDB(t)
    defer os.Remove(path)

    r, _ := NewSessionsReader(path)
    defer r.Close()

    _, err := r.Get("nonexistent")
    if err == nil {
        t.Error("expected error for missing session")
    }
}

func TestMessages(t *testing.T) {
    path := setupTestDB(t)
    defer os.Remove(path)

    r, _ := NewSessionsReader(path)
    defer r.Close()

    msgs, err := r.Messages("s1", 100)
    if err != nil {
        t.Fatalf("Messages failed: %v", err)
    }
    if len(msgs) != 3 {
        t.Fatalf("expected 3 messages, got %d", len(msgs))
    }
    if msgs[0]["role"] != "user" {
        t.Errorf("expected user role, got %v", msgs[0]["role"])
    }
    if msgs[2]["content"] != "help" {
        t.Errorf("expected 'help', got %v", msgs[2]["content"])
    }
}
