//go:build windows

package winwallpaper

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyFileRejectsMissingFile(t *testing.T) {
	if err := ApplyFile(filepath.Join(t.TempDir(), "missing.bmp")); err == nil {
		t.Error("expected error for a missing file")
	}
	if err := ApplyFile(t.TempDir()); err == nil {
		t.Error("expected error for a directory")
	}
}

func TestBackupCurrent(t *testing.T) {
	src, err := CurrentWallpaperPath()
	if err != nil {
		t.Skipf("no current Windows wallpaper available: %v", err)
	}
	info, err := os.Stat(src)
	if err != nil || !info.Mode().IsRegular() {
		t.Skipf("current wallpaper is not a regular file: %s", src)
	}
	dst := filepath.Join(t.TempDir(), "backup-image")
	if err := BackupCurrent(dst); err != nil {
		t.Fatalf("BackupCurrent() error: %v", err)
	}
	want, _ := os.ReadFile(src)
	got, _ := os.ReadFile(dst)
	if len(got) == 0 || len(got) != len(want) {
		t.Fatalf("backup size mismatch: got %d want %d", len(got), len(want))
	}
}
