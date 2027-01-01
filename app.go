package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	_ "image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/image/bmp"

	"hanull09/desktopsters/internal/imagecache"
	"hanull09/desktopsters/internal/search"
	"hanull09/desktopsters/internal/topster"
	"hanull09/desktopsters/internal/wallpaper"
	"hanull09/desktopsters/internal/winwallpaper"
)

const (
	appName    = "Topster Wallpaper"
	appVersion = "1.0.0"
)

// AppInfo is shown in the Info tab and used for diagnostics.
type AppInfo struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Platform string `json:"platform"`
	DataDir  string `json:"dataDir"`
	License  string `json:"license"`
}

// RenderResult is returned after the chart has been composited onto a
// wallpaper template and written to the working cache.
type RenderResult struct {
	wallpaper.RenderInfo
	FilePath       string `json:"filePath"`
	PreviewDataURL string `json:"previewDataUrl"`
	RenderedAt     int64  `json:"renderedAt"`
}

// ActionResult is returned by dialog based file operations.
type ActionResult struct {
	Canceled bool   `json:"canceled"`
	FilePath string `json:"filePath,omitempty"`
	Message  string `json:"message,omitempty"`
}

// ImportResult is returned by ImportTopster.
type ImportResult struct {
	Canceled   bool   `json:"canceled"`
	FilePath   string `json:"filePath,omitempty"`
	FileName   string `json:"fileName,omitempty"`
	ChartsJSON string `json:"chartsJson,omitempty"`
	ChartCount int    `json:"chartCount"`
}

// App is the Wails bound application backend.
type App struct {
	ctx context.Context

	mu            sync.Mutex
	dataDir       string
	rendersDir    string
	templateStore *wallpaper.Manager
	images        *imagecache.Cache
	searcher      *search.Searcher
	lastRender    *RenderResult
}

// NewApp creates the application backend using the user's local app data.
func NewApp() *App {
	dataDir, err := os.UserCacheDir()
	if err != nil || dataDir == "" {
		dataDir = os.TempDir()
	}
	return newAppWithDataDir(filepath.Join(dataDir, "TopsterWallpaper"))
}

func newAppWithDataDir(dataDir string) *App {
	rendersDir := filepath.Join(dataDir, "renders")
	templatesDir := filepath.Join(dataDir, "templates")
	imagesDir := filepath.Join(dataDir, "images")
	_ = os.MkdirAll(rendersDir, 0o755)
	_ = os.MkdirAll(templatesDir, 0o755)
	_ = os.MkdirAll(imagesDir, 0o755)

	return &App{
		dataDir:       dataDir,
		rendersDir:    rendersDir,
		templateStore: wallpaper.NewTemplateManager(filepath.Join(templatesDir, "custom-templates.json")),
		images:        imagecache.New(imagesDir),
		searcher:      search.NewSearcher(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(_ context.Context) {}

// GetAppInfo returns basic application metadata.
func (a *App) GetAppInfo() AppInfo {
	return AppInfo{
		Name:     appName,
		Version:  appVersion,
		Platform: runtime.GOOS,
		DataDir:  a.dataDir,
		License:  "AGPL-3.0",
	}
}

// platformName returns the user-facing desktop platform name.
func platformName() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows"
	case "darwin":
		return "macOS"
	default:
		return runtime.GOOS
	}
}

// GetTemplates returns all built-in (and future custom) wallpaper templates.
func (a *App) GetTemplates() []wallpaper.Template {
	return a.templateStore.List()
}

// RenderWallpaper composites the chart image (PNG data URL or raw Base64)
// onto the selected template, saves the full-resolution PNG and returns a
// JPEG preview data URL for the UI.
func (a *App) RenderWallpaper(chartImage, templateID string) (RenderResult, error) {
	raw, err := decodeBase64Payload(chartImage)
	if err != nil {
		return RenderResult{}, fmt.Errorf("차트 이미지를 해석하지 못했습니다: %w", err)
	}
	chartImg, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return RenderResult{}, fmt.Errorf("차트 이미지를 읽지 못했습니다: %w", err)
	}

	if strings.TrimSpace(templateID) == "" {
		templateID = wallpaper.DefaultTemplateID
	}
	tpl, err := a.templateStore.Get(templateID)
	if err != nil {
		return RenderResult{}, err
	}

	canvas, info, err := wallpaper.Render(chartImg, tpl)
	if err != nil {
		return RenderResult{}, fmt.Errorf("배경화면을 합성하지 못했습니다: %w", err)
	}

	fullPath := filepath.Join(a.rendersDir, "wallpaper-latest.png")
	if err := writePNGAtomic(fullPath, canvas); err != nil {
		return RenderResult{}, fmt.Errorf("배경화면 파일을 저장하지 못했습니다: %w", err)
	}

	preview, err := wallpaper.PreviewJPEG(canvas, 1600, 86)
	if err != nil {
		return RenderResult{}, fmt.Errorf("미리보기를 생성하지 못했습니다: %w", err)
	}

	result := RenderResult{
		RenderInfo:     info,
		FilePath:       fullPath,
		PreviewDataURL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(preview),
		RenderedAt:     time.Now().UnixMilli(),
	}
	saved := result
	a.mu.Lock()
	a.lastRender = &saved
	a.mu.Unlock()
	return result, nil
}

