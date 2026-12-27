package wallpaper

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"testing"
)

func solid(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestParseColor(t *testing.T) {
	cases := map[string]color.RGBA{
		"#000000":   {0, 0, 0, 255},
		"#ffffff":   {255, 255, 255, 255},
		"#f80":      {255, 136, 0, 255},
		"123456":    {0x12, 0x34, 0x56, 255},
		"#11223344": {0x11, 0x22, 0x33, 0x44},
	}
	for input, want := range cases {
		got, err := ParseColor(input)
		if err != nil {
			t.Errorf("ParseColor(%q) error: %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("ParseColor(%q) = %v, want %v", input, got, want)
		}
	}
	for _, bad := range []string{"", "#12", "red", "#gggggg", "#1234567"} {
		if _, err := ParseColor(bad); err == nil {
			t.Errorf("ParseColor(%q) expected error", bad)
		}
	}
}

func TestRenderPlacementAndAspectRatio(t *testing.T) {
	chart := solid(100, 200, color.RGBA{255, 0, 0, 255}) // 1:2 aspect
	tpl := Template{
		ID: "test", Name: "Test", CanvasWidth: 400, CanvasHeight: 300,
		Background: "#000000", ImageX: 50, ImageY: 20, ImageHeight: 100,
	}
	canvas, info, err := Render(chart, tpl)
	if err != nil {
		t.Fatal(err)
	}
	if info.ImageWidth != 50 || info.ImageHeight != 100 {
		t.Fatalf("derived size = %dx%d, want 50x100", info.ImageWidth, info.ImageHeight)
	}
	if info.SourceWidth != 100 || info.SourceHeight != 200 {
		t.Fatalf("source size mismatch: %+v", info)
	}
	if canvas.Bounds().Dx() != 400 || canvas.Bounds().Dy() != 300 {
		t.Fatalf("canvas bounds mismatch: %v", canvas.Bounds())
	}
	assertColor(t, canvas, 0, 0, color.RGBA{0, 0, 0, 255})
	assertColor(t, canvas, 49, 20, color.RGBA{0, 0, 0, 255})
	assertColor(t, canvas, 50, 20, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 99, 119, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 100, 119, color.RGBA{0, 0, 0, 255})
}

func TestRenderTopRightAnchor(t *testing.T) {
	chart := solid(200, 100, color.RGBA{255, 0, 0, 255}) // 2:1 aspect
	tpl := Template{
		ID: "topright", Name: "Top Right", CanvasWidth: 400, CanvasHeight: 300,
		Background: "#000000", ImageX: 0, ImageY: 0, ImageHeight: 120,
		Anchor: AnchorTopRight,
	}
	canvas, info, err := Render(chart, tpl)
	if err != nil {
		t.Fatal(err)
	}
	if info.ImageWidth != 240 || info.ImageHeight != 120 {
		t.Fatalf("derived size = %dx%d, want 240x120", info.ImageWidth, info.ImageHeight)
	}
	// Right edge flush with the canvas: X = 400 - 240 = 160, Y = 0.
	if info.ImageX != 160 || info.ImageY != 0 {
		t.Fatalf("anchored position = (%d,%d), want (160,0)", info.ImageX, info.ImageY)
	}
	assertColor(t, canvas, 159, 0, color.RGBA{0, 0, 0, 255})
	assertColor(t, canvas, 160, 0, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 399, 0, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 399, 119, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 160, 120, color.RGBA{0, 0, 0, 255})
}

func TestRenderTopRightAnchorClipsWideChartOnLeft(t *testing.T) {
	chart := solid(500, 100, color.RGBA{0, 255, 0, 255}) // 5:1 aspect
	tpl := Template{
		ID: "topright-wide", Name: "Top Right Wide", CanvasWidth: 300, CanvasHeight: 100,
		Background: "#000000", ImageHeight: 100, Anchor: AnchorTopRight,
	}
	canvas, info, err := Render(chart, tpl)
	if err != nil {
		t.Fatal(err)
	}
	if info.ImageWidth != 500 || info.ImageX != -200 || info.ImageY != 0 {
		t.Fatalf("anchored placement = %+v, want 500px wide at (-200,0)", info)
	}
	// The right edge stays pinned to the canvas, so the left part is cropped.
	assertColor(t, canvas, 0, 0, color.RGBA{0, 255, 0, 255})
	assertColor(t, canvas, 299, 99, color.RGBA{0, 255, 0, 255})
}

func TestRenderTopRightBuiltinTemplate(t *testing.T) {
	chart := solid(2342, 1502, color.RGBA{255, 0, 0, 255})
	var topRight Template
	for _, tpl := range BuiltinTemplates() {
		if tpl.ID == "1920x1080-topright" {
			topRight = tpl
		}
	}
	if topRight.ID == "" {
		t.Fatal("1920x1080-topright builtin template missing")
	}
	if topRight.CanvasWidth != 1920 || topRight.CanvasHeight != 1080 || topRight.ImageHeight != 1022 {
		t.Fatalf("unexpected top-right template geometry: %+v", topRight)
	}
	if topRight.Anchor != AnchorTopRight || topRight.ImageY != 0 {
		t.Fatalf("top-right template not anchored to the top-right: %+v", topRight)
	}
	canvas, info, err := Render(chart, topRight)
	if err != nil {
		t.Fatal(err)
	}
	// 2342 * 1022 / 1502 = 1593.56 -> 1594px wide, X = 1920 - 1594 = 326.
	if info.ImageWidth != 1594 || info.ImageX != 326 || info.ImageY != 0 || info.ImageHeight != 1022 {
		t.Fatalf("unexpected placement: %+v", info)
	}
	// Right edge of the image meets the right edge of the 1920px canvas.
	assertColor(t, canvas, 1919, 0, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 1919, 1021, color.RGBA{255, 0, 0, 255})
	assertColor(t, canvas, 1919, 1022, color.RGBA{0, 0, 0, 255})
	assertColor(t, canvas, 325, 0, color.RGBA{0, 0, 0, 255})
	assertColor(t, canvas, 326, 0, color.RGBA{255, 0, 0, 255})
}

func TestRenderUsesDefaultBlackAndClips(t *testing.T) {
	chart := solid(10, 10, color.RGBA{0, 255, 0, 255})
	tpl := Template{
		ID: "clip", Name: "Clip", CanvasWidth: 100, CanvasHeight: 100,
		Background: "", ImageX: -30, ImageY: 80, ImageHeight: 40,
	}
	canvas, info, err := Render(chart, tpl)
	if err != nil {
		t.Fatal(err)
	}
	if info.ImageWidth != 40 {
		t.Fatalf("image width = %d, want 40", info.ImageWidth)
	}
	// The destination rect spans x=-30..10, so only x=0..9 is visible and
	// the right quarter of the source image is mapped there.
	assertColor(t, canvas, 9, 79, color.RGBA{0, 0, 0, 255})
	assertColor(t, canvas, 0, 80, color.RGBA{0, 255, 0, 255})
	assertColor(t, canvas, 9, 80, color.RGBA{0, 255, 0, 255})
	assertColor(t, canvas, 10, 80, color.RGBA{0, 0, 0, 255})
	// Bottom part is clipped; row 99 still gets the image.
	assertColor(t, canvas, 9, 99, color.RGBA{0, 255, 0, 255})
}

func TestRenderFullyOffCanvas(t *testing.T) {
	chart := solid(10, 10, color.RGBA{255, 255, 0, 255})
	tpl := Template{
		ID: "off", Name: "Off", CanvasWidth: 60, CanvasHeight: 60,
		Background: "#202020", ImageX: 1000, ImageY: 1000, ImageHeight: 20,
	}
	canvas, _, err := Render(chart, tpl)
	if err != nil {
		t.Fatal(err)
	}
	assertColor(t, canvas, 30, 30, color.RGBA{0x20, 0x20, 0x20, 255})
}

func TestRenderBlendsTransparentChart(t *testing.T) {
	chart := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			chart.Set(x, y, color.RGBA{255, 0, 0, 128})
		}
	}
	tpl := Template{
		ID: "alpha", Name: "Alpha", CanvasWidth: 40, CanvasHeight: 40,
		Background: "#000000", ImageX: 0, ImageY: 0, ImageHeight: 40,
	}
	canvas, _, err := Render(chart, tpl)
	if err != nil {
		t.Fatal(err)
	}
	c := canvas.RGBAAt(20, 20)
	if c.R < 120 || c.R > 135 || c.G != 0 || c.B != 0 || c.A != 255 {
		t.Fatalf("unexpected blended pixel: %v", c)
	}
}

