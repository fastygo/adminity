package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/fastygo/adminity/internal/testutil"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fastygo/core/appkit"
)

func httpLogin(t *testing.T, h http.Handler, username, password string) ([]*http.Cookie, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	testutil.Serve(h, rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s failed: status=%d body=%s", username, rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()

	meReq := httptest.NewRequest(http.MethodGet, "/admin/api/auth/me", nil)
	for _, c := range cookies {
		meReq.AddCookie(c)
	}
	meRec := httptest.NewRecorder()
	testutil.Serve(h, meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("auth/me failed: status=%d body=%s", meRec.Code, meRec.Body.String())
	}
	var me struct {
		CSRF string `json:"csrf"`
	}
	_ = json.Unmarshal(meRec.Body.Bytes(), &me)
	return cookies, me.CSRF
}

func httpJSON(t *testing.T, h http.Handler, method, path string, cookies []*http.Cookie, csrf string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, body)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	testutil.Serve(h, rec, req)
	return rec
}

func TestDisasterBackupAcceptanceAndAtomicRestore(t *testing.T) {
	srcDir := t.TempDir()
	t.Setenv("ADMINITY_DATA", srcDir)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")

	ctx := context.Background()
	cfg := AppConfig(nil)
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}

	// Create a real production user via Users + Meta (same as adminity:make-user).
	rt1, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open source: %v", err)
	}
	const (
		userEmail = "ops@example.test"
		userName  = "ops"
		userPass  = "DisasterPass#2027"
	)
	if _, err := rt1.Users.UpsertUser(ctx, userEmail, userName, "admin", userPass); err != nil {
		t.Fatalf("upsert user: %v", err)
	}
	if err := rt1.Meta.PutUser(ctx, userName, "Ops Admin", "admin"); err != nil {
		t.Fatalf("put meta user: %v", err)
	}

	h1, err := rt1.Handler()
	if err != nil {
		t.Fatalf("handler1: %v", err)
	}
	cookies1, csrf1 := httpLogin(t, h1, userName, userPass)

	// Create a contact and a deal linked to that contact.
	cRec := httpJSON(t, h1, http.MethodPost, "/admin/api/resources/sales/contacts/records", cookies1, csrf1, map[string]any{"data": map[string]any{"name": "Elena Rostova", "email": "elena@rostova.test"}})
	if cRec.Code != http.StatusCreated && cRec.Code != http.StatusOK {
		t.Fatalf("create contact: status=%d body=%s", cRec.Code, cRec.Body.String())
	}
	var createdContact struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cRec.Body.Bytes(), &createdContact)
	if createdContact.ID == "" {
		t.Fatalf("missing contact id: %s", cRec.Body.String())
	}

	dRec := httpJSON(t, h1, http.MethodPost, "/admin/api/resources/sales/deals/records", cookies1, csrf1, map[string]any{"data": map[string]any{"title": "Enterprise Renewal", "contactId": createdContact.ID, "amount": 45000, "currency": "USD", "lastActivityAt": "2027-01-01T12:00:00Z"}})
	if dRec.Code != http.StatusCreated && dRec.Code != http.StatusOK {
		t.Fatalf("create deal: status=%d body=%s", dRec.Code, dRec.Body.String())
	}
	var createdDeal struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(dRec.Body.Bytes(), &createdDeal)

	// Upload an attachment.
	attachmentBytes := []byte("Signed contract PDF bytes :: disaster-recovery-check")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	fw, err := mw.CreateFormFile("file", "contract.txt")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	_, _ = fw.Write(attachmentBytes)
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/admin/api/uploads", &mp)
	for _, c := range cookies1 {
		upReq.AddCookie(c)
	}
	upReq.Header.Set("X-CSRF-Token", csrf1)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRec := httptest.NewRecorder()
	testutil.Serve(h1, upRec, upReq)
	if upRec.Code != http.StatusOK && upRec.Code != http.StatusCreated {
		t.Fatalf("upload failed: status=%d body=%s", upRec.Code, upRec.Body.String())
	}
	var upResp struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(upRec.Body.Bytes(), &upResp)
	if upResp.URL == "" {
		t.Fatalf("missing upload url: %s", upRec.Body.String())
	}

	// Create disaster backup (with .app_key kept separate!).
	archivePath := filepath.Join(t.TempDir(), "disaster.tar.gz")
	manifest, err := CreateDisasterBackup(ctx, DisasterBackupOptions{
		DataDir:       srcDir,
		OutputPath:    archivePath,
		IncludeAppKey: false,
	})
	if err != nil {
		t.Fatalf("CreateDisasterBackup: %v", err)
	}
	if manifest.AppKeyIncluded {
		t.Fatalf("expected AppKeyIncluded=false by default")
	}
	if len(manifest.Files) != 3 {
		t.Fatalf("expected 3 SQLite DBs in disaster backup, got %d: %+v", len(manifest.Files), manifest.Files)
	}

	// Copy .app_key to a separate restricted location, then stop source installation.
	separateKey := filepath.Join(t.TempDir(), "restricted.app_key")
	keyBytes, err := os.ReadFile(filepath.Join(srcDir, ".app_key"))
	if err != nil {
		t.Fatalf("read source .app_key: %v", err)
	}
	if err := os.WriteFile(separateKey, keyBytes, 0o600); err != nil {
		t.Fatalf("write separate key: %v", err)
	}
	_ = rt1.Close()

	// 1. Mid-restore failure injection on an empty target dir must leave ZERO partial DB files.
	failTarget := t.TempDir()
	err = RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath: archivePath,
		TargetDir: failTarget,
		KeyFile:   separateKey,
		beforeCommit: func(_, _ string) error {
			return errors.New("simulated power loss")
		},
	})
	if err == nil {
		t.Fatalf("expected mid-restore error")
	}
	entries, _ := os.ReadDir(failTarget)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".db") || e.Name() == ".app_key" {
			t.Fatalf("partial restore state left behind: %s", e.Name())
		}
	}

	// 2. Restore onto a brand-new empty directory using the separate key file.
	dstDir := t.TempDir()
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath: archivePath,
		TargetDir: dstDir,
		KeyFile:   separateKey,
	}); err != nil {
		t.Fatalf("RestoreDisasterBackup: %v", err)
	}

	// 3. Start a brand-new installation on dstDir and verify login, relations, attachment bytes, and permissions.
	t.Setenv("ADMINITY_DATA", dstDir)
	rt2, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatalf("open restored: %v", err)
	}
	defer rt2.Close()

	h2, err := rt2.Handler()
	if err != nil {
		t.Fatalf("handler2: %v", err)
	}
	cookies2, _ := httpLogin(t, h2, userName, userPass)

	// Verify contact and deal + relation.
	getDeal := httpJSON(t, h2, http.MethodGet, "/admin/api/resources/sales/deals/records/"+createdDeal.ID, cookies2, "", nil)
	if getDeal.Code != http.StatusOK {
		t.Fatalf("get restored deal: status=%d body=%s", getDeal.Code, getDeal.Body.String())
	}
	if !strings.Contains(getDeal.Body.String(), createdContact.ID) || !strings.Contains(getDeal.Body.String(), "Enterprise Renewal") {
		t.Fatalf("restored deal missing relation or title: %s", getDeal.Body.String())
	}

	// Verify attachment file bytes match byte-for-byte.
	dlReq := httptest.NewRequest(http.MethodGet, upResp.URL, nil)
	for _, c := range cookies2 {
		dlReq.AddCookie(c)
	}
	dlRec := httptest.NewRecorder()
	testutil.Serve(h2, dlRec, dlReq)
	if dlRec.Code != http.StatusOK {
		t.Fatalf("download restored attachment: status=%d body=%s", dlRec.Code, dlRec.Body.String())
	}
	if !bytes.Equal(dlRec.Body.Bytes(), attachmentBytes) {
		t.Fatalf("restored attachment bytes mismatch: got %q", dlRec.Body.String())
	}

	// Verify permissions (admin can read roles).
	rolesRec := httpJSON(t, h2, http.MethodGet, "/admin/api/roles", cookies2, "", nil)
	if rolesRec.Code != http.StatusOK || !strings.Contains(rolesRec.Body.String(), "admin") {
		t.Fatalf("restored roles check failed: status=%d body=%s", rolesRec.Code, rolesRec.Body.String())
	}
}

