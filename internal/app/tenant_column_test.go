package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
	"github.com/fastygo/server/pkg/domain"
)

func TestSharedDatasetColumnTenancyForCRMActions(t *testing.T) {
	devEnv(t)
	ctx := context.Background()
	rt, err := OpenStores(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := SeedDemo(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	if err := MountCRM(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	admin := domain.OfflinePrincipal{}
	var ds domain.Dataset
	dslist, err := rt.Svc.ListDatasets(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dslist {
		if d.ID == "sales" {
			ds = d
		}
	}
	model := strings.Replace(string(ds.EntityModel), `{"name": "title", "type": "string", "required": true}`, `{"name": "title", "type": "string", "required": true}, {"name": "team_id", "type": "string"}`, 1)
	ds.EntityModel = []byte(model)
	if _, err := rt.Svc.CreateDataset(ctx, admin, ds); err != nil {
		t.Fatal(err)
	}
	for id, team := range map[string]string{"deal-01": "alpha", "deal-02": "beta"} {
		rec, err := rt.Svc.GetRecord(ctx, admin, "sales", "deals", id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := rt.Svc.PatchRecord(ctx, admin, "sales", "deals", id, map[string]any{"team_id": team}, rec.Version); err != nil {
			t.Fatalf("set team on %s: %v", id, err)
		}
	}
	rt.Panel = panel.New(rt.Svc, rt.Meta, panel.Config{
		Path: "/admin", Dev: true, DataDir: DataDir(), Media: rt.media, Users: rt.Users, Tokens: rt.Tokens,
		Tenancy: &panel.Tenancy{
			Column:       "team_id",
			TenantScoped: profileTenantScoped(),
			Of: func(context.Context, meta.Session) []panel.Tenant {
				return []panel.Tenant{{ID: "alpha", Name: "Alpha"}, {ID: "beta", Name: "Beta"}}
			},
		},
	})
	registerCRMRoutes(rt)
	if err := rt.Panel.SeedRoles(ctx); err != nil {
		t.Fatal(err)
	}
	h := appHandler(rt)
	c := &apiClient{t: t, h: h}
	c.login()

	stage := func(id string) any {
		rec, err := rt.Svc.GetRecord(ctx, admin, "sales", "deals", id)
		if err != nil {
			t.Fatal(err)
		}
		return rec.Data["stage"]
	}
	before := stage("deal-02")

	w, _ := c.do(http.MethodPost, "/admin/api/modules/crm/sales/stage-transition", []byte(`{"recordId":"deal-02","toStage":"qualified"}`))
	if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), "beta") {
		t.Fatalf("REST other-tenant record: %d %s, want 404", w.Code, w.Body)
	}
	wMissing, _ := c.do(http.MethodPost, "/admin/api/modules/crm/sales/stage-transition", []byte(`{"recordId":"deal-missing","toStage":"qualified"}`))
	if wMissing.Code != http.StatusNotFound {
		t.Fatalf("REST missing record: %d %s", wMissing.Code, wMissing.Body)
	}
	if stage("deal-02") != before {
		t.Fatalf("other tenant record changed")
	}
	w, _ = c.do(http.MethodPost, "/admin/api/modules/crm/sales/timeline", []byte(`{"dealId":"deal-02"}`))
	if w.Code != http.StatusNotFound {
		t.Fatalf("REST timeline other tenant: %d %s", w.Code, w.Body)
	}
	w, _ = c.do(http.MethodPost, "/admin/api/modules/crm/sales/stage-transition", []byte(`{"recordId":"deal-01","toStage":"qualified"}`))
	if w.Code != http.StatusOK {
		t.Fatalf("REST own record: %d %s", w.Code, w.Body)
	}

	_, out := mcpCall(t, h, c, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"crm.stage.transition","arguments":{"datasetId":"sales","input":{"recordId":"deal-02","toStage":"qualified"}}}}`)
	if out["error"] == nil || stage("deal-02") != before || !strings.Contains(fmt.Sprint(out["error"]), "not found") {
		t.Fatalf("MCP other-tenant record: %v", out)
	}
	_, out = mcpCall(t, h, c, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"crm.timeline.list","arguments":{"datasetId":"sales","input":{"recordId":"deal-02"}}}}`)
	if out["error"] == nil {
		t.Fatalf("MCP timeline other tenant: %v", out)
	}

	// tenant column cannot be changed through patch.
	rec, _ := rt.Svc.GetRecord(ctx, admin, "sales", "deals", "deal-01")
	w, _ = c.do(http.MethodPatch, "/admin/api/resources/sales/deals/records/deal-01", []byte(`{"version":`+jsonNumber(rec.Version)+`,"data":{"team_id":"beta"}}`))
	rec, _ = rt.Svc.GetRecord(ctx, admin, "sales", "deals", "deal-01")
	if rec.Data["team_id"] != "alpha" {
		t.Fatalf("patch changed tenant column: %d %s %v", w.Code, w.Body, rec.Data["team_id"])
	}

	// List totals count only the active tenant.
	_, list := c.do(http.MethodGet, "/admin/api/resources/sales/deals/records?q=e", nil)
	if total, ok := list["total"].(float64); !ok || int(total) != 1 {
		t.Fatalf("filtered list total = %v, want 1 (%v)", list["total"], list["records"])
	}
	_, list = c.do(http.MethodGet, "/admin/api/resources/sales/deals/records", nil)
	if total, ok := list["total"].(float64); !ok || int(total) != 1 {
		t.Fatalf("list total = %v, want 1", list["total"])
	}
}

func jsonNumber(v int64) string { return strconv.FormatInt(v, 10) }

// TestStaleScanLeavesOtherTenantRecordsUnchanged checks the dataset-wide stale scan over REST and MCP.
// The CRM stale scan is read-only (it lists records and writes nothing), and this test pins that
// the other tenant's records keep their version and fields.
func TestStaleScanLeavesOtherTenantRecordsUnchanged(t *testing.T) {
	devEnv(t)
	ctx := context.Background()
	rt, err := OpenStores(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := SeedDemo(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	if err := MountCRM(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	admin := domain.OfflinePrincipal{}
	var ds domain.Dataset
	dslist, err := rt.Svc.ListDatasets(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dslist {
		if d.ID == "sales" {
			ds = d
		}
	}
	ds.EntityModel = []byte(strings.Replace(string(ds.EntityModel), `{"name": "title", "type": "string", "required": true}`, `{"name": "title", "type": "string", "required": true}, {"name": "team_id", "type": "string"}`, 1))
	if _, err := rt.Svc.CreateDataset(ctx, admin, ds); err != nil {
		t.Fatal(err)
	}
	for id, team := range map[string]string{"deal-01": "alpha", "deal-02": "beta", "deal-03": "beta"} {
		rec, err := rt.Svc.GetRecord(ctx, admin, "sales", "deals", id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := rt.Svc.PatchRecord(ctx, admin, "sales", "deals", id, map[string]any{"team_id": team, "lastActivityAt": "2020-01-01T00:00:00Z"}, rec.Version); err != nil {
			t.Fatal(err)
		}
	}
	rt.Panel = panel.New(rt.Svc, rt.Meta, panel.Config{
		Path: "/admin", Dev: true, DataDir: DataDir(), Media: rt.media, Users: rt.Users, Tokens: rt.Tokens,
		Tenancy: &panel.Tenancy{
			Column:       "team_id",
			TenantScoped: profileTenantScoped(),
			Of: func(context.Context, meta.Session) []panel.Tenant {
				return []panel.Tenant{{ID: "alpha", Name: "Alpha"}, {ID: "beta", Name: "Beta"}}
			},
		},
	})
	registerCRMRoutes(rt)
	if err := rt.Panel.SeedRoles(ctx); err != nil {
		t.Fatal(err)
	}
	h := appHandler(rt)
	c := &apiClient{t: t, h: h}
	c.login()

	snapshot := func() map[string]string {
		out := map[string]string{}
		for _, id := range []string{"deal-02", "deal-03"} {
			rec, err := rt.Svc.GetRecord(ctx, admin, "sales", "deals", id)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(rec.Data)
			out[id] = fmt.Sprintf("v%d %s", rec.Version, b)
		}
		return out
	}
	before := snapshot()

	w, body := c.do(http.MethodPost, "/admin/api/modules/crm/sales/stale-scan", []byte(`{"olderThanDays":1}`))
	if w.Code != http.StatusOK {
		t.Fatalf("REST stale scan: %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "deal-02") || strings.Contains(w.Body.String(), "deal-03") {
		t.Fatalf("REST stale scan returned other tenant records: %s", w.Body)
	}
	_ = body
	w, out := mcpCall(t, h, c, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"crm.stale.scan","arguments":{"datasetId":"sales","input":{"olderThanDays":1}}}}`)
	if out["error"] != nil {
		t.Fatalf("MCP stale scan: %s", w.Body)
	}
	if strings.Contains(w.Body.String(), "deal-02") || strings.Contains(w.Body.String(), "deal-03") {
		t.Fatalf("MCP stale scan returned other tenant records: %s", w.Body)
	}
	if !strings.Contains(w.Body.String(), "deal-01") {
		t.Fatalf("MCP stale scan missed own stale record: %s", w.Body)
	}
	after := snapshot()
	for id, b := range before {
		if after[id] != b {
			t.Fatalf("%s changed by stale scan:\nbefore %s\nafter  %s", id, b, after[id])
		}
	}
}