func TestRenderErrors(t *testing.T) {
	chart := solid(10, 10, color.RGBA{255, 255, 255, 255})
	bad := []Template{
		{ID: "", Name: "x", CanvasWidth: 10, CanvasHeight: 10, ImageHeight: 10},
		{ID: "x", Name: "", CanvasWidth: 10, CanvasHeight: 10, ImageHeight: 10},
		{ID: "x", Name: "x", CanvasWidth: 0, CanvasHeight: 10, ImageHeight: 10},
		{ID: "x", Name: "x", CanvasWidth: 10, CanvasHeight: 10, ImageHeight: 0},
		{ID: "x", Name: "x", CanvasWidth: 10, CanvasHeight: 10, ImageHeight: 10, Background: "nope"},
		{ID: "x", Name: "x", CanvasWidth: 10, CanvasHeight: 10, ImageHeight: 10, Anchor: "bottom-left"},
	}
	for i, tpl := range bad {
		if _, _, err := Render(chart, tpl); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}
	if _, _, err := Render(nil, DefaultTemplate()); err == nil {
		t.Error("expected error for nil chart")
	}
	if _, _, err := Render(image.NewRGBA(image.Rect(0, 0, 0, 0)), DefaultTemplate()); err == nil {
		t.Error("expected error for empty chart")
	}
}

