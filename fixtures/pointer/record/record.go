package record

import "fmt"

type Inner struct{ N int }
type Outer struct{ I Inner }

func Make(n int) *Outer { return &Outer{I: Inner{N: n}} }
func Escape(n int) *Outer {
	x := Outer{I: Inner{N: n}}
	p := &x
	x = Outer{I: Inner{N: n + 1}}
	return p
}
func (r *Outer) Get() int     { return r.I.N }
func (r *Outer) Add(n int)    { r.I.N += n }
func (r *Outer) Absent() bool { return r == nil }
func Copy(r *Outer) Outer     { return *r }
func change(r *Outer) int     { r.I.N = 40; return 4 }
func AfterRHS(r *Outer)       { r.I.N += change(r) }
func LocalMethod() int        { var x Outer; x.Add(17); return x.Get() }
func rhs() int                { fmt.Println("rhs before nil write"); return 10 }
func NilWrite(r *Outer)       { r.I.N = rhs() }

func Initialize() *Outer { return new(Outer{I: Inner{N: 19}}) }
