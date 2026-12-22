package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLexicalRelPathGuardEvidence(t *testing.T) {
	// These are ordinary Go bodies; the test only uses parser, types and
	// the real compiler planner. No target is built or executed.
	const source = `package probe
import fp "path/filepath"

func rooted(base, target string) string {
	out, err := fp.Rel(fp.Join("", "/", base), fp.Dir(fp.Join("/", target, "leaf")))
	if err != nil { panic(err) }
	return out
}

func constant() string {
	out, err := fp.Rel("a/b", "a/b/c")
	if err != nil { panic(err) }
	return out
}

func userJoin(value string) string { return fp.Join("/", value) }

func unknownFirst(base, target string) string {
	out, err := fp.Rel(fp.Join(userJoin(base), "/", "child"), fp.Join("/", target))
	if err != nil { panic(err) }
	return out
}

func unsupportedSpread(parts []string) string {
	out, err := fp.Rel(fp.Join(append([]string{"/"}, parts...)...), "/root")
	if err != nil { panic(err) }
	return out
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "filepath-guard.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	files := []*ast.File{f}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check("probe", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Files: files, Info: info}
	c := &Compiler{pkgs: map[string]*Package{"probe": p}, standardLexicalFilepath: true}
	plan := &lexicalPathPlan{calls: map[*ast.CallExpr]lexicalPathKind{}}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if kind := c.lexicalPathKind(p, call); kind != "" {
				plan.calls[call] = kind
			}
		}
		return true
	})
	want := map[string]lexicalRelGuardProof{
		"rooted": lexicalRelBothRooted, "constant": lexicalRelConstant,
		"unknownFirst": lexicalRelUnproved, "unsupportedSpread": lexicalRelUnproved,
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		rule, check := want[fn.Name.Name]
		if !check {
			continue
		}
		call, actual := plan.proveRelGuard(p, fn.Body.List[0], fn.Body.List[1])
		if actual != rule || (call == nil) != (rule == lexicalRelUnproved) {
			t.Errorf("%s: got %v/%v, want rule %v", fn.Name.Name, call, actual, rule)
		}
		delete(want, fn.Name.Name)
	}
	if len(want) != 0 {
		t.Fatalf("some typed functions were not checked: %v", want)
	}
}
