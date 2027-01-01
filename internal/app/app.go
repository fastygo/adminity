// Package app wires Adminity as a Laravel Go application: the fastygo/server core with the
// fastygo/crm module, the panel, and the adminity:* commands.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	fgauth "github.com/fastygo/auth"
	laravel "go.laravel.com"
	lgauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/mail"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/fastygo/crm/pkg/crm"
	"github.com/fastygo/crm/pkg/presets/sales"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/mount"
	"github.com/fastygo/server/pkg/ports"
	"github.com/fastygo/server/pkg/service"
	"github.com/fastygo/server/pkg/store/factory"
	"github.com/fastygo/server/pkg/store/sqlstore"

	"github.com/fastygo/core/storage"

	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
)

// Version is the Adminity version.
const Version = "0.1.0-dev"

// Runtime holds the opened core and panel store.
type Runtime struct {
	crm           *crm.Module
	sqlStore      *sqlstore.Store
	auth          *authStore
	httpHandler   http.Handler
	privacyMu     sync.Mutex
	stopRetention func()
	Svc           *service.CoreService
	Meta          *meta.Store
	Users         *fgauth.Users
	Tokens        *fgauth.TokenGuard
	Panel         *panel.Panel
	media         ports.MediaStore
	close         []func() error
}

// Close releases databases.
func (rt *Runtime) Close() error {
	rt.privacyMu.Lock()
	stop := rt.stopRetention
	rt.stopRetention = nil
	rt.privacyMu.Unlock()
	if stop != nil {
		stop()
	}
	for _, c := range rt.close {
		_ = c()
	}
	return nil
}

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

// OpenStores opens the core store and the panel store and registers the CRM module.
func OpenStores(ctx context.Context) (*Runtime, error) {
	dataDir := DataDir()
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, err
	}
	st, err := factory.Open(ctx, env("ADMINITY_DSN", "sqlite://"+filepath.Join(dataDir, "adminity.db")))
	if err != nil {
		return nil, err
	}
	original := st
	st = wrapProfileStore(st)
	svc := service.NewCoreService(st, st, st, st, st)
	m, err := openMeta(ctx, dataDir)
	if err != nil {
		st.Close()
		return nil, err
	}
	authDB, err := openAuthStore(ctx, dataDir, DevMode())
	if err != nil {
		m.Close()
		st.Close()
		return nil, err
	}
	rt := &Runtime{
		Svc:    svc,
		Meta:   m,
		auth:   authDB,
		Users:  authDB.users,
		Tokens: authDB.tokens,
		media:  original,
		close:  []func() error{st.Close, m.Close, authDB.Close},
	}
	profileSQLStore(rt, st)
	if env("ADMINITY_INTAKE_RETENTION", "") != "" {
		rt.Close()
		return nil, fmt.Errorf("intake retention: ADMINITY_INTAKE_RETENTION is no longer supported; set CRM_INTAKE_RETENTION instead")
	}
	if err := registerProfileModule(ctx, rt, st); err != nil {
		rt.Close()
		return nil, err
	}
	return rt, nil
}

