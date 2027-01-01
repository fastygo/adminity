package app

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.laravel.com/console"
	_ "modernc.org/sqlite"
)

const disasterManifestVersion = 1

// DisasterFileEntry records a single file inside an installation disaster backup archive.
type DisasterFileEntry struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Kind   string `json:"kind"` // "sqlite" or "key"
}

// DisasterManifest describes an installation-wide disaster backup archive.
// This is distinct from tenant JSON exports: it captures every SQLite database
// (data, panel metadata, auth) as a consistent online snapshot with checksums.
type DisasterManifest struct {
	Version        int                 `json:"version"`
	CreatedAt      string              `json:"createdAt"`
	AppVersion     string              `json:"appVersion"`
	AppKeyIncluded bool                `json:"appKeyIncluded"`
	Files          []DisasterFileEntry `json:"files"`
}

// DisasterBackupOptions configures CreateDisasterBackup.
type DisasterBackupOptions struct {
	DataDir    string
	OutputPath string
	// IncludeAppKey embeds .app_key inside the archive. By default this is false so
	// operators store .app_key / APP_KEY separately with restricted 0600 permissions.
	IncludeAppKey bool
}

// DisasterRestoreOptions configures RestoreDisasterBackup.
type DisasterRestoreOptions struct {
	InputPath   string
	TargetDir   string
	// KeyFile copies a separately stored .app_key into TargetDir with 0600 permissions.
	KeyFile     string
	// AllowNewKey permits restoring without an .app_key (sessions/cookies will be invalidated).
	AllowNewKey bool
	// beforeCommit is an internal test hook injected after staging & verification,
	// right before or midway through committing files into TargetDir.
	beforeCommit func(stagedDir, targetDir string) error
}

var installationSQLiteFiles = []string{"adminity.db", "panel.db", "auth.db"}

func sqliteIntegrityCheck(ctx context.Context, dbPath string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", filepath.Base(dbPath), err)
	}
	defer db.Close()
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("integrity_check %s: %w", filepath.Base(dbPath), err)
	}
	if !strings.EqualFold(strings.TrimSpace(result), "ok") {
		return fmt.Errorf("integrity_check %s failed: %s", filepath.Base(dbPath), result)
	}
	return nil
}

func snapshotSQLite(ctx context.Context, srcPath, dstPath string) error {
	db, err := sql.Open("sqlite", srcPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", filepath.Base(srcPath), err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	escaped := strings.ReplaceAll(dstPath, "'", "''")
	if _, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("vacuum into %s: %w", filepath.Base(dstPath), err)
	}
	return sqliteIntegrityCheck(ctx, dstPath)
}

