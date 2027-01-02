package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/fastygo/core/appkit"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/service"
	"github.com/fastygo/server/pkg/store/sqlstore"
)

var piiFieldName = regexp.MustCompile("^[A-Za-z0-9_-]+[.][A-Za-z0-9_-]+$")

type piiApprovals struct {
	fields map[string]bool
	source string
	actor  string
}

// syncPresetPII adds preset PII flags without removing any. Removing flags requires
// a runtime, which records each one-time approval in _entity_meta.
func syncPresetPII(ctx context.Context, svc *service.CoreService) error {
	return syncPIIModel(ctx, svc, nil, sales.EntityModel())
}

func (rt *Runtime) syncPII(ctx context.Context) error {
	return syncPIIModel(deferPIIUnflag(ctx), rt.Svc, rt.sqlStore, sales.EntityModel())
}

// piiUnflagApprovals reads the migration file first. ADMINITY_PII_UNFLAG is used only
// when there is no migration file.
func piiUnflagApprovals() (piiApprovals, error) {
	out := piiApprovals{fields: map[string]bool{}}
	file := strings.TrimSpace(os.Getenv("ADMINITY_PII_UNFLAG_FILE"))
	explicit := file != ""
	if !explicit {
		file = filepath.Join(DataDir(), "pii-unflag.txt")
	}
	b, err := os.ReadFile(file)
	var entries []string
	switch {
	case err == nil:
		out.source = "migration-file:" + file
		for _, line := range strings.Split(string(b), string(rune(10))) {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") {
				directive := strings.TrimSpace(strings.TrimPrefix(line, "#"))
				if strings.HasPrefix(directive, "actor:") {
					out.actor = strings.TrimSpace(strings.TrimPrefix(directive, "actor:"))
				}
				continue
			}
			line, _, _ = strings.Cut(line, "#")
			if line = strings.TrimSpace(line); line != "" {
				entries = append(entries, line)
			}
		}
	case !explicit && errors.Is(err, os.ErrNotExist):
		out.source = "env:ADMINITY_PII_UNFLAG"
		if v := strings.TrimSpace(os.Getenv("ADMINITY_PII_UNFLAG")); v != "" {
			entries = strings.Split(v, ",")
		}
	default:
		return out, fmt.Errorf("read PII migration file: %w", err)
	}
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if !piiFieldName.MatchString(entry) {
			return out, fmt.Errorf("invalid PII unflag approval %q in %s: only specific collection.field entries such as contacts.phone are allowed", entry, out.source)
		}
		out.fields[entry] = true
	}
	if out.actor == "" {
		out.actor = "unknown"
		if u, err := user.Current(); err == nil && u.Username != "" {
			out.actor = u.Username
		}
	}
	return out, nil
}

type piiModeKey struct{}

// piiMode controls when approved removals are applied.
// A nil mode applies them, which only a confirmed administrator request may do at runtime.
type piiMode struct {
	readOnly bool
	pending  []string
	actor    string
}

type piiAuditKey struct{ dataset, field string }

func loadPIIAudit(ctx context.Context, st appkit.SQLStore, create bool) (map[piiAuditKey]bool, error) {
	recorded := map[piiAuditKey]bool{}
	if st == nil {
		return recorded, nil
	}
	db := st.DB()
	if create {
		release, err := appkit.EnterWriteGate(ctx)
		if err != nil {
			return nil, err
		}
		_, err = db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS _entity_meta (dataset_id VARCHAR(255) NOT NULL, field VARCHAR(255) NOT NULL, action VARCHAR(64) NOT NULL, actor TEXT NOT NULL, source TEXT NOT NULL, changed_at VARCHAR(64) NOT NULL, applied INTEGER NOT NULL, PRIMARY KEY (dataset_id, field, action))")
		release()
		if err != nil {
			return nil, fmt.Errorf("create _entity_meta: %w", err)
		}
	}
	var exists int
	probe := "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = '_entity_meta'"
	switch st.Dialect().Name() {
	case "postgres":
		probe = "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = '_entity_meta'"
	}
	if err := db.QueryRowContext(ctx, probe).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check _entity_meta: %w", err)
	}
	if exists == 0 {
		return recorded, nil
	}
	rows, err := db.QueryContext(ctx, "SELECT dataset_id, field, applied FROM _entity_meta WHERE action = 'pii_unflag'")
	if err != nil {
		return nil, fmt.Errorf("read _entity_meta: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var k piiAuditKey
		var applied int
		if err := rows.Scan(&k.dataset, &k.field, &applied); err != nil {
			return nil, err
		}
		// false means the recorded removal was interrupted and still has to be applied.
		recorded[k] = applied != 0
	}
	return recorded, rows.Err()
}

