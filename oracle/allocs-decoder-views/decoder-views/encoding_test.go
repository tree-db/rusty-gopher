package decoderviews

import "testing"

func TestDecoderViewEncodings(t *testing.T) {
	emptyRunes, emptyBytes := measure("")
	asciiRunes, asciiBytes := measure("abc")
	invalidRunes, invalidBytes := measure("A\xffβ")
	truncatedRunes, truncatedBytes := measure("A\xe2\x82")
	if emptyRunes != 0 || emptyBytes != 0 ||
		asciiRunes != 3 || asciiBytes != 3 ||
		invalidRunes != 3 || invalidBytes != 4 ||
		truncatedRunes != 3 || truncatedBytes != 3 {
		t.Fatal("incorrect byte or rune count")
	}
	t.Logf("empty=%d/%d ASCII=%d/%d invalid=%d/%d truncated=%d/%d",
		emptyRunes, emptyBytes, asciiRunes, asciiBytes,
		invalidRunes, invalidBytes, truncatedRunes, truncatedBytes)
}
