package wallpaper

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// RenderInfo describes how a chart image was placed on the canvas.
type RenderInfo struct {
	TemplateID   string `json:"templateId"`
	CanvasWidth  int    `json:"canvasWidth"`
	CanvasHeight int    `json:"canvasHeight"`
	SourceWidth  int    `json:"sourceWidth"`
	SourceHeight int    `json:"sourceHeight"`
	ImageX       int    `json:"imageX"`
	ImageY       int    `json:"imageY"`
	ImageWidth   int    `json:"imageWidth"`
	ImageHeight  int    `json:"imageHeight"`
}

// ParseColor parses a template background color (#rgb or #rrggbb / #rrggbbaa).
func ParseColor(value string) (color.RGBA, error) {
	v := strings.TrimSpace(value)
	v = strings.TrimPrefix(v, "#")
	if len(v) == 3 {
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	}
	if len(v) != 6 && len(v) != 8 {
		return color.RGBA{}, fmt.Errorf("unsupported color %q", value)
	}
	parse := func(s string) (uint8, error) {
		n, err := strconv.ParseUint(s, 16, 8)
		if err != nil {
			return 0, err
		}
		return uint8(n), nil
	}
	r, err := parse(v[0:2])
	if err != nil {
		return color.RGBA{}, fmt.Errorf("unsupported color %q", value)
	}
	g, err := parse(v[2:4])
	if err != nil {
		return color.RGBA{}, fmt.Errorf("unsupported color %q", value)
	}
	b, err := parse(v[4:6])
	if err != nil {
		return color.RGBA{}, fmt.Errorf("unsupported color %q", value)
	}
	a := uint8(255)
	if len(v) == 8 {
		a, err = parse(v[6:8])
		if err != nil {
			return color.RGBA{}, fmt.Errorf("unsupported color %q", value)
		}
	}
	return color.RGBA{R: r, G: g, B: b, A: a}, nil
}

// Render composites chart onto the template canvas. The chart width is
// derived from the original aspect ratio and the template's ImageHeight.
func Render(chart image.Image, t Template) (*image.RGBA, RenderInfo, error) {
	if chart == nil {
		return nil, RenderInfo{}, errors.New("chart image is nil")
	}
	if err := t.Validate(); err != nil {
		return nil, RenderInfo{}, err
	}
	bounds := chart.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, RenderInfo{}, errors.New("chart image is empty")
	}

	bg, err := ParseColor(t.EffectiveBackground())
	if err != nil {
		return nil, RenderInfo{}, err
	}

	imageW := int(math.Round(float64(srcW) * float64(t.ImageHeight) / float64(srcH)))
	if imageW < 1 {
		imageW = 1
	}

	// Anchored templates compute their position from the derived image size;
	// the rest use the template's explicit top-left coordinates.
	imageX, imageY := t.ImageX, t.ImageY
	if t.Anchor == AnchorTopRight {
		imageX = t.CanvasWidth - imageW
		imageY = 0
	}

	canvas := image.NewRGBA(image.Rect(0, 0, t.CanvasWidth, t.CanvasHeight))
	fill := image.NewUniform(bg)
	xdraw.Draw(canvas, canvas.Bounds(), fill, image.Point{}, xdraw.Src)

	dstRect := image.Rect(imageX, imageY, imageX+imageW, imageY+t.ImageHeight)
	visible := dstRect.Intersect(canvas.Bounds())
	if !visible.Empty() {
		// Scale expects a destination fully inside dst. When the template
		// places the chart partially off-canvas, crop the matching source
		// region first instead of stretching the whole chart into the visible
		// portion.
		srcRect := bounds
		if visible != dstRect {
			srcRect = image.Rect(
				bounds.Min.X+int(math.Round(float64(visible.Min.X-dstRect.Min.X)*float64(srcW)/float64(imageW))),
				bounds.Min.Y+int(math.Round(float64(visible.Min.Y-dstRect.Min.Y)*float64(srcH)/float64(t.ImageHeight))),
				bounds.Min.X+int(math.Round(float64(visible.Max.X-dstRect.Min.X)*float64(srcW)/float64(imageW))),
				bounds.Min.Y+int(math.Round(float64(visible.Max.Y-dstRect.Min.Y)*float64(srcH)/float64(t.ImageHeight))),
			).Intersect(bounds)
		}
		if !srcRect.Empty() {
			// CatmullRom gives noticeably cleaner downscaling than Go's
			// default nearest/bilinear scalers while remaining fast for 4K
			// canvases.
			xdraw.CatmullRom.Scale(canvas, visible, chart, srcRect, xdraw.Over, nil)
		}
	}

	return canvas, RenderInfo{
		TemplateID:   t.ID,
		CanvasWidth:  t.CanvasWidth,
		CanvasHeight: t.CanvasHeight,
		SourceWidth:  srcW,
		SourceHeight: srcH,
		ImageX:       imageX,
		ImageY:       imageY,
		ImageWidth:   imageW,
		ImageHeight:  t.ImageHeight,
	}, nil
}

// PreviewJPEG scales the rendered wallpaper down to maxWidth and encodes it
// as a JPEG data URL for the UI preview.
func PreviewJPEG(img image.Image, maxWidth, quality int) ([]byte, error) {
	if img == nil {
		return nil, errors.New("image is nil")
	}
	if maxWidth <= 0 {
		maxWidth = 1600
	}
	if quality <= 0 || quality > 100 {
		quality = 86
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("image is empty")
	}

	var src image.Image = img
	if w > maxWidth {
		nh := int(math.Round(float64(h) * float64(maxWidth) / float64(w)))
		if nh < 1 {
			nh = 1
		}
		scaled := image.NewRGBA(image.Rect(0, 0, maxWidth, nh))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), img, bounds, xdraw.Src, nil)
		src = scaled
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