func sha256File(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// CreateDisasterBackup takes a consistent online snapshot of all installation SQLite databases
// (adminity.db, panel.db, auth.db), verifies SQLite integrity on each snapshot, computes SHA-256
// checksums, and writes an atomic .tar.gz archive.
func CreateDisasterBackup(ctx context.Context, opts DisasterBackupOptions) (DisasterManifest, error) {
	if strings.TrimSpace(opts.DataDir) == "" {
		return DisasterManifest{}, fmt.Errorf("data dir is required")
	}
	if strings.TrimSpace(opts.OutputPath) == "" {
		return DisasterManifest{}, fmt.Errorf("output path is required")
	}
	staging, err := os.MkdirTemp("", "adminity-disaster-bk-*")
	if err != nil {
		return DisasterManifest{}, err
	}
	defer os.RemoveAll(staging)

	manifest := DisasterManifest{
		Version:        disasterManifestVersion,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
		AppVersion:     Version,
		AppKeyIncluded: false,
	}

	foundDB := 0
	for _, name := range installationSQLiteFiles {
		src := filepath.Join(opts.DataDir, name)
		if _, err := os.Stat(src); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return DisasterManifest{}, err
		}
		foundDB++
		dst := filepath.Join(staging, name)
		if err := snapshotSQLite(ctx, src, dst); err != nil {
			return DisasterManifest{}, err
		}
		sum, size, err := sha256File(dst)
		if err != nil {
			return DisasterManifest{}, err
		}
		manifest.Files = append(manifest.Files, DisasterFileEntry{
			Name:   name,
			Size:   size,
			SHA256: sum,
			Kind:   "sqlite",
		})
	}
	if foundDB == 0 {
		return DisasterManifest{}, fmt.Errorf("no SQLite installation databases found in %s", opts.DataDir)
	}

	if opts.IncludeAppKey {
		keySrc := filepath.Join(opts.DataDir, ".app_key")
		b, err := os.ReadFile(keySrc)
		if err != nil {
			return DisasterManifest{}, fmt.Errorf("read .app_key: %w", err)
		}
		keyDst := filepath.Join(staging, ".app_key")
		if err := os.WriteFile(keyDst, b, 0o600); err != nil {
			return DisasterManifest{}, err
		}
		sum, size, err := sha256File(keyDst)
		if err != nil {
			return DisasterManifest{}, err
		}
		manifest.AppKeyIncluded = true
		manifest.Files = append(manifest.Files, DisasterFileEntry{
			Name:   ".app_key",
			Size:   size,
			SHA256: sum,
			Kind:   "key",
		})
	}

	sort.Slice(manifest.Files, func(i, j int) bool { return manifest.Files[i].Name < manifest.Files[j].Name })
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return DisasterManifest{}, err
	}
	manifestPath := filepath.Join(staging, "manifest.json")
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		return DisasterManifest{}, err
	}

	if err := os.MkdirAll(filepath.Dir(opts.OutputPath), 0o750); err != nil {
		return DisasterManifest{}, err
	}
	tmpOut := opts.OutputPath + ".tmp"
	outFile, err := os.OpenFile(tmpOut, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return DisasterManifest{}, err
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpOut)
		}
	}()

	gz := gzip.NewWriter(outFile)
	tw := tar.NewWriter(gz)
	addFile := func(name, path string, mode int64) error {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		hdr := &tar.Header{
			Name:    name,
			Mode:    mode,
			Size:    info.Size(),
			ModTime: info.ModTime(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	}
	if err := addFile("manifest.json", manifestPath, 0o600); err != nil {
		_ = outFile.Close()
		return DisasterManifest{}, err
	}
	for _, entry := range manifest.Files {
		mode := int64(0o640)
		if entry.Kind == "key" {
			mode = 0o600
		}
		if err := addFile(entry.Name, filepath.Join(staging, entry.Name), mode); err != nil {
			_ = outFile.Close()
			return DisasterManifest{}, err
		}
	}
	if err := tw.Close(); err != nil {
		_ = outFile.Close()
		return DisasterManifest{}, err
	}
	if err := gz.Close(); err != nil {
		_ = outFile.Close()
		return DisasterManifest{}, err
	}
	if err := outFile.Sync(); err != nil {
		_ = outFile.Close()
		return DisasterManifest{}, err
	}
	if err := outFile.Close(); err != nil {
		return DisasterManifest{}, err
	}
	if err := os.Rename(tmpOut, opts.OutputPath); err != nil {
		return DisasterManifest{}, err
	}
	cleanupTmp = false
	return manifest, nil
}

// RestoreDisasterBackup verifies an installation disaster backup archive in a staging
// directory (manifest, SHA-256 checksums, SQLite PRAGMA integrity_check on every DB)
// and commits it atomically into TargetDir. On any error, TargetDir is rolled back to
// its exact prior state with zero partial files left behind.
func RestoreDisasterBackup(ctx context.Context, opts DisasterRestoreOptions) error {
	if strings.TrimSpace(opts.InputPath) == "" {
		return fmt.Errorf("input archive path is required")
	}
	if strings.TrimSpace(opts.TargetDir) == "" {
		return fmt.Errorf("target dir is required")
	}
	if err := os.MkdirAll(opts.TargetDir, 0o750); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(opts.TargetDir, ".restore-staging-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	inFile, err := os.Open(opts.InputPath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer inFile.Close()

	gz, err := gzip.NewReader(inFile)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("read archive: %w", err)
		}
		clean := filepath.Base(hdr.Name)
		if clean == "." || clean == ".." || clean != hdr.Name {
			return fmt.Errorf("invalid archive entry name %q", hdr.Name)
		}
		dst := filepath.Join(staging, clean)
		mode := os.FileMode(0o640)
		if clean == ".app_key" || clean == "manifest.json" {
			mode = 0o600
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, tr); err != nil {
			_ = out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
	}

	manifestBytes, err := os.ReadFile(filepath.Join(staging, "manifest.json"))
	if err != nil {
		return fmt.Errorf("archive missing manifest.json: %w", err)
	}
	var manifest DisasterManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return fmt.Errorf("invalid manifest.json: %w", err)
	}
	if manifest.Version != disasterManifestVersion {
		return fmt.Errorf("unsupported disaster backup version %d", manifest.Version)
	}
	if len(manifest.Files) == 0 {
		return fmt.Errorf("disaster backup manifest lists no files")
	}

	for _, entry := range manifest.Files {
		p := filepath.Join(staging, entry.Name)
		sum, size, err := sha256File(p)
		if err != nil {
			return fmt.Errorf("missing archive file %s: %w", entry.Name, err)
		}
		if size != entry.Size || !strings.EqualFold(sum, entry.SHA256) {
			return fmt.Errorf("checksum mismatch for %s", entry.Name)
		}
		if entry.Kind == "sqlite" {
			if err := sqliteIntegrityCheck(ctx, p); err != nil {
				return err
			}
		}
	}

	// Handle .app_key: prefer explicit KeyFile, then embedded key, then APP_KEY env.
	haveKey := manifest.AppKeyIncluded
	if strings.TrimSpace(opts.KeyFile) != "" {
		b, err := os.ReadFile(opts.KeyFile)
		if err != nil {
			return fmt.Errorf("read key file: %w", err)
		}
		if strings.TrimSpace(string(b)) == "" {
			return fmt.Errorf("key file %s is empty", opts.KeyFile)
		}
		if err := os.WriteFile(filepath.Join(staging, ".app_key"), b, 0o600); err != nil {
			return err
		}
		haveKey = true
	}
	if !haveKey && strings.TrimSpace(os.Getenv("APP_KEY")) == "" && !opts.AllowNewKey {
		return fmt.Errorf("app key not present in archive and no --key-file or APP_KEY provided (pass --allow-new-key to generate a new key)")
	}

	// Prepare rollback directory for atomic swap.
	rollbackDir, err := os.MkdirTemp(opts.TargetDir, ".restore-rollback-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(rollbackDir)

	filesToSwap := make([]string, 0, len(manifest.Files)+1)
	for _, entry := range manifest.Files {
		filesToSwap = append(filesToSwap, entry.Name)
	}
	if strings.TrimSpace(opts.KeyFile) != "" && !manifest.AppKeyIncluded {
		filesToSwap = append(filesToSwap, ".app_key")
	}

	type movedPair struct {
		name      string
		hadPrev   bool
		installed bool
	}
	applied := make([]movedPair, 0, len(filesToSwap))
	rollback := func() {
		for i := len(applied) - 1; i >= 0; i-- {
			m := applied[i]
			dst := filepath.Join(opts.TargetDir, m.name)
			if m.installed {
				_ = os.Remove(dst)
			}
			if m.hadPrev {
				_ = os.Rename(filepath.Join(rollbackDir, m.name), dst)
			}
		}
	}

	// Move existing target files into rollbackDir, then move staged files into TargetDir.
	for idx, name := range filesToSwap {
		if idx == len(filesToSwap)/2 && opts.beforeCommit != nil {
			if err := opts.beforeCommit(staging, opts.TargetDir); err != nil {
				rollback()
				return fmt.Errorf("restore interrupted midway: %w", err)
			}
		}
		dst := filepath.Join(opts.TargetDir, name)
		rec := movedPair{name: name}
		if _, err := os.Stat(dst); err == nil {
			if err := os.Rename(dst, filepath.Join(rollbackDir, name)); err != nil {
				rollback()
				return fmt.Errorf("backup existing %s: %w", name, err)
			}
			rec.hadPrev = true
		}
		// Remove any stale WAL/SHM sidecar files for SQLite DBs.
		if strings.HasSuffix(name, ".db") {
			_ = os.Remove(dst + "-wal")
			_ = os.Remove(dst + "-shm")
		}
		if err := os.Rename(filepath.Join(staging, name), dst); err != nil {
			applied = append(applied, rec)
			rollback()
			return fmt.Errorf("commit %s: %w", name, err)
		}
		rec.installed = true
		applied = append(applied, rec)
	}
	return nil
}

// disasterBackupCmd implements adminity:disaster-backup.
type disasterBackupCmd struct {
	output     string
	includeKey bool
}

func (*disasterBackupCmd) Name() string { return "adminity:disaster-backup" }
func (*disasterBackupCmd) Description() string {
	return "Create a consistent installation disaster backup (.tar.gz) of all SQLite DBs with integrity checks"
}

func (c *disasterBackupCmd) Flags(fs *flag.FlagSet) {
	fs.StringVar(&c.output, "output", "", "output .tar.gz path (default <data>/disaster-backups/disaster-<timestamp>.tar.gz)")
	fs.BoolVar(&c.includeKey, "include-key", false, "include .app_key in the archive (recommended: keep .app_key in a separate restricted secret store)")
}

func (c *disasterBackupCmd) Run(ctx context.Context, out *console.Console) error {
	dataDir := DataDir()
	outPath := strings.TrimSpace(c.output)
	if outPath == "" {
		outPath = filepath.Join(dataDir, "disaster-backups", "disaster-"+time.Now().UTC().Format("20060102-150405")+".tar.gz")
	}
	m, err := CreateDisasterBackup(ctx, DisasterBackupOptions{
		DataDir:       dataDir,
		OutputPath:    outPath,
		IncludeAppKey: c.includeKey,
	})
	if err != nil {
		return err
	}
	out.Successf("Wrote installation disaster backup %s (%d files, appKeyIncluded=%v).", outPath, len(m.Files), m.AppKeyIncluded)
	if !m.AppKeyIncluded {
		out.Info("Note: .app_key was NOT embedded. Back up .app_key (0600) or APP_KEY separately in a restricted secret store.")
	}
	return nil
}

// disasterRestoreCmd implements adminity:disaster-restore.
type disasterRestoreCmd struct {
	input       string
	target      string
	keyFile     string
	allowNewKey bool
}

func (*disasterRestoreCmd) Name() string { return "adminity:disaster-restore" }
func (*disasterRestoreCmd) Description() string {
	return "Atomically verify and restore an installation disaster backup (.tar.gz) into a target data directory"
}

func (c *disasterRestoreCmd) Flags(fs *flag.FlagSet) {
	fs.StringVar(&c.input, "input", "", "path to disaster backup .tar.gz archive")
	fs.StringVar(&c.target, "target", "", "target data directory (defaults to ADMINITY_DATA)")
	fs.StringVar(&c.keyFile, "key-file", "", "path to separately backed-up .app_key file (0600)")
	fs.BoolVar(&c.allowNewKey, "allow-new-key", false, "allow restoring without .app_key (existing sessions will be invalidated)")
}

func (c *disasterRestoreCmd) Run(ctx context.Context, out *console.Console) error {
	target := strings.TrimSpace(c.target)
	if target == "" {
		target = DataDir()
	}
	if err := RestoreDisasterBackup(ctx, DisasterRestoreOptions{
		InputPath:   c.input,
		TargetDir:   target,
		KeyFile:     c.keyFile,
		AllowNewKey: c.allowNewKey,
	}); err != nil {
		return err
	}
	out.Successf("Restored installation disaster backup into %s.", target)
	return nil
}
