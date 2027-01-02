package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go.laravel.com/mail"
)

// fileMailTransport writes outgoing emails to <dataDir>/mail.log (and logs a
// summary via slog) when MAIL_MAILER is unset or "log", making password reset
// links inspectable in local development and end-to-end tests.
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

// Handler mounts the panel through the shared appkit runtime.
func (rt *Runtime) Handler() (http.Handler, error) {
	return rt.Runtime.Handler()
}
