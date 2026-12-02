package thumb

import (
	"image/jpeg"
	"os"
	"testing"
)

func TestNextThemeNeverRepeats(t *testing.T) {
	prev := NextTheme()
	for i := 0; i < 200; i++ {
		n := NextTheme()
		if n == prev {
			t.Fatalf("theme repeated twice in a row: %d", n)
		}
		prev = n
	}
}

func TestRenderSize(t *testing.T) {
	img := Render(Card{Title: "Tum Hi Ho (Full Song) 🎵", Channel: "T-Series", Views: "1.2B", Duration: "4:22", Brand: "RED WINE", Footer: "BETA BOT HUB", Theme: 4})
	if b := img.Bounds(); b.Dx() != W || b.Dy() != H {
		t.Fatalf("got %v", b)
	}
	if out := os.Getenv("THUMB_PREVIEW"); out != "" {
		f, _ := os.Create(out)
		defer f.Close()
		_ = jpeg.Encode(f, img, &jpeg.Options{Quality: 95})
	}
}

func TestFitTextTruncates(t *testing.T) {
	s, _ := fitText("A very very very long song title that cannot possibly fit in the panel width at all ever", "bold", 58, 300, 34)
	if []rune(s)[len([]rune(s))-1] != '…' {
		t.Fatalf("expected ellipsis, got %q", s)
	}
}
