package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

type genericSpec struct {
	Package    string   `json:"package"`
	Function   string   `json:"function"`
	TypeArgs   []string `json:"go_type_args"`
	Symbol     string   `json:"rust_symbol"`
	TestOnly   bool     `json:"test_only,omitempty"`
	GoABISizes []int64  `json:"go_abi_sizes_bytes,omitempty"`
	actual     map[*types.TypeParam]types.Type
	signature  *types.Signature
	helper     *testHelper
}
type genericDecl struct {
	node   *ast.FuncDecl
	pkg    *Package
	origin *types.Signature
	specs  map[string]*genericSpec
	layout *abiSizePlan
}

func genericCallee(x ast.Expr) *ast.Ident {
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		return n
	case *ast.IndexExpr:
		id, _ := ast.Unparen(n.X).(*ast.Ident)
		return id
	case *ast.IndexListExpr:
		id, _ := ast.Unparen(n.X).(*ast.Ident)
		return id
	}
	return nil
}

func genericScalar(t types.Type) bool {
	b, _ := t.(*types.Basic)
	if b == nil {
		return false
	}
	switch b.Kind() {
	case types.Bool, types.String, types.Int, types.Int8, types.Int16, types.Int32, types.Int64, types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Float64:
		return true
	}
	return false
}

// The initial closed-world subset has scalar formals and a scalar, first-order
// body. Do not silently relax this check without implementing type substitution
// through compound types and a reachable instance graph.
func (c *Compiler) initGenericDecl(p *Package, f *ast.FuncDecl) *genericDecl {
	fn, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok || f.Recv != nil || f.Body == nil || f.Name.Name == "_" {
		c.bad(f.Pos(), "unsupported", "generic function must be a local function with a body")
	}
	sig := fn.Type().(*types.Signature)
	layout := c.planABISize(p, f, sig)
	if ast.IsExported(f.Name.Name) && layout == nil {
		c.bad(f.Pos(), "unsupported", "generic function must be a private local function with a body unless it has a certified Go ABI Sizeof body")
	}
	if c.testHelpers[fn] != nil {
		if layout != nil {
			c.bad(f.Pos(), "unsupported", "Go ABI Sizeof helpers require scalar runtime parameters")
		}
		return &genericDecl{f, p, sig, map[string]*genericSpec{}, nil}
	}
	if sig.Variadic() || sig.Results().Len() > 1 {
		c.bad(f.Pos(), "unsupported", "generic scalar functions cannot be variadic or return a tuple")
	}
	check := func(t types.Type) {
		if layout != nil && !genericScalar(t) {
			c.bad(f.Pos(), "unsupported", "Go ABI Sizeof runtime signature must use exact scalars")
		}
		if _, ok := t.(*types.TypeParam); !ok && !genericScalar(t) {
			c.bad(f.Pos(), "unsupported", "generic function parameter and result must be a type parameter or exact scalar")
		}
	}
	for i := 0; i < sig.Params().Len(); i++ {
		check(sig.Params().At(i).Type())
	}
	for i := 0; i < sig.Results().Len(); i++ {
		check(sig.Results().At(i).Type())
	}
	ordinaryCalls := map[*ast.Ident]bool{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		if layout != nil {
			if s, ok := n.(ast.Stmt); ok && layout.skip[s] {
				return false
			}
			if call, ok := n.(*ast.CallExpr); ok && layout.casts[call] != nil {
				return false
			}
		}
		switch q := n.(type) {
		case *ast.CallExpr:
			if layout != nil {
				if id := abiScalarCall(p, q); id != nil {
					ordinaryCalls[id] = true
					break
				}
			}
			if !p.Info.Types[q.Fun].IsType() {
				c.bad(q.Pos(), "unsupported", "calls inside generic function bodies are not lowered")
			}
			if _, ok := ast.Unparen(q.Fun).(*ast.Ident); !ok {
				c.bad(q.Pos(), "unsupported", "only scalar type conversions in generic function bodies")
			}
		case *ast.BlockStmt, *ast.IfStmt, *ast.ReturnStmt, *ast.AssignStmt, *ast.IncDecStmt, *ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec, *ast.Ident, *ast.BasicLit, *ast.BinaryExpr, *ast.UnaryExpr, *ast.ParenExpr:
		default:
			c.bad(n.Pos(), "unsupported", fmt.Sprintf("generic scalar body does not lower %T", n))
		}
		if e, ok := n.(ast.Expr); ok {
			tv := p.Info.Types[e]
			if tv.Type != nil {
				switch x := tv.Type.(type) {
				case *types.TypeParam:
					if layout != nil {
						c.bad(e.Pos(), "unsupported", "Go ABI layout type cannot appear in a runtime expression")
					}
				case *types.Signature:
					id, _ := e.(*ast.Ident)
					if !ordinaryCalls[id] {
						c.bad(e.Pos(), "unsupported", "generic scalar body contains a compound type")
					}
				case *types.Basic:
					if !genericScalar(x) && x.Info()&types.IsUntyped == 0 {
						c.bad(e.Pos(), "unsupported", "generic scalar body contains a nonscalar expression")
					}
				default:
					c.bad(e.Pos(), "unsupported", "generic scalar body contains a compound type")
				}
			}
		}
		return true
	})
	return &genericDecl{f, p, sig, map[string]*genericSpec{}, layout}
}

