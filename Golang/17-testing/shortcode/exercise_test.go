package shortcode

import "testing"

// Exercise solution: the other direction, any number must survive Encode then Decode.
func FuzzEncodeDecode(f *testing.F) {
	f.Add(uint64(0))
	f.Add(uint64(61))
	f.Add(^uint64(0))
	f.Fuzz(func(t *testing.T, n uint64) {
		got, err := Decode(Encode(n))
		if err != nil || got != n {
			t.Errorf("Decode(Encode(%d)) = %d, %v", n, got, err)
		}
	})
}
