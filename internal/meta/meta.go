// Package meta is Adminity's own SQLite store for panel state that the core does not own:
// sessions, the trash (soft-deleted records kept for restore), roles, activity, panel logs and backups index.
package meta

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Store persists panel state.
type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  username TEXT NOT NULL,
  name TEXT NOT NULL,
  role TEXT NOT NULL,
  provider TEXT NOT NULL,
  impersonator TEXT NOT NULL DEFAULT '',
  csrf TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS trash (
  dataset TEXT NOT NULL,
  collection TEXT NOT NULL,
  id TEXT NOT NULL,
  data TEXT NOT NULL,
  version INTEGER NOT NULL,
  created_at TEXT NOT NULL,
  deleted_at INTEGER NOT NULL,
  deleted_by TEXT NOT NULL,
  PRIMARY KEY (dataset, collection, id)
);
CREATE TABLE IF NOT EXISTS roles (
  name TEXT PRIMARY KEY,
  label TEXT NOT NULL,
  grants TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS users (
  username TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  role TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS activity (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  at INTEGER NOT NULL,
  actor TEXT NOT NULL,
  dataset TEXT NOT NULL,
  collection TEXT NOT NULL,
  record_id TEXT NOT NULL,
  action TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  at INTEGER NOT NULL,
  level TEXT NOT NULL,
  message TEXT NOT NULL,
  attrs TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS logs_at ON logs (at);
CREATE TABLE IF NOT EXISTS backups (
  name TEXT PRIMARY KEY,
  created_at INTEGER NOT NULL,
  size INTEGER NOT NULL,
  kind TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS views (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  resource TEXT NOT NULL,
  name TEXT NOT NULL,
  query TEXT NOT NULL,
  shared INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS uploads (
  digest TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  mime TEXT NOT NULL,
  image INTEGER NOT NULL DEFAULT 0,
  size INTEGER NOT NULL,
  uploaded_by TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS notifications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id TEXT NOT NULL,
  title TEXT NOT NULL,
  body TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  read_at INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS notifications_user ON notifications (user_id, created_at);
CREATE TABLE IF NOT EXISTS profiles (
  username TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  locale TEXT NOT NULL DEFAULT 'en',
  timezone TEXT NOT NULL DEFAULT 'UTC',
  updated_at INTEGER NOT NULL
);
`

// Open opens (or creates) the panel store at path. Use ":memory:" for tests.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, "PRAGMA busy_timeout = 5000; PRAGMA journal_mode = WAL;"); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Session is a signed-in panel session.
type Session struct {
	TokenHash    string
	UserID       string
	Username     string
	Name         string
	Role         string
	Provider     string
	Impersonator string
	CSRF         string
	ExpiresAt    time.Time
}

// PutSession stores a session.
func (s *Store) PutSession(ctx context.Context, x Session) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO sessions
	  (token_hash, user_id, username, name, role, provider, impersonator, csrf, created_at, expires_at)
	  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		x.TokenHash, x.UserID, x.Username, x.Name, x.Role, x.Provider, x.Impersonator, x.CSRF, time.Now().Unix(), x.ExpiresAt.Unix())
	return err
}

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// Session loads a session that has not expired.
func (s *Store) Session(ctx context.Context, hash string) (Session, error) {
	var x Session
	var exp int64
	err := s.db.QueryRowContext(ctx, `SELECT token_hash, user_id, username, name, role, provider, impersonator, csrf, expires_at
	  FROM sessions WHERE token_hash = ?`, hash).
		Scan(&x.TokenHash, &x.UserID, &x.Username, &x.Name, &x.Role, &x.Provider, &x.Impersonator, &x.CSRF, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return x, ErrNotFound
	}
	x.ExpiresAt = time.Unix(exp, 0)
	if err == nil && time.Now().After(x.ExpiresAt) {
		_ = s.DeleteSession(ctx, hash)
		return Session{}, ErrNotFound
	}
	return x, err
}

// DeleteSession removes a session.
func (s *Store) DeleteSession(ctx context.Context, hash string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", hash)
	return err
}

// TrashItem is a soft-deleted record.
type TrashItem struct {
	Dataset    string         `json:"dataset"`
	Collection string         `json:"collection"`
	ID         string         `json:"id"`
	Data       map[string]any `json:"data"`
	Version    int64          `json:"version"`
	CreatedAt  string         `json:"createdAt"`
	DeletedAt  time.Time      `json:"deletedAt"`
	DeletedBy  string         `json:"deletedBy"`
}

// PutTrash keeps a deleted record for restore.
func (s *Store) PutTrash(ctx context.Context, t TrashItem) error {
	data, err := json.Marshal(t.Data)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT OR REPLACE INTO trash
	  (dataset, collection, id, data, version, created_at, deleted_at, deleted_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Dataset, t.Collection, t.ID, string(data), t.Version, t.CreatedAt, t.DeletedAt.Unix(), t.DeletedBy)
	return err
}

func scanTrash(rows *sql.Rows) (TrashItem, error) {
	var t TrashItem
	var data string
	var at int64
	err := rows.Scan(&t.Dataset, &t.Collection, &t.ID, &data, &t.Version, &t.CreatedAt, &at, &t.DeletedBy)
	t.DeletedAt = time.Unix(at, 0).UTC()
	if err == nil {
		err = json.Unmarshal([]byte(data), &t.Data)
	}
	return t, err
}

// Trash lists deleted records of a collection, newest first.
func (s *Store) Trash(ctx context.Context, dataset, collection string) ([]TrashItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT dataset, collection, id, data, version, created_at, deleted_at, deleted_by
	  FROM trash WHERE dataset = ? AND collection = ? ORDER BY deleted_at DESC, id`, dataset, collection)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TrashItem{}
	for rows.Next() {
		t, err := scanTrash(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// TrashItem loads one deleted record.
func (s *Store) TrashItem(ctx context.Context, dataset, collection, id string) (TrashItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT dataset, collection, id, data, version, created_at, deleted_at, deleted_by
	  FROM trash WHERE dataset = ? AND collection = ? AND id = ?`, dataset, collection, id)
	if err != nil {
		return TrashItem{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return TrashItem{}, ErrNotFound
	}
	return scanTrash(rows)
}

// DropTrash removes a deleted record from the trash.
func (s *Store) DropTrash(ctx context.Context, dataset, collection, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM trash WHERE dataset = ? AND collection = ? AND id = ?", dataset, collection, id)
	return err
}

// TrashCounts counts deleted records per "dataset/collection".
func (s *Store) TrashCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT dataset, collection, COUNT(*) FROM trash GROUP BY dataset, collection")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var d, c string
		var n int
		if err := rows.Scan(&d, &c, &n); err != nil {
			return nil, err
		}
		out[d+"/"+c] = n
	}
	return out, rows.Err()
}

// Role is a named set of grants: resource key ("dataset/collection" or "*") to operations.
type Role struct {
	Name   string              `json:"name"`
	Label  string              `json:"label"`
	Grants map[string][]string `json:"grants"`
}

// Roles lists roles by name.
func (s *Store) Roles(ctx context.Context) ([]Role, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name, label, grants FROM roles ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Role{}
	for rows.Next() {
		var r Role
		var g string
		if err := rows.Scan(&r.Name, &r.Label, &g); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(g), &r.Grants); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// PutRole creates or replaces a role.
func (s *Store) PutRole(ctx context.Context, r Role) error {
	if r.Grants == nil {
		r.Grants = map[string][]string{}
	}
	g, err := json.Marshal(r.Grants)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "INSERT OR REPLACE INTO roles (name, label, grants) VALUES (?, ?, ?)", r.Name, r.Label, string(g))
	return err
}

// DeleteRole removes a role.
func (s *Store) DeleteRole(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM roles WHERE name = ?", name)
	return err
}

// UserRole returns the role assigned to a username, if any.
func (s *Store) UserRole(ctx context.Context, username string) (string, error) {
	var role string
	err := s.db.QueryRowContext(ctx, "SELECT role FROM users WHERE username = ?", username).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return role, err
}

// PutUser assigns a role to a username.
func (s *Store) PutUser(ctx context.Context, username, name, role string) error {
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO users (username, name, role) VALUES (?, ?, ?)", username, name, role)
	return err
}

// Users lists assigned users.
func (s *Store) Users(ctx context.Context) ([]map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT username, name, role FROM users ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var u, n, r string
		if err := rows.Scan(&u, &n, &r); err != nil {
			return nil, err
		}
		out = append(out, map[string]string{"username": u, "name": n, "role": r})
	}
	return out, rows.Err()
}

// Activity is one audit entry.
type Activity struct {
	At         time.Time `json:"at"`
	Actor      string    `json:"actor"`
	Dataset    string    `json:"dataset"`
	Collection string    `json:"collection"`
	RecordID   string    `json:"recordId"`
	Action     string    `json:"action"`
}

// LogActivity appends an audit entry.
func (s *Store) LogActivity(ctx context.Context, a Activity) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO activity (at, actor, dataset, collection, record_id, action) VALUES (?, ?, ?, ?, ?, ?)`,
		a.At.Unix(), a.Actor, a.Dataset, a.Collection, a.RecordID, a.Action)
	return err
}

// RecentActivity lists the newest audit entries.
func (s *Store) RecentActivity(ctx context.Context, limit int) ([]Activity, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT at, actor, dataset, collection, record_id, action FROM activity ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Activity{}
	for rows.Next() {
		var a Activity
		var at int64
		if err := rows.Scan(&at, &a.Actor, &a.Dataset, &a.Collection, &a.RecordID, &a.Action); err != nil {
			return nil, err
		}
		a.At = time.Unix(at, 0).UTC()
		out = append(out, a)
	}
	return out, rows.Err()
}

// LogEntry is one panel log line.
type LogEntry struct {
	ID      int64          `json:"id"`
	At      time.Time      `json:"at"`
	Level   string         `json:"level"`
	Message string         `json:"message"`
	Attrs   map[string]any `json:"attrs"`
}

// WriteLog stores a warning or error for the log viewer.
func (s *Store) WriteLog(ctx context.Context, level, message string, attrs map[string]any) error {
	if attrs == nil {
		attrs = map[string]any{}
	}
	a, _ := json.Marshal(attrs)
	_, err := s.db.ExecContext(ctx, "INSERT INTO logs (at, level, message, attrs) VALUES (?, ?, ?, ?)", time.Now().Unix(), level, message, string(a))
	return err
}

// Logs lists log entries, newest first, optionally filtered by level and a search term.
func (s *Store) Logs(ctx context.Context, level, q string, limit int) ([]LogEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, at, level, message, attrs FROM logs
	  WHERE (? = '' OR level = ?) AND (? = '' OR message LIKE '%' || ? || '%') ORDER BY id DESC LIMIT ?`, level, level, q, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LogEntry{}
	for rows.Next() {
		var e LogEntry
		var at int64
		var attrs string
		if err := rows.Scan(&e.ID, &at, &e.Level, &e.Message, &attrs); err != nil {
			return nil, err
		}
		e.At = time.Unix(at, 0).UTC()
		_ = json.Unmarshal([]byte(attrs), &e.Attrs)
		out = append(out, e)
	}
	return out, rows.Err()
}

// PruneLogs deletes log entries older than age.
func (s *Store) PruneLogs(ctx context.Context, age time.Duration) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM logs WHERE at < ?", time.Now().Add(-age).Unix())
	return err
}

// Backup is one stored backup file.
type Backup struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Size      int64     `json:"size"`
	Kind      string    `json:"kind"`
}

// PutBackup records a backup.
func (s *Store) PutBackup(ctx context.Context, b Backup) error {
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO backups (name, created_at, size, kind) VALUES (?, ?, ?, ?)", b.Name, b.CreatedAt.Unix(), b.Size, b.Kind)
	return err
}

// Backups lists backups, newest first.
func (s *Store) Backups(ctx context.Context) ([]Backup, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name, created_at, size, kind FROM backups ORDER BY created_at DESC, name DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Backup{}
	for rows.Next() {
		var b Backup
		var at int64
		if err := rows.Scan(&b.Name, &at, &b.Size, &b.Kind); err != nil {
			return nil, err
		}
		b.CreatedAt = time.Unix(at, 0).UTC()
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBackup forgets a backup.
func (s *Store) DeleteBackup(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM backups WHERE name = ?", name)
	return err
}

// Ping checks the database answers.
func (s *Store) Ping(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return fmt.Errorf("panel store: %w", err)
	}
	return nil
}

// SavedView is a named filter/sort/search view for a resource.
type SavedView struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Resource  string    `json:"resource"`
	Name      string    `json:"name"`
	Query     string    `json:"query"`
	Shared    bool      `json:"shared"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) PutView(ctx context.Context, v SavedView) error {
	sh := 0
	if v.Shared {
		sh = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO views (id, user_id, resource, name, query, shared, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.UserID, v.Resource, v.Name, v.Query, sh, time.Now().Unix())
	return err
}

func (s *Store) ListViews(ctx context.Context, userID, resource string) ([]SavedView, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, resource, name, query, shared, created_at FROM views WHERE resource = ? AND (user_id = ? OR shared = 1) ORDER BY created_at DESC`, resource, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SavedView
	for rows.Next() {
		var v SavedView
		var sh int
		var at int64
		if err := rows.Scan(&v.ID, &v.UserID, &v.Resource, &v.Name, &v.Query, &sh, &at); err != nil {
			return nil, err
		}
		v.Shared = sh == 1
		v.CreatedAt = time.Unix(at, 0).UTC()
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) DeleteView(ctx context.Context, id, userID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM views WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

// UploadMeta tracks uploaded media files.
type UploadMeta struct {
	Digest     string    `json:"digest"`
	Name       string    `json:"name"`
	MIME       string    `json:"mime"`
	Image      bool      `json:"image"`
	Size       int       `json:"size"`
	UploadedBy string    `json:"uploadedBy"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (s *Store) PutUploadMeta(ctx context.Context, u UploadMeta) error {
	img := 0
	if u.Image {
		img = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO uploads (digest, name, mime, image, size, uploaded_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.Digest, u.Name, u.MIME, img, u.Size, u.UploadedBy, time.Now().Unix())
	return err
}

func (s *Store) ListUploads(ctx context.Context) ([]UploadMeta, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT digest, name, mime, image, size, uploaded_by, created_at FROM uploads ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UploadMeta
	for rows.Next() {
		var u UploadMeta
		var img int
		var at int64
		if err := rows.Scan(&u.Digest, &u.Name, &u.MIME, &img, &u.Size, &u.UploadedBy, &at); err != nil {
			return nil, err
		}
		u.Image = img == 1
		u.CreatedAt = time.Unix(at, 0).UTC()
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) DeleteUploadMeta(ctx context.Context, digest string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM uploads WHERE digest = ?`, digest)
	return err
}

// Notification is an in-panel user notification.
type Notification struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"userId"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	URL       string    `json:"url,omitempty"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) AddNotification(ctx context.Context, userID, title, body, url string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO notifications (user_id, title, body, url, read_at, created_at) VALUES (?, ?, ?, ?, 0, ?)`,
		userID, title, body, url, time.Now().Unix())
	return err
}

func (s *Store) ListNotifications(ctx context.Context, userID string, limit int) ([]Notification, int, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, title, body, url, read_at, created_at FROM notifications WHERE user_id = ? OR user_id = '*' ORDER BY id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Notification
	for rows.Next() {
		var n Notification
		var readAt, at int64
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Body, &n.URL, &readAt, &at); err != nil {
			return nil, 0, err
		}
		n.Read = readAt > 0
		n.CreatedAt = time.Unix(at, 0).UTC()
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, err
	}
	rows.Close()
	// Count all unread notifications, including those beyond the returned list.
	var unread int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notifications WHERE (user_id = ? OR user_id = '*') AND read_at = 0`, userID).Scan(&unread); err != nil {
		return nil, 0, err
	}
	return out, unread, rows.Err()
}

func (s *Store) MarkNotificationRead(ctx context.Context, id int64, userID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE notifications SET read_at = ? WHERE id = ? AND (user_id = ? OR user_id = '*')`, time.Now().Unix(), id, userID)
	return err
}

func (s *Store) MarkAllNotificationsRead(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE notifications SET read_at = ? WHERE read_at = 0 AND (user_id = ? OR user_id = '*')`, time.Now().Unix(), userID)
	return err
}

// Profile holds user profile settings.
type Profile struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Locale      string `json:"locale"`
	Timezone    string `json:"timezone"`
}

func (s *Store) GetProfile(ctx context.Context, username string) (Profile, error) {
	var p Profile
	err := s.db.QueryRowContext(ctx, `SELECT username, display_name, email, locale, timezone FROM profiles WHERE username = ?`, username).
		Scan(&p.Username, &p.DisplayName, &p.Email, &p.Locale, &p.Timezone)
	if errors.Is(err, sql.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	return p, err
}

func (s *Store) PutProfile(ctx context.Context, p Profile) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO profiles (username, display_name, email, locale, timezone, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		p.Username, p.DisplayName, p.Email, p.Locale, p.Timezone, time.Now().Unix())
	return err
}
