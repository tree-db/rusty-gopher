package scan

import "testing"

func TestSingleByteStringOps(t *testing.T) {
	s := "\xff.é\x80\x00\xff💡.\x00\x80"
	n, i := Dots(s)
	if n != 2 || i != 11 {
		t.Fatal("dot count or last byte index")
	}
	n, i = Nuls(s)
	if n != 2 || i != 12 {
		t.Fatal("NUL count or last byte index")
	}
	n, i = High(s)
	if n != 2 || i != 6 {
		t.Fatal("raw invalid UTF8 high byte")
	}
	n, i = Inner("Ā\x80")
	if n != 2 || i != 2 {
		t.Fatal("byte matching inside a valid UTF8 rune and isolated invalid byte")
	}
	n, i = Dots("")
	if n != 0 || i != -1 {
		t.Fatal("empty text")
	}
	trace := []int{0}
	if false && MarkCount(trace, s) != 2 {
		t.Fatal("unreachable")
	}
	if trace[0] != 0 {
		t.Fatal("skipped call ran")
	}
	count := MarkCount(trace, s)
	last := MarkLastIndex(trace, s)
	if count != 2 || last != 11 || trace[0] != 2 {
		t.Fatal("exactly one evaluated source operand for each operation")
	}
	if BareLen("Ā\xff") != 3 || FoldedLen() != 3 {
		t.Fatal("ordinary and folded length builtins remain valid")
	}
}
