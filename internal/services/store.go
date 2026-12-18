package services

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type GuestbookEntry struct {
	ID        int64
	Author    string
	Message   string
	CreatedAt time.Time
}

type Inquiry struct {
	ID        int64
	Name      string
	Email     string
	Budget    string
	Message   string
	CreatedAt time.Time
}

type Store struct {
	db *sql.DB
	mu sync.Mutex
}

func NewStore(dbPath string) (*Store, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	schema := `
	CREATE TABLE IF NOT EXISTS guestbook (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		author TEXT NOT NULL,
		message TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS inquiries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		budget TEXT NOT NULL DEFAULT '',
		message TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS stats (
		key TEXT PRIMARY KEY,
		value INTEGER NOT NULL DEFAULT 0
	);
	INSERT OR IGNORE INTO stats (key, value) VALUES ('visits', 0);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	s := &Store{db: db}
	s.seedGuestbookIfEmpty()
	return s, nil
}

func (s *Store) seedGuestbookIfEmpty() {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM guestbook`).Scan(&count); err == nil && count == 0 {
		_, _ = s.db.Exec(
			`INSERT INTO guestbook (author, message) VALUES (?, ?)`,
			"Aliasgar",
			"Welcome to my SSH terminal portfolio! Feel free to sign the guestbook or try pressing 'g' for a surprise.",
		)
	}
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) IncrementVisits() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, _ = s.db.Exec(`UPDATE stats SET value = value + 1 WHERE key = 'visits'`)
	var v int64
	_ = s.db.QueryRow(`SELECT value FROM stats WHERE key = 'visits'`).Scan(&v)
	return v
}

func (s *Store) GetVisits() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	var v int64
	_ = s.db.QueryRow(`SELECT value FROM stats WHERE key = 'visits'`).Scan(&v)
	return v
}

func (s *Store) ListGuestbook(limit int) ([]GuestbookEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.Query(
		`SELECT id, author, message, created_at FROM guestbook ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []GuestbookEntry
	for rows.Next() {
		var e GuestbookEntry
		var ts string
		if err := rows.Scan(&e.ID, &e.Author, &e.Message, &ts); err != nil {
			continue
		}
		e.CreatedAt = parseSQLiteTime(ts)
		entries = append(entries, e)
	}
	return entries, nil
}

func (s *Store) AddGuestbookEntry(author, message string) error {
	author = strings.TrimSpace(author)
	message = strings.TrimSpace(message)
	if author == "" {
		author = "Anonymous"
	}
	if len(author) > 32 {
		author = author[:32]
	}
	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}
	if len(message) > 200 {
		message = message[:200]
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(
		`INSERT INTO guestbook (author, message) VALUES (?, ?)`,
		author, message,
	)
	return err
}

func (s *Store) SaveInquiry(name, email, budget, message string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(
		`INSERT INTO inquiries (name, email, budget, message) VALUES (?, ?, ?, ?)`,
		strings.TrimSpace(name),
		strings.TrimSpace(email),
		strings.TrimSpace(budget),
		strings.TrimSpace(message),
	)
	return err
}

func parseSQLiteTime(raw string) time.Time {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t
		}
	}
	return time.Now()
}
