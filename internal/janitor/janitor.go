package janitor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Options controls a cleanup pass.
type Options struct {
	Root   string
	TTL    time.Duration
	DryRun bool
}

// Result records the outcome of a cleanup pass.
type Result struct {
	Root     string
	TTL      time.Duration
	DryRun   bool
	Matched  []string
	Removed  []string
	Kept     int
	Failures []string
}

// Run scans direct child directories and removes those older than TTL.
func Run(opts Options) (Result, error) {
	result := Result{TTL: opts.TTL, DryRun: opts.DryRun}
	if opts.TTL <= 0 {
		return result, errors.New("ttl must be positive")
	}
	if opts.Root == "" {
		return result, errors.New("root is required")
	}
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return result, fmt.Errorf("resolve root: %w", err)
	}
	root = filepath.Clean(root)
	if root == string(filepath.Separator) {
		return result, errors.New("refusing filesystem root")
	}
	info, err := os.Lstat(root)
	if err != nil {
		return result, fmt.Errorf("stat root: %w", err)
	}
	if !info.IsDir() {
		return result, errors.New("root is not a directory")
	}
	result.Root = root

	entries, err := os.ReadDir(root)
	if err != nil {
		return result, fmt.Errorf("read root: %w", err)
	}
	now := time.Now()
	for _, entry := range entries {
		child := filepath.Join(root, entry.Name())
		childInfo, err := os.Lstat(child)
		if err != nil {
			result.Failures = append(result.Failures, fmt.Sprintf("%s: %v", entry.Name(), err))
			continue
		}
		if !childInfo.IsDir() {
			result.Kept++
			continue
		}
		if now.Sub(childInfo.ModTime()) <= opts.TTL {
			result.Kept++
			continue
		}
		result.Matched = append(result.Matched, entry.Name())
	}
	sort.Strings(result.Matched)
	if opts.DryRun {
		return result, nil
	}
	for _, name := range result.Matched {
		target := filepath.Join(root, name)
		info, err := os.Lstat(target)
		if err != nil {
			result.Failures = append(result.Failures, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		if !info.IsDir() || time.Since(info.ModTime()) <= opts.TTL {
			result.Kept++
			continue
		}
		if err := os.RemoveAll(target); err != nil {
			result.Failures = append(result.Failures, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		result.Removed = append(result.Removed, name)
	}
	return result, nil
}
