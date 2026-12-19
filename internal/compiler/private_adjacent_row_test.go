package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// Test a renamed stencil through the actual typed evidence collectors before
// asking the additional cursor proof. No function, package, or index names
// select the optimization. CLI replay separately tests both emitted branches.
func TestPrivateAdjacentRowBoundaries(t *testing.T) {
	const source = `package proof
var hidden int
func smaller(u,v int) int { if u<v {return u}; return v }
func effect(u,v int) int { hidden++; return u }
func sink(x []int) {}
func Window(aa,bb string) int {
	south := []rune(aa)
	north := []rune(bb)
	if len(south)>len(north) { south,north=north,south }
	span:=len(south)
	height:=len(north)
	trace:=make([]int,span+1)
	for step:=0;step<len(trace);step++{trace[step]=step}
	_ = trace[span]
	for horizon:=1;horizon<=height;horizon++{
		register:=horizon
		var future int
		for column:=1;column<=span;column++{
			if north[horizon-1]==south[column-1]{
				future=trace[column-1]
			} else {
				future=smaller(smaller(trace[column-1]+1,register+1),trace[column]+1)
			}
			trace[column-1]=register
			register=future
		}
		trace[span]=register
	}
	return trace[span]
}
`
	cases := []struct {
		name, from, to string
		want           bool
	}{
		{name: "renamed-row", want: true},
		{"reversed-ne", "north[horizon-1]==south[column-1]", "south[column-1]!=north[horizon-1]", true},
		{"grouped-values", "future=trace[column-1]", "future=(trace[(column-1)])", true},
		{"read-wrapping-scalar", "future=trace[column-1]", "future=trace[column-1]*register + trace[column]", true},
		{"wrong-extent-short", "span+1)", "span)", false},
		{"wrong-extent-long", "span+1)", "span+2)", false},
		{"explicit-capacity", "span+1)", "span+1, span+1)", false},
		{"row-alias-observed", "_ = trace[span]", "alias:=trace; alias[0]=7; _ = trace[span]", false},
		{"row-addressed", "_ = trace[span]", "_ = &((trace[span]))", false},
		{"row-rebound", "_ = trace[span]", "trace=make([]int,span+1)", false},
		{"row-exposed", "_ = trace[span]", "sink(trace)", false},
		{"rune-alias", "height:=len(north)", "view:=north; height:=len(view)", false},
		{"not-current-length", "height:=len(north)", "height:=len(north); south,north=north,south", false},
		{"in-body-rune-swap", "register:=horizon", "south,north=north,south; register:=horizon", false},
		{"not-a-rune-length", "height:=len(north)", "height:=len(bb)", false},
		{"one-rune-header", "north[horizon-1]", "south[horizon-1]", false},
		{"owned-length-only-on-one-side", "span:=len(south)", "span:=len(aa)", false},
		{"rune-off-by-one", "north[horizon-1]", "north[horizon]", false},
		{"changed-loop-step", "column++", "column+=2", false},
		{"changed-loop-bound", "column<=span", "column<span", false},
		{"changed-loop-start", "column:=1", "column:=0", false},
		{"changed-row-offset", "trace[column]+1", "trace[column+1]+1", false},
		{"changed-end-store", "trace[span]=register", "trace[span-1]=register", false},
		{"changed-store-order", "trace[column-1]=register\n\t\t\tregister=future", "register=future; trace[column-1]=register", false},
		{"next-observed-before-branch", "var future int", "var future int; future=register", false},
		{"scalar-div-trap", "future=trace[column-1]", "future=trace[column-1]/register", false},
		{"scalar-shift-trap", "future=trace[column-1]", "future=trace[column-1]<<register", false},
		{"effectful-helper", "smaller(smaller(", "effect(smaller(", false},
		{"integer-global", "trace[column-1]+1", "trace[column-1]+hidden", false},
		{"unknown-control", "future=trace[column-1]", "if register==0 {break}; future=trace[column-1]", false},
		{"defer", "_ = trace[span]", "defer sink(nil); _ = trace[span]", false},
		{"go", "_ = trace[span]", "go sink(nil); _ = trace[span]", false},
		{"goto", "_ = trace[span]", "goto after; after: _ = trace[span]", false},
		{"capture", "_ = trace[span]", "f:=func()int{return trace[span]}; _ = f()", false},
		{"no-scalar-cert", "", "", false},
		{"no-extent-cert", "", "", false},
		{"no-owned-row", "", "", false},
		{"no-owned-runes", "", "", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			input := source
			if test.from != "" {
				if !strings.Contains(input, test.from) {
					t.Fatal("mutation anchor missing")
				}
				input = strings.Replace(input, test.from, test.to, 1)
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "stencil.go", input, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
			cfg := types.Config{}
			typed, err := cfg.Check("adjacent-proof", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			pkg := &Package{Info: info, Type: typed, Files: []*ast.File{file}}
			compiler := &Compiler{pkgs: map[string]*Package{typed.Path(): pkg}}
			fn := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			e := Emitter{p: pkg, c: compiler, slots: compiler.collectCountedIntSliceBody(pkg, fn.Body)}
			compiler.collectLocalRuneBody(pkg, fn.Body)
			e.localRows, e.localRuneVectors = e.planPrivateIntRows(fn), e.planPrivateRuneVectors(fn)
			e.countedIntScalarCalls = e.planCountedIntScalarCalls(fn.Body)
			switch test.name {
			case "no-scalar-cert":
				e.countedIntScalarCalls = nil
			case "no-extent-cert":
				compiler.countedIntSliceReads = nil
			case "no-owned-row":
				e.localRows = nil
			case "no-owned-runes":
				e.localRuneVectors = nil
			}
			plans := e.planPrivateAdjacentRows(fn)
			if (len(plans) == 1) != test.want || len(plans) > 1 {
				t.Fatalf("cursors=%d wanted one=%v (row=%v, runes=%v, certified calls=%d)",
					len(plans), test.want, e.localRows != nil, e.localRuneVectors != nil, len(e.countedIntScalarCalls))
			}
			for _, p := range plans {
				if len(p.reads) < 5 || p.row.Name() != "trace" || p.short.Name() != "south" || p.next.Name() != "future" {
					t.Fatalf("wrong row or remapped reads: %+v", p)
				}
			}
		})
	}
}
