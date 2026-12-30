package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/service"
)

// syncPresetPII copies "pii": true flags from the CRM sales preset onto existing datasets.
// It only adds flags. Removing one requires an explicit approval naming dataset.collection.field
// in ADMINITY_PII_UNFLAG (comma-separated) or in a migration file (ADMINITY_PII_UNFLAG_FILE,
// or <ADMINITY_DATA>/pii-unflag.txt), one dataset.collection.field per line.
func syncPresetPII(ctx context.Context, svc *service.CoreService) error {
	return syncPIIModel(ctx, svc, sales.EntityModel())
}

func piiUnflagApprovals() (map[string]bool, error) {
	approved := map[string]bool{}
	for _, item := range strings.Split(os.Getenv("ADMINITY_PII_UNFLAG"), ",") {
		if item = strings.TrimSpace(item); item != "" {
			approved[item] = true
		}
	}
	file := strings.TrimSpace(os.Getenv("ADMINITY_PII_UNFLAG_FILE"))
	explicit := file != ""
	if !explicit {
		file = filepath.Join(DataDir(), "pii-unflag.txt")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		if !explicit && errors.Is(err, os.ErrNotExist) {
			return approved, nil
		}
		return nil, fmt.Errorf("read PII migration file: %w", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		line, _, _ = strings.Cut(line, "#")
		if line = strings.TrimSpace(line); line != "" {
			approved[line] = true
		}
	}
	return approved, nil
}

type piiCollection struct {
	Name   string `json:"name"`
	PII    bool   `json:"pii"`
	Fields []struct {
		Name string `json:"name"`
		PII  bool   `json:"pii"`
	} `json:"fields"`
}
type piiSchema struct {
	Collections []piiCollection `json:"collections"`
}

// piiRemovals lists existing PII markers that the source model no longer marks as PII.
// Fields and collections absent from the source model are custom and stay protected.
func piiRemovals(existing, model json.RawMessage) ([]string, error) {
	var have, want piiSchema
	if err := json.Unmarshal(existing, &have); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(model, &want); err != nil {
		return nil, err
	}
	var out []string
	for _, c := range have.Collections {
		for _, w := range want.Collections {
			if c.Name != w.Name {
				continue
			}
			if c.PII && !w.PII {
				out = append(out, c.Name)
			}
			for _, f := range c.Fields {
				if !f.PII {
					continue
				}
				for _, wf := range w.Fields {
					if f.Name == wf.Name && !wf.PII {
						out = append(out, c.Name+"."+f.Name)
					}
				}
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

func syncPIIModel(ctx context.Context, svc *service.CoreService, model json.RawMessage) error {
	admin := domain.OfflinePrincipal{}
	approved, err := piiUnflagApprovals()
	if err != nil {
		return err
	}
	want := piiFlags(model)
	all, err := svc.ListDatasets(ctx, admin)
	if err != nil {
		return err
	}
	type change struct {
		id   string
		next json.RawMessage
	}
	var changes []change
	var denied []string
	for _, d := range all {
		if (d.ID != "sales" && d.ID != "sales_eu") || len(d.EntityModel) == 0 {
			continue
		}
		removals, err := piiRemovals(d.EntityModel, model)
		if err != nil {
			return fmt.Errorf("sync PII flags for dataset %q: %w", d.ID, err)
		}
		var remove []string
		for _, r := range removals {
			if approved[d.ID+"."+r] {
				remove = append(remove, r)
			} else {
				denied = append(denied, d.ID+"."+r)
			}
		}
		next, changed, err := applyPIIFlags(d.EntityModel, want)
		if err != nil {
			return err
		}
		if len(remove) > 0 {
			next, err = removePIIFlags(next, remove)
			if err != nil {
				return err
			}
			changed = true
		}
		if changed {
			changes = append(changes, change{id: d.ID, next: next})
		}
	}
	if len(denied) > 0 {
		sort.Strings(denied)
		return fmt.Errorf("PII flag sync refused: existing dataset marks fields as pii that EntityModel no longer marks as pii: %s; restore the pii flags in EntityModel or approve removal with ADMINITY_PII_UNFLAG=%s or a PII migration file",
			strings.Join(denied, ", "), strings.Join(denied, ","))
	}
	for _, c := range changes {
		if _, err := svc.SetDatasetSchema(ctx, admin, c.id, c.next); err != nil {
			return err
		}
	}
	return nil
}

func removePIIFlags(raw json.RawMessage, remove []string) (json.RawMessage, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	drop := map[string]bool{}
	for _, r := range remove {
		drop[r] = true
	}
	cols, _ := m["collections"].([]any)
	for _, c := range cols {
		cm, _ := c.(map[string]any)
		name, _ := cm["name"].(string)
		if drop[name] {
			delete(cm, "pii")
		}
		fields, _ := cm["fields"].([]any)
		for _, f := range fields {
			fm, _ := f.(map[string]any)
			fn, _ := fm["name"].(string)
			if drop[name+"."+fn] {
				delete(fm, "pii")
			}
		}
	}
	return json.Marshal(m)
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
