package thumb

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand"
	"os"
	"regexp"
	"strings"
	"sync"
	"unicode"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
)

// W, H: card size (HD 16:9).
const W, H = 1280, 720

type theme struct {
	Name   string
	C1, C2 rgb
}

// Themes rotate on every new song (never the same colour twice in a row).
var Themes = []theme{
	{"blood_red", rgb{255, 45, 55}, rgb{255, 125, 95}},
	{"fiery_orange", rgb{255, 115, 25}, rgb{255, 195, 70}},
	{"yellow", rgb{255, 215, 40}, rgb{255, 250, 150}},
	{"cyber_green", rgb{35, 255, 130}, rgb{200, 255, 90}},
	{"sapphire_blue", rgb{45, 150, 255}, rgb{70, 245, 255}},
	{"amethyst_purple", rgb{175, 85, 255}, rgb{235, 130, 255}},
	{"pink", rgb{255, 65, 155}, rgb{255, 145, 205}},
}

var (
	themeMu   sync.Mutex
	lastTheme = -1
)

// NextTheme returns a theme index different from the previous one.
func NextTheme() int {
	themeMu.Lock()
	defer themeMu.Unlock()
	for {
		i := rand.Intn(len(Themes))
		if i != lastTheme {
			lastTheme = i
			return i
		}
	}
}

// ---------------------------------------------------------------- fonts

var (
	fontOnce  sync.Once
	boldFont  *opentype.Font
	mediumFnt *opentype.Font
	faceMu    sync.Mutex
	faceCache = map[string]font.Face{}
)

func loadFonts() {
	fontOnce.Do(func() {
		boldFont, _ = opentype.Parse(gobold.TTF)
		mediumFnt, _ = opentype.Parse(gomedium.TTF)
		// Optional custom fonts: assets/fonts/bold.ttf and assets/fonts/semibold.ttf
		if b, err := os.ReadFile("assets/fonts/bold.ttf"); err == nil {
			if f, err := opentype.Parse(b); err == nil {
				boldFont = f
			}
		}
		if b, err := os.ReadFile("assets/fonts/semibold.ttf"); err == nil {
			if f, err := opentype.Parse(b); err == nil {
				mediumFnt = f
			}
		}
	})
}