// ApplyLatestWallpaper applies the most recently rendered wallpaper to the
// desktop. On Windows the PNG is converted to BMP first for maximum
// compatibility with SystemParametersInfoW; on macOS the PNG is applied
// directly via System Events.
func (a *App) ApplyLatestWallpaper() (ActionResult, error) {
	a.mu.Lock()
	last := a.lastRender
	a.mu.Unlock()
	if last == nil {
		return ActionResult{}, errors.New("먼저 배경화면을 생성해 주세요")
	}
	if _, err := os.Stat(last.FilePath); err != nil {
		return ActionResult{}, errors.New("생성된 배경화면 파일을 찾을 수 없습니다. 미리보기를 다시 생성해 주세요")
	}

	applyPath := last.FilePath
	if runtime.GOOS == "windows" {
		bmpPath := filepath.Join(a.rendersDir, "apply-current.bmp")
		if err := stageBMP(last.FilePath, bmpPath); err != nil {
			return ActionResult{}, fmt.Errorf("Windows용 배경화면 파일을 준비하지 못했습니다: %w", err)
		}
		applyPath = bmpPath
	}
	if err := winwallpaper.ApplyFile(applyPath); err != nil {
		return ActionResult{}, fmt.Errorf("%s 배경화면 적용에 실패했습니다: %w", platformName(), err)
	}
	return ActionResult{
		FilePath: last.FilePath,
		Message:  fmt.Sprintf("%s 배경화면으로 적용했습니다", platformName()),
	}, nil
}

// SaveWallpaperAs saves the latest rendered wallpaper to a user-chosen file.
func (a *App) SaveWallpaperAs(suggestedName string) (ActionResult, error) {
	a.mu.Lock()
	last := a.lastRender
	a.mu.Unlock()
	if last == nil {
		return ActionResult{}, errors.New("먼저 배경화면을 생성해 주세요")
	}
	if err := a.requireContext(); err != nil {
		return ActionResult{}, err
	}

	filename := ensureExtension(sanitizeFilename(suggestedName, "topster-wallpaper"), ".png")
	chosen, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "배경화면 이미지 저장",
		DefaultFilename: filename,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "PNG 이미지 (*.png)", Pattern: "*.png"},
		},
	})
	if err != nil {
		return ActionResult{}, fmt.Errorf("저장 대화상자를 열지 못했습니다: %w", err)
	}
	if chosen == "" {
		return ActionResult{Canceled: true}, nil
	}
	chosen = ensureExtension(chosen, ".png")

	data, err := os.ReadFile(last.FilePath)
	if err != nil {
		return ActionResult{}, fmt.Errorf("생성된 배경화면을 읽지 못했습니다: %w", err)
	}
	if err := writeFileAtomic(chosen, data); err != nil {
		return ActionResult{}, fmt.Errorf("배경화면 이미지를 저장하지 못했습니다: %w", err)
	}
	return ActionResult{FilePath: chosen, Message: "배경화면 이미지를 저장했습니다"}, nil
}

