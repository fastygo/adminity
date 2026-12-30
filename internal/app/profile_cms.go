//go:build cms

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/fastygo/cms/pkg/cms"
	"github.com/fastygo/cms/pkg/presets/site"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/mount"
	"github.com/fastygo/server/pkg/ports"
	"github.com/fastygo/server/pkg/service"
	"github.com/fastygo/server/pkg/store/sqlstore"

	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
	"github.com/fastygo/core/sanitize"
)

// BuildProfile names the compiled domain module.
const BuildProfile = "cms"

func wrapProfileStore(st ports.Store) ports.Store { return st }

func profileSQLStore(rt *Runtime, st ports.Store) {
	if s, ok := st.(interface{ SQLStore() *sqlstore.Store }); ok {
		rt.sqlStore = s.SQLStore()
	}
	if s, ok := st.(*sqlstore.Store); ok {
		rt.sqlStore = s
	}
}

func registerProfileModule(ctx context.Context, rt *Runtime, st ports.Store) error {
	mod, err := cms.NewModule(rt.Svc, site.Profile())
	if err != nil {
		return err
	}
	return rt.Svc.RegisterModule(mod)
}

// SeedDemo creates the CMS site dataset, mounts the CMS module, and seeds sample taxonomy and pages.
func seedProfile(ctx context.Context, svc *service.CoreService) error {
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListDatasets(ctx, admin)
	if err != nil {
		return err
	}
	have := false
	for _, d := range existing {
		if d.ID == "site" {
			have = true
		}
	}
	if !have {
		if _, err := svc.CreateDataset(ctx, admin, domain.Dataset{ID: "site", Name: "site", EntityModel: site.EntityModel()}); err != nil {
			return err
		}
	}
	if err := mount.MountModules(ctx, svc, map[string][]string{"site": {"cms"}}); err != nil {
		return err
	}
	if cats, err := svc.ListRecords(ctx, admin, "site", "categories"); err == nil && len(cats) == 0 {
		for _, c := range []struct {
			id   string
			data map[string]any
		}{
			{"docs", map[string]any{"slug": "docs", "locale": "en", "title": "Documentation", "position": 1}},
			{"guides", map[string]any{"slug": "guides", "locale": "en", "title": "Guides", "parent": "docs", "position": 2}},
		} {
			if _, err := svc.CreateRecord(ctx, admin, "site", "categories", c.id, c.data); err != nil {
				return err
			}
		}
	}
	if pages, err := svc.ListRecords(ctx, admin, "site", "pages"); err == nil && len(pages) == 0 {
		for _, p := range []struct {
			id   string
			data map[string]any
		}{
			{"home", map[string]any{"slug": "home", "locale": "en", "title": "Welcome", "body": "# Welcome\n\nPublished landing page.", "categoryId": "docs"}},
			{"release-notes", map[string]any{"slug": "release-notes", "locale": "en", "title": "Release notes (draft)", "body": "# Release notes\n\nDraft content for **authenticated preview**.", "categoryId": "guides"}},
		} {
			if _, err := svc.CreateRecord(ctx, admin, "site", "pages", p.id, p.data); err != nil {
				return err
			}
		}
		if _, err := svc.ExecuteAction(ctx, admin, "site", "cms.publish", json.RawMessage(`{"recordId":"home"}`)); err != nil {
			return err
		}
	}
	return nil
}

func mountProfile(ctx context.Context, svc *service.CoreService) error {
	missing, err := svc.MissingMounts(ctx)
	if err != nil {
		return err
	}
	mounts := map[string][]string{}
	for _, m := range missing {
		if m.Module == "cms" {
			mounts[m.DatasetID] = append(mounts[m.DatasetID], "cms")
		}
	}
	if len(mounts) == 0 {
		return nil
	}
	return mount.MountModules(ctx, svc, mounts)
}

func (rt *Runtime) syncProfilePII(ctx context.Context) error { return nil }