func face(name string, size float64) font.Face {
	loadFonts()
	key := fmt.Sprintf("%s:%.0f", name, size)
	faceMu.Lock()
	defer faceMu.Unlock()
	if f, ok := faceCache[key]; ok {
		return f
	}
	src := mediumFnt
	if name == "bold" {
		src = boldFont
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	faceCache[key] = f
	return f
}

var spaces = regexp.MustCompile(`\s+`)

// cleanText removes emoji and any glyph the font cannot draw.
func cleanText(raw, fallback string) string {
	f := face("bold", 20)
	var b strings.Builder
	for _, r := range raw {
		if r > 0xFFFF || unicode.Is(unicode.So, r) {
			continue
		}
		if _, ok := f.GlyphAdvance(r); !ok && !unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	t := strings.TrimSpace(spaces.ReplaceAllString(b.String(), " "))
	t = strings.Trim(t, "-|·•:() ")
	if t == "" {
		return fallback
	}
	return t
}

// fitText shrinks the font until the text fits, then truncates with "…".
func fitText(s, name string, size, maxW, minSize float64) (string, font.Face) {
	for size > minSize {
		f := face(name, size)
		if textW(f, s) <= maxW {
			return s, f
		}
		size -= 2
	}
	f := face(name, minSize)
	if textW(f, s) > maxW {
		r := []rune(s)
		for len(r) > 3 && textW(f, string(r)+"…") > maxW {
			r = r[:len(r)-1]
		}
		s = strings.TrimSpace(string(r)) + "…"
	}
	return s, f
}

// ---------------------------------------------------------------- images

func fitImage(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	scale := math.Max(float64(w)/sw, float64(h)/sh)
	cw, ch := float64(w)/scale, float64(h)/scale
	x0 := b.Min.X + int((sw-cw)/2)
	y0 := b.Min.Y + int((sh-ch)/2)
	crop := image.Rect(x0, y0, x0+int(cw), y0+int(ch))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Src, nil)
	return dst
}

// Card holds what the player card shows.
type Card struct {
	Cover    image.Image
	Title    string
	Channel  string
	Views    string
	Duration string
	Brand    string
	Footer   string
	Theme    int
}

// Render draws the neon glass player card (1280x720).
func Render(cd Card) *image.RGBA {
	th := Themes[((cd.Theme%len(Themes))+len(Themes))%len(Themes)]
	c1, c2 := th.C1, th.C2
	cover := cd.Cover
	if cover == nil {
		u := image.NewRGBA(image.Rect(0, 0, 640, 360))
		draw.Draw(u, u.Bounds(), &image.Uniform{color.RGBA{30, 30, 40, 255}}, image.Point{}, draw.Src)
		cover = u
	}
	white := color.NRGBA{240, 244, 248, 255}
	soft := color.NRGBA{235, 240, 245, 255}

	// background: blurred cover, darkened, tinted
	small := blur(fitImage(cover, W/8, H/8), 3)
	canvas := image.NewRGBA(image.Rect(0, 0, W, H))
	xdraw.CatmullRom.Scale(canvas, canvas.Bounds(), small, small.Bounds(), draw.Src, nil)
	for i := 0; i < len(canvas.Pix); i += 4 {
		canvas.Pix[i] = uint8(float64(canvas.Pix[i])*0.18 + 4*0.82)
		canvas.Pix[i+1] = uint8(float64(canvas.Pix[i+1])*0.18 + 6*0.82)
		canvas.Pix[i+2] = uint8(float64(canvas.Pix[i+2])*0.18 + 10*0.82)
		canvas.Pix[i+3] = 255
	}
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{c1.A(26)}, image.Point{}, draw.Over)

	// outer neon frame
	glow(canvas, c1.A(230), 12, 2, func(m *mask) { m.rrectRing(18, 18, W-18, H-18, 42, 4) })
	shape(canvas, c2.A(60), func(m *mask) { m.rrectRing(26, 26, W-26, H-26, 36, 1) })

	// logo + bot name
	glow(canvas, c1.A(255), 8, 1, func(m *mask) { m.ellipse(58, 44, 98, 84) })
	shape(canvas, mix(c1, rgb{}, 0.7).A(255), func(m *mask) { m.ellipse(66, 52, 90, 76) })
	shape(canvas, color.NRGBA{255, 255, 255, 255}, func(m *mask) { m.fill([]pt{{74, 58}, {84, 64}, {74, 70}}) })
	name := strings.ToUpper(cleanText(cd.Brand, "MUSIC"))
	if r := []rune(name); len(r) > 22 {
		name = string(r[:22])
	}
	fl := face("bold", 30)
	x := 116.0
	for _, ch := range name {
		s := string(ch)
		text(canvas, s, fl, x, 64, color.NRGBA{245, 248, 250, 255}, "lm")
		x += textW(fl, s) + 4
	}

	// HQ audio pill
	pill(canvas, 900, 44, 1226, 86, c1)
	for i, hh := range []float64{8, 14, 10} {
		xx := 926 + float64(i)*7
		shape(canvas, c1.A(255), func(m *mask) { m.fill([]pt{{xx, 76 - hh}, {xx + 4, 76 - hh}, {xx + 4, 76}, {xx, 76}}) })
	}
	text(canvas, "HIGH QUALITY AUDIO", face("semibold", 17), 960, 65, color.NRGBA{225, 230, 235, 255}, "lm")

	// album cover
	const cx0, cy0, cs = 84.0, 122.0, 372
	glow(canvas, c1.A(230), 9, 1, func(m *mask) { m.rrectRing(cx0-4, cy0-4, cx0+cs+4, cy0+cs+4, 42, 4) })
	sq := fitImage(cover, cs, cs)
	cm := newMask()
	cm.rrect(cx0, cy0, cx0+cs, cy0+cs, 38)
	draw.DrawMask(canvas, cm.dirty, sq, image.Point{cm.dirty.Min.X - int(cx0), cm.dirty.Min.Y - int(cy0)}, cm.a, cm.dirty.Min, draw.Over)
	shape(canvas, c1.A(255), func(m *mask) { m.rrectRing(cx0-4, cy0-4, cx0+cs+4, cy0+cs+4, 42, 3) })
	bl := 34.0
	for _, k := range [][4]float64{{cx0 - 22, cy0 - 22, 1, 1}, {cx0 + cs + 22, cy0 - 22, -1, 1}, {cx0 - 22, cy0 + cs + 22, 1, -1}, {cx0 + cs + 22, cy0 + cs + 22, -1, -1}} {
		bx, by, sx, sy := k[0], k[1], k[2], k[3]
		shape(canvas, c2.A(255), func(m *mask) { m.line([]pt{{bx, by + sy*bl}, {bx, by}, {bx + sx*bl, by}}, 3) })
	}
	pill(canvas, cx0+cs-112, cy0+cs-52, cx0+cs-18, cy0+cs-16, c1)
	text(canvas, "+ HQ", face("semibold", 17), cx0+cs-65, cy0+cs-34, soft, "mm")

	// info glass panel
	const px0, py0, px1, py1 = 500.0, 112.0, 1226.0, 520.0
	shape(canvas, color.NRGBA{0, 0, 0, 95}, func(m *mask) { m.rrect(px0, py0, px1, py1, 30) })
	shape(canvas, c1.A(80), func(m *mask) { m.rrectRing(px0, py0, px1, py1, 30, 2) })

	pill(canvas, 528, 134, 716, 172, c1)
	for i, hh := range []float64{8, 14, 10} {
		xx := 548 + float64(i)*6
		shape(canvas, c1.A(255), func(m *mask) { m.fill([]pt{{xx, 162 - hh}, {xx + 3, 162 - hh}, {xx + 3, 162}, {xx, 162}}) })
	}
	text(canvas, "NOW PLAYING", face("semibold", 17), 580, 153, color.NRGBA{230, 235, 240, 255}, "lm")

	title := cleanText(cd.Title, "Unknown Title")
	tt, tf := fitText(title, "bold", 58, px1-528-28, 34)
	text(canvas, tt, tf, 528, 214, color.NRGBA{255, 255, 255, 255}, "lm")
	for i := 0; i < 110; i++ {
		xx := 528 + float64(i)
		shape(canvas, mix(c1, c2, float64(i)/110).A(255), func(m *mask) { m.fill([]pt{{xx, 258}, {xx + 1, 258}, {xx + 1, 262}, {xx, 262}}) })
	}

	// channel / views / duration pills
	chName, chFace := fitText(cleanText(cd.Channel, "Unknown Artist"), "semibold", 18, 230, 14)
	fp := face("semibold", 18)
	type item struct {
		s string
		f font.Face
	}
	x = 528
	for _, it := range []item{{chName, chFace}, {orDash(cd.Views, "Unknown") + " views", fp}, {orDash(cd.Duration, "Live"), fp}} {
		tw := textW(it.f, it.s)
		pill(canvas, x, 284, x+tw+62, 322, c1)
		xx := x
		shape(canvas, c2.A(255), func(m *mask) { m.ellipse(xx+18, 297, xx+30, 309) })
		text(canvas, it.s, it.f, x+44, 303, soft, "lm")
		x += tw + 62 + 12
	}

	// waveform bars + ribbons
	const wx0, wx1, wmid = 528.0, 1200.0, 428.0
	hs := fnv.New64a()
	hs.Write([]byte(cd.Title + cd.Duration))
	rnd := rand.New(rand.NewSource(int64(hs.Sum64())))
	bars := layer()
	n := 78
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		env := 0.25 + 0.75*math.Pow(math.Sin(math.Pi*t), 1.2)
		hh := math.Max(6, (18+rnd.Float64()*58)*env)
		xx := wx0 + t*(wx1-wx0)
		shape(bars, mix(c1, c2, t).A(230), func(m *mask) { m.rrect(xx-3, wmid-hh, xx+3, wmid+hh, 3) })
	}
	over(canvas, blurRegion(bars, image.Rect(int(wx0)-30, int(wmid)-110, int(wx1)+30, int(wmid)+110), 7))
	over(canvas, bars)
	rib := layer()
	for k, w := range [][3]float64{{42, 0, 3}, {30, 1.3, 2}, {52, 2.4, 2}} {
		var p []pt
		for j := 0.0; j <= wx1-wx0; j += 4 {
			t := j / (wx1 - wx0)
			y := wmid + w[0]*math.Sin(2*math.Pi*1.6*t+w[1])*math.Pow(math.Sin(math.Pi*t), 0.8)
			p = append(p, pt{wx0 + j, y})
		}
		shape(rib, mix(c2, rgb{255, 255, 255}, 0.25*float64(k)).A(235), func(m *mask) { m.line(p, w[2]) })
	}
	over(canvas, blurRegion(rib, image.Rect(int(wx0)-30, int(wmid)-90, int(wx1)+30, int(wmid)+90), 5))
	over(canvas, rib)

	// progress bar
	const bx0, bx1, by = 84.0, 1196.0, 556.0
	shape(canvas, color.NRGBA{255, 255, 255, 45}, func(m *mask) { m.rrect(bx0, by-3, bx1, by+3, 3) })
	glow(canvas, c2.A(255), 7, 1, func(m *mask) { m.ellipse(bx0-10, by-10, bx0+10, by+10) })
	shape(canvas, color.NRGBA{255, 255, 255, 255}, func(m *mask) { m.ellipse(bx0-8, by-8, bx0+8, by+8) })
	ft := face("semibold", 20)
	text(canvas, "0:00", ft, bx0, by+24, soft, "lm")
	text(canvas, orDash(cd.Duration, "Live"), ft, bx1, by+24, soft, "rm")

	// controls
	const cy = 624.0
	type btn struct {
		x, r float64
		ic   func(m *mask, cx, cy, s float64)
	}
	for _, b := range []btn{
		{98, 20, iconHeart}, {160, 20, iconStop},
		{410, 26, iconShuffle}, {480, 26, func(m *mask, a, b, s float64) { iconNext(m, a, b, s, true) }},
		{550, 26, nil}, {730, 26, nil},
		{800, 26, func(m *mask, a, b, s float64) { iconNext(m, a, b, s, false) }}, {870, 26, iconLoop},
	} {
		circleBtn(canvas, b.x, cy, b.r, c1)
		col := white
		if b.r < 26 {
			col = c1.A(255)
		}
		switch b.x {
		case 550:
			iconSkip(canvas, b.x, cy, b.r*0.9, col, "10", false)
		case 730:
			iconSkip(canvas, b.x, cy, b.r*0.9, col, "30", true)
		default:
			bx, ic, s := b.x, b.ic, b.r*0.9
			shape(canvas, col, func(m *mask) { ic(m, bx, cy, s) })
		}
	}
	glow(canvas, c2.A(255), 12, 2, func(m *mask) { m.ring(640, cy, 46-2.5, 5) })
	for i := 34; i > 0; i-- {
		r := float64(i)
		shape(canvas, mix(c1, c2, 1-r/34).A(255), func(m *mask) { m.ellipse(640-r, cy-r, 640+r, cy+r) })
	}
	shape(canvas, color.NRGBA{255, 255, 255, 255}, func(m *mask) {
		s := 30.0
		m.fill([]pt{{645 - s*0.35, cy - s*0.5}, {645 + s*0.55, cy}, {645 - s*0.35, cy + s*0.5}})
	})

	// volume
	shape(canvas, white, func(m *mask) { iconVolume(m, 1050, cy, 20) })
	shape(canvas, color.NRGBA{255, 255, 255, 45}, func(m *mask) { m.rrect(1080, cy-3, 1200, cy+3, 3) })
	for i := 0; i < 80; i++ {
		xx := 1080 + float64(i)
		shape(canvas, mix(c1, c2, float64(i)/80).A(255), func(m *mask) { m.fill([]pt{{xx, cy - 3}, {xx + 1.2, cy - 3}, {xx + 1.2, cy + 3}, {xx, cy + 3}}) })
	}
	shape(canvas, color.NRGBA{255, 255, 255, 255}, func(m *mask) { m.ellipse(1152, cy-8, 1168, cy+8) })

	foot := cd.Footer
	text(canvas, strings.ToUpper(cleanText(foot, "")), face("semibold", 15), W/2, 693, c2.A(255), "mm")
	return canvas
}

