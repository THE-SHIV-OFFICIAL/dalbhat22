/*
  * IstkharMusic - Telegram Music Bot (by TEAM-ISTKHAR)
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/TEAM-ISTKHAR/IstkharMusic
*/

package bot

import (
	"fmt"
	"html"
	"strings"

	"istkharmusic/internal/utils"

	td "github.com/AshokShau/gotdbot"
)

type helpCat struct {
	Title   string
	Content string
}

// kavyaSection renders one help page in the Kavya style: an underlined title
// and an expandable quote with one "➻ /command : description" line per command.
func kavyaSection(title, intro string, rows ...[2]string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "⦿ <b><u>%s :</u></b>\n\n<blockquote expandable>", utils.SC(title))
	if intro != "" {
		sb.WriteString(html.EscapeString(intro) + "\n\n")
	}
	for _, r := range rows {
		fmt.Fprintf(&sb, "➻ <code>%s</code> : %s\n", html.EscapeString(r[0]), html.EscapeString(utils.SC(r[1])))
	}
	sb.WriteString("</blockquote>")
	return sb.String()
}

// helpHomeHTML is the top page of the help menu.
func helpHomeHTML() string {
	return "<blockquote><b>🔮 " + utils.SC("explore the complete command index below") + "</b></blockquote>" +
		"\n\n<blockquote><b>• " + utils.SC("execute all commands using standard prefix") + " ➜</b> <code>/</code></blockquote>"
}

// sendHelpHome posts the help menu as a rich message.
func sendHelpHome(c *td.Client, m *td.Message) error {
	rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: helpHomeHTML()}}
	_, err := m.ReplyRichMessage(c, rich, &td.SendMessageOpts{ReplyMarkup: utils.HelpMenuKeyboard()})
	return err
}

// helpCommandHandler handles /help. In private it opens the menu; in groups it
// points the user to the bot's private chat.
func helpCommandHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	if m.IsPrivate() {
		return sendHelpHome(c, m)
	}

	link := fmt.Sprintf("https://t.me/%s?start=help", c.Me().Usernames.EditableUsername)
	markup := &td.ReplyMarkupInlineKeyboard{
		Rows: [][]td.InlineKeyboardButton{{utils.URLButton("Help & Commands", link)}},
	}
	_, err := m.ReplyText(c, utils.SC("tap below to open the help menu in private."), &td.SendMessageOpts{ReplyMarkup: markup})
	return err
}

