package thumb

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"istkharmusic/internal/utils"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stubYouTube(t *testing.T, maxresMissing bool) *[]string {
	t.Helper()
	requests := []string{}
	old := client
	client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.String())
		width, height := 1280, 720
		if maxresMissing && r.URL.Path == "/vi/Umqb9KENgmk/maxresdefault.jpg" {
			width, height = 120, 90
		}
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{190, 80, 45, 255}}, image.Point{}, draw.Src)
		var b bytes.Buffer
		if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(b.Bytes())), Header: make(http.Header)}, nil
	})}
	t.Cleanup(func() { client = old })
	return &requests
}

func TestCoverFetchUsesHighResolutionYouTubeNotBranding(t *testing.T) {
	requests := stubYouTube(t, false)
	img := FetchSongCover(&utils.PlayerCache{URL: "https://youtu.be/Umqb9KENgmk", Thumbnail: "https://example.com/bot-banner.jpg"})
	if img == nil || img.Bounds().Dx() != 1280 {
		t.Fatal("missing HD song cover")
	}
	if len(*requests) != 1 || (*requests)[0] != "https://i.ytimg.com/vi/Umqb9KENgmk/maxresdefault.jpg" {
		t.Fatalf("unexpected requests: %v", *requests)
	}
}

func TestCoverFetchRejectsMissingYouTubePlaceholder(t *testing.T) {
	requests := stubYouTube(t, true)
	img := FetchSongCover(&utils.PlayerCache{TrackID: "Umqb9KENgmk", Platform: utils.YouTube})
	if img == nil || img.Bounds().Dx() != 1280 {
		t.Fatal("placeholder was used instead of song cover")
	}
	if len(*requests) != 2 || (*requests)[1] != "https://i.ytimg.com/vi/Umqb9KENgmk/sddefault.jpg" {
		t.Fatalf("unexpected fallback: %v", *requests)
	}
}

func TestGenerateSongCardWritesHDJPEG(t *testing.T) {
	stubYouTube(t, false)
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	song := &utils.PlayerCache{URL: "https://youtu.be/Umqb9KENgmk", TrackID: "cover-test", Name: "Tum Hi Ho", Thumbnail: "https://example.com/bot-banner.jpg", Duration: 262}
	name, err := Generate(song)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(Dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 1280 || img.Bounds().Dy() != 720 {
		t.Fatalf("wrong output dimensions: %v", img.Bounds())
	}
}
