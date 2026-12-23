package compiler

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

const closedStockExpandExample = `package sample
import "os"
func render(source string) string {
	mapper := func(key string) string {
		switch key {
		case "p":
			return "part"
		}
		return key
	}
	return os.Expand(source, mapper)
}
`

func TestStockOSExpandKeepsTypedMapperScope(t *testing.T) {
	c, p, f, _ := checkedLocalContextTest(t, closedStockExpandExample)
	c.stockProcessOS = true
	if len(f.Imports) != 1 {
		t.Fatal("requires one physical os binding")
	}
	plan := c.planStockOSExpandBinding(p, f, f.Imports[0])
	if plan == nil || len(plan.calls) != 1 || len(plan.refs) != 1 || !plan.imports[f.Imports[0]] ||
		c.stockOSExpand != nil || c.usesStockOSExpand {
		t.Fatal("pure preparation must prove the one exact mapper without selecting a runtime")
	}
	c.stockOSExpand = plan
	e := Emitter{c: c, p: p}
	fn := f.Decls[1].(*ast.FuncDecl)
	e.closures = e.findClosures(fn)
	for call, mapper := range plan.calls {
		at := e.emitStockOSExpand(call)
		if !strings.Contains(at, "let _rg_expand_input = ") ||
			strings.Count(at, "crate::go_os_expand::expand(_rg_expand_input, &mut "+name(mapper.Name)+")") != 1 {
			t.Fatalf("requires one evaluated input and then the actual proved callback: %s", at)
		}
	}
	if !c.usesStockOSExpand {
		t.Fatal("the actual call should select the adapter module")
	}
}

func TestStockOSExpandDoesNotConsumeAnUnclaimedRole(t *testing.T) {
	// The unrelated, valid source use is checked only by go/types and the
	// pure matcher. This test opens no generated runtime or process data.
	source := strings.Replace(closedStockExpandExample, "return os.Expand(source, mapper)",
		"return os.Expand(source, mapper) + os.Getenv(\"PRIVATE_TEST_KEY\")", 1)
	c, p, f, _ := checkedLocalContextTest(t, source)
	c.stockProcessOS = true
	if c.planStockOSExpandBinding(p, f, f.Imports[0]) != nil {
		t.Fatal("a separately used os role cannot ride the Expand permission")
	}
}

func TestStockOSExpandOnlyBorrowOneNoncapturingMapper(t *testing.T) {
	sources := map[string]string{
		"capture": strings.Replace(closedStockExpandExample, "return key", "return source + key", 1),
		"repeat": strings.Replace(closedStockExpandExample, "return os.Expand(source, mapper)",
			"return os.Expand(source, mapper) + os.Expand(source, mapper)", 1),
	}
	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			c, p, f, _ := checkedLocalContextTest(t, source)
			c.stockProcessOS = true
			if c.planStockOSExpandBinding(p, f, f.Imports[0]) != nil {
				t.Fatal("the first native mapper requires a single noncapturing use")
			}
		})
	}
}

