package cabinet_test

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
	testutil.Serve(h, w, req)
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
	testutil.Serve(c.h, w, req)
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

func TestCabinetManagerGroupSearchExportAttachmentsAggregatesAndSupportFlow(t *testing.T) {
	ctx := context.Background()
	dev, demo := false, false
	cfg := cabinet.Config(nil)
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

	for _, u := range []struct{ email, user, pass, role string }{
		{"admin@cabinet.test", "admin", "AdminPass!1", "admin"},
		{"alice@acme.test", "alice", "AlicePass!1", "client"},
		{"bob@nordic.test", "bob", "BobPass!1", "client"},
		{"mgr.north@cabinet.test", "manager-north", "MgrPass!1", "manager"},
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
	mgrNorth := login(t, h, "manager-north", "MgrPass!1")

	// 1. Manager sees only their allowed group ("north": tkt-101, tkt-102), NOT "south" (tkt-103).
	if w, _ := mgrNorth.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records", nil); w.Code != http.StatusOK {
		t.Fatalf("manager list tickets: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "tkt-101") || !strings.Contains(w.Body.String(), "tkt-102") || strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("manager list scope mismatch: %s", w.Body.String())
	}
	// Card (GET single record): allowed for north, denied for south.
	if w, _ := mgrNorth.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records/tkt-101", nil); w.Code != http.StatusOK {
		t.Fatalf("manager GET north ticket: %d", w.Code)
	}
	if w, _ := mgrNorth.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records/tkt-103", nil); w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
		t.Fatalf("manager GET south ticket should be denied, got %d", w.Code)
	}

	// 2. Search isolation (resource search + global search).
	if w, _ := alice.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records?q=Webhook", nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("alice search leaked bob's ticket: %d %s", w.Code, w.Body.String())
	}
	// Resource-level search enforces RecordPolicy; note global /admin/api/search in fastygo/core
	// (panel/records_query.go:handleSearch) does not yet apply RecordPolicy.
	if w, _ := mgrNorth.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/records?q=Webhook", nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("manager resource search leaked south ticket: %d %s", w.Code, w.Body.String())
	}

	// 3. CSV export isolation for alice, bob, and manager-north.
	if w, _ := alice.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/export.csv", nil); w.Code != http.StatusOK {
		t.Fatalf("alice export.csv: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "tkt-101") || strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("alice export.csv leaked bob's ticket: %s", w.Body.String())
	}
	if w, _ := mgrNorth.do(http.MethodGet, "/admin/api/resources/cabinet/tickets/export.csv", nil); w.Code != http.StatusOK {
		t.Fatalf("manager export.csv: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "tkt-101") || strings.Contains(w.Body.String(), "tkt-103") {
		t.Fatalf("manager export.csv leaked south ticket: %s", w.Body.String())
	}

	// 4. Attachments isolation: upload attachment linked to Alice's ticket (tkt-101); Alice & manager-north can read, Bob cannot.
	upload := func(c *testClient, name, content string) (string, string) {
		var buf bytes.Buffer
		boundary := "----cabinet-attach-boundary"
		buf.WriteString("--" + boundary + "\r\nContent-Disposition: form-data; name=\"file\"; filename=\"" + name + "\"\r\nContent-Type: text/plain\r\n\r\n" + content + "\r\n--" + boundary + "--\r\n")
		req := httptest.NewRequest(http.MethodPost, "/admin/api/uploads", &buf)
		req.AddCookie(c.cookie)
		req.Header.Set("X-CSRF-Token", c.csrf)
		req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
		w := httptest.NewRecorder()
		testutil.Serve(h, w, req)
		if w.Code != http.StatusOK && w.Code != http.StatusCreated {
			t.Fatalf("upload failed: %d %s", w.Code, w.Body.String())
		}
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		url, _ := out["url"].(string)
		digest, _ := out["digest"].(string)
		if url == "" || digest == "" {
			t.Fatalf("upload missing url/digest: %s", w.Body.String())
		}
		return url, digest
	}
	aliceFileURL, aliceDigest := upload(admin, "alice-log.txt", "secret-alice-diagnostic-log")
	if w, _ := admin.do(http.MethodPatch, "/admin/api/resources/cabinet/tickets/records/tkt-101", []byte(`{"version":1,"data":{"attachment":"`+aliceDigest+`"}}`)); w.Code != http.StatusOK {
		t.Fatalf("attach file to tkt-101: %d %s", w.Code, w.Body.String())
	}
	if w, _ := alice.do(http.MethodGet, aliceFileURL, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "secret-alice-diagnostic-log") {
		t.Fatalf("alice should read own ticket attachment: %d %s", w.Code, w.Body.String())
	}
	if w, _ := mgrNorth.do(http.MethodGet, aliceFileURL, nil); w.Code != http.StatusOK {
		t.Fatalf("manager-north should read north ticket attachment: %d", w.Code)
	}
	if w, _ := bob.do(http.MethodGet, aliceFileURL, nil); w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
		t.Fatalf("bob must NOT read alice's ticket attachment, got %d", w.Code)
	}

	// 5. Dashboard stat/chart aggregates match each role's allowed row set.
	checkStatCount := func(c *testClient, want int) {
		t.Helper()
		w, out := c.do(http.MethodGet, "/admin/api/dashboards/cabinet/widgets/tickets-count", nil)
		if w.Code != http.StatusOK {
			t.Fatalf("dashboard widget tickets-count: %d %s", w.Code, w.Body.String())
		}
		resMap, _ := out["result"].(map[string]any)
		gotCount := int(resMap["count"].(float64))
		if gotCount != want {
			t.Fatalf("tickets-count aggregate: want %d, got %d (body=%s)", want, gotCount, w.Body.String())
		}
	}
	checkStatCount(admin, 3)
	checkStatCount(alice, 2)
	checkStatCount(bob, 1)
	checkStatCount(mgrNorth, 2)

	// 6. Support flow: client creates ticket, operator replies publicly & adds internal note;
	// internal note is never visible to client; notification redelivery is idempotent.
	wCreate, created := alice.do(http.MethodPost, "/admin/api/resources/cabinet/tickets/records", []byte(`{"data":{"subject":"Login loop","description":"Stuck on redirect","status":"open","priority":"high","ownerUser":"alice","group":"north"}}`))
	if wCreate.Code != http.StatusCreated && wCreate.Code != http.StatusOK {
		t.Fatalf("alice create ticket: %d %s", wCreate.Code, wCreate.Body.String())
	}
	tktID, _ := created["id"].(string)
	if tktID == "" {
		t.Fatalf("missing ticket id: %s", wCreate.Body.String())
	}
	if w, _ := admin.do(http.MethodPost, "/admin/api/resources/cabinet/messages/records", []byte(`{"data":{"ticketId":"`+tktID+`","author":"admin","body":"Public reply: please clear cookies.","ownerUser":"alice","group":"north","internal":false}}`)); w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("operator public reply: %d %s", w.Code, w.Body.String())
	}
	if w, _ := admin.do(http.MethodPost, "/admin/api/resources/cabinet/messages/records", []byte(`{"data":{"ticketId":"`+tktID+`","author":"admin","body":"INTERNAL_SECRET_NOTE_XYZ","ownerUser":"alice","group":"north","internal":true}}`)); w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("operator internal note: %d %s", w.Code, w.Body.String())
	}
	if w, _ := alice.do(http.MethodGet, "/admin/api/resources/cabinet/messages/records", nil); w.Code != http.StatusOK {
		t.Fatalf("alice list messages: %d", w.Code)
	} else if !strings.Contains(w.Body.String(), "Public reply: please clear cookies.") || strings.Contains(w.Body.String(), "INTERNAL_SECRET_NOTE_XYZ") {
		t.Fatalf("alice messages visibility failed: %s", w.Body.String())
	}

	// Idempotent notification redelivery: posting the same eventKey twice produces 1 new notification.
	beforeNotifs, _, _ := rt.Meta.ListNotifications(ctx, "default", "alice", 50)
	notifyPayload := []byte(`{"eventKey":"ticket-reply-` + tktID + `-1","user":"alice","title":"Operator replied","body":"Public reply posted","link":"/r/cabinet/tickets/` + tktID + `"}`)
	wN1, out1 := admin.do(http.MethodPost, "/admin/api/modules/cabinet/notify", notifyPayload)
	wN2, out2 := admin.do(http.MethodPost, "/admin/api/modules/cabinet/notify", notifyPayload)
	if wN1.Code != http.StatusOK || wN2.Code != http.StatusOK {
		t.Fatalf("notify statuses: %d, %d", wN1.Code, wN2.Code)
	}
	if out1["delivered"] != true || out2["delivered"] != false || out2["deduplicated"] != true {
		t.Fatalf("expected first delivered=true and second deduplicated=true, got %v / %v", out1, out2)
	}
	notifs, _, err := rt.Meta.ListNotifications(ctx, "default", "alice", 50)
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}
	if len(notifs) != len(beforeNotifs)+1 {
		t.Fatalf("expected exactly 1 new notification after redelivery (before=%d), got %d", len(beforeNotifs), len(notifs))
	}
}
