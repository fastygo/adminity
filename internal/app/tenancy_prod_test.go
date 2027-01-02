package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/fastygo/adminity/internal/testutil"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/server/pkg/domain"
	"go.laravel.com/console"
)

func loginAs(t *testing.T, h http.Handler, username, password string) *apiClient {
	t.Helper()
	c := &apiClient{t: t, h: h}
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	testutil.Serve(h, w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", username, w.Code, w.Body.String())
	}
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "laravel_session" {
			c.cookie = ck
		}
	}
	_, me := c.do(http.MethodGet, "/admin/api/auth/me", nil)
	c.csrf, _ = me["csrf"].(string)
	return c
}

func makeUserCLI(t *testing.T, ctx context.Context, email, username, password, role string) {
	t.Helper()
	var out bytes.Buffer
	c := console.New(strings.NewReader(""), &out, &out)
	cmd := &makeUser{email: email, username: username, name: username, password: password, role: role}
	if err := cmd.Run(ctx, c); err != nil {
		t.Fatalf("make-user %s: %v", username, err)
	}
}

func TestProductionMultiTenancyIsolation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADMINITY_DATA", dir)
	t.Setenv("ADMINITY_DSN", "")
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("APP_ENV", "")
	t.Setenv("ADMINITY_DEMO", "0")
	t.Setenv("ADMINITY_PATH", "/admin")

	cfgJSON := `{
		"label": "Organization",
		"tenants": [
			{"id": "org-a", "name": "Org A", "datasets": ["sales_org_a"]},
			{"id": "org-b", "name": "Org B", "datasets": ["sales_org_b"]}
		],
		"memberships": {
			"alice": ["org-a"],
			"bob": ["org-b"]
		}
	}`
	if err := os.WriteFile(filepath.Join(dir, "tenants.json"), []byte(cfgJSON), 0o640); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	var out bytes.Buffer
	if err := (&install{}).Run(ctx, console.New(strings.NewReader(""), &out, &out)); err != nil {
		t.Fatalf("install: %v", err)
	}
	makeUserCLI(t, ctx, "alice@orga.test", "alice", "StrongPass!1", "admin")
	makeUserCLI(t, ctx, "bob@orgb.test", "bob", "StrongPass!2", "admin")
	makeUserCLI(t, ctx, "outsider@none.test", "outsider", "StrongPass!3", "admin")

	// Ensure the shared sales dataset carries the tenant_id column for column-tenancy.
	{
		stRT, err := OpenStores(ctx)
		if err != nil {
			t.Fatalf("open stores: %v", err)
		}
		admin := domain.OfflinePrincipal{}
		dss, err := stRT.Svc.ListDatasets(ctx, admin)
		if err != nil {
			stRT.Close()
			t.Fatalf("list datasets: %v", err)
		}
		for _, ds := range dss {
			if ds.ID == "sales" {
				model := strings.Replace(string(ds.EntityModel), `{"name": "title", "type": "string", "required": true}`, `{"name": "title", "type": "string", "required": true}, {"name": "tenant_id", "type": "string"}`, 1)
				ds.EntityModel = []byte(model)
				if _, err := stRT.Svc.CreateDataset(ctx, admin, ds); err != nil {
					stRT.Close()
					t.Fatalf("update sales model: %v", err)
				}
			}
		}
		stRT.Close()
	}

	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()
	h := appHandler(rt)

	// Outsider with no tenant membership is denied at sign-in with 403 no_tenant.
	{
		req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", strings.NewReader(`{"username":"outsider","password":"StrongPass!3"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "127.0.0.1:12345"
		w := httptest.NewRecorder()
		testutil.Serve(h, w, req)
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "no_tenant") {
			t.Fatalf("outsider login: want 403 no_tenant, got %d %s", w.Code, w.Body.String())
		}
	}

	// Alice works in org-a: creates contact, uploads file, updates settings, creates backup.
	alice := loginAs(t, h, "alice", "StrongPass!1")
	w, _ := alice.do(http.MethodPost, "/admin/api/resources/sales_org_a/contacts/records", []byte(`{"data":{"name":"Alice Contact","email":"a@orga.test"}}`))
	if w.Code != http.StatusCreated {
		t.Fatalf("alice create contact: %d %s", w.Code, w.Body.String())
	}

	// Confirm password for settings change in org-a.
	if w, _ := alice.do(http.MethodPost, "/admin/api/auth/confirm", []byte(`{"password":"StrongPass!1"}`)); w.Code != http.StatusOK {
		t.Fatalf("alice confirm password: %d %s", w.Code, w.Body.String())
	}
	if w, _ := alice.do(http.MethodPatch, "/admin/api/settings", []byte(`{"values":{"site_name":"Org A Portal"}}`)); w.Code != http.StatusOK {
		t.Fatalf("alice settings: %d %s", w.Code, w.Body.String())
	}

	// Upload a file as alice.
	var upBuf bytes.Buffer
	mw := multipart.NewWriter(&upBuf)
	fw, _ := mw.CreateFormFile("file", "orga-secret.txt")
	_, _ = fw.Write([]byte("Org A confidential attachment"))
	_ = mw.Close()
	upReq := httptest.NewRequest(http.MethodPost, "/admin/api/uploads", &upBuf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upReq.AddCookie(alice.cookie)
	upReq.Header.Set("X-CSRF-Token", alice.csrf)
	upW := httptest.NewRecorder()
	testutil.Serve(h, upW, upReq)
	if upW.Code != http.StatusCreated {
		t.Fatalf("alice upload: %d %s", upW.Code, upW.Body.String())
	}
	var upResp map[string]any
	_ = json.Unmarshal(upW.Body.Bytes(), &upResp)
	digest := upResp["digest"].(string)

	// Backup as alice.
	bkW, bkOut := alice.do(http.MethodPost, "/admin/api/plugins/backups", nil)
	if bkW.Code != http.StatusCreated {
		t.Fatalf("alice backup: %d %s", bkW.Code, bkW.Body.String())
	}
	bkName := bkOut["name"].(string)

	// Bob works in org-b: must be completely isolated from org-a.
	bob := loginAs(t, h, "bob", "StrongPass!2")
	if w, _ := bob.do(http.MethodGet, "/admin/api/resources/sales_org_a/contacts/records", nil); w.Code != http.StatusNotFound && w.Code != http.StatusForbidden {
		t.Fatalf("bob read org-a records: want 403/404, got %d %s", w.Code, w.Body.String())
	}
	if w, _ := bob.do(http.MethodGet, "/admin/api/uploads/"+digest, nil); w.Code != http.StatusNotFound {
		t.Fatalf("bob download org-a upload: want 404, got %d", w.Code)
	}
	if w, _ := bob.do(http.MethodGet, "/admin/api/uploads", nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "orga-secret.txt") {
		t.Fatalf("bob uploads list leaked org-a file: %d %s", w.Code, w.Body.String())
	}
	if w, _ := bob.do(http.MethodGet, "/admin/api/settings", nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "Org A Portal") {
		t.Fatalf("bob settings leaked org-a site_name: %d %s", w.Code, w.Body.String())
	}
	if w, _ := bob.do(http.MethodGet, "/admin/api/plugins/backups", nil); w.Code != http.StatusOK || strings.Contains(w.Body.String(), bkName) {
		t.Fatalf("bob backups leaked org-a backup: %d %s", w.Code, w.Body.String())
	}
	if w, _ := bob.do(http.MethodPost, "/admin/api/auth/confirm", []byte(`{"password":"StrongPass!2"}`)); w.Code != http.StatusOK {
		t.Fatalf("bob confirm password: %d %s", w.Code, w.Body.String())
	}
	if w, _ := bob.do(http.MethodPost, "/admin/api/plugins/backups/"+bkName+"/restore", nil); w.Code != http.StatusNotFound {
		t.Fatalf("bob restore org-a backup: want 404, got %d %s", w.Code, w.Body.String())
	}
	// Bob cannot CSV-import into org-a's dataset.
	if w, _ := bob.do(http.MethodPost, "/admin/api/resources/sales_org_a/contacts/import.csv?atomic=1", []byte("id,name,email\nc9,Evil,e@b.test\n")); w.Code != http.StatusNotFound && w.Code != http.StatusForbidden {
		t.Fatalf("bob import into org-a: want 403/404, got %d %s", w.Code, w.Body.String())
	}
}

