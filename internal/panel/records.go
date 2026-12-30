package panel

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fastygo/server/pkg/domain"

	"github.com/fastygo/adminity/internal/meta"
	"github.com/fastygo/adminity/internal/sanitize"
	"github.com/fastygo/adminity/internal/schema"
)

// Row is a record as the panel lists it.
type Row struct {
	ID        string         `json:"id"`
	Version   int64          `json:"version"`
	Data      map[string]any `json:"data"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt *time.Time     `json:"deletedAt,omitempty"`
	DeletedBy string         `json:"deletedBy,omitempty"`
}

func rowOf(r domain.Record) Row {
	return Row{ID: r.ID, Version: r.Version, Data: r.Data, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

func (p *Panel) guard(w http.ResponseWriter, r *http.Request, s meta.Session, op string) (schema.Resource, bool) {
	res, err := p.resource(r.Context(), r.PathValue("dataset"), r.PathValue("collection"))
	if err != nil {
		coreErr(w, err)
		return res, false
	}
	if !p.can(r.Context(), s.Role, res.Key(), op) {
		writeErr(w, http.StatusForbidden, "forbidden", "Your role may not "+op+" this resource.")
		return res, false
	}
	return res, true
}

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	case []any:
		parts := make([]string, 0, len(x))
		for _, e := range x {
			parts = append(parts, str(e))
		}
		return strings.Join(parts, ", ")
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	}
	return 0, false
}

func compare(a, b any) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}
	if fa, ok := num(a); ok {
		if fb, ok := num(b); ok {
			switch {
			case fa < fb:
				return -1
			case fa > fb:
				return 1
			}
			return 0
		}
	}
	return strings.Compare(strings.ToLower(str(a)), strings.ToLower(str(b)))
}

type listQuery struct {
	Search  string
	Sort    string
	Desc    bool
	Filters map[string]string
	Ranges  map[string][2]string
	Tab     string
	Trash   bool
	Page    int
	PerPage int
}

func parseList(r *http.Request, res schema.Resource) listQuery {
	q := r.URL.Query()
	lq := listQuery{Search: strings.TrimSpace(q.Get("q")), Filters: map[string]string{}, Ranges: map[string][2]string{}, Tab: q.Get("tab"), Trash: q.Get("trash") == "1"}
	lq.Sort = q.Get("sort")
	if strings.HasPrefix(lq.Sort, "-") {
		lq.Desc = true
		lq.Sort = lq.Sort[1:]
	}
	if lq.Sort == "" {
		lq.Sort = "updatedAt"
		lq.Desc = true
	}
	for k, v := range q {
		if f, ok := strings.CutPrefix(k, "filter."); ok && len(v) > 0 && v[0] != "" {
			if name, isFrom := strings.CutSuffix(f, ".from"); isFrom {
				rg := lq.Ranges[name]
				rg[0] = v[0]
				lq.Ranges[name] = rg
			} else if name, isTo := strings.CutSuffix(f, ".to"); isTo {
				rg := lq.Ranges[name]
				rg[1] = v[0]
				lq.Ranges[name] = rg
			} else {
				lq.Filters[f] = v[0]
			}
		}
	}
	lq.Page, _ = strconv.Atoi(q.Get("page"))
	if lq.Page < 1 {
		lq.Page = 1
	}
	lq.PerPage, _ = strconv.Atoi(q.Get("perPage"))
	if lq.PerPage <= 0 {
		lq.PerPage = 25
	}
	if lq.PerPage > 200 {
		lq.PerPage = 200
	}
	_ = res
	return lq
}

func (p *Panel) rows(ctx context.Context, s meta.Session, res schema.Resource, trash bool) ([]Row, error) {
	if trash {
		items, err := p.meta.Trash(ctx, res.Dataset, res.Collection)
		if err != nil {
			return nil, err
		}
		out := make([]Row, 0, len(items))
		for _, t := range items {
			at := t.DeletedAt
			out = append(out, Row{ID: t.ID, Version: t.Version, Data: t.Data, DeletedAt: &at, DeletedBy: t.DeletedBy})
		}
		return out, nil
	}
	recs, err := p.svc.ListRecords(ctx, p.principal(s), res.Dataset, res.Collection)
	if err != nil {
		return nil, err
	}
	out := make([]Row, 0, len(recs))
	for _, r := range recs {
		out = append(out, rowOf(r))
	}
	return out, nil
}

func fieldValue(row Row, name string) any {
	switch name {
	case "id":
		return row.ID
	case "createdAt":
		return row.CreatedAt.Format(time.RFC3339)
	case "updatedAt":
		return row.UpdatedAt.Format(time.RFC3339)
	case "deletedAt":
		if row.DeletedAt != nil {
			return row.DeletedAt.Format(time.RFC3339)
		}
		return ""
	}
	return row.Data[name]
}

func matches(row Row, res schema.Resource, lq listQuery, ignoreTab bool) bool {
	if lq.Search != "" {
		needle := strings.ToLower(lq.Search)
		found := strings.Contains(strings.ToLower(row.ID), needle)
		for _, f := range res.Fields {
			if f.PII {
				continue
			}
			if strings.Contains(strings.ToLower(str(row.Data[f.Name])), needle) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for f, want := range lq.Filters {
		got := fieldValue(row, f)
		if list, ok := got.([]any); ok {
			hit := false
			for _, e := range list {
				if str(e) == want {
					hit = true
				}
			}
			if !hit {
				return false
			}
			continue
		}
		if str(got) != want {
			return false
		}
	}
	for f, rg := range lq.Ranges {
		v := str(fieldValue(row, f))
		if rg[0] != "" && v < rg[0] {
			return false
		}
		if rg[1] != "" && (v == "" || v > rg[1]+"\uffff") {
			return false
		}
	}
	if !ignoreTab && lq.Tab != "" && res.TabField != "" && str(row.Data[res.TabField]) != lq.Tab {
		return false
	}
	return true
}

func sortRows(rows []Row, field string, desc bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		c := compare(fieldValue(rows[i], field), fieldValue(rows[j], field))
		if c == 0 {
			c = strings.Compare(rows[i].ID, rows[j].ID)
		}
		if desc {
			return c > 0
		}
		return c < 0
	})
}

func (p *Panel) handleList(w http.ResponseWriter, r *http.Request, s meta.Session) {
	res, ok := p.guard(w, r, s, "read")
	if !ok {
		return
	}
	lq := parseList(r, res)
	all, err := p.rows(r.Context(), s, res, lq.Trash)
	if err != nil {
		coreErr(w, err)
		return
	}
	tabs := []map[string]any{}
	if res.TabField != "" {
		counts := map[string]int{}
		total := 0
		for _, row := range all {
			if matches(row, res, lq, true) {
				counts[str(row.Data[res.TabField])]++
				total++
			}
		}
		tabs = append(tabs, map[string]any{"value": "", "count": total})
		keys := make([]string, 0, len(counts))
		for k := range counts {
			if k != "" {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			tabs = append(tabs, map[string]any{"value": k, "count": counts[k]})
		}
	}
	filtered := make([]Row, 0, len(all))
	for _, row := range all {
		if matches(row, res, lq, false) {
			filtered = append(filtered, row)
		}
	}
	if lq.Trash && lq.Sort == "updatedAt" {
		lq.Sort = "deletedAt"
	}
	sortRows(filtered, lq.Sort, lq.Desc)
	total := len(filtered)
	start := (lq.Page - 1) * lq.PerPage
	if start > total {
		start = total
	}
	end := start + lq.PerPage
	if end > total {
		end = total
	}
	page := filtered[start:end]
	p.resolveRelations(r.Context(), s, res, page)
	totals := map[string]float64{}
	for _, f := range res.Fields {
		if f.Type == "integer" || f.Type == "number" || f.Type == "money" || f.Type == "decimal" {
			sum := 0.0
			for _, row := range filtered {
				if v, ok := num(row.Data[f.Name]); ok {
					sum += v
				}
			}
			totals[f.Name] = sum
		}
	}
	trashCount := 0
	if counts, err := p.meta.TrashCounts(r.Context()); err == nil {
		trashCount = counts[res.Key()]
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"resource": res, "records": page, "total": total, "page": lq.Page, "perPage": lq.PerPage,
		"tabs": tabs, "totals": totals, "trashCount": trashCount,
	})
}

// resolveRelations adds "<field>__label" for belongsTo and manyToMany values.
func (p *Panel) resolveRelations(ctx context.Context, s meta.Session, res schema.Resource, rows []Row) {
	cache := map[string]map[string]string{}
	labels := func(target string) map[string]string {
		if m, ok := cache[target]; ok {
			return m
		}
		m := map[string]string{}
		if tr, err := p.resource(ctx, res.Dataset, target); err == nil {
			if recs, err := p.svc.ListRecords(ctx, p.principal(s), res.Dataset, target); err == nil {
				for _, rec := range recs {
					label := str(rec.Data[tr.TitleField])
					if label == "" {
						label = rec.ID
					}
					m[rec.ID] = label
				}
			}
		}
		cache[target] = m
		return m
	}
	for i := range rows {
		for _, f := range res.Fields {
			if f.Target == "" {
				continue
			}
			m := labels(f.Target)
			v := rows[i].Data[f.Name]
			if list, ok := v.([]any); ok {
				out := make([]string, 0, len(list))
				for _, e := range list {
					if l, ok := m[str(e)]; ok {
						out = append(out, l)
					} else {
						out = append(out, str(e))
					}
				}
				rows[i].Data[f.Name+"__label"] = out
			} else if v != nil && str(v) != "" {
				if l, ok := m[str(v)]; ok {
					rows[i].Data[f.Name+"__label"] = l
				}
			}
		}
	}
}

// normalize cleans and checks input against the resource schema. The core validates types again.
func normalize(res schema.Resource, in map[string]any, partial bool) (map[string]any, map[string]string) {
	out := map[string]any{}
	errs := map[string]string{}
	for _, f := range res.Fields {
		v, present := in[f.Name]
		if f.Readonly {
			continue
		}
		if !present {
			if !partial && f.Required {
				errs[f.Name] = "required"
			}
			continue
		}
		if s, ok := v.(string); ok {
			v = strings.TrimSpace(s)
			if f.Type == "text" && looksLikeHTML(s) {
				v = sanitize.HTML(s)
			}
		}
		empty := v == nil || v == "" || (isEmptyList(v))
		if empty {
			if f.Required {
				errs[f.Name] = "required"
				continue
			}
			if partial {
				out[f.Name] = nil
			}
			continue
		}
		switch f.Type {
		case "integer", "money":
			if s, ok := v.(string); ok {
				n, err := strconv.ParseInt(s, 10, 64)
				if err != nil {
					errs[f.Name] = "integer"
					continue
				}
				v = n
			}
		case "number", "decimal":
			if s, ok := v.(string); ok {
				n, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
				if err != nil {
					errs[f.Name] = "number"
					continue
				}
				v = n
			}
		case "boolean":
			if s, ok := v.(string); ok {
				v = s == "true" || s == "1" || s == "on"
			}
		case "email":
			if s, ok := v.(string); !ok || !strings.Contains(s, "@") {
				errs[f.Name] = "email"
				continue
			}
		case "json":
			if s, ok := v.(string); ok {
				var parsed any
				if err := json.Unmarshal([]byte(s), &parsed); err != nil {
					errs[f.Name] = "json"
					continue
				}
				v = parsed
			}
		case "enum":
			if len(f.Options) > 0 && !contains(f.Options, str(v)) {
				errs[f.Name] = "option"
				continue
			}
		}
		out[f.Name] = v
	}
	return out, errs
}

func isEmptyList(v any) bool {
	l, ok := v.([]any)
	return ok && len(l) == 0
}

func looksLikeHTML(s string) bool {
	return strings.Contains(s, "<") && strings.Contains(s, ">")
}

func writeFieldErrs(w http.ResponseWriter, errs map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": map[string]any{"code": "validation", "message": "Check the highlighted fields.", "fields": errs}})
}

func (p *Panel) activity(ctx context.Context, s meta.Session, res schema.Resource, id, action string) {
	_ = p.meta.LogActivity(ctx, meta.Activity{At: time.Now(), Actor: actor(s), Dataset: res.Dataset, Collection: res.Collection, RecordID: id, Action: action})
}

func actor(s meta.Session) string {
	if s.Impersonator != "" {
		return s.Impersonator + " as " + s.Username
	}
	return s.Username
}

func (p *Panel) handleCreate(w http.ResponseWriter, r *http.Request, s meta.Session) {
	res, ok := p.guard(w, r, s, "create")
	if !ok {
		return
	}
	var body struct {
		ID   string         `json:"id"`
		Data map[string]any `json:"data"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid request.")
		return
	}
	data, errs := normalize(res, body.Data, false)
	if len(errs) > 0 {
		writeFieldErrs(w, errs)
		return
	}
	for k, v := range data {
		if v == nil {
			delete(data, k)
		}
	}
	rec, err := p.svc.CreateRecord(r.Context(), p.principal(s), res.Dataset, res.Collection, body.ID, data)
	if err != nil {
		coreErr(w, err)
		return
	}
	p.activity(r.Context(), s, res, rec.ID, "created")
	writeJSON(w, http.StatusCreated, rowOf(rec))
}

