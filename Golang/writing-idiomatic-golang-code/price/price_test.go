package price

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"149.50", 14950, false},
		{"Rs 20", 2000, false},
		{"0.5", 50, false},
		{"", 0, true},
		{"12.345", 0, true},
		{"abc", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := Parse(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse("  "); !errors.Is(err, ErrEmpty) {
		t.Errorf("Parse(blank) error = %v, want ErrEmpty", err)
	}
}

func TestTotal(t *testing.T) {
	items := []Item{{"pen", 1000, 3}, {"notebook", 4550, 2}}
	if got := Total(items); got != 12100 {
		t.Errorf("Total = %d, want 12100", got)
	}
}
