package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/fastygo/core/panel"
)

// loadSocialAuth reads auth.config.json. ADMINITY_AUTH_CONFIG names an explicit
// file and must exist when set. Otherwise ./auth.config.json is used, followed
// by <data>/auth.config.json. With no file, social sign-in is disabled.
func loadSocialAuth(dataDir string) (*panel.SocialAuth, error) {
	if path := env("ADMINITY_AUTH_CONFIG", ""); path != "" {
		return panel.LoadSocialAuth(path, os.Getenv, DevMode())
	}
	for _, path := range []string{"auth.config.json", filepath.Join(dataDir, "auth.config.json")} {
		if _, err := os.Stat(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("read auth config: %w", err)
		}
		return panel.LoadSocialAuth(path, os.Getenv, DevMode())
	}
	return nil, nil
}

func registerSocial(opts *laravel.Options, s *panel.SocialAuth) {
	if !s.Enabled() {
		return
	}
	previousRegister := opts.Register
	opts.Register = func(r *laravel.Registrar) error {
		if previousRegister != nil {
			if err := previousRegister(r); err != nil {
				return err
			}
		}
		return s.Register(r)
	}
	previousConfigure := opts.Configure
	opts.Configure = func(cfg *config.Config, e *config.Env) {
		if previousConfigure != nil {
			previousConfigure(cfg, e)
		}
		if err := s.ApplyBuiltin(&cfg.Social); err != nil {
			panic(err)
		}
	}
}

// loadStartupSocialAuth combines the static providers with the providers saved
// by every tenant. Laravel Go registers custom providers before the runtime
// opens, so a fresh installation without metadata uses only static providers.
func loadStartupSocialAuth(ctx context.Context, dataDir string) (*panel.SocialAuth, error) {
	static, err := loadSocialAuth(dataDir)
	if err != nil {
		return nil, err
	}
	dsn := MetaDSN(dataDir)
	if !strings.HasPrefix(dsn, "postgres://") && !strings.HasPrefix(dsn, "postgresql://") {
		path := strings.TrimPrefix(dsn, "sqlite://")
		if _, err := os.Stat(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				// Apply development-only loopback rules before registering providers.
				return panel.TenantSocialAuth(ctx, static, nil, DevMode())
			}
			return nil, err
		}
	}
	m, err := openMeta(ctx, dataDir)
	if err != nil {
		return nil, err
	}
	defer m.Close()
	return panel.TenantSocialAuth(ctx, static, m, DevMode())
}
