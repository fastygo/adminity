// Package schema turns Entity v3 models into the resource descriptions the panel renders:
// columns, form controls, filters and relation targets, derived at runtime from the schema.
package schema

import (
	"encoding/json"
	"sort"
	"strings"
	"unicode"

	"github.com/fastygo/server/pkg/entity"
)

// Field is one field as the panel shows it.
type Field struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Control  string   `json:"control"`
	Column   string   `json:"column"`
	Required bool     `json:"required"`
	PII      bool     `json:"pii"`
	Options  []string `json:"options,omitempty"`
	Target   string   `json:"target,omitempty"`
	Sortable bool     `json:"sortable"`
	Readonly bool     `json:"readonly,omitempty"`
}

// Resource is one collection as a panel resource.
type Resource struct {
	Dataset    string  `json:"dataset"`
	Collection string  `json:"collection"`
	Label      string  `json:"label"`
	Singular   string  `json:"singular"`
	Icon       string  `json:"icon"`
	TitleField string  `json:"titleField"`
	TabField   string  `json:"tabField,omitempty"`
	Fields     []Field `json:"fields"`
	Readonly   bool    `json:"readonly,omitempty"`
}

// Key is "dataset/collection".
func (r Resource) Key() string { return r.Dataset + "/" + r.Collection }

// Field returns a field by name.
func (r Resource) Field(name string) (Field, bool) {
	for _, f := range r.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// Control maps an Entity v3 field type to a form control.
func Control(fieldType string) string {
	switch fieldType {
	case "text":
		return "textarea"
	case "email":
		return "email"
	case "url":
		return "url"
	case "boolean":
		return "toggle"
	case "integer", "number":
		return "number"
	case "money":
		return "money"
	case "decimal":
		return "decimal"
	case "date":
		return "date"
	case "datetime", "timestamp":
		return "datetime"
	case "enum":
		return "select"
	case "belongsTo", "relation":
		return "belongsTo"
	case "manyToMany":
		return "manyToMany"
	case "json":
		return "json"
	default:
		return "text"
	}
}

// Column maps an Entity v3 field type to a list cell renderer.
func Column(fieldType string) string {
	switch fieldType {
	case "boolean":
		return "toggle"
	case "enum":
		return "badge"
	case "money":
		return "money"
	case "date", "datetime", "timestamp":
		return "date"
	case "belongsTo", "relation":
		return "belongsTo"
	case "manyToMany":
		return "manyToMany"
	case "integer", "number", "decimal":
		return "number"
	default:
		return "text"
	}
}

// Label turns "lastActivityAt" or "audit_log" into "Last activity at" / "Audit log".
func Label(name string) string {
	var b strings.Builder
	prevLower := false
	for i, r := range name {
		switch {
		case r == '_' || r == '-':
			b.WriteByte(' ')
			prevLower = false
		case unicode.IsUpper(r) && prevLower:
			b.WriteByte(' ')
			b.WriteRune(unicode.ToLower(r))
			prevLower = false
		case i == 0:
			b.WriteRune(unicode.ToUpper(r))
			prevLower = unicode.IsLower(r) || unicode.IsDigit(r)
		default:
			b.WriteRune(r)
			prevLower = unicode.IsLower(r) || unicode.IsDigit(r)
		}
	}
	return b.String()
}

func hasIDSuffix(name string) bool {
	for _, suf := range []string{"Id", "ID", "_id"} {
		if strings.HasSuffix(name, suf) && len(name) > len(suf) {
			return true
		}
	}
	return false
}

func plural(s string) []string {
	out := []string{s, s + "s", s + "es"}
	if strings.HasSuffix(s, "y") {
		out = append(out, strings.TrimSuffix(s, "y")+"ies")
	}
	return out
}

// relationTarget guesses the collection a belongsTo/manyToMany field points at from its name:
// "contactId" -> "contacts", "dealIds" -> "deals", "owner" -> a collection named owner(s).
func relationTarget(field string, collections []string) string {
	base := field
	for _, suf := range []string{"Ids", "IDs", "_ids", "Id", "ID", "_id"} {
		if strings.HasSuffix(base, suf) && len(base) > len(suf) {
			base = strings.TrimSuffix(base, suf)
			break
		}
	}
	cands := plural(base)
	cands = append(cands, plural(strings.ToLower(base))...)
	for _, c := range cands {
		for _, col := range collections {
			if strings.EqualFold(c, col) {
				return col
			}
		}
	}
	return ""
}

// Resources derives the resources of one dataset from its Entity v3 model JSON.
func Resources(dataset string, raw json.RawMessage) ([]Resource, error) {
	var m entity.Model
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(m.Collections))
	for _, c := range m.Collections {
		names = append(names, c.Name)
	}
	out := make([]Resource, 0, len(m.Collections))
	for _, c := range m.Collections {
		r := Resource{
			Dataset:    dataset,
			Collection: c.Name,
			Label:      Label(c.Name),
			Singular:   strings.TrimSuffix(Label(c.Name), "s"),
			Icon:       "database",
		}
		for _, f := range c.Fields {
			fd := Field{
				Name:     f.Name,
				Label:    Label(f.Name),
				Type:     f.Type,
				Control:  Control(f.Type),
				Column:   Column(f.Type),
				Required: f.Required,
				PII:      f.IsPII(),
				Options:  f.EnumValues(),
				Sortable: f.Type != "manyToMany" && f.Type != "json",
			}
			if f.Type == "belongsTo" || f.Type == "manyToMany" || f.Type == "relation" {
				fd.Target = relationTarget(f.Name, names)
			} else if f.Type == "string" && hasIDSuffix(f.Name) {
				// CRM presets store references as plain strings named <collection>Id.
				if t := relationTarget(f.Name, names); t != "" && t != c.Name {
					fd.Target = t
					fd.Control, fd.Column = "belongsTo", "belongsTo"
				}
			}
			inferPresentation(&fd, c.Fields)
			r.Fields = append(r.Fields, fd)
		}
		markManaged(&r)
		r.TitleField = titleField(r.Fields)
		r.TabField = tabField(c.Name, r.Fields)
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Collection < out[j].Collection })
	return out, nil
}

