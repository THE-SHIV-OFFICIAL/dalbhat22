package utils

import "testing"

func TestBuildAudioFilter(t *testing.T) {
	if got := BuildAudioFilter("normal", 100); got != "" {
		t.Fatalf("flat should be empty, got %q", got)
	}
	if got := BuildAudioFilter("normal", 150); got != "volume=1.50,alimiter=limit=0.95" {
		t.Fatalf("got %q", got)
	}
	if got := BuildAudioFilter("8d", 50); got != "apulsator=hz=0.125:amount=0.85,aecho=0.8:0.6:30:0.15,volume=0.50" {
		t.Fatalf("got %q", got)
	}
	if ClampVolume(900) != MaxVolume || ClampVolume(-50) != 0 {
		t.Fatal("clamp failed")
	}
}

func TestProgressBar(t *testing.T) {
	if got := ProgressBar(0, 246); got != "0:00 ●————————— 4:06" {
		t.Fatalf("got %q", got)
	}
	if got := ProgressBar(246, 246); got != "4:06 —————————● 4:06" {
		t.Fatalf("got %q", got)
	}
}
