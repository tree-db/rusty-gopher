package compiler

import (
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type rustLayout struct {
	Schema   string              `json:"schema"`
	Layout   string              `json:"layout"`
	Packages []rustLayoutPackage `json:"packages"`
	Files    []rustLayoutFile    `json:"files"`
	Symbols  []rustLayoutSymbol  `json:"symbols"`
	modules  map[string]string
	leaves   map[*token.File]string
	objects  map[types.Object]string
}
type rustLayoutPackage struct {
	GoPackage  string `json:"go_package"`
	RustModule string `json:"rust_module"`
}
type rustLayoutFile struct {
	Go         string `json:"go"`
	Rust       string `json:"rust"`
	RustModule string `json:"rust_module"`
	GoPackage  string `json:"go_package"`
}
type rustLayoutSymbol struct {
	ID        string `json:"id"`
	GoPackage string `json:"go_package"`
	Go        string `json:"go"`
	GoName    string `json:"go_name"`
	Line      int    `json:"line"`
	Column    int    `json:"column"`
	RustName  string `json:"rust_name"`
	Kind      string `json:"kind"`
}

func readableSnake(s string) string {
	r := []rune(s)
	var out strings.Builder
	underscore := func() {
		if out.Len() != 0 && !strings.HasSuffix(out.String(), "_") {
			out.WriteByte('_')
		}
	}
	for i, ch := range r {
		switch {
		case ch >= 'A' && ch <= 'Z':
			if i > 0 && (unicode.IsLower(r[i-1]) || unicode.IsDigit(r[i-1]) || unicode.IsUpper(r[i-1]) && i+1 < len(r) && unicode.IsLower(r[i+1])) {
				underscore()
			}
			out.WriteRune(unicode.ToLower(ch))
		case ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9':
			out.WriteRune(ch)
		case ch > 127 && (unicode.IsLetter(ch) || unicode.IsDigit(ch)):
			underscore()
			out.WriteByte('u')
			out.WriteString(strconv.FormatInt(int64(ch), 16))
			out.WriteByte('_')
		default:
			underscore()
		}
	}
	n := strings.TrimRight(out.String(), "_")
	if n == "" {
		n = "symbol"
	}
	if n[0] >= '0' && n[0] <= '9' {
		n = "n_" + n
	}
	return n
}
func readableRustKeyword(s string) bool {
	return strings.Contains(" as break const continue crate else enum extern false fn for if impl in let loop match mod move mut pub ref return self static struct super trait true type unsafe use where while async await dyn abstract become box do final macro override priv typeof unsized virtual yield try gen union macro_rules raw safe ", " "+s+" ")
}
func claimReadable(base, key string, used map[string]bool) string {
	n := base
	if readableRustKeyword(n) {
		n += "_"
	}
	if used[n] {
		n += "_" + rnd(key)[:6]
		for used[n] {
			n += "_"
		}
	}
	used[n] = true
	return n
}
func readableKind(o types.Object) string {
	switch x := o.(type) {
	case *types.Func:
		return "function"
	case *types.Var:
		return "binding"
	case *types.Const:
		if x.Parent() == x.Pkg().Scope() &&
			!untypedIntegerOutsideDefault(x.Type(), x.Val()) && (x.Exported() || !goStr(x.Type())) {
			return "constant"
		}
	}
	return ""
}
func (c *Compiler) readableName(o types.Object, spelling string) string {
	if c.rustLayout != nil && c.rustLayout.objects[o] != "" {
		return c.rustLayout.objects[o]
	}
	return name(spelling)
}
func (c *Compiler) layoutPackage(k string) string {
	if c.rustLayout != nil {
		return c.rustLayout.modules[k]
	}
	return packageName(k)
}

// Package modules are the public lookup boundary; their private leaf
// modules correspond to physical source files.
func (c *Compiler) layoutModuleFile(module string) (file, leafPrefix string) {
	if c.rustLayout != nil {
		return module + "/mod.rs", "../"
	}
	return "groups/" + module + "/mod.rs", "../../"
}

func (c *Compiler) layoutLeaf(file *token.File, rel string) string {
	if c.rustLayout != nil {
		return c.rustLayout.leaves[file]
	}
	return "f_" + rnd(rel)
}

func (c *Compiler) layoutPackageMember(packageKey string, object types.Object, fallback string) string {
	return c.layoutPackage(packageKey) + "::" + c.readableName(object, fallback)
}

func (c *Compiler) planReadableLayout() {
	l := &rustLayout{Schema: "go2rust-rust-layout/v1", Layout: "readable", modules: map[string]string{}, leaves: map[*token.File]string{}, objects: map[types.Object]string{}}
	c.rustLayout = l
	keys := c.keys()
	mods := map[string]bool{"groups": true, "ported": true, "main": true, "lib": true, "std": true, "core": true}
	rel := func(f *ast.File) string {
		s, _ := filepath.Rel(c.root, c.fs.File(f.Pos()).Name())
		return filepath.ToSlash(s)
	}
	add := func(k string, o types.Object, used map[string]bool) {
		if o == nil || o.Pos() == 0 || o.Name() == "_" || o.Name() == "" || l.objects[o] != "" {
			return
		}
		// Go test entrypoints expose a synthetic Rust harness, not a
		// source-shaped *testing.T argument binding.
		if v, ok := o.(*types.Var); ok && standardTestT(v.Type()) {
			return
		}
		kind := readableKind(o)
		if kind == "" {
			return
		}
		p := c.fs.PositionFor(o.Pos(), false)
		g, _ := filepath.Rel(c.root, p.Filename)
		g = filepath.ToSlash(g)
		base := readableSnake(o.Name())
		if kind == "constant" {
			base = strings.ToUpper(base)
		}
		key := k + "\x00" + g + "\x00" + kind + "\x00" + o.Name() + "\x00" + strconv.Itoa(p.Offset)
		n := claimReadable(base, key, used)
		l.objects[o] = n
		l.Symbols = append(l.Symbols, rustLayoutSymbol{rnd(key), k, g, o.Name(), p.Line, p.Column, n, kind})
	}
	for _, k := range keys {
		p := c.pkgs[k]
		base := readableSnake(p.Name)
		if p.Name == "main" {
			base = readableSnake(path.Base(k))
		}
		// Runtime modules all reserve go_* and runtime entrypoint names.
		if strings.HasPrefix(base, "go_") {
			base = "pkg_" + base
		}
		pm := claimReadable(base, k, mods)
		l.modules[k] = pm
		l.Packages = append(l.Packages, rustLayoutPackage{k, pm})
		files := append([]*ast.File(nil), p.Files...)
		sort.Slice(files, func(i, j int) bool { return rel(files[i]) < rel(files[j]) })
		top := map[string]bool{"std": true, "core": true}
		for _, f := range files {
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.FuncDecl:
					add(k, p.Info.Defs[n.Name], top)
				case *ast.GenDecl:
					if n.Tok == token.CONST {
						for _, spec := range n.Specs {
							for _, id := range spec.(*ast.ValueSpec).Names {
								add(k, p.Info.Defs[id], top)
							}
						}
					}
				}
			}
		}
		for _, f := range files {
			g := rel(f)
			leaf := claimReadable(readableSnake(strings.TrimSuffix(path.Base(g), ".go")), k+"\x00"+g, top)
			l.leaves[c.fs.File(f.Pos())] = leaf
			l.Files = append(l.Files, rustLayoutFile{g, "src/ported/" + strings.TrimSuffix(g, ".go") + ".rs", pm + "::" + leaf, k})
		}
		for _, f := range files {
			recurrences := c.readableRecurrencesFor(k, p, f)
			for _, raw := range f.Decls {
				fn, ok := raw.(*ast.FuncDecl)
				if !ok {
					continue
				}
				used := map[string]bool{}
				for name := range top {
					used[name] = true
				}
				ast.Inspect(fn, func(node ast.Node) bool {
					// The continuation machine has no Rust parameters for
					// the discarded declaration and literal signatures.
					switch x := node.(type) {
					case *ast.FuncType:
						if recurrences.signatures[x] {
							return false
						}
					case *ast.FuncLit:
						if recurrences.literals[x] {
							return false
						}
					}
					if id, ok := node.(*ast.Ident); ok {
						if o, ok := p.Info.Defs[id].(*types.Var); ok {
							add(k, o, used)
						}
					}
					return true
				})
			}
		}
	}
}
func (c *Compiler) writeReadableLayout() {
	l := c.rustLayout
	if l == nil {
		return
	}
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		fail("rust-layout", err.Error())
	}
	c.files["go2rust-rust-layout.json"] = append(data, '\n')
}

