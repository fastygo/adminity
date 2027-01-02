package app

import (
	"context"

	"github.com/fastygo/core/appkit"
)

// DisasterBackupOptions configures CreateDisasterBackup.
type DisasterBackupOptions = appkit.DisasterBackupOptions

// DisasterRestoreOptions configures RestoreDisasterBackup.
type DisasterRestoreOptions = appkit.DisasterRestoreOptions

// DisasterManifest describes a disaster backup archive.
type DisasterManifest = appkit.DisasterManifest

// CreateDisasterBackup writes a disaster archive through the shared appkit implementation.
func CreateDisasterBackup(ctx context.Context, opts DisasterBackupOptions) (DisasterManifest, error) {
	return appkit.CreateDisasterBackup(ctx, AppConfig(nil), opts)
}

// RestoreDisasterBackup restores a disaster archive through the shared appkit implementation.
func RestoreDisasterBackup(ctx context.Context, opts DisasterRestoreOptions) error {
	return appkit.RestoreDisasterBackup(ctx, opts)
}
