package app

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fastygo/adminity/internal/testutil"
	"github.com/fastygo/core/appkit"
)

func TestDisasterRestoreRejectsDistinctDatabasesMappedToOnePath(t *testing.T) {
	srcDir := t.TempDir()
	t.Setenv("ADMINITY_DATA", srcDir)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")
	ctx := context.Background()
	if err := appkit.Install(ctx, AppConfig(nil), false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := rt.Users.UpsertUser(ctx, "ops@example.test", "ops", "admin", "DisasterPass#2027"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Meta.PutUser(ctx, "ops", "Ops Admin", "admin"); err != nil {
		t.Fatal(err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatal(err)
	}
	cookies, csrf := httpLogin(t, h, "ops", "DisasterPass#2027")
	cRec := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales/contacts/records", cookies, csrf, map[string]any{"data": map[string]any{"name": "Collision Contact", "email": "collision@example.test"}})
	if cRec.Code != http.StatusCreated && cRec.Code != http.StatusOK {
		t.Fatalf("contact: %d %s", cRec.Code, cRec.Body.String())
	}
	_ = rt.Close()

	archive := filepath.Join(t.TempDir(), "split.tar.gz")
	if _, err := CreateDisasterBackup(ctx, DisasterBackupOptions{DataDir: srcDir, OutputPath: archive, IncludeAppKey: true}); err != nil {
		t.Fatalf("backup: %v", err)
	}

	target := t.TempDir()
	marker := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(marker, []byte("unchanged"), 0o640); err != nil {
		t.Fatal(err)
	}
	unified := filepath.Join(target, "unified.db")
	err = RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath: archive,
		TargetDir: target,
		CoreDSN:   "sqlite://" + unified,
		MetaDSN:   "sqlite://" + unified,
		AuthDSN:   "sqlite://" + unified,
	})
	if err == nil {
		t.Fatal("expected restore to reject distinct databases mapped to one path")
	}
	if !strings.Contains(err.Error(), "same target path") {
		t.Fatalf("unexpected error: %v", err)
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "keep.txt" {
		names := []string{}
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("target dir changed: %v", names)
	}
	got, err := os.ReadFile(marker)
	if err != nil || string(got) != "unchanged" {
		t.Fatalf("marker changed: %q %v", got, err)
	}
}

func TestDisasterRestoreSharedSourceDatabaseKeepsLoginRolesAndRecord(t *testing.T) {
	srcDir := t.TempDir()
	shared := filepath.Join(srcDir, "unified.db")
	t.Setenv("ADMINITY_DATA", srcDir)
	t.Setenv("ADMINITY_DSN", "sqlite://"+shared)
	t.Setenv("ADMINITY_META_DSN", "sqlite://"+shared)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")
	ctx := context.Background()
	if err := appkit.Install(ctx, AppConfig(nil), false); err != nil {
		t.Fatalf("install: %v", err)
	}
	rt, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Users.UpsertUser(ctx, "ops@example.test", "ops", "admin", "DisasterPass#2027"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Meta.PutUser(ctx, "ops", "Ops Admin", "admin"); err != nil {
		t.Fatal(err)
	}
	h, err := rt.Handler()
	if err != nil {
		t.Fatal(err)
	}
	cookies, csrf := httpLogin(t, h, "ops", "DisasterPass#2027")
	cRec := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales/contacts/records", cookies, csrf, map[string]any{"data": map[string]any{"name": "Shared DB Contact", "email": "shared@example.test"}})
	if cRec.Code != http.StatusCreated && cRec.Code != http.StatusOK {
		t.Fatalf("contact: %d %s", cRec.Code, cRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cRec.Body.Bytes(), &created)
	_ = rt.Close()

	archive := filepath.Join(t.TempDir(), "shared.tar.gz")
	if _, err := CreateDisasterBackup(ctx, DisasterBackupOptions{DataDir: srcDir, OutputPath: archive, IncludeAppKey: true}); err != nil {
		t.Fatalf("backup: %v", err)
	}
	dst := t.TempDir()
	dstDB := filepath.Join(dst, "unified.db")
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath: archive,
		TargetDir: dst,
		CoreDSN:   "sqlite://" + dstDB,
		MetaDSN:   "sqlite://" + dstDB,
	}); err != nil {
		t.Fatalf("restore shared source: %v", err)
	}
	t.Setenv("ADMINITY_DATA", dst)
	t.Setenv("ADMINITY_DSN", "sqlite://"+dstDB)
	t.Setenv("ADMINITY_META_DSN", "sqlite://"+dstDB)
	rt2, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer rt2.Close()
	h2, err := rt2.Handler()
	if err != nil {
		t.Fatal(err)
	}
	cookies2, _ := httpLogin(t, h2, "ops", "DisasterPass#2027")
	roles := httpJSON(t, h2, http.MethodGet, "/admin/api/roles", cookies2, "", nil)
	if roles.Code != http.StatusOK || !strings.Contains(roles.Body.String(), "admin") {
		t.Fatalf("roles: %d %s", roles.Code, roles.Body.String())
	}
	got := httpJSON(t, h2, http.MethodGet, "/admin/api/resources/sales/contacts/records/"+created.ID, cookies2, "", nil)
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), "Shared DB Contact") {
		t.Fatalf("record: %d %s", got.Code, got.Body.String())
	}
}

