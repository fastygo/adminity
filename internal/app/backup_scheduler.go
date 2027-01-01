package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
)

// BackupScheduleConfig controls automatic scheduled backups and retention pruning.
type BackupScheduleConfig struct {
	// Schedule is a daily UTC "HH:MM" time (e.g. "03:00"). Empty disables the in-process scheduler.
	Schedule string
	// RetentionDays deletes backups older than this many days when > 0.
	RetentionDays int
	// RetentionCount keeps at most this many newest backups per tenant when > 0.
	RetentionCount int
}

// LoadBackupScheduleConfig reads ADMINITY_BACKUP_SCHEDULE, ADMINITY_BACKUP_RETENTION_DAYS,
// and ADMINITY_BACKUP_RETENTION_COUNT from the environment.
func LoadBackupScheduleConfig(getenv func(string) string) BackupScheduleConfig {
	parseInt := func(k string) int {
		v := strings.TrimSpace(getenv(k))
		if v == "" {
			return 0
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return 0
		}
		return n
	}
	return BackupScheduleConfig{
		Schedule:       strings.TrimSpace(getenv("ADMINITY_BACKUP_SCHEDULE")),
		RetentionDays:  parseInt("ADMINITY_BACKUP_RETENTION_DAYS"),
		RetentionCount: parseInt("ADMINITY_BACKUP_RETENTION_COUNT"),
	}
}

// PruneBackups deletes backups for tenantID that exceed retentionDays or retentionCount,
// removing both the metadata record and the file in <dataDir>/backups/.
func PruneBackups(ctx context.Context, m *meta.Store, dataDir, tenantID string, now time.Time, retentionDays, retentionCount int) (int, error) {
	if m == nil || (retentionDays <= 0 && retentionCount <= 0) {
		return 0, nil
	}
	if tenantID == "" {
		tenantID = meta.DefaultTenant
	}
	items, err := m.Backups(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	// Sort newest first so retentionCount keeps the newest backups.
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	cutoff := now.AddDate(0, 0, -retentionDays)
	removed := 0
	for idx, b := range items {
		expired := retentionDays > 0 && b.CreatedAt.Before(cutoff)
		excess := retentionCount > 0 && idx >= retentionCount
		if !expired && !excess {
			continue
		}
		if err := m.DeleteBackup(ctx, tenantID, b.Name); err != nil {
			return removed, fmt.Errorf("delete backup meta %s: %w", b.Name, err)
		}
		if dataDir != "" {
			_ = os.Remove(filepath.Join(dataDir, "backups", filepath.Base(b.Name)))
		}
		removed++
	}
	return removed, nil
}

// PruneAllTenantBackups applies retention independently to every tenant in tenantIDs.
// When tenantIDs is empty, retention applies to meta.DefaultTenant.
func PruneAllTenantBackups(ctx context.Context, m *meta.Store, dataDir string, tenantIDs []string, now time.Time, retentionDays, retentionCount int) (int, error) {
	if len(tenantIDs) == 0 {
		tenantIDs = []string{meta.DefaultTenant}
	}
	total := 0
	var errs []error
	for _, tid := range tenantIDs {
		n, err := PruneBackups(ctx, m, dataDir, tid, now, retentionDays, retentionCount)
		total += n
		if err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: %w", tid, err))
		}
	}
	return total, errors.Join(errs...)
}

func backupSchedulerJob() appkit.Job {
	return appkit.Job{
		Name: "adminity.backup_scheduler",
		Start: func(_ context.Context, rt *appkit.Runtime) (func(), error) {
			cfg := LoadBackupScheduleConfig(os.Getenv)
			if cfg.Schedule == "" && cfg.RetentionDays <= 0 && cfg.RetentionCount <= 0 {
				return nil, nil
			}
			ctx, cancel := context.WithCancel(context.Background())
			if cfg.Schedule != "" {
				if err := rt.Panel.StartBackupScheduler(ctx, cfg.Schedule); err != nil {
					cancel()
					return nil, fmt.Errorf("backup scheduler: %w", err)
				}
				slog.Info("automatic backup scheduler enabled", "schedule_utc", cfg.Schedule, "retention_days", cfg.RetentionDays, "retention_count", cfg.RetentionCount)
			}
			if cfg.RetentionDays <= 0 && cfg.RetentionCount <= 0 {
				return cancel, nil
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				t := time.NewTicker(time.Hour)
				defer t.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case now := <-t.C:
						tenants := rt.Panel.AllTenants(ctx)
						ids := make([]string, 0, len(tenants))
						for _, tn := range tenants {
							ids = append(ids, tn.ID)
						}
						if n, err := PruneAllTenantBackups(ctx, rt.Meta, rt.DataDir, ids, now.UTC(), cfg.RetentionDays, cfg.RetentionCount); err != nil && ctx.Err() == nil {
							slog.Error("backup retention prune failed", "error", err)
						} else if n > 0 {
							slog.Info("pruned expired backups", "count", n)
						}
					}
				}
			}()
			return func() {
				cancel()
				<-done
			}, nil
		},
	}
}
