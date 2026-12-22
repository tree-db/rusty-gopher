package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestLiteralInitRejectsDuplicateTaskSymbol(t *testing.T) {
	// The command compiles under "main" regardless of its selected import
	// path. A library with canonical path "main" must not share that symbol.
	// Construct the already checked graph here: stock Go separately refuses
	// compiling the analogous command which attempts to import "main".
	library := &Package{GoPackage: GoPackage{ImportPath: "main"}, Type: types.NewPackage("main", "rootpkg")}
	command := &Package{GoPackage: GoPackage{ImportPath: "main/cmd"}, Type: types.NewPackage("main/cmd", "main")}
	command.Type.SetImports([]*types.Package{library.Type})
	c := &Compiler{pkgs: map[string]*Package{"main": library, "main/cmd": command}}
	p := &closedPackageInitPlan{literalInits: map[*Package]*ast.FuncDecl{library: {}}}
	defer func() {
		diagnostic, ok := recover().(Reject)
		if !ok || diagnostic.Code != closedPackageInitFeature || diagnostic.Detail != "duplicate Go init task symbol: main..inittask" {
			t.Fatalf("want explicit task-symbol refusal, got %#v", diagnostic)
		}
	}()
	c.scheduleLiteralInitTasks(p, []*Package{library, command}, command)
}