func TestDisasterBackupCustomDSNAndTenantsConfig(t *testing.T) {
	srcRoot := t.TempDir()
	srcData := filepath.Join(srcRoot, "data")
	srcCoreDB := filepath.Join(srcRoot, "crm-company.db")
	if err := os.MkdirAll(srcData, 0o750); err != nil {
		t.Fatal(err)
	}
	tenantsJSON := []byte(`{"label":"Organization","tenants":[{"id":"org-a","name":"Org A","datasets":["sales_org_a"]}],"memberships":{"ops":["org-a"]}}`)
	if err := os.WriteFile(filepath.Join(srcData, "tenants.json"), tenantsJSON, 0o640); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ADMINITY_DATA", srcData)
	t.Setenv("ADMINITY_DSN", "sqlite://"+srcCoreDB)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")

	ctx := context.Background()
	cfg := AppConfig(nil)
	if err := appkit.Install(ctx, cfg, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt1, err := appkit.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open source: %v", err)
	}
	const (
		userEmail = "ops@custom.test"
		userName  = "ops"
		userPass  = "CustomPass#2027"
	)
	if _, err := rt1.Users.UpsertUser(ctx, userEmail, userName, "admin", userPass); err != nil {
		t.Fatalf("upsert user: %v", err)
	}
	if err := rt1.Meta.PutUser(ctx, userName, "Ops Admin", "admin"); err != nil {
		t.Fatalf("put meta user: %v", err)
	}

	h1, err := rt1.Handler()
	if err != nil {
		t.Fatalf("handler1: %v", err)
	}
	cookies1, csrf1 := httpLogin(t, h1, userName, userPass)

	cRec := httpJSON(t, h1, http.MethodPost, "/admin/api/resources/sales_org_a/contacts/records", cookies1, csrf1, map[string]any{
		"data": map[string]any{"name": "Custom Contact", "email": "c@custom.test"},
	})
	if cRec.Code != http.StatusCreated && cRec.Code != http.StatusOK {
		t.Fatalf("create contact: status=%d body=%s", cRec.Code, cRec.Body.String())
	}
	var contact struct{ ID string }
	_ = json.Unmarshal(cRec.Body.Bytes(), &contact)

	dRec := httpJSON(t, h1, http.MethodPost, "/admin/api/resources/sales_org_a/deals/records", cookies1, csrf1, map[string]any{
		"data": map[string]any{"title": "Custom DSN Deal", "contactId": contact.ID, "amount": 72000, "currency": "USD", "lastActivityAt": "2027-01-01T12:00:00Z"},
	})
	if dRec.Code != http.StatusCreated && dRec.Code != http.StatusOK {
		t.Fatalf("create deal: status=%d body=%s", dRec.Code, dRec.Body.String())
	}
	var deal struct{ ID string }
	_ = json.Unmarshal(dRec.Body.Bytes(), &deal)

	attachmentBytes := []byte("Custom DSN attachment payload :: verified")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	fw, _ := mw.CreateFormFile("file", "custom-doc.txt")
	_, _ = fw.Write(attachmentBytes)
	_ = mw.Close()
	upReq := httptest.NewRequest(http.MethodPost, "/admin/api/uploads", &mp)
	for _, c := range cookies1 {
		upReq.AddCookie(c)
	}
	upReq.Header.Set("X-CSRF-Token", csrf1)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRec := httptest.NewRecorder()
	testutil.Serve(h1, upRec, upReq)
	if upRec.Code != http.StatusOK && upRec.Code != http.StatusCreated {
		t.Fatalf("upload failed: status=%d body=%s", upRec.Code, upRec.Body.String())
	}
	var upResp struct{ URL string }
	_ = json.Unmarshal(upRec.Body.Bytes(), &upResp)

	archivePath := filepath.Join(t.TempDir(), "custom-disaster.tar.gz")
	manifest, err := CreateDisasterBackup(ctx, DisasterBackupOptions{
		DataDir:       srcData,
		OutputPath:    archivePath,
		IncludeAppKey: false,
	})
	if err != nil {
		t.Fatalf("CreateDisasterBackup custom: %v", err)
	}
	if len(manifest.Files) != 4 {
		t.Fatalf("expected 4 files (3 DBs + tenants.json), got %d: %+v", len(manifest.Files), manifest.Files)
	}
	var sawCoreOutside, sawTenants bool
	for _, f := range manifest.Files {
		for _, r := range f.Roles {
			if r == "core" && f.OutsideDataDir && f.Name == "crm-company.db" {
				sawCoreOutside = true
			}
			if r == "tenants" && f.Name == "tenants.json" {
				sawTenants = true
			}
		}
	}
	if !sawCoreOutside || !sawTenants {
		t.Fatalf("manifest missing expected custom core or tenants.json entries: %+v", manifest.Files)
	}

	separateKey := filepath.Join(t.TempDir(), "custom.app_key")
	keyBytes, err := os.ReadFile(filepath.Join(srcData, ".app_key"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(separateKey, keyBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = rt1.Close()

	// Restore onto a brand-new "machine" layout with a different external core DB path.
	dstRoot := t.TempDir()
	dstData := filepath.Join(dstRoot, "restored-data")
	dstCoreDB := filepath.Join(dstRoot, "storage", "crm-restored.db")
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath: archivePath,
		TargetDir: dstData,
		CoreDSN:   "sqlite://" + dstCoreDB,
		KeyFile:   separateKey,
	}); err != nil {
		t.Fatalf("RestoreDisasterBackup custom: %v", err)
	}
	if _, err := os.Stat(dstCoreDB); err != nil {
		t.Fatalf("expected restored core DB at %s: %v", dstCoreDB, err)
	}
	restoredTenants, err := os.ReadFile(filepath.Join(dstData, "tenants.json"))
	if err != nil || !bytes.Equal(restoredTenants, tenantsJSON) {
		t.Fatalf("restored tenants.json mismatch: err=%v got=%q", err, string(restoredTenants))
	}

	// Start app against restored custom-DSN layout and read deal + attachment bytes.
	t.Setenv("ADMINITY_DATA", dstData)
	t.Setenv("ADMINITY_DSN", "sqlite://"+dstCoreDB)
	rt2, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatalf("open restored custom: %v", err)
	}
	defer rt2.Close()
	h2, err := rt2.Handler()
	if err != nil {
		t.Fatal(err)
	}
	cookies2, _ := httpLogin(t, h2, userName, userPass)

	getDeal := httpJSON(t, h2, http.MethodGet, "/admin/api/resources/sales_org_a/deals/records/"+deal.ID, cookies2, "", nil)
	if getDeal.Code != http.StatusOK || !strings.Contains(getDeal.Body.String(), "Custom DSN Deal") {
		t.Fatalf("restored custom deal check failed: status=%d body=%s", getDeal.Code, getDeal.Body.String())
	}

	dlReq := httptest.NewRequest(http.MethodGet, upResp.URL, nil)
	for _, c := range cookies2 {
		dlReq.AddCookie(c)
	}
	dlRec := httptest.NewRecorder()
	testutil.Serve(h2, dlRec, dlReq)
	if dlRec.Code != http.StatusOK || !bytes.Equal(dlRec.Body.Bytes(), attachmentBytes) {
		t.Fatalf("restored custom attachment mismatch: status=%d body=%q", dlRec.Code, dlRec.Body.String())
	}
}

