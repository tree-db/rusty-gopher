package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
)

// Only the separate, nonescaping finite Scanner projection consumes this
// receipt. It is not a no-work grant for an arbitrary bufio importer.
type typedIRLocalScannerStartup struct {
	program        *IRProgram
	profile        *typedIRStockProfile
	stock, strings *types.Package
	selected       [4]typedIRMathPureSelection
	stringsSource  *typedIRStringIndexSource
	ioSource       *typedIRStockInventoryReceipt
}

func authenticateTypedIRLocalScannerStartup(p *IRProgram, stock, strings *types.Package) (*typedIRLocalScannerStartup, error) {
	fail := func(s string) (*typedIRLocalScannerStartup, error) {
		return nil, fmt.Errorf("stock local Scanner source: %s", s)
	}
	if p == nil || p.StockProfile == nil || p.Compiler == nil || p.Compiler.ext == nil || p.GoSizes == nil || stock == nil || strings == nil || stock.Path() != "bufio" || strings.Path() != "strings" || !typedIRMathPureOrdinaryCommand(p, p.StockProfile) || len(p.Packages) != 2 {
		return fail("different actual ordinary selected source")
	}
	profile := p.StockProfile
	r := &typedIRLocalScannerStartup{program: p, profile: profile, stock: stock, strings: strings}
	var err error
	r.stringsSource, err = authenticateTypedIRStringIndexSource(p, strings)
	if err != nil {
		return nil, err
	}
	r.ioSource, err = authenticateTypedIRStockInventory(profile, typedIRStockIOSourceSpec())
	if err != nil {
		return nil, err
	}
	if _, err = authenticateTypedIRBytesSource(profile); err != nil {
		return nil, err
	}
	// The actual additional bufio/bytes branches cannot silently introduce
	// an unrelated startup dependency beyond the existing Reader closure.
	closure := map[string]bool{}
	var visit func(string) bool
	visit = func(path string) bool {
		if closure[path] {
			return true
		}
		closure[path] = true
		row, ok := profile.packages[path]
		if !ok || !row.Standard || !row.Goroot || row.ImportPath != path || row.ForTest != "" {
			return false
		}
		for from, to := range row.ImportMap {
			if from != to {
				return false
			}
		}
		for _, dep := range row.Imports {
			if !visit(dep) {
				return false
			}
		}
		return true
	}
	if !visit("strings") || !visit("io") {
		return fail("different existing Reader dependency closure")
	}
	for _, path := range []string{"bufio", "bytes"} {
		row, ok := profile.packages[path]
		if !ok || !row.Standard || !row.Goroot || row.ImportPath != path || row.ForTest != "" {
			return fail("different selected additional Scanner dependency")
		}
		for from, to := range row.ImportMap {
			if from != to {
				return fail("remapped selected Scanner dependency")
			}
		}
		for _, dep := range row.Imports {
			if path == "bufio" && dep == "bytes" {
				continue
			}
			if !closure[dep] {
				return fail("unowned additional Scanner startup dependency " + dep)
			}
		}
	}

	// The additional selected dependencies are exact, and every
	// initializer is independently checked. The existing strings/io
	// source inventories handle their already selected dependency route.
	specs := []struct {
		path  string
		pins  map[string]string
		names []string
	}{
		{"bufio", map[string]string{"bufio.go": "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b", "scan.go": "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"}, []string{"ErrInvalidUnreadByte", "ErrInvalidUnreadRune", "ErrBufferFull", "ErrNegativeCount", "errNegativeRead", "errNegativeWrite", "ErrTooLong", "ErrNegativeAdvance", "ErrAdvanceTooFar", "ErrBadReadCount", "ErrFinalToken", "errorRune"}},
		{"bytes", map[string]string{"bytes.go": "2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c", "buffer.go": "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119", "reader.go": "5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab", "iter.go": "628f8dc51af2c70325050c0125340ec01c6a7da84c53f2f5ae3ec040c7e5fc6f"}, []string{"ErrTooLarge", "errNegativeRead", "errUnreadByte", "asciiSpace"}},
		{"errors", map[string]string{"errors.go": "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e", "join.go": "87da7c120f71d17e37f110ae1dc6af6493ec841a22ee825e13a6a8024a014dba", "wrap.go": "098116636610ae87dd80e49c4dbe6a2b6c37918d7e1af35ded005be621d68a40"}, []string{"ErrUnsupported", "errorType"}},
		{"unicode/utf8", map[string]string{"utf8.go": "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"}, []string{"first", "acceptRanges"}},
	}
	for j, spec := range specs {
		fs := token.NewFileSet()
		files, receipt, e := typedIRMathPureSelected(profile, spec.path, spec.pins, fs)
		if e != nil {
			return nil, e
		}
		r.selected[j] = receipt
		if receipt.root != r.stringsSource.selections[0].root {
			return fail("different selected source root")
		}
		info := typedIRMathPureInfo()
		cfg := types.Config{Importer: p.Compiler.ext, GoVersion: profile.GoVersion, Sizes: p.GoSizes}
		pkg, e := cfg.Check(spec.path, fs, files, info)
		if e != nil || pkg == nil || !pkg.Complete() {
			return fail("different selected checked package " + spec.path)
		}
		deps := []string{}
		for _, dep := range pkg.Imports() {
			deps = append(deps, dep.Path())
		}
		if !typedIRStockInventorySameSet(profile.packages[spec.path].Imports, deps) {
			return fail("different selected imports " + spec.path)
		}
		if spec.path == "bufio" {
			for name, want := range map[string]int64{"startBufSize": 4096, "MaxScanTokenSize": 65536} {
				c, _ := pkg.Scope().Lookup(name).(*types.Const)
				if c == nil {
					return fail("missing selected Scanner bound")
				}
				v, ok := constant.Int64Val(c.Val())
				if !ok || v != want {
					return fail("different selected Scanner bound")
				}
			}
			selectedObj, _ := pkg.Scope().Lookup("Scanner").(*types.TypeName)
			if selectedObj == nil {
				return fail("missing selected scanner record")
			}
			ptr := types.NewPointer(selectedObj.Type())
			origins := map[string]*types.Func{}
			for _, name := range []string{"NewScanner", "ScanLines"} {
				origins[name], _ = pkg.Scope().Lookup(name).(*types.Func)
			}
			for _, name := range []string{"Scan", "Text", "Err"} {
				sel := types.NewMethodSet(ptr).Lookup(pkg, name)
				if sel != nil {
					origins[name], _ = sel.Obj().(*types.Func)
				}
			}
			for name, origin := range origins {
				if origin == nil {
					return fail("missing selected Scanner method")
				}
				var decl *ast.FuncDecl
				for _, file := range files {
					for _, raw := range file.Decls {
						if d, ok := raw.(*ast.FuncDecl); ok && info.Defs[d.Name] == origin {
							if decl != nil {
								return fail("duplicate selected Scanner body")
							}
							decl = d
						}
					}
				}
				if decl == nil || decl.Body == nil || filepath.Base(fs.Position(decl.Pos()).Filename) != "scan.go" {
					return fail("different selected Scanner method body")
				}
				if name == "NewScanner" {
					split, max := false, false
					ast.Inspect(decl.Body, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok {
							split = split || info.Uses[id] == origins["ScanLines"]
							max = max || info.Uses[id] == pkg.Scope().Lookup("MaxScanTokenSize")
						}
						return true
					})
					if !split || !max {
						return fail("different selected default Scanner constructor")
					}
				}
			}
		}
		if len(info.InitOrder) != len(spec.names) {
			return fail("different selected initializer count " + spec.path)
		}
		seen := map[string]bool{}
		names := map[string]bool{}
		for _, name := range spec.names {
			names[name] = true
		}
		for n, row := range info.InitOrder {
			if row == nil || row.Rhs == nil || len(row.Lhs) != 1 || row.Lhs[0] == nil || row.Lhs[0].Pkg() != pkg {
				return fail("different selected initializer owner")
			}
			name := row.Lhs[0].Name()
			if !names[name] || seen[name] || pkg.Scope().Lookup(name) != row.Lhs[0] {
				return fail("different selected initializer roster")
			}
			seen[name] = true
			if spec.path == "bufio" && name != spec.names[n] {
				return fail("different selected bufio initializer order")
			}
			switch name {
			case "errorRune":
				c, ok := ast.Unparen(row.Rhs).(*ast.CallExpr)
				if !ok || len(c.Args) != 1 || !types.Identical(info.TypeOf(row.Rhs), types.NewSlice(types.Typ[types.Byte])) {
					return fail("different selected scanner constant byte state")
				}
				v := info.Types[c.Args[0]].Value
				if v == nil || v.Kind() != constant.String {
					return fail("different selected scanner constant byte operand")
				}
			case "asciiSpace", "first", "acceptRanges":
				if !typedIRScannerConstantTable(info, row.Rhs) {
					return fail("different selected private constant table")
				}
			case "errorType":
				// Exact pinned errors.wrap.go metadata initializer only.
				// Its TypeOf/Elem result is private and no admitted Scanner
				// path enters errors.As/Is or observes this object.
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
					return fail("different canonical selected metadata call")
				}
			default:
				c, ok := ast.Unparen(row.Rhs).(*ast.CallExpr)
				if !ok || len(c.Args) != 1 {
					return fail("different selected error sentinel initializer")
				}
				var f *types.Func
				switch x := ast.Unparen(c.Fun).(type) {
				case *ast.Ident:
					f, _ = info.Uses[x].(*types.Func)
				case *ast.SelectorExpr:
					f, _ = info.Uses[x.Sel].(*types.Func)
				}
				if f == nil || f.Pkg() == nil || f.Pkg().Path() != "errors" || f.Pkg().Scope().Lookup("New") != f {
					return fail("different canonical selected error sentinel constructor")
				}
				v := info.Types[c.Args[0]].Value
				if v == nil || v.Kind() != constant.String {
					return fail("different selected sentinel text")
				}
			}
		}
	}
	return r, nil
}

func (r *typedIRLocalScannerStartup) same(a *typedIRLocalScannerStartup) bool {
	return r != nil && a != nil && r.program == a.program && r.profile == a.profile && r.stock == a.stock && r.strings == a.strings && r.selected == a.selected && r.stringsSource != nil && a.stringsSource != nil && *r.stringsSource == *a.stringsSource && reflect.DeepEqual(r.ioSource, a.ioSource)
}

// Only exact selected private fixed array/record constants; no evaluated calls.
func typedIRScannerConstantTable(info *types.Info, expr ast.Expr) bool {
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
				if v, ok := info.Uses[id].(*types.Var); !ok || !v.IsField() {
					return false
				}
			}
			elt = kv.Value
		}
		if !typedIRScannerConstantTable(info, elt) {
			return false
		}
	}
	return true
}
