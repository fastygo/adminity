package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/fastygo/adminity/internal/testutil"
	"github.com/fastygo/core/appkit"
	_ "modernc.org/sqlite"
)

func TestDisasterRestoreClearsSessionsAndRememberTokens(t *testing.T) {
	srcDir := t.TempDir()
	t.Setenv("ADMINITY_DATA", srcDir)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")
	ctx := context.Background()
	if err := appkit.Install(ctx, AppConfig(nil), false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := rt.Users.UpsertUser(ctx, "ops@example.test", "ops", "admin", "DisasterPass#2027"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Meta.PutUser(ctx, "ops", "Ops Admin", "admin"); err != nil {
		t.Fatal(err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"username": "ops", "password": "DisasterPass#2027", "remember": true})
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	testutil.Serve(h, rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	var remember *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "remember_web" && c.Value != "" {
			remember = c
		}
	}
	if remember == nil {
		t.Fatal("login did not issue a remember cookie")
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}

	authPath := filepath.Join(srcDir, "auth.db")
	db, err := sql.Open("sqlite", authPath)
	if err != nil {
		t.Fatal(err)
	}
	var token sql.NullString
	if err := db.QueryRow("SELECT remember_token FROM users WHERE name = 'ops'").Scan(&token); err != nil {
		t.Fatal(err)
	}
	if !token.Valid || token.String == "" {
		t.Fatal("expected remember_token before backup")
	}
	var sessions int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions == 0 {
		t.Fatal("expected a session row before backup")
	}
	_ = db.Close()

	archive := filepath.Join(t.TempDir(), "remember.tar.gz")
	if _, err := CreateDisasterBackup(ctx, DisasterBackupOptions{DataDir: srcDir, OutputPath: archive, IncludeAppKey: true}); err != nil {
		t.Fatalf("backup: %v", err)
	}

	target := t.TempDir()
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{InputPath: archive, TargetDir: target}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	restored := filepath.Join(target, "auth.db")
	db, err = sql.Open("sqlite", restored)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var restoredToken sql.NullString
	if err := db.QueryRow("SELECT remember_token FROM users WHERE name = 'ops'").Scan(&restoredToken); err != nil {
		t.Fatal(err)
	}
	if restoredToken.Valid {
		t.Fatalf("remember_token = %q, want NULL", restoredToken.String)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 0 {
		t.Fatalf("sessions = %d, want 0", sessions)
	}

	t.Setenv("ADMINITY_DATA", target)
	rt2, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatalf("open restored: %v", err)
	}
	defer rt2.Close()
	h2, err := rt2.Handler()
	if err != nil {
		t.Fatal(err)
	}
	me := httptest.NewRequest(http.MethodGet, "/admin/api/auth/me", nil)
	me.AddCookie(remember)
	meRec := httptest.NewRecorder()
	testutil.Serve(h2, meRec, me)
	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("old remember cookie status = %d, want 401; body=%s", meRec.Code, meRec.Body.String())
	}
}
