package app

import (
	"context"
	"flag"
	"fmt"
	"os"

	"go.laravel.com/console"
)

func flags(name string, args []string, define func(fs *flag.FlagSet)) (*flag.FlagSet, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	define(fs)
	return fs, fs.Parse(args)
}

// makeUser assigns a panel role to a username (adminity:make-user).
type makeUser struct{}

func (makeUser) Name() string { return "adminity:make-user" }
func (makeUser) Description() string {
	return "Assign a panel role to a user: --username, --name, --role (admin, editor, viewer or a custom role)"
}

func (makeUser) Run(ctx context.Context, c *console.Console) error {
	var username, name, role string
	if _, err := flags("adminity:make-user", os.Args[2:], func(fs *flag.FlagSet) {
		fs.StringVar(&username, "username", "", "username")
		fs.StringVar(&name, "name", "", "display name")
		fs.StringVar(&role, "role", "admin", "panel role")
	}); err != nil {
		return err
	}
	if username == "" {
		var err error
		if username, err = c.Ask(ctx, "Username"); err != nil {
			return err
		}
	}
	if name == "" {
		name = username
	}
	rt, err := OpenStores(ctx)
	if err != nil {
		return err
	}
	defer rt.Close()
	if err := rt.Meta.PutUser(ctx, username, name, role); err != nil {
		return err
	}
	c.Successf("User %s has the %s role.", username, role)
	if DevMode() {
		c.Info("Development mode: sign in with the test account admin / admin@123.")
	} else {
		c.Info(productionLoginMessage)
	}
	return nil
}

// install prepares the data directory and demo datasets (adminity:install).
type install struct{}

func (install) Name() string { return "adminity:install" }
func (install) Description() string {
	return "Create the data directory, databases and CRM demo datasets"
}

func (install) Run(ctx context.Context, c *console.Console) error {
	rt, err := OpenStores(ctx)
	if err != nil {
		return err
	}
	defer rt.Close()
	if err := SeedDemo(ctx, rt.Svc); err != nil {
		return err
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
	b, err := rt.Panel.CreateBackup(ctx, "scheduled")
	if err != nil {
		return err
	}
	c.Successf("Wrote %s (%d bytes).", b.Name, b.Size)
	return nil
}