// Open opens the stores, seeds the demo datasets in development and builds the panel.
func Open(ctx context.Context, ui fs.FS) (*Runtime, error) {
	rt, err := OpenStores(ctx)
	if err != nil {
		return nil, err
	}
	dev := DevMode()
	if dev && env("ADMINITY_DEMO", "1") == "1" {
		if err := seedProfile(ctx, rt.Svc); err != nil {
			rt.Close()
			return nil, fmt.Errorf("seed demo: %w", err)
		}
	}
	if err := rt.syncProfilePII(ctx); err != nil {
		rt.Close()
		return nil, err
	}
	if err := mountProfile(ctx, rt.Svc); err != nil {
		rt.Close()
		return nil, fmt.Errorf("mount %s: %w", BuildProfile, err)
	}
	if err := mount.CheckMounts(ctx, rt.Svc); err != nil {
		rt.Close()
		return nil, err
	}
	rt.Svc.RequireMounts()
	social, err := loadSocialAuth(DataDir())
	if err != nil {
		rt.Close()
		return nil, err
	}
	cfg := panel.Config{
		Social: social,
		Path:   env("ADMINITY_PATH", "/admin"), Brand: env("ADMINITY_BRAND", "Adminity"),
		Dev: dev, UI: ui, DataDir: DataDir(), Version: Version,
		// Upload bytes live in the fastygo/server blob store of the database selected by ADMINITY_DSN.
		Media:  rt.media,
		Users:  rt.Users,
		Tokens: rt.Tokens,
	}
	tenantsCfg, err := loadTenantsConfig(DataDir())
	if err != nil {
		rt.Close()
		return nil, err
	}
	if tenantsCfg != nil {
		cfg.Tenancy = tenantsCfg.panelTenancy()
	} else if dev && env("ADMINITY_DEMO", "1") == "1" {
		cfg.Tenancy = &panel.Tenancy{
			Label:        "Workspace",
			TenantScoped: profileTenantScoped(),
			Of: func(_ context.Context, _ meta.Session) []panel.Tenant {
				return profileTenants()
			},
		}
	}
	if rt.sqlStore != nil {
		cfg.IndexLister = rt.sqlStore.ListIndexes
	}
	if err := rt.scrubIntake(ctx, time.Now().UTC()); err != nil {
		rt.Close()
		return nil, err
	}
	rt.Panel = panel.New(rt.Svc, rt.Meta, cfg)
	rt.Panel.AddErasureHook(profileErasureHook(rt))
	rt.Panel.AddRestoreHook(func(ctx context.Context) error {
		return rt.scrubIntake(ctx, time.Now().UTC())
	})
	registerProfileRoutes(rt)
	if err := rt.migrateUploads(ctx); err != nil {
		rt.Close()
		return nil, err
	}

	if err := rt.Panel.SeedRoles(ctx); err != nil {
		rt.Close()
		return nil, err
	}
	return rt, nil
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

// Options returns the Laravel Go application options.
func Options(ui fs.FS) laravel.Options {
	ctx := context.Background()
	dataDir := DataDir()
	authDB, err := openAuthStore(ctx, dataDir, DevMode())
	if err != nil {
		panic(err)
	}
	appKey, err := ensureAppKey(dataDir)
	if err != nil {
		panic(err)
	}
	mailLogPath := env("ADMINITY_MAIL_LOG", filepath.Join(dataDir, "mail.log"))
	social, err := loadStartupSocialAuth(ctx, dataDir)
	if err != nil {
		panic(err)
	}
	opts := laravel.Options{
		Drivers: []db.Driver{sqlite.Driver, postgres.Driver},
		Users:   []laravel.UserProvider{laravel.Users[fgauth.User](authDB.users)},
		Mailers: map[string]mail.Transport{
			"log": &fileMailTransport{path: mailLogPath},
		},
		Configure: func(cfg *config.Config, _ *config.Env) {
			cfg.App.Key = appKey
			cfg.App.URL = env("APP_URL", "http://localhost:8000")
			cfg.Database.Default = ""
			cfg.Database.URL = authDB.dsn
			cfg.Session.Driver = "database"
			cfg.Session.Table = "sessions"
			cfg.Session.Cookie = "laravel_session"
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Remove(middleware.ValidateCSRFToken{}, middleware.TrustHosts{})
			m.Web = append(m.Web, fgauth.RememberHash{}, lgauth.Session[fgauth.User]{}, fgauth.SessionBridge{})
		},
		Routes: laravel.Routes{
			Web: func(r *routing.Router, cfg *config.Config) {
				rt, err := Open(context.Background(), ui)
				if err != nil {
					panic(err)
				}
				rt.startIntakeRetention()
				panel.Mount(r, rt.Panel)
				r.Get("/", func(req *web.Request) *web.Response { return web.Redirect(rt.Panel.Path() + "/") })
			},
		},
		Commands: []laravel.Command{&makeUser{}, &install{}, backup{}},
	}
	registerSocial(&opts, social)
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

// migrateUploads moves file-based uploads (<data>/uploads/<digest>, indexed in the meta uploads table)
// into the media store, following core ADR-0002. It is idempotent; the old files and table stay as a backup.
func (rt *Runtime) migrateUploads(ctx context.Context) error {
	legacy := storage.Dir{Root: DataDir()}
	res, err := rt.Panel.MigrateFileUploads(ctx, func(ctx context.Context, digest string) ([]byte, error) {
		return legacy.Get(ctx, "uploads/"+digest)
	})
	if err != nil {
		return fmt.Errorf("migrate uploads: %w", err)
	}
	for _, s := range res.Skipped {
		slog.Warn("Legacy upload not migrated: file missing or digest mismatch", "upload", s)
	}
	if res.Rows > 0 && res.Migrated != res.Rows {
		slog.Warn("Legacy uploads migrated partially", "rows", res.Rows, "migrated", res.Migrated)
	}
	return nil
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
