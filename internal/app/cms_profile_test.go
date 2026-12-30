//go:build cms

package app

import (
	"context"
	"testing"
)

func TestCMSProfileInstallsSiteWithTaxonomy(t *testing.T) {
	if BuildProfile != "cms" {
		t.Fatalf("profile %s", BuildProfile)
	}
	t.Setenv("ADMINITY_DATA", t.TempDir())
	t.Setenv("ADMINITY_ENV", "dev")
	ctx := context.Background()
	rt, err := OpenStores(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := SeedDemo(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	if err := mountProfile(ctx, rt.Svc); err != nil {
		t.Fatal(err)
	}
	if !rt.Svc.IsMounted("site", "cms") {
		t.Fatal("cms is not mounted on site")
	}
}