// SaveChartImageAs saves the plain chart image (without a wallpaper template)
// to a user-chosen PNG file.
func (a *App) SaveChartImageAs(chartImage, suggestedName string) (ActionResult, error) {
	raw, err := decodeBase64Payload(chartImage)
	if err != nil {
		return ActionResult{}, fmt.Errorf("차트 이미지를 해석하지 못했습니다: %w", err)
	}
	if _, _, err := image.Decode(bytes.NewReader(raw)); err != nil {
		return ActionResult{}, fmt.Errorf("차트 이미지를 읽지 못했습니다: %w", err)
	}
	if err := a.requireContext(); err != nil {
		return ActionResult{}, err
	}

	filename := ensureExtension(sanitizeFilename(suggestedName, "chart"), ".png")
	chosen, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "차트 이미지 저장",
		DefaultFilename: filename,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "PNG 이미지 (*.png)", Pattern: "*.png"},
		},
	})
	if err != nil {
		return ActionResult{}, fmt.Errorf("저장 대화상자를 열지 못했습니다: %w", err)
	}
	if chosen == "" {
		return ActionResult{Canceled: true}, nil
	}
	chosen = ensureExtension(chosen, ".png")
	if err := writeFileAtomic(chosen, raw); err != nil {
		return ActionResult{}, fmt.Errorf("차트 이미지를 저장하지 못했습니다: %w", err)
	}
	return ActionResult{FilePath: chosen, Message: "차트 이미지를 저장했습니다"}, nil
}

// SaveCurrentWindowsWallpaper backs up the image currently used as the
// desktop wallpaper to a user-chosen file. The method name is kept for
// backwards compatibility with existing frontend bindings.
func (a *App) SaveCurrentWindowsWallpaper(suggestedName string) (ActionResult, error) {
	if err := a.requireContext(); err != nil {
		return ActionResult{}, err
	}
	platform := platformName()
	currentPath, err := winwallpaper.CurrentWallpaperPath()
	if err != nil {
		return ActionResult{}, fmt.Errorf("현재 %s 배경화면을 찾지 못했습니다: %w", platform, err)
	}
	ext := strings.ToLower(filepath.Ext(currentPath))
	if ext == "" || len(ext) > 5 {
		ext = ".jpg"
	}
	filename := ensureExtension(sanitizeFilename(suggestedName, "current-wallpaper"), ext)

	chosen, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           fmt.Sprintf("현재 %s 배경화면 저장", platform),
		DefaultFilename: filename,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "이미지 파일 (*" + ext + ")", Pattern: "*" + ext},
			{DisplayName: "모든 파일 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return ActionResult{}, fmt.Errorf("저장 대화상자를 열지 못했습니다: %w", err)
	}
	if chosen == "" {
		return ActionResult{Canceled: true}, nil
	}
	if filepath.Ext(chosen) == "" {
		chosen += ext
	}
	if err := winwallpaper.BackupCurrent(chosen); err != nil {
		return ActionResult{}, fmt.Errorf("현재 배경화면을 저장하지 못했습니다: %w", err)
	}
	return ActionResult{
		FilePath: chosen,
		Message:  fmt.Sprintf("현재 %s 배경화면을 저장했습니다", platform),
	}, nil
}

// ImportTopster opens a .topster file and returns its normalized charts JSON,
// which the editor merges into its local chart list.
func (a *App) ImportTopster() (ImportResult, error) {
	if err := a.requireContext(); err != nil {
		return ImportResult{}, err
	}
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Topster 차트 불러오기",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Topster 차트 (*.topster)", Pattern: "*.topster"},
			{DisplayName: "모든 파일 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return ImportResult{}, fmt.Errorf("파일 대화상자를 열지 못했습니다: %w", err)
	}
	if path == "" {
		return ImportResult{Canceled: true}, nil
	}

	data, err := topster.DecodeFile(path)
	if err != nil {
		return ImportResult{}, fmt.Errorf(".topster 파일을 불러오지 못했습니다: %w", err)
	}
	var charts map[string]json.RawMessage
	if err := json.Unmarshal(data, &charts); err != nil {
		return ImportResult{}, fmt.Errorf("가져온 차트 데이터를 해석하지 못했습니다: %w", err)
	}
	return ImportResult{
		FilePath:   path,
		FileName:   filepath.Base(path),
		ChartsJSON: string(data),
		ChartCount: len(charts),
	}, nil
}