func orDash(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return strings.TrimSpace(s)
}

func pill(dst *image.RGBA, x0, y0, x1, y1 float64, c rgb) {
	r := (y1 - y0) / 2
	shape(dst, color.NRGBA{0, 0, 0, 120}, func(m *mask) { m.rrect(x0, y0, x1, y1, r) })
	shape(dst, c.A(23), func(m *mask) { m.rrect(x0, y0, x1, y1, r) })
	shape(dst, c.A(190), func(m *mask) { m.rrectRing(x0+1, y0+1, x1-1, y1-1, r-1, 2) })
}

func circleBtn(dst *image.RGBA, cx, cy, r float64, c rgb) {
	glow(dst, c.A(200), 6, 1, func(m *mask) { m.ring(cx, cy, r-1, 2) })
	shape(dst, color.NRGBA{8, 12, 16, 255}, func(m *mask) { m.ellipse(cx-r+2, cy-r+2, cx+r-2, cy+r-2) })
}

// ---------------------------------------------------------------- icons

func iconNext(m *mask, cx, cy, s float64, prev bool) {
	k := 1.0
	if prev {
		k = -1
	}
	m.fill([]pt{{cx - k*s*0.45, cy - s*0.4}, {cx + k*s*0.25, cy}, {cx - k*s*0.45, cy + s*0.4}})
	bx := cx + k*s*0.3
	m.fill([]pt{{bx - 2, cy - s*0.4}, {bx + 2, cy - s*0.4}, {bx + 2, cy + s*0.4}, {bx - 2, cy + s*0.4}})
}