func (c *Compiler) collectGenericCalls() {
	c.genericDecls = map[*ast.FuncDecl]*genericDecl{}
	decls := map[*types.Func]*genericDecl{}
	c.genericCalls = map[*ast.CallExpr]*genericSpec{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Type.TypeParams == nil {
					continue
				}
				def := c.initGenericDecl(p, f)
				c.genericDecls[f] = def
				decls[p.Info.Defs[f.Name].(*types.Func)] = def
			}
		}
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			testFile := strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") || c.testOnly[k]
			for _, d := range file.Decls {
				if f, ok := d.(*ast.FuncDecl); ok && c.genericDecls[f] != nil {
					continue
				}
				direct := map[*ast.Ident]bool{}
				ast.Inspect(d, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						if cmp := standardCompare(p, call); cmp != nil && c.pkgs["cmp"] == nil {
							direct[cmp] = true
							return true
						}
						if id := standardExactSlices(p, call); id != nil && c.pkgs["slices"] == nil {
							direct[id] = true
							return true
						}
						id := genericCallee(call.Fun)
						if id == nil {
							return true
						}
						fn, _ := p.Info.Uses[id].(*types.Func)
						instance, ok := p.Info.Instances[id]
						if fn == nil || !ok {
							return true
						}
						gd := decls[fn]
						if gd == nil || gd.pkg != p {
							c.bad(id.Pos(), "unsupported", "generic calls require a selected private function in the same Go package")
						}
						direct[id] = true
						s, ok := instance.Type.(*types.Signature)
						if !ok || call.Ellipsis.IsValid() || len(call.Args) != s.Params().Len() {
							c.bad(call.Pos(), "unsupported", "generic calls require direct scalar arguments; variadic and tuple forwarding are not lowered")
						}
						actual := map[*types.TypeParam]types.Type{}
						args := make([]string, instance.TypeArgs.Len())
						var abiSizes []int64
						for i := range args {
							t := instance.TypeArgs.At(i)
							if gd.layout != nil {
								key, ok := abiSizeKey(t)
								if !ok {
									c.bad(id.Pos(), "unsupported", "Go ABI Sizeof type argument lacks a supported concrete identity")
								}
								size := types.SizesFor("gc", "amd64").Sizeof(t)
								if size < 0 {
									c.bad(id.Pos(), "unsupported", "Go ABI Sizeof overflows the selected layout")
								}
								args[i] = key
								abiSizes = append(abiSizes, size)
								actual[gd.origin.TypeParams().At(i)] = t
								continue
							}
							helper := c.testHelpers[fn]
							if !genericScalar(t) && (helper == nil || !c.checkPlainRecord(t, false)) {
								c.bad(id.Pos(), "unsupported", "generic type arguments require scalars or concrete test-helper flat records")
							}
							actual[gd.origin.TypeParams().At(i)] = t
							if b, ok := t.(*types.Basic); ok {
								args[i] = types.Typ[b.Kind()].Name()
							} else {
								args[i] = types.TypeString(t, func(p *types.Package) string { return p.Path() })
							}
						}
						encoded, _ := json.Marshal([]any{p.ImportPath, fn.Name(), args})
						key := string(encoded)
						spec := gd.specs[key]
						if spec == nil {
							spec = &genericSpec{Package: p.ImportPath, Function: fn.Name(), TypeArgs: args, Symbol: fmt.Sprintf("_g_spec_%x", sha256.Sum256(encoded)), TestOnly: testFile, GoABISizes: abiSizes, actual: actual, signature: s, helper: c.testHelpers[fn]}
							gd.specs[key] = spec
						}
						if !testFile {
							spec.TestOnly = false
						}
						c.genericCalls[call] = spec
					}
					if id, ok := n.(*ast.Ident); ok {
						if _, ok := p.Info.Instances[id]; ok && !direct[id] {
							if _, ok := p.Info.Uses[id].(*types.Func); ok {
								c.bad(id.Pos(), "unsupported", "generic function values are not lowered")
							}
						}
					}
					return true
				})
			}
		}
	}
	c.emitABISizeReceipt()
}
func (e Emitter) actualType(t types.Type) types.Type {
	if len(e.genericActual) == 0 || t == nil {
		return t
	}
	switch v := t.(type) {
	case *types.TypeParam:
		if a := e.genericActual[v]; a != nil {
			return a
		}
	case *types.Slice:
		if a := e.actualType(v.Elem()); a != v.Elem() {
			return types.NewSlice(a)
		}
	case *types.Named:
		a := make([]types.Type, v.TypeArgs().Len())
		changed := false
		for i := range a {
			old := v.TypeArgs().At(i)
			a[i] = e.actualType(old)
			changed = changed || a[i] != old
		}
		if changed {
			n, err := types.Instantiate(e.c.genericContext, v.Origin(), a, true)
			if err != nil {
				fail("generic-substitution", err.Error())
			}
			return n
		}
	case *types.Signature:
		sub := func(t *types.Tuple) (*types.Tuple, bool) {
			rows := make([]*types.Var, t.Len())
			changed := false
			for i := range rows {
				old := t.At(i)
				a := e.actualType(old.Type())
				changed = changed || a != old.Type()
				rows[i] = types.NewVar(old.Pos(), old.Pkg(), old.Name(), a)
			}
			if !changed {
				return t, false
			}
			return types.NewTuple(rows...), true
		}
		if v.Recv() == nil && v.TypeParams().Len() == 0 {
			p, a := sub(v.Params())
			r, b := sub(v.Results())
			if a || b {
				return types.NewSignatureType(nil, nil, nil, p, r, v.Variadic())
			}
		}
	}
	return t
}

