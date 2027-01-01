package audio

import (
	"context"
	"math"
	"path/filepath"
	"testing"
)

func idlePlayer() *Player {
	return &Player{volume: 1.0, state: StateStopped}
}

func TestPlayerIdleStateActions(t *testing.T) {
	p := idlePlayer()

	p.Pause()
	p.Resume()
	p.TogglePause()
	p.Stop()
	if p.State() != StateStopped {
		t.Fatalf("State = %v, want StateStopped", p.State())
	}
	if p.Position() != 0 || p.Duration() != 0 {
		t.Fatalf("Position/Duration = %v/%v, want 0/0 without stream", p.Position(), p.Duration())
	}
	if err := p.Seek(5e9); err != nil {
		t.Fatalf("Seek without stream = %v, want nil", err)
	}
}

func TestPlayerSetVolumeWithoutStream(t *testing.T) {
	p := idlePlayer()
	p.SetVolume(0.25)
	if p.volume != 0.25 {
		t.Fatalf("volume = %v, want 0.25", p.volume)
	}
	if p.vol != nil {
		t.Fatal("vol should stay nil without an active stream")
	}
}

func TestPlayerSetRetroPresetBounds(t *testing.T) {
	p := idlePlayer()
	p.SetRetroPreset(3)
	if p.retroIdx != 3 {
		t.Fatalf("retroIdx = %d, want 3", p.retroIdx)
	}
	p.SetRetroPreset(-1)
	if p.retroIdx != 0 {
		t.Fatalf("retroIdx = %d, want 0 after negative preset", p.retroIdx)
	}
	p.SetRetroPreset(RetroPresetCount + 5)
	if p.retroIdx != 0 {
		t.Fatalf("retroIdx = %d, want 0 after out-of-range preset", p.retroIdx)
	}
	if p.retro != nil {
		t.Fatal("retro processor should stay nil without an active stream")
	}
}

func TestPlayerPlaySourceOpenErrors(t *testing.T) {
	dir := t.TempDir()
	p := idlePlayer()

	if err := p.PlaySource(LocalSource{Path: filepath.Join(dir, "missing.mp3")}); err == nil {
		t.Fatal("PlaySource(missing) = nil, want open error")
	}
	if err := p.PlaySource(LocalSource{Path: filepath.Join(dir, "song.xyz")}); err == nil {
		t.Fatal("PlaySource(unsupported) = nil, want format error")
	}
	if err := p.PlaySourceAt(LocalSource{Path: filepath.Join(dir, "missing.flac")}, 3e9); err == nil {
		t.Fatal("PlaySourceAt(missing) = nil, want error")
	}
	if p.State() != StateStopped {
		t.Fatalf("State = %v, want StateStopped after failed opens", p.State())
	}
}

func TestPlayerCrossfadeOpenError(t *testing.T) {
	p := idlePlayer()
	err := p.CrossfadeToSource(LocalSource{Path: filepath.Join(t.TempDir(), "nope.mp3")}, 0)
	if err == nil {
		t.Fatal("CrossfadeToSource(missing) = nil, want error")
	}
	if p.State() != StateStopped {
		t.Fatalf("State = %v, want StateStopped", p.State())
	}
}

// Ensure the idle player is a valid StreamSource target without touching the
// speaker device.
func TestStreamSourceErrorPropagates(t *testing.T) {
	p := idlePlayer()
	src := LocalSource{Path: "/nonexistent/dir/a.wav"}
	if err := p.PlaySource(src); err == nil {
		t.Fatal("expected error")
	}
	// Context cancellation does not affect local opens (they are synchronous),
	// but the interface must still accept a context.
	_, _, _ = src.Open(context.Background())
}

func TestNewCrossfadeVolumePreservesMute(t *testing.T) {
	muted := newCrossfadeVolume(nil, 0)
	if !muted.Silent {
		t.Fatal("muted crossfade volume should start silent")
	}
	if muted.Volume != -10.0 {
		t.Fatalf("initial volume = %v, want -10 dB", muted.Volume)
	}
	if muted.Base != 2 {
		t.Fatalf("base = %v, want 2", muted.Base)
	}

	audible := newCrossfadeVolume(nil, 1.0)
	if audible.Silent {
		t.Fatal("audible crossfade volume should not be silent")
	}
	if audible.Volume != -10.0 {
		t.Fatalf("initial volume = %v, want -10 dB", audible.Volume)
	}
}

// streamSeekCloserStub is a minimal beep.StreamSeekCloser used as a sentinel
// current stream in tests that must not touch the speaker device.
type streamSeekCloserStub struct{}

func (streamSeekCloserStub) Stream([][2]float64) (int, bool) { return 0, false }
func (streamSeekCloserStub) Err() error                      { return nil }
func (streamSeekCloserStub) Len() int                        { return 0 }
func (streamSeekCloserStub) Position() int                   { return 0 }
func (streamSeekCloserStub) Seek(int) error                  { return nil }
func (streamSeekCloserStub) Close() error                    { return nil }

func TestPlayAtOpenFailureKeepsCurrentPlayback(t *testing.T) {
	sentinel := streamSeekCloserStub{}
	p := &Player{
		volume:   1.0,
		state:    StatePlaying,
		streamer: sentinel,
	}
	if err := p.PlaySource(LocalSource{Path: filepath.Join(t.TempDir(), "missing.mp3")}); err == nil {
		t.Fatal("PlaySource(missing) = nil, want open error")
	}
	if p.State() != StatePlaying {
		t.Fatalf("State = %v, want StatePlaying preserved", p.State())
	}
	if _, ok := p.streamer.(streamSeekCloserStub); !ok {
		t.Fatal("current stream was replaced or cleared after a failed open")
	}
}

func TestCrossfadeOpenFailureKeepsCurrentPlayback(t *testing.T) {
	sentinel := streamSeekCloserStub{}
	p := &Player{
		volume:   1.0,
		state:    StatePlaying,
		streamer: sentinel,
	}
	if err := p.CrossfadeToSource(LocalSource{Path: filepath.Join(t.TempDir(), "missing.mp3")}, 0); err == nil {
		t.Fatal("CrossfadeToSource(missing) = nil, want error")
	}
	if p.State() != StatePlaying {
		t.Fatalf("State = %v, want StatePlaying preserved", p.State())
	}
	if _, ok := p.streamer.(streamSeekCloserStub); !ok {
		t.Fatal("current stream was cleared after a failed crossfade open")
	}
}

func TestPlayerReplayGainClampAndNoStream(t *testing.T) {
	p := idlePlayer()
	if got := p.ReplayGain(); got != 0 {
		t.Fatalf("initial gain = %v, want 0", got)
	}
	p.SetReplayGain(-6.5)
	if got := p.ReplayGain(); got != -6.5 {
		t.Fatalf("gain = %v, want -6.5", got)
	}
	p.SetReplayGain(100)
	if got := p.ReplayGain(); got != MaxReplayGainDB {
		t.Fatalf("high gain = %v, want %v", got, MaxReplayGainDB)
	}
	p.SetReplayGain(-100)
	if got := p.ReplayGain(); got != -MaxReplayGainDB {
		t.Fatalf("low gain = %v, want %v", got, -MaxReplayGainDB)
	}
	p.SetReplayGain(math.NaN())
	if got := p.ReplayGain(); got != 0 {
		t.Fatalf("NaN gain = %v, want 0", got)
	}
	if p.vol != nil {
		t.Fatal("vol should stay nil without an active stream")
	}
}
