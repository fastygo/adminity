// Command contract exports the core panel contract for build-time screen validation.
// It uses a temporary development database and does not touch application data.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/fastygo/adminity/internal/app"
)

func export(out string) error {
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
	rt, err := app.Open(ctx, nil)
	if err != nil {
		return err
	}
	defer rt.Close()
	data, err := rt.Panel.ContractJSON(ctx)
	if err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o600)
}

func main() {
	var err error
	if len(os.Args) != 2 {
		err = fmt.Errorf("usage: contract <output.json>")
	} else {
		err = export(os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "export contract:", err)
		os.Exit(1)
	}
}
