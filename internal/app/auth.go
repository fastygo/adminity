package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	fgauth "github.com/fastygo/auth"
	_ "github.com/jackc/pgx/v5/stdlib"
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
	_ "modernc.org/sqlite"

	"github.com/fastygo/core/panel"
)

type authStore struct {
	db      *sql.DB
	dsn     string
	dialect fgauth.Dialect
	users   *fgauth.Users
	tokens  *fgauth.TokenGuard
}

func (a *authStore) Close() error {
	if a == nil || a.db == nil {
		return nil
	}
	return a.db.Close()
}

// AuthDSN returns the database DSN for Entity v3 auth system tables (users,
// sessions, password_reset_tokens, api_tokens). ADMINITY_AUTH_DSN overrides it;
// otherwise PostgreSQL deployments share ADMINITY_DSN and SQLite deployments
// use <data>/auth.db.
func AuthDSN(dataDir string) string {
	if v := env("ADMINITY_AUTH_DSN", ""); v != "" {
		return v
	}
	core := env("ADMINITY_DSN", "sqlite://"+filepath.Join(dataDir, "adminity.db"))
	if strings.HasPrefix(core, "postgres://") || strings.HasPrefix(core, "postgresql://") {
		return core
	}
	return "sqlite://" + filepath.Join(dataDir, "auth.db")
}

func openAuthStore(ctx context.Context, dataDir string, dev bool) (*authStore, error) {
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, err
	}
	dsn := AuthDSN(dataDir)
	var (
		raw     *sql.DB
		dialect fgauth.Dialect
		err     error
	)
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		dialect = fgauth.Postgres
		raw, err = sql.Open("pgx", dsn)
	} else {
		dialect = fgauth.SQLite
		path := strings.TrimPrefix(dsn, "sqlite://")
		if path == "" {
			path = filepath.Join(dataDir, "auth.db")
		}
		raw, err = sql.Open("sqlite", path)
		if err == nil {
			raw.SetMaxOpenConns(1)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("open auth db: %w", err)
	}
	if err := fgauth.EnsureSystemTables(ctx, raw, dialect); err != nil {
		_ = raw.Close()
		return nil, fmt.Errorf("ensure auth tables: %w", err)
	}
	users := fgauth.NewUsers(raw, dialect)
	if dev {
		if _, err := users.SeedDevAdmin(ctx, func(k string) string {
			switch k {
			case fgauth.DevSeedEnv:
				return "1"
			case "APP_ENV":
				return "local"
			default:
				return os.Getenv(k)
			}
		}); err != nil {
			_ = raw.Close()
			return nil, fmt.Errorf("seed dev admin: %w", err)
		}
	}
	tokens := fgauth.NewTokenGuard(raw, dialect, users, fgauth.TokenGuardOptions{
		TenantColumn:  true,
		RevokedColumn: true,
	})
	return &authStore{
		db:      raw,
		dsn:     dsn,
		dialect: dialect,
		users:   users,
		tokens:  tokens,
	}, nil
}

// ensureAppKey returns APP_KEY from the environment, or loads/creates a stable
// 32-byte base64 key in <dataDir>/.app_key so sessions and encrypted 2FA secrets
// remain valid across restarts.
func ensureAppKey(dataDir string) (string, error) {
	if v := env("APP_KEY", ""); v != "" {
		return v, nil
	}
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return "", err
	}
	keyPath := filepath.Join(dataDir, ".app_key")
	if b, err := os.ReadFile(keyPath); err == nil {
		if k := strings.TrimSpace(string(b)); k != "" {
			return k, nil
		}
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	key := "base64:" + base64.StdEncoding.EncodeToString(raw[:])
	if err := os.WriteFile(keyPath, []byte(key+"\n"), 0o600); err != nil {
		return "", err
	}
	return key, nil
}

// fileMailTransport writes outgoing emails to <dataDir>/mail.log (and logs a
// summary via slog) when MAIL_MAILER is unset or "log", making password reset
// links inspectable in local development and end-to-end tests.
type fileMailTransport struct {
	mu   sync.Mutex
	path string
}

func (t *fileMailTransport) Send(_ context.Context, email *mail.Email) error {
	if email == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(t.path), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(t.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	to := make([]string, 0, len(email.To))
	for _, a := range email.To {
		to = append(to, a.Email)
	}
	entry := fmt.Sprintf("--- %s ---\nTo: %s\nSubject: %s\n\n%s\n\n",
		time.Now().UTC().Format(time.RFC3339),
		strings.Join(to, ", "),
		email.Subject,
		email.Text,
	)
	if _, err := f.WriteString(entry); err != nil {
		return err
	}
	slog.Info("mail captured", "to", strings.Join(to, ","), "subject", email.Subject, "file", t.path)
	return nil
}

// Handler mounts rt.Panel on a Laravel Go application configured with rt.Users,
// database sessions, remember-me cookies, and SessionBridge. Callers should
// close rt (which also closes the Laravel Go app).
func (rt *Runtime) Handler() (http.Handler, error) {
	if rt.httpHandler != nil {
		return rt.httpHandler, nil
	}
	if rt.auth == nil {
		return nil, fmt.Errorf("auth store is not open")
	}
	dataDir := DataDir()
	appKey, err := ensureAppKey(dataDir)
	if err != nil {
		return nil, err
	}
	mailLogPath := env("ADMINITY_MAIL_LOG", filepath.Join(dataDir, "mail.log"))
	opts := laravel.Options{
		Drivers: []db.Driver{sqlite.Driver, postgres.Driver},
		Users:   []laravel.UserProvider{laravel.Users[fgauth.User](rt.Users)},
		Mailers: map[string]mail.Transport{
			"log": &fileMailTransport{path: mailLogPath},
		},
		Configure: func(cfg *config.Config, _ *config.Env) {
			cfg.App.Key = appKey
			cfg.App.URL = env("APP_URL", "http://localhost:8000")
			cfg.Database.Default = ""
			cfg.Database.URL = rt.auth.dsn
			cfg.Session.Driver = "database"
			cfg.Session.Table = "sessions"
			cfg.Session.Cookie = "laravel_session"
		},
		Middleware: func(m *laravel.Middleware, sessionCfg *config.Config) {
			m.Remove(middleware.ValidateCSRFToken{}, middleware.TrustHosts{})
			m.Global = panel.WithStreamingUploads(m.Global)
			m.Web = panel.WithConcurrentSessions(m.Web, sessionCfg.Session.Encrypt)
			m.Web = append(m.Web, fgauth.RememberHash{}, lgauth.Session[fgauth.User]{}, fgauth.SessionBridge{})
		},
		Routes: laravel.Routes{
			Web: func(r *routing.Router, _ *config.Config) {
				panel.Mount(r, rt.Panel)
				r.Get("/", func(req *web.Request) *web.Response { return web.Redirect(rt.Panel.Path() + "/") })
			},
		},
	}
	if rt.Panel != nil {
		registerSocial(&opts, rt.Panel.Social())
	}
	app, err := laravel.New(opts)
	if err != nil {
		return nil, err
	}
	rt.httpHandler = app
	rt.close = append(rt.close, app.Close)
	return app, nil
}
