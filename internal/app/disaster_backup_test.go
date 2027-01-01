package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s failed: status=%d body=%s", username, rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()

	meReq := httptest.NewRequest(http.MethodGet, "/admin/api/auth/me", nil)
	for _, c := range cookies {
		meReq.AddCookie(c)
	}
	meRec := httptest.NewRecorder()
	h.ServeHTTP(meRec, meReq)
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
	h.ServeHTTP(rec, req)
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
	h1.ServeHTTP(upRec, upReq)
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
	h2.ServeHTTP(dlRec, dlReq)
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
