package janitor

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func makeDir(t *testing.T, root, name string, age time.Duration) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", name, err)
	}
	mod := time.Now().Add(-age)
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatalf("chtimes %s: %v", name, err)
	}
	return path
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestDryRunReportsOnly(t *testing.T) {
	root := t.TempDir()
	stale := makeDir(t, root, "eval-run-old", 48*time.Hour)
	fresh := makeDir(t, root, "eval-run-new", time.Hour)
	result, err := Run(Options{Root: root, TTL: 24 * time.Hour, DryRun: true})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(result.Matched) != 1 || result.Matched[0] != "eval-run-old" {
		t.Fatalf("matched = %v", result.Matched)
	}
	if len(result.Removed) != 0 {
		t.Fatalf("removed = %v", result.Removed)
	}
	if _, err := os.Stat(stale); err != nil {
		t.Fatalf("stale dir missing after dry run: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("fresh dir missing: %v", err)
	}
}

func TestRemoveStaleDirectories(t *testing.T) {
	root := t.TempDir()
	stale := makeDir(t, root, "build-cache", 72*time.Hour)
	fresh := makeDir(t, root, "active-run", 2*time.Hour)
	result, err := Run(Options{Root: root, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !contains(result.Removed, "build-cache") {
		t.Fatalf("removed = %v", result.Removed)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale dir still present: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("fresh dir missing: %v", err)
	}
}

func TestRejectsUnsafeOptions(t *testing.T) {
	root := t.TempDir()
	if _, err := Run(Options{Root: root, TTL: 0}); err == nil {
		t.Fatal("expected zero ttl error")
	}
	if _, err := Run(Options{Root: "/", TTL: time.Hour}); err == nil {
		t.Fatal("expected filesystem root error")
	}
}
