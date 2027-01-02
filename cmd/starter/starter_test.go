package main

import (
	"context"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fastygo/core/appkit"
)

func TestStarterAppBootAndEndpoints(t *testing.T) {
	ctx := context.Background()
	dev := false
	demo := false
	cfg := appkit.Config{
		AppName: "starter",
		Brand:   "Starter",
		DataDir: t.TempDir(),
		Dev:     &dev,
		Demo:    &demo,
		Modules: nil,
	}
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()

	if _, err := rt.Users.UpsertUser(ctx, "admin@starter.test", "admin", "admin", "StarterPass!1"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := rt.Meta.PutUser(ctx, "admin", "Admin", "admin"); err != nil {
		t.Fatalf("meta user: %v", err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", strings.NewReader(`{"username":"admin","password":"StarterPass!1"}`))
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
	for _, path := range []string{"/admin/api/auth/me", "/admin/api/roles", "/admin/api/settings", "/admin/api/uploads", "/admin/api/plugins/backups"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.AddCookie(ck)
		rw := httptest.NewRecorder()
		testutil.Serve(h, rw, r)
		if rw.Code != http.StatusOK {
			t.Fatalf("GET %s: want 200, got %d %s", path, rw.Code, rw.Body.String())
		}
	}
}
