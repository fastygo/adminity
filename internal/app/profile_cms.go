//go:build cms

package app

import (
	"context"
	"github.com/fastygo/core/meta"
	"net/http"

	"github.com/fastygo/cms/pkg/cms"
	"github.com/fastygo/cms/pkg/presets/site"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/mount"
	"github.com/fastygo/server/pkg/ports"
	"github.com/fastygo/server/pkg/service"
	"github.com/fastygo/server/pkg/store/sqlstore"

	"github.com/fastygo/core/panel"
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

// SeedDemo creates the CMS site dataset and mounts the CMS module.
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
	return mount.MountModules(ctx, svc, map[string][]string{"site": {"cms"}})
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
}

func profileErasureHook(rt *Runtime) func(ctx context.Context, dataset, collection, id string, data map[string]any) error {
	return func(context.Context, string, string, string, map[string]any) error { return nil }
}

func profileTenants() []panel.Tenant {
	return []panel.Tenant{
		{ID: meta.DefaultTenant, Name: "Site", Datasets: []string{"site"}},
	}
}
