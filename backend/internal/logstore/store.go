package logstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	_ "modernc.org/sqlite"
)

const queueCapacity = 4096

type Entry struct {
	ID     int64           `json:"id"`
	Record json.RawMessage `json:"record"`
}

type Page struct {
	Items       []Entry `json:"items"`
	Total       int64   `json:"total"`
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
	Dropped     uint64  `json:"dropped"`
	WriteErrors uint64  `json:"writeErrors"`
}

type Store struct {
	db          *sql.DB
	queue       chan queueItem
	done        chan struct{}
	mu          sync.Mutex
	closed      bool
	closeErr    error
	dropped     atomic.Uint64
	writeErrors atomic.Uint64
}

type queueItem struct {
	record  []byte
	command string
	result  chan error
}

func Open(path string) (*Store, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("SQLite log path is required")
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve SQLite log path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return nil, fmt.Errorf("create SQLite log directory: %w", err)
	}
	file, err := os.OpenFile(absolutePath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create SQLite log database: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close SQLite log database file: %w", err)
	}
	if err := os.Chmod(absolutePath, 0o600); err != nil {
		return nil, fmt.Errorf("set SQLite log database permissions: %w", err)
	}

	db, err := sql.Open("sqlite", absolutePath)
	if err != nil {
		return nil, fmt.Errorf("open SQLite log database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable SQLite log write-ahead logging: %w", err)
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure SQLite log database: %w", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		logged_at TEXT NOT NULL,
		level TEXT NOT NULL,
		message TEXT NOT NULL,
		record_json TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS logs_logged_at_idx ON logs(logged_at DESC);`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize SQLite log database: %w", err)
	}

	store := &Store{
		db:    db,
		queue: make(chan queueItem, queueCapacity),
		done:  make(chan struct{}),
	}
	go store.run()
	return store, nil
}

func (s *Store) Write(record []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		s.dropped.Add(1)
		return len(record), nil
	}
	item := queueItem{record: append([]byte(nil), record...)}
	select {
	case s.queue <- item:
	default:
		s.dropped.Add(1)
	}
	return len(record), nil
}

func (s *Store) List(ctx context.Context, limit, offset int) (Page, error) {
	if err := s.command(ctx, "flush"); err != nil {
		return Page{}, err
	}
	page := Page{
		Items:       []Entry{},
		Limit:       limit,
		Offset:      offset,
		Dropped:     s.dropped.Load(),
		WriteErrors: s.writeErrors.Load(),
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM logs`).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count SQLite log entries: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, record_json FROM logs ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return Page{}, fmt.Errorf("read SQLite log entries: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var entry Entry
		var record string
		if err := rows.Scan(&entry.ID, &record); err != nil {
			return Page{}, fmt.Errorf("scan SQLite log entry: %w", err)
		}
		entry.Record = json.RawMessage(record)
		page.Items = append(page.Items, entry)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("iterate SQLite log entries: %w", err)
	}
	return page, nil
}

func (s *Store) Truncate(ctx context.Context) error {
	return s.command(ctx, "truncate")
}

func (s *Store) command(ctx context.Context, name string) error {
	result := make(chan error, 1)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errors.New("SQLite log store is closed")
	}
	select {
	case s.queue <- queueItem{command: name, result: result}:
		s.mu.Unlock()
	case <-ctx.Done():
		s.mu.Unlock()
		return ctx.Err()
	}
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Store) Close() error {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.queue)
	}
	s.mu.Unlock()
	<-s.done
	return s.closeErr
}

func (s *Store) run() {
	defer close(s.done)
	for item := range s.queue {
		if item.command != "" {
			var err error
			if item.command == "truncate" {
				err = s.truncate()
			} else if item.command != "flush" {
				err = fmt.Errorf("unknown SQLite log command %q", item.command)
			}
			item.result <- err
			continue
		}
		if err := s.insert(item.record); err != nil {
			s.writeErrors.Add(1)
			_, _ = fmt.Fprintf(os.Stderr, "SQLite log write failed: %v\n", err)
		}
	}
	s.closeErr = s.db.Close()
}

func (s *Store) insert(record []byte) error {
	record = []byte(strings.TrimSpace(string(record)))
	var fields struct {
		Time    string `json:"time"`
		Level   string `json:"level"`
		Message string `json:"msg"`
	}
	if err := json.Unmarshal(record, &fields); err != nil {
		return fmt.Errorf("decode JSON log record: %w", err)
	}
	if fields.Time == "" || fields.Level == "" {
		return errors.New("JSON log record is missing time or level")
	}
	if _, err := s.db.Exec(`INSERT INTO logs(logged_at, level, message, record_json) VALUES(?, ?, ?, ?)`,
		fields.Time, fields.Level, fields.Message, string(record)); err != nil {
		return fmt.Errorf("insert SQLite log entry: %w", err)
	}
	return nil
}

func (s *Store) truncate() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin SQLite log truncation: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM logs`); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("delete SQLite log entries: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM sqlite_sequence WHERE name='logs'`); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("reset SQLite log sequence: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit SQLite log truncation: %w", err)
	}
	return nil
}

var _ io.Writer = (*Store)(nil)
