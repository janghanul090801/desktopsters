//go:build windows

// Package winwallpaper applies images as the Windows desktop wallpaper and
// locates/backs up the currently configured wallpaper.
package winwallpaper

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const (
	spiSetDeskWallpaper = 0x0014
	spifUpdateIniFile   = 0x01
	spifSendChange      = 0x02
)

var procSystemParametersInfoW = syscall.NewLazyDLL("user32.dll").NewProc("SystemParametersInfoW")

// ApplyFile sets path as the Windows desktop wallpaper using the "fill"
// position (WallpaperStyle=10, TileWallpaper=0).
func ApplyFile(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("배경화면 경로를 확인하지 못했습니다: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("배경화면 파일을 찾을 수 없습니다: %w", err)
	}
	if info.IsDir() {
		return errors.New("배경화면 경로가 파일이 아닙니다")
	}

	if err := setFillStyle(); err != nil {
		return fmt.Errorf("Windows 배경화면 표시 방식을 설정하지 못했습니다: %w", err)
	}

	pathPtr, err := syscall.UTF16PtrFromString(abs)
	if err != nil {
		return fmt.Errorf("배경화면 경로가 올바르지 않습니다: %w", err)
	}

	r1, _, callErr := procSystemParametersInfoW.Call(
		uintptr(spiSetDeskWallpaper),
		0,
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(spifUpdateIniFile|spifSendChange),
	)
	if r1 == 0 {
		if callErr != nil {
			return fmt.Errorf("Windows 배경화면 API 호출에 실패했습니다: %w", callErr)
		}
		return errors.New("Windows 배경화면 API 호출에 실패했습니다")
	}
	return nil
}

func setFillStyle() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.SetStringValue("WallpaperStyle", "10"); err != nil {
		return err
	}
	return key.SetStringValue("TileWallpaper", "0")
}

// CurrentWallpaperPath returns the path of the image currently configured as
// the Windows desktop wallpaper. It falls back to the theme's transcoded or
// cached image when the registry points to a missing file.
func CurrentWallpaperPath() (string, error) {
	if key, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE); err == nil {
		value, _, _ := key.GetStringValue("Wallpaper")
		_ = key.Close()
		if value != "" {
			expanded := os.ExpandEnv(value)
			if isRegularFile(expanded) {
				return expanded, nil
			}
			if isRegularFile(value) {
				return value, nil
			}
		}
	}

	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", errors.New("현재 배경화면 파일 경로를 찾지 못했습니다")
	}
	themesDir := filepath.Join(appData, "Microsoft", "Windows", "Themes")

	transcoded := filepath.Join(themesDir, "TranscodedWallpaper")
	if isRegularFile(transcoded) {
		return transcoded, nil
	}

	// Windows 10/11 often keeps the actual bitmap in CachedFiles.
	cachedDir := filepath.Join(themesDir, "CachedFiles")
	entries, err := os.ReadDir(cachedDir)
	if err == nil {
		type candidate struct {
			path    string
			modTime int64
		}
		var candidates []candidate
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			full := filepath.Join(cachedDir, entry.Name())
			info, statErr := entry.Info()
			if statErr != nil {
				continue
			}
			candidates = append(candidates, candidate{path: full, modTime: info.ModTime().UnixNano()})
		}
		if len(candidates) > 0 {
			sort.Slice(candidates, func(i, j int) bool { return candidates[i].modTime > candidates[j].modTime })
			return candidates[0].path, nil
		}
	}

	return "", errors.New("현재 배경화면 이미지 파일을 찾지 못했습니다")
}

// BackupCurrent copies the active Windows wallpaper image to destination.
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
