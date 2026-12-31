package app

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func confirmPendingPIIForTest(t *testing.T, rt *Runtime) {
	t.Helper()
	ctx := context.Background()
	before := strings.Join(flagList(salesPII(t, rt)), ",")
	pending, err := rt.pendingPIIUnflags(ctx)
	must(t, err)
	if len(pending) == 0 {
		t.Fatal("approved PII removals are not pending")
	}
	if !DevMode() {
		must(t, rt.applyPIIUnflags(ctx, "admin"))
		return
	}
	c := &apiClient{t: t, h: rt.Panel.Handler()}
	c.login()
	w, _ := c.do(http.MethodPost, "/admin/api/pii/unflag", nil)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "password_confirmation_required") {
		t.Fatalf("unconfirmed PII removal: %d %s", w.Code, w.Body)
	}
	audit, err := loadPIIAudit(ctx, rt.sqlStore, false)
	must(t, err)
	for _, field := range pending {
		for k := range audit {
			if k.dataset+"."+k.field == field {
				t.Errorf("pending removal %s was recorded before confirmation", field)
			}
		}
	}
	if after := strings.Join(flagList(salesPII(t, rt)), ","); after != before {
		t.Fatalf("unconfirmed request changed PII flags: before %s after %s", before, after)
	}
	w, _ = c.do(http.MethodPost, "/admin/api/auth/confirm", []byte(`{"password":"admin@123"}`))
	if w.Code != http.StatusOK {
		t.Fatalf("confirm: %d %s", w.Code, w.Body)
	}
	w, _ = c.do(http.MethodPost, "/admin/api/pii/unflag", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("confirmed PII removal: %d %s", w.Code, w.Body)
	}
	pending, err = rt.pendingPIIUnflags(ctx)
	must(t, err)
	if len(pending) != 0 {
		t.Fatalf("still pending: %v", pending)
	}
}
