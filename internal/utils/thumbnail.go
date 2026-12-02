package utils

import (
	neturl "net/url"
	"regexp"
	"strings"
)

var youtubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// SongYouTubeID prefers the song link over an unrelated/default cover URL.
func SongYouTubeID(song *PlayerCache) string {
	if song == nil {
		return ""
	}
	if id := youtubeURLID(song.URL); id != "" {
		return id
	}
	if strings.EqualFold(song.Platform, YouTube) && youtubeID.MatchString(song.TrackID) {
		return song.TrackID
	}
	return youtubeURLID(song.Thumbnail)
}

func youtubeURLID(raw string) string {
	u, err := neturl.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	id := ""
	switch host {
	case "youtu.be", "www.youtu.be":
		if len(parts) > 0 {
			id = parts[0]
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		id = u.Query().Get("v")
		if id == "" && len(parts) >= 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live") {
			id = parts[1]
		}
	case "i.ytimg.com", "img.youtube.com":
		if len(parts) >= 2 && (parts[0] == "vi" || parts[0] == "vi_webp") {
			id = parts[1]
		}
	}
	if youtubeID.MatchString(id) {
		return id
	}
	return ""
}

// SongThumbnailURL also works without BASE_URL, avoiding the default bot banner.
func SongThumbnailURL(song *PlayerCache) string {
	if song == nil {
		return ""
	}
	if id := SongYouTubeID(song); id != "" {
		return "https://i.ytimg.com/vi/" + id + "/hqdefault.jpg"
	}
	return strings.TrimSpace(song.Thumbnail)
}