func TestProductionColumnTenancyIsolation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADMINITY_DATA", dir)
	t.Setenv("ADMINITY_DSN", os.Getenv("ADMINITY_TEST_POSTGRES_DSN"))
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("APP_ENV", "")
	t.Setenv("ADMINITY_DEMO", "0")
	t.Setenv("ADMINITY_PATH", "/admin")

	cfgJSON := `{
		"label": "Organization",
		"tenants": [
			{"id": "col-a", "name": "Col A", "column": true},
			{"id": "col-b", "name": "Col B", "column": true}
		],
		"memberships": {
			"alice": ["col-a"],
			"bob": ["col-b"]
		}
	}`
	if err := os.WriteFile(filepath.Join(dir, "tenants.json"), []byte(cfgJSON), 0o640); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	var out bytes.Buffer
	if err := (&install{}).Run(ctx, console.New(strings.NewReader(""), &out, &out)); err != nil {
		t.Fatalf("install: %v", err)
	}
	makeUserCLI(t, ctx, "alice@cola.test", "alice", "StrongPass!1", "admin")
	makeUserCLI(t, ctx, "bob@colb.test", "bob", "StrongPass!2", "admin")

	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()
	h := appHandler(rt)

	alice := loginAs(t, h, "alice", "StrongPass!1")
	bob := loginAs(t, h, "bob", "StrongPass!2")

	// Per fastygo/server ADR-0028, both column tenants can create the same record ID without conflict.
	sharedID := fmt.Sprintf("shared-deal-%d", time.Now().UnixNano())
	wA, _ := alice.do(http.MethodPost, "/admin/api/resources/sales/deals/records", []byte(fmt.Sprintf(`{"id":%q,"data":{"title":"Alice Only","amount":100,"lastActivityAt":"2027-01-01T10:00:00Z"}}`, sharedID)))
	if wA.Code != http.StatusCreated {
		t.Fatalf("alice create %s: %d %s", sharedID, wA.Code, wA.Body.String())
	}
	wB, _ := bob.do(http.MethodPost, "/admin/api/resources/sales/deals/records", []byte(fmt.Sprintf(`{"id":%q,"data":{"title":"Bob Only","amount":200,"lastActivityAt":"2027-01-01T10:00:00Z"}}`, sharedID)))
	if wB.Code != http.StatusCreated {
		t.Fatalf("bob create %s: %d %s", sharedID, wB.Code, wB.Body.String())
	}

	// Each tenant sees only its own record.
	getA, _ := alice.do(http.MethodGet, "/admin/api/resources/sales/deals/records/"+sharedID, nil)
	if getA.Code != http.StatusOK || !strings.Contains(getA.Body.String(), "Alice Only") || strings.Contains(getA.Body.String(), "Bob Only") {
		t.Fatalf("alice read %s: %d %s", sharedID, getA.Code, getA.Body.String())
	}
	getB, _ := bob.do(http.MethodGet, "/admin/api/resources/sales/deals/records/"+sharedID, nil)
	if getB.Code != http.StatusOK || !strings.Contains(getB.Body.String(), "Bob Only") || strings.Contains(getB.Body.String(), "Alice Only") {
		t.Fatalf("bob read %s: %d %s", sharedID, getB.Code, getB.Body.String())
	}
}
