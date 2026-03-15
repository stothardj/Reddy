package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lain/reddy/backend/internal/models"
	_ "modernc.org/sqlite"
)

// Store manages activity persistence in SQLite.
type Store struct {
	db *sql.DB
}

// New opens (or creates) the SQLite database at the given path.
func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS activities (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			title        TEXT    NOT NULL,
			description  TEXT    NOT NULL,
			source_url   TEXT    NOT NULL UNIQUE,
			image_url    TEXT    NOT NULL DEFAULT '',
			location     TEXT    NOT NULL DEFAULT '',
			age_min      INTEGER NOT NULL DEFAULT 0,
			age_max      INTEGER NOT NULL DEFAULT 0,
			tags         TEXT    NOT NULL DEFAULT '[]',
			collected_at DATETIME NOT NULL
		)
	`)
	return err
}

// Upsert inserts an activity or updates it if source_url already exists.
// Returns the row ID.
func (s *Store) Upsert(a *models.Activity) (int64, error) {
	tagsJSON, err := json.Marshal(a.Tags)
	if err != nil {
		return 0, err
	}
	res, err := s.db.Exec(`
		INSERT INTO activities
			(title, description, source_url, image_url, location, age_min, age_max, tags, collected_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(source_url) DO UPDATE SET
			title        = excluded.title,
			description  = excluded.description,
			image_url    = excluded.image_url,
			location     = excluded.location,
			age_min      = excluded.age_min,
			age_max      = excluded.age_max,
			tags         = excluded.tags,
			collected_at = excluded.collected_at
	`,
		a.Title, a.Description, a.SourceURL, a.ImageURL,
		a.Location, a.AgeMin, a.AgeMax, string(tagsJSON),
		a.CollectedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// List returns activities matching the optional filter.
func (s *Store) List(f models.ActivityFilter) ([]*models.Activity, error) {
	query := `SELECT id, title, description, source_url, image_url, location, age_min, age_max, tags, collected_at FROM activities`
	var args []any
	var conditions []string

	if f.Search != "" {
		conditions = append(conditions, "(title LIKE ? OR description LIKE ?)")
		like := "%" + f.Search + "%"
		args = append(args, like, like)
	}
	if f.Tag != "" {
		// Simple tag containment check via JSON text search
		conditions = append(conditions, "tags LIKE ?")
		args = append(args, "%"+f.Tag+"%")
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY collected_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanActivities(rows)
}

// Get returns a single activity by ID.
func (s *Store) Get(id int64) (*models.Activity, error) {
	rows, err := s.db.Query(
		`SELECT id, title, description, source_url, image_url, location, age_min, age_max, tags, collected_at
		 FROM activities WHERE id = ?`, id,
	)
	if err != nil {
		return nil, err
	}
	activities, err := scanActivities(rows)
	if err != nil {
		return nil, err
	}
	if len(activities) == 0 {
		return nil, fmt.Errorf("activity %d not found", id)
	}
	return activities[0], nil
}

func scanActivities(rows *sql.Rows) ([]*models.Activity, error) {
	defer rows.Close()
	var results []*models.Activity
	for rows.Next() {
		var a models.Activity
		var tagsJSON string
		var collectedStr string
		err := rows.Scan(
			&a.ID, &a.Title, &a.Description, &a.SourceURL, &a.ImageURL,
			&a.Location, &a.AgeMin, &a.AgeMax, &tagsJSON, &collectedStr,
		)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(tagsJSON), &a.Tags); err != nil {
			a.Tags = []string{}
		}
		a.CollectedAt, _ = time.Parse(time.RFC3339, collectedStr)
		results = append(results, &a)
	}
	return results, rows.Err()
}
