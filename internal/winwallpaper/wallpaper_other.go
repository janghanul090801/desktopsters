//go:build !windows && !darwin

package winwallpaper

import "errors"

var errUnsupported = errors.New("배경화면 적용은 Windows와 macOS에서만 지원됩니다")

// ApplyFile is unavailable on this platform.
func ApplyFile(string) error { return errUnsupported }

// CurrentWallpaperPath is unavailable on this platform.
func CurrentWallpaperPath() (string, error) { return "", errUnsupported }
