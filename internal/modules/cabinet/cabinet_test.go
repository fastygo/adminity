package cabinet_test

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

	"github.com/fastygo/adminity/internal/modules/cabinet"
)

type testClient struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	csrf   string
}

func login(t *testing.T, h http.Handler, username, password string) *testClient {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", username, w.Code, w.Body.String())
	}
	c := &testClient{t: t, h: h}
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "laravel_session" {
			c.cookie = ck
		}
	}
	meW, me := c.do(http.MethodGet, "/admin/api/auth/me", nil)
	if meW.Code != http.StatusOK {
		t.Fatalf("me %s: %d", username, meW.Code)
	}
	c.csrf, _ = me["csrf"].(string)
	return c
}

func (c *testClient) do(method, path string, body []byte) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func TestCabinetEntityMatchesDesignFile(t *testing.T) {
	designBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "design", "modules", "cabinet", "entity.json"))
	if err != nil {
		t.Fatalf("read design entity.json: %v", err)
	}
	if string(cabinet.EntityModel()) != string(designBytes) {
		t.Fatal("internal/modules/cabinet/entity.json differs from design/modules/cabinet/entity.json")
	}
}

func TestCabinetInstallNoDemoSeedsZeroRecords(t *testing.T) {
	ctx := context.Background()
	dev, demo := false, false
	cfg := cabinet.Config(nil)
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
	for _, col := range []string{"clients", "tickets", "messages"} {
		recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "cabinet", col)
		if err != nil {
			t.Fatalf("list %s: %v", col, err)
		}
		if len(recs) != 0 {
			t.Fatalf("expected 0 demo %s when demo=false, got %d", col, len(recs))
		}
	}
}

func TestCabinetClientRBACIsolation(t *testing.T) {
	ctx := context.Background()
	dev, demo := false, false
	cfg := cabinet.Config(nil)
	cfg.DataDir = t.TempDir()
	cfg.Dev = &dev
	cfg.Demo = &demo
	// Seed demo explicitly via Install(..., true).
	if err := appkit.Install(ctx, cfg, true); err != nil {
		t.Fatalf("install demo: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()

	for _, u := range []struct{ email, user, pass, role string }{
		{"admin@cabinet.test", "admin", "AdminPass!1", "admin"},
		{"alice@acme.test", "alice", "AlicePass!1", "client"},
		{"bob@nordic.test", "bob", "BobPass!1", "client"},
	} {
		if _, err := rt.Users.UpsertUser(ctx, u.email, u.user, u.role, u.pass); err != nil {
			t.Fatalf("upsert %s: %v", u.user, err)
		}
		if err := rt.Meta.PutUser(ctx, u.user, u.user, u.role); err != nil {
			t.Fatalf("meta user %s: %v", u.user, err)
		}
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}

	admin := login(t, h, "admin", "AdminPass!1")
	alice := login(t, h, "alice", "AlicePass!1")
	bob := login(t, h, "bob", "BobPass!1")

	// Admin sees all 3 tickets.
	if w, _ := admin.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records", nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "tkt-101") || !strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("admin list tickets: %d %s", w.Code, w.Body.String())
	}

	// Alice sees only her own tickets (tkt-101, tkt-102) and NOT Bob's (tkt-103).
	if w, _ := alice.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records", nil); w.Code != http.StatusOK {
		t.Fatalf("alice list tickets: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "tkt-101") || strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("alice ticket list leaked bob's ticket or missed hers: %s", w.Body.String())
	}

	// Alice CANNOT read or update Bob's ticket directly.
	if w, _ := alice.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records/tkt-103", nil); w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
		t.Fatalf("alice GET bob ticket: want 403/404, got %d %s", w.Code, w.Body.String())
	}
	if w, _ := alice.do(http.MethodPatch, "/admin/api/resources/cabinet/tickets/records/tkt-103", []byte(`{"data":{"status":"closed"}}`)); w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
		t.Fatalf("alice PATCH bob ticket: want 403/404, got %d %s", w.Code, w.Body.String())
	}

	// Alice CANNOT see internal agent notes (msg-2) or Bob's messages (msg-3).
	if w, _ := alice.do(http.MethodGet, "/admin/api/resources/cabinet/messages/records", nil); w.Code != http.StatusOK {
		t.Fatalf("alice list messages: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "msg-1") || strings.Contains(w.Body.String(), "msg-2") || strings.Contains(w.Body.String(), "msg-3") {
		t.Fatalf("alice message list leaked internal or foreign message: %s", w.Body.String())
	}

	// Bob sees only his ticket (tkt-103), not Alice's (tkt-101).
	if w, _ := bob.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records", nil); w.Code != http.StatusOK {
		t.Fatalf("bob list tickets: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "tkt-103") || strings.Contains(w.Body.String(), "tkt-101") {
		t.Fatalf("bob ticket list leaked alice's ticket: %s", w.Body.String())
	}
}