func TestDisasterBackupIdenticalPathsAndUnsupportedConfigs(t *testing.T) {
	ctx := context.Background()

	// 1. PostgreSQL DSN must fail clearly.
	pgDir := t.TempDir()
	_, err := CreateDisasterBackup(ctx, DisasterBackupOptions{
		DataDir:    pgDir,
		OutputPath: filepath.Join(t.TempDir(), "pg.tar.gz"),
		CoreDSN:    "postgres://postgres:postgres@127.0.0.1:5432/adminity?sslmode=disable",
	})
	if err == nil || !strings.Contains(err.Error(), "PostgreSQL") {
		t.Fatalf("expected clear PostgreSQL error, got: %v", err)
	}

	// 2. Missing required DB must fail (never silently skip).
	missingDir := t.TempDir()
	_, err = CreateDisasterBackup(ctx, DisasterBackupOptions{
		DataDir:    missingDir,
		OutputPath: filepath.Join(t.TempDir(), "missing.tar.gz"),
		CoreDSN:    "sqlite://" + filepath.Join(missingDir, "does-not-exist.db"),
	})
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected missing required DB error, got: %v", err)
	}

	// 3. Identical paths across core, meta, and auth deduplicate cleanly into one snapshot with all 3 roles.
	sharedDir := t.TempDir()
	sharedDB := filepath.Join(sharedDir, "unified.db")
	t.Setenv("ADMINITY_DATA", sharedDir)
	t.Setenv("ADMINITY_DSN", "sqlite://"+sharedDB)
	t.Setenv("ADMINITY_META_DSN", "sqlite://"+sharedDB)
	t.Setenv("ADMINITY_AUTH_DSN", "sqlite://"+sharedDB)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")

	if err := appkit.Install(ctx, AppConfig(nil), false); err != nil {
		t.Fatalf("install shared DB: %v", err)
	}
	archivePath := filepath.Join(t.TempDir(), "shared.tar.gz")
	m, err := CreateDisasterBackup(ctx, DisasterBackupOptions{
		DataDir:    sharedDir,
		OutputPath: archivePath,
	})
	if err != nil {
		t.Fatalf("CreateDisasterBackup shared: %v", err)
	}
	if len(m.Files) != 1 || len(m.Files[0].Roles) != 3 {
		t.Fatalf("expected 1 deduplicated DB entry with 3 roles, got: %+v", m.Files)
	}
	dstDir := t.TempDir()
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath:   archivePath,
		TargetDir:   dstDir,
		AllowNewKey: true,
	}); err != nil {
		t.Fatalf("RestoreDisasterBackup shared: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dstDir, "unified.db")); err != nil {
		t.Fatalf("expected unified.db restored: %v", err)
	}
}
