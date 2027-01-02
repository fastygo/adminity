package app

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRestoreAndMigrateRefuseWhileServeHoldsLock(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "adminity")
	build := exec.Command("go", "build", "-o", bin, "./cmd/adminity")
	build.Dir = filepath.Join("..", "..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	data := filepath.Join(dir, "data")
	if err := os.Mkdir(data, 0o755); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	env := append(os.Environ(),
		"ADMINITY_DATA="+data,
		"ADMINITY_ENV=dev",
		"ADMINITY_DEMO=1",
		"SERVER_HOST=127.0.0.1",
		fmt.Sprintf("SERVER_PORT=%d", port),
		fmt.Sprintf("APP_URL=http://127.0.0.1:%d", port),
	)
	run := func(args ...string) (string, int) {
		cmd := exec.Command(bin, args...)
		cmd.Dir = data
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		return string(out), code
	}
	if out, code := run("adminity:install"); code != 0 {
		t.Fatalf("install: %d %s", code, out)
	}
	backup := filepath.Join(dir, "backup.tar.gz")
	if out, code := run("adminity:disaster-backup", "--output", backup); code != 0 {
		t.Fatalf("backup: %d %s", code, out)
	}
	serve := exec.Command(bin, "serve")
	serve.Dir = data
	serve.Env = env
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = serve.Process.Kill()
		_ = serve.Wait()
	})
	deadline := time.Now().Add(20 * time.Second)
	for {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/admin/", port))
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("serve did not start")
		}
		time.Sleep(100 * time.Millisecond)
	}
	before := checksumDBs(t, data)
	for _, args := range [][]string{
		{"migrate", "--force"},
		{"adminity:disaster-restore", "--input", backup, "--allow-new-key"},
	} {
		out, code := run(args...)
		if code == 0 {
			t.Fatalf("%v succeeded while serve held the lock: %s", args, out)
		}
		if !strings.Contains(out, "stop serve first") {
			t.Fatalf("%v did not say to stop serve first: %s", args, out)
		}
	}
	after := checksumDBs(t, data)
	if before != after {
		t.Fatalf("database files changed while restore or migrate was refused\nbefore %s\nafter %s", before, after)
	}
}

func checksumDBs(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	for _, name := range []string{"adminity.db", "panel.db", "auth.db"} {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		fmt.Fprintf(&b, "%s:%x\n", name, h.Sum(nil))
	}
	return b.String()
}
