package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/server/pkg/domain"

	"github.com/fastygo/core/meta"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type apiClient struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	csrf   string
}

func (c *apiClient) login() {
	c.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", strings.NewReader(`{"username":"admin","password":"admin@123"}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	testutil.Serve(c.h, w, req)
	if w.Code != http.StatusOK {
		c.t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "laravel_session" {
			c.cookie = ck
		}
	}
	_, me := c.do(http.MethodGet, "/admin/api/auth/me", nil)
	c.csrf, _ = me["csrf"].(string)
}

func (c *apiClient) do(method, path string, body []byte) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	w := httptest.NewRecorder()
	testutil.Serve(c.h, w, req)
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "laravel_session" && ck.Value != "" {
			c.cookie = ck
		}
	}
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func devEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("ADMINITY_DATA", dir)
	t.Setenv("ADMINITY_DSN", "")
	t.Setenv("ADMINITY_META_DSN", "")
	t.Setenv("ADMINITY_ENV", "dev")
	t.Setenv("APP_ENV", "")
	t.Setenv("ADMINITY_DEMO", "1")
	t.Setenv("ADMINITY_PATH", "/admin")
	return dir
}

func TestLegacyFileUploadsAreMigratedToMedia(t *testing.T) {
	dir := devEnv(t)
	ctx := context.Background()

	// Simulate an installation made before the switch: a file in <data>/uploads and a meta uploads row.
	rt, err := OpenStores(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("legacy upload content\n")
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	if err := os.MkdirAll(filepath.Join(dir, "uploads"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "uploads", digest), data, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := rt.Meta.PutUploadMeta(ctx, meta.UploadMeta{TenantID: "default", Digest: digest, Name: "legacy.txt", MIME: "text/plain; charset=utf-8", Size: len(data), UploadedBy: "admin"}); err != nil {
		t.Fatal(err)
	}
	rt.Close()

	for i := 0; i < 2; i++ {
		rt, err := Open(ctx, nil)
		if err != nil {
			t.Fatalf("start %d: %v", i+1, err)
		}
		recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "panel-media", "media")
		if err != nil || len(recs) != 1 {
			t.Fatalf("start %d: media records = %d, %v", i+1, len(recs), err)
		}
		if recs[0].Data["filename"] != "legacy.txt" || recs[0].Data["digest"] != digest {
			t.Fatalf("media record = %v", recs[0].Data)
		}
		c := &apiClient{t: t, h: appHandler(rt)}
		c.login()
		w, _ := c.do(http.MethodGet, "/admin/api/uploads/"+digest, nil)
		if w.Code != http.StatusOK || w.Body.String() != string(data) {
			t.Fatalf("download migrated upload: %d %q", w.Code, w.Body.String())
		}
		if rows, err := rt.Meta.AllUploads(ctx); err != nil || len(rows) != 1 {
			t.Fatalf("legacy uploads table should be kept: %d, %v", len(rows), err)
		}
		rt.Close()
	}
	if _, err := os.Stat(filepath.Join(dir, "uploads", digest)); err != nil {
		t.Fatalf("legacy file should be kept: %v", err)
	}
}

func TestCRMFieldPoliciesKeepWorkflowFieldsReadOnly(t *testing.T) {
	devEnv(t)
	rt, err := Open(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	c := &apiClient{t: t, h: appHandler(rt)}
	c.login()
	_, out := c.do(http.MethodGet, "/admin/api/meta", nil)
	list, _ := out["resources"].([]any)
	seen := map[string]bool{}
	for _, r := range list {
		rm := r.(map[string]any)
		if rm["dataset"] != "sales" {
			continue
		}
		switch rm["collection"] {
		case "deals":
			seen["deals"] = true
			for _, f := range rm["fields"].([]any) {
				fm := f.(map[string]any)
				name := fm["name"].(string)
				ro, _ := fm["readonly"].(bool)
				want := name == "stage" || name == "status" || name == "pipeline"
				if want && !ro {
					t.Errorf("deals.%s should be read-only", name)
				}
			}
		case "audit_log":
			seen["audit_log"] = true
			if rm["readonly"] != true {
				t.Errorf("audit_log should be read-only: %v", rm["readonly"])
			}
		}
	}
	if !seen["deals"] || !seen["audit_log"] {
		t.Fatalf("sales resources not found: %v", seen)
	}
}

// TestLegacyPostgresPrefixRename opens a PostgreSQL schema whose panel tables were created by
// Adminity d60db30 (adminity_panel_ prefix) and checks that the switch to core renames them to panel_
// and keeps their rows.
func TestLegacyPostgresPrefixRename(t *testing.T) {
	base := os.Getenv("ADMINITY_TEST_POSTGRES_DSN")
	if base == "" {
		t.Skip("ADMINITY_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("legacy_%d", time.Now().UnixNano())
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		admin.Close()
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	dsn := u.String()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ddl, err := os.ReadFile(filepath.Join("testdata", "legacy_adminity_panel.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(ddl)); err != nil {
		t.Fatalf("create legacy tables: %v", err)
	}
	for _, s := range []string{
		`INSERT INTO adminity_panel_users (username, name, role) VALUES ('legacy-user', 'Legacy User', 'editor')`,
		`INSERT INTO adminity_panel_uploads (tenant_id, digest, name, mime, image, size, uploaded_by, created_at) VALUES ('default', 'abc', 'old.txt', 'text/plain', 0, 3, 'admin', 1)`,
		`INSERT INTO adminity_panel_roles (name, label, grants) VALUES ('legacy-role', 'Legacy', '{}')`,
	} {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}

	devEnv(t)
	t.Setenv("ADMINITY_DSN", dsn)
	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatalf("start on legacy database: %v", err)
	}
	defer rt.Close()

	var legacy, current int
	if err := db.QueryRow(`SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename LIKE 'adminity\_panel\_%'`).Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename LIKE 'panel\_%'`).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if legacy != 0 || current < 12 {
		t.Fatalf("legacy tables = %d, panel_ tables = %d; want 0 and >= 12", legacy, current)
	}
	if role, err := rt.Meta.UserRole(ctx, "legacy-user"); err != nil || role != "editor" {
		t.Fatalf("legacy user role = %q, %v", role, err)
	}
	rows, err := rt.Meta.AllUploads(ctx)
	if err != nil || len(rows) != 1 || rows[0].Name != "old.txt" {
		t.Fatalf("legacy upload rows = %+v, %v", rows, err)
	}
	roles, err := rt.Meta.Roles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range roles {
		if r.Name == "legacy-role" {
			found = true
		}
	}
	if !found {
		t.Fatalf("legacy role lost: %+v", roles)
	}
}