func TestSelectedStockExpandKeepsNonQualifierImports(t *testing.T) {
	// Type-check a normal retained name and a blank import without
	// translating or running the source. A dot import is observed by the
	// referenced declaration, not by a use of its qualifier object.
	source := strings.Replace(closedStockExpandExample, `import "os"`, `import ("os"; . "time"; _ "sync")`, 1) +
		"\nconst duration = Millisecond\n"
	c, p, f, _ := checkedLocalContextTest(t, source)
	c.stockProcessOS, c.stdoutExampleSelection = true, true
	p.ForTest = p.ImportPath
	if len(f.Imports) != 3 || c.planStockOSExpandBinding(p, f, f.Imports[0]) == nil {
		t.Fatal("requires the ordinary typed mapper and both separate bindings")
	}
	dot, blank := testImportObject(p, f.Imports[1]), testImportObject(p, f.Imports[2])
	if dot == nil || blank == nil || dot.Name() != "." || blank.Name() != "_" ||
		dot.Imported().Path() != "time" || blank.Imported().Path() != "sync" {
		t.Fatal("missing true Go dot or blank import objects")
	}
	live := false
	target := dot.Imported().Scope().Lookup("Millisecond")
	if target == nil {
		t.Fatal("missing stock time declaration")
	}
	for _, use := range p.Info.Uses {
		live = live || use == target
	}
	if !live {
		t.Fatal("the retained ordinary unqualified constant was not typed")
	}
	origins := &localEnvDormantOrigins{already: map[string]bool{"time": true, "sync": true}}
	if origins.unused(p, dot) || origins.unused(p, blank) {
		t.Fatal("non-qualifier imports must remain on the ordinary import path")
	}
	unused := types.NewPkgName(dot.Pos(), p.Type, "clock", dot.Imported())
	if !origins.unused(p, unused) {
		t.Fatal("a genuinely unused named qualifier should remain eligible")
	}
}

func TestStockOSExpandChecksInputAndEnclosingOrder(t *testing.T) {
	// Both Go string windows below are always in bounds. Only the
	// compiler's typed operand policy is exercised; no program is run.
	for _, tc := range []struct {
		name, expr, detail string
		enclosing          bool
	}{
		{"inside", "os.Expand(source[:1] + suffix(), mapper)",
			"os.Expand input mixes calls with potentially trapping operands", false},
		{"enclosing", "source[:1] + os.Expand(source, mapper)",
			"os.Expand adapter in enclosing operands mixes calls with potentially trapping operands", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(closedStockExpandExample, "func render(source string) string {",
				"func suffix() string { return \"p\" }\nfunc render() string {\n source := \"$p\"", 1)
			src = strings.Replace(src, "os.Expand(source, mapper)", tc.expr, 1)
			c, p, f, _ := checkedLocalContextTest(t, src)
			c.stockProcessOS = true
			plan := c.planStockOSExpandBinding(p, f, f.Imports[0])
			if plan == nil || len(plan.calls) != 1 {
				t.Fatal("ordinary typed mapper must be planned independently of the operand check")
			}
			c.stockOSExpand = plan
			fn := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			e := Emitter{c: c, p: p}
			e.closures = e.findClosures(fn)
			var call *ast.CallExpr
			for site := range plan.calls {
				call = site
			}
			if got := e.diffOperandAdapter(call); got != "os.Expand" {
				t.Fatalf("the exact planned call must be classified, got %q", got)
			}

			var rejected any
			func() {
				defer func() { rejected = recover() }()
				if tc.enclosing {
					e.checkMapOrder(fn.Body)
				} else {
					_ = e.emitStockOSExpand(call)
				}
			}()
			if r, ok := rejected.(Reject); !ok || r.Detail != tc.detail || c.usesStockOSExpand {
				t.Fatalf("operand order must be checked before installing the runtime: %v", rejected)
			}
			if !tc.enclosing {
				e.skipPanicOrder = true
				if got := e.emitStockOSExpand(call); !strings.Contains(got, "crate::go_os_expand::expand(") {
					t.Fatalf("the existing explicit skip must remain in force: %s", got)
				}
			}
		})
	}
}

