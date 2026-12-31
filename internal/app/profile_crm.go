package app

import (
	"context"
	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"

	"github.com/fastygo/crm/pkg/crm"
	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/ports"
	"github.com/fastygo/server/pkg/service"
)

// BuildProfile names the compiled domain module.
const BuildProfile = "crm"

func wrapProfileStore(st ports.Store) ports.Store { return crm.WrapPrivacyStore(st) }

func profileSQLStore(rt *Runtime, st ports.Store) {
	if w, ok := st.(*crm.PrivacyStore); ok {
		rt.sqlStore = w.Store
	}
}

func registerProfileModule(ctx context.Context, rt *Runtime, st ports.Store) error {
	mod, err := crm.NewModule(rt.Svc, sales.Profile())
	if err != nil {
		return err
	}
	mod.AttachStore(st)
	rt.crm = mod
	if err := mod.ValidateIntakeRetention(); err != nil {
		return err
	}
	return rt.Svc.RegisterModule(mod)
}

func seedProfile(ctx context.Context, svc *service.CoreService) error { return seedCRMDemo(ctx, svc) }

func mountProfile(ctx context.Context, svc *service.CoreService) error { return MountCRM(ctx, svc) }

func (rt *Runtime) syncProfilePII(ctx context.Context) error { return rt.syncPII(ctx) }

func registerProfileRoutes(rt *Runtime) {
	registerPIIUnflag(rt)
	registerCRMRoutes(rt)
	for _, fp := range CRMFieldPolicies() {
		rt.Panel.AddFieldPolicy(fp)
	}
	for _, fp := range CRMFieldPresentations() {
		rt.Panel.AddFieldPresentation(fp)
	}
	for _, d := range CRMDashboards() {
		rt.Panel.AddDashboard(d)
	}
}

func profileErasureHook(rt *Runtime) func(ctx context.Context, dataset, collection, id string, data map[string]any) error {
	return func(ctx context.Context, dataset, collection, id string, data map[string]any) error {
		if !rt.Svc.IsMounted(dataset, "crm") {
			return nil
		}
		return rt.crm.ScrubErasedContact(ctx, dataset, collection, id, data)
	}
}

func profileTenants() []panel.Tenant {
	return []panel.Tenant{
		{ID: meta.DefaultTenant, Name: "Acme HQ", Datasets: []string{"sales"}},
		{ID: "acme-eu", Name: "Acme Europe", Datasets: []string{"sales_eu"}},
	}
}

func profileTenantScoped() map[string]bool { return crm.ColumnTenancyPolicy() }
