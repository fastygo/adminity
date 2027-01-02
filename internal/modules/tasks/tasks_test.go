package tasks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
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
	testutil.Serve(h, w, req)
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
	testutil.Serve(h, meW, meReq)
	var me map[string]any
	_ = json.Unmarshal(meW.Body.Bytes(), &me)
	csrf, _ := me["csrf"].(string)

	// Create a project and a task via REST API.
	pReq := httptest.NewRequest(http.MethodPost, "/admin/api/resources/projects/projects/records", bytes.NewReader([]byte(`{"data":{"name":"Release 2.0","key":"REL","status":"active","lead":"elena","dueDate":"2027-06-01"}}`)))
	pReq.Header.Set("Content-Type", "application/json")
	pReq.Header.Set("X-CSRF-Token", csrf)
	pReq.AddCookie(ck)
	pW := httptest.NewRecorder()
	testutil.Serve(h, pW, pReq)
	if pW.Code != http.StatusCreated {
		t.Fatalf("create project: %d %s", pW.Code, pW.Body.String())
	}

	tReq := httptest.NewRequest(http.MethodPost, "/admin/api/resources/projects/tasks/records", bytes.NewReader([]byte(`{"data":{"title":"Ship stage 3","projectId":"prj-core","status":"in_progress","priority":"high","assignee":"elena","dueDate":"2027-02-15"}}`)))
	tReq.Header.Set("Content-Type", "application/json")
	tReq.Header.Set("X-CSRF-Token", csrf)
	tReq.AddCookie(ck)
	tW := httptest.NewRecorder()
	testutil.Serve(h, tW, tReq)
	if tW.Code != http.StatusCreated {
		t.Fatalf("create task: %d %s", tW.Code, tW.Body.String())
	}
}

func TestTasksMembersAssignmentStatusesAndTimezones(t *testing.T) {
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

	if _, err := rt.Users.UpsertUser(ctx, "lead@tasks.test", "lead", "admin", "TasksPass!1"); err != nil {
		t.Fatalf("upsert lead: %v", err)
	}
	if err := rt.Meta.PutUser(ctx, "lead", "Lead", "admin"); err != nil {
		t.Fatalf("meta lead: %v", err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}

	// Login via HTTP.
	loginBody, _ := json.Marshal(map[string]string{"username": "lead", "password": "TasksPass!1"})
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testutil.Serve(h, w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()

	do := func(method, path string, payload any, csrf string) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			body, _ = json.Marshal(payload)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		for _, c := range cookies {
			r.AddCookie(c)
		}
		if csrf != "" {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		if payload != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		testutil.Serve(h, rec, r)
		return rec
	}
	meRec := do(http.MethodGet, "/admin/api/auth/me", nil, "")
	var me struct {
		CSRF string `json:"csrf"`
	}
	_ = json.Unmarshal(meRec.Body.Bytes(), &me)

	// 1. Create project and project members across time zones.
	pRec := do(http.MethodPost, "/admin/api/resources/projects/projects/records", map[string]any{
		"data": map[string]any{"name": "Global Launch", "key": "GLB", "status": "active", "lead": "lead", "dueDate": "2027-06-01"},
	}, me.CSRF)
	if pRec.Code != http.StatusCreated && pRec.Code != http.StatusOK {
		t.Fatalf("create project: %d %s", pRec.Code, pRec.Body.String())
	}
	var proj struct{ ID string }
	_ = json.Unmarshal(pRec.Body.Bytes(), &proj)

	members := []struct {
		user, role, tz string
	}{
		{"elena", "owner", "Europe/Moscow"},
		{"sam", "contributor", "America/New_York"},
		{"kenji", "reviewer", "Asia/Tokyo"},
	}
	for _, m := range members {
		mRec := do(http.MethodPost, "/admin/api/resources/projects/members/records", map[string]any{
			"data": map[string]any{"projectId": proj.ID, "username": m.user, "role": m.role, "timezone": m.tz},
		}, me.CSRF)
		if mRec.Code != http.StatusCreated && mRec.Code != http.StatusOK {
			t.Fatalf("create member %s: %d %s", m.user, mRec.Code, mRec.Body.String())
		}
	}
	mList := do(http.MethodGet, "/admin/api/resources/projects/members/records", nil, "")
	if mList.Code != http.StatusOK || !strings.Contains(mList.Body.String(), "America/New_York") || !strings.Contains(mList.Body.String(), "Asia/Tokyo") {
		t.Fatalf("list members: %d %s", mList.Code, mList.Body.String())
	}

	// 2. Create task assigned to Sam, transition through statuses, and verify dueDate stays exact across time zones.
	const targetDue = "2027-03-15"
	tRec := do(http.MethodPost, "/admin/api/resources/projects/tasks/records", map[string]any{
		"data": map[string]any{
			"title":     "Cut release candidate",
			"projectId": proj.ID,
			"status":    "backlog",
			"priority":  "high",
			"assignee":  "sam",
			"dueDate":   targetDue,
		},
	}, me.CSRF)
	if tRec.Code != http.StatusCreated && tRec.Code != http.StatusOK {
		t.Fatalf("create task: %d %s", tRec.Code, tRec.Body.String())
	}
	var task struct {
		ID      string
		Version int64
	}
	_ = json.Unmarshal(tRec.Body.Bytes(), &task)
	for _, nextStatus := range []string{"todo", "in_progress", "review", "done"} {
		patch := do(http.MethodPatch, "/admin/api/resources/projects/tasks/records/"+task.ID, map[string]any{
			"version": task.Version,
			"data":    map[string]any{"status": nextStatus, "assignee": "kenji"},
		}, me.CSRF)
		if patch.Code != http.StatusOK {
			t.Fatalf("transition to %s: %d %s", nextStatus, patch.Code, patch.Body.String())
		}
		_ = json.Unmarshal(patch.Body.Bytes(), &task)
	}

	// Check dueDate under UTC, America/New_York, Europe/Moscow, and Asia/Tokyo profile timezones.
	for _, tz := range []string{"UTC", "America/New_York", "Europe/Moscow", "Asia/Tokyo"} {
		if err := rt.Meta.PutProfile(ctx, meta.Profile{Username: "lead", Timezone: tz}); err != nil {
			t.Fatalf("set profile tz %s: %v", tz, err)
		}
		got := do(http.MethodGet, "/admin/api/resources/projects/tasks/records/"+task.ID, nil, "")
		if got.Code != http.StatusOK {
			t.Fatalf("get task in %s: %d %s", tz, got.Code, got.Body.String())
		}
		var out struct {
			Record struct {
				Data map[string]any `json:"data"`
			} `json:"record"`
		}
		_ = json.Unmarshal(got.Body.Bytes(), &out)
		gotDue, _ := out.Record.Data["dueDate"].(string)
		if !strings.HasPrefix(gotDue, targetDue) {
			t.Fatalf("timezone %s drifted dueDate: want %s, got %q (body=%s)", tz, targetDue, gotDue, got.Body.String())
		}
		if out.Record.Data["status"] != "done" || out.Record.Data["assignee"] != "kenji" {
			t.Fatalf("unexpected task state in %s: %+v", tz, out.Record.Data)
		}
	}
}