func iconStop(m *mask, cx, cy, s float64) {
	m.rrect(cx-s*0.4, cy-s*0.4, cx+s*0.4, cy+s*0.4, 3)
}

func iconHeart(m *mask, cx, cy, s float64) {
	r := s * 0.28
	m.ellipse(cx-s*0.5, cy-s*0.5, cx-s*0.5+2*r+2, cy-s*0.5+2*r+2)
	m.ellipse(cx+s*0.5-2*r-2, cy-s*0.5, cx+s*0.5, cy-s*0.5+2*r+2)
	m.fill([]pt{{cx - s*0.48, cy - s*0.12}, {cx + s*0.48, cy - s*0.12}, {cx, cy + s*0.5}})
}

func iconShuffle(m *mask, cx, cy, s float64) {
	m.line([]pt{{cx - s*0.5, cy - s*0.3}, {cx - s*0.1, cy - s*0.3}, {cx + s*0.1, cy + s*0.3}, {cx + s*0.35, cy + s*0.3}}, 3)
	m.line([]pt{{cx - s*0.5, cy + s*0.3}, {cx - s*0.1, cy + s*0.3}, {cx + s*0.1, cy - s*0.3}, {cx + s*0.35, cy - s*0.3}}, 3)
	for _, y := range []float64{-0.3, 0.3} {
		m.fill([]pt{{cx + s*0.32, cy + s*(y-0.15)}, {cx + s*0.55, cy + s*y}, {cx + s*0.32, cy + s*(y+0.15)}})
	}
}

