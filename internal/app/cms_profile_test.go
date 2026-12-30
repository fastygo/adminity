//go:build cms

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCMSProfileInstallsSiteWithTaxonomyPublishAndDraftPreview(t *testing.T) {
	if BuildProfile != "cms" {
		t.Fatalf("profile %s", BuildProfile)
	}
	t.Setenv("ADMINITY_DATA", t.TempDir())
	t.Setenv("ADMINITY_ENV", "dev")
	t.Setenv("ADMINITY_DEMO", "1")
	ctx := context.Background()
	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if !rt.Svc.IsMounted("site", "cms") {
		t.Fatal("cms is not mounted on site")
	}

	h := rt.Panel.Handler()

	// Unauthenticated draft preview is rejected with 401
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/api/modules/cms/site/preview/release-notes", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated preview: %d", rec.Code)
	}

	// Sign in as admin
	loginReq := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", strings.NewReader(`{"username":"admin","password":"admin@123"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, loginReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	var me map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &me)
	csrf, _ := me["csrf"].(string)
	cookie := rec.Result().Cookies()[0]

	do := func(method, path string, body any) (*httptest.ResponseRecorder, map[string]any) {
		var buf *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			buf = bytes.NewReader(b)
		} else {
			buf = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, buf)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.AddCookie(cookie)
		req.Header.Set("X-CSRF-Token", csrf)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w, out
	}

	// Authenticated draft preview succeeds
	w, preview := do(http.MethodGet, "/admin/api/modules/cms/site/preview/release-notes", nil)
	if w.Code != http.StatusOK || preview["draft"] != true || !strings.Contains(preview["html"].(string), "Release notes") {
		t.Fatalf("draft preview: %d %v", w.Code, preview)
	}

	// Publish draft page via CMS action
	w, pub := do(http.MethodPost, "/admin/api/modules/cms/site/publish", map[string]any{"recordId": "release-notes"})
	if w.Code != http.StatusOK {
		t.Fatalf("publish: %d %v", w.Code, pub)
	}

	// Preview now reports draft=false
	w, preview = do(http.MethodGet, "/admin/api/modules/cms/site/preview/release-notes", nil)
	if w.Code != http.StatusOK || preview["draft"] != false {
		t.Fatalf("published preview: %d %v", w.Code, preview)
	}

	// Taxonomy cycle rejection on site/categories (docs -> guides -> docs)
	_, docsRec := do(http.MethodGet, "/admin/api/resources/site/categories/records/docs", nil)
	ver := docsRec["record"].(map[string]any)["version"].(float64)
	w, _ = do(http.MethodPatch, "/admin/api/resources/site/categories/records/docs", map[string]any{"version": ver, "data": map[string]any{"parent": "guides"}})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on taxonomy cycle, got %d", w.Code)
	}
}
