package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/fastygo/adminity/internal/testutil"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
	"github.com/fastygo/crm/pkg/crm"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/ports"
)

// faultInjectStore wraps a ports.Store to simulate mid-transaction failures
// (connection drops or hook errors) on the Nth CreateRecord call.
type faultInjectStore struct {
	*crm.PrivacyStore
	failOnCall int32
	calls      atomic.Int32
	onTrigger  func() error
}

func (f *faultInjectStore) CreateRecord(ctx context.Context, rec domain.Record) (domain.Record, error) {
	if f.failOnCall > 0 && f.calls.Add(1) == f.failOnCall && f.onTrigger != nil {
		if err := f.onTrigger(); err != nil {
			return domain.Record{}, err
		}
	}
	return f.PrivacyStore.CreateRecord(ctx, rec)
}

func postCSV(t *testing.T, ctx context.Context, h http.Handler, cookies []*http.Cookie, csrf, csvBody string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "contacts.csv")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	_, _ = fw.Write([]byte(csvBody))
	_ = mw.WriteField("atomic", "1")
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/admin/api/resources/sales/contacts/import.csv", &buf).WithContext(ctx)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	req.Header.Set("X-CSRF-Token", csrf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	testutil.Serve(h, rec, req)
	return rec
}

func TestCSVAtomicRollbackLeavesNoHistoryOrNotifications(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "unique_violation",
			run: func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("ADMINITY_DATA", dir)
				t.Setenv("ADMINITY_ENV", "dev")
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
				h, err := rt.Handler()
				if err != nil {
					t.Fatalf("handler: %v", err)
				}
				cookies, csrf := httpLogin(t, h, "admin", "admin@123")

				// Pre-seed one contact with a known email/ID so row 2 violates uniqueness.
				res := httpJSON(t, h, http.MethodPost, "/admin/api/resources/sales/contacts/records", cookies, csrf, map[string]any{"id": "dup-1", "data": map[string]any{"name": "Existing Contact", "email": "taken@example.test"}})
				if res.Code != http.StatusCreated && res.Code != http.StatusOK {
					t.Fatalf("seed contact: %d %s", res.Code, res.Body.String())
				}

				beforeAct, _ := rt.Meta.RecentActivity(ctx, meta.DefaultTenant, 100)
				beforeNotif, _, _ := rt.Meta.ListNotifications(ctx, meta.DefaultTenant, "admin", 100)

				csvData := "id,name,email\nnew-1,Valid Row,valid@example.test\ndup-1,Duplicate Row,dup@example.test\n"
				impRec := postCSV(t, ctx, h, cookies, csrf, csvData)
				if impRec.Code != http.StatusOK {
					t.Fatalf("import status=%d body=%s", impRec.Code, impRec.Body.String())
				}
				var out struct {
					Imported int `json:"imported"`
					Failed   int `json:"failed"`
				}
				_ = json.Unmarshal(impRec.Body.Bytes(), &out)
				if out.Imported != 0 || out.Failed == 0 {
					t.Fatalf("expected rollback (imported=0, failed>0), got %+v", out)
				}

				// Verify zero leftover rows, history, or notifications.
				recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "sales", "contacts")
				if err != nil {
					t.Fatalf("list contacts: %v", err)
				}
				if len(recs) != 1 {
					t.Fatalf("expected only 1 pre-existing contact after rollback, got %d", len(recs))
				}
				afterAct, _ := rt.Meta.RecentActivity(ctx, meta.DefaultTenant, 100)
				afterNotif, _, _ := rt.Meta.ListNotifications(ctx, meta.DefaultTenant, "admin", 100)
				if len(afterAct) != len(beforeAct) {
					t.Fatalf("activity log leaked %d entries on rollback", len(afterAct)-len(beforeAct))
				}
				if len(afterNotif) != len(beforeNotif) {
					t.Fatalf("notifications leaked %d entries on rollback", len(afterNotif)-len(beforeNotif))
				}
			},
		},
		{
			name: "connection_drop_mid_transaction",
			run: func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("ADMINITY_DATA", dir)
				t.Setenv("ADMINITY_ENV", "dev")
				t.Setenv("ADMINITY_DEMO", "0")
				ctx := context.Background()

				reqCtx, cancelReq := context.WithCancel(ctx)
				defer cancelReq()

				var injector *faultInjectStore
				cfg := AppConfig(nil)
				cfg.Modules[0].WrapStore = func(st ports.Store) ports.Store {
					base := crm.WrapPrivacyStore(st)
					injector = &faultInjectStore{
						PrivacyStore: base.(*crm.PrivacyStore),
						onTrigger: func() error {
							cancelReq()
							return context.Canceled
						},
					}
					return injector
				}
				if err := appkit.Install(ctx, cfg, false); err != nil {
					t.Fatalf("install: %v", err)
				}
				rt, err := appkit.Open(ctx, cfg)
				if err != nil {
					t.Fatalf("open: %v", err)
				}
				defer rt.Close()
				h, err := rt.Handler()
				if err != nil {
					t.Fatalf("handler: %v", err)
				}
				cookies, csrf := httpLogin(t, h, "admin", "admin@123")

				beforeAct, _ := rt.Meta.RecentActivity(ctx, meta.DefaultTenant, 100)
				beforeNotif, _, _ := rt.Meta.ListNotifications(ctx, meta.DefaultTenant, "admin", 100)

				// Arm fault on the 2nd CreateRecord inside the atomic transaction.
				injector.calls.Store(0)
				injector.failOnCall = 2
				csvData := "id,name,email\ndrop-1,Row One,one@example.test\ndrop-2,Row Two,two@example.test\n"
				_ = postCSV(t, reqCtx, h, cookies, csrf, csvData)

				recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "sales", "contacts")
				if err != nil {
					t.Fatalf("list contacts: %v", err)
				}
				if len(recs) != 0 {
					t.Fatalf("expected 0 contacts after mid-tx connection drop, got %d", len(recs))
				}
				afterAct, _ := rt.Meta.RecentActivity(ctx, meta.DefaultTenant, 100)
				afterNotif, _, _ := rt.Meta.ListNotifications(ctx, meta.DefaultTenant, "admin", 100)
				if len(afterAct) != len(beforeAct) {
					t.Fatalf("activity log leaked %d entries on connection drop", len(afterAct)-len(beforeAct))
				}
				if len(afterNotif) != len(beforeNotif) {
					t.Fatalf("notifications leaked %d entries on connection drop", len(afterNotif)-len(beforeNotif))
				}
			},
		},
		{
			name: "background_hook_failure_mid_transaction",
			run: func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("ADMINITY_DATA", dir)
				t.Setenv("ADMINITY_ENV", "dev")
				t.Setenv("ADMINITY_DEMO", "0")
				ctx := context.Background()

				var injector *faultInjectStore
				cfg := AppConfig(nil)
				cfg.Modules[0].WrapStore = func(st ports.Store) ports.Store {
					base := crm.WrapPrivacyStore(st)
					injector = &faultInjectStore{
						PrivacyStore: base.(*crm.PrivacyStore),
						onTrigger: func() error {
							return errors.New("hook failure: downstream indexer unavailable")
						},
					}
					return injector
				}
				if err := appkit.Install(ctx, cfg, false); err != nil {
					t.Fatalf("install: %v", err)
				}
				rt, err := appkit.Open(ctx, cfg)
				if err != nil {
					t.Fatalf("open: %v", err)
				}
				defer rt.Close()
				h, err := rt.Handler()
				if err != nil {
					t.Fatalf("handler: %v", err)
				}
				cookies, csrf := httpLogin(t, h, "admin", "admin@123")

				beforeAct, _ := rt.Meta.RecentActivity(ctx, meta.DefaultTenant, 100)
				beforeNotif, _, _ := rt.Meta.ListNotifications(ctx, meta.DefaultTenant, "admin", 100)

				injector.calls.Store(0)
				injector.failOnCall = 2
				csvData := "id,name,email\nhook-1,Row One,one@example.test\nhook-2,Row Two,two@example.test\n"
				_ = postCSV(t, ctx, h, cookies, csrf, csvData)

				recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, "sales", "contacts")
				if err != nil {
					t.Fatalf("list contacts: %v", err)
				}
				if len(recs) != 0 {
					t.Fatalf("expected 0 contacts after hook failure, got %d", len(recs))
				}
				afterAct, _ := rt.Meta.RecentActivity(ctx, meta.DefaultTenant, 100)
				afterNotif, _, _ := rt.Meta.ListNotifications(ctx, meta.DefaultTenant, "admin", 100)
				if len(afterAct) != len(beforeAct) {
					t.Fatalf("activity log leaked %d entries on hook failure", len(afterAct)-len(beforeAct))
				}
				if len(afterNotif) != len(beforeNotif) {
					t.Fatalf("notifications leaked %d entries on hook failure", len(afterNotif)-len(beforeNotif))
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
