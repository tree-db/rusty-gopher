package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

// Unlike ExpandEnv, Expand reads no private process environment. Only the
// checked source string and the original Go mapper supply its inputs.
type stockOSExpandPlan struct {
	calls   map[*ast.CallExpr]*ast.Ident
	refs    map[*ast.Ident]*types.Var
	imports map[*ast.ImportSpec]bool
}

func exactStringExpandMapper(t types.Type) bool {
	s, _ := types.Unalias(t).(*types.Signature)
	return s != nil && s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
		s.Params().Len() == 1 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) &&
		types.Identical(s.Results().At(0).Type(), types.Typ[types.String])
}

func (c *Compiler) planStockOSExpandBinding(p *Package, file *ast.File, im *ast.ImportSpec) *stockOSExpandPlan {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || file == nil || im == nil ||
		p.ForTest != "" && !c.stdoutExampleSelection {
		return nil
	}
	binding := testImportObject(p, im)
	if binding == nil || binding.Name() == "_" || binding.Name() == "." ||
		binding.Imported() == nil || binding.Imported().Path() != "os" {
		return nil
	}
	out := &stockOSExpandPlan{
		calls: map[*ast.CallExpr]*ast.Ident{}, refs: map[*ast.Ident]*types.Var{},
		imports: map[*ast.ImportSpec]bool{im: true},
	}
	claimed := map[*ast.Ident]bool{}
	for _, d := range file.Decls {
		fn, _ := d.(*ast.FuncDecl)
		if fn == nil || fn.Body == nil || fn.Name.Name == "init" || fn.Type.TypeParams != nil {
			continue
		}
		obj, _ := p.Info.Defs[fn.Name].(*types.Func)
		if obj == nil {
			continue
		}
		if sig, _ := obj.Type().(*types.Signature); sig == nil ||
			sig.RecvTypeParams() != nil && sig.RecvTypeParams().Len() != 0 {
			continue
		}
		mappers := map[*types.Var]*ast.FuncLit{}
		for _, stmt := range fn.Body.List {
			a, _ := stmt.(*ast.AssignStmt)
			if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			lit, _ := ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
			v := workerDef(p, a.Lhs[0])
			if lit != nil && v != nil && exactStringExpandMapper(v.Type()) && stockOSExpandNoCapture(p, lit) {
				mappers[v] = lit
			}
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			if _, nested := node.(*ast.FuncLit); nested {
				return false
			}
			call, _ := node.(*ast.CallExpr)
			if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
				return true
			}
			target := c.standardImportedFunc(p, call)
			if target == nil || target != binding.Imported().Scope().Lookup("Expand") {
				return true
			}
			s, _ := target.Type().(*types.Signature)
			if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
				s.Params().Len() != 2 || s.Results().Len() != 1 ||
				!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
				!types.Identical(s.Results().At(0).Type(), types.Typ[types.String]) ||
				!exactStringExpandMapper(s.Params().At(1).Type()) {
				return true
			}
			member, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if member == nil {
				return true
			}
			qualifier, _ := ast.Unparen(member.X).(*ast.Ident)
			use, _ := ast.Unparen(call.Args[1]).(*ast.Ident)
			v, _ := p.Info.Uses[use].(*types.Var)
			lit := mappers[v]
			if qualifier == nil || p.Info.Uses[qualifier] != binding || use == nil || lit == nil ||
				lit.End() > call.Pos() || !stockOSExpandOnlyUse(p, v, use) {
				return true
			}
			claimed[qualifier], out.calls[call], out.refs[use] = true, use, v
			return true
		})
	}
	if len(out.calls) == 0 {
		return nil
	}
	for use, obj := range p.Info.Uses {
		if obj == binding && !claimed[use] {
			return nil // a source file can keep other os roles only with its own plan
		}
	}
	return out
}

