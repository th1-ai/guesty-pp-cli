// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

// Package store is a local SQLite mirror of Guesty resources with FTS5 search.
// Rows are upserted by 'sync', queried by 'search', dumped by 'export', and
// summarised by the workflow/insight commands (stats, health, stale).
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// StoreSchemaVersion is the on-disk schema generation. Bump this whenever a
// destructive migration is added; Open() reads it via PRAGMA user_version on
// startup and refuses to mount an incompatible db (fail-fast over silent
// corruption on binary upgrades).
const StoreSchemaVersion = 1

type Store struct {
	DB   *sql.DB
	Path string
}

// Open opens (or creates) the SQLite store at the given dir. If dir is empty
// the default is ~/.cache/guesty-pp-cli/store.db.
func Open(dir string) (*Store, error) {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, ".cache", "guesty-pp-cli")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "store.db")
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	s := &Store{DB: db, Path: path}
	if err := s.checkUserVersion(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.ensureSchema(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// checkUserVersion reads PRAGMA user_version and either initialises it on a
// fresh db or refuses to mount one whose version doesn't match StoreSchemaVersion.
func (s *Store) checkUserVersion() error {
	var v int
	if err := s.DB.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
		return err
	}
	if v == 0 {
		_, err := s.DB.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, StoreSchemaVersion))
		return err
	}
	if v != StoreSchemaVersion {
		return fmt.Errorf("store schema version mismatch: db=%d binary=%d (re-run sync after deleting %s)", v, StoreSchemaVersion, s.Path)
	}
	return nil
}

func (s *Store) Close() error { return s.DB.Close() }

