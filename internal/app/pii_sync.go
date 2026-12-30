package app

import (
	"context"
	"encoding/json"

	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/service"
)

// syncPresetPII copies "pii": true flags from the CRM sales preset onto datasets
// that were created from an older preset. Only the pii flag is added; every other
// part of the stored schema is kept. The panel history scrub is keyed on the set
// of PII fields, so it re-runs on the next history read once a flag is added.
func syncPresetPII(ctx context.Context, svc *service.CoreService) error {
	admin := domain.OfflinePrincipal{}
	want := piiFlags(sales.EntityModel())
	if len(want) == 0 {
		return nil
	}
	all, err := svc.ListDatasets(ctx, admin)
	if err != nil {
		return err
	}
	for _, d := range all {
		if (d.ID != "sales" && d.ID != "sales_eu") || len(d.EntityModel) == 0 {
			continue
		}
		next, changed, err := applyPIIFlags(d.EntityModel, want)
		if err != nil {
			return err
		}
		if !changed {
			continue
		}
		if _, err := svc.SetDatasetSchema(ctx, admin, d.ID, next); err != nil {
			return err
		}
	}
	return nil
}

// piiFlags returns collection -> field -> true for every field marked pii.
func piiFlags(raw json.RawMessage) map[string]map[string]bool {
	var m struct {
		Collections []struct {
			Name   string `json:"name"`
			Fields []struct {
				Name string `json:"name"`
				PII  bool   `json:"pii"`
			} `json:"fields"`
		} `json:"collections"`
	}
	out := map[string]map[string]bool{}
	if json.Unmarshal(raw, &m) != nil {
		return out
	}
	for _, c := range m.Collections {
		for _, f := range c.Fields {
			if f.PII {
				if out[c.Name] == nil {
					out[c.Name] = map[string]bool{}
				}
				out[c.Name][f.Name] = true
			}
		}
	}
	return out
}

func applyPIIFlags(raw json.RawMessage, want map[string]map[string]bool) (json.RawMessage, bool, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, false, err
	}
	changed := false
	cols, _ := m["collections"].([]any)
	for _, c := range cols {
		cm, _ := c.(map[string]any)
		name, _ := cm["name"].(string)
		fields, _ := cm["fields"].([]any)
		for _, f := range fields {
			fm, _ := f.(map[string]any)
			fn, _ := fm["name"].(string)
			if want[name][fn] && fm["pii"] != true {
				fm["pii"] = true
				changed = true
			}
		}
	}
	if !changed {
		return raw, false, nil
	}
	out, err := json.Marshal(m)
	return out, true, err
}
