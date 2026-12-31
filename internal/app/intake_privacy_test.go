package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/store/sqlstore"
)

func privacyDBs(t *testing.T, fn func(t *testing.T)) {
	t.Run("sqlite", func(t *testing.T) {
		devEnv(t)
		fn(t)
	})
	t.Run("postgres", func(t *testing.T) {
		base := os.Getenv("ADMINITY_TEST_POSTGRES_DSN")
		if base == "" {
			base = os.Getenv("CORE_TEST_POSTGRES_DSN")
		}
		if base == "" {
			t.Skip("ADMINITY_TEST_POSTGRES_DSN is not set")
		}
		devEnv(t)
		db, err := sql.Open("pgx", base)
		if err != nil {
			t.Fatal(err)
		}
		schema := fmt.Sprintf("privacy_%d", time.Now().UnixNano())
		if _, err := db.Exec("CREATE SCHEMA " + schema); err != nil {
			db.Close()
			t.Fatal(err)
		}
		u, err := url.Parse(base)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		q.Set("search_path", schema)
		u.RawQuery = q.Encode()
		t.Setenv("ADMINITY_DSN", u.String())
		t.Cleanup(func() {
			_, _ = db.Exec("DROP SCHEMA " + schema + " CASCADE")
			db.Close()
		})
		fn(t)
	})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func privacyRows(t *testing.T, rt *Runtime, query string, args ...any) string {
	t.Helper()
	rows, err := rt.sqlStore.DB().Query(sqlstore.Rebind(query, rt.sqlStore.Dialect()), args...)
	must(t, err)
	defer rows.Close()
	cols, err := rows.Columns()
	must(t, err)
	var b strings.Builder
	for rows.Next() {
		vals := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range vals {
			ptr[i] = &vals[i]
		}
		must(t, rows.Scan(ptr...))
		for _, v := range vals {
			if bs, ok := v.([]byte); ok {
				b.Write(bs)
			} else if v != nil {
				fmt.Fprint(&b, v)
			}
			b.WriteString(" | ")
		}
		b.WriteString(`
`)
	}
	must(t, rows.Err())
	return b.String()
}

func TestIntakePromotionAndContactErasureScrubPII(t *testing.T) {
	privacyDBs(t, func(t *testing.T) {
		ctx := context.Background()
		rt, err := Open(ctx, nil)
		must(t, err)
		defer rt.Close()
		admin := domain.OfflinePrincipal{}

		// A target-specific PII field must also be scrubbed from intake.
		all, err := rt.Svc.ListDatasets(ctx, admin)
		must(t, err)
		for _, d := range all {
			if d.ID != "sales" {
				continue
			}
			var m map[string]any
			must(t, json.Unmarshal(d.EntityModel, &m))
			for _, c := range m["collections"].([]any) {
				cm := c.(map[string]any)
				if cm["name"] == "deals" || cm["name"] == "intake" {
					f := map[string]any{"name": "privateNote", "type": "string"}
					if cm["name"] == "deals" {
						f["pii"] = true
					}
					cm["fields"] = append(cm["fields"].([]any), f)
				}
			}
			b, err := json.Marshal(m)
			must(t, err)
			_, err = rt.Svc.SetDatasetSchema(ctx, admin, "sales", b)
			must(t, err)
		}
		must(t, rt.Svc.RegisterMutationBinding(ctx, admin, "sales", domain.MutationBinding{Name: "privacy-form", Collection: "intake"}))

		name, email, phone, note := "Zelda Privatova", "zelda.private@example.test", "+15550198273", "confidential-private-note"
		envlp := domain.IntakeEnvelope{
			SourceDatasetID: "web",
			IdempotencyKey:  email,
			Payload: map[string]any{
				"sourceDatasetId": "web", "subject": "Privacy test request", "status": "new",
				"contactName": name, "email": email, "phone": phone, "privateNote": note,
				"message": "Please reply to " + email,
			},
		}
		in, dup, err := rt.Svc.SubmitIntake(ctx, admin, "sales", "privacy-form", envlp)
		must(t, err)
		if dup {
			t.Fatal("unexpected duplicate")
		}
		copyPayload, _ := json.Marshal(map[string]any{
			"sourceId": in.ID,
			"payload":  map[string]any{"contactName": name, "email": email, "phone": phone, "privateNote": note, "subject": "Privacy test request"},
		})
		must(t, rt.Svc.Jobs().Enqueue(ctx, domain.Job{ID: "privacy-copy", DatasetID: "sales", Topic: "test.intake", Payload: copyPayload, CreatedAt: time.Now().UTC(), IdempotencyKey: "copy:" + email}))

		other, _, err := rt.Svc.SubmitIntake(ctx, admin, "sales", "privacy-form", domain.IntakeEnvelope{
			SourceDatasetID: "web", IdempotencyKey: "other-person",
			Payload: map[string]any{"sourceDatasetId": "web", "subject": "Another request", "status": "new", "contactName": "Boris Unrelated", "email": "boris.unrelated@example.test"},
		})
		must(t, err)

		assertClean := func(stage string, id string) {
			t.Helper()
			areas := map[string]string{
				"intake":      privacyRows(t, rt, "SELECT data_json FROM fastygo_records WHERE dataset_id = ? AND collection = ? AND id = ?", "sales", "intake", id),
				"outbox":      privacyRows(t, rt, "SELECT j.payload_json, s.idem_key, s.last_error FROM fastygo_jobs j LEFT JOIN fastygo_job_state s ON s.seq = j.seq WHERE j.dataset_id = ?", "sales"),
				"idempotency": privacyRows(t, rt, "SELECT idem_key FROM fastygo_idempotency WHERE dataset_id = ?", "sales"),
			}
			for area, data := range areas {
				for _, pii := range []string{name, email, phone, note} {
					if strings.Contains(data, pii) {
						t.Errorf("%s: %s still contains %q: %s", stage, area, pii, data)
					}
				}
			}
		}

		c := &apiClient{t: t, h: rt.Panel.Handler()}
		c.login()
		body, _ := json.Marshal(map[string]any{"intakeId": in.ID})
		w, _ := c.do(http.MethodPost, "/admin/api/modules/crm/sales/intake-promote", body)
		if w.Code != http.StatusOK {
			t.Fatalf("promote: %d %s", w.Code, w.Body)
		}
		assertClean("after promotion", in.ID)

		got, err := rt.Svc.GetRecord(ctx, admin, "sales", "intake", in.ID)
		must(t, err)
		if got.Data["subject"] != "Privacy test request" || got.Data["status"] != "promoted" || got.Data["promotedDealId"] == nil {
			t.Errorf("non-PII intake data lost: %v", got.Data)
		}
		if out := privacyRows(t, rt, "SELECT payload_json FROM fastygo_jobs WHERE id = ?", "privacy-copy"); !strings.Contains(out, "Privacy test request") {
			t.Errorf("non-PII outbox data lost: %s", out)
		}

		// A retried submission still finds the scrubbed idempotency record.
		envlp.Payload = map[string]any{"sourceDatasetId": "web", "subject": "Privacy test request", "status": "new", "email": email}
		again, dup, err := rt.Svc.SubmitIntake(ctx, admin, "sales", "privacy-form", envlp)
		must(t, err)
		if !dup || again.ID != in.ID {
			t.Errorf("retry created a duplicate intake: %+v duplicate=%v", again, dup)
		}

		contacts, err := rt.Svc.ListRecords(ctx, admin, "sales", "contacts")
		must(t, err)
		contactID := ""
		for _, ct := range contacts {
			if ct.Data["email"] == email {
				contactID = ct.ID
			}
		}
		if contactID == "" {
			t.Fatal("contact was not created by promotion")
		}

		// Another un-promoted submission from the same contact, plus copies,
		// must be removed when the contact is erased.
		pending, _, err := rt.Svc.SubmitIntake(ctx, admin, "sales", "privacy-form", domain.IntakeEnvelope{
			SourceDatasetID: "web", IdempotencyKey: "pending:" + phone,
			Payload: map[string]any{"sourceDatasetId": "web", "subject": "Second request", "status": "new", "contactName": name, "email": email, "phone": phone},
		})
		must(t, err)
		pendingCopy, _ := json.Marshal(map[string]any{"sourceId": pending.ID, "payload": map[string]any{"email": email, "contactName": name}})
		must(t, rt.Svc.Jobs().Enqueue(ctx, domain.Job{ID: "privacy-pending", DatasetID: "sales", Topic: "test.intake", Payload: pendingCopy, CreatedAt: time.Now().UTC()}))

		path := "/admin/api/resources/sales/contacts/records/" + contactID
		w, _ = c.do(http.MethodDelete, path, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("delete contact: %d %s", w.Code, w.Body)
		}
		w, _ = c.do(http.MethodDelete, path+"?force=1", nil)
		if w.Code != http.StatusOK {
			t.Fatalf("erase contact: %d %s", w.Code, w.Body)
		}
		assertClean("after erasure", in.ID)
		assertClean("after erasure", pending.ID)

		untouched, err := rt.Svc.GetRecord(ctx, admin, "sales", "intake", other.ID)
		must(t, err)
		if untouched.Data["email"] != "boris.unrelated@example.test" {
			t.Errorf("unrelated un-promoted intake changed: %v", untouched.Data)
		}
		if _, err := rt.Svc.GetRecord(ctx, admin, "sales", "contacts", contactID); err == nil {
			t.Error("contact still exists")
		}
	})
}

func TestUnpromotedIntakeRetention(t *testing.T) {
	privacyDBs(t, func(t *testing.T) {
		t.Setenv("ADMINITY_INTAKE_RETENTION", "")
		t.Setenv("CRM_INTAKE_RETENTION", "7d")
		ctx := context.Background()
		rt, err := Open(ctx, nil)
		must(t, err)
		defer rt.Close()
		if rt.crm.IntakeRetention() != 7*24*time.Hour {
			t.Fatalf("retention = %v", rt.crm.IntakeRetention())
		}
		admin := domain.OfflinePrincipal{}
		rec, err := rt.Svc.CreateRecord(ctx, admin, "sales", "intake", "retention-test", map[string]any{
			"sourceDatasetId": "web", "subject": "Retention request", "status": "new", "email": "retention.person@example.test",
		})
		must(t, err)
		_, _, err = rt.sqlStore.RecordIdempotency(ctx, "sales", "retention.person@example.test", rec.ID)
		must(t, err)
		payload, _ := json.Marshal(map[string]any{"sourceId": rec.ID, "email": "retention.person@example.test"})
		must(t, rt.Svc.Jobs().Enqueue(ctx, domain.Job{ID: "retention-job", DatasetID: "sales", Topic: "test.intake", Payload: payload, CreatedAt: time.Now().UTC()}))

		must(t, rt.scrubIntake(ctx, time.Now().UTC().Add(6*24*time.Hour)))
		got, err := rt.Svc.GetRecord(ctx, admin, "sales", "intake", rec.ID)
		must(t, err)
		if got.Data["email"] == nil {
			t.Fatal("intake scrubbed before retention expired")
		}
		later := time.Now().UTC().Add(8 * 24 * time.Hour)
		must(t, rt.scrubIntake(ctx, later))
		for _, q := range []string{
			"SELECT data_json FROM fastygo_records WHERE dataset_id = 'sales' AND collection = 'intake'",
			"SELECT payload_json FROM fastygo_jobs WHERE dataset_id = 'sales'",
			"SELECT idem_key FROM fastygo_idempotency WHERE dataset_id = 'sales'",
		} {
			if s := privacyRows(t, rt, q); strings.Contains(s, "retention.person@example.test") {
				t.Errorf("expired intake PII remains: %s", s)
			}
		}
		got, err = rt.Svc.GetRecord(ctx, admin, "sales", "intake", rec.ID)
		must(t, err)
		if got.Data["subject"] != "Retention request" {
			t.Errorf("non-PII data lost: %v", got.Data)
		}
	})
}

func markSalesSubjectPII(t *testing.T, rt *Runtime, fields ...string) {
	t.Helper()
	ctx := context.Background()
	admin := domain.OfflinePrincipal{}
	all, err := rt.Svc.ListDatasets(ctx, admin)
	must(t, err)
	for _, d := range all {
		if d.ID != "sales" {
			continue
		}
		var m map[string]any
		must(t, json.Unmarshal(d.EntityModel, &m))
		for _, c := range m["collections"].([]any) {
			cm := c.(map[string]any)
			for _, f := range cm["fields"].([]any) {
				fm := f.(map[string]any)
				for _, field := range fields {
					if fmt.Sprint(cm["name"])+"."+fmt.Sprint(fm["name"]) == field {
						fm["pii"] = true
					}
				}
			}
		}
		b, err := json.Marshal(m)
		must(t, err)
		_, err = rt.Svc.SetDatasetSchema(ctx, admin, "sales", b)
		must(t, err)
	}
}

func salesPII(t *testing.T, rt *Runtime) map[string]map[string]bool {
	t.Helper()
	all, err := rt.Svc.ListDatasets(context.Background(), domain.OfflinePrincipal{})
	must(t, err)
	for _, d := range all {
		if d.ID == "sales" {
			return piiFlags(d.EntityModel)
		}
	}
	t.Fatal("sales dataset missing")
	return nil
}

func TestStartupPIISyncRefusesAndApprovesUnflagging(t *testing.T) {
	for _, mode := range []string{"dev", "production"} {
		t.Run(mode, func(t *testing.T) {
			dir := devEnv(t)
			t.Setenv("ADMINITY_PII_UNFLAG", "")
			t.Setenv("ADMINITY_PII_UNFLAG_FILE", "")
			ctx := context.Background()
			rt, err := Open(ctx, nil)
			must(t, err)
			markSalesSubjectPII(t, rt, "intake.subject", "intake.message")
			must(t, rt.Close())

			t.Setenv("ADMINITY_ENV", mode)
			if rt, err := Open(ctx, nil); err == nil {
				rt.Close()
				t.Fatal("startup succeeded despite unapproved PII removal")
			} else if !strings.Contains(err.Error(), "sales.intake.subject") || !strings.Contains(err.Error(), "ADMINITY_PII_UNFLAG") {
				t.Fatalf("unclear startup error: %v", err)
			}

			// Partial approval must fail without removing any flag.
			t.Setenv("ADMINITY_PII_UNFLAG", "intake.subject")
			if rt, err := Open(ctx, nil); err == nil {
				rt.Close()
				t.Fatal("startup succeeded with only partial approval")
			}
			stores, err := OpenStores(ctx)
			must(t, err)
			flags := salesPII(t, stores)
			if !flags["intake"]["subject"] || !flags["intake"]["message"] {
				t.Errorf("failed startup removed PII flags: %v", flagList(flags))
			}
			must(t, stores.Close())

			migration := filepath.Join(dir, "pii-unflag.txt")
			must(t, os.WriteFile(migration, []byte(`# actor: alice
intake.subject
intake.message
`), 0o600))
			rt, err = Open(ctx, nil)
			must(t, err)
			defer rt.Close()
			confirmPendingPIIForTest(t, rt)
			flags = salesPII(t, rt)
			if flags["intake"]["subject"] || flags["intake"]["message"] {
				t.Errorf("approved removals were not applied: %v", flagList(flags))
			}
			if !flags["contacts"]["email"] || !flags["intake"]["contactName"] {
				t.Errorf("other PII flags lost: %v", flagList(flags))
			}
		})
	}
}