func TestPreviewJPEG(t *testing.T) {
	img := solid(3200, 1800, color.RGBA{20, 40, 60, 255})
	data, err := PreviewJPEG(img, 1600, 85)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 1600 || decoded.Bounds().Dy() != 900 {
		t.Fatalf("preview size = %v, want 1600x900", decoded.Bounds())
	}
}

func TestBuiltinTemplates(t *testing.T) {
	templates := BuiltinTemplates()
	if len(templates) < 8 {
		t.Fatalf("expected several built-in templates, got %d", len(templates))
	}
	seen := map[string]bool{}
	for _, tpl := range templates {
		if err := tpl.Validate(); err != nil {
			t.Errorf("builtin %q invalid: %v", tpl.ID, err)
		}
		if seen[tpl.ID] {
			t.Errorf("duplicate builtin id %q", tpl.ID)
		}
		seen[tpl.ID] = true
		if tpl.Background != DefaultBackground {
			t.Errorf("builtin %q background = %q, want black", tpl.ID, tpl.Background)
		}
		if !tpl.Builtin {
			t.Errorf("builtin %q Builtin flag false", tpl.ID)
		}
	}
	if DefaultTemplate().ID != DefaultTemplateID {
		t.Errorf("default template = %q", DefaultTemplate().ID)
	}
	m := NewTemplateManager("")
	if _, err := m.Get("does-not-exist"); err == nil {
		t.Error("expected error for unknown template")
	}
	if got, err := m.Get(DefaultTemplateID); err != nil || got.CanvasWidth != 1920 {
		t.Errorf("Get(default) = %+v, %v", got, err)
	}
}

func TestManagerCustomTemplates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "templates", "custom.json")
	m := NewTemplateManager(path)
	custom := Template{
		ID: "portrait", Name: "Portrait", CanvasWidth: 1080, CanvasHeight: 1920,
		Background: "#101010", ImageX: 100, ImageY: 200, ImageHeight: 1200,
		Anchor: AnchorTopRight,
	}
	if err := m.SaveCustom(custom); err != nil {
		t.Fatalf("SaveCustom() error: %v", err)
	}
	reloaded := NewTemplateManager(path)
	got, err := reloaded.Get("portrait")
	if err != nil {
		t.Fatalf("custom template not reloaded: %v", err)
	}
	if got.ImageHeight != 1200 || got.Builtin || got.Anchor != AnchorTopRight {
		t.Errorf("unexpected reloaded template: %+v", got)
	}
	if err := reloaded.SaveCustom(Template{ID: DefaultTemplateID, Name: "Conflict", CanvasWidth: 10, CanvasHeight: 10, ImageHeight: 10}); err == nil {
		t.Error("expected error when overriding builtin ID")
	}
}

func TestPNGRoundTrip(t *testing.T) {
	// Ensure the RGBA output can be encoded without surprises.
	canvas, _, err := Render(solid(10, 10, color.RGBA{1, 2, 3, 255}), DefaultTemplate())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatal(err)
	}
}

func assertColor(t *testing.T, img *image.RGBA, x, y int, want color.RGBA) {
	t.Helper()
	got := img.RGBAAt(x, y)
	if got != want {
		t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, want)
	}
}
