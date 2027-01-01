package app

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"
)

// makeUser creates or updates a local user account and assigns its panel role (adminity:make-user).
type makeUser struct {
	email    string
	username string
	name     string
	password string
	role     string
}

func (*makeUser) Name() string { return "adminity:make-user" }
func (*makeUser) Description() string {
	return "Create or update a user account: --email, --username, --name, --password, --role (admin, editor, viewer or a custom role)"
}

func (m *makeUser) Flags(fs *flag.FlagSet) {
	fs.StringVar(&m.email, "email", "", "email address")
	fs.StringVar(&m.username, "username", "", "username")
	fs.StringVar(&m.name, "name", "", "display name")
	fs.StringVar(&m.password, "password", "", "password (minimum 8 characters)")
	fs.StringVar(&m.role, "role", "admin", "panel role")
}

func (m *makeUser) Run(ctx context.Context, c *console.Console) error {
	email := strings.TrimSpace(m.email)
	username := strings.TrimSpace(m.username)
	name := strings.TrimSpace(m.name)
	password := m.password
	role := strings.TrimSpace(m.role)
	if role == "" {
		role = "admin"
	}
	if email == "" && username == "" {
		var err error
		if email, err = c.Ask(ctx, "Email"); err != nil {
			return err
		}
		email = strings.TrimSpace(email)
	}
	if username == "" {
		if local, _, ok := strings.Cut(email, "@"); ok && local != "" {
			username = local
		} else {
			username = email
		}
	}
	if email == "" {
		if strings.Contains(username, "@") {
			email = username
		} else {
			email = username + "@localhost"
		}
	}
	if name == "" {
		name = username
	}
	if password == "" {
		var err error
		if password, err = c.Secret(ctx, "Password"); err != nil {
			return err
		}
	}
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	rt, err := OpenStores(ctx)
	if err != nil {
		return err
	}
	defer rt.Close()
	if _, err := rt.Users.UpsertUser(ctx, email, username, role, password); err != nil {
		return err
	}
	if err := rt.Meta.PutUser(ctx, username, name, role); err != nil {
		return err
	}
	c.Successf("User %s (%s) is ready with the %s role.", username, email, role)
	return nil
}

// install prepares the data directory and initial CRM datasets (adminity:install).
type install struct {
	demo bool
}

func (*install) Name() string { return "adminity:install" }
func (*install) Description() string {
	return "Create the data directory, databases and initial CRM datasets (pass --demo or ADMINITY_DEMO=1 to seed sample records)"
}

func (i *install) Flags(fs *flag.FlagSet) {
	fs.BoolVar(&i.demo, "demo", false, "seed sample CRM demo records")
}

func (i *install) Run(ctx context.Context, c *console.Console) error {
	tenantsCfg, err := loadTenantsConfig(DataDir())
	if err != nil {
		return err
	}
	rt, err := OpenStores(ctx)
	if err != nil {
		return err
	}
	defer rt.Close()
	wantDemo := i.demo || env("ADMINITY_DEMO", "") == "1"
	if wantDemo {
		if err := SeedDemo(ctx, rt.Svc); err != nil {
			return err
		}
		if tenantsCfg != nil {
			if err := EnsureCRMDatasets(ctx, rt.Svc, tenantsCfg.allDatasets()); err != nil {
				return err
			}
		}
	} else {
		var datasets []string
		if tenantsCfg != nil {
			datasets = tenantsCfg.allDatasets()
		}
		if err := EnsureCRMDatasets(ctx, rt.Svc, datasets); err != nil {
			return err
		}
	}
	if err := rt.syncPII(ctx); err != nil {
		return err
	}
	c.Successf("Adminity is installed in %s.", DataDir())
	c.Line(fmt.Sprintf("Start it with adminity serve and open %s. For development sign-in, set ADMINITY_ENV=dev.", env("ADMINITY_PATH", "/admin")))
	if !DevMode() {
		c.Info(productionLoginMessage)
	}
	return nil
}

// backup writes a backup now (adminity:backup).
type backup struct{}

func (backup) Name() string        { return "adminity:backup" }
func (backup) Description() string { return "Write a backup of every dataset" }

func (backup) Run(ctx context.Context, c *console.Console) error {
	rt, err := Open(ctx, nil)
	if err != nil {
		return err
	}
	defer rt.Close()
	backups, err := rt.Panel.CreateTenantBackups(ctx, "scheduled")
	if err != nil {
		return err
	}
	for _, b := range backups {
		c.Successf("Wrote %s (tenant=%s, %d bytes).", b.Name, b.TenantID, b.Size)
	}
	return nil
}
