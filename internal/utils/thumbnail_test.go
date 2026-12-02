package utils

import "testing"

func TestYouTubeCoverUsesSongNotBotBanner(t *testing.T) {
	song := &PlayerCache{URL: "https://www.youtube.com/watch?v=Umqb9KENgmk", Thumbnail: "https://example.com/kavya-banner.jpg"}
	if got := SongThumbnailURL(song); got != "https://i.ytimg.com/vi/Umqb9KENgmk/hqdefault.jpg" {
		t.Fatalf("wrong song cover: %s", got)
	}
}

func TestYouTubeIDFromSupportedLinks(t *testing.T) {
	for _, link := range []string{"https://youtu.be/Umqb9KENgmk?t=3", "https://music.youtube.com/watch?v=Umqb9KENgmk", "https://youtube.com/shorts/Umqb9KENgmk", "https://youtube.com/embed/Umqb9KENgmk", "https://youtube.com/live/Umqb9KENgmk"} {
		if got := SongYouTubeID(&PlayerCache{URL: link}); got != "Umqb9KENgmk" {
			t.Fatalf("%s: %s", link, got)
		}
	}
}

func TestYouTubeCoverFromTrackIDWhenThumbnailMissing(t *testing.T) {
	song := &PlayerCache{TrackID: "Umqb9KENgmk", Platform: YouTube}
	if got := SongThumbnailURL(song); got != "https://i.ytimg.com/vi/Umqb9KENgmk/hqdefault.jpg" {
		t.Fatal(got)
	}
}

func TestOtherPlatformsKeepTheirCover(t *testing.T) {
	song := &PlayerCache{TrackID: "Umqb9KENgmk", Platform: SoundCloud, Thumbnail: "https://example.com/album.jpg"}
	if got := SongThumbnailURL(song); got != song.Thumbnail {
		t.Fatal(got)
	}
	if SongThumbnailURL(nil) != "" {
		t.Fatal("nil song must have no cover")
	}
}
