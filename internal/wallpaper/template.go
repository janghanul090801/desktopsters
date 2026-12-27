// Package wallpaper contains the wallpaper template model and the image
// compositor that places a rendered Topster chart onto a template canvas.
package wallpaper

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const (
	// DefaultBackground is used whenever a template does not specify a color.
	DefaultBackground = "#000000"
	// DefaultTemplateID is the template selected when none is specified.
	DefaultTemplateID = "1920x1080"

	maxCanvasDimension = 16384

	// AnchorTopLeft places the chart at the template's ImageX/ImageY.
	AnchorTopLeft = "top-left"
	// AnchorTopRight pins the chart's top-right corner to the canvas's
	// top-right corner. ImageWidth is still derived from the chart aspect
	// ratio, so X is computed per render and ImageX/ImageY are ignored.
	AnchorTopRight = "top-right"
)

var templateIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// Template describes how a rendered Topster image is placed on the final
// wallpaper canvas. All coordinates are expressed in canvas pixels.
type Template struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	CanvasWidth  int    `json:"canvasWidth"`
	CanvasHeight int    `json:"canvasHeight"`
	Background   string `json:"background"`
	ImageX       int    `json:"imageX"`
	ImageY       int    `json:"imageY"`
	ImageHeight  int    `json:"imageHeight"`
	// Anchor selects how ImageX/ImageY are interpreted. Empty or "top-left"
	// uses the explicit coordinates; "top-right" pins the chart to the
	// top-right corner of the canvas.
	Anchor      string `json:"anchor,omitempty"`
	Description string `json:"description,omitempty"`
	Builtin     bool   `json:"builtin"`
}

// Validate checks that the template can be rendered safely.
func (t Template) Validate() error {
	if !templateIDPattern.MatchString(t.ID) {
		return errors.New("template id must contain only letters, digits, '-' or '_'")
	}
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("template name is required")
	}
	if t.CanvasWidth <= 0 || t.CanvasHeight <= 0 {
		return errors.New("canvas width and height must be positive")
	}
	if t.CanvasWidth > maxCanvasDimension || t.CanvasHeight > maxCanvasDimension {
		return fmt.Errorf("canvas dimensions must not exceed %d pixels", maxCanvasDimension)
	}
	if t.ImageHeight <= 0 {
		return errors.New("image height must be positive")
	}
	if t.ImageHeight > maxCanvasDimension {
		return fmt.Errorf("image height must not exceed %d pixels", maxCanvasDimension)
	}
	if t.Background != "" {
		if _, err := ParseColor(t.Background); err != nil {
			return fmt.Errorf("invalid background color: %w", err)
		}
	}
	switch t.Anchor {
	case "", AnchorTopLeft, AnchorTopRight:
	default:
		return fmt.Errorf("unsupported anchor %q (expected %q or %q)", t.Anchor, AnchorTopLeft, AnchorTopRight)
	}
	return nil
}

// EffectiveBackground returns the template background, defaulting to black.
func (t Template) EffectiveBackground() string {
	if strings.TrimSpace(t.Background) == "" {
		return DefaultBackground
	}
	return t.Background
}

// BuiltinTemplates returns the predefined templates for common monitor
// resolutions. Image Y is chosen so a square 5x5 chart is vertically centered.
// Image X centers the album grid horizontally (nudged slightly left so the
// optional right-hand title list has room) while leaving enough space on the
// right for typical title lists on a default 5x5 chart. Charts with a
// different aspect ratio keep the fixed top-left position, while their width
// is always derived from the original chart aspect ratio; very wide charts
// may extend past the canvas edge and are clipped.
func BuiltinTemplates() []Template {
	return []Template{
		builtin("1280x720", "HD (1280 × 720)", 1280, 720, 310, 60, 600, "16:9"),
		builtin("1366x768", "HD Laptop (1366 × 768)", 1366, 768, 327, 60, 648, "16:9"),
		builtin("1600x900", "HD+ (1600 × 900)", 1600, 900, 382, 70, 760, "16:9"),
		builtin("1920x1080", "Full HD (1920 × 1080)", 1920, 1080, 465, 90, 900, "16:9"),
		builtinTopRight("1920x1080-topright", "Full HD Top-Right (1920 × 1080)", 1920, 1080, 1022, "16:9"),
		builtin("1920x1200", "WUXGA (1920 × 1200)", 1920, 1200, 454, 140, 920, "16:10"),
		builtin("2560x1440", "QHD (2560 × 1440)", 2560, 1440, 620, 120, 1200, "16:9"),
		builtin("2560x1600", "WQXGA (2560 × 1600)", 2560, 1600, 620, 200, 1200, "16:10"),
		builtin("3440x1440", "Ultrawide QHD (3440 × 1440)", 3440, 1440, 1060, 120, 1200, "21:9"),
		builtin("2560x1080", "Ultrawide Full HD (2560 × 1080)", 2560, 1080, 785, 90, 900, "21:9"),
		builtin("3840x1600", "Ultrawide 4K (3840 × 1600)", 3840, 1600, 1194, 140, 1320, "24:10"),
		builtin("3840x2160", "4K UHD (3840 × 2160)", 3840, 2160, 930, 180, 1800, "16:9"),
	}
}

