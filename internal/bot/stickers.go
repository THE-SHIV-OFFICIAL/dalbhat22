package bot

import (
	"fmt"

	"istkharmusic/internal/calls"

	td "github.com/AshokShau/gotdbot"
)

// /addsticker — reply to a sticker (owner/devs) to add it to the "while playing" pool.
func addStickerHandler(c *td.Client, m *td.Message) error {
	var uid int64
	if s, ok := m.SenderId.(*td.MessageSenderUser); ok {
		uid = s.UserId
	}
	if !isDevID(uid) {
		return nil
	}
	if m.ReplyToMessageID() == 0 {
		_, err := m.ReplyText(c, "Reply to a sticker with /addsticker", nil)
		return err
	}
	r, err := getRepliedMessage(c, m)
	if err != nil {
		return err
	}
	st, ok := r.Content.(*td.MessageSticker)
	if !ok || st.Sticker == nil || st.Sticker.Sticker == nil || st.Sticker.Sticker.Remote == nil || st.Sticker.Sticker.Remote.Id == "" {
		_, err = m.ReplyText(c, "That is not a sticker.", nil)
		return err
	}
	id := st.Sticker.Sticker.Remote.Id
	calls.AddSticker(id)
	_, err = m.ReplyText(c, fmt.Sprintf("✅ Sticker added (total %d).\nTo keep it after restart, add this ID to STICKER_IDS:\n%s", calls.StickerCount(), id), nil)
	return err
}

// /stickers — show how many stickers are in the pool.
func stickersHandler(c *td.Client, m *td.Message) error {
	_, err := m.ReplyText(c, fmt.Sprintf("🎭 %d stickers in the pool. One is sent every 40–60s while a song plays.", calls.StickerCount()), nil)
	return err
}