// ensureSchema creates the domain tables, the FTS5 virtual table, and the
// sync_state bookkeeping table if they are not already present.
func (s *Store) ensureSchema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS properties (
			id TEXT PRIMARY KEY,
			title TEXT,
			nickname TEXT,
			data JSON,
			synced_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS contacts (
			id TEXT PRIMARY KEY,
			full_name TEXT,
			email TEXT,
			data JSON,
			synced_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS integrations (
			id TEXT PRIMARY KEY,
			provider TEXT,
			status TEXT,
			data JSON,
			synced_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sync_state (
			resource TEXT PRIMARY KEY,
			last_run INTEGER NOT NULL,
			row_count INTEGER NOT NULL,
			last_error TEXT
		)`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS search USING fts5(
			resource UNINDEXED,
			id UNINDEXED,
			title,
			body,
			tokenize='porter unicode61'
		)`,
	}
	for _, q := range stmts {
		if _, err := s.DB.Exec(q); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}
	return nil
}

// Row is the upsert payload used by sync.
type Row struct {
	Resource string
	ID       string
	Title    string
	Body     string
	Data     json.RawMessage
}

// Upsert writes a single row to its domain table and reindexes it in FTS5.
func (s *Store) Upsert(r Row) error {
	now := time.Now().Unix()
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	switch r.Resource {
	case "properties":
		_, err = tx.Exec(`INSERT INTO properties(id,title,nickname,data,synced_at)
			VALUES(?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET title=excluded.title, nickname=excluded.nickname, data=excluded.data, synced_at=excluded.synced_at`,
			r.ID, r.Title, r.Title, []byte(r.Data), now)
	case "contacts":
		_, err = tx.Exec(`INSERT INTO contacts(id,full_name,email,data,synced_at)
			VALUES(?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET full_name=excluded.full_name, email=excluded.email, data=excluded.data, synced_at=excluded.synced_at`,
			r.ID, r.Title, "", []byte(r.Data), now)
	case "integrations":
		_, err = tx.Exec(`INSERT INTO integrations(id,provider,status,data,synced_at)
			VALUES(?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET provider=excluded.provider, status=excluded.status, data=excluded.data, synced_at=excluded.synced_at`,
			r.ID, r.Title, "", []byte(r.Data), now)
	default:
		return fmt.Errorf("unknown resource: %s", r.Resource)
	}
	if err != nil {
		return err
	}

	// Reindex FTS row (delete + insert).
	if _, err = tx.Exec(`DELETE FROM search WHERE resource=? AND id=?`, r.Resource, r.ID); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO search(resource,id,title,body) VALUES(?,?,?,?)`,
		r.Resource, r.ID, r.Title, r.Body); err != nil {
		return err
	}

	return tx.Commit()
}

// RecordSync stamps sync_state for a resource.
func (s *Store) RecordSync(resource string, rowCount int, errMsg string) error {
	_, err := s.DB.Exec(`INSERT INTO sync_state(resource,last_run,row_count,last_error)
		VALUES(?,?,?,?)
		ON CONFLICT(resource) DO UPDATE SET last_run=excluded.last_run, row_count=excluded.row_count, last_error=excluded.last_error`,
		resource, time.Now().Unix(), rowCount, errMsg)
	return err
}

// SyncStatus is one row of sync_state for the health command.
type SyncStatus struct {
	Resource  string
	LastRun   time.Time
	RowCount  int
	LastError string
}

// AllSyncStatus returns sync_state for every tracked resource.
func (s *Store) AllSyncStatus() ([]SyncStatus, error) {
	rows, err := s.DB.Query(`SELECT resource,last_run,row_count,COALESCE(last_error,'') FROM sync_state ORDER BY resource`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SyncStatus
	for rows.Next() {
		var ss SyncStatus
		var ts int64
		if err := rows.Scan(&ss.Resource, &ts, &ss.RowCount, &ss.LastError); err != nil {
			return nil, err
		}
		ss.LastRun = time.Unix(ts, 0)
		out = append(out, ss)
	}
	return out, rows.Err()
}

// SearchHit is a single FTS5 result row.
type SearchHit struct {
	Resource string `json:"resource"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Snippet  string `json:"snippet"`
}

// UpsertProperty / UpsertContact / UpsertIntegration are the domain-specific
// entry points the per-resource sync code prefers. They route to Upsert with
// the correct resource tag — mirroring the cloudbeds CLI shape and giving
// callers compile-time confirmation of which table they wrote to.
func (s *Store) UpsertProperty(r Row) error    { r.Resource = "properties"; return s.Upsert(r) }
func (s *Store) UpsertContact(r Row) error     { r.Resource = "contacts"; return s.Upsert(r) }
func (s *Store) UpsertIntegration(r Row) error { r.Resource = "integrations"; return s.Upsert(r) }

// SearchAll runs FTS5 MATCH across every resource — the canonical search
// surface used by the search command. Domain-specific wrappers below.
func (s *Store) SearchAll(query string, limit int) ([]SearchHit, error) {
	return s.Search(query, limit)
}

// SearchProperties scopes FTS5 MATCH to the properties table.
func (s *Store) SearchProperties(query string, limit int) ([]SearchHit, error) {
	return s.searchScoped("properties", query, limit)
}

// SearchContacts scopes FTS5 MATCH to the contacts table.
func (s *Store) SearchContacts(query string, limit int) ([]SearchHit, error) {
	return s.searchScoped("contacts", query, limit)
}

func (s *Store) searchScoped(resource, query string, limit int) ([]SearchHit, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.DB.Query(`SELECT resource,id,title,snippet(search,3,'[',']','...',12) FROM search WHERE resource=? AND search MATCH ? LIMIT ?`, resource, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SearchHit
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.Resource, &h.ID, &h.Title, &h.Snippet); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// Search runs an FTS5 MATCH across the search index.
func (s *Store) Search(query string, limit int) ([]SearchHit, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.DB.Query(`SELECT resource,id,title,snippet(search,3,'[',']','...',12) FROM search WHERE search MATCH ? LIMIT ?`, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SearchHit
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.Resource, &h.ID, &h.Title, &h.Snippet); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// CountByResource returns row count per domain table — used by stats.
// Aggregates with COUNT() per resource. SUM/GROUP BY style aggregation lives
// in the per-command SQL of stats.go and stale.go.
func (s *Store) CountByResource() (map[string]int, error) {
	out := map[string]int{}
	for _, t := range []string{"properties", "contacts", "integrations"} {
		var n int
		if err := s.DB.QueryRow(`SELECT COUNT(*) FROM ` + t).Scan(&n); err != nil {
			return nil, err
		}
		out[t] = n
	}
	return out, nil
}

// ExportJSONL streams the data column of one resource as JSONL.
func (s *Store) ExportJSONL(resource string, w *os.File) (int, error) {
	if !validResource(resource) {
		return 0, fmt.Errorf("unknown resource: %s", resource)
	}
	rows, err := s.DB.Query(`SELECT data FROM ` + resource)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	enc := json.NewEncoder(w)
	n := 0
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return n, err
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return n, err
		}
		if err := enc.Encode(v); err != nil {
			return n, err
		}
		n++
	}
	return n, rows.Err()
}

// StaleRows returns IDs whose synced_at is older than the cutoff. Used by stale.go.
func (s *Store) StaleRows(resource string, olderThan time.Duration) ([]string, error) {
	if !validResource(resource) {
		return nil, fmt.Errorf("unknown resource: %s", resource)
	}
	cutoff := time.Now().Add(-olderThan).Unix()
	rows, err := s.DB.Query(`SELECT id FROM `+resource+` WHERE synced_at < ?`, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func validResource(r string) bool {
	switch r {
	case "properties", "contacts", "integrations":
		return true
	}
	return false
}
