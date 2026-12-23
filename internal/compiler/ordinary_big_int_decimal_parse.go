package compiler

import (
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
)

// The producer is the actual stock Int.String, not an arbitrary textual
// substitute or a JSON Number type relabel. The owning native Int program
// validates that exact producer separately before any of these sites emit.
type ordinaryBigIntDecimalParseSite struct {
	pkg      *Package
	source   *ast.CallExpr
	provider *types.Package
	method   *types.Func
}

type ordinaryBigIntDecimalParsePlan struct {
	compiler *Compiler
	goRoot   string
	calls    map[*ast.CallExpr]ordinaryBigIntDecimalParseSite
}

func (q *ordinaryBigIntDecimalParsePlan) sites() map[*ast.CallExpr]bool {
	if q == nil {
		return nil
	}
	result := make(map[*ast.CallExpr]bool, len(q.calls))
	for call := range q.calls {
		result[call] = true
	}
	return result
}

func ordinaryBigIntDecimalParseInput(p *Package, call *ast.CallExpr) ordinaryBigIntDecimalParseSite {
	if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() || !appendFloatConst(p, call.Args[1], 64) {
		return ordinaryBigIntDecimalParseSite{}
	}
	parse, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if parse == nil || p.Info.Selections[parse] != nil {
		return ordinaryBigIntDecimalParseSite{}
	}
	id, _ := ast.Unparen(parse.X).(*ast.Ident)
	bind, _ := p.Info.Uses[id].(*types.PkgName)
	fn, _ := p.Info.Uses[parse.Sel].(*types.Func)
	if bind == nil || bind.Pkg() != p.Type || fn == nil || fn.Pkg() != bind.Imported() ||
		fn.Origin() != fn || !exactLiteralNumericalSignature(fn, "strconv", "ParseFloat",
			[]types.BasicKind{types.String, types.Int}, types.Float64, true) {
		return ordinaryBigIntDecimalParseSite{}
	}
	input, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if input == nil || len(input.Args) != 0 || input.Ellipsis.IsValid() {
		return ordinaryBigIntDecimalParseSite{}
	}
	sel, _ := ast.Unparen(input.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return ordinaryBigIntDecimalParseSite{}
	}
	selection := p.Info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 {
		return ordinaryBigIntDecimalParseSite{}
	}
	method, _ := selection.Obj().(*types.Func)
	if method == nil || method.Name() != "String" || method.Pkg() == nil || method.Pkg().Path() != stockBigIntPath {
		return ordinaryBigIntDecimalParseSite{}
	}
	ptr := stockBigIntPointer(method.Pkg())
	if ptr == nil || !types.Identical(selection.Recv(), ptr) || !types.Identical(p.Info.TypeOf(sel.X), ptr) {
		return ordinaryBigIntDecimalParseSite{}
	}
	expected, _, _ := types.LookupFieldOrMethod(ptr, false, method.Pkg(), "String")
	sig, _ := method.Type().(*types.Signature)
	if expected != method || sig == nil || sig.Recv() == nil || sig.Params().Len() != 0 || sig.Variadic() ||
		!types.Identical(sig.Recv().Type(), ptr) || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return ordinaryBigIntDecimalParseSite{}
	}
	return ordinaryBigIntDecimalParseSite{pkg: p, source: input, provider: method.Pkg(), method: method}
}

// An externally selected original test may pass its exact primary binding
// as an argument. This only *prepares* a reader proposal from the retained
// typed Go source; it does not convert the test package into production,
// grant this import, or install a native numeric provider.
func (c *Compiler) prepareOrdinaryBigIntDecimalParse(p, primary *Package) *ordinaryBigIntDecimalParsePlan {
	if c == nil || c.closedPackageInit != nil || !c.stockBigInt || !c.standardLiteralStrconv ||
		c.pkgs[stockBigIntPath] != nil || c.pkgs["strconv"] != nil || p == nil || p.Info == nil ||
		p.Type == nil || c.pkgs[p.ImportPath] != p || c.heapProfileName != heapMode ||
		c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) || c.rustLayout != nil || c.stdlibCallAudit != nil {
		return nil
	}
	if primary == nil {
		if !c.eligibleOrdinaryAnyDataPackage(p) {
			return nil
		}
	} else {
		if primary.Type == nil || c.pkgs[primary.ImportPath] != primary || p.externalOwner != primary ||
			p.ForTest != primary.ImportPath || len(primary.TestGoFiles) != 0 {
			return nil
		}
		samePrimary := false
		for _, imported := range p.Type.Imports() {
			samePrimary = samePrimary || imported == primary.Type
		}
		if !samePrimary {
			return nil
		}
	}
	q := &ordinaryBigIntDecimalParsePlan{compiler: c, goRoot: c.heapGoRoot, calls: map[*ast.CallExpr]ordinaryBigIntDecimalParseSite{}}
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			decl, _ := raw.(*ast.FuncDecl)
			if decl == nil || decl.Body == nil || decl.Type.TypeParams != nil || decl.Name.Name == "init" {
				continue
			}
			ast.Inspect(decl.Body, func(n ast.Node) bool {
				switch n.(type) {
				case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
					return false
				}
				a, _ := n.(*ast.AssignStmt)
				if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
					return true
				}
				call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
				site := ordinaryBigIntDecimalParseInput(p, call)
				result, _ := a.Lhs[0].(*ast.Ident)
				errID, _ := a.Lhs[1].(*ast.Ident)
				if site.source == nil || result == nil || errID == nil || result.Name == "_" {
					return true
				}
				binder, _ := p.Info.Defs[result].(*types.Var)
				if binder == nil || !types.Identical(binder.Type(), types.Typ[types.Float64]) {
					return true
				}
				if errID.Name != "_" {
					ev, _ := p.Info.Defs[errID].(*types.Var)
					if ev == nil || !goError(ev.Type()) || !jsonInt64NilErrorOnly(decl.Body, p.Info, ev) {
						return true
					}
				}
				q.calls[call] = site
				return true
			})
		}
	}
	if len(q.calls) == 0 {
		return nil
	}
	return q
}

