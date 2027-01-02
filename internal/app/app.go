// Package app wires Adminity as a Laravel Go application: the fastygo/server core with the
// fastygo/crm module, the panel, and the adminity:* commands.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/fastygo/crm/pkg/crm"
	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/mount"
	"github.com/fastygo/server/pkg/ports"
	"github.com/fastygo/server/pkg/service"
	"github.com/fastygo/server/pkg/store/sqlstore"

	laravel "go.laravel.com"

	"github.com/fastygo/core/appkit"

	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
)

// Version is the Adminity version.
const Version = "0.1.0-dev"

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// DevMode reports whether development mode is on: ADMINITY_ENV=dev|development|local, or APP_ENV the same.
// Production is the default, so the test login is off unless development is asked for explicitly.
func DevMode() bool {
	v := strings.ToLower(env("ADMINITY_ENV", env("APP_ENV", "production")))
	return v == "dev" || v == "development" || v == "local"
}

// DataDir is where databases, uploads and backups live.
func DataDir() string { return env("ADMINITY_DATA", "data") }

// CoreDSN returns the core database DSN. ADMINITY_DSN overrides it;
// otherwise SQLite uses <data>/adminity.db.
func CoreDSN(dataDir string) string {
	return env("ADMINITY_DSN", "sqlite://"+filepath.Join(dataDir, "adminity.db"))
}

// MetaDSN is the panel metadata DSN. ADMINITY_META_DSN overrides it. Otherwise PostgreSQL core databases
// hold metadata in the same database (panel_ tables; legacy adminity_panel_ tables are renamed on open), and SQLite keeps <data>/panel.db.
func MetaDSN(dataDir string) string {
	if v := env("ADMINITY_META_DSN", ""); v != "" {
		return v
	}
	core := env("ADMINITY_DSN", "sqlite://"+filepath.Join(dataDir, "adminity.db"))
	if strings.HasPrefix(core, "postgres://") || strings.HasPrefix(core, "postgresql://") {
		return core
	}
	return "sqlite://" + filepath.Join(dataDir, "panel.db")
}

