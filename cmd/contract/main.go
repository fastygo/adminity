// Command contract exports the core panel contract and module manifest list for build-time screen validation.
// It uses a temporary development database and does not touch application data.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/fastygo/core/appkit"

	"github.com/fastygo/adminity/internal/app"
	"github.com/fastygo/adminity/internal/modules/cabinet"
	"github.com/fastygo/adminity/internal/modules/tasks"
)

func export(appName, out, manifestsOut string) error {
	dir, err := os.MkdirTemp("", "adminity-contract-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "ADMINITY_") || strings.HasPrefix(k, "CRM_") {
			os.Unsetenv(k)
		}
	}
	for k, v := range map[string]string{
		"ADMINITY_DATA": dir,
		"ADMINITY_ENV":  "dev",
		"ADMINITY_DEMO": "1",
	} {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}
	ctx := context.Background()
	var (
		data      []byte
		manifests []string
	)
	switch appName {
	case "adminity", "crm":
		rt, err := app.Open(ctx, nil)
		if err != nil {
			return err
		}
		defer rt.Close()
		data, err = rt.Panel.ContractJSON(ctx)
		if err != nil {
			return err
		}
		manifests = appkit.ManifestPaths(app.Modules())
	case "cabinet":
		cfg := cabinet.Config(nil)
		cfg.DataDir = dir
		rt, err := appkit.Open(ctx, cfg)
		if err != nil {
			return err
		}
		defer rt.Close()
		data, err = rt.Panel.ContractJSON(ctx)
		if err != nil {
			return err
		}
		manifests = appkit.ManifestPaths(cfg.Modules)
	case "tasks":
		cfg := tasks.Config(nil)
		cfg.DataDir = dir
		rt, err := appkit.Open(ctx, cfg)
		if err != nil {
			return err
		}
		defer rt.Close()
		data, err = rt.Panel.ContractJSON(ctx)
		if err != nil {
			return err
		}
		manifests = appkit.ManifestPaths(cfg.Modules)
	default:
		return fmt.Errorf("unknown --app %q (expected adminity, cabinet, or tasks)", appName)
	}
	if err := os.WriteFile(out, data, 0o600); err != nil {
		return err
	}
	if manifestsOut != "" {
		raw, err := json.MarshalIndent(manifests, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(manifestsOut, append(raw, '\n'), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	var (
		appName      string
		manifestsOut string
	)
	flag.StringVar(&appName, "app", "adminity", "application to export contract for (adminity, cabinet, tasks)")
	flag.StringVar(&manifestsOut, "manifests", "", "optional path to write the ordered module manifest JSON array")
	flag.Parse()
	var err error
	if flag.NArg() != 1 {
		err = fmt.Errorf("usage: contract [--app <adminity|cabinet|tasks>] [--manifests <manifests.json>] <output.json>")
	} else {
		err = export(appName, flag.Arg(0), manifestsOut)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "export contract:", err)
		os.Exit(1)
	}
}