// Some existing specialized lowerings still spell their legacy local names
// inside prebuilt templates. Until those are object-keyed too, admit only the
// ordinary scalar lowering surface and the existing proved fixed-array
// and closed scalar recurrence emitters. This is independent of package names.
func (c *Compiler) checkReadableSurface() {
	// The stdin planner only returns a plan when it owns every declaration,
	// import and operation across this single closed command. Its emitter
	// uses this same typed plan and the normal readable symbol table.
	if c.planNativeStdinLines() != nil {
		return
	}
	literalProfileChecked, literalProfileOK := false, false
	for _, k := range c.keys() {
		p := c.pkgs[k]
		checkScalar := func(t types.Type) bool {
			b, ok := types.Unalias(t).(*types.Basic)
			return ok && b.Kind() != types.Uintptr && b.Info()&(types.IsInteger|types.IsString|types.IsBoolean) != 0
		}
		checkLocal := func(t types.Type) bool {
			return checkScalar(t) || fixedIntArrayRank(t) != 0
		}
		for _, f := range p.Files {
			if q := c.nativeFlag; q != nil && q.files[f] {
				// The exact typed planner consumed every declaration and
				// operation here; its renderer, not the ordinary adapter,
				// emits this file. Don't exempt neighboring unplanned code.
				continue
			}
			orderedLocals := c.planReadableOrderedLocals(p, f)
			textOps := c.planReadableTextOperations(p, f)
			recurrences := c.readableRecurrencesFor(k, p, f)
			var folded readableLiteralMath
			if !c.testOnly[k] {
				folded = c.planReadableLiteralMath(p, f)
			}
			if len(folded.calls) != 0 {
				if !literalProfileChecked {
					literalProfileChecked, literalProfileOK = true, c.literalNumericProfile()
				}
				if !literalProfileOK {
					folded = readableLiteralMath{}
				}
			}
			for _, im := range f.Imports {
				v := c.readableImportPath(im)
				if c.pkgs[v] == nil && v != "fmt" && v != "testing" && !folded.imports[im] && !orderedLocals.imports[im] && !textOps.imports[im] {
					c.bad(im.Pos(), "rust-layout", "readable layout does not yet support adapter import "+v)
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.FuncDecl:
					sig := p.Info.Defs[x.Name].Type().(*types.Signature)
					if x.Recv != nil || x.Body == nil || x.Name.Name == "init" || x.Name.Name == "_" || sig.Variadic() || sig.TypeParams().Len() != 0 {
						c.bad(x.Pos(), "rust-layout", "readable layout requires ordinary non-generic functions")
					}
					for _, a := range []*types.Tuple{sig.Params(), sig.Results()} {
						for i := 0; i < a.Len(); i++ {
							t := a.At(i).Type()
							testingRoot := a == sig.Params() && strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") && looksLikeGoTest(x.Name.Name, "Test") && standardTestT(t)
							if !checkScalar(t) && !testingRoot {
								c.bad(x.Pos(), "rust-layout", "readable layout currently requires builtin scalar function signatures")
							}
						}
					}
				case *ast.ValueSpec:
					for _, id := range x.Names {
						if o, ok := p.Info.Defs[id].(*types.Var); ok && (o.Parent() == p.Type.Scope() || !checkLocal(o.Type()) && !recurrences.bindings[o]) {
							c.bad(id.Pos(), "rust-layout", "readable layout currently requires lexical builtin scalar variables")
						}
					}
				case *ast.Ident:
					if v, ok := p.Info.Defs[x].(*types.Var); ok && !checkLocal(v.Type()) && !standardTestT(v.Type()) && !recurrences.bindings[v] && !orderedLocals.bindings[x] {
						c.bad(x.Pos(), "rust-layout", "readable layout currently requires builtin scalar bindings")
					}
				case *ast.CallExpr:
					var fn *types.Func
					switch target := ast.Unparen(x.Fun).(type) {
					case *ast.SelectorExpr:
						fn, _ = p.Info.ObjectOf(target.Sel).(*types.Func)
					case *ast.Ident:
						fn, _ = p.Info.ObjectOf(target).(*types.Func)
					}
					ok := recurrences.calls[x] || folded.calls[x] || orderedLocals.calls[x] || textOps.calls[x] || fn != nil && fn.Pkg() != nil && (c.pkgs[fn.Pkg().Path()] != nil ||
						fn.Pkg().Path() == "fmt" && fn.Name() == "Println" ||
						fn.Pkg().Path() == "testing" && strings.Contains(" Error Errorf Fatal Fatalf ", " "+fn.Name()+" "))
					if !ok && len(x.Args) == 1 && (fixedIntArrayRank(p.Info.TypeOf(x.Args[0])) != 0 || readableTextString(p.Info.TypeOf(x.Args[0]))) {
						id, direct := x.Fun.(*ast.Ident)
						ok = direct && p.Info.Uses[id] == types.Universe.Lookup("len")
					}
					if !ok && p.Info.Types[x.Fun].IsType() {
						ok = checkScalar(p.Info.TypeOf(x))
						// Reuse the pinned stock lowering for dynamic integer-to-
						// binary64 expressions. This does not widen stored values
						// or signatures. Folded constants already use Go's value.
						if !ok && p.Info.TypeOf(x) == types.Typ[types.Float64] {
							cast := typedStockFloatCast(p, x)
							ok = p.Info.Types[x].Value != nil || cast == signed64ToFloat || cast == unsigned64ToFloat
						}
					}
					if !ok || x.Ellipsis.IsValid() {
						c.bad(x.Pos(), "rust-layout", "readable layout does not yet support this callable or adapter")
					}
				case *ast.RangeStmt:
					if readableTextRange(p, x) {
						break
					}
					b, ok := types.Unalias(p.Info.TypeOf(x.X)).(*types.Basic)
					if !ok || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr || x.Value != nil {
						c.bad(x.Pos(), "rust-layout", "readable layout currently supports builtin integer range")
					}
					if x.Key != nil {
						if _, plain := x.Key.(*ast.Ident); !plain {
							c.bad(x.Key.Pos(), "rust-layout", "readable integer range requires a lexical binding")
						}
					}
				case *ast.CompositeLit:
					if fixedIntArrayRank(p.Info.TypeOf(x)) == 0 && !orderedLocals.literals[x] {
						c.bad(x.Pos(), "rust-layout", "readable layout currently supports ordinary builtin scalar statements")
					}
				case *ast.IndexExpr:
					if fixedIntArrayRank(p.Info.TypeOf(x.X)) == 0 && !readableTextIndex(p, x) {
						c.bad(x.Pos(), "rust-layout", "readable layout currently supports ordinary builtin scalar statements")
					}
				case *ast.FuncLit:
					if !recurrences.literals[x] {
						c.bad(x.Pos(), "rust-layout", "readable layout currently supports ordinary builtin scalar statements")
					}
					// The existing recurrence matcher proved every expression
					// inside this literal; its native emitter only uses that plan.
					return false
				case *ast.SliceExpr:
					if !readableTextSlice(p, x) {
						c.bad(x.Pos(), "rust-layout", "readable layout currently supports ordinary builtin scalar statements")
					}
				case *ast.TypeSpec, *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt, *ast.IndexListExpr, *ast.TypeAssertExpr:
					c.bad(n.Pos(), "rust-layout", "readable layout currently supports ordinary builtin scalar statements")
				case *ast.UnaryExpr:
					if x.Op == token.AND || x.Op == token.ARROW {
						c.bad(x.Pos(), "rust-layout", "readable layout currently excludes pointer/channel operations")
					}
				}
				return true
			})
		}
	}
}

func (c *Compiler) readableImportPath(im *ast.ImportSpec) string {
	v, err := strconv.Unquote(im.Path.Value)
	if err != nil {
		c.bad(im.Pos(), "rust-layout", "invalid Go import literal")
	}
	return v
}
