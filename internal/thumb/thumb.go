// Package thumb renders the neon "glass" player card shown on every new song.
// Ported from the Python def_next_theme card: the accent colour changes on
// every new song and never repeats twice in a row.
package thumb

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	_ "golang.org/x/image/webp"

	"istkharmusic/internal/config"
	"istkharmusic/internal/utils"
)

// Dir is where finished cards are stored (served at BASE_URL/thumb/<file>).
const Dir = "cache/thumbs"

const maxFiles = 300

var (
	mu      sync.Mutex
	byTrack = map[string]string{} // track id -> file name (same card for one play)
	inFly   = map[string]*sync.WaitGroup{}
	client  = &http.Client{Timeout: 12 * time.Second}
	safeRe  = regexp.MustCompile(`[^a-zA-Z0-9_-]`)
)

// Init registers the card as the now-playing panel image.
func Init() {
	_ = os.MkdirAll(Dir, 0o755)
	utils.PanelImage = URLFor
}

// URLFor returns a public URL of the song's card, or "" if it can't be served.
func URLFor(song *utils.PlayerCache) string {
	if song == nil || config.BaseURL == "" || os.Getenv("THUMB_DISABLED") == "true" {
		return ""
	}
	name, err := Generate(song)
	if err != nil {
		slog.Warn("[thumb] generate failed", "error", err)
		return ""
	}
	return config.BaseURL + "/thumb/" + name
}

// Generate renders (once per play) the card and returns its file name in Dir.
func Generate(song *utils.PlayerCache) (string, error) {
	if song == nil {
		return "", fmt.Errorf("missing song")
	}
	key := song.TrackID
	if key == "" {
		key = song.URL + song.Name
	}
	mu.Lock()
	if n, ok := byTrack[key]; ok {
		if _, err := os.Stat(filepath.Join(Dir, n)); err == nil {
			mu.Unlock()
			return n, nil
		}
	}
	if wg, ok := inFly[key]; ok {
		mu.Unlock()
		wg.Wait()
		mu.Lock()
		n, ok := byTrack[key]
		mu.Unlock()
		if !ok {
			return "", fmt.Errorf("thumbnail not ready")
		}
		return n, nil
	}
	wg := &sync.WaitGroup{}
	wg.Add(1)
	inFly[key] = wg
	mu.Unlock()
	defer func() {
		mu.Lock()
		delete(inFly, key)
		mu.Unlock()
		wg.Done()
	}()

	cover := FetchSongCover(song)
	if cover == nil {
		return "", fmt.Errorf("song artwork unavailable; using direct song thumbnail")
	}
	idx := NextTheme()
	safe := safeRe.ReplaceAllString(key, "_")
	if len(safe) > 60 {
		safe = safe[:60]
	}
	if safe == "" {
		safe = "track"
	}
	name := fmt.Sprintf("%s_%s_%d.jpg", safe, Themes[idx].Name, time.Now().Unix()%100000)

	img := Render(Card{
		Cover:    cover,
		Title:    song.Name,
		Channel:  song.Channel,
		Views:    song.Views,
		Duration: durationText(song.Duration),
		Brand:    config.ThumbBrand,
		Footer:   config.ThumbFooter,
		Theme:    idx,
	})
	if err := os.MkdirAll(Dir, 0o755); err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(Dir, name), buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	mu.Lock()
	byTrack[key] = name
	mu.Unlock()
	go cleanup()
	return name, nil
}

func durationText(sec int32) string {
	if sec <= 0 {
		return "Live"
	}
	return utils.SecToMin(sec)
}

// FetchSongCover never uses the bot banner when a YouTube song ID is known.
func FetchSongCover(song *utils.PlayerCache) image.Image {
	if song == nil {
		return nil
	}
	if id := utils.SongYouTubeID(song); id != "" {
		return fetchYouTubeCover(id)
	}
	return FetchCover(song.Thumbnail)
}

// FetchCover is retained for standalone render callers.
func FetchCover(u string) image.Image {
	if id := utils.SongYouTubeID(&utils.PlayerCache{Thumbnail: u}); id != "" {
		return fetchYouTubeCover(id)
	}
	if img := download(u); img != nil && img.Bounds().Dx() > 130 {
		return img
	}
	return nil
}

func fetchYouTubeCover(id string) image.Image {
	// Reject YouTube's tiny missing-thumbnail placeholders and try lower sizes.
	for _, size := range []string{"maxresdefault", "sddefault", "hqdefault", "mqdefault"} {
		if img := download("https://i.ytimg.com/vi/" + id + "/" + size + ".jpg"); img != nil && img.Bounds().Dx() > 130 {
			return img
		}
	}
	return nil
}

func download(u string) image.Image {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 15<<20))
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return img
}

// cleanup keeps only the newest maxFiles cards.
func cleanup() {
	entries, err := os.ReadDir(Dir)
	if err != nil || len(entries) <= maxFiles {
		return
	}
	type f struct {
		name string
		t    time.Time
	}
	var list []f
	for _, e := range entries {
		if info, err := e.Info(); err == nil {
			list = append(list, f{e.Name(), info.ModTime()})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].t.Before(list[j].t) })
	for _, x := range list[:len(list)-maxFiles] {
		_ = os.Remove(filepath.Join(Dir, x.name))
	}
	mu.Lock()
	for k, n := range byTrack {
		if _, err := os.Stat(filepath.Join(Dir, n)); err != nil {
			delete(byTrack, k)
		}
	}
	mu.Unlock()
}
