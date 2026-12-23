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