func getHelpCategories() map[string]helpCat {
	return map[string]helpCat{
		"help_admin": {"Admin", kavyaSection("Admin commands", "Playback controls for chat admins and authorized users.",
			[2]string{"/skip", "skip the current track."},
			[2]string{"/pause  /resume", "pause or resume playback."},
			[2]string{"/mute  /unmute", "mute or unmute the assistant."},
			[2]string{"/seek [sec]", "jump forward in the track."},
			[2]string{"/remove [n]", "remove a track from the queue."},
			[2]string{"/end  /stop", "stop playback and clear the queue."},
			[2]string{"/queue", "show the current queue."},
			[2]string{"/reload", "refresh the admin cache."},
			[2]string{"/settings", "play mode, admin mode, auto-delete, silent mode, language."},
			[2]string{"/join  /link", "make the assistant join this chat."},
		)},
		"help_auth": {"Auth", kavyaSection("Auth users", "Authorized users can use admin commands without admin rights.",
			[2]string{"/auth [reply|id]", "add a user to the auth list."},
			[2]string{"/rmauth [reply|id]", "remove a user from the auth list."},
			[2]string{"/authlist", "show the auth list of this chat."},
		)},
		"help_blacklist": {"Blacklist", kavyaSection("Blacklist", "Bot owner and devs only.",
			[2]string{"/blacklist [id]", "block a chat (negative id) or a user (positive id)."},
			[2]string{"/unblacklist [id]", "remove a chat or user from the blacklist."},
		)},
		"help_language": {"Language", kavyaSection("Language", "",
			[2]string{"/lang", "open settings to change the chat language."},
			[2]string{"/settings", "all chat settings including language."},
		)},
		"help_ping": {"Ping", kavyaSection("Ping & start", "",
			[2]string{"/ping", "show latency, uptime and system info."},
			[2]string{"/start", "start the bot."},
			[2]string{"/help", "open the help menu."},
		)},
		"help_play": {"Play", kavyaSection("Play commands", "Supports YouTube, Spotify, SoundCloud, Apple Music and direct links.",
			[2]string{"/play [song|link]", "play audio in the voice chat."},
			[2]string{"/vplay [song|link]", "play video in the voice chat."},
			[2]string{"/fplay  /fvplay", "force play, skipping the queue."},
			[2]string{"/mix [song]", "queue a mix of related songs."},
			[2]string{"/splay  /sskip ...", "s-prefix runs a command silently."},
		)},
		"help_stats": {"Stats", kavyaSection("Stats", "Bot owner and devs only.",
			[2]string{"/stats", "bot statistics (chats and users)."},
			[2]string{"/bdata", "today's and last 24h groups added / removed, totals."},
			[2]string{"/vc", "active voice chat status (audio, video, stuck)."},
			[2]string{"/av", "list active voice chats."},
		)},
		"help_sudoers": {"Sudo", kavyaSection("Sudo users", "Bot owner and devs only.",
			[2]string{"/broadcast", "reply to a message to broadcast it (-chat -user -copy)."},
			[2]string{"/stop_gcast", "stop a running broadcast."},
			[2]string{"/selfpromo run", "send the promo post to all groups now (also daily at 7 AM IST)."},
			[2]string{"/logger", "toggle the play logger."},
			[2]string{"/clearass  /leaveall", "assistant maintenance."},
		)},
		"help_autoplay": {"Autoplay", kavyaSection("Autoplay", "Keeps music going with recommended tracks. When the queue ends and autoplay is off, the VC is closed.",
			[2]string{"/autoplay", "toggle autoplay (also in the player's More panel)."},
		)},
		"help_vclogger": {"VC Logger", kavyaSection("VC logger", "Announces who joins or leaves the voice chat (auto-deletes after 7s).",
			[2]string{"/vclogger on|off", "enable or disable the VC logger (admins)."},
		)},
		"help_loop": {"Loop", kavyaSection("Loop", "",
			[2]string{"/loop [0-10]", "repeat the current track N times (0 to disable)."},
		)},
		"help_playlist": {"Playlist", kavyaSection("Playlist", "Personal playlists. Use ➕ Playlist on the player to save the current track.",
			[2]string{"/createplaylist", "create a playlist."},
			[2]string{"/deleteplaylist", "delete a playlist."},
			[2]string{"/addtoplaylist", "add a track."},
			[2]string{"/removefromplaylist", "remove a track."},
			[2]string{"/playlistinfo", "playlist details."},
			[2]string{"/myplaylists", "list your playlists."},
		)},
		"help_restrictor": {"Restrictor", kavyaSection("Restrictor", "Keeps your chat clean. Admins, auth users and approved users are never touched. Make me admin with delete rights.",
			[2]string{"/linkremove on|off", "delete messages that contain links (alias /antilink)."},
			[2]string{"/bioremove on|off", "delete messages from users who have a link in their bio (alias /antibio)."},
		)},
		"help_approve": {"Approve", kavyaSection("Approve", "Approved users are exempt from the link and bio remover.",
			[2]string{"/approve [reply|id]", "approve a user."},
			[2]string{"/unapprove [reply|id]", "remove approval."},
			[2]string{"/approved", "list approved users."},
		)},
	}
}

func helpCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		user = &td.User{FirstName: "User", Id: cb.SenderUserId}
	}

	edit := func(text string, markup *td.ReplyMarkupInlineKeyboard) {
		rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: text}}
		_, _ = c.EditRichMessage(cb.ChatId, cb.MessageId, rich, &td.EditRichMessageOpts{ReplyMarkup: markup})
	}

	if strings.Contains(data, "help_all") {
		_ = cb.Answer(c, "Opening help menu...", nil)
		edit(helpHomeHTML(), utils.HelpMenuKeyboard())
		return nil
	}

	if strings.Contains(data, "help_back") {
		_ = cb.Answer(c, "Returning to main menu...", nil)
		edit(startText(user.FirstName), utils.AddMeMarkup(c.Me().Usernames.EditableUsername))
		return nil
	}

	if category, ok := getHelpCategories()[data]; ok {
		_ = cb.Answer(c, category.Title, nil)
		edit(category.Content, utils.BackHelpMenuKeyboard())
		return nil
	}

	_ = cb.Answer(c, "Unknown help category.", &td.CallbackAnswerOpts{ShowAlert: true})
	return nil
}
