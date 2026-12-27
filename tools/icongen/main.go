// Command icongen renders the Topster Wallpaper application icon
// (build/appicon.png). It is a small development utility kept in the
// repository so the icon can be regenerated without external design tools.
//
// The icon is drawn procedurally at 4x resolution and downsampled for
// antialiasing: a dark rounded plate, a monitor with a 3x3 album grid on a
// black "wallpaper" screen, and the app's coral accent.
package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const (
	logicalSize = 1024
	supersample = 4
	deviceSize  = logicalSize * supersample
)

// straight-alpha color in 0..1
type rgba struct{ r, g, b, a float64 }

func hex(v uint32) rgba {
	return rgba{
		r: float64((v>>16)&0xff) / 255,
		g: float64((v>>8)&0xff) / 255,
		b: float64(v&0xff) / 255,
		a: 1,
	}
}

func (c rgba) alpha(a float64) rgba { c.a *= a; return c }

func mix(a, b rgba, t float64) rgba {
	t = math.Max(0, math.Min(1, t))
	return rgba{
		r: a.r + (b.r-a.r)*t,
		g: a.g + (b.g-a.g)*t,
		b: a.b + (b.b-a.b)*t,
		a: a.a + (b.a-a.a)*t,
	}
}

func lighten(c rgba, amount float64) rgba {
	return mix(c, rgba{1, 1, 1, c.a}, amount)
}

func darken(c rgba, amount float64) rgba {
	return mix(c, rgba{0, 0, 0, c.a}, amount)
}

// over composites c over dst (both straight alpha) and returns the result.
func (c rgba) over(d rgba) rgba {
	outA := c.a + d.a*(1-c.a)
	if outA <= 0 {
		return rgba{}
	}
	return rgba{
		r: (c.r*c.a + d.r*d.a*(1-c.a)) / outA,
		g: (c.g*c.a + d.g*d.a*(1-c.a)) / outA,
		b: (c.b*c.a + d.b*d.a*(1-c.a)) / outA,
		a: outA,
	}
}

type canvas struct {
	img   *image.RGBA // premultiplied device-resolution layer
	scale float64
}

func newCanvas() *canvas {
	return &canvas{img: image.NewRGBA(image.Rect(0, 0, deviceSize, deviceSize)), scale: supersample}
}

// shape paints every device pixel in the logical bounding box where sdf <= 0.
// sdf and col receive logical pixel-center coordinates.
func (c *canvas) shape(x0, y0, x1, y1 float64, sdf func(x, y float64) float64, col func(x, y float64) rgba) {
	minX := clampInt(int(math.Floor(x0*c.scale))-1, 0, deviceSize)
	minY := clampInt(int(math.Floor(y0*c.scale))-1, 0, deviceSize)
	maxX := clampInt(int(math.Ceil(x1*c.scale))+1, 0, deviceSize)
	maxY := clampInt(int(math.Ceil(y1*c.scale))+1, 0, deviceSize)
	for dy := minY; dy < maxY; dy++ {
		py := (float64(dy) + 0.5) / c.scale
		row := dy * c.img.Stride
		for dx := minX; dx < maxX; dx++ {
			px := (float64(dx) + 0.5) / c.scale
			if sdf(px, py) > 0 {
				continue
			}
			src := col(px, py)
			if src.a <= 0 {
				continue
			}
			i := row + dx*4
			sa := src.a
			inv := 1 - sa
			c.img.Pix[i] = uint8(clampF(src.r*sa+float64(c.img.Pix[i])/255*inv) * 255)
			c.img.Pix[i+1] = uint8(clampF(src.g*sa+float64(c.img.Pix[i+1])/255*inv) * 255)
			c.img.Pix[i+2] = uint8(clampF(src.b*sa+float64(c.img.Pix[i+2])/255*inv) * 255)
			c.img.Pix[i+3] = uint8(clampF(sa+float64(c.img.Pix[i+3])/255*inv) * 255)
		}
	}
}

func (c *canvas) roundedRect(x, y, w, h, radius float64, col func(x, y float64) rgba) {
	c.roundedRectWithSDF(x, y, w, h, radius, func(float64, float64) bool { return true }, col)
}

func (c *canvas) roundedRectWithSDF(x, y, w, h, radius float64, extra func(x, y float64) bool, col func(x, y float64) rgba) {
	cx, cy := x+w/2, y+h/2
	hw, hh := w/2, h/2
	c.shape(x, y, x+w, y+h, func(px, py float64) float64 {
		return sdRoundRect(px, py, cx, cy, hw, hh, radius)
	}, func(px, py float64) rgba {
		if !extra(px, py) {
			return rgba{}
		}
		return col(px, py)
	})
}

func (c *canvas) strokeRoundedRect(x, y, w, h, radius, width float64, col rgba) {
	cx, cy := x+w/2, y+h/2
	hw, hh := w/2, h/2
	c.shape(x, y, x+w, y+h, func(px, py float64) float64 {
		d := sdRoundRect(px, py, cx, cy, hw, hh, radius)
		// inside the shape but outside the shrunken inner shape
		inner := sdRoundRect(px, py, cx, cy, hw-width, hh-width, math.Max(0, radius-width))
		if inner <= 0 {
			return 1
		}
		return d
	}, func(px, py float64) rgba { return col })
}

func (c *canvas) disc(cx, cy, radius float64, col rgba) {
	c.shape(cx-radius, cy-radius, cx+radius, cy+radius, func(px, py float64) float64 {
		return math.Hypot(px-cx, py-cy) - radius
	}, func(px, py float64) rgba { return col })
}

