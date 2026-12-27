package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
)

func tinyChartDataURL(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 127, B: 80, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestRenderWallpaperCreatesFilesAndPreview(t *testing.T) {
	app := newAppWithDataDir(t.TempDir())
	if len(app.GetTemplates()) == 0 {
		t.Fatal("expected built-in templates")
	}

	chart := tinyChartDataURL(t, 200, 100) // 2:1 aspect
	result, err := app.RenderWallpaper(chart, "1280x720")
	if err != nil {
		t.Fatalf("RenderWallpaper() error: %v", err)
	}
	if result.CanvasWidth != 1280 || result.CanvasHeight != 720 {
		t.Errorf("canvas size = %dx%d", result.CanvasWidth, result.CanvasHeight)
	}
	tmpl, err := app.templateStore.Get("1280x720")
	if err != nil {
		t.Fatal(err)
	}
	if result.ImageHeight != tmpl.ImageHeight || result.ImageWidth != tmpl.ImageHeight*2 {
		t.Errorf("image placement = %dx%d, want %dx%d", result.ImageWidth, result.ImageHeight, tmpl.ImageHeight*2, tmpl.ImageHeight)
	}
	if result.ImageX != tmpl.ImageX || result.ImageY != tmpl.ImageY {
		t.Errorf("image position = %d,%d, want %d,%d", result.ImageX, result.ImageY, tmpl.ImageX, tmpl.ImageY)
	}
	if !strings.HasPrefix(result.PreviewDataURL, "data:image/jpeg;base64,") {
		t.Errorf("unexpected preview data URL prefix")
	}
	if _, err := os.Stat(result.FilePath); err != nil {
		t.Errorf("full wallpaper was not written: %v", err)
	}
	if result.RenderedAt <= 0 {
		t.Error("RenderedAt not set")
	}

	// Applying requires the latest render to exist, and must not be invoked
	// in unit tests because it changes the real desktop wallpaper.
	fresh := newAppWithDataDir(t.TempDir())
	if _, err := fresh.ApplyLatestWallpaper(); err == nil {
		t.Error("expected error when no wallpaper has been rendered yet")
	}
}

func TestRenderWallpaperRejectsBadInput(t *testing.T) {
	app := newAppWithDataDir(t.TempDir())
	chart := tinyChartDataURL(t, 10, 10)
	if _, err := app.RenderWallpaper("", ""); err == nil {
		t.Error("expected error for empty chart data")
	}
	if _, err := app.RenderWallpaper("not-base64", ""); err == nil {
		t.Error("expected error for invalid base64")
	}
	if _, err := app.RenderWallpaper(chart, "missing-template"); err == nil {
		t.Error("expected error for unknown template")
	}
}

func TestDecodeBase64Payload(t *testing.T) {
	raw := []byte("hello")
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
	got, err := decodeBase64Payload(dataURL)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("data URL decode failed: %q %v", got, err)
	}
	got, err = decodeBase64Payload(base64.StdEncoding.EncodeToString(raw))
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("raw base64 decode failed: %q %v", got, err)
	}
	if _, err := decodeBase64Payload("data:text/plain,hello"); err == nil {
		t.Error("non-base64 data URL should fail")
	}
}

func TestFilenameHelpers(t *testing.T) {
	if got := sanitizeFilename("My: Chart? <2026>", "fallback"); got != "My_ Chart_ _2026_" {
		t.Errorf("sanitizeFilename() = %q", got)
	}
	if got := sanitizeFilename("   ", "fallback"); got != "fallback" {
		t.Errorf("empty name fallback = %q", got)
	}
	if got := sanitizeFilename("chart.topster", "fallback"); got != "chart" {
		t.Errorf("extension stripping = %q", got)
	}
	if got := ensureExtension("a.png", ".png"); got != "a.png" {
		t.Errorf("ensureExtension existing = %q", got)
	}
	if got := ensureExtension("a", ".png"); got != "a.png" {
		t.Errorf("ensureExtension missing = %q", got)
	}
}

func TestExportTopsterRejectsInvalidData(t *testing.T) {
	app := newAppWithDataDir(t.TempDir())
	if _, err := app.ExportTopster("not-json", "x"); err == nil {
		t.Error("expected encoding error")
	}
	if _, err := app.ExportTopster("{}", "x"); err == nil {
		t.Error("expected error for empty chart map")
	}
}

func TestDecodeAndEncodeTopsterBindings(t *testing.T) {
	app := newAppWithDataDir(t.TempDir())
	input := `{"id":{"timestamp":1,"data":{"title":"T","items":[],"size":{"x":1,"y":1},"backgroundType":"color","backgroundColor":"#000000","backgroundUrl":"","showNumbers":false,"showTitles":false,"gap":0,"roundCorners":false}}}`
	encoded, err := app.EncodeTopster(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := app.DecodeTopster(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(decoded, `"title":"T"`) {
		t.Errorf("decoded data missing title: %s", decoded)
	}
}
