package scope

import "testing"

func TestBindings(t *testing.T) {
	if Public != 23 || Parameter(34) != 34 || Local != 2 || SliceLocal([]byte{173}) != 173 || PackageLocal() != 2 {
		t.Fatal("package or local binding changed")
	}
	if a, b, c := BlockScope(); a != -19 || b != 71 || c != -19 {
		t.Fatal("block scope")
	}
	if NamedResult() != 6 || Result != 40 {
		t.Fatal("named return")
	}
	if n, f := ForScope(); n != 6 || f != 17 {
		t.Fatal("for scope")
	}
	if Select(Code(41)) != 41 || Select(nil) != 31 || Branch != 31 {
		t.Fatal("type switch scope")
	}
	if CardNumber() != 13 || Receive != 19 || Field != 33 {
		t.Fatal("receiver and field scope")
	}
	if Flag(false) || !Plain || Unicode(64) != 64 || Ω != 8 {
		t.Fatal("boolean and Unicode bindings")
	}
	if LocalConstant() != 13 || Folded != 5 {
		t.Fatal("folded local constant")
	}
	if a, b, c := AcrossFile(); a != 7 || b != 19 || c != 23 {
		t.Fatal("cross-file scope")
	}
}
