package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestZeroFieldWordDirectForwardEmission(t *testing.T) {
	for _, trial := range []struct {
		name, body string
		supported  bool
	}{
		{"same receiver reaches leaf", "return b.Leaf()", true},
		{"fresh receiver unsupported", "return B[T]{}.Leaf()", false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			fs := token.NewFileSet()
			src := "package proof; type B[T any] struct{};" +
				"func (b B[T]) Leaf() T { var v T; return v };" +
				"func (b B[T]) Forward() T { " + trial.body + " };" +
				"func Call() int { return B[int]{}.Forward() }"
			p, f := checkedZeroFieldTestPackage(t, fs, "proof", []byte(src), nil)
			p.GoPackage.ImportPath = "proof"
			p.Files = []*ast.File{f}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{"proof": p}, officialRundir: true}
			c.collectZeroFieldWordMethods()
			method := f.Decls[2].(*ast.FuncDecl)
			plan := c.zeroFieldWordMethods[p.Info.Defs[method.Name].(*types.Func).Origin()]
			if (plan != nil) != trial.supported {
				t.Fatalf("forward binding = %v; want %v", plan != nil, trial.supported)
			}
			if plan == nil {
				return
			}
			c.collectRecords()
			e := Emitter{c: c, p: p}
			body := e.emitZeroFieldWordMethod(method, plan)
			if !strings.Contains(body, "fn "+name("Forward")+"(self) -> i64") ||
				!strings.Contains(body, "self."+name("Leaf")+"()") {
				t.Fatalf("missing real receiver and leaf call: %s", body)
			}
		})
	}
}
