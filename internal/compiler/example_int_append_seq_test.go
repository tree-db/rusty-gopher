package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// The source is type-checked only. The separate stock proof exercises the
// original Example and a real independently authored capacity/alias witness.
func TestExampleIntAppendSeqPreservesSeedAndFiniteProducer(t *testing.T) {
	const src = `package proof
import stock "slices"

func appendAndObserve() {
	backing := []int{11, 91, 92, 93}
	seed := backing[:1:3]
	produce := func(send func(int) bool) {
		for i := 7; i < 11; i++ {
			if !send(i) {
				return
			}
		}
	}
	result := stock.AppendSeq(seed, produce)
	_, _, _ = cap(result), backing[2], seed[0]
}
func preserveNil() {
	var seed []int
	produce := func(send func(int) bool) {
		for i := 1; i < 0; i++ {
			if !send(i) {
				return
			}
		}
	}
	result := stock.AppendSeq(seed, produce)
	_ = result == nil
}

func appendLiteralSeed() {
	produce := func(send func(int) bool) {
		for i := 2; i < 8; i += 2 {
			if !send(i) {
				return
			}
		}
	}
	result := stock.AppendSeq([]int{31, 41}, produce)
	alias := &result
	_ = (*alias)[0]
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "seeded_example.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := cfg.Check("example.invalid/append-seq", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, standardOrderedSlices: true,
		exampleIntAppendSeqBindings: map[*ast.AssignStmt]*exampleIntAppendSeqPlan{}}
	for j, want := range [][3]int64{{7, 11, 1}, {1, 0, 1}} {
		d := file.Decls[j+1].(*ast.FuncDecl)
		sites := c.checkedExampleIntAppendSeq(p, d)
		if len(sites) != 1 {
			t.Fatalf("wanted the exact finite seeded plan for %s", d.Name.Name)
		}
		plan := sites[0]
		if [3]int64{plan.start, plan.stop, plan.step} != want || plan.selector.Name != "AppendSeq" {
			t.Fatalf("wrong producer or bounds: %+v", plan)
		}
		c.exampleIntAppendSeqBindings[plan.producer], c.exampleIntAppendSeqBindings[plan.result] = plan, plan
		e := Emitter{c: c, p: p, example: true}
		if got := len(e.findClosures(d)); got != 0 {
			t.Fatalf("planned immutable producer escaped to general closure handling: %d", got)
		}
		if got := e.emitExampleIntAppendSeq(plan.producer); !strings.HasPrefix(got, "// Closed local") {
			t.Fatal("original local callback was not bound to the proved site")
		}
		got := e.emitExampleIntAppendSeq(plan.result)
		if !c.usesSlice || !c.usesExampleIntAppendSeq ||
			strings.Count(got, "g_seed") != 1 ||
			!strings.Contains(got, "append_borrowed_values(std::slice::from_ref(&_g_append_i),8,false)") ||
			!strings.HasSuffix(got, "_g_append_seed };\n") ||
			strings.Contains(got, "Vec::<i64>") {
			t.Fatalf("expected exactly one seed snapshot and single-value Go heap appends, got %s", got)
		}

		// Removing only Types[seed] leaves go/types' identifier fallback.
		// Remove the actual local binding used by the admissibility check.
		seed, ok := ast.Unparen(plan.seed).(*ast.Ident)
		if !ok {
			t.Fatal("wanted the original local seed identifier")
		}
		binding, ok := info.Uses[seed].(*types.Var)
		if !ok {
			t.Fatal("wanted the original typed seed binding")
		}
		delete(info.Uses, seed)
		unproved := c.checkedExampleIntAppendSeq(p, d)
		info.Uses[seed] = binding
		if len(unproved) != 0 {
			t.Fatal("a seed without its typed local binding was admitted")
		}
	}

	// The stock Example passes an unnamed literal seed to the inferred
	// two-argument generic call, with an explicit step greater than one.
	d := file.Decls[3].(*ast.FuncDecl)
	sites := c.checkedExampleIntAppendSeq(p, d)
	if len(sites) != 1 {
		t.Fatal("did not identify the literal-seeded direct generic call")
	}
	plan := sites[0]
	selected, direct := plan.call.Fun.(*ast.SelectorExpr)
	if _, literal := plan.seed.(*ast.CompositeLit); !literal || !direct ||
		[3]int64{plan.start, plan.stop, plan.step} != [3]int64{2, 8, 2} ||
		plan.selector != selected.Sel {
		t.Fatalf("wrong literal seed, producer bounds or exact selector: %+v", plan)
	}
	c.exampleIntAppendSeqBindings[plan.producer], c.exampleIntAppendSeqBindings[plan.result] = plan, plan
	e := Emitter{c: c, p: p, example: true, test: true}
	sig := info.Defs[d.Name].(*types.Func).Type().(*types.Signature)
	e.slots = e.findSlots(d, sig)
	if e.slotVar(plan.result.Lhs[0]) == nil {
		t.Fatal("address-taking did not produce a slice header slot")
	}
	got := e.emitExampleIntAppendSeq(plan.result)
	if !c.usesPtr || !c.usesIntSliceHeaderPointer ||
		!strings.HasPrefix(got, "let g_result = <crate::go_ptr::Ptr<crate::go_slice::Slice<i64>>>::new(") ||
		strings.Count(got, "append_borrowed_values(") != 1 ||
		!strings.HasSuffix(got, "_g_append_seed });\n") {
		t.Fatalf("AppendSeq must initialize the ordinary pointer-backed header exactly once: %s", got)
	}
}