// downsample box-filters the premultiplied device image down to logical size.
func (c *canvas) downsample() *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, logicalSize, logicalSize))
	s := supersample
	for y := 0; y < logicalSize; y++ {
		for x := 0; x < logicalSize; x++ {
			var r, g, b, a float64
			for sy := 0; sy < s; sy++ {
				row := (y*s + sy) * c.img.Stride
				for sx := 0; sx < s; sx++ {
					i := row + (x*s+sx)*4
					r += float64(c.img.Pix[i])
					g += float64(c.img.Pix[i+1])
					b += float64(c.img.Pix[i+2])
					a += float64(c.img.Pix[i+3])
				}
			}
			n := float64(s * s)
			a /= n
			o := out.PixOffset(x, y)
			if a > 0 {
				// un-premultiply for NRGBA storage
				scale := 255 / a
				out.Pix[o] = uint8(clampF(r/n*scale/255) * 255)
				out.Pix[o+1] = uint8(clampF(g/n*scale/255) * 255)
				out.Pix[o+2] = uint8(clampF(b/n*scale/255) * 255)
			}
			out.Pix[o+3] = uint8(clampF(a/255) * 255)
		}
	}
	return out
}

func sdRoundRect(px, py, cx, cy, hw, hh, r float64) float64 {
	if r > hw {
		r = hw
	}
	if r > hh {
		r = hh
	}
	qx := math.Abs(px-cx) - hw + r
	qy := math.Abs(py-cy) - hh + r
	ox := math.Max(qx, 0)
	oy := math.Max(qy, 0)
	return math.Hypot(ox, oy) + math.Min(math.Max(qx, qy), 0) - r
}

func clampF(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func render() image.Image {
	c := newCanvas()

	plateTop := hex(0x1c1c26)
	plateBottom := hex(0x0c0c11)

	// Background plate with a soft vertical gradient.
	c.shape(0, 0, logicalSize, logicalSize, func(px, py float64) float64 {
		return sdRoundRect(px, py, 512, 512, 512, 512, 208)
	}, func(px, py float64) rgba {
		return mix(plateTop, plateBottom, py/logicalSize)
	})
	// Subtle inner border.
	c.strokeRoundedRect(14, 14, logicalSize-28, logicalSize-28, 196, 10, hex(0x3a3a4a).alpha(0.8))

	// Monitor stand.
	c.roundedRect(450, 790, 124, 84, 22, solid(hex(0x323240)))
	c.roundedRect(352, 858, 320, 50, 25, solid(hex(0x3a3a4a)))

	// Monitor bezel and screen.
	c.roundedRect(132, 150, 760, 664, 64, solid(hex(0x2c2c39)))
	c.roundedRect(164, 182, 696, 600, 36, solid(hex(0x08080b)))

	// 3x3 album grid sitting on a black wallpaper.
	palette := [9]rgba{
		hex(0xff7f50), // coral (app accent)
		hex(0x0f9b8e), // teal
		hex(0xf2c04c), // gold
		hex(0x7c5cf5), // violet
		hex(0xe85d8a), // rose
		hex(0x3d8bfd), // blue
		hex(0xf06c2a), // orange
		hex(0x4caf50), // green
		hex(0xe6e6f0), // light grey
	}

	const (
		cols, rows = 3, 3
		pad        = 10.0
		gap        = 18.0
		screenX    = 164.0
		screenY    = 182.0
		screenW    = 696.0
		screenH    = 600.0
	)
	tile := (screenW - 2*pad - float64(cols-1)*gap) / float64(cols)
	gridW := float64(cols)*tile + float64(cols-1)*gap
	gridH := float64(rows)*tile + float64(rows-1)*gap
	originX := screenX + (screenW-gridW)/2
	originY := screenY + (screenH-gridH)/2

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			base := palette[row*cols+col]
			x := originX + float64(col)*(tile+gap)
			y := originY + float64(row)*(tile+gap)

			// Tile body with a vertical gradient.
			c.roundedRect(x, y, tile, tile, 26, func(px, py float64) rgba {
				return mix(lighten(base, 0.12), darken(base, 0.20), (py-y)/tile)
			})
			// Album-art style shapes clipped to the tile.
			c.roundedRectWithSDF(x, y, tile, tile, 26, func(px, py float64) bool {
				return math.Hypot(px-(x+tile*0.72), py-(y+tile*0.78)) <= tile*0.46
			}, solid(lighten(base, 0.30)))
			c.roundedRectWithSDF(x, y, tile, tile, 26, func(px, py float64) bool {
				return math.Hypot(px-(x+tile*0.24), py-(y+tile*0.26)) <= tile*0.15
			}, solid(darken(base, 0.32).alpha(0.85)))
			// Thin glossy top edge.
			c.strokeRoundedRect(x+1, y+1, tile-2, tile-2, 25, 3, rgba{1, 1, 1, 0.22})
		}
	}

	// Coral accent bar under the monitor ("wallpaper applied").
	c.roundedRect(452, 922, 120, 16, 8, solid(hex(0xff7f50)))

	return c.downsample()
}

func solid(col rgba) func(x, y float64) rgba {
	return func(float64, float64) rgba { return col }
}

func main() {
	out := filepath.Join("build", "appicon.png")
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f, err := os.Create(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, render()); err != nil {
		_ = f.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", out)
}
