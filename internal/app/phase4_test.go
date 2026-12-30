//go:build !cms

package app

import (
	"context"
	"net/http"
	"testing"
)

func TestCRMFilterChoicesAndDashboards(t *testing.T) {
	devEnv(t)
	rt, err := Open(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	c := &apiClient{t: t, h: rt.Panel.Handler()}
	c.login()
	_, meta := c.do(http.MethodGet, "/admin/api/meta", nil)
	for _, r := range meta["resources"].([]any) {
		rm := r.(map[string]any)
		if rm["collection"] != "deals" || rm["dataset"] != "sales" {
			continue
		}
		for _, f := range rm["fields"].([]any) {
			fm := f.(map[string]any)
			switch fm["name"] {
			case "stage":
				if ch, _ := fm["filterChoices"].([]any); len(ch) != 5 {
					t.Errorf("stage choices = %v", fm["filterChoices"])
				}
			case "pipeline", "status":
				if ch, _ := fm["filterChoices"].([]any); len(ch) == 0 {
					t.Errorf("%v choices missing", fm["name"])
				}
			case "amount":
				if fm["format"] != "money" {
					t.Errorf("amount format = %v", fm["format"])
				}
			}
		}
	}
	w, out := c.do(http.MethodGet, "/admin/api/dashboards", nil)
	if w.Code != 200 || len(out["dashboards"].([]any)) != 1 {
		t.Fatalf("dashboards: %d %s", w.Code, w.Body)
	}
	w, out = c.do(http.MethodGet, "/admin/api/dashboards/crm/widgets/by-stage", nil)
	if w.Code != 200 || out["result"] == nil {
		t.Fatalf("widget: %d %s", w.Code, w.Body)
	}
	w, out = c.do(http.MethodGet, "/admin/api/resources/sales/deals/aggregate?op=sum&field=amount&groupBy=currency", nil)
	if w.Code != 200 || out["count"].(float64) == 0 {
		t.Fatalf("aggregate: %d %s", w.Code, w.Body)
	}
	w, _ = c.do(http.MethodGet, "/admin/api/resources/sales/deals/aggregate?op=sum&field=amount", nil)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sum of money without currency grouping: %d %s, want 422", w.Code, w.Body)
	}
	w, out = c.do(http.MethodGet, "/admin/api/dashboards/crm/widgets/amount", nil)
	if w.Code != 200 || out["result"] == nil {
		t.Fatalf("amount widget: %d %s", w.Code, w.Body)
	}
}
