package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const typedIRPrivatePathJoinFixture = `package main

import "path"

func main() {
	parts := []string{"α", "", "beta", "..", "世界"}
	println(path.Join(parts...))
	println(path.Join("/a", ".", "x", "..", "λ"))
	println(path.Join("a", "/b", "c"))
	println(path.Join("", ""))
	println(path.Join("a\\b", "c"))
	println(path.Join())
}
`

// Selected source and physical geometry only: this grants no path startup,
// call, filesystem capability, or runtime implementation.
func TestTypedIRPrivateCanonicalPathJoinGeometry(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	dir := t.TempDir()
	for name, body := range map[string]string{"main.go": typedIRPrivatePathJoinFixture, "go.mod": "module example.test/ordinary_path_join\n\ngo 1.26.3\n"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	before := typedIRFlagOrdinaryTree(t, dir)
	defer func() {
		if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
			t.Fatal("different untouched source")
		}
	}()
	p, e := loadTypedIR(dir, ".", "omit")
	if e != nil {
		t.Fatal(e)
	}
	var source *Package
	for _, row := range p.Packages[1:] {
		if row.Source != nil && row.Source.Type != nil && row.Source.Type.Path() == "example.test/ordinary_path_join" {
			source = row.Source
		}
	}
	if source == nil || source.Info == nil || len(source.Type.Imports()) != 1 {
		t.Fatal("different actual ordinary checked source")
	}
	canonical, e := typedIRFlagBoundaryCanonicalStock(p, "path")
	if e != nil || canonical == nil || source.Type.Imports()[0] != canonical {
		t.Fatal("different actual canonical path", e)
	}
	target, ok := canonical.Scope().Lookup("Join").(*types.Func)
	if !ok || target.Origin() != target || target.Type().(*types.Signature).Recv() != nil || !irStdSignature(typedIRStockCallableSignature(target.Type()), true, []types.Type{types.NewSlice(types.Typ[types.String])}, []types.Type{types.Typ[types.String]}) {
		t.Fatal("different actual canonical variadic Join")
	}

	type selectedOwner struct {
		pkg   *types.Package
		info  *types.Info
		files []*ast.File
		fs    *token.FileSet
	}
	selected := map[string]selectedOwner{}
	for _, row := range []struct {
		path string
		pins map[string]string
	}{
		{"path", map[string]string{
			"path.go":  "0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c",
			"match.go": "0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959"}},
	} {
		fs := token.NewFileSet()
		files, receipt, e := typedIRMathPureSelected(p.StockProfile, row.path, row.pins, fs)
		if e != nil || len(files) != len(row.pins) {
			t.Fatal("different actual selected source", row.path, e)
		}
		info := typedIRMathPureInfo()
		cfg := types.Config{Importer: p.Compiler.ext, GoVersion: p.StockProfile.GoVersion, Sizes: p.GoSizes}
		checked, e := cfg.Check(row.path, fs, files, info)
		if e != nil || checked == nil || !checked.Complete() || checked == canonical {
			t.Fatal("different independent selected checker", row.path, e)
		}
		meta := p.StockProfile.packages[row.path]
		deps := []string{}
		for _, dep := range checked.Imports() {
			deps = append(deps, dep.Path())
		}
		if !typedIRStockInventorySameSet(meta.Imports, deps) || !typedIRStockInventorySameSet(deps, []string{"errors", "internal/bytealg", "unicode/utf8"}) {
			t.Fatal("different actual selected import roster", row.path, meta.Imports, deps)
		}
		t.Logf("ACTUAL_PATH_SELECTED path=%s files=%d root=%s deps=%v initializers=%d", row.path, len(files), receipt.root, deps, len(info.InitOrder))
		if len(info.InitOrder) != 1 {
			t.Fatal("different actual initializer count", len(info.InitOrder))
		}
		x := info.InitOrder[0]
		if x == nil || x.Rhs == nil || len(x.Lhs) != 1 || x.Lhs[0] != checked.Scope().Lookup("ErrBadPattern") {
			t.Fatal("different actual sentinel initializer")
		}
		c, ok := x.Rhs.(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			t.Fatal("different actual sentinel call")
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok {
			t.Fatal("different actual sentinel callee")
		}
		f, ok := info.Uses[sel.Sel].(*types.Func)
		if !ok || f.Pkg() == nil || f.Pkg().Path() != "errors" || f.Pkg().Scope().Lookup("New") != f {
			t.Fatal("different actual errors.New sentinel")
		}
		t.Logf("ACTUAL_PATH_INIT path=%s lhs=%v rhs=%T callee=%s", row.path, x.Lhs, x.Rhs, f)
		selected[row.path] = selectedOwner{checked, info, files, fs}
	}
	sentinelUses := 0
	joinUses := 0
	for _, obj := range source.Info.Uses {
		if obj == nil || obj.Pkg() != canonical {
			continue
		}
		if obj == target {
			joinUses++
		} else if obj == canonical.Scope().Lookup("ErrBadPattern") {
			sentinelUses++
		} else {
			t.Fatal("different direct canonical use", obj)
		}
	}
	if sentinelUses != 0 || joinUses != 6 {
		t.Fatal("different user occurrence roster", sentinelUses, joinUses)
	}
	t.Logf("ACTUAL_PATH_USER_USES join=%d sentinel=%d", joinUses, sentinelUses)
	// Observe the selected Join -> Clean -> private lazybuf geometry only.
	for _, row := range []struct {
		path, name, file string
		edges            []string
	}{
		{"path", "Join", "path.go", []string{"path.Clean"}},
		{"path", "Clean", "path.go", []string{"path.append", "path.index", "path.string"}},
	} {
		owner := selected[row.path]
		f, ok := owner.pkg.Scope().Lookup(row.name).(*types.Func)
		if !ok {
			t.Fatal("missing selected callable", row)
		}
		var decl *ast.FuncDecl
		for _, file := range owner.files {
			for _, raw := range file.Decls {
				if x, ok := raw.(*ast.FuncDecl); ok && owner.info.Defs[x.Name] == f {
					if decl != nil {
						t.Fatal("duplicate selected declaration", row)
					}
					decl = x
				}
			}
		}
		if decl == nil || decl.Body == nil || filepath.Base(owner.fs.Position(decl.Pos()).Filename) != row.file {
			t.Fatal("different selected callable body", row)
		}
		calls := map[string]int{}
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			var obj types.Object
			switch x := ast.Unparen(c.Fun).(type) {
			case *ast.Ident:
				obj = owner.info.Uses[x]
			case *ast.SelectorExpr:
				obj = owner.info.Uses[x.Sel]
			}
			if f, ok := obj.(*types.Func); ok && f.Pkg() != nil {
				calls[f.Pkg().Path()+"."+f.Name()]++
			}
			return true
		})
		for _, edge := range row.edges {
			if calls[edge] == 0 {
				t.Fatal("missing actual selected call", row, edge, calls)
			}
		}
		t.Logf("ACTUAL_PATH_BODY path=%s name=%s calls=%v", row.path, row.name, calls)
	}
	b, e := prepareTypedIRReachableFunctions(p)
	if e != nil || b == nil || b.Graph == nil {
		t.Fatal("actual ordinary graph", e)
	}
	if e = lowerTypedIRInstances(p, b); e != nil {
		t.Fatal("actual ordinary lower", e)
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Body == nil {
		t.Fatal("missing actual entry")
	}
	defs := map[IRValueID]IRInstr{}
	for _, block := range entry.Blocks[1:] {
		for _, i := range block.Instrs {
			for _, v := range i.Results {
				if _, ok := defs[v]; ok {
					t.Fatal("duplicate physical producer")
				}
				defs[v] = i
			}
		}
	}
	calls := []*ast.CallExpr{}
	ast.Inspect(entry.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if ok && source.Info.Uses[sel.Sel] == target && source.Info.Selections[sel] == nil {
			calls = append(calls, c)
		}
		return true
	})
	if len(calls) != 6 {
		t.Fatal("different actual source Join roster", len(calls))
	}
	physical := 0
	for _, c := range calls {
		ref, ok := b.Graph.Resolve(entry.Instance, c.Fun)
		if !ok || ref.Origin != target {
			t.Fatal("different actual checked Join origin", ok)
		}
		matches := 0
		for _, block := range entry.Blocks[1:] {
			for j, i := range block.Instrs {
				if i.Op != IRCall || i.Span != p.SpanNode(c) || i.Callee != 0 || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) || p.Symbols[i.Symbol].Object != target {
					continue
				}
				if len(i.Results) != 1 {
					t.Fatal("different actual result count")
				}
				ty, e := irInterfaceValueType(p, entry, i.Results[0])
				if e != nil || !types.Identical(ty, types.Typ[types.String]) {
					t.Fatal("different actual result type", ty, e)
				}
				producers := []string{}
				for _, v := range i.Inputs {
					q, ok := defs[v]
					if !ok {
						t.Fatal("missing actual operand producer", v)
					}
					ty, e := irInterfaceValueType(p, entry, v)
					if e != nil || ty == nil {
						t.Fatal("missing physical operand type", e)
					}
					producers = append(producers, fmt.Sprintf("%s:%v", ty, q.Op))
				}
				matches++
				physical++
				t.Logf("ACTUAL_PATH_PHYSICAL block=%d index=%d source_ellipsis=%v spread=%v ellipsis=%v inputs=%v producers=%v", block.ID, j, c.Ellipsis.IsValid(), i.Spread, i.Ellipsis, i.Inputs, producers)
			}
		}
		if matches != 1 {
			t.Fatal("different actual Join physical call matches", matches)
		}
	}
	if physical != 6 || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 {
		t.Fatal("different source-only geometry", physical)
	}
	t.Log("ACTUAL_TYPED_PATH_JOIN_GEOMETRY selected=1 bodies=2 source_calls=6 physical=6 no_provider_no_runtime")
}