func builtin(id, name string, canvasW, canvasH, x, y, imageH int, aspect string) Template {
	return Template{
		ID:           id,
		Name:         name,
		CanvasWidth:  canvasW,
		CanvasHeight: canvasH,
		Background:   DefaultBackground,
		ImageX:       x,
		ImageY:       y,
		ImageHeight:  imageH,
		Description:  aspect,
		Builtin:      true,
	}
}

// builtinTopRight creates a template that pins the chart to the top-right
// corner of the canvas. ImageX and ImageY are ignored at render time.
func builtinTopRight(id, name string, canvasW, canvasH, imageH int, aspect string) Template {
	t := builtin(id, name, canvasW, canvasH, 0, 0, imageH, aspect)
	t.Anchor = AnchorTopRight
	return t
}

// DefaultTemplate returns the built-in Full HD template.
func DefaultTemplate() Template {
	for _, t := range BuiltinTemplates() {
		if t.ID == DefaultTemplateID {
			return t
		}
	}
	return BuiltinTemplates()[0]
}

// Manager resolves built-in and (optionally) user-defined templates. Custom
// templates are loaded from a JSON file so user-defined templates can be
// added later without changing the renderer or the UI contract.
type Manager struct {
	mu         sync.RWMutex
	builtins   []Template
	custom     []Template
	customPath string
}

// NewTemplateManager creates a manager. When customPath is non-empty, valid
// custom templates are loaded from that JSON file if it exists.
func NewTemplateManager(customPath string) *Manager {
	m := &Manager{
		builtins:   BuiltinTemplates(),
		customPath: customPath,
	}
	if customPath != "" {
		if loaded, err := loadCustomTemplates(customPath); err == nil {
			m.custom = loaded
		}
	}
	return m
}

func loadCustomTemplates(path string) ([]Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var templates []Template
	if err := json.Unmarshal(data, &templates); err != nil {
		return nil, err
	}
	valid := make([]Template, 0, len(templates))
	seen := map[string]bool{}
	for _, t := range templates {
		t.Builtin = false
		if err := t.Validate(); err != nil {
			continue
		}
		if seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		valid = append(valid, t)
	}
	return valid, nil
}

// List returns built-in templates followed by custom templates.
func (m *Manager) List() []Template {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]Template, 0, len(m.builtins)+len(m.custom))
	result = append(result, m.builtins...)
	result = append(result, m.custom...)
	return result
}

// Get finds a template by ID.
func (m *Manager) Get(id string) (Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, t := range m.builtins {
		if t.ID == id {
			return t, nil
		}
	}
	for _, t := range m.custom {
		if t.ID == id {
			return t, nil
		}
	}
	return Template{}, fmt.Errorf("wallpaper template %q not found", id)
}

// SaveCustom validates and persists a user-defined template. It is the
// storage hook for future custom template support.
func (m *Manager) SaveCustom(t Template) error {
	if m.customPath == "" {
		return errors.New("custom template storage is not configured")
	}
	t.Builtin = false
	if err := t.Validate(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for _, b := range m.builtins {
		if b.ID == t.ID {
			return fmt.Errorf("template id %q is reserved for a built-in template", t.ID)
		}
	}

	updated := make([]Template, 0, len(m.custom)+1)
	replaced := false
	for _, c := range m.custom {
		if c.ID == t.ID {
			updated = append(updated, t)
			replaced = true
		} else {
			updated = append(updated, c)
		}
	}
	if !replaced {
		updated = append(updated, t)
	}
	sort.SliceStable(updated, func(i, j int) bool { return updated[i].ID < updated[j].ID })

	if err := os.MkdirAll(filepath.Dir(m.customPath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(updated, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(m.customPath, data, 0o644); err != nil {
		return err
	}
	m.custom = updated
	return nil
}
