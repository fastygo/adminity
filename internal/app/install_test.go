package app

import (
	"bytes"
	"context"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fastygo/server/pkg/domain"
	"go.laravel.com/console"
)

func productionEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ADMINITY_DATA", t.TempDir())
	t.Setenv("ADMINITY_DSN", "")
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("APP_ENV", "")
	t.Setenv("ADMINITY_DEMO", "1")
	t.Setenv("ADMINITY_PATH", "/admin")
}

func TestInstallThenStartInProduction(t *testing.T) {
	productionEnv(t)
	ctx := context.Background()
	var output bytes.Buffer
	c := console.New(strings.NewReader(""), &output, &output)
	if err := (&install{}).Run(ctx, c); err != nil {
		t.Fatalf("install: %v", err)
	}
	if !strings.Contains(output.String(), "make-user") {
		t.Errorf("install output should explain adminity:make-user: %s", output.String())
	}

	// Every restart mounts the installed datasets without creating new data.
	for i := 0; i < 2; i++ {
		rt, err := Open(ctx, nil)
		if err != nil {
			t.Fatalf("production start %d: %v", i+1, err)
		}
		func() {
			defer rt.Close()
			for _, ds := range []string{"sales", "sales_eu"} {
				if !rt.Svc.IsMounted(ds, "crm") {
					t.Errorf("CRM is not mounted on %s", ds)
				}
			}
			req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", strings.NewReader("{\"username\":\"admin\",\"password\":\"admin@123\"}"))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = "127.0.0.1:12345"
			w := httptest.NewRecorder()
			testutil.Serve(appHandler(rt), w, req)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("production dev login should be rejected: got %d %s, want 401", w.Code, w.Body.String())
			}
		}()
	}
}

func TestPostgresMetaFollowsDSN(t *testing.T) {
	pg := os.Getenv("ADMINITY_TEST_POSTGRES_DSN")
	if pg == "" {
		t.Skip("ADMINITY_TEST_POSTGRES_DSN is not set")
	}
	productionEnv(t)
	t.Setenv("ADMINITY_DSN", pg)
	ctx := context.Background()
	var output bytes.Buffer
	c := console.New(strings.NewReader(""), &output, &output)
	if err := (&install{}).Run(ctx, c); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer rt.Close()
	if rt.Meta.Dialect() != "postgres" {
		t.Fatalf("meta dialect = %q, want postgres", rt.Meta.Dialect())
	}
	if _, err := os.Stat(filepath.Join(DataDir(), "panel.db")); !os.IsNotExist(err) {
		t.Fatalf("panel.db should not be created for PostgreSQL: %v", err)
	}
}

func TestInstallProductionNoDemoSeedsZeroRecords(t *testing.T) {
	for _, demoVal := range []string{"0", ""} {
		t.Run("ADMINITY_DEMO="+demoVal, func(t *testing.T) {
			t.Setenv("ADMINITY_DATA", t.TempDir())
			t.Setenv("ADMINITY_DSN", "")
			t.Setenv("ADMINITY_ENV", "production")
			t.Setenv("APP_ENV", "")
			t.Setenv("ADMINITY_DEMO", demoVal)
			t.Setenv("ADMINITY_PATH", "/admin")

			ctx := context.Background()
			var output bytes.Buffer
			c := console.New(strings.NewReader(""), &output, &output)
			if err := (&install{}).Run(ctx, c); err != nil {
				t.Fatalf("install: %v", err)
			}
			rt, err := Open(ctx, nil)
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			defer rt.Close()
			if !rt.Svc.IsMounted("sales", "crm") {
				t.Fatal("CRM should be mounted on sales")
			}
			for _, col := range []string{"contacts", "deals"} {
				recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "sales", col)
				if err != nil {
					t.Fatalf("query %s: %v", col, err)
				}
				if len(recs) != 0 {
					t.Fatalf("expected 0 demo %s when ADMINITY_DEMO=%q, got %d", col, demoVal, len(recs))
				}
			}
		})
	}
}