func (e Emitter) loweringGeneric(d *genericDecl, s *genericSpec) (string, bool) {
	q := *e.p
	info := *q.Info
	info.Types = make(map[ast.Expr]types.TypeAndValue)
	e.genericActual = s.actual
	e.abiPlan = d.layout
	e.genericName = s.Symbol
	e.emissionTestOnly = e.emissionTestOnly || s.TestOnly
	// Preserve original Defs, Uses and variables; alter only the visible types
	// for expressions in this one specialization.
	ast.Inspect(d.node.Body, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			if tv, ok := q.Info.Types[x]; ok {
				tv.Type = e.actualType(tv.Type)
				info.Types[x] = tv
			}
		}
		return true
	})
	q.Info = &info
	e.p = &q
	return e.fun(d.node)
}
func (e Emitter) emitGenericCall(n *ast.CallExpr, s *genericSpec) string {
	if s.helper != nil {
		return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + strings.Join(e.emitTestHelperArgs(n, s.signature, s.helper), ", ") + ")"
	}
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = e.eval(a, s.signature.Params().At(i).Type())
	}
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + strings.Join(args, ", ") + ")"
}
func sortedSpecs(d *genericDecl) []*genericSpec {
	keys := make([]string, 0, len(d.specs))
	for k := range d.specs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*genericSpec, 0, len(keys))
	for _, k := range keys {
		out = append(out, d.specs[k])
	}
	return out
}