func (p *Panel) handleGet(w http.ResponseWriter, r *http.Request, s meta.Session) {
	res, ok := p.guard(w, r, s, "read")
	if !ok {
		return
	}
	id := r.PathValue("id")
	rec, err := p.svc.GetRecord(r.Context(), p.principal(s), res.Dataset, res.Collection, id)
	if err != nil {
		coreErr(w, err)
		return
	}
	rows := []Row{rowOf(rec)}
	p.resolveRelations(r.Context(), s, res, rows)
	related := []map[string]any{}
	all, _ := p.resources(r.Context())
	for _, other := range all {
		if other.Dataset != res.Dataset || !p.can(r.Context(), s.Role, other.Key(), "read") {
			continue
		}
		for _, f := range other.Fields {
			if f.Target != res.Collection || (f.Control != "belongsTo" && f.Control != "manyToMany") {
				continue
			}
			recs, err := p.svc.ListRecords(r.Context(), p.principal(s), other.Dataset, other.Collection)
			if err != nil {
				continue
			}
			items := []Row{}
			for _, x := range recs {
				v := x.Data[f.Name]
				hit := str(v) == id
				if list, ok := v.([]any); ok {
					for _, e := range list {
						hit = hit || str(e) == id
					}
				}
				if hit {
					items = append(items, rowOf(x))
				}
			}
			if len(items) > 50 {
				items = items[:50]
			}
			related = append(related, map[string]any{"resource": other, "field": f.Name, "records": items, "total": len(items)})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"resource": res, "record": rows[0], "related": related})
}

