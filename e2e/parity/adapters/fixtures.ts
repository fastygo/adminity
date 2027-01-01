import { readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";

// Build overlays add test-only resources without modifying either source checkout.
export function tungstenDateFixture(demoDir: string, workDir: string): string {
  const bootstrap = resolve(demoDir, "bootstrap/app.go");
  let src = readFileSync(bootstrap, "utf8");
  const anchor = "panel.Amenities{}, panel.Users{}";
  if (!src.includes(anchor)) throw new Error("Tungsten fixture: resource registration not found");
  src = src.replace(anchor, "panel.Amenities{}, panel.Users{}, panel.ParityDates{}");
  const model = resolve(demoDir, "models/company.go");
  const panel = resolve(demoDir, "panel/resources.go");
  const files: Record<string, string> = {
    [bootstrap]: src,
    [model]: readFileSync(model, "utf8") + [
      "",
      "type ParityDate struct {",
      "\tID int64 " + chr(96) + "json:\"id\"" + chr(96),
      "\tName string " + chr(96) + "json:\"name\"" + chr(96),
      "\tDay *date.Date " + chr(96) + "json:\"day\"" + chr(96),
      "\tMoment *time.Time " + chr(96) + "json:\"moment\"" + chr(96),
      "}",
      "",
    ].join("\n"),
    [panel]: readFileSync(panel, "utf8") + [
      "",
      "type ParityDates struct{ admin.Base[models.ParityDate] }",
      "func (ParityDates) Meta() admin.Meta { return admin.Meta{Slug: \"parity-dates\", Label: \"Parity dates\", Singular: \"parity date\"} }",
      "func (ParityDates) Table() []column.Column { return []column.Column{column.Text(\"name\")} }",
      "func (ParityDates) Form() []field.Field {",
      "\treturn []field.Field{field.Text(\"name\").Required(), field.Date(\"day\").Label(\"Day\"), field.DateTime(\"moment\").Label(\"Moment\")}",
      "}",
      "",
    ].join("\n"),
  };
  files[model] = files[model].replace('import "time"', 'import (\n"time"\n"go.laravel.com/date"\n)');
  return saveOverlay(workDir, files);
}

function saveOverlay(workDir: string, files: Record<string, string>): string {
  const replace: Record<string, string> = {};
  let i = 0;
  for (const [original, content] of Object.entries(files)) {
    const target = join(workDir, "fixture-" + i++ + ".go");
    writeFileSync(target, content);
    replace[original] = target;
  }
  const overlay = join(workDir, "fixture-overlay.json");
  writeFileSync(overlay, JSON.stringify({ Replace: replace }));
  return overlay;
}

function chr(n: number): string { return String.fromCharCode(n); }

export function adminityFormFixture(repoRoot: string, workDir: string): string {
  const profile = resolve(repoRoot, "internal/app/crm_module.go");
  let src = readFileSync(profile, "utf8");
  const anchor = "func AppConfig(ui fs.FS) appkit.Config {";
  if (!src.includes(anchor)) throw new Error("AdminitY fixture: AppConfig not found");
  src = src.replace(anchor, "func parityOriginalAppConfig(ui fs.FS) appkit.Config {");

  const common = [
    { name: "title", type: "string", required: true },
    { name: "day", type: "date" },
    { name: "moment", type: "datetime" },
    { name: "choice", type: "enum", options: [{ value: "alpha" }, { value: "beta" }] },
    { name: "active", type: "boolean" },
    { name: "notes", type: "text" },
    { name: "price", type: "number" },
    { name: "currency", type: "string" },
    { name: "count", type: "integer" },
    { name: "contactEmail", type: "email" },
    { name: "website", type: "url" },
    { name: "contactId", type: "string" },
    { name: "items", type: "json" },
    { name: "metadata", type: "json" },
  ];
  const model = JSON.stringify([
    { name: "parity_records", fields: common },
    { name: "parity_tabbed", fields: common },
    { name: "parity_wizard", fields: common },
  ]);
  const go = [
    "package app",
    "import (",
    '"io/fs"',
    '"context"',
    '"github.com/fastygo/server/pkg/domain"',
    '"github.com/fastygo/server/pkg/service"',
    '"encoding/json"',
    '"github.com/fastygo/core/panel"',
    '"github.com/fastygo/core/schema"',
    '"github.com/fastygo/core/appkit"',
    ")",
    "func AppConfig(ui fs.FS) appkit.Config {",
    " cfg := parityOriginalAppConfig(ui)",
    ' if env("ADMINITY_PARITY_FIXTURES", "") != "1" { return cfg }',
    " var presentations []panel.FieldPresentation",
    " addPresentation := func(p panel.FieldPresentation) { presentations = append(presentations, p) }",
    ' for i, col := range []string{"parity_records", "parity_tabbed", "parity_wizard"} {',
    '  layout := []string{"sections", "tabs", "wizard"}[i]',
    "  fields := map[string]panel.FieldDisplayHint{}",
    '  general := []string{"title", "day", "moment", "choice", "contactId"}',
    '  details := []string{"active", "notes", "price", "currency", "count", "contactEmail", "website"}',
    '  items := []string{"items", "metadata"}',
    "  if i < 2 {",
    '   addPresentation(panel.FieldPresentation{Dataset: "parity", Collection: col, FormLayout: layout, FormSections: []schema.FormSection{',
    '    {ID: "general", Title: "General", Fields: general},',
    '    {ID: "details", Title: "Details", Fields: details},',
    '    {ID: "items", Title: "Items", Fields: items},',
    "   }})",
    "  } else {",
    "   for step, group := range [][]string{general, details, items} {",
    "    for _, n := range group { fields[n] = panel.FieldDisplayHint{Step: step + 1} }",
    "   }",
    "  }",
    "  add := func(n string, h panel.FieldDisplayHint) { h.Step = fields[n].Step; fields[n] = h }",
    '  add("notes", panel.FieldDisplayHint{Display: "markdown", VisibleWhen: &schema.FieldCondition{Field: "choice", Equals: "beta"}})',
    '  add("price", panel.FieldDisplayHint{Format: "money"})',
    '  add("items", panel.FieldDisplayHint{Display: "repeater", RepeaterFields: []schema.RepeaterField{{Name: "name", Label: "Item name"}, {Name: "quantity", Label: "Quantity", Type: "number"}}})',
    '  addPresentation(panel.FieldPresentation{Dataset: "parity", Collection: col, Fields: fields})',
    " }",
    "for mi := range cfg.Modules {",
    " if cfg.Modules[mi].DemoTenants != nil {",
    "  original := cfg.Modules[mi].DemoTenants",
    "  cfg.Modules[mi].DemoTenants = func() []panel.Tenant {",
    "   tenants := original()",
    "   for i := range tenants { tenants[i].Datasets = append(append([]string(nil), tenants[i].Datasets...), \"parity\") }",
    "   return tenants",
    "  }",
    " }",
    "}",
    "var collections []any",
    "if err := json.Unmarshal([]byte(" + JSON.stringify(model) + "), &collections); err != nil { panic(err) }",
    "collections = append(collections, map[string]any{\"name\":\"contacts\",\"fields\":[]any{map[string]any{\"name\":\"name\",\"type\":\"string\",\"required\":true}}})",
    "raw, err := json.Marshal(map[string]any{\"$schema\":\"urn:smarty-cab:entity:3\",\"version\":3,\"name\":\"parity\",\"collections\":collections})",
    "if err != nil { panic(err) }",
    "cfg.Modules = append(cfg.Modules, appkit.Module{Name: \"parity\", Schemas: []appkit.Schema{{Dataset: \"parity\", EntityModel: raw}}, FieldPresentations: presentations,",
    " Mount: func(ctx context.Context, svc *service.CoreService) error {",
    "  admin := domain.OfflinePrincipal{}",
    "  ds, err := svc.ListDatasets(ctx, admin)",
    "  if err != nil { return err }",
    "  for _, d := range ds { if d.ID == \"parity\" { return nil } }",
    "  _, err = svc.CreateDataset(ctx, admin, domain.Dataset{ID: \"parity\", Name: \"Parity\", EntityModel: raw})",
    "  return err",
    " },",
    "})",
    " return cfg",
    "}",
    "",
  ].join("\n");
  return saveOverlay(workDir, {
    [profile]: src,
    [resolve(repoRoot, "internal/app/parity_fixture.go")]: go,
  });
}