// CMSActions are the CMS module actions exposed over REST, keyed by URL name.
var CMSActions = map[string]string{
	"publish":        "cms.publish",
	"unpublish":      "cms.unpublish",
	"transition":     "cms.transition",
	"rollback":       "cms.rollback",
	"slug-rename":    "cms.slug.rename",
	"routes-resolve": "cms.routes.resolve",
	"tree-build":     "cms.tree.build",
}

func registerProfileRoutes(rt *Runtime) {
	for name, action := range CMSActions {
		action := action
		rt.Panel.HandleAPI("cms", "POST /api/modules/cms/{dataset}/"+name, func(w http.ResponseWriter, r *http.Request, s panel.Session) {
			rt.handleCRMAction(w, r, s, action)
		})
	}
	// Authenticated draft preview for CMS pages (reads drafts with RBAC + tenant checks and sanitizes HTML).
	rt.Panel.HandleAPI("cms", "GET /api/modules/cms/{dataset}/preview/{id}", func(w http.ResponseWriter, r *http.Request, s panel.Session) {
		ctx := r.Context()
		ds := r.PathValue("dataset")
		id := r.PathValue("id")
		if !rt.Panel.Can(ctx, s.Role, ds+"/pages", "read") {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": map[string]string{"code": "forbidden", "message": "Forbidden."}})
			return
		}
		rec, err := rt.Svc.GetRecord(ctx, rt.Panel.Principal(ctx, s), ds, "pages", id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": map[string]string{"code": "not_found", "message": "Not found."}})
			return
		}
		rawBody := fmt.Sprint(rec.Data["body"])
		if rec.Data["body"] == nil {
			rawBody = ""
		}
		cleanMd := sanitize.MarkdownSource(rawBody)
		cleanHTML := sanitize.HTML(cleanMd)
		status := fmt.Sprint(rec.Data["status"])
		writeJSON(w, http.StatusOK, map[string]any{
			"id":     rec.ID,
			"title":  rec.Data["title"],
			"slug":   rec.Data["slug"],
			"locale": rec.Data["locale"],
			"status": status,
			"draft":  status != "published",
			"body":   cleanMd,
			"html":   cleanHTML,
		})
	})
	rt.Panel.AddFieldPolicy(panel.FieldPolicy{Collection: "pages", Fields: []string{"status", "publishedAt"}})
	rt.Panel.AddFieldPolicy(panel.FieldPolicy{Collection: "revisions"})
	rt.Panel.AddFieldPresentation(panel.FieldPresentation{
		Collection: "pages",
		Fields: map[string]panel.FieldDisplayHint{
			"status": {Display: "badge", Filterable: true, FilterChoices: []string{"draft", "published"}},
			"locale": {Filterable: true, FilterChoices: []string{"en", "ru"}},
			"body":   {Display: "markdown"},
		},
	})
	for _, act := range []struct{ name, label, action string }{
		{"publish", "Publish", "cms.publish"},
		{"unpublish", "Unpublish", "cms.unpublish"},
	} {
		act := act
		rt.Panel.AddAction(panel.CustomAction{
			Collection: "pages",
			Name:       act.name,
			Label:      act.label,
			Scope:      "row",
			Run: func(ctx context.Context, req panel.ActionRequest) (panel.ActionResult, error) {
				payload, _ := json.Marshal(map[string]any{"recordId": req.RecordID})
				if _, err := rt.Panel.ExecuteModuleAction(ctx, req.Session, req.Dataset, act.action, payload); err != nil {
					return panel.ActionResult{}, err
				}
				return panel.ActionResult{Message: act.label + " completed."}, nil
			},
		})
	}
}

func profileErasureHook(rt *Runtime) func(ctx context.Context, dataset, collection, id string, data map[string]any) error {
	return func(context.Context, string, string, string, map[string]any) error { return nil }
}

func profileTenants() []panel.Tenant {
	return []panel.Tenant{
		{ID: meta.DefaultTenant, Name: "Site", Datasets: []string{"site"}},
	}
}

// profileTenantScoped declares no shared CMS collections: under column tenancy every
// CMS collection is tenant-scoped.
func profileTenantScoped() map[string]bool { return nil }
