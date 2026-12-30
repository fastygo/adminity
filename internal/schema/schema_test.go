package schema

import (
	"testing"

	"github.com/fastygo/crm/pkg/presets/sales"
)

func TestResourcesFromSalesPreset(t *testing.T) {
	rs, err := Resources("sales", sales.EntityModel())
	if err != nil {
		t.Fatal(err)
	}
	var deals *Resource
	for i := range rs {
		if rs[i].Collection == "deals" {
			deals = &rs[i]
		}
	}
	if deals == nil {
		t.Fatal("deals resource missing")
	}
	if deals.TitleField != "title" || deals.TabField != "status" {
		t.Fatalf("title %q tab %q", deals.TitleField, deals.TabField)
	}
	f, ok := deals.Field("contactId")
	if !ok || f.Control != "belongsTo" || f.Target != "contacts" {
		t.Fatalf("contactId: %+v", f)
	}
	if a, _ := deals.Field("amount"); a.Control != "number" {
		t.Fatalf("amount control %q", a.Control)
	}
}

func TestLabelsAndControls(t *testing.T) {
	if got := Label("lastActivityAt"); got != "Last activity at" {
		t.Fatalf("label %q", got)
	}
	if got := Label("audit_log"); got != "Audit log" {
		t.Fatalf("label %q", got)
	}
	for typ, want := range map[string]string{"money": "money", "decimal": "decimal", "manyToMany": "manyToMany", "boolean": "toggle", "enum": "select"} {
		if got := Control(typ); got != want {
			t.Fatalf("%s: %s", typ, got)
		}
	}
}
