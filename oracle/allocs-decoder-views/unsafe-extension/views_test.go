package unsafeextension

import "testing"

func TestExtensionReadsPadding(t *testing.T) {
	r, width := extended("abc", 4)
	if r != 0 || width != 1 {
		t.Fatalf("extension rune=%d width=%d", r, width)
	}
	t.Logf("extension rune=%d width=%d", r, width)
}
