package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gitlab.com/homelab/meldbox/internal/paste"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	store := &Store{db: db}
	if err := store.configure(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) configure() error {
	for _, stmt := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA temp_store=MEMORY",
	} {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return err
	}
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		version := 0
		_, _ = fmt.Sscanf(entry.Name(), "%d_", &version)
		if version == 0 {
			return fmt.Errorf("invalid migration name %s", entry.Name())
		}
		var exists int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		sqlText, err := migrations.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return err
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)", version, time.Now().UTC().Format(time.RFC3339)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Create(ctx context.Context, p paste.Paste) (paste.Paste, error) {
	_, err := s.db.ExecContext(ctx, `INSERT INTO pastes
		(id, title, filename, language, content_type, visibility, body, body_size, sha256, burn_after_read, read_count, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, nullEmpty(p.Title), nullEmpty(p.Filename), nullEmpty(p.Language), p.ContentType, string(p.Visibility), p.Body, p.BodySize, p.SHA256, boolInt(p.BurnAfterRead), p.ReadCount, formatTime(p.CreatedAt), formatTimePtr(p.ExpiresAt))
	if err != nil {
		return paste.Paste{}, err
	}
	return p, nil
}

func (s *Store) Get(ctx context.Context, id string) (paste.Paste, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, title, filename, language, content_type, visibility, body, body_size, sha256, burn_after_read, read_count, created_at, expires_at, deleted_at
		FROM pastes
		WHERE id = ? AND deleted_at IS NULL AND (expires_at IS NULL OR expires_at > ?)`, id, formatTime(time.Now().UTC()))
	return scanPaste(row)
}

func (s *Store) List(ctx context.Context, q paste.ListQuery) (paste.Page, error) {
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	args := []any{formatTime(time.Now().UTC())}
	where := "deleted_at IS NULL AND (expires_at IS NULL OR expires_at > ?)"
	if q.Visibility != "" {
		where += " AND visibility = ?"
		args = append(args, q.Visibility)
	}
	if q.Query != "" {
		where += " AND (title LIKE ? OR filename LIKE ? OR body LIKE ?)"
		like := "%" + q.Query + "%"
		args = append(args, like, like, like)
	}
	if q.Cursor != "" {
		where += " AND created_at < ?"
		args = append(args, q.Cursor)
	}
	args = append(args, limit+1)
	rows, err := s.db.QueryContext(ctx, `SELECT id, title, filename, language, content_type, visibility, '' AS body, body_size, sha256, burn_after_read, read_count, created_at, expires_at, deleted_at
		FROM pastes WHERE `+where+` ORDER BY created_at DESC LIMIT ?`, args...)
	if err != nil {
		return paste.Page{}, err
	}
	defer rows.Close()
	var out []paste.Paste
	for rows.Next() {
		p, err := scanRowsPaste(rows)
		if err != nil {
			return paste.Page{}, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return paste.Page{}, err
	}
	page := paste.Page{Pastes: out}
	if len(out) > limit {
		page.Next = formatTime(out[limit-1].CreatedAt)
		page.Pastes = out[:limit]
	}
	return page, nil
}

func (s *Store) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE pastes SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", formatTime(time.Now().UTC()), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) MarkRead(ctx context.Context, id string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	var burn int
	if err := tx.QueryRowContext(ctx, "SELECT burn_after_read FROM pastes WHERE id = ? AND deleted_at IS NULL", id).Scan(&burn); err != nil {
		_ = tx.Rollback()
		return false, err
	}
	if burn == 1 {
		if _, err := tx.ExecContext(ctx, "UPDATE pastes SET read_count = read_count + 1, deleted_at = ? WHERE id = ?", formatTime(time.Now().UTC()), id); err != nil {
			_ = tx.Rollback()
			return false, err
		}
		return true, tx.Commit()
	}
	if _, err := tx.ExecContext(ctx, "UPDATE pastes SET read_count = read_count + 1 WHERE id = ?", id); err != nil {
		_ = tx.Rollback()
		return false, err
	}
	return false, tx.Commit()
}

func (s *Store) CleanupExpired(ctx context.Context, now time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 500
	}
	res, err := s.db.ExecContext(ctx, `UPDATE pastes SET deleted_at = ? WHERE id IN (
		SELECT id FROM pastes WHERE deleted_at IS NULL AND expires_at IS NOT NULL AND expires_at <= ? LIMIT ?
	)`, formatTime(now.UTC()), formatTime(now.UTC()), limit)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (s *Store) Health(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPaste(row scanner) (paste.Paste, error) {
	var p paste.Paste
	var title, filename, language, createdAt, expiresAt, deletedAt sql.NullString
	var burn int
	var visibility string
	if err := row.Scan(&p.ID, &title, &filename, &language, &p.ContentType, &visibility, &p.Body, &p.BodySize, &p.SHA256, &burn, &p.ReadCount, &createdAt, &expiresAt, &deletedAt); err != nil {
		return paste.Paste{}, err
	}
	p.Title = title.String
	p.Filename = filename.String
	p.Language = language.String
	p.Visibility = paste.Visibility(visibility)
	p.BurnAfterRead = burn == 1
	if parsed := parseTimePtr(createdAt); parsed != nil {
		p.CreatedAt = *parsed
	}
	p.ExpiresAt = parseTimePtr(expiresAt)
	p.DeletedAt = parseTimePtr(deletedAt)
	return p, nil
}

func scanRowsPaste(rows *sql.Rows) (paste.Paste, error) {
	return scanPaste(rows)
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func formatTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}

func parseTimePtr(value sql.NullString) *time.Time {
	if !value.Valid || value.String == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return nil
	}
	return &parsed
}

func nullEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