func (p *Panel) handlePatch(w http.ResponseWriter, r *http.Request, s meta.Session) {
	res, ok := p.guard(w, r, s, "update")
	if !ok {
		return
	}
	var body struct {
		Version int64          `json:"version"`
		Data    map[string]any `json:"data"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid request.")
		return
	}
	data, errs := normalize(res, body.Data, true)
	if len(errs) > 0 {
		writeFieldErrs(w, errs)
		return
	}
	rec, err := p.svc.PatchRecord(r.Context(), p.principal(s), res.Dataset, res.Collection, r.PathValue("id"), data, body.Version)
	if err != nil {
		coreErr(w, err)
		return
	}
	p.activity(r.Context(), s, res, rec.ID, "updated")
	writeJSON(w, http.StatusOK, rowOf(rec))
}

// softDelete copies the record into the trash, then deletes it from the core.
func (p *Panel) softDelete(ctx context.Context, s meta.Session, res schema.Resource, id string) error {
	rec, err := p.svc.GetRecord(ctx, p.principal(s), res.Dataset, res.Collection, id)
	if err != nil {
		return err
	}
	if _, err := p.svc.DeleteRecord(ctx, p.principal(s), res.Dataset, res.Collection, id); err != nil {
		return err
	}
	if err := p.meta.PutTrash(ctx, meta.TrashItem{Dataset: res.Dataset, Collection: res.Collection, ID: id, Data: rec.Data, Version: rec.Version, CreatedAt: rec.CreatedAt.Format(time.RFC3339), DeletedAt: time.Now(), DeletedBy: actor(s)}); err != nil {
		return err
	}
	p.activity(ctx, s, res, id, "deleted")
	return nil
}

func (p *Panel) restore(ctx context.Context, s meta.Session, res schema.Resource, id string) error {
	t, err := p.meta.TrashItem(ctx, res.Dataset, res.Collection, id)
	if err != nil {
		return fmt.Errorf("%w: not in trash", domain.ErrNotFound)
	}
	if _, err := p.svc.CreateRecord(ctx, p.principal(s), res.Dataset, res.Collection, id, t.Data); err != nil {
		return err
	}
	if err := p.meta.DropTrash(ctx, res.Dataset, res.Collection, id); err != nil {
		return err
	}
	p.activity(ctx, s, res, id, "restored")
	return nil
}

func (p *Panel) handleDelete(w http.ResponseWriter, r *http.Request, s meta.Session) {
	force := r.URL.Query().Get("force") == "1"
	op := "delete"
	if force {
		op = "forceDelete"
	}
	res, ok := p.guard(w, r, s, op)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if force {
		if err := p.meta.DropTrash(r.Context(), res.Dataset, res.Collection, id); err != nil {
			coreErr(w, err)
			return
		}
		p.activity(r.Context(), s, res, id, "deleted forever")
	} else if err := p.softDelete(r.Context(), s, res, id); err != nil {
		coreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (p *Panel) handleBulk(w http.ResponseWriter, r *http.Request, s meta.Session) {
	var body struct {
		Action string         `json:"action"`
		IDs    []string       `json:"ids"`
		Data   map[string]any `json:"data"`
	}
	if err := decode(r, &body); err != nil || len(body.IDs) == 0 || len(body.IDs) > 500 {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid request.")
		return
	}
	op := map[string]string{"delete": "delete", "restore": "restore", "forceDelete": "forceDelete", "update": "update"}[body.Action]
	if op == "" {
		writeErr(w, http.StatusBadRequest, "bad_request", "Unknown action.")
		return
	}
	res, ok := p.guard(w, r, s, op)
	if !ok {
		return
	}
	done := 0
	failed := map[string]string{}
	var patch map[string]any
	if body.Action == "update" {
		var errs map[string]string
		patch, errs = normalize(res, body.Data, true)
		if len(errs) > 0 {
			writeFieldErrs(w, errs)
			return
		}
	}
	for _, id := range body.IDs {
		var err error
		switch body.Action {
		case "delete":
			err = p.softDelete(r.Context(), s, res, id)
		case "restore":
			err = p.restore(r.Context(), s, res, id)
		case "forceDelete":
			err = p.meta.DropTrash(r.Context(), res.Dataset, res.Collection, id)
			p.activity(r.Context(), s, res, id, "deleted forever")
		case "update":
			var cur domain.Record
			cur, err = p.svc.GetRecord(r.Context(), p.principal(s), res.Dataset, res.Collection, id)
			if err != nil {
				failed[id] = err.Error()
				continue
			}
			_, err = p.svc.PatchRecord(r.Context(), p.principal(s), res.Dataset, res.Collection, id, patch, cur.Version)
			if err == nil {
				p.activity(r.Context(), s, res, id, "updated")
			}
		}
		if err != nil {
			failed[id] = err.Error()
			continue
		}
		done++
	}
	writeJSON(w, http.StatusOK, map[string]any{"done": done, "failed": failed})
}

// csvSafe prevents spreadsheet formula injection.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func (p *Panel) handleExport(w http.ResponseWriter, r *http.Request, s meta.Session) {
	res, ok := p.guard(w, r, s, "export")
	if !ok {
		return
	}
	lq := parseList(r, res)
	all, err := p.rows(r.Context(), s, res, lq.Trash)
	if err != nil {
		coreErr(w, err)
		return
	}
	filtered := []Row{}
	for _, row := range all {
		if matches(row, res, lq, false) {
			filtered = append(filtered, row)
		}
	}
	sortRows(filtered, lq.Sort, lq.Desc)
	if ids := r.URL.Query().Get("ids"); ids != "" {
		want := strings.Split(ids, ",")
		kept := filtered[:0]
		for _, row := range filtered {
			if contains(want, row.ID) {
				kept = append(kept, row)
			}
		}
		filtered = kept
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", res.Collection+".csv"))
	_, _ = io.WriteString(w, "\ufeff")
	cw := csv.NewWriter(w)
	header := []string{"id"}
	for _, f := range res.Fields {
		header = append(header, f.Name)
	}
	header = append(header, "createdAt", "updatedAt")
	_ = cw.Write(header)
	for _, row := range filtered {
		line := []string{row.ID}
		for _, f := range res.Fields {
			line = append(line, csvSafe(str(row.Data[f.Name])))
		}
		line = append(line, row.CreatedAt.Format(time.RFC3339), row.UpdatedAt.Format(time.RFC3339))
		_ = cw.Write(line)
	}
	cw.Flush()
	p.activity(r.Context(), s, res, "", "exported")
}

// handleOptions lists picker options of a resource for belongsTo / manyToMany controls.
func (p *Panel) handleOptions(w http.ResponseWriter, r *http.Request, s meta.Session) {
	res, ok := p.guard(w, r, s, "read")
	if !ok {
		return
	}
	recs, err := p.svc.ListRecords(r.Context(), p.principal(s), res.Dataset, res.Collection)
	if err != nil {
		coreErr(w, err)
		return
	}
	q := strings.ToLower(r.URL.Query().Get("q"))
	out := []map[string]string{}
	for _, rec := range recs {
		label := str(rec.Data[res.TitleField])
		if label == "" {
			label = rec.ID
		}
		if q != "" && !strings.Contains(strings.ToLower(label), q) {
			continue
		}
		out = append(out, map[string]string{"id": rec.ID, "label": label})
		if len(out) >= 50 {
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"options": out})
}

func (p *Panel) handleSearch(w http.ResponseWriter, r *http.Request, s meta.Session) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	rs, err := p.resources(r.Context())
	if err != nil {
		coreErr(w, err)
		return
	}
	groups := []map[string]any{}
	for _, res := range rs {
		if !p.can(r.Context(), s.Role, res.Key(), "read") {
			continue
		}
		hit := q != "" && strings.Contains(strings.ToLower(res.Label), q)
		items := []map[string]string{}
		if q != "" {
			recs, err := p.svc.ListRecords(r.Context(), p.principal(s), res.Dataset, res.Collection)
			if err == nil {
				for _, rec := range recs {
					label := str(rec.Data[res.TitleField])
					match := strings.Contains(strings.ToLower(label), q) || strings.Contains(strings.ToLower(rec.ID), q)
					if !match {
						for _, f := range res.Fields {
							if !f.PII && strings.Contains(strings.ToLower(str(rec.Data[f.Name])), q) {
								match = true
								break
							}
						}
					}
					if match {
						if label == "" {
							label = rec.ID
						}
						items = append(items, map[string]string{"id": rec.ID, "label": label})
					}
					if len(items) >= 5 {
						break
					}
				}
			}
		}
		if hit || len(items) > 0 {
			groups = append(groups, map[string]any{"resource": res, "records": items})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
}

func (p *Panel) handleActivity(w http.ResponseWriter, r *http.Request, s meta.Session) {
	items, err := p.meta.RecentActivity(r.Context(), 20)
	if err != nil {
		coreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"activity": items})
}