func TestStockOSExpandPlanSelectsByteCapacityFence(t *testing.T) {
	// The actual source only makes an in-bounds view of literal bytes.
	// Vary the value-constness fact in memory to check the reported
	// graph policy; never emit or run that synthetic metadata.
	src := closedStockExpandExample + `
func size(s string) int { return (len)(s) }
func folded() int { return (len)("abc") }
func view() []byte { return []byte("ordinary")[:2] }
`
	c, p, f, _ := checkedLocalContextTest(t, src)
	c.stockProcessOS = true
	fd := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	view := fd.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.SliceExpr)
	conversion := view.X.(*ast.CallExpr)
	source := conversion.Args[0]
	original := p.Info.Types[source]
	if original.Value == nil || c.unmodeledStringByteCapacity(p, conversion) {
		t.Fatal("the real Go literal must satisfy exact byte-slice capacity")
	}
	dynamic := original
	dynamic.Value = nil
	p.Info.Types[source] = dynamic
	if !c.unmodeledStringByteCapacity(p, conversion) ||
		c.plannedFrontendFeatureFor(plannedByteCapacity, nil) != nil ||
		c.plannedFrontendFeatureFor(plannedBuiltinFallback, p) != nil {
		t.Fatal("expected only a synthetic unmodeled-byte fact, with no active feature yet")
	}
	c.checkDynamicByteCapacity()

	c.stockOSExpand = c.planStockOSExpandBinding(p, f, f.Imports[0])
	selected := c.plannedFrontendFeatureFor(plannedByteCapacity, nil)
	if selected == nil || selected.capacityRank != 26 ||
		selected.diagnostic(plannedByteCapacity) != "os.Expand" || c.usesStockOSExpand {
		t.Fatal("the genuine Expand plan, without emission, must activate its scoped capacity check")
	}
	var rejected any
	func() {
		defer func() { rejected = recover() }()
		c.checkDynamicByteCapacity()
	}()
	if r, ok := rejected.(Reject); !ok ||
		!strings.Contains(r.Detail, "unmodeled slice capacity in a graph using os.Expand") {
		t.Fatalf("the inactive capacity fact was not refused at the planned frontend boundary: %v", rejected)
	}
	p.Info.Types[source] = original
	c.checkDynamicByteCapacity()

	builtin := c.plannedFrontendFeatureFor(plannedBuiltinFallback, p)
	if builtin != selected {
		t.Fatal("the same exact plan must select the existing builtin fallback")
	}
	fn := f.Decls[len(f.Decls)-3].(*ast.FuncDecl)
	call := fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	e := Emitter{c: c, p: p}
	rejected = nil
	func() {
		defer func() { rejected = recover() }()
		_ = e.eval(call, nil)
	}()
	if r, ok := rejected.(Reject); !ok ||
		r.Detail != "parenthesized builtin is not lowered with os.Expand: len" {
		t.Fatalf("the existing typed builtin fallback guard was not selected: %v", rejected)
	}
	folded := f.Decls[len(f.Decls)-2].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0]
	if code := e.eval(folded, nil); code != "(3i64)" {
		t.Fatalf("a genuinely folded builtin must stay folded: %s", code)
	}
}

func TestStockOSExpandHelperUsesNativeOrderFence(t *testing.T) {
	// A normal in-bounds source view shares a binary expression with an
	// ordinary helper. Only the typed compiler guard runs in this test.
	src := closedStockExpandExample + `
func caller() string {
	source := "prefix"
	return source[:1] + render("$p")
}
`
	c, p, f, _ := checkedLocalContextTest(t, src)
	c.stockProcessOS = true
	e := Emitter{c: c, p: p}
	if e.needsNativeOrderFence() {
		t.Fatal("the legacy graph must remain outside this feature's fence")
	}
	c.stockOSExpand = c.planStockOSExpandBinding(p, f, f.Imports[0])
	if c.stockOSExpand == nil || len(c.stockOSExpand.calls) != 1 || !e.needsNativeOrderFence() {
		t.Fatal("the one checked Expand site should select the existing native order fence")
	}
	caller := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	expr := caller.Body.List[1].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
	relay := expr.Y.(*ast.CallExpr)
	if e.diffOperandAdapter(relay) != "" {
		t.Fatal("the ordinary helper is not itself the exact Expand call")
	}
	var rejected any
	func() {
		defer func() { rejected = recover() }()
		_ = e.eval(expr, nil)
	}()
	if r, ok := rejected.(Reject); !ok ||
		r.Detail != "binary operands mix calls with potentially trapping operands" {
		t.Fatalf("the ordinary helper did not carry the existing sibling-order check: %v", rejected)
	}
}