func openMeta(ctx context.Context, dataDir string) (*meta.Store, error) {
	dsn := MetaDSN(dataDir)
	m, err := meta.OpenDSN(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if m.Dialect() == "postgres" {
		if _, err := m.ImportSQLite(ctx, filepath.Join(dataDir, "panel.db")); err != nil {
			m.Close()
			return nil, fmt.Errorf("import panel.db: %w", err)
		}
	}
	return m, nil
}

// Runtime is the Adminity view of the shared appkit runtime.
type Runtime struct {
	*appkit.Runtime
	crm           *crm.Module
	sqlStore      *sqlstore.Store
	media         ports.MediaStore
	privacyMu     sync.Mutex
	stopRetention func()
}

func wrapRuntime(core *appkit.Runtime) *Runtime {
	if core == nil {
		return nil
	}
	return &Runtime{
		Runtime:  core,
		crm:      crmRuntimeModule,
		sqlStore: core.SQLStore,
		media:    core.Media,
	}
}

// Close stops retention and releases the shared runtime.
func (rt *Runtime) Close() error {
	rt.privacyMu.Lock()
	stop := rt.stopRetention
	rt.stopRetention = nil
	rt.privacyMu.Unlock()
	if stop != nil {
		stop()
	}
	if rt.Runtime == nil {
		return nil
	}
	return rt.Runtime.Close()
}

// OpenStores opens the core store and the panel store through appkit.
func OpenStores(ctx context.Context) (*Runtime, error) {
	core, err := appkit.OpenStores(ctx, AppConfig(nil))
	if err != nil {
		return nil, err
	}
	return wrapRuntime(core), nil
}

// Open opens the stores, seeds the demo datasets in development and builds the panel through appkit.
func Open(ctx context.Context, ui fs.FS) (*Runtime, error) {
	core, err := appkit.Open(ctx, AppConfig(ui))
	if err != nil {
		return nil, err
	}
	return wrapRuntime(core), nil
}

const productionLoginMessage = "Create a user with adminity:make-user --email <email> --password <password> --role admin to sign in."

// MountCRM mounts CRM on every existing dataset whose schema is compatible with it.
// Mounts live only for the lifetime of the process, so this runs at every start, in every mode.
// It does not create datasets or sample records.
func MountCRM(ctx context.Context, svc *service.CoreService) error {
	missing, err := svc.MissingMounts(ctx)
	if err != nil {
		return err
	}
	mounts := map[string][]string{}
	for _, m := range missing {
		if m.Module == "crm" {
			mounts[m.DatasetID] = append(mounts[m.DatasetID], "crm")
		}
	}
	if len(mounts) == 0 {
		return nil
	}
	return mount.MountModules(ctx, svc, mounts)
}

type preset struct {
	id    string
	model json.RawMessage
}

// EnsureCRMDatasets creates empty CRM datasets when they do not exist and mounts CRM,
// without inserting sample demo records.
func EnsureCRMDatasets(ctx context.Context, svc *service.CoreService, datasetIDs []string) error {
	if len(datasetIDs) == 0 {
		datasetIDs = []string{"sales"}
	}
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListDatasets(ctx, admin)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, d := range existing {
		have[d.ID] = true
	}
	model := sales.EntityModel()
	for _, id := range datasetIDs {
		if !have[id] {
			if _, err := svc.CreateDataset(ctx, admin, domain.Dataset{ID: id, Name: id, EntityModel: model}); err != nil {
				return err
			}
		}
		if err := mount.MountModules(ctx, svc, map[string][]string{id: {"crm"}}); err != nil {
			return err
		}
	}
	return nil
}

// SeedDemo creates the CRM demo datasets from the fastygo/crm presets when they do not exist, mounts CRM and adds sample records.
func SeedDemo(ctx context.Context, svc *service.CoreService) error {
	return seedProfile(ctx, svc)
}

func seedCRMDemo(ctx context.Context, svc *service.CoreService) error {
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListDatasets(ctx, admin)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, d := range existing {
		have[d.ID] = true
	}
	for _, p := range []preset{{"sales", sales.EntityModel()}, {"sales_eu", sales.EntityModel()}} {
		if !have[p.id] {
			if _, err := svc.CreateDataset(ctx, admin, domain.Dataset{ID: p.id, Name: p.id, EntityModel: p.model}); err != nil {
				return err
			}
		}
		if err := mount.MountModules(ctx, svc, map[string][]string{p.id: {"crm"}}); err != nil {
			return err
		}
	}
	if err := seedSales(ctx, svc); err != nil {
		return err
	}
	return seedSalesEU(ctx, svc)
}

// Options returns the Laravel Go application options built via fastygo/core/appkit.
func Options(ui fs.FS) laravel.Options {
	opts := appkit.Options(AppConfig(ui))
	configureMail(&opts, DataDir())
	return opts
}

// CRMFieldPolicies keeps the CRM workflow fields and the audit log read-only in the panel,
// as the former schema.markManaged rule did. fastygo/crm should register this from its WorkflowProfile.
func CRMFieldPolicies() []panel.FieldPolicy {
	return []panel.FieldPolicy{
		{Collection: "deals", Fields: []string{"stage", "status", "pipeline"}},
		{Collection: "audit_log"},
	}
}

// CRMFieldPresentations shows the pipeline and stage of CRM deals as the standard muted badge
// and makes both fields filterable. Filter order is the original schema order.
func CRMFieldPresentations() []panel.FieldPresentation {
	profile := sales.Profile()
	pipeline := sales.DefaultPipeline()
	stageSet := map[string]bool{pipeline.InitialStage: true}
	for from, tos := range pipeline.AllowedTransitions {
		stageSet[from] = true
		for to := range tos {
			stageSet[to] = true
		}
	}
	for stage := range pipeline.TerminalStages {
		stageSet[stage] = true
	}
	preferred := []string{"new", "qualified", "proposal", "won", "lost"}
	var stages []string
	for _, st := range preferred {
		if stageSet[st] {
			stages = append(stages, st)
			delete(stageSet, st)
		}
	}
	var rest []string
	for st := range stageSet {
		rest = append(rest, st)
	}
	sort.Strings(rest)
	stages = append(stages, rest...)
	statuses := append([]string{profile.Stage.OpenStatus}, profile.Stage.ClosedStatuses...)
	return []panel.FieldPresentation{{
		Collection: "deals",
		Fields: map[string]panel.FieldDisplayHint{
			"pipeline": {Display: "badge", Filterable: true, FilterChoices: []string{pipeline.Name}},
			"stage":    {Display: "badge", Filterable: true, FilterChoices: stages},
			"status":   {Filterable: true, FilterChoices: statuses},
		},
		FilterOrder: []string{"pipeline", "stage", "contactId", "status", "lastActivityAt"},
	}}
}

// CRMDashboards registers the CRM dashboard with stat, trend, chart and table widgets.
func CRMDashboards() []panel.Dashboard {
	return []panel.Dashboard{{
		ID: "crm", Title: "CRM dashboard", Titles: map[string]string{"ru": "Дашборд CRM"},
		Widgets: []panel.Widget{
			{ID: "deals", Title: "Deals", Titles: map[string]string{"ru": "Сделки"}, Type: "stat", Resource: "sales/deals", Query: panel.AggregateQuery{Op: "count"}},
			{ID: "amount", Title: "Pipeline amount by currency", Titles: map[string]string{"ru": "Сумма воронки по валютам"}, Type: "chart", Resource: "sales/deals", Query: panel.AggregateQuery{Op: "sum", Field: "amount", GroupBy: "currency"}},
			{ID: "by-stage", Title: "Deals by stage", Titles: map[string]string{"ru": "Сделки по стадиям"}, Type: "chart", Resource: "sales/deals", Query: panel.AggregateQuery{Op: "count", GroupBy: "stage"}},
			{ID: "created", Title: "Deals created by day", Titles: map[string]string{"ru": "Сделки по дням создания"}, Type: "trend", Resource: "sales/deals", Query: panel.AggregateQuery{Op: "count", TimeField: "createdAt", Interval: "day"}},
			{ID: "recent", Title: "Recent deals", Titles: map[string]string{"ru": "Недавние сделки"}, Type: "table", Resource: "sales/deals", Columns: []string{"title", "stage", "amount"}, Limit: 5},
		},
	}}
}
