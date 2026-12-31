package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/crm/pkg/crm"
)

func TestPIIUnflagIsRecordedOnce(t *testing.T) {
	privacyDBs(t, func(t *testing.T) {
		dir := devEnv(t)
		t.Setenv("ADMINITY_PII_UNFLAG", "")
		t.Setenv("ADMINITY_PII_UNFLAG_FILE", "")
		ctx := context.Background()
		rt, err := Open(ctx, nil)
		must(t, err)
		markSalesSubjectPII(t, rt, "intake.subject", "intake.message")
		must(t, rt.Close())

		failStart := func(want string) {
			t.Helper()
			r, err := Open(ctx, nil)
			if err == nil {
				r.Close()
				t.Fatalf("startup succeeded, want error containing %q", want)
			}
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("startup error = %v, want %q", err, want)
			}
		}
		for _, bad := range []string{"*", "true", "contacts.*", "phone", "sales.intake.subject", "intake.nonexistent", "intake.subject,"} {
			t.Setenv("ADMINITY_PII_UNFLAG", bad)
			failStart("invalid PII unflag approval")
		}

		migration := filepath.Join(dir, "pii-unflag.txt")
		before := time.Now().UTC().Add(-time.Second)
		writeMigration := func(fields ...string) {
			content := "# actor: alice" + string(rune(10)) + strings.Join(fields, string(rune(10))) + string(rune(10))
			must(t, os.WriteFile(migration, []byte(content), 0o600))
		}
		writeMigration("intake.subject")

		// The migration file is primary: the environment fallback does not add approvals.
		t.Setenv("ADMINITY_PII_UNFLAG", "intake.message")
		failStart("sales.intake.message")

		t.Setenv("ADMINITY_PII_UNFLAG", "")
		writeMigration("intake.subject", "intake.message", "intake.subject")
		rt, err = Open(ctx, nil)
		must(t, err)
		confirmPendingPIIForTest(t, rt)
		query := "SELECT dataset_id, field, action, actor, source, changed_at, applied FROM _entity_meta ORDER BY dataset_id, field"
		audit := privacyRows(t, rt, query)
		if n := privacyRows(t, rt, "SELECT COUNT(*) FROM _entity_meta"); !strings.HasPrefix(n, "2 ") {
			t.Fatalf("audit rows = %s, want 2: %s", n, audit)
		}
		for _, want := range []string{"sales", "intake.subject", "intake.message", "pii_unflag", "alice", "migration-file:" + migration} {
			if !strings.Contains(audit, want) {
				t.Errorf("audit missing %q: %s", want, audit)
			}
		}
		var changed string
		must(t, rt.sqlStore.DB().QueryRow("SELECT changed_at FROM _entity_meta WHERE field = 'intake.subject'").Scan(&changed))
		when, err := time.Parse(time.RFC3339Nano, changed)
		must(t, err)
		if when.Before(before) || when.After(time.Now().UTC().Add(time.Second)) {
			t.Errorf("unexpected audit time %s", changed)
		}
		must(t, rt.Close())

		// A later start with no new fields leaves the audit unchanged.
		rt, err = Open(ctx, nil)
		must(t, err)
		if got := privacyRows(t, rt, query); got != audit {
			t.Errorf("restart changed audit: before %s after %s", audit, got)
		}
		if flags := salesPII(t, rt); flags["intake"]["subject"] || flags["intake"]["message"] {
			t.Errorf("approved removals lost: %v", flagList(flags))
		}
		// Protect the field again: the consumed approval must not remove it.
		markSalesSubjectPII(t, rt, "intake.subject")
		must(t, rt.Close())
		failStart("sales.intake.subject")

		// Switching to the fallback does not reuse a consumed approval.
		must(t, os.Remove(migration))
		t.Setenv("ADMINITY_PII_UNFLAG", "intake.subject")
		failStart("sales.intake.subject")

		rt, err = OpenStores(ctx)
		must(t, err)
		defer rt.Close()
		if !salesPII(t, rt)["intake"]["subject"] {
			t.Error("consumed approval removed a restored PII flag")
		}
		if got := privacyRows(t, rt, query); got != audit {
			t.Errorf("consumed approval changed audit: %s", got)
		}
	})
}

func TestPIIUnflagEnvironmentFallback(t *testing.T) {
	privacyDBs(t, func(t *testing.T) {
		t.Setenv("ADMINITY_PII_UNFLAG_FILE", "")
		t.Setenv("ADMINITY_PII_UNFLAG", "intake.subject")
		ctx := context.Background()
		rt, err := Open(ctx, nil)
		must(t, err)
		markSalesSubjectPII(t, rt, "intake.subject")
		must(t, rt.Close())

		rt, err = Open(ctx, nil)
		must(t, err)
		defer rt.Close()
		confirmPendingPIIForTest(t, rt)
		if salesPII(t, rt)["intake"]["subject"] {
			t.Fatal("fallback approval was not applied")
		}
		var source, actor, changed string
		var applied int
		must(t, rt.sqlStore.DB().QueryRow("SELECT source, actor, changed_at, applied FROM _entity_meta WHERE dataset_id = 'sales' AND field = 'intake.subject'").Scan(&source, &actor, &changed, &applied))
		if source != "env:ADMINITY_PII_UNFLAG; confirmed-by:admin" || actor == "" || changed == "" || applied != 1 {
			t.Errorf("audit = %q %q %q %d", source, actor, changed, applied)
		}
	})
}

func TestIntakeRetentionSingleSource(t *testing.T) {
	devEnv(t)
	ctx := context.Background()
	t.Setenv("ADMINITY_INTAKE_RETENTION", "")
	for _, tc := range []struct {
		value string
		want  time.Duration
	}{
		{"", crm.DefaultIntakeRetention},
		{"7d", 7 * 24 * time.Hour},
		{"0", 0},
	} {
		t.Setenv("CRM_INTAKE_RETENTION", tc.value)
		rt, err := OpenStores(ctx)
		must(t, err)
		got := rt.crm.IntakeRetention()
		rt.Close()
		if got != tc.want {
			t.Errorf("CRM_INTAKE_RETENTION=%q: got %v, want %v", tc.value, got, tc.want)
		}
	}
	t.Setenv("CRM_INTAKE_RETENTION", "invalid")
	if rt, err := OpenStores(ctx); err == nil {
		rt.Close()
		t.Fatal("invalid CRM retention did not fail startup")
	} else if !strings.Contains(err.Error(), "CRM_INTAKE_RETENTION") {
		t.Errorf("unclear error: %v", err)
	}

	t.Setenv("CRM_INTAKE_RETENTION", "7d")
	t.Setenv("ADMINITY_INTAKE_RETENTION", "3d")
	if rt, err := OpenStores(ctx); err == nil {
		rt.Close()
		t.Fatal("removed retention alias did not fail startup")
	} else if !strings.Contains(err.Error(), "set CRM_INTAKE_RETENTION instead") {
		t.Errorf("unclear error: %v", err)
	}
}
