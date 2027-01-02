package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
)

// Selected path startup only for the separate checked lexical Join projection.
// The only path global is an immutable, unobserved sentinel; this does not
// admit Match, other exported path functions, errors state, or filesystem I/O.
type typedIRPathJoinStartup struct {
	program  *IRProgram
	profile  *typedIRStockProfile
	stock    *types.Package
	selected [3]typedIRMathPureSelection
	extra    []*typedIRStockInventoryReceipt
}

func typedIRPathJoinPins() map[string]string {
	return map[string]string{
		"path.go":  "0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c",
		"match.go": "0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959",
	}
}

func typedIRPathConstantTable(info *types.Info, expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	expr = ast.Unparen(expr)
	if info.Types[expr].Value != nil {
		return true
	}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok || info.TypeOf(lit) == nil {
		return false
	}
	switch info.TypeOf(lit).Underlying().(type) {
	case *types.Array, *types.Struct:
	default:
		return false
	}
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if info.Types[kv.Key].Value == nil {
				id, ok := kv.Key.(*ast.Ident)
				if !ok {
					return false
				}
				v, ok := info.Uses[id].(*types.Var)
				if !ok || !v.IsField() {
					return false
				}
			}
			elt = kv.Value
		}
		if !typedIRPathConstantTable(info, elt) {
			return false
		}
	}
	return true
}

