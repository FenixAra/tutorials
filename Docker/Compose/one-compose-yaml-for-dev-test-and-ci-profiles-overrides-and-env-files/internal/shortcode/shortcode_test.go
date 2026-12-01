package shortcode

import (
	"errors"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		in   uint64
		want string
	}{
		{0, "0"},
		{61, "z"},
		{62, "10"},
		{125, "21"},
		{3521614606207, "zzzzzzz"}, // 62^7 - 1
	}
	for _, tt := range tests {
		if got := Encode(tt.in); got != tt.want {
			t.Errorf("Encode(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRandom(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		c, err := Random(DefaultLength)
		if err != nil {
			t.Fatal(err)
		}
		if len(c) != DefaultLength {
			t.Fatalf("len(%q) = %d", c, len(c))
		}
		if err := Validate(c); err != nil {
			t.Fatalf("Validate(%q): %v", c, err)
		}
		if seen[c] {
			t.Fatalf("duplicate code %q in 1000 tries", c)
		}
		seen[c] = true
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{"go", ErrTooShort},
		{"my-link_1", nil},
		{"has space", ErrBadChar},
		{"emoji😀", ErrBadChar},
		{"links", ErrReserved},
		{"healthz", ErrReserved},
	}
	for _, tt := range tests {
		if got := Validate(tt.code); !errors.Is(got, tt.want) {
			t.Errorf("Validate(%q) = %v, want %v", tt.code, got, tt.want)
		}
	}
}
