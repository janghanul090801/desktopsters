//go:build darwin

package winwallpaper

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const setWallpaperScript = `on run argv
	set imagePath to item 1 of argv
	tell application "System Events" to tell every desktop to set picture to imagePath
end run`

const currentWallpaperScript = `tell application "System Events" to set desktopPicture to picture of desktop 1
try
	return POSIX path of desktopPicture
on error
	return desktopPicture as text
end try`

// ApplyFile sets path as the desktop picture for every macOS desktop/space.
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

	cmd := exec.Command("osascript", "-e", setWallpaperScript, abs)
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message != "" {
			return fmt.Errorf("macOS 배경화면 적용에 실패했습니다: %w (%s)", err, message)
		}
		return fmt.Errorf("macOS 배경화면 적용에 실패했습니다: %w", err)
	}
	return nil
}

// CurrentWallpaperPath returns the image currently configured as the desktop
// picture for the first macOS desktop/space.
func CurrentWallpaperPath() (string, error) {
	cmd := exec.Command("osascript", "-e", currentWallpaperScript)
	output, err := cmd.Output()
	if err != nil {
		return "", errors.New("현재 macOS 배경화면 파일 경로를 찾지 못했습니다")
	}
	path := strings.TrimSpace(string(output))
	if path == "" {
		return "", errors.New("현재 macOS 배경화면 파일 경로를 찾지 못했습니다")
	}
	if !isRegularFile(path) {
		return "", errors.New("현재 macOS 배경화면 이미지 파일을 찾지 못했습니다")
	}
	return path, nil
}