func titleField(fields []Field) string {
	for _, want := range []string{"title", "name", "subject", "label"} {
		for _, f := range fields {
			if f.Name == want {
				return f.Name
			}
		}
	}
	for _, f := range fields {
		if f.Type == "string" {
			return f.Name
		}
	}
	return ""
}

// tabField picks the field whose values become list tabs: "status" or "stage" first, else the first enum.
func tabField(collection string, fields []Field) string {
	for _, want := range []string{"status", "stage", "kind", "state"} {
		for _, f := range fields {
			if f.Name == want && (f.Type == "string" || f.Type == "enum") {
				return f.Name
			}
		}
	}
	for _, f := range fields {
		if f.Type == "enum" {
			return f.Name
		}
	}
	_ = collection
	return ""
}

// markManaged marks fields owned by the CRM module. Writing them is rejected by the core.
func markManaged(r *Resource) {
	if r.Collection == "audit_log" {
		r.Readonly = true
		for i := range r.Fields {
			r.Fields[i].Readonly = true
		}
		return
	}
	if r.Collection != "deals" {
		return
	}
	for i := range r.Fields {
		switch r.Fields[i].Name {
		case "stage", "status", "pipeline":
			r.Fields[i].Readonly = true
		}
	}
}

// inferPresentation refines controls for CRM presets that store dates, categories and
// amounts as plain strings or numbers: *At strings become datetime, category names become
// badges, and "amount" becomes money when the collection also has a currency field.
func inferPresentation(fd *Field, siblings []entity.Field) {
	if fd.Target != "" {
		return
	}
	if fd.Type == "datetime" || fd.Type == "timestamp" {
		fd.Column = "datetime"
		return
	}
	if fd.Type == "string" && strings.HasSuffix(fd.Name, "At") && len(fd.Name) > 2 {
		fd.Control, fd.Column = "datetime", "datetime"
		return
	}
	if fd.Type == "string" && len(fd.Options) == 0 {
		switch fd.Name {
		case "kind", "status", "stage", "pipeline", "state", "type":
			fd.Column = "badge"
		}
	}
	if fd.Name == "amount" && (fd.Type == "number" || fd.Type == "integer" || fd.Type == "decimal") {
		for _, o := range siblings {
			if o.Name == "currency" {
				fd.Column = "money"
			}
		}
	}
}