func stockOSExpandNoCapture(p *Package, f *ast.FuncLit) bool {
	if f.Body == nil {
		return false
	}
	sig, _ := p.Info.TypeOf(f).(*types.Signature)
	if sig == nil || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		sig.Params().At(0).Name() == "" || sig.Params().At(0).Name() == "_" ||
		sig.Results().At(0).Name() != "" {
		return false
	}
	clean := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !clean {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.BranchStmt:
			clean = false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				clean = false
			}
		case *ast.Ident:
			if obj, ok := p.Info.Uses[x].(*types.Var); ok &&
				(obj.Pos() < f.Pos() || obj.Pos() >= f.End()) {
				clean = false
			}
		}
		return clean
	})
	return clean
}

func stockOSExpandOnlyUse(p *Package, want *types.Var, use *ast.Ident) bool {
	for id, obj := range p.Info.Uses {
		if obj == want && id != use {
			return false
		}
	}
	return p.Info.Uses[use] == want
}

func (c *Compiler) collectStockOSExpand() {
	if !c.stockProcessOS || c.pkgs["os"] != nil || c.stdlibCallAudit != nil || c.closedPackageInit != nil {
		return
	}
	out := &stockOSExpandPlan{
		calls: map[*ast.CallExpr]*ast.Ident{}, refs: map[*ast.Ident]*types.Var{},
		imports: map[*ast.ImportSpec]bool{},
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, im := range f.Imports {
				plan := c.planStockOSExpandBinding(p, f, im)
				if plan == nil {
					continue
				}
				out.imports[im] = true
				if p.ForTest != "" && c.stdoutExampleSelection {
					// The exact named example owns a live Expand call in
					// this file. Do not retain code from omitted examples
					// or invent a stock module initialization.
					for _, dep := range f.Imports {
						obj := testImportObject(p, dep)
						if c.localEnvDormant.unused(p, obj) {
							out.imports[dep] = true
						}
					}
				}
				for k, v := range plan.calls {
					out.calls[k] = v
				}
				for k, v := range plan.refs {
					out.refs[k] = v
				}
			}
		}
	}
	if len(out.calls) != 0 && c.literalNumericProfile() {
		c.stockOSExpand = out
	}
}

func (e Emitter) stockOSExpandRef(id *ast.Ident, v *types.Var) bool {
	p := e.c.stockOSExpand
	return p != nil && p.refs[id] == v
}

func (e Emitter) emitStockOSExpand(call *ast.CallExpr) string {
	p := e.c.stockOSExpand
	if p == nil || p.calls[call] == nil {
		return ""
	}
	id := p.calls[call]
	v := p.refs[id]
	if (!e.production() && !e.example) || e.genericName != "" || e.closures[v] == nil {
		e.reject(call, "os.Expand requires its local nonescaping mapper")
	}
	if !e.skipPanicOrder {
		// The mapper is an inert binding, but evaluating the source
		// can have its own sibling ordering obligations.
		e.checkSiblingTrapOrder([]ast.Expr{call.Args[0]}, "os.Expand input mixes calls with potentially trapping operands")
	}
	e.c.usesStockOSExpand = true
	return "{ let _rg_expand_input = " + e.eval(call.Args[0], types.Typ[types.String]) +
		"; crate::go_os_expand::expand(_rg_expand_input, &mut " + name(v.Name()) + ") }"
}

//go:embed runtime/stock_os_expand.rs
var stockOSExpandRust []byte

func (c *Compiler) emitStockOSExpand(top *strings.Builder) {
	if !c.usesStockOSExpand {
		return
	}
	raw, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSuffix(string(raw), "\n")
	if err != nil || !filepath.IsAbs(root) || strings.ContainsAny(root, "\r\n\x00") {
		fail("os.Expand", "cannot attest the selected GOROOT")
	}
	body, err := os.ReadFile(filepath.Join(root, "src", "os", "env.go"))
	sum := sha256.Sum256(body)
	if err != nil || hex.EncodeToString(sum[:]) != "e7eb15de93fccf8c0706285c350f32eab6c4a1f752bb8594ce7da3a0215ee92b" {
		fail("os.Expand", "pinned Go os/env.go source differs")
	}
	c.emitGo1263Licenses()
	top.WriteString("mod go_os_expand;\n")
	c.files["src/go_os_expand.rs"] = stockOSExpandRust
}