func modelFields(raw json.RawMessage) map[string]bool {
	out := map[string]bool{}
	var m piiSchema
	if json.Unmarshal(raw, &m) != nil {
		return out
	}
	for _, c := range m.Collections {
		for _, f := range c.Fields {
			out[c.Name+"."+f.Name] = true
		}
	}
	return out
}

func syncPIIModel(ctx context.Context, svc *service.CoreService, st appkit.SQLStore, model json.RawMessage) error {
	admin := domain.OfflinePrincipal{}
	all, err := svc.ListDatasets(ctx, admin)
	if err != nil {
		return err
	}
	approvals, err := piiUnflagApprovals()
	if err != nil {
		return err
	}
	known := modelFields(model)
	for _, d := range all {
		if d.ID == "sales" || d.ID == "sales_eu" {
			for f := range modelFields(d.EntityModel) {
				known[f] = true
			}
		}
	}
	var unknown []string
	for f := range approvals.fields {
		if !known[f] {
			unknown = append(unknown, f)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return fmt.Errorf("invalid PII unflag approval in %s: unknown field(s) %s; use specific collection.field entries such as contacts.phone", approvals.source, strings.Join(unknown, ", "))
	}
	audit, err := loadPIIAudit(ctx, st, false)
	if err != nil {
		return err
	}
	want := piiFlags(model)
	type change struct {
		id   string
		next json.RawMessage
	}
	var changes []change
	var denied []string
	var fresh []piiAuditKey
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
			k := piiAuditKey{dataset: d.ID, field: r}
			applied, recorded := audit[k]
			switch {
			case recorded && !applied:
				// Finish an interrupted removal recorded by a previous request.
				remove = append(remove, r)
			case !recorded && approvals.fields[r] && st != nil:
				remove = append(remove, r)
				fresh = append(fresh, k)
			default:
				denied = append(denied, d.ID+"."+r)
			}
		}
		if mode, _ := ctx.Value(piiModeKey{}).(*piiMode); mode != nil && mode.actor == "" {
			for _, r := range remove {
				mode.pending = append(mode.pending, d.ID+"."+r)
			}
			remove = nil
			for i := len(fresh) - 1; i >= 0; i-- {
				if fresh[i].dataset == d.ID {
					fresh = append(fresh[:i], fresh[i+1:]...)
				}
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
		return fmt.Errorf("PII flag sync refused: existing dataset marks fields as pii that EntityModel no longer marks as pii: %s; restore the pii flags in EntityModel or add a new one-time approval for the collection.field in the PII migration file (primary) or ADMINITY_PII_UNFLAG (fallback); previously applied approvals cannot be reused",
			strings.Join(denied, ", "))
	}
	mode, _ := ctx.Value(piiModeKey{}).(*piiMode)
	if mode != nil && mode.readOnly {
		return nil
	}
	if mode != nil && mode.actor != "" {
		// Keep the approval actor and record the administrator who confirmed the removal.
		approvals.source += "; confirmed-by:" + mode.actor
	}
	if st != nil {
		q := func(s string) string { return sqlstore.Rebind(s, st.Dialect()) }
		if len(fresh) > 0 {
			if _, err := loadPIIAudit(ctx, st, true); err != nil {
				return err
			}
			release, err := appkit.EnterWriteGate(ctx)
			if err != nil {
				return err
			}
			defer release()
			tx, err := st.DB().BeginTx(ctx, nil)
			if err != nil {
				return err
			}
			defer tx.Rollback()
			now := time.Now().UTC().Format(time.RFC3339Nano)
			for _, k := range fresh {
				if _, err := tx.ExecContext(ctx, q("INSERT INTO _entity_meta (dataset_id, field, action, actor, source, changed_at, applied) VALUES (?, ?, 'pii_unflag', ?, ?, ?, 0)"),
					k.dataset, k.field, approvals.actor, approvals.source, now); err != nil {
					return fmt.Errorf("record PII unflag in _entity_meta: %w", err)
				}
			}
			if err := tx.Commit(); err != nil {
				return err
			}
		}
		for _, c := range changes {
			if _, err := svc.SetDatasetSchema(ctx, admin, c.id, c.next); err != nil {
				return err
			}
		}
		if mode == nil || mode.actor != "" {
			for k, applied := range audit {
				if !applied {
					fresh = append(fresh, k)
				}
			}
		}
		for _, k := range fresh {
			release, err := appkit.EnterWriteGate(ctx)
			if err != nil {
				return err
			}
			_, err = st.DB().ExecContext(ctx, q("UPDATE _entity_meta SET applied = 1 WHERE dataset_id = ? AND field = ? AND action = 'pii_unflag'"), k.dataset, k.field)
			release()
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("complete PII unflag in _entity_meta: %w", err)
			}
		}
		return nil
	}
	for _, c := range changes {
		if _, err := svc.SetDatasetSchema(ctx, admin, c.id, c.next); err != nil {
			return err
		}
	}
	return nil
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
