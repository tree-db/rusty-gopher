package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const readableRecurrenceSource = `package probe
func run() int {
	var alternateSum func(placeholder int) int
	alternateSum = func(frameValue int) int {
		if frameValue < 3 { return frameValue }
		return alternateSum(frameValue-1) + alternateSum(frameValue-3)
	}
	return alternateSum(7)
}
`

func readableRecurrenceState(t *testing.T, filename, source string) (*Compiler, *Package, *ast.File) {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, filename, source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	files := []*ast.File{file}
	typ, err := new(types.Config).Check("probe", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: "probe", Name: "probe"}, Type: typ, Info: info, Files: files}
	return &Compiler{root: ".", fs: fs, pkgs: map[string]*Package{"probe": p}}, p, file
}

func TestReadableClosedIntRecurrenceUsesExistingEmitter(t *testing.T) {
	c, p, file := readableRecurrenceState(t, "recurrence.go", readableRecurrenceSource)
	recurrences := c.readableRecurrencesFor("probe", p, file)
	if len(recurrences.bindings) != 1 || len(recurrences.literals) != 1 || len(recurrences.calls) != 3 {
		t.Fatal("closed recurrence, its literal and all three call sites should be recognized")
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	c.collectRecursiveIntRecurrences()
	e := Emitter{c: c, p: p}
	legacy := e.planRecursiveLocal(fn)
	if legacy == nil || legacy.intResult == nil || !strings.HasPrefix(legacy.symbol, "_g_recursive_local_") {
		t.Fatal("legacy keeps the original native recurrence symbol")
	}
	c.checkReadableSurface()
	c.planReadableLayout()
	plan := e.planRecursiveLocal(fn)
	if plan == nil || plan.intResult != legacy.intResult || plan.symbol != "alternate_sum" {
		t.Fatal("readable uses the same native plan with the actual local function name")
	}
	code := e.recursiveLocalFn(plan)
	if !strings.Contains(code, "fn alternate_sum(") ||
		strings.Replace(code, "fn alternate_sum(", "fn "+legacy.symbol+"(", 1) != e.recursiveLocalFn(legacy) {
		t.Fatal("readable recurrence must differ from legacy only in the function name")
	}
	for _, symbol := range c.rustLayout.Symbols {
		if symbol.GoName == "placeholder" || symbol.GoName == "frameValue" {
			t.Fatalf("a synthesized frame does not bind original literal parameters: %+v", symbol)
		}
	}
}

func TestReadableClosedIntRecurrenceAdmissionStaysLocal(t *testing.T) {
	uses := strings.Replace(readableRecurrenceSource, "return alternateSum(7)", "_ = alternateSum\n\treturn alternateSum(7)", 1)
	for _, x := range []struct{ filename, source string }{
		{"recurrence_test.go", readableRecurrenceSource},
		{"recurrence.go", uses},
	} {
		c, p, file := readableRecurrenceState(t, x.filename, x.source)
		plan := c.readableRecurrencesFor("probe", p, file)
		if len(plan.bindings) != 0 || len(plan.literals) != 0 || len(plan.calls) != 0 {
			t.Fatalf("unplanned source must not be admitted: %v", x)
		}
	}
}
