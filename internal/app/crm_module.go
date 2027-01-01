package app

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	laravel "go.laravel.com"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
	"github.com/fastygo/crm/pkg/crm"
	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/ports"
	"github.com/fastygo/server/pkg/service"
)

// CRMModule returns the self-contained CRM domain module for appkit.
func CRMModule() appkit.Module {
	var (
		mod *crm.Module
	)
	actions := make([]appkit.Action, 0, len(CRMActions))
	for _, act := range CRMActions {
		actions = append(actions, appkit.Action{Name: act})
	}
	return appkit.Module{
		Name:         "crm",
		ManifestPath: "design/modules/crm/manifest.json",
		Schemas: []appkit.Schema{
			{Dataset: "sales", EntityModel: sales.EntityModel(), ModuleID: "crm"},
		},
		Actions:            actions,
		Dashboards:         CRMDashboards(),
		FieldPolicies:      CRMFieldPolicies(),
		FieldPresentations: CRMFieldPresentations(),
		TenantScoped:       crm.ColumnTenancyPolicy(),
		WrapStore: func(st ports.Store) ports.Store {
			return crm.WrapPrivacyStore(st)
		},
		RegisterServer: func(ctx context.Context, rt *appkit.Runtime, st ports.Store) error {
			if env("ADMINITY_INTAKE_RETENTION", "") != "" {
				return fmt.Errorf("intake retention: ADMINITY_INTAKE_RETENTION is no longer supported; set CRM_INTAKE_RETENTION instead")
			}
			if w, ok := st.(*crm.PrivacyStore); ok {
				rt.SQLStore = w.Store
			}
			m, err := crm.NewModule(rt.Svc, sales.Profile())
			if err != nil {
				return err
			}
			m.AttachStore(st)
			if err := m.ValidateIntakeRetention(); err != nil {
				return err
			}
			mod = m
			return rt.Svc.RegisterModule(m)
		},
		Mount: func(ctx context.Context, svc *service.CoreService) error {
			return MountCRM(ctx, svc)
		},
		SeedDemo: func(ctx context.Context, svc *service.CoreService) error {
			return seedCRMDemo(ctx, svc)
		},
		Migrations: []appkit.Migration{
			{
				Name: "crm.pii_sync",
				Run: func(ctx context.Context, rt *appkit.Runtime) error {
					return syncPIIModel(deferPIIUnflag(ctx), rt.Svc, rt.SQLStore, sales.EntityModel())
				},
			},
			{
				Name: "crm.intake_scrub",
				Run: func(ctx context.Context, rt *appkit.Runtime) error {
					if mod == nil {
						return nil
					}
					tmp := &Runtime{Svc: rt.Svc, crm: mod}
					return tmp.scrubIntake(ctx, time.Now().UTC())
				},
			},
		},
		Jobs: []appkit.Job{
			backupSchedulerJob(),
			{
				Name: "crm.intake_retention",
				Start: func(_ context.Context, rt *appkit.Runtime) (func(), error) {
					if mod == nil {
						return nil, nil
					}
					interval := time.Hour
					if v := env("ADMINITY_INTAKE_RETENTION_INTERVAL", ""); v != "" {
						if d, err := time.ParseDuration(v); err == nil && d > 0 {
							interval = d
						} else {
							slog.Warn("Ignoring invalid ADMINITY_INTAKE_RETENTION_INTERVAL", "value", v)
						}
					}
					ctx, cancel := context.WithCancel(context.Background())
					done := make(chan struct{})
					tmp := &Runtime{Svc: rt.Svc, crm: mod}
					go func() {
						defer close(done)
						t := time.NewTicker(interval)
						defer t.Stop()
						for {
							select {
							case <-ctx.Done():
								return
							case now := <-t.C:
								if err := tmp.scrubIntake(ctx, now.UTC()); err != nil && ctx.Err() == nil {
									slog.Error("Intake retention failed", "error", err)
								}
							}
						}
					}()
					return func() {
						cancel()
						<-done
					}, nil
				},
			},
		},
		ErasureHook: func(rt *appkit.Runtime) panel.ErasureHook {
			return func(ctx context.Context, dataset, collection, id string, data map[string]any) error {
				if mod == nil || !rt.Svc.IsMounted(dataset, "crm") {
					return nil
				}
				return mod.ScrubErasedContact(ctx, dataset, collection, id, data)
			}
		},
		RestoreHook: func(rt *appkit.Runtime) func(ctx context.Context) error {
			return func(ctx context.Context) error {
				if mod == nil {
					return nil
				}
				tmp := &Runtime{Svc: rt.Svc, crm: mod}
				return tmp.scrubIntake(ctx, time.Now().UTC())
			}
		},
		RegisterPanel: func(rt *appkit.Runtime) error {
			if err := registerExtraLocales(rt.Panel); err != nil {
				return err
			}
			tmp := &Runtime{Svc: rt.Svc, Panel: rt.Panel, sqlStore: rt.SQLStore, crm: mod}
			registerPIIUnflag(tmp)
			registerExtensionRoutes(rt.Panel)
			rt.Panel.AddPage(panel.CustomPage{
				Slug:     "crm-reports",
				Title:    "CRM Reports",
				Icon:     "file-text",
				Markdown: "# CRM Reports\n\nOperational overview for the sales pipeline.",
			})
			rt.Panel.AddAction(panel.CustomAction{
				Name:       "pipeline_summary",
				Label:      "Pipeline summary",
				Scope:      "header",
				Dataset:    "sales",
				Collection: "deals",
				Grant:      "read",
				Run: func(ctx context.Context, req panel.ActionRequest) (panel.ActionResult, error) {
					recs, err := rt.Svc.ListRecords(ctx, domain.OfflinePrincipal{}, req.Dataset, req.Collection)
					if err != nil {
						return panel.ActionResult{}, err
					}
					return panel.ActionResult{Message: fmt.Sprintf("Active deals in pipeline: %d", len(recs))}, nil
				},
			})
			for name, action := range CRMActions {
				action := action
				rt.Panel.HandleAPI("crm", "POST /api/modules/crm/{dataset}/"+name, func(w http.ResponseWriter, r *http.Request, s panel.Session) {
					tmp.handleCRMAction(w, r, s, action)
				})
			}
			return nil
		},
		DemoTenants: func() []panel.Tenant {
			return []panel.Tenant{
				{ID: meta.DefaultTenant, Name: "Acme HQ", Datasets: []string{"sales"}},
				{ID: "acme-eu", Name: "Acme Europe", Datasets: []string{"sales_eu"}},
			}
		},
	}
}

