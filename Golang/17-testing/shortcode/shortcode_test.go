package shortcode

import (
	"errors"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		in   uint64
		want string
	}{
		{"zero", 0, "0"},
		{"single digit", 7, "7"},
		{"last letter", 61, "z"},
		{"rolls over", 62, "10"},
		{"bigger", 125, "21"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Encode(tt.in); got != tt.want {
				t.Errorf("Encode(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestDecodeInvalid(t *testing.T) {
	for _, in := range []string{"", "abc-1", "héllo", " "} {
		t.Run(in, func(t *testing.T) {
			if _, err := Decode(in); !errors.Is(err, ErrInvalid) {
				t.Errorf("Decode(%q) err = %v, want ErrInvalid", in, err)
			}
		})
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add("0")
	f.Add("abc")
	f.Add("z10")
	f.Fuzz(func(t *testing.T, s string) {
		n, err := Decode(s)
		if err != nil {
			return // invalid input is fine, it just has to be rejected
		}
		if back := Encode(n); back != s {
			t.Errorf("Decode(%q) = %d, but Encode(%d) = %q", s, n, n, back)
		}
	})
}
