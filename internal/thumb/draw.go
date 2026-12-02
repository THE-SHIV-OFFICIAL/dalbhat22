package thumb

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// ---------------------------------------------------------------- geometry

type pt struct{ X, Y float64 }

func rrectPath(x0, y0, x1, y1, r float64) []pt {
	r = math.Max(0, math.Min(r, math.Min(x1-x0, y1-y0)/2))
	var p []pt
	corner := func(cx, cy, a0 float64) {
		for i := 0; i <= 10; i++ {
			a := a0 + float64(i)/10*math.Pi/2
			p = append(p, pt{cx + r*math.Cos(a), cy + r*math.Sin(a)})
		}
	}
	corner(x1-r, y0+r, -math.Pi/2)
	corner(x1-r, y1-r, 0)
	corner(x0+r, y1-r, math.Pi/2)
	corner(x0+r, y0+r, math.Pi)
	return p
}

func ellipsePath(cx, cy, rx, ry float64) []pt {
	n := 72
	p := make([]pt, n)
	for i := range p {
		a := float64(i) / float64(n) * 2 * math.Pi
		p[i] = pt{cx + rx*math.Cos(a), cy + ry*math.Sin(a)}
	}
	return p
}

func reversed(p []pt) []pt {
	o := make([]pt, len(p))
	for i := range p {
		o[i] = p[len(p)-1-i]
	}
	return o
}

// ---------------------------------------------------------------- masks

type mask struct {
	a     *image.Alpha
	z     *vector.Rasterizer
	dirty image.Rectangle
}

func newMask() *mask {
	return &mask{a: image.NewAlpha(image.Rect(0, 0, W, H)), z: vector.NewRasterizer(1, 1)}
}

// fill rasterises one or more closed paths together (reversed paths cut holes).
// Only the paths' bounding box is touched, which keeps rendering fast.
func (m *mask) fill(paths ...[]pt) {
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range paths {
		for _, q := range p {
			minX, minY = math.Min(minX, q.X), math.Min(minY, q.Y)
			maxX, maxY = math.Max(maxX, q.X), math.Max(maxY, q.Y)
		}
	}
	r := image.Rect(int(math.Floor(minX))-1, int(math.Floor(minY))-1, int(math.Ceil(maxX))+1, int(math.Ceil(maxY))+1).Intersect(m.a.Bounds())
	if r.Empty() {
		return
	}
	ox, oy := float32(r.Min.X), float32(r.Min.Y)
	m.z.Reset(r.Dx(), r.Dy())
	for _, p := range paths {
		if len(p) < 2 {
			continue
		}
		m.z.MoveTo(float32(p[0].X)-ox, float32(p[0].Y)-oy)
		for _, q := range p[1:] {
			m.z.LineTo(float32(q.X)-ox, float32(q.Y)-oy)
		}
		m.z.ClosePath()
	}
	m.z.Draw(m.a, r, image.Opaque, image.Point{})
	m.dirty = m.dirty.Union(r)
}

// line strokes a polyline with round joins.
func (m *mask) line(p []pt, w float64) {
	h := w / 2
	for i := 0; i+1 < len(p); i++ {
		a, b := p[i], p[i+1]
		dx, dy := b.X-a.X, b.Y-a.Y
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		nx, ny := -dy/l*h, dx/l*h
		m.fill([]pt{{a.X + nx, a.Y + ny}, {b.X + nx, b.Y + ny}, {b.X - nx, b.Y - ny}, {a.X - nx, a.Y - ny}})
	}
	if w >= 2 {
		for _, q := range p {
			m.fill(ellipsePath(q.X, q.Y, h, h))
		}
	}
}

func (m *mask) rrect(x0, y0, x1, y1, r float64) { m.fill(rrectPath(x0, y0, x1, y1, r)) }

func (m *mask) rrectRing(x0, y0, x1, y1, r, w float64) {
	h := w / 2
	m.fill(rrectPath(x0-h, y0-h, x1+h, y1+h, r+h), reversed(rrectPath(x0+h, y0+h, x1-h, y1-h, math.Max(0, r-h))))
}

func (m *mask) ellipse(x0, y0, x1, y1 float64) {
	m.fill(ellipsePath((x0+x1)/2, (y0+y1)/2, (x1-x0)/2, (y1-y0)/2))
}

func (m *mask) ring(cx, cy, r, w float64) {
	h := w / 2
	m.fill(ellipsePath(cx, cy, r+h, r+h), reversed(ellipsePath(cx, cy, r-h, r-h)))
}

