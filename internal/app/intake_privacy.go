package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/fastygo/server/pkg/domain"
)

func (rt *Runtime) scrubIntake(ctx context.Context, now time.Time) error {
	if rt.crm == nil {
		return nil
	}
	all, err := rt.Svc.ListDatasets(ctx, domain.OfflinePrincipal{})
	if err != nil {
		return err
	}
	for _, d := range all {
		if len(d.EntityModel) == 0 || !rt.Svc.IsMounted(d.ID, "crm") {
			continue
		}
		if _, err := rt.crm.ScrubExpiredIntake(ctx, d.ID, now); err != nil {
			return fmt.Errorf("scrub intake in dataset %q: %w", d.ID, err)
		}
	}
	return nil
}

// startIntakeRetention runs the retention sweep while the web server is running.
func (rt *Runtime) startIntakeRetention() {
	interval := time.Hour
	if v := env("ADMINITY_INTAKE_RETENTION_INTERVAL", ""); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			interval = d
		} else {
			slog.Warn("Ignoring invalid ADMINITY_INTAKE_RETENTION_INTERVAL", "value", v)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-t.C:
				if err := rt.scrubIntake(ctx, now.UTC()); err != nil && ctx.Err() == nil {
					slog.Error("Intake retention failed", "error", err)
				}
			}
		}
	}()
	rt.privacyMu.Lock()
	rt.stopRetention = func() {
		cancel()
		<-done
	}
	rt.privacyMu.Unlock()
}
