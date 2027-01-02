package app

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/fastygo/adminity/internal/testutil"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
)

func TestBackupSchedulerAndRetention(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ADMINITY_DATA", dir)
	t.Setenv("ADMINITY_ENV", "dev")
	t.Setenv("ADMINITY_DEMO", "0")
	t.Setenv("ADMINITY_BACKUP_SCHEDULE", "03:15")
	t.Setenv("ADMINITY_BACKUP_RETENTION_DAYS", "7")
	t.Setenv("ADMINITY_BACKUP_RETENTION_COUNT", "2")

	ctx := context.Background()
	cfg := AppConfig(nil)
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()

	if err := rt.StartJobs(ctx); err != nil {
		t.Fatalf("start jobs: %v", err)
	}

	// Verify GET /admin/api/plugins/backups reports the configured UTC schedule.
	h, err := rt.Handler()
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	// Authenticate as dev admin via panel test helper or HTTP login.
	loginBody := `{"username":"admin","password":"admin@123"}`
	rec := httptest.NewRecorder()
	loginPost := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login",
		strings.NewReader(loginBody))
	loginPost.Header.Set("Content-Type", "application/json")
	testutil.Serve(h, rec, loginPost)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()

	listReq := httptest.NewRequest(http.MethodGet, "/admin/api/plugins/backups", nil)
	for _, c := range cookies {
		listReq.AddCookie(c)
	}
	listRec := httptest.NewRecorder()
	testutil.Serve(h, listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list backups status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	var payload struct {
		Schedule string `json:"schedule"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode backups: %v", err)
	}
	if payload.Schedule != "03:15" {
		t.Fatalf("expected schedule 03:15, got %q", payload.Schedule)
	}

	// Seed 4 backups with varying ages and verify retentionDays=7 + retentionCount=2 keeps only the newest 2.
	now := time.Now().UTC()
	bkDir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(bkDir, 0o750); err != nil {
		t.Fatalf("mkdir backups: %v", err)
	}
	entries := []meta.Backup{
		{TenantID: meta.DefaultTenant, Name: "bk-old-10d.json", CreatedAt: now.AddDate(0, 0, -10), Size: 10, Kind: "scheduled"},
		{TenantID: meta.DefaultTenant, Name: "bk-mid-3d.json", CreatedAt: now.AddDate(0, 0, -3), Size: 10, Kind: "scheduled"},
		{TenantID: meta.DefaultTenant, Name: "bk-new-2d.json", CreatedAt: now.AddDate(0, 0, -2), Size: 10, Kind: "scheduled"},
		{TenantID: meta.DefaultTenant, Name: "bk-new-1d.json", CreatedAt: now.AddDate(0, 0, -1), Size: 10, Kind: "scheduled"},
	}
	for _, b := range entries {
		if err := rt.Meta.PutBackup(ctx, b); err != nil {
			t.Fatalf("put backup %s: %v", b.Name, err)
		}
		if err := os.WriteFile(filepath.Join(bkDir, b.Name), []byte("{}"), 0o640); err != nil {
			t.Fatalf("write backup file %s: %v", b.Name, err)
		}
	}

	removed, err := PruneBackups(ctx, rt.Meta, dir, meta.DefaultTenant, now, 7, 2)
	if err != nil {
		t.Fatalf("prune backups: %v", err)
	}
	if removed != 2 {
		t.Fatalf("expected 2 backups pruned, got %d", removed)
	}
	remaining, err := rt.Meta.Backups(ctx, meta.DefaultTenant)
	if err != nil {
		t.Fatalf("list remaining backups: %v", err)
	}
	if len(remaining) != 2 {
		t.Fatalf("expected 2 remaining backups, got %d", len(remaining))
	}
	if _, err := os.Stat(filepath.Join(bkDir, "bk-old-10d.json")); !os.IsNotExist(err) {
		t.Fatalf("expected expired file bk-old-10d.json to be deleted")
	}
	if _, err := os.Stat(filepath.Join(bkDir, "bk-mid-3d.json")); !os.IsNotExist(err) {
		t.Fatalf("expected excess file bk-mid-3d.json to be deleted")
	}
}

func TestMultiTenantBackupSchedulerAndIndependentRestore(t *testing.T) {
	dir := t.TempDir()
	tenantsJSON := []byte(`{"label":"Organization","tenants":[{"id":"org-a","name":"Org A","datasets":["sales_org_a"]},{"id":"org-b","name":"Org B","datasets":["sales_org_b"]}],"memberships":{"ops":["org-a","org-b"]}}`)
	if err := os.WriteFile(filepath.Join(dir, "tenants.json"), tenantsJSON, 0o640); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ADMINITY_DATA", dir)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")

	ctx := context.Background()
	cfg := AppConfig(nil)
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer rt.Close()

	if _, err := rt.Users.UpsertUser(ctx, "ops@multi.test", "ops", "admin", "MultiPass#2027"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Meta.PutUser(ctx, "ops", "Ops", "admin"); err != nil {
		t.Fatal(err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatal(err)
	}
	cookies, csrf := httpLogin(t, h, "ops", "MultiPass#2027")

	switchTenant := func(id string) {
		rec := httpJSON(t, h, http.MethodPost, "/admin/api/tenant", cookies, csrf, map[string]string{"id": id})
		if rec.Code != http.StatusOK {
			t.Fatalf("switch %s: %d %s", id, rec.Code, rec.Body.String())
		}
	}
	uploadFile := func(filename string, payload []byte) string {
		var mp bytes.Buffer
		mw := multipart.NewWriter(&mp)
		fw, _ := mw.CreateFormFile("file", filename)
		_, _ = fw.Write(payload)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/admin/api/uploads", &mp)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		testutil.Serve(h, rec, req)
		if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
			t.Fatalf("upload %s: %d %s", filename, rec.Code, rec.Body.String())
		}
		var out struct{ URL string }
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.URL
	}

	// Seed org-a record + attachment.
	switchTenant("org-a")
	cA := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales_org_a/contacts/records", cookies, csrf, map[string]any{
		"data": map[string]any{"name": "Alpha Contact", "email": "alpha@a.test"},
	})
	var contactA struct{ ID string }
	_ = json.Unmarshal(cA.Body.Bytes(), &contactA)
	dA := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales_org_a/deals/records", cookies, csrf, map[string]any{
		"data": map[string]any{"title": "Alpha Original Deal", "contactId": contactA.ID, "amount": 1100, "currency": "USD", "lastActivityAt": "2027-01-01T10:00:00Z"},
	})
	var dealA struct{ ID string }
	_ = json.Unmarshal(dA.Body.Bytes(), &dealA)
	bytesA := []byte("tenant-A-file-bytes")
	urlA := uploadFile("alpha.txt", bytesA)

	// Seed org-b record + attachment.
	switchTenant("org-b")
	cB := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales_org_b/contacts/records", cookies, csrf, map[string]any{
		"data": map[string]any{"name": "Beta Contact", "email": "beta@b.test"},
	})
	var contactB struct{ ID string }
	_ = json.Unmarshal(cB.Body.Bytes(), &contactB)
	dB := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales_org_b/deals/records", cookies, csrf, map[string]any{
		"data": map[string]any{"title": "Beta Secret Deal", "contactId": contactB.ID, "amount": 8800, "currency": "USD", "lastActivityAt": "2027-01-01T11:00:00Z"},
	})
	var dealB struct{ ID string }
	_ = json.Unmarshal(dB.Body.Bytes(), &dealB)
	bytesB := []byte("tenant-B-secret-bytes")
	urlB := uploadFile("beta.txt", bytesB)

	// Run scheduled backup across all tenants.
	backups, err := rt.Panel.CreateTenantBackups(ctx, "scheduled")
	if err != nil {
		t.Fatalf("CreateTenantBackups: %v", err)
	}
	if len(backups) != 2 {
		t.Fatalf("expected 2 backups, got %d", len(backups))
	}
	byTenant := map[string]meta.Backup{}
	for _, b := range backups {
		byTenant[b.TenantID] = b
	}
	rawA, err := os.ReadFile(filepath.Join(dir, "backups", byTenant["org-a"].Name))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawA), "sales_org_b") || strings.Contains(string(rawA), "Beta Secret Deal") || strings.Contains(string(rawA), "beta.txt") {
		t.Fatalf("tenant B leaked into tenant A backup")
	}

	// Mutate org-a (delete dealA) and add a new deal to org-b after backup.
	switchTenant("org-a")
	delA := httpJSON(t, h, http.MethodDelete, "/admin/api/resources/sales_org_a/deals/records/"+dealA.ID, cookies, csrf, nil)
	if delA.Code != http.StatusOK && delA.Code != http.StatusNoContent {
		t.Fatalf("delete dealA: %d %s", delA.Code, delA.Body.String())
	}
	switchTenant("org-b")
	dB2 := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales_org_b/deals/records", cookies, csrf, map[string]any{
		"data": map[string]any{"title": "Beta Post-Backup Deal", "contactId": contactB.ID, "amount": 9900, "currency": "USD", "lastActivityAt": "2027-01-02T11:00:00Z"},
	})
	var dealB2 struct{ ID string }
	_ = json.Unmarshal(dB2.Body.Bytes(), &dealB2)

	// Restore ONLY org-a via its tenant context.
	tenants := rt.Panel.AllTenants(ctx)
	var orgA panel.Tenant
	for _, tn := range tenants {
		if tn.ID == "org-a" {
			orgA = tn
		}
	}
	if err := rt.Panel.RestoreBackup(rt.Panel.WithTenant(ctx, orgA), byTenant["org-a"].Name); err != nil {
		t.Fatalf("restore org-a: %v", err)
	}

	// Assert org-a restored and org-b completely untouched.
	switchTenant("org-a")
	gotA := httpJSON(t, h, http.MethodGet, "/admin/api/resources/sales_org_a/deals/records/"+dealA.ID, cookies, "", nil)
	if gotA.Code != http.StatusOK || !strings.Contains(gotA.Body.String(), "Alpha Original Deal") {
		t.Fatalf("org-a deal not restored: %d %s", gotA.Code, gotA.Body.String())
	}
	dlA := httptest.NewRecorder()
	reqA := httptest.NewRequest(http.MethodGet, urlA, nil)
	for _, c := range cookies {
		reqA.AddCookie(c)
	}
	testutil.Serve(h, dlA, reqA)
	if dlA.Code != http.StatusOK || !bytes.Equal(dlA.Body.Bytes(), bytesA) {
		t.Fatalf("org-a attachment mismatch: %d", dlA.Code)
	}

	switchTenant("org-b")
	gotB1 := httpJSON(t, h, http.MethodGet, "/admin/api/resources/sales_org_b/deals/records/"+dealB.ID, cookies, "", nil)
	gotB2 := httpJSON(t, h, http.MethodGet, "/admin/api/resources/sales_org_b/deals/records/"+dealB2.ID, cookies, "", nil)
	if gotB1.Code != http.StatusOK || gotB2.Code != http.StatusOK {
		t.Fatalf("org-b deals affected by org-a restore: b1=%d b2=%d", gotB1.Code, gotB2.Code)
	}
	dlB := httptest.NewRecorder()
	reqB := httptest.NewRequest(http.MethodGet, urlB, nil)
	for _, c := range cookies {
		reqB.AddCookie(c)
	}
	testutil.Serve(h, dlB, reqB)
	if dlB.Code != http.StatusOK || !bytes.Equal(dlB.Body.Bytes(), bytesB) {
		t.Fatalf("org-b attachment mismatch: %d", dlB.Code)
	}

	// Verify per-tenant retention pruning applies independently to org-a and org-b.
	now := time.Now().UTC()
	bkDir := filepath.Join(dir, "backups")
	for _, tid := range []string{"org-a", "org-b"} {
		for i := 1; i <= 3; i++ {
			name := tid + "-seed-" + string(rune('0'+i)) + ".json"
			if err := rt.Meta.PutBackup(ctx, meta.Backup{
				TenantID: tid, Name: name, CreatedAt: now.AddDate(0, 0, -i), Size: 10, Kind: "scheduled",
			}); err != nil {
				t.Fatal(err)
			}
			_ = os.WriteFile(filepath.Join(bkDir, name), []byte("{}"), 0o640)
		}
	}
	pruned, err := PruneAllTenantBackups(ctx, rt.Meta, dir, []string{"org-a", "org-b"}, now, 7, 2)
	if err != nil {
		t.Fatalf("PruneAllTenantBackups: %v", err)
	}
	if pruned < 4 {
		t.Fatalf("expected at least 4 backups pruned across both tenants, got %d", pruned)
	}
	remA, _ := rt.Meta.Backups(ctx, "org-a")
	remB, _ := rt.Meta.Backups(ctx, "org-b")
	if len(remA) != 2 || len(remB) != 2 {
		t.Fatalf("expected 2 remaining backups per tenant, got org-a=%d org-b=%d", len(remA), len(remB))
	}
}
