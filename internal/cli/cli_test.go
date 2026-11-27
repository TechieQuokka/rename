package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestHelp(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"-h"}, "Usage: rename"},
		{[]string{"--help"}, "Usage: rename"},
		{[]string{"--help", "pattern"}, "Examples:"},
		{[]string{"--help", "type"}, "priority order"},
		{[]string{"--help", "./photos"}, "Usage: rename"},
		{[]string{"./photos", "-h", "type"}, "priority order"},
	}
	for _, tt := range tests {
		code, out, _ := runCLI(t, tt.args...)
		if code != ExitOK || !strings.Contains(out, tt.want) {
			t.Errorf("%v: code %d, out %q", tt.args, code, out)
		}
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"a", "b"},
		{"-p", "", "dir"},
		{"--bogus", "dir"},
	} {
		if code, _, _ := runCLI(t, args...); code != ExitUsage {
			t.Errorf("%v: code %d, want %d", args, code, ExitUsage)
		}
	}
}

func TestPreviewAndApply(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"s1_image0001.jpg", "s1_image0002.jpg", "s2_image0001.jpg", "README.md"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}

	code, out, errs := runCLI(t, dir, "-p", "season%1$02d_ep%2$03d")
	if code != ExitOK {
		t.Fatalf("preview: %d %s", code, errs)
	}
	if !strings.Contains(out, "Run with --apply") {
		t.Errorf("preview out: %s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "s1_image0001.jpg")); err != nil {
		t.Fatal("preview must not rename")
	}

	code, out, errs = runCLI(t, "--pattern=season%1$02d_ep%2$03d", dir, "--apply")
	if code != ExitOK {
		t.Fatalf("apply: %d %s", code, errs)
	}
	if !strings.Contains(out, "3 renamed, 1 skipped.") {
		t.Errorf("apply out: %s", out)
	}
	for _, n := range []string{"season01_ep001.jpg", "season01_ep002.jpg", "season02_ep001.jpg", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("missing %s", n)
		}
	}
}

func TestRuntimeErrors(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a1.jpg"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "b1.jpg"), nil, 0o644)

	for _, args := range [][]string{
		{dir, "-p", "x%1$d"},         // collision
		{dir, "-p", "%q"},            // bad pattern
		{dir, "-t", "photo"},         // bad type
		{filepath.Join(dir, "nope")}, // missing path
	} {
		if code, _, _ := runCLI(t, args...); code != ExitError {
			t.Errorf("%v: code %d, want %d", args, code, ExitError)
		}
	}
}
