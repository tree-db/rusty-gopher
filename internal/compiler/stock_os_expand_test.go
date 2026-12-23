package compiler

import (
	"go/ast"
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
