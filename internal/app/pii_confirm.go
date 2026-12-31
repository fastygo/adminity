package app

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"github.com/fastygo/core/panel"
	"github.com/fastygo/crm/pkg/presets/sales"
)

// deferPIIUnflag keeps approved fields protected until an administrator confirms.
func deferPIIUnflag(ctx context.Context) context.Context {
	return context.WithValue(ctx, piiModeKey{}, &piiMode{})
}

func (rt *Runtime) pendingPIIUnflags(ctx context.Context) ([]string, error) {
	mode := &piiMode{readOnly: true}
	err := syncPIIModel(context.WithValue(ctx, piiModeKey{}, mode), rt.Svc, rt.sqlStore, sales.EntityModel())
	sort.Strings(mode.pending)
	return mode.pending, err
}

func (rt *Runtime) applyPIIUnflags(ctx context.Context, actor string) error {
	if actor == "" {
		return fmt.Errorf("PII removal requires an administrator")
	}
	return syncPIIModel(context.WithValue(ctx, piiModeKey{}, &piiMode{actor: actor}), rt.Svc, rt.sqlStore, sales.EntityModel())
}

func registerPIIUnflag(rt *Runtime) {
	rt.Panel.SetPIIUnflag(panel.PIIUnflag{
		Pending: rt.pendingPIIUnflags,
		Apply: func(ctx context.Context, s panel.Session) error {
			if s.Role != "admin" || s.Impersonator != "" || !rt.Panel.IsConfirmed(ctx, s) {
				return fmt.Errorf("PII removal requires a confirmed administrator")
			}
			return rt.applyPIIUnflags(context.WithoutCancel(ctx), s.Username)
		},
	})
	if pending, err := rt.pendingPIIUnflags(context.Background()); err == nil && len(pending) > 0 {
		slog.Warn("PII removals are waiting for an administrator to confirm in Settings", "fields", pending)
	}
}