func TestDisasterRestoreMigratesCompleteV1Archive(t *testing.T) {
	ctx := context.Background()
	fixture := filepath.Join("testdata", "disaster-v1.tar.gz")
	metaBytes, err := os.ReadFile(filepath.Join("testdata", "disaster-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		DealID    string `json:"dealId"`
		UploadURL string `json:"uploadURL"`
		Username  string `json:"username"`
		Password  string `json:"password"`
	}
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{InputPath: fixture, TargetDir: dst}); err != nil {
		t.Fatalf("restore v1: %v", err)
	}
	t.Setenv("ADMINITY_DATA", dst)
	t.Setenv("ADMINITY_ENV", "production")
	t.Setenv("ADMINITY_DEMO", "0")
	rt, err := appkit.Open(ctx, AppConfig(nil))
	if err != nil {
		t.Fatalf("open restored v1: %v", err)
	}
	defer rt.Close()
	h, err := rt.Handler()
	if err != nil {
		t.Fatal(err)
	}
	cookies, _ := httpLogin(t, h, meta.Username, meta.Password)
	deal := httpJSON(t, h, http.MethodGet, "/admin/api/resources/sales/deals/records/"+meta.DealID, cookies, "", nil)
	if deal.Code != http.StatusOK || !strings.Contains(deal.Body.String(), "V1 Fixture Deal") {
		t.Fatalf("deal: %d %s", deal.Code, deal.Body.String())
	}
	roles := httpJSON(t, h, http.MethodGet, "/admin/api/roles", cookies, "", nil)
	if roles.Code != http.StatusOK || !strings.Contains(roles.Body.String(), "admin") {
		t.Fatalf("roles: %d %s", roles.Code, roles.Body.String())
	}
	dlReq := httptest.NewRequest(http.MethodGet, meta.UploadURL, nil)
	for _, c := range cookies {
		dlReq.AddCookie(c)
	}
	dl := httptest.NewRecorder()
	testutil.Serve(h, dl, dlReq)
	if dl.Code != http.StatusOK || !bytes.Equal(dl.Body.Bytes(), []byte("v1 fixture attachment bytes")) {
		t.Fatalf("attachment: %d %q", dl.Code, dl.Body.String())
	}

	incomplete := filepath.Join(t.TempDir(), "incomplete-v1.tar.gz")
	if err := dropTarEntry(fixture, incomplete, "auth.db"); err != nil {
		t.Fatal(err)
	}
	badTarget := t.TempDir()
	err = RestoreDisasterBackup(ctx, DisasterRestoreOptions{InputPath: incomplete, TargetDir: badTarget, AllowNewKey: true})
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected incomplete v1 error, got %v", err)
	}
}

func dropTarEntry(src, dst, drop string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	gz, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	defer gz.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	gw := gzip.NewWriter(out)
	tw := tar.NewWriter(gw)
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Name == drop {
			continue
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if _, err := io.Copy(tw, tr); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gw.Close()
}
