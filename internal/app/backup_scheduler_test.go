package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
)

func TestBackupSchedulerAndRetention(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADMINITY_DATA", dir)
	t.Setenv("ADMINITY_ENV", "dev")
	t.Setenv("ADMINITY_DEMO", "0")
	t.Setenv("ADMINITY_BACKUP_SCHEDULE", "03:15")
	t.Setenv("ADMINITY_BACKUP_RETENTION_DAYS", "7")
	t.Setenv("ADMINITY_BACKUP_RETENTION_COUNT", "2")

	ctx := context.Background()
	cfg := AppConfig(nil)
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()

	if err := rt.StartJobs(ctx); err != nil {
		t.Fatalf("start jobs: %v", err)
	}

	// Verify GET /admin/api/plugins/backups reports the configured UTC schedule.
	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	// Authenticate as dev admin via panel test helper or HTTP login.
	loginBody := `{"username":"admin","password":"admin@123"}`
	rec := httptest.NewRecorder()
	loginPost := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login",
		strings.NewReader(loginBody))
	loginPost.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, loginPost)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()

	listReq := httptest.NewRequest(http.MethodGet, "/admin/api/plugins/backups", nil)
	for _, c := range cookies {
		listReq.AddCookie(c)
	}
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list backups status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	var payload struct {
		Schedule string `json:"schedule"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode backups: %v", err)
	}
	if payload.Schedule != "03:15" {
		t.Fatalf("expected schedule 03:15, got %q", payload.Schedule)
	}

	// Seed 4 backups with varying ages and verify retentionDays=7 + retentionCount=2 keeps only the newest 2.
	now := time.Now().UTC()
	bkDir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(bkDir, 0o750); err != nil {
		t.Fatalf("mkdir backups: %v", err)
	}
	entries := []meta.Backup{
		{TenantID: meta.DefaultTenant, Name: "bk-old-10d.json", CreatedAt: now.AddDate(0, 0, -10), Size: 10, Kind: "scheduled"},
		{TenantID: meta.DefaultTenant, Name: "bk-mid-3d.json", CreatedAt: now.AddDate(0, 0, -3), Size: 10, Kind: "scheduled"},
		{TenantID: meta.DefaultTenant, Name: "bk-new-2d.json", CreatedAt: now.AddDate(0, 0, -2), Size: 10, Kind: "scheduled"},
		{TenantID: meta.DefaultTenant, Name: "bk-new-1d.json", CreatedAt: now.AddDate(0, 0, -1), Size: 10, Kind: "scheduled"},
	}
	for _, b := range entries {
		if err := rt.Meta.PutBackup(ctx, b); err != nil {
			t.Fatalf("put backup %s: %v", b.Name, err)
		}
		if err := os.WriteFile(filepath.Join(bkDir, b.Name), []byte("{}"), 0o640); err != nil {
			t.Fatalf("write backup file %s: %v", b.Name, err)
		}
	}

	removed, err := PruneBackups(ctx, rt.Meta, dir, meta.DefaultTenant, now, 7, 2)
	if err != nil {
		t.Fatalf("prune backups: %v", err)
	}
	if removed != 2 {
		t.Fatalf("expected 2 backups pruned, got %d", removed)
	}
	remaining, err := rt.Meta.Backups(ctx, meta.DefaultTenant)
	if err != nil {
		t.Fatalf("list remaining backups: %v", err)
	}
	if len(remaining) != 2 {
		t.Fatalf("expected 2 remaining backups, got %d", len(remaining))
	}
	if _, err := os.Stat(filepath.Join(bkDir, "bk-old-10d.json")); !os.IsNotExist(err) {
		t.Fatalf("expected expired file bk-old-10d.json to be deleted")
	}
	if _, err := os.Stat(filepath.Join(bkDir, "bk-mid-3d.json")); !os.IsNotExist(err) {
		t.Fatalf("expected excess file bk-mid-3d.json to be deleted")
	}
}
