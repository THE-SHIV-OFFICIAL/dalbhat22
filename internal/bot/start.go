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
	"istkharmusic/internal/config"
	"istkharmusic/internal/db"
	"istkharmusic/internal/messaging"
	"istkharmusic/internal/utils"
	"runtime"
	"strings"
	"time"

	td "github.com/AshokShau/gotdbot"
)

func pingHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	start := time.Now()

	msg, err := m.ReplyText(c, utils.SC("pinging… please wait…"), nil)
	if err != nil {
		return err
	}

	latency := time.Since(start).Milliseconds()
	uptime := getFormattedDuration(time.Since(startTime))

	response := fmt.Sprintf(
		`<img src="%s"/><blockquote><b>🏓 %s</b><br>⚡ <b>%s:</b> <code>%d ms</code><br>⏱ <b>%s:</b> <code>%s</code><br>🧵 <b>%s:</b> <code>%d</code></blockquote>`,
		config.ImgOr(config.PingImg, ""),
		utils.SC("pong! system status"),
		utils.SC("latency"), latency,
		utils.SC("uptime"), uptime,
		utils.SC("go routines"), runtime.NumGoroutine(),
	)

	rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: response}}
	if _, err = m.ReplyRichMessage(c, rich, nil); err != nil {
		plain := fmt.Sprintf("<b>📊 %s</b>\n\n<b>%s:</b> <code>%d ms</code>\n<b>%s:</b> <code>%s</code>",
			utils.SC("system status"), utils.SC("latency"), latency, utils.SC("uptime"), uptime)
		_, err = msg.EditText(c, plain, &td.EditMessageTextOpts{ParseMode: "HTML"})
		return err
	}
	_ = msg.Delete(c, &td.DeleteMessagesOpts{Revoke: true})
	return nil
}

// startLines returns the stylish bold start-panel lines (plain text, not escaped).
func startLines(name string) (string, []string) {
	head := "✦ " + utils.Bold("Hey "+name+",") + " ✦"
	body := []string{
		"🎧 " + utils.Bold("Welcome to "+config.BotName),
		"⚡ " + utils.Bold("A Powerful & High-Speed TG Music Bot"),
		"✧ " + utils.Bold("Smooth • Stable • Lag-Free Streaming"),
		"✧ " + utils.Bold("Full DJ Equalizer • 8D • 16D • Bass Boost"),
		"✧ " + utils.Bold("Crystal Clear HQ Audio + Volume Boost"),
		"•───────────────────•",
		"📖 " + utils.Bold("Tap Help to view all commands"),
	}
	return head, body
}

func renderStart(head string, body []string, cursor bool) string {
	esc := make([]string, len(body))
	for i, l := range body {
		esc[i] = html.EscapeString(l)
	}
	cur := ""
	if cursor {
		cur = " ▌"
	}
	bodyHTML := strings.Join(esc, "<br>")
	if len(body) == 0 {
		return fmt.Sprintf(`<img src="%s"/><blockquote><b>%s%s</b></blockquote>`, config.Img(""), html.EscapeString(head), cur)
	}
	return fmt.Sprintf(`<img src="%s"/><blockquote><b>%s</b></blockquote><blockquote expandable><b>%s%s</b></blockquote>`,
		config.Img(""), html.EscapeString(head), bodyHTML, cur)
}

// startText builds the final (fully typed) start message.
func startText(name string) string {
	h, b := startLines(name)
	return renderStart(h, b, false)
}

// typeStart animates the start panel like live typing, then leaves the final text.
func typeStart(c *td.Client, chatID, msgID int64, name string, markup td.ReplyMarkup) {
	head, body := startLines(name)
	edit := func(text string) {
		rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: text}}
		_, _ = c.EditRichMessage(chatID, msgID, rich, &td.EditRichMessageOpts{ReplyMarkup: markup})
		time.Sleep(450 * time.Millisecond)
	}
	hr := []rune(head)
	for _, cut := range []int{len(hr) / 3, 2 * len(hr) / 3} {
		edit(renderStart(string(hr[:cut]), nil, true))
	}
	edit(renderStart(head, nil, true))
	for i := 1; i <= len(body); i++ {
		line := []rune(body[i-1])
		if len(line) > 12 { // type long lines in two steps
			partial := append(append([]string{}, body[:i-1]...), string(line[:len(line)/2]))
			edit(renderStart(head, partial, true))
		}
		edit(renderStart(head, body[:i], i < len(body)))
	}
}

