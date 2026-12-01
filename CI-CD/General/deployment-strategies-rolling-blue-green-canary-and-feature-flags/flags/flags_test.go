package flags

import (
	"fmt"
	"testing"
)

func TestParse(t *testing.T) {
	f := Parse("link_expiry=10, new_redirect=100,bad,neg=-5,big=250,x=abc")
	want := Flags{"link_expiry": 10, "new_redirect": 100, "neg": 0, "big": 100}
	if len(f) != len(want) {
		t.Fatalf("got %v, want %v", f, want)
	}
	for k, v := range want {
		if f[k] != v {
			t.Errorf("%s = %d, want %d", k, f[k], v)
		}
	}
}

func TestEnabledIsSticky(t *testing.T) {
	f := Parse("link_expiry=10")
	for i := range 1000 {
		key := fmt.Sprintf("user-%d", i)
		first := f.Enabled("link_expiry", key)
		for range 5 {
			if f.Enabled("link_expiry", key) != first {
				t.Fatalf("%s flipped", key)
			}
		}
	}
}

func TestRolloutPercent(t *testing.T) {
	for _, pct := range []int{0, 1, 10, 50, 100} {
		f := Flags{"link_expiry": pct}
		on := 0
		const n = 100_000
		for i := range n {
			if f.Enabled("link_expiry", fmt.Sprintf("user-%d", i)) {
				on++
			}
		}
		got := float64(on) * 100 / n
		t.Logf("%3d%% configured -> %.2f%% enabled", pct, got)
		if diff := got - float64(pct); diff > 1 || diff < -1 {
			t.Errorf("pct %d: got %.2f%%", pct, got)
		}
	}
}

func TestUnknownFlagIsOff(t *testing.T) {
	if (Flags{}).Enabled("nope", "user-1") {
		t.Fatal("unknown flag should be off")
	}
}