func authenticateTypedIRPathJoinStartup(p *IRProgram, stock *types.Package) (*typedIRPathJoinStartup, error) {
	fail := func(s string) (*typedIRPathJoinStartup, error) {
		return nil, fmt.Errorf("stock lexical path.Join source: %s", s)
	}
	if p == nil || p.StockProfile == nil || p.Compiler == nil || p.Compiler.ext == nil || p.GoSizes == nil || stock == nil || stock.Path() != "path" || stock.Name() != "path" || !stock.Complete() ||
		p.packageIDs[stock] != 0 || !p.StockPaths["path"] || p.IntBits != 64 || len(p.Packages) != 2 || !typedIRMathPureOrdinaryCommand(p, p.StockProfile) {
		return fail("different actual ordinary selected source")
	}
	profile := p.StockProfile
	if profile.GoVersion != "go1.26.3" || profile.GoOS != "linux" || profile.GoArch != "amd64" || profile.GoAMD64 != "v1" || profile.GoFlags != "" || profile.GoExperiment != "" || os.Getenv("GOCOMPILEDEBUG") != "" || os.Getenv("GOEXPERIMENT") != "" {
		return fail("different selected ordinary target")
	}
	if _, e := typedIRPrivateInitRuntimeBaselineFacts(profile); e != nil {
		return nil, e
	}
	baseline, e := typedIRStockSortIntsClosure(profile, "runtime")
	if e != nil {
		return nil, e
	}
	wanted := typedIRStockSortIntsRuntimePaths()
	if len(baseline) != len(wanted) {
		return fail("different actual mandatory runtime closure")
	}
	for _, name := range wanted {
		if !baseline[name] {
			return fail("different actual mandatory runtime dependency " + name)
		}
	}
	full, e := typedIRStockSortIntsClosure(profile, "path")
	if e != nil {
		return nil, e
	}
	for name := range baseline {
		delete(full, name)
	}
	delta := []string{"path", "errors", "unicode/utf8", "internal/reflectlite", "internal/unsafeheader"}
	if len(full) != len(delta) {
		return fail("different actual lexical startup dependency delta")
	}
	for _, name := range delta {
		if !full[name] {
			return fail("different actual lexical startup dependency " + name)
		}
	}
	deps := map[string][]string{"path": {"errors", "internal/bytealg", "unicode/utf8"}, "errors": {"internal/reflectlite", "unsafe"}, "unicode/utf8": nil, "internal/reflectlite": {"internal/abi", "internal/goarch", "internal/unsafeheader", "runtime", "unsafe"}, "internal/unsafeheader": {"unsafe"}}
	for name, want := range deps {
		m := profile.packages[name]
		if !typedIRStockInventorySameSet(m.Imports, want) || len(m.ImportMap) != 0 {
			return fail("different direct selected dependency " + name)
		}
	}
	r := &typedIRPathJoinStartup{program: p, profile: profile, stock: stock}
	// Exact already authenticated reflectlite private zero-only annotation
	// and unsafeheader inert declarations. No reflection operation is exposed.
	dummy := 0
	for _, spec := range typedIRStockSortIntsSpecs() {
		if spec.path != "internal/reflectlite" && spec.path != "internal/unsafeheader" {
			continue
		}
		var assembly map[string]string
		if spec.path == "internal/reflectlite" {
			assembly = map[string]string{"asm.s": "f92c821a60f978ed528d1bfe5846212b5047eba1628f7735abcd95e9f444e9e5"}
		}
		receipt, e := authenticateTypedIRStockInventoryWithCommentAssembly(profile, spec, assembly)
		if e != nil {
			return nil, e
		}
		r.extra = append(r.extra, receipt)
		_, files, e := typedIRPrivateInitParseSelected(profile, spec, receipt)
		if e != nil {
			return nil, e
		}
		for _, file := range files {
			for _, group := range file.Comments {
				for _, c := range group.List {
					if len(c.Text) >= 5 && c.Text[:5] == "//go:" && !(spec.path == "internal/reflectlite" && c.Text == "//go:noescape") {
						return fail("unexpected lexical dependency directive")
					}
				}
			}
			for _, raw := range file.Decls {
				switch d := raw.(type) {
				case *ast.GenDecl:
					if d.Tok != token.VAR {
						continue
					}
					if spec.path != "internal/reflectlite" || len(d.Specs) != 1 {
						return fail("unexpected lexical dependency variable")
					}
					v, ok := d.Specs[0].(*ast.ValueSpec)
					if !ok || len(v.Names) != 1 || v.Names[0].Name != "dummy" || len(v.Values) != 0 {
						return fail("different private reflectlite zero-only variable")
					}
					shape, ok := v.Type.(*ast.StructType)
					if !ok || shape.Fields == nil || len(shape.Fields.List) != 2 || !typedIRStockSortIntsField("b", shape.Fields.List[0]) || !typedIRStockSortIntsField("x", shape.Fields.List[1]) {
						return fail("different private reflectlite zero-only annotation")
					}
					dummy++
				case *ast.FuncDecl:
					if d.Recv == nil && d.Name.Name == "init" || d.Body == nil && spec.path != "internal/reflectlite" {
						return fail("unmodeled lexical dependency declaration")
					}
				default:
					return fail("unexpected lexical dependency declaration")
				}
			}
		}
	}
	if len(r.extra) != 2 || dummy != 1 {
		return fail("different private dependency source roster")
	}
	for j, spec := range []struct {
		path string
		pins map[string]string
		vars []string
	}{
		{"path", typedIRPathJoinPins(), []string{"ErrBadPattern"}},
		{"errors", typedIRStockErrorsSourceSpec().sources, []string{"ErrUnsupported", "errorType"}},
		{"unicode/utf8", map[string]string{"utf8.go": "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"}, []string{"first", "acceptRanges"}},
	} {
		fs := token.NewFileSet()
		files, selection, e := typedIRMathPureSelected(profile, spec.path, spec.pins, fs)
		if e != nil {
			return nil, e
		}
		r.selected[j] = selection
		if selection.root != r.selected[0].root {
			return fail("different selected lexical source root")
		}
		if spec.path == "path" {
			if e := authenticateTypedIRByteSearchDependencySelection(profile, selection.root, filepath.Join(selection.root, "src", "internal", "bytealg"), ""); e != nil {
				return nil, e
			}
		}
		info := typedIRMathPureInfo()
		cfg := types.Config{Importer: p.Compiler.ext, GoVersion: profile.GoVersion, Sizes: p.GoSizes}
		pkg, e := cfg.Check(spec.path, fs, files, info)
		if e != nil || pkg == nil || !pkg.Complete() || pkg == stock {
			return fail("different independent selected source " + spec.path)
		}
		actualDeps := []string{}
		for _, dep := range pkg.Imports() {
			actualDeps = append(actualDeps, dep.Path())
		}
		if !typedIRStockInventorySameSet(actualDeps, deps[spec.path]) {
			return fail("different checked selected dependencies " + spec.path)
		}
		if len(info.InitOrder) != len(spec.vars) {
			return fail("different selected initializer count " + spec.path)
		}
		seen := map[string]bool{}
		for _, row := range info.InitOrder {
			if row == nil || row.Rhs == nil || len(row.Lhs) != 1 || row.Lhs[0] == nil || row.Lhs[0].Pkg() != pkg || pkg.Scope().Lookup(row.Lhs[0].Name()) != row.Lhs[0] {
				return fail("different lexical initializer owner")
			}
			name := row.Lhs[0].Name()
			ok := false
			for _, want := range spec.vars {
				ok = ok || want == name
			}
			if !ok || seen[name] {
				return fail("different lexical initializer roster")
			}
			seen[name] = true
			switch name {
			case "first", "acceptRanges":
				if !typedIRPathConstantTable(info, row.Rhs) {
					return fail("different selected private utf8 constant table")
				}
			case "errorType":
				outer, ok := ast.Unparen(row.Rhs).(*ast.CallExpr)
				if !ok || len(outer.Args) != 0 {
					return fail("different selected private error metadata")
				}
				sel, ok := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Elem" || info.Selections[sel] == nil {
					return fail("different selected error metadata projection")
				}
				inner, ok := ast.Unparen(sel.X).(*ast.CallExpr)
				if !ok || len(inner.Args) != 1 {
					return fail("different selected error metadata input")
				}
				fun, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr)
				if !ok {
					return fail("different selected metadata call")
				}
				f, _ := info.Uses[fun.Sel].(*types.Func)
				if f == nil || f.Pkg() == nil || f.Pkg().Path() != "internal/reflectlite" || f.Pkg().Scope().Lookup("TypeOf") != f {
					return fail("different selected metadata operation")
				}
			default:
				c, ok := ast.Unparen(row.Rhs).(*ast.CallExpr)
				if !ok || len(c.Args) != 1 {
					return fail("different selected sentinel initializer")
				}
				var f *types.Func
				switch x := ast.Unparen(c.Fun).(type) {
				case *ast.Ident:
					f, _ = info.Uses[x].(*types.Func)
				case *ast.SelectorExpr:
					f, _ = info.Uses[x.Sel].(*types.Func)
				}
				if f == nil || f.Pkg() == nil || f.Pkg().Path() != "errors" || f.Pkg().Scope().Lookup("New") != f {
					return fail("different selected sentinel constructor")
				}
				v := info.Types[c.Args[0]].Value
				if v == nil || v.Kind() != constant.String {
					return fail("different selected sentinel text")
				}
				if name == "ErrBadPattern" && constant.StringVal(v) != "syntax error in pattern" {
					return fail("different path sentinel text")
				}
			}
		}
		if spec.path == "path" {
			join, _ := pkg.Scope().Lookup("Join").(*types.Func)
			clean, _ := pkg.Scope().Lookup("Clean").(*types.Func)
			actual, _ := stock.Scope().Lookup("Join").(*types.Func)
			if !typedIRPathJoinSignature(join) || !typedIRPathJoinSignature(actual) || !types.Identical(join.Type(), actual.Type()) || clean == nil || !irStdSignature(typedIRStockCallableSignature(clean.Type()), false, []types.Type{types.Typ[types.String]}, []types.Type{types.Typ[types.String]}) {
				return fail("different selected lexical signatures")
			}
			var joinDecl, cleanDecl *ast.FuncDecl
			for _, file := range files {
				for _, raw := range file.Decls {
					if d, ok := raw.(*ast.FuncDecl); ok {
						if info.Defs[d.Name] == join {
							joinDecl = d
						}
						if info.Defs[d.Name] == clean {
							cleanDecl = d
						}
					}
				}
			}
			if joinDecl == nil || cleanDecl == nil || joinDecl.Body == nil || cleanDecl.Body == nil || filepath.Base(fs.Position(joinDecl.Pos()).Filename) != "path.go" || filepath.Base(fs.Position(cleanDecl.Pos()).Filename) != "path.go" {
				return fail("different selected lexical bodies")
			}
			// Pin the exact private local-only implementation; runtime projection
			// must not enter Match, ErrBadPattern, or any selected external operation.
			for _, d := range []*ast.FuncDecl{joinDecl, cleanDecl} {
				valid := true
				calls := map[types.Object]int{}
				ast.Inspect(d.Body, func(n ast.Node) bool {
					if !valid {
						return false
					}
					switch x := n.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						valid = false
						return false
					case *ast.CallExpr:
						var obj types.Object
						switch f := ast.Unparen(x.Fun).(type) {
						case *ast.Ident:
							obj = info.Uses[f]
						case *ast.SelectorExpr:
							obj = info.Uses[f.Sel]
						}
						if obj != nil {
							calls[obj]++
							if obj.Pkg() != nil && obj.Pkg() != pkg {
								valid = false
								return false
							}
						}
					case *ast.Ident:
						obj := info.Uses[x]
						if obj == nil || obj.Pkg() == nil {
							return true
						}
						if obj.Pkg() != pkg {
							valid = false
							return false
						}
						if obj.Parent() == pkg.Scope() && obj != clean && obj != pkg.Scope().Lookup("lazybuf") {
							valid = false
							return false
						}
					}
					return true
				})
				if !valid || d == joinDecl && calls[clean] != 1 {
					return fail("different selected local-only lexical body")
				}
			}
		}
	}
	return r, nil
}
func (r *typedIRPathJoinStartup) same(a *typedIRPathJoinStartup) bool {
	return r != nil && a != nil && r.program == a.program && r.profile == a.profile && r.stock == a.stock && r.selected == a.selected && reflect.DeepEqual(r.extra, a.extra)
}
