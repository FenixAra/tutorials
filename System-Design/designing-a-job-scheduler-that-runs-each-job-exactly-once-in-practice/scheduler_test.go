package main

import (
	"testing"
	"time"
)

func TestDueSlots(t *testing.T) {
	base := time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC)
	now := base.Add(55 * time.Second)
	every := 10 * time.Second

	all, next := dueSlots(base, every, now, "all")
	if len(all) != 6 {
		t.Fatalf("all: got %d slots, want 6", len(all))
	}
	if want := base.Add(60 * time.Second); !next.Equal(want) {
		t.Fatalf("next = %v, want %v", next, want)
	}

	latest, next2 := dueSlots(base, every, now, "latest")
	if len(latest) != 1 || !latest[0].Equal(base.Add(50*time.Second)) {
		t.Fatalf("latest: got %v", latest)
	}
	if !next2.Equal(next) {
		t.Fatalf("latest next = %v, want %v", next2, next)
	}

	none, same := dueSlots(now.Add(time.Second), every, now, "all")
	if len(none) != 0 || !same.Equal(now.Add(time.Second)) {
		t.Fatalf("future slot should not be due")
	}
}
