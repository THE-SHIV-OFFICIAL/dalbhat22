package utils

import (
	"fmt"
	"html"
	"strings"

	"istkharmusic/internal/config"

	"github.com/AshokShau/gotdbot"
)

// URLButton builds a URL inline button.
func URLButton(text, link string) gotdbot.InlineKeyboardButton {
	return url(text, link, gotdbot.ButtonStylePrimary{})
}

// CBButton builds a callback inline button with the given style.
func CBButton(text, data string, style gotdbot.ButtonStyle) gotdbot.InlineKeyboardButton {
	return cb(text, data, style)
}

// ProgressBar renders the Sanskriti-style bar: "00:03 ●————————— 04:06".
func ProgressBar(played, total int32) string {
	const size = 9
	pos := 0
	if total > 0 && played > 0 {
		pos = int(int64(played) * size / int64(total))
	}
	if pos < 0 {
		pos = 0
	}
	if pos > size {
		pos = size
	}
	if played < 0 {
		played = 0
	}
	return fmt.Sprintf("%s %s●%s %s", SecToMin(played), strings.Repeat("—", pos), strings.Repeat("—", size-pos), SecToMin(total))
}

// PanelButtons renders the main now-playing keyboard:
// progress / ▷ II ↻ ‣‣I ▢ / -15ˢ MORE 15ˢ+ / AUTOPLAY / CLOSE.
func PanelButtons(_ string, played, total int32, autoplay bool) *gotdbot.ReplyMarkupInlineKeyboard {
	apText := "♫ " + SC("autoplay") + " • OFF ❌"
	apStyle := gotdbot.ButtonStyle(gotdbot.ButtonStyleDanger{})
	if autoplay {
		apText = "♫ " + SC("autoplay") + " • ON ✅"
		apStyle = gotdbot.ButtonStyleSuccess{}
	}

	return &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{cb(ProgressBar(played, total), "play_progress", gotdbot.ButtonStyleSuccess{})},
			{
				cb("▷", "play_resume", gotdbot.ButtonStyleDanger{}),
				cb("II", "play_pause", gotdbot.ButtonStylePrimary{}),
				cb("↻", "play_replay", gotdbot.ButtonStyleDanger{}),
				cb("‣‣I", "play_skip", gotdbot.ButtonStyleSuccess{}),
				cb("▢", "play_stop", gotdbot.ButtonStylePrimary{}),
			},
			{
				cb("-15ˢ", "play_seek_back", gotdbot.ButtonStyleDanger{}),
				cb(SC("more"), "play_more", gotdbot.ButtonStylePrimary{}),
				cb("15ˢ+", "play_seek_fwd", gotdbot.ButtonStylePrimary{}),
			},
			{cb(apText, "play_autoplay", apStyle)},
			{CloseBtn},
		},
	}
}

