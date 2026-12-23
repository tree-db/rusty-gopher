//go:build gojq_original_argv_qualification

package compiler

import (
	"crypto/sha1"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Called by the already pinned full command load. This is a typed source
// receipt for the same original graph, not another Go build or translation,
// not a renamed/extracted fixture, and not an app qualification result.
func auditOriginalGoJQClosedSourceShapes(t *testing.T, c *Compiler) {
	t.Helper()
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" || len(p.GoFiles) != len(p.Files) {
		t.Fatal("expected original GoJQ checked production graph")
	}
	pinned := map[string]string{
		"compiler.go": "cea452e3f16d192fa74315a413b055912be0729d",
		"func.go":     "dcfaa5d505cf8fd518340184ee643075c9f4174a",
		"parser.go":   "5a0dfdc776f078f8eeeb7c48d4e565d70cca5b12",
		"release.go":  "7bbf77e61aaa52e1029e4a8cf81b270ba400fa05",
	}
	var compilerFile *ast.File
	seen := 0
	generate, diagnostics, build := 0, 0, 0
	for i, f := range p.Files {
		name := p.GoFiles[i]
		if name == "debug.go" {
			t.Fatal("actual GoJQ baseline must use the normal release selection")
		}
		want := pinned[name]
		if want == "" {
			continue
		}
		physical := c.fs.File(f.Package)
		if physical == nil || physical.Name() != filepath.Join(c.root, name) ||
			!c.explicitInitSelectedFile(p, i, f) || !c.checkExplicitInitComments(p, i, f) {
			t.Fatalf("original GoJQ physical input or comment domain lost: %s", name)
		}
		raw, err := os.ReadFile(physical.Name())
		if err != nil || fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))) != want {
			t.Fatalf("original GoJQ input %s does not match pinned complete blob: %v", name, err)
		}
		seen++
		if name == "compiler.go" {
			compilerFile = f
		}
		for _, group := range f.Comments {
			for _, cm := range group.List {
				switch {
				case name == "func.go" && strings.HasPrefix(cm.Text, "//go:generate "):
					generate++
				case name == "parser.go" && strings.HasPrefix(cm.Text, "//line "):
					if c.fs.PositionFor(cm.Pos(), false).Filename != physical.Name() {
						t.Fatal("adjusted original parser diagnostic filename was treated as physical source")
					}
					diagnostics++
				case name == "release.go" && cm.Text == "//go:build !gojq_debug":
					build++
				}
			}
		}
	}
	if seen != len(pinned) || compilerFile == nil || generate != 1 || diagnostics != 129 || build != 1 {
		t.Fatalf("original directive receipt files=%d generation=%d line=%d build=%d", seen, generate, diagnostics, build)
	}
	t.Logf("original GoJQ closed source: %d exact physical files, %d inert generator, %d diagnostic lines, %d already selected legacy build", seen, generate, diagnostics, build)
	ignored := false
	for _, name := range p.IgnoredGoFiles {
		ignored = ignored || name == "debug.go"
	}
	if !ignored {
		t.Fatal("Go loader did not record the actual debug-only peer as ignored")
	}

	expectedAppends := map[string]int{"funcBuiltins": 3, "listModuleDefs": 1}
	found := map[*types.Named]bool{}
	for _, raw := range compilerFile.Decls {
		f, _ := raw.(*ast.FuncDecl)
		if f == nil || expectedAppends[f.Name.Name] == 0 {
			continue
		}
		plan := planClosedLexicalPointerSort(c, p, f)
		if plan == nil || plan.ptrType == nil || plan.sortSite == nil || plan.sortCall == nil ||
			found[plan.ptrType] || c.indexedSortSlices[plan.sortCall] != nil {
			t.Fatalf("original scoped pointer producer %s did not retain a distinct private plan", f.Name.Name)
		}
		found[plan.ptrType] = true
		e := Emitter{c: c, p: p, ownedLexicalRecords: plan}
		appends, arity := 0, 0
		for n := range ast.Preorder(f.Body) {
			x, _ := n.(*ast.CallExpr)
			if x == nil || len(x.Args) == 0 {
				continue
			}
			if id, _ := ast.Unparen(x.Fun).(*ast.Ident); id != nil && p.Info.Uses[id] == types.Universe.Lookup("append") &&
				lexicalPointerID(p, x.Args[0], plan.sortSite.data) != nil {
				appends++
			}
			if fn := c.standardImportedFunc(p, x); fn != nil && fn.Pkg().Path() == "strconv" && fn.Name() == "Itoa" &&
				e.closedStartupItoaOperand(x.Args[0]) {
				arity++
			}
		}
		if appends != expectedAppends[f.Name.Name] || arity != 1 || c.fs.PositionFor(plan.sortCall.Pos(), false).Filename != filepath.Join(c.root, "compiler.go") {
			t.Fatalf("original %s sort contour append sites=%d arity reads=%d", f.Name.Name, appends, arity)
		}
		owner := p.Info.Defs[f.Name].(*types.Func)
		sig := owner.Type().(*types.Signature)
		if f.Name.Name == "funcBuiltins" && (sig.Recv() == nil || f.Recv == nil) ||
			f.Name.Name == "listModuleDefs" && (sig.Recv() != nil || f.Recv != nil) {
			t.Fatal("original compiler declaration root changed")
		}
		t.Logf("original GoJQ lexical identity pos=%d root=%s fresh append sites=%d live Less closure plus post-sort Itoa",
			token.Pos(plan.ptrType.Obj().Pos()), f.Name.Name, appends)
	}
	if len(found) != len(expectedAppends) {
		t.Fatal("untouched original pointer sort root missing")
	}
}