// logStart posts a notice to the logger group when someone starts the bot.
func logStart(c *td.Client, m *td.Message) {
	if config.LoggerId == 0 || !db.Instance.GetLoggerStatus() {
		return
	}

	var userID int64
	if sender, ok := m.SenderId.(*td.MessageSenderUser); ok {
		userID = sender.UserId
	}

	username := "none"
	if user, err := c.GetUser(userID); err == nil && user != nil && user.Usernames != nil && user.Usernames.EditableUsername != "" {
		username = "@" + user.Usernames.EditableUsername
	}

	where := "private chat"
	if !m.IsPrivate() {
		where = "group"
	}

	text := fmt.Sprintf(
		"<blockquote><b>✧ %s</b></blockquote>\n<blockquote expandable>👤 <b>%s:</b> %s\n🆔 <b>%s:</b> <code>%d</code>\n🔗 <b>%s:</b> %s\n📍 <b>%s:</b> %s\n🆔 <b>%s:</b> <code>%d</code></blockquote>",
		utils.SC("someone started the bot"),
		utils.SC("user"), html.EscapeString(firstName(c, m)),
		utils.SC("user id"), userID,
		utils.SC("username"), html.EscapeString(username),
		utils.SC("where"), utils.SC(where),
		utils.SC("chat id"), m.ChatId,
	)
	if _, err := c.SendMessage(config.LoggerId, text, &td.SendMessageOpts{ParseMode: "HTML"}); err != nil {
		c.Logger.Warn("start log failed", "error", err)
	}
}

func startHandler(c *td.Client, m *td.Message) error {
	chatID := m.ChatId
	go storeChatToDB(chatID)
	go logStart(c, m)

	deleteCmd(c, m)

	if m.IsPrivate() {
		// Deep link from groups: t.me/<bot>?start=help
		if Args(m) == "help" {
			return sendHelpHome(c, m)
		}
		name := firstName(c, m)
		markup := utils.AddMeMarkup(c.Me().Usernames.EditableUsername)
		head, _ := startLines(name)
		first := renderStart(string([]rune(head)[:2]), nil, true)
		rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: first}}
		sent, err := m.ReplyRichMessage(c, rich, &td.SendMessageOpts{ReplyMarkup: markup})
		if err != nil {
			return err
		}
		go typeStart(c, sent.ChatId, sent.Id, name, markup)
		return nil
	}

	uptime := getFormattedDuration(time.Since(startTime))
	htmlText := fmt.Sprintf(`<img src="%s"/><blockquote><b>🎵 %s %s</b><br>⏱ <b>%s:</b> <code>%s</code></blockquote>`,
		config.Img(""), utils.SC(config.BotName), utils.SC("is ready!"), utils.SC("uptime"), uptime)

	rich := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: htmlText}}
	_, err := m.ReplyRichMessage(c, rich, &td.SendMessageOpts{ReplyMarkup: utils.SupportKeyboard()})
	return err
}

// sendWelcome posts the "thanks for adding" panel with the welcome image when the bot joins a group.
func sendWelcome(c *td.Client, chatID, actorID int64) {
	adder := "Unknown"
	if actorID > 0 {
		if u, err := c.GetUser(actorID); err == nil && u != nil {
			adder = u.FirstName
		}
	}
	title := "this group"
	if ch, err := c.GetChat(chatID); err == nil && ch != nil {
		title = ch.Title
	}
	botUser := c.Me().Usernames.EditableUsername

	text := fmt.Sprintf(`<img src="%s"/><blockquote><b>✧ %s @%s</b></blockquote><blockquote expandable>✧ <b>%s:</b> %s<br>✧ <b>%s:</b> %s<br>✧ <b>%s:</b> <code>%d</code><br>•───────────────────•<br>✧ %s<br>✧ %s<br>✧ <b>/play</b> [%s] — %s</blockquote>`,
		config.ImgOr(config.WelcomeImg, ""),
		utils.SC("thanks for adding"), botUser,
		utils.SC("added by"), html.EscapeString(adder),
		utils.SC("group"), html.EscapeString(title),
		utils.SC("chat id"), chatID,
		utils.SC("i can play music in this group voice chat."),
		utils.SC("to change language, send /lang."),
		utils.SC("song name"), utils.SC("play a song"))

	if _, err := messaging.SendRich(c, chatID, text, utils.SupportKeyboard()); err != nil {
		c.Logger.Warn("welcome rich message failed, sending plain text", "chat_id", chatID, "error", err)
		plain := fmt.Sprintf("🎵 %s @%s\n\n%s: %s\n%s: %s\n%s: %d\n\n/play [song name] - %s",
			utils.SC("thanks for adding"), botUser,
			utils.SC("added by"), adder,
			utils.SC("group"), title,
			utils.SC("chat id"), chatID,
			utils.SC("play a song"))
		_, _ = c.SendMessage(chatID, plain, &td.SendMessageOpts{ReplyMarkup: utils.SupportKeyboard()})
	}
}
