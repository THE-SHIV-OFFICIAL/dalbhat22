package config

import (
	"os"
	"strings"
)

// DefaultStickers are sent at random while a song is playing.
// ➕ To add more: paste new sticker file IDs in this list,
// or set STICKER_IDS in .env (space / comma separated),
// or reply to a sticker with /addsticker (owner/devs, runtime).
var DefaultStickers = []string{
	"CAACAgQAAxkBAAEw6-FrEDn0lJ5iof03wJvMQ2r5djlbewAC0RsAApAN2VLbfKVr78DHqz0E",
	"CAACAgQAAxkBAAEw6-NrEDoqc_ph2sNUUyy0nEmGrGIAAe0AAqYTAAK9jHlQ6vzt6mbH8-c9BA",
	"CAACAgUAAxkBAAEw6-VrEDo_rZwucJHiacFJcsOk2_ZQWgACuhUAApwo0FTQyw1xArePLD0E",
	"CAACAgUAAxkBAAEw6-drEDpUOLWGmkL-D0ub7PBVUNf64gACWhUAAhf4cVX-LQfaVagZXT0E",
	"CAACAgUAAxkBAAEw6-lrEDptX6X2eT0SVfZfPtEgCP8FCQACRxIAAgmg8VT9WZIiOdlTJT0E",
	"CAACAgUAAxkBAAEw6-trEDqOzqH41RznWN_RkNqhv8GJvQACSxsAAqeZQFUNxetqn60zoD0E",
	"CAACAgQAAxkBAAEw6-1rEDqrgPhm2TOjdpSvlW_mOUdcZwACZhQAAtei2VJAyb9RqB_zbj0E",
	"CAACAgQAAxkBAAEw6-9rEDrCGQm8S3q_iarg_C_D-scR1wACwRIAAtV04FKrkAYdcphL9D0E",
	"CAACAgQAAxkBAAEw6_FrEDrT9pV8yKSr6R9rYmh_oaYYEgACsBYAAqzB4FIadMZAC3MaGD0E",
	"CAACAgQAAxkBAAEw6_NrEDrlz1QKwUluRA8kS_UYrlII3gACghkAAoqY2VKSTa6RwvOxoT0E",
}

var (
	// StickersEnabled turns the "sticker while playing" feature on/off (STICKERS_ON=false to disable).
	StickersEnabled = getEnvBool("STICKERS_ON", true)
	// StickerMinSec / StickerMaxSec: random interval between stickers (default 40–60s).
	StickerMinSec = getEnvInt64("STICKER_MIN_SEC", 40)
	StickerMaxSec = getEnvInt64("STICKER_MAX_SEC", 60)
)

func init() {
	if extra := os.Getenv("STICKER_IDS"); extra != "" {
		for _, id := range strings.FieldsFunc(extra, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
			if id = strings.TrimSpace(id); id != "" {
				DefaultStickers = append(DefaultStickers, id)
			}
		}
	}
}
