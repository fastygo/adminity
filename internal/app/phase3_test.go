//go:build !cms

package app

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

	"github.com/fastygo/server/pkg/domain"
)

func mcpCall(t *testing.T, h http.Handler, c *apiClient, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if c != nil && c.cookie != nil {
		req.AddCookie(c.cookie)
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func appHandler(rt *Runtime) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mcp" {
			rt.Panel.MCPHandler().ServeHTTP(w, r)
			return
		}
		rt.Panel.Handler().ServeHTTP(w, r)
	})
}

func TestCRMWorkflowRESTAndMCP(t *testing.T) {
	devEnv(t)
	ctx := context.Background()
	if _, err := OpenStores(ctx); err != nil {
		t.Fatal(err)
	}
	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	h := appHandler(rt)
	c := &apiClient{t: t, h: h}
	c.login()

	w, out := c.do(http.MethodPost, "/admin/api/modules/crm/sales/stage-transition", []byte(`{"recordId":"deal-01","toStage":"qualified"}`))
	if w.Code != http.StatusOK {
		t.Fatalf("stage transition: %d %s", w.Code, w.Body)
	}
	_ = out
	rec, err := rt.Svc.GetRecord(ctx, domain.OfflinePrincipal{}, "sales", "deals", "deal-01")
	if err != nil || rec.Data["stage"] != "qualified" {
		t.Fatalf("deal stage = %v, %v", rec.Data["stage"], err)
	}
	w, _ = c.do(http.MethodPost, "/admin/api/modules/crm/sales/stage-transition", []byte(`{"recordId":"deal-01","toStage":"new"}`))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid transition: %d %s, want 422", w.Code, w.Body)
	}
	w, _ = c.do(http.MethodPost, "/admin/api/modules/crm/sales/timeline", []byte(`{"recordId":"deal-01"}`))
	if w.Code != http.StatusOK {
		t.Fatalf("timeline: %d %s", w.Code, w.Body)
	}
	// Tenant isolation: the default tenant cannot run CRM actions on the other tenant's dataset.
	w, _ = c.do(http.MethodPost, "/admin/api/modules/crm/sales_eu/stale-scan", []byte(`{}`))
	if w.Code != http.StatusNotFound {
		t.Fatalf("other tenant dataset: %d %s, want 404", w.Code, w.Body)
	}

	w, _ = mcpCall(t, h, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated MCP: %d", w.Code)
	}
	w, out = mcpCall(t, h, c, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "crm.stage.transition") {
		t.Fatalf("tools/list lacks CRM tools: %d %s", w.Code, w.Body)
	}
	w, out = mcpCall(t, h, c, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"crm.stage.transition","arguments":{"datasetId":"sales","input":{"recordId":"deal-01","toStage":"proposal"}}}}`)
	if w.Code != http.StatusOK || out["error"] != nil {
		t.Fatalf("MCP stage transition: %d %s", w.Code, w.Body)
	}
	rec, _ = rt.Svc.GetRecord(ctx, domain.OfflinePrincipal{}, "sales", "deals", "deal-01")
	if rec.Data["stage"] != "proposal" {
		t.Fatalf("deal stage after MCP = %v", rec.Data["stage"])
	}
	w, out = mcpCall(t, h, c, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"crm.stale.scan","arguments":{"datasetId":"sales_eu","input":{}}}}`)
	if out["error"] == nil {
		t.Fatalf("MCP other tenant dataset should fail: %s", w.Body)
	}
}

func TestOpenAPIIncludesCRMRoutesAndMatchesSnapshot(t *testing.T) {
	devEnv(t)
	rt, err := Open(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	doc := rt.Panel.OpenAPI()
	for _, name := range []string{"stage-transition", "stale-scan", "timeline", "intake-promote"} {
		if !bytes.Contains(doc, []byte("/admin/api/modules/crm/{dataset}/"+name)) {
			t.Errorf("OpenAPI missing CRM route %s", name)
		}
	}
	file := filepath.Join("testdata", "openapi.json")
	if os.Getenv("UPDATE_OPENAPI") == "1" {
		if err := os.WriteFile(file, doc, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(want), bytes.TrimSpace(doc)) {
		t.Fatalf("OpenAPI drift: run UPDATE_OPENAPI=1 go test ./internal/app -run TestOpenAPI")
	}
	c := &apiClient{t: t, h: rt.Panel.Handler()}
	c.login()
	w, _ := c.do(http.MethodGet, "/admin/api/openapi.json", nil)
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"openapi": "3.1.0"`)) {
		t.Fatalf("served OpenAPI: %d", w.Code)
	}
}
