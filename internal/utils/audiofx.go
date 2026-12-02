package utils

import (
	"fmt"
	"strings"
)

// EqPreset is one equalizer / sound-effect preset.
type EqPreset struct {
	Key    string
	Label  string
	Filter string // ffmpeg -af chain ("" = flat)
}

// EqPresets: order = order of buttons in the MORE panel.
var EqPresets = []EqPreset{
	{"normal", "🎚 Normal", ""},
	{"bass", "🔈 Bass", "bass=g=8:f=110:w=0.6"},
	{"superbass", "💥 Super Bass", "bass=g=15:f=90:w=0.5,equalizer=f=60:t=q:w=1:g=6"},
	{"dj", "🎧 DJ", "bass=g=10:f=100,treble=g=5:f=6000,extrastereo=m=1.6"},
	{"8d", "🌀 8D", "apulsator=hz=0.125:amount=0.85,aecho=0.8:0.6:30:0.15"},
	{"16d", "🌪 16D", "apulsator=hz=0.25:amount=1,extrastereo=m=1.8,aecho=0.8:0.7:40|60:0.25|0.15"},
	{"3d", "🔊 3D", "extrastereo=m=2.5,aecho=0.8:0.5:20:0.2"},
	{"surround", "🏟 Surround", "extrastereo=m=2,aecho=0.8:0.8:80|120:0.3|0.2"},
	{"concert", "🎤 Concert", "aecho=0.8:0.9:500|1000:0.2|0.1,bass=g=4"},
	{"reverb", "🌊 Reverb", "aecho=0.8:0.88:60:0.4"},
	{"nightcore", "⚡ Nightcore", "aresample=48000,asetrate=60000,aresample=48000"},
	{"slowed", "🐢 Slowed", "aresample=48000,asetrate=40800,aresample=48000,aecho=0.8:0.88:60:0.3"},
	{"vaporwave", "🌸 Vaporwave", "aresample=48000,asetrate=38400,aresample=48000,lowpass=f=6000"},
	{"lofi", "☕ Lo-Fi", "lowpass=f=3200,highpass=f=120,aecho=0.8:0.7:40:0.2"},
	{"treble", "🔔 Treble", "treble=g=8:f=5000"},
	{"vocal", "🗣 Vocal", "highpass=f=150,equalizer=f=1500:t=q:w=1:g=4,equalizer=f=3000:t=q:w=1:g=6"},
	{"pop", "🎶 Pop", "equalizer=f=100:t=q:w=1:g=3,equalizer=f=1000:t=q:w=1:g=2,equalizer=f=8000:t=q:w=1:g=4"},
	{"rock", "🎸 Rock", "equalizer=f=80:t=q:w=1:g=5,equalizer=f=500:t=q:w=1:g=-2,equalizer=f=6000:t=q:w=1:g=5"},
	{"party", "🎉 Party", "bass=g=10,treble=g=4,extrastereo=m=1.4,loudnorm=I=-12"},
	{"karaoke", "🎙 Karaoke", "pan=stereo|c0=c0-c1|c1=c1-c0"},
}

const (
	DefaultVolume = 100
	MinVolume     = 0
	MaxVolume     = 500
)

// FindPreset returns the preset for key, or the "normal" preset.
func FindPreset(key string) EqPreset {
	for _, p := range EqPresets {
		if p.Key == key {
			return p
		}
	}
	return EqPresets[0]
}

// ClampVolume keeps volume inside [MinVolume, MaxVolume].
func ClampVolume(v int) int {
	if v < MinVolume {
		return MinVolume
	}
	if v > MaxVolume {
		return MaxVolume
	}
	return v
}

// BuildAudioFilter returns the ffmpeg -af chain for preset + volume (%), or "" when flat.
func BuildAudioFilter(preset string, volume int) string {
	var parts []string
	p := FindPreset(preset)
	if p.Filter != "" {
		parts = append(parts, p.Filter)
	}
	volume = ClampVolume(volume)
	if volume != DefaultVolume {
		parts = append(parts, fmt.Sprintf("volume=%.2f", float64(volume)/100))
	}
	if len(parts) == 0 {
		return ""
	}
	// limiter avoids harsh clipping on boosted / bassy presets
	if volume > DefaultVolume || strings.Contains(p.Filter, "bass") || p.Key == "party" {
		parts = append(parts, "alimiter=limit=0.95")
	}
	return strings.Join(parts, ",")
}
