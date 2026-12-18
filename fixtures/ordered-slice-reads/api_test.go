package ordered

import "testing"

func TestAliasedLiveReadAndOwnPackage(t *testing.T) {
	i, ok, first, end := LiveAlias()
	if i != 0 || !ok || first != 2 || end != 5 {
		t.Fatal("header, alias, order, or duplicate lower bound")
	}
	j, found, sorted := Fake()
	if j != 73 || found || sorted {
		t.Fatal("wrong source package")
	}
}

func TestExplicitAndInferredOrderedCalls(t *testing.T) {
	i, found, sorted := Ints([]int{0, 4, 4, 9}, 4)
	if i != 1 || !found || !sorted {
		t.Fatal("wrong duplicate lower bound")
	}
	j, present, ordered := Strings([]string{"", "a\x00", "\x80", "\xff"}, "\x80")
	if j != 2 || !present || !ordered {
		t.Fatal("wrong byte order")
	}
	k, exists, orderedBytes := Bytes("\x00\x80\x80\xff", 128)
	if k != 1 || !exists || !orderedBytes {
		t.Fatal("direct byte contents order or duplicate lower bound")
	}
}
