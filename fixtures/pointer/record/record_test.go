package record

import "testing"

func TestPointer(t *testing.T) {
	p := Escape(20)
	q := p
	q.Add(1)
	if p.Get() != 22 {
		t.Fatal("aliased slot")
	}
	v := Copy(p)
	v.I.N = 7
	if p.Get() != 22 {
		t.Fatal("dereference copy")
	}
	AfterRHS(q)
	if p.Get() != 44 {
		t.Fatal("rhs-before-read")
	}
	x := 3
	fn := func(y int) {
		if x != 3 || y != 9 {
			t.Fatal("lexical capture")
		}
	}
	{
		x := 9
		fn(x)
	}
}