// DecodeTopster decodes .topster text. It is also used as a browser-friendly
// fallback and for diagnostics.
func (a *App) DecodeTopster(text string) (string, error) {
	data, err := topster.Decode(text)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// EncodeTopster encodes charts JSON into .topster text.
func (a *App) EncodeTopster(chartsJSON string) (string, error) {
	return topster.Encode([]byte(chartsJSON))
}

// ExportTopster encodes the current chart(s) and saves them as a .topster
// file that is compatible with Topsters.org.
func (a *App) ExportTopster(chartsJSON, suggestedName string) (ActionResult, error) {
	encoded, err := topster.Encode([]byte(chartsJSON))
	if err != nil {
		return ActionResult{}, fmt.Errorf(".topster 데이터를 생성하지 못했습니다: %w", err)
	}
	if err := a.requireContext(); err != nil {
		return ActionResult{}, err
	}

	if strings.TrimSpace(suggestedName) == "" {
		suggestedName = fmt.Sprintf("Untitled %d", time.Now().UnixMilli())
	}
	filename := ensureExtension(sanitizeFilename(suggestedName, "chart"), ".topster")
	chosen, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "Topster 차트 저장",
		DefaultFilename: filename,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Topster 차트 (*.topster)", Pattern: "*.topster"},
		},
	})
	if err != nil {
		return ActionResult{}, fmt.Errorf("저장 대화상자를 열지 못했습니다: %w", err)
	}
	if chosen == "" {
		return ActionResult{Canceled: true}, nil
	}
	chosen = ensureExtension(chosen, ".topster")
	if err := writeFileAtomic(chosen, []byte(encoded)); err != nil {
		return ActionResult{}, fmt.Errorf(".topster 파일을 저장하지 못했습니다: %w", err)
	}
	return ActionResult{FilePath: chosen, Message: ".topster 파일로 저장했습니다"}, nil
}

// Search queries public metadata services for the editor search box.
func (a *App) Search(query, kind string) ([]search.Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results, err := a.searcher.Search(ctx, kind, query)
	if err != nil {
		return nil, err
	}
	if results == nil {
		results = []search.Result{}
	}
	return results, nil
}

// FetchImageDataURL downloads a remote image through Go and returns it as a
// data URL so html2canvas can export the chart without CORS problems.
func (a *App) FetchImageDataURL(rawURL string) (string, error) {
	return a.images.FetchDataURL(rawURL)
}

func (a *App) requireContext() error {
	if a.ctx == nil {
		return errors.New("앱이 아직 초기화되지 않았습니다")
	}
	return nil
}

func decodeBase64Payload(input string) ([]byte, error) {
	data := strings.TrimSpace(input)
	if data == "" {
		return nil, errors.New("이미지 데이터가 비어 있습니다")
	}
	if strings.HasPrefix(strings.ToLower(data), "data:") {
		comma := strings.IndexByte(data, ',')
		if comma < 0 || !strings.Contains(strings.ToLower(data[:comma]), ";base64") {
			return nil, errors.New("지원하지 않는 data URL 형식입니다")
		}
		data = data[comma+1:]
	}
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, data)
	raw, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(cleaned)
		if err != nil {
			return nil, err
		}
	}
	if len(raw) == 0 {
		return nil, errors.New("이미지 데이터가 비어 있습니다")
	}
	return raw, nil
}

func writePNGAtomic(path string, img image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return writeFileAtomic(path, buf.Bytes())
}

func stageBMP(pngPath, bmpPath string) error {
	in, err := os.Open(pngPath)
	if err != nil {
		return err
	}
	defer in.Close()
	img, _, err := image.Decode(in)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := bmp.Encode(&buf, img); err != nil {
		return err
	}
	return writeFileAtomic(bmpPath, buf.Bytes())
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func sanitizeFilename(name, fallback string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".png")
	name = strings.TrimSuffix(name, ".topster")
	if name == "" {
		return fallback
	}
	mapped := strings.Map(func(r rune) rune {
		switch {
		case r < 32 || unicode.IsControl(r):
			return -1
		case strings.ContainsRune(`<>:"/\|?*`, r):
			return '_'
		default:
			return r
		}
	}, name)
	mapped = strings.Trim(mapped, " .")
	if mapped == "" {
		return fallback
	}
	runes := []rune(mapped)
	if len(runes) > 100 {
		mapped = string(runes[:100])
	}
	// Reserve a few characters for the extension.
	if len([]rune(mapped)) > 120 {
		mapped = string([]rune(mapped)[:120])
	}
	return mapped
}

func ensureExtension(path, ext string) string {
	if strings.HasSuffix(strings.ToLower(path), strings.ToLower(ext)) {
		return path
	}
	return path + ext
}
