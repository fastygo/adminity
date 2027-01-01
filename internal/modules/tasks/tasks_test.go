package tasks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/server/pkg/domain"

	"github.com/fastygo/adminity/internal/modules/tasks"
)

func TestTasksEntityMatchesDesignFile(t *testing.T) {
	designBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "design", "modules", "tasks", "entity.json"))
	if err != nil {
		t.Fatalf("read design entity.json: %v", err)
	}
	if string(tasks.EntityModel()) != string(designBytes) {
		t.Fatal("internal/modules/tasks/entity.json differs from design/modules/tasks/entity.json")
	}
}

func TestTasksInstallNoDemoSeedsZeroRecords(t *testing.T) {
	ctx := context.Background()
	dev, demo := false, false
	cfg := tasks.Config(nil)
	cfg.DataDir = t.TempDir()
	cfg.Dev = &dev
	cfg.Demo = &demo
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()
	for _, col := range []string{"projects", "tasks", "comments"} {
		recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "projects", col)
		if err != nil {
			t.Fatalf("list %s: %v", col, err)
		}
		if len(recs) != 0 {
			t.Fatalf("expected 0 demo %s when demo=false, got %d", col, len(recs))
		}
	}
}

func TestTasksDemoAndCRUD(t *testing.T) {
	ctx := context.Background()
	dev, demo := false, false
	cfg := tasks.Config(nil)
	cfg.DataDir = t.TempDir()
	cfg.Dev = &dev
	cfg.Demo = &demo
	if err := appkit.Install(ctx, cfg, true); err != nil {
		t.Fatalf("install demo: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()
	if _, err := rt.Users.UpsertUser(ctx, "admin@tasks.test", "admin", "admin", "TasksPass!1"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := rt.Meta.PutUser(ctx, "admin", "Admin", "admin"); err != nil {
		t.Fatalf("meta user: %v", err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}

	// Sign in.
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", strings.NewReader(`{"username":"admin","password":"TasksPass!1"}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	var ck *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "laravel_session" {
			ck = c
		}
	}
	meReq := httptest.NewRequest(http.MethodGet, "/admin/api/auth/me", nil)
	meReq.AddCookie(ck)
	meW := httptest.NewRecorder()
	h.ServeHTTP(meW, meReq)
	var me map[string]any
	_ = json.Unmarshal(meW.Body.Bytes(), &me)
	csrf, _ := me["csrf"].(string)

	// Create a project and a task via REST API.
	pReq := httptest.NewRequest(http.MethodPost, "/admin/api/resources/projects/projects/records", bytes.NewReader([]byte(`{"data":{"name":"Release 2.0","key":"REL","status":"active","lead":"elena","dueDate":"2027-06-01"}}`)))
	pReq.Header.Set("Content-Type", "application/json")
	pReq.Header.Set("X-CSRF-Token", csrf)
	pReq.AddCookie(ck)
	pW := httptest.NewRecorder()
	h.ServeHTTP(pW, pReq)
	if pW.Code != http.StatusCreated {
		t.Fatalf("create project: %d %s", pW.Code, pW.Body.String())
	}

	tReq := httptest.NewRequest(http.MethodPost, "/admin/api/resources/projects/tasks/records", bytes.NewReader([]byte(`{"data":{"title":"Ship stage 3","projectId":"prj-core","status":"in_progress","priority":"high","assignee":"elena","dueDate":"2027-02-15"}}`)))
	tReq.Header.Set("Content-Type", "application/json")
	tReq.Header.Set("X-CSRF-Token", csrf)
	tReq.AddCookie(ck)
	tW := httptest.NewRecorder()
	h.ServeHTTP(tW, tReq)
	if tW.Code != http.StatusCreated {
		t.Fatalf("create task: %d %s", tW.Code, tW.Body.String())
	}
}
