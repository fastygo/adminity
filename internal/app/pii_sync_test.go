//go:build !cms

package app

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"testing"

	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
)

func flagList(m map[string]map[string]bool) []string {
	var out []string
	for c, fs := range m {
		for f := range fs {
			out = append(out, c+"."+f)
		}
	}
	sort.Strings(out)
	return out
}

// The design entity spec must mark exactly the same fields as PII as the CRM preset.
func TestDesignEntityPIIMatchesCRMPreset(t *testing.T) {
	raw, err := os.ReadFile("../../design/modules/crm/entity.json")
	if err != nil {
		t.Fatal(err)
	}
	design := flagList(piiFlags(raw))
	preset := flagList(piiFlags(sales.EntityModel()))
	if len(preset) == 0 {
		t.Fatal("preset marks no PII fields")
	}
	if a, b := jsonList(design), jsonList(preset); a != b {
		t.Fatalf("design entity.json PII %s != sales.EntityModel PII %s", a, b)
	}
	for _, want := range []string{"contacts.name", "intake.contactName"} {
		found := false
		for _, f := range preset {
			found = found || f == want
		}
		if !found {
			t.Errorf("%s is not marked pii in sales.EntityModel", want)
		}
	}
}

func jsonList(v []string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Datasets created from an older preset get the new PII flags on the next start.
func TestExistingSalesDatasetsGetPresetPII(t *testing.T) {
	devEnv(t)
	ctx := context.Background()
	rt, err := Open(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	admin := domain.OfflinePrincipal{}
	ds, err := rt.Svc.ListDatasets(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a dataset stored before the name fields were marked PII.
	for _, d := range ds {
		if d.ID != "sales" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(d.EntityModel, &m); err != nil {
			t.Fatal(err)
		}
		for _, c := range m["collections"].([]any) {
			for _, f := range c.(map[string]any)["fields"].([]any) {
				fm := f.(map[string]any)
				if fm["name"] == "name" || fm["name"] == "contactName" {
					delete(fm, "pii")
				}
			}
		}
		old, _ := json.Marshal(m)
		if _, err := rt.Svc.SetDatasetSchema(ctx, admin, "sales", old); err != nil {
			t.Fatal(err)
		}
	}
	if err := syncPresetPII(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	ds, err = rt.Svc.ListDatasets(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if d.ID != "sales" && d.ID != "sales_eu" {
			continue
		}
		got := piiFlags(d.EntityModel)
		if !got["contacts"]["name"] || !got["intake"]["contactName"] {
			t.Errorf("%s: PII flags not synced: %v", d.ID, flagList(got))
		}
	}
}