// MorePanelButtons renders the MORE panel: full equalizer + sound controls.
func MorePanelButtons(preset string, volume int, muted bool) *gotdbot.ReplyMarkupInlineKeyboard {
	rows := [][]gotdbot.InlineKeyboardButton{
		{cb("🎛 "+SC("equalizer")+" • "+FindPreset(preset).Label, "play_eqinfo", gotdbot.ButtonStyleSuccess{})},
	}
	var row []gotdbot.InlineKeyboardButton
	for _, p := range EqPresets {
		label := p.Label
		style := gotdbot.ButtonStyle(gotdbot.ButtonStylePrimary{})
		if p.Key == FindPreset(preset).Key {
			label = "✅ " + label
			style = gotdbot.ButtonStyleSuccess{}
		}
		row = append(row, cb(label, "play_eq_"+p.Key, style))
		if len(row) == 3 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	muteState := "🔊"
	if muted {
		muteState = "🔇"
	}
	rows = append(rows,
		[]gotdbot.InlineKeyboardButton{cb(fmt.Sprintf("%s %s • %d%%", muteState, SC("volume"), volume), "play_volinfo", gotdbot.ButtonStyleSuccess{})},
		[]gotdbot.InlineKeyboardButton{
			cb("🔇 "+SC("mute"), "play_mute", gotdbot.ButtonStyleDanger{}),
			cb("🔊 "+SC("unmute"), "play_unmute", gotdbot.ButtonStyleSuccess{}),
		},
		[]gotdbot.InlineKeyboardButton{
			cb("🔉 "+SC("vol")+" -50", "play_vol_down", gotdbot.ButtonStyleDanger{}),
			cb("🔊 "+SC("vol")+" +50", "play_vol_up", gotdbot.ButtonStylePrimary{}),
		},
		[]gotdbot.InlineKeyboardButton{
			cb("🚀 "+SC("boost")+" +200", "play_vol_boost", gotdbot.ButtonStyleSuccess{}),
			cb("♻️ "+SC("reset"), "play_fx_reset", gotdbot.ButtonStyleDanger{}),
		},
		[]gotdbot.InlineKeyboardButton{cb("➕ "+SC("playlist"), "play_add_to_list", gotdbot.ButtonStylePrimary{})},
		[]gotdbot.InlineKeyboardButton{
			cb(SC("back")+" ⟲", "play_back", gotdbot.ButtonStylePrimary{}),
			CloseBtn,
		},
	)
	return &gotdbot.ReplyMarkupInlineKeyboard{Rows: rows}
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func formatDurationWords(sec int32) string {
	if sec <= 0 {
		return "0s"
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func formatRequester(user string) string {
	u := strings.TrimSpace(user)
	if u == "" || strings.EqualFold(u, AutoPlay) || strings.EqualFold(u, "autoplay") {
		return "Autoplay"
	}
	// Preserve HTML mention link (<a href="tg://user?id=...">Name</a>) if already formatted
	if strings.Contains(u, "<a ") && strings.Contains(u, "</a>") {
		return u
	}
	return html.EscapeString(u)
}

// PanelImage, when set (by package thumb), returns the generated player-card
// URL for a song; "" falls back to the actual song artwork before the banner.
var PanelImage func(song *PlayerCache) string

// NowPlayingHTML builds the compact double-blockquote now-playing panel.
func NowPlayingHTML(song *PlayerCache, status, extra string) string {
	title := html.EscapeString(shorten(song.Name, 36))
	if song.URL != "" {
		title = fmt.Sprintf("<a href='%s'>%s</a>", html.EscapeString(song.URL), title)
	}

	streamType := "🎵 " + SC("audio")
	if song.IsVideo {
		streamType = "🎬 " + SC("video")
	}

	header := status
	if strings.TrimSpace(header) == "" {
		header = SC("playback activated. | enjoy the music |")
	}

	var b strings.Builder
	img := ""
	if PanelImage != nil {
		img = PanelImage(song)
	}
	if img == "" {
		img = SongThumbnailURL(song)
	}
	if img == "" {
		img = config.ImgOr(config.PlayImg, "")
	}
	fmt.Fprintf(&b, `<img src="%s"/>`, html.EscapeString(img))
	fmt.Fprintf(&b, "<blockquote><b>%s</b></blockquote>", header)
	b.WriteString("<blockquote expandable>")
	fmt.Fprintf(&b, "▫️ <b>%s</b> : %s<br>", SC("melody"), title)
	fmt.Fprintf(&b, "▫️ <b>%s</b> : %s<br>", SC("length"), formatDurationWords(song.Duration))
	fmt.Fprintf(&b, "▫️ <b>%s</b> : %s<br>", SC("stream type"), streamType)
	fmt.Fprintf(&b, "▫️ <b>%s</b> : %s", SC("requested by"), formatRequester(song.User))
	if extra != "" {
		fmt.Fprintf(&b, "<br>✨ %s", html.EscapeString(extra))
	}
	b.WriteString("</blockquote>")
	return b.String()
}
