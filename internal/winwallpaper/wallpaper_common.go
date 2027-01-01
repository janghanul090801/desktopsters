package winwallpaper

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// BackupCurrent copies the active desktop wallpaper image to destination.
func BackupCurrent(destination string) error {
	src, err := CurrentWallpaperPath()
	if err != nil {
		return err
	}
	absSrc, _ := filepath.Abs(src)
	absDst, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	if absSrc == absDst {
		return errors.New("원본과 같은 경로에는 저장할 수 없습니다")
	}
	return copyFile(absSrc, absDst)
}

func isRegularFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".wallpaper-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
