package decoderviews

import "testing"

func TestDecoderViews(t *testing.T) {
	runes, bytes := measure("aβ𐐀")
	if runes != 3 || bytes != 7 {
		t.Fatalf("decoded %d runes, %d bytes", runes, bytes)
	}
	t.Logf("decoded %d runes, %d bytes", runes, bytes)
}