func iconLoop(m *mask, cx, cy, s float64) {
	m.rrectRing(cx-s*0.5, cy-s*0.3, cx+s*0.5, cy+s*0.3, s*0.22, 3)
	m.fill([]pt{{cx + s*0.12, cy - s*0.48}, {cx + s*0.38, cy - s*0.3}, {cx + s*0.12, cy - s*0.12}})
}

func iconVolume(m *mask, cx, cy, s float64) {
	m.fill([]pt{{cx - s*0.5, cy - s*0.2}, {cx - s*0.2, cy - s*0.2}, {cx + s*0.1, cy - s*0.5}, {cx + s*0.1, cy + s*0.5}, {cx - s*0.2, cy + s*0.2}, {cx - s*0.5, cy + s*0.2}})
	m.arc(cx-s*0.1, cy-s*0.35, cx+s*0.5, cy+s*0.35, -50, 50, 2)
}

func iconSkip(dst *image.RGBA, cx, cy, s float64, col color.NRGBA, label string, fwd bool) {
	shape(dst, col, func(m *mask) {
		if fwd {
			m.arc(cx-s*0.45, cy-s*0.45, cx+s*0.45, cy+s*0.45, 40, 320, 3)
		} else {
			m.arc(cx-s*0.45, cy-s*0.45, cx+s*0.45, cy+s*0.45, 140, 400, 3)
		}
		k, ax := 1.0, cx+s*0.33
		if !fwd {
			k, ax = -1, cx-s*0.33
		}
		m.fill([]pt{{ax - k*s*0.18, cy - s*0.62}, {ax + k*s*0.12, cy - s*0.38}, {ax - k*s*0.2, cy - s*0.2}})
	})
	text(dst, label, face("semibold", math.Max(10, math.Floor(s*0.42))), cx, cy+1, col, "mm")
}
