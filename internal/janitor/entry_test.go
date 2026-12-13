package janitor

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFilesAreKept(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "keep.txt")
	if err := os.WriteFile(path, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	result, err := Run(Options{Root: root, TTL: time.Nanosecond})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(result.Matched) != 0 {
		t.Fatalf("matched = %v", result.Matched)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file missing: %v", err)
	}
}
