package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fastygo/core/appkit"

	"github.com/fastygo/adminity/internal/app"
	"github.com/fastygo/adminity/internal/modules/cabinet"
)

func TestSalesAndSupportCoexistInOneProcess(t *testing.T) {
	// 1. ValidateModules accepts Sales (CRM) + Support (cabinet) together and rejects duplicates.
	combined := []appkit.Module{app.CRMModule(), cabinet.Module()}
	if err := appkit.ValidateModules(combined); err != nil {
		t.Fatalf("ValidateModules(sales+support) failed: %v", err)
	}
	if err := appkit.ValidateModules([]appkit.Module{app.CRMModule(), app.CRMModule()}); err == nil {
		t.Fatalf("expected ValidateModules to reject duplicate module")
	}

	// 2. Boot BOTH modules in one appkit Runtime / HTTP handler.
	ctx := context.Background()
	dev, demo := false, false
	cfg := appkit.Config{
		AppName: "combined",
		Brand:   "Sales & Support",
		Version: "0.1.0-test",
		DataDir: t.TempDir(),
		Dev:     &dev,
		Demo:    &demo,
		Modules: combined,
	}
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install combined: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open combined: %v", err)
	}
	defer rt.Close()

	for _, u := range []struct{ email, user, pass, role string }{
		{"admin@combo.test", "admin", "ComboPass!1", "admin"},
		{"alice@acme.test", "alice", "AlicePass!1", "client"},
	} {
		if _, err := rt.Users.UpsertUser(ctx, u.email, u.user, u.role, u.pass); err != nil {
			t.Fatalf("upsert %s: %v", u.user, err)
		}
		if err := rt.Meta.PutUser(ctx, u.user, u.user, u.role); err != nil {
			t.Fatalf("meta %s: %v", u.user, err)
		}
	}

	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}

	loginAs := func(user, pass string) ([]*http.Cookie, string) {
		body, _ := json.Marshal(map[string]string{"username": user, "password": pass})
		req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		testutil.Serve(h, w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("login %s: %d %s", user, w.Code, w.Body.String())
		}
		cookies := w.Result().Cookies()
		meReq := httptest.NewRequest(http.MethodGet, "/admin/api/auth/me", nil)
		for _, c := range cookies {
			meReq.AddCookie(c)
		}
		meW := httptest.NewRecorder()
		testutil.Serve(h, meW, meReq)
		var me struct {
			CSRF string `json:"csrf"`
		}
		_ = json.Unmarshal(meW.Body.Bytes(), &me)
		return cookies, me.CSRF
	}

	call := func(cookies []*http.Cookie, csrf, method, path string, payload any) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			body, _ = json.Marshal(payload)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		for _, c := range cookies {
			req.AddCookie(c)
		}
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		testutil.Serve(h, w, req)
		return w
	}

	adminCookies, adminCSRF := loginAs("admin", "ComboPass!1")
	aliceCookies, aliceCSRF := loginAs("alice", "AlicePass!1")

	// Contract exposes both sales and cabinet resources and dashboards.
	cW := call(adminCookies, "", http.MethodGet, "/admin/api/contract", nil)
	if cW.Code != http.StatusOK || !strings.Contains(cW.Body.String(), `"dataset": "sales"`) || !strings.Contains(cW.Body.String(), `"dataset": "cabinet"`) {
		t.Fatalf("combined contract missing resources: %d %s", cW.Code, cW.Body.String())
	}

	// Admin creates a CRM deal and runs a CRM module route action.
	dW := call(adminCookies, adminCSRF, http.MethodPost, "/admin/api/resources/sales/deals/records", map[string]any{
		"data": map[string]any{"title": "Combo Deal", "amount": 12000, "currency": "USD", "lastActivityAt": "2027-01-01T12:00:00Z"},
	})
	if dW.Code != http.StatusCreated && dW.Code != http.StatusOK {
		t.Fatalf("create sales deal: %d %s", dW.Code, dW.Body.String())
	}

	// Support client creates a ticket in cabinet and is denied access to sales deals.
	tW := call(aliceCookies, aliceCSRF, http.MethodPost, "/admin/api/resources/cabinet/tickets/records", map[string]any{
		"data": map[string]any{"subject": "Need onboarding", "status": "open", "priority": "normal", "ownerUser": "alice", "group": "north"},
	})
	if tW.Code != http.StatusCreated && tW.Code != http.StatusOK {
		t.Fatalf("alice create support ticket: %d %s", tW.Code, tW.Body.String())
	}
	if sW := call(aliceCookies, "", http.MethodGet, "/admin/api/resources/sales/deals/records", nil); sW.Code != http.StatusForbidden {
		t.Fatalf("support client must NOT read sales deals, got %d", sW.Code)
	}
}
