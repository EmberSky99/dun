package main

import (
	"testing"
	"time"
)

func TestRestartEvery(t *testing.T) {
	cases := map[int]time.Duration{0: time.Hour, -1: 0, 3: 3 * time.Hour}
	for h, want := range cases {
		if got := (&State{RestartHours: h}).restartEvery(); got != want {
			t.Fatalf("RestartHours=%d got %v want %v", h, got, want)
		}
	}
}