// Modules returns the ordered list of modules enabled in Adminity.
// This single list drives both the Go server and the UI screen composer.
func Modules() []appkit.Module {
	return []appkit.Module{CRMModule()}
}

// idleTimeoutFromEnv reads ADMINITY_IDLE_TIMEOUT, a Go duration such as "5s". It lets end-to-end
// tests wait for idle expiry; unset keeps the default.
func idleTimeoutFromEnv() (time.Duration, error) {
	raw := env("ADMINITY_IDLE_TIMEOUT", "")
	if raw == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("ADMINITY_IDLE_TIMEOUT must be a positive duration, got %q", raw)
	}
	return d, nil
}

// AppConfig builds the appkit.Config for Adminity.
func AppConfig(ui fs.FS) appkit.Config {
	idle, err := idleTimeoutFromEnv()
	if err != nil {
		slog.Error(err.Error())
	}
	return appkit.Config{
		IdleTimeout: idle,
		AppName: "adminity",
		Brand:   env("ADMINITY_BRAND", "Adminity"),
		Version: Version,
		Path:    env("ADMINITY_PATH", "/admin"),
		DataDir: DataDir(),
		UI:      ui,
		Modules: Modules(),
		ExtraCommands: []laravel.Command{
			&disasterBackupCmd{},
			&disasterRestoreCmd{},
		},
	}
}
