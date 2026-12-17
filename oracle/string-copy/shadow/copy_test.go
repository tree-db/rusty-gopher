package shadow

import "testing"

func TestLocalCopyName(t *testing.T) {
	buf := []byte{84}
	n := Use(buf, "change")
	if n != 771 || buf[0] != 84 {
		t.Fatal("shadowed copy must remain an ordinary function")
	}
}
