//go:build !windows

package winwallpaper

import "errors"

var errUnsupported = errors.New("Windows 배경화면 기능은 Windows에서만 지원됩니다")

// ApplyFile is unavailable outside Windows.
func ApplyFile(string) error { return errUnsupported }

// CurrentWallpaperPath is unavailable outside Windows.
func CurrentWallpaperPath() (string, error) { return "", errUnsupported }

// BackupCurrent is unavailable outside Windows.
func BackupCurrent(string) error { return errUnsupported }
