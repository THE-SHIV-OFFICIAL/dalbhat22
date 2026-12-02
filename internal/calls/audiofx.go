package calls

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"istkharmusic/internal/cache"
	"istkharmusic/internal/config"
	"istkharmusic/internal/utils"

	td "github.com/AshokShau/gotdbot"
)

// ---------- equalizer / volume state (per chat) ----------

type fxState struct {
	Preset string
	Volume int
	Muted  bool
}

var (
	fxMu  sync.RWMutex
	fxMap = map[int64]*fxState{}
)

// GetFX returns the chat's equalizer preset, volume % and mute flag.
func GetFX(chatID int64) (string, int, bool) {
	fxMu.RLock()
	defer fxMu.RUnlock()
	if s, ok := fxMap[chatID]; ok {
		return s.Preset, s.Volume, s.Muted
	}
	return "normal", utils.DefaultVolume, false
}

func updateFX(chatID int64, fn func(s *fxState)) {
	fxMu.Lock()
	defer fxMu.Unlock()
	s, ok := fxMap[chatID]
	if !ok {
		s = &fxState{Preset: "normal", Volume: utils.DefaultVolume}
		fxMap[chatID] = s
	}
	fn(s)
}

// SetMutedFlag records mute state for the panel label.
func SetMutedFlag(chatID int64, muted bool) { updateFX(chatID, func(s *fxState) { s.Muted = muted }) }

// ResetFX clears equalizer + volume back to defaults.
func ResetFX(chatID int64) {
	fxMu.Lock()
	delete(fxMap, chatID)
	fxMu.Unlock()
}

func audioFilterFor(chatID int64) string {
	p, v, _ := GetFX(chatID)
	return utils.BuildAudioFilter(p, v)
}

// SetPreset changes the equalizer preset and re-applies it live.
func (c *TelegramCalls) SetPreset(bot *td.Client, chatID int64, preset string) error {
	updateFX(chatID, func(s *fxState) { s.Preset = utils.FindPreset(preset).Key })
	return c.ApplyFX(bot, chatID)
}

// AddVolume changes volume by delta % (clamped) and re-applies it live. Returns new volume.
func (c *TelegramCalls) AddVolume(bot *td.Client, chatID int64, delta int) (int, error) {
	var nv int
	updateFX(chatID, func(s *fxState) { s.Volume = utils.ClampVolume(s.Volume + delta); nv = s.Volume })
	return nv, c.ApplyFX(bot, chatID)
}

// ResetAll resets equalizer + volume, unmutes and re-applies live.
func (c *TelegramCalls) ResetAll(bot *td.Client, chatID int64) error {
	ResetFX(chatID)
	_, _ = c.Unmute(chatID)
	return c.ApplyFX(bot, chatID)
}

// ApplyFX restarts the stream at the current position so the new filters take effect.
func (c *TelegramCalls) ApplyFX(bot *td.Client, chatID int64) error {
	track := cache.ChatCache.GetPlayingTrack(chatID)
	if track == nil {
		return errors.New("no playing track")
	}
	played, _ := c.PlayedTime(chatID)
	params := ""
	if track.Duration > 0 {
		pos := int(played)
		if pos >= int(track.Duration)-3 {
			pos = int(track.Duration) - 3
		}
		if pos < 0 {
			pos = 0
		}
		c.setPlayedTimeOffset(chatID, uint64(pos))
		params = fmt.Sprintf("-ss %d -to %d", pos, track.Duration)
	}
	acc, index, err := c.GetAccount(chatID)
	if err != nil {
		return err
	}
	_, _, muted := GetFX(chatID)
	if err := c.playMediaWithAssistant(bot, chatID, track.FilePath, track.IsVideo, params, acc, index); err != nil {
		return err
	}
	if muted {
		_, _ = c.Mute(chatID)
	}
	return nil
}

// ---------- random stickers while a song plays ----------

var (
	stickerMu      sync.Mutex
	stickerRunning = map[int64]bool{}
	pausedChats    sync.Map // chatID -> bool
	extraStickers  []string
)

// AddSticker adds a sticker file id at runtime.
func AddSticker(id string) {
	stickerMu.Lock()
	extraStickers = append(extraStickers, id)
	stickerMu.Unlock()
}

// StickerCount returns how many stickers are in the pool.
func StickerCount() int {
	stickerMu.Lock()
	defer stickerMu.Unlock()
	return len(config.DefaultStickers) + len(extraStickers)
}

func randomSticker() string {
	stickerMu.Lock()
	defer stickerMu.Unlock()
	all := append(append([]string{}, config.DefaultStickers...), extraStickers...)
	if len(all) == 0 {
		return ""
	}
	return all[rand.IntN(len(all))]
}

func setPaused(chatID int64, p bool) {
	if p {
		pausedChats.Store(chatID, true)
	} else {
		pausedChats.Delete(chatID)
	}
}

func isPaused(chatID int64) bool { _, ok := pausedChats.Load(chatID); return ok }

func stickerWait() time.Duration {
	lo, hi := config.StickerMinSec, config.StickerMaxSec
	if lo < 5 {
		lo = 5
	}
	if hi < lo {
		hi = lo
	}
	return time.Duration(lo+rand.Int64N(hi-lo+1)) * time.Second
}

// startStickerLoop sends a random sticker every 40–60s while the chat is playing.
func startStickerLoop(bot *td.Client, chatID int64) {
	if !config.StickersEnabled || bot == nil {
		return
	}
	stickerMu.Lock()
	if stickerRunning[chatID] {
		stickerMu.Unlock()
		return
	}
	stickerRunning[chatID] = true
	stickerMu.Unlock()

	go func() {
		defer func() {
			stickerMu.Lock()
			delete(stickerRunning, chatID)
			stickerMu.Unlock()
		}()
		for {
			time.Sleep(stickerWait())
			if !cache.ChatCache.IsActive(chatID) || cache.ChatCache.GetPlayingTrack(chatID) == nil {
				return
			}
			if isPaused(chatID) {
				continue
			}
			id := randomSticker()
			if id == "" {
				continue
			}
			if _, err := bot.SendSticker(chatID, td.InputFileRemote{Id: id}, &td.SendStickerOpts{DisableNotification: true}); err != nil {
				logger.Debug("sticker send failed", "chat", chatID, "error", err)
			}
		}
	}()
}