func (site ordinaryBigIntDecimalParseSite) matchesNative(q *nativeBigIntProgram) bool {
	if q == nil {
		return false
	}
	fact := q.calls[site.source]
	return fact.pkg != nil && fact.pkg == site.pkg && fact.provider == site.provider && fact.target == site.method
}

// The startup coordinator calls both the physical strconv census and this
// provider check before any data flags change. Native alias/type admission
// and the caller's own recursive data semantics remain separate checks.
func (q *ordinaryBigIntDecimalParsePlan) matchesNative(c *Compiler, p *preparedNativeBigIntProgram) bool {
	if q == nil || c == nil || q.compiler != c || len(q.calls) == 0 || p == nil ||
		p.goRoot != q.goRoot || c.heapGoRoot != q.goRoot {
		return false
	}
	for call, site := range q.calls {
		if c.pkgs[site.pkg.ImportPath] != site.pkg || !site.matchesNative(p.program) ||
			ordinaryBigIntDecimalParseInput(site.pkg, call) != site {
			return false
		}
	}
	return true
}

func (c *Compiler) commitOrdinaryBigIntDecimalParse(q *ordinaryBigIntDecimalParsePlan) {
	if q == nil {
		return
	}
	if c.ordinaryBigIntDecimalParse == nil {
		c.ordinaryBigIntDecimalParse = make(map[*ast.CallExpr]ordinaryBigIntDecimalParseSite)
	}
	for call, site := range q.calls {
		c.ordinaryBigIntDecimalParse[call] = site
	}
}

func (e Emitter) emitOrdinaryBigIntDecimalParse(call *ast.CallExpr) string {
	site, ok := e.c.ordinaryBigIntDecimalParse[call]
	if !ok {
		return ""
	}
	if e.c.closedPackageInit == nil || !e.ordinaryAnyCollections() || e.genericName != "" ||
		site.pkg != e.p || !site.matchesNative(e.c.nativeBigInt) ||
		ordinaryBigIntDecimalParseInput(e.p, call) != site {
		e.reject(call, "owned decimal binary64 parse lacks its identical admitted Int.String provider")
	}
	e.markFloat()
	return "{ let _g_parse_input = " + e.eval(call.Args[0], types.Typ[types.String]) +
		"; let (_g_parse_value, _g_parse_err) = crate::go_string::parse_go_number_f64(_g_parse_input.bytes()); " +
		"(_g_parse_value, match _g_parse_err { Some(why) => { let mut text = b\"strconv.ParseFloat: parsing \".to_vec(); " +
		"text.extend(crate::go_string::go_quote(&_g_parse_input)); text.extend_from_slice(b\": \"); " +
		"text.extend_from_slice(why); " + e.newTextError("crate::go_string::Str::new(&text)") +
		" }, None => <" + e.errorType() + ">::default() }) }"
}

func (c *Compiler) recordOrdinaryBigIntDecimalParseProfile() {
	data, err := json.MarshalIndent(struct {
		Scope   string            `json:"scope"`
		Sources map[string]string `json:"compiler_source_sha256"`
	}{"checked stock Int.String into strconv.ParseFloat binary64, only nil/error presence or discarded error", ordinaryJSONFloat64Toolchain}, "", "  ")
	if err != nil {
		fail("go-bigint-decimal-parse-profile", err.Error())
	}
	c.files["go2rust-bigint-decimal-parse-profile.json"] = append(data, '\n')
}