// arc draws a PIL-style arc (degrees, clockwise from 3 o'clock).
func (m *mask) arc(x0, y0, x1, y1, start, end, w float64) {
	cx, cy, rx, ry := (x0+x1)/2, (y0+y1)/2, (x1-x0)/2-w/2, (y1-y0)/2-w/2
	var p []pt
	for i := 0; i <= 40; i++ {
		a := (start + (end-start)*float64(i)/40) * math.Pi / 180
		p = append(p, pt{cx + rx*math.Cos(a), cy + ry*math.Sin(a)})
	}
	m.line(p, w)
}

// ---------------------------------------------------------------- colour

type rgb [3]int

func mix(a, b rgb, t float64) rgb {
	var o rgb
	for i := range o {
		o[i] = int(float64(a[i]) + float64(b[i]-a[i])*t)
	}
	return o
}

func (c rgb) A(alpha int) color.NRGBA {
	return color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), uint8(alpha)}
}

func paint(dst draw.Image, m *mask, c color.NRGBA) {
	r := m.dirty.Intersect(dst.Bounds())
	draw.DrawMask(dst, r, &image.Uniform{c}, image.Point{}, m.a, r.Min, draw.Over)
}

// shape paints whatever `f` adds to a fresh mask in colour c.
func shape(dst draw.Image, c color.NRGBA, f func(m *mask)) {
	m := newMask()
	f(m)
	paint(dst, m, c)
}

func layer() *image.RGBA { return image.NewRGBA(image.Rect(0, 0, W, H)) }

func over(dst *image.RGBA, src image.Image) {
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Over)
}

// glow = blurred copy (strength times) + crisp copy, like the PIL version.
func glow(dst *image.RGBA, c color.NRGBA, sigma float64, strength int, f func(m *mask)) {
	l := layer()
	m := newMask()
	f(m)
	paint(l, m, c)
	pad := int(sigma*3) + 2
	b := blurRegion(l, m.dirty.Inset(-pad), sigma)
	for i := 0; i < strength; i++ {
		over(dst, b)
	}
	over(dst, l)
}

// blurRegion blurs only rectangle r of src (everything else is empty anyway).
func blurRegion(src *image.RGBA, r image.Rectangle, sigma float64) *image.RGBA {
	r = r.Intersect(src.Bounds())
	sub := image.NewRGBA(r)
	draw.Draw(sub, r, src, r.Min, draw.Src)
	return blur(sub, sigma)
}

// blur approximates a gaussian with three box passes (premultiplied RGBA).
func blur(src *image.RGBA, sigma float64) *image.RGBA {
	r := int(math.Round(sigma))
	out := image.NewRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	if r < 1 {
		return out
	}
	tmp := make([]uint8, len(out.Pix))
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	for pass := 0; pass < 3; pass++ {
		boxH(out.Pix, tmp, w, h, r)
		boxV(tmp, out.Pix, w, h, r)
	}
	return out
}

func boxH(in, out []uint8, w, h, r int) {
	d := 2*r + 1
	for y := 0; y < h; y++ {
		row := y * w * 4
		for ch := 0; ch < 4; ch++ {
			s := 0
			for i := -r; i <= r; i++ {
				s += int(in[row+clamp(i, w)*4+ch])
			}
			for x := 0; x < w; x++ {
				out[row+x*4+ch] = uint8(s / d)
				s += int(in[row+clamp(x+r+1, w)*4+ch]) - int(in[row+clamp(x-r, w)*4+ch])
			}
		}
	}
}

func boxV(in, out []uint8, w, h, r int) {
	d := 2*r + 1
	for x := 0; x < w; x++ {
		for ch := 0; ch < 4; ch++ {
			c := x*4 + ch
			s := 0
			for i := -r; i <= r; i++ {
				s += int(in[clamp(i, h)*w*4+c])
			}
			for y := 0; y < h; y++ {
				out[y*w*4+c] = uint8(s / d)
				s += int(in[clamp(y+r+1, h)*w*4+c]) - int(in[clamp(y-r, h)*w*4+c])
			}
		}
	}
}

func clamp(v, n int) int {
	if v < 0 {
		return 0
	}
	if v >= n {
		return n - 1
	}
	return v
}

// ---------------------------------------------------------------- text

// text draws s with a PIL-like anchor: l/m/r horizontally, vertical middle.
func text(dst draw.Image, s string, f font.Face, x, y float64, c color.NRGBA, anchor string) {
	w := font.MeasureString(f, s)
	m := f.Metrics()
	bx := fixed.Int26_6(x * 64)
	switch anchor[0] {
	case 'm':
		bx -= w / 2
	case 'r':
		bx -= w
	}
	by := fixed.Int26_6(y*64) + (m.Ascent-m.Descent)/2
	d := font.Drawer{Dst: dst, Src: &image.Uniform{c}, Face: f, Dot: fixed.Point26_6{X: bx, Y: by}}
	d.DrawString(s)
}

func textW(f font.Face, s string) float64 { return float64(font.MeasureString(f, s)) / 64 }
