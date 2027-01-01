package audio

import (
	"testing"
	"time"
)

func TestPlayerSpeedClampAndNoStream(t *testing.T) {
	p := &Player{}
	if got := p.Speed(); got != 1 {
		t.Fatalf("default speed = %v, want 1", got)
	}
	p.SetSpeed(1.5)
	if got := p.Speed(); got != 1.5 {
		t.Fatalf("speed = %v, want 1.5", got)
	}
	p.SetSpeed(10)
	if got := p.Speed(); got != MaxSpeed {
		t.Fatalf("high clamp = %v, want %v", got, MaxSpeed)
	}
	p.SetSpeed(-2)
	if got := p.Speed(); got != 1 {
		t.Fatalf("invalid speed = %v, want 1", got)
	}
	p.SetSpeed(0.01)
	if got := p.Speed(); got != MinSpeed {
		t.Fatalf("low clamp = %v, want %v", got, MinSpeed)
	}
	p.SetSpeed(0.75)
	if pos := p.Position(); pos != 0 {
		t.Fatalf("idle Position = %v, want 0", pos)
	}
	if dur := p.Duration(); dur != 0 {
		t.Fatalf("idle Duration = %v, want 0", dur)
	}
	if err := p.Seek(time.Second); err != nil {
		t.Fatalf("idle Seek = %v, want nil", err)
	}
}
