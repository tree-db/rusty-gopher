package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type nativeAppendIntegerExample struct {
	provider *nativeStockAppendInteger
	pkg      *Package
	root     *ast.FuncDecl
	sites    map[*ast.CallExpr]nativeAppendIntegerSite
	used     bool
	log      *ast.ImportSpec
}

type nativeAppendIntegerSite struct {
	fn      *types.Func
	base    int64
	operand types.Type
	target  string
}

func (c *Compiler) collectNativeAppendIntegerExample() {
	if !c.stdoutExampleSelection || len(c.testExamples) != 1 ||
		c.heapProfileName != heapMode || !c.workspaceOff || c.rustLayout != nil ||
		c.closedPackageInit != nil || len(c.pkgs) != 2 || c.stdlibCallAudit != nil {
		return
	}
	for _, p := range c.pkgs {
		if p.ForTest == "" || p.Info == nil || p.Type == nil || p.rebuiltFmt != nil ||
			len(p.Info.InitOrder) != 0 || len(p.Files) != 1 || exampleNativeInputs(p.GoPackage) {
			continue
		}
		f := p.Files[0]
		if !closedExampleDirectives(f) {
			continue
		}
		var root *ast.FuncDecl
		complete := true
		for _, d := range f.Decls {
			if g, _ := d.(*ast.GenDecl); g != nil && g.Tok == token.IMPORT {
				continue
			}
			fn, _ := d.(*ast.FuncDecl)
			if fn == nil || fn.Recv != nil || fn.Body == nil || root != nil {
				complete = false
				break
			}
			root = fn
		}
		if !complete || root == nil {
			continue
		}
		fn, _ := p.Info.Defs[root.Name].(*types.Func)
		if _, ok := c.testExamples[fn]; !ok {
			continue
		}

		var imported *types.PkgName
		for _, im := range f.Imports {
			name := testImportObject(p, im)
			if name == nil || name.Imported() == nil || name.Imported().Path() != "strconv" {
				continue
			}
			if imported != nil || name.Name() == "." || name.Name() == "_" || name.Pkg() != p.Type {
				complete = false
				break
			}
			imported = name
		}
		if !complete || imported == nil {
			continue
		}
		provider := c.prepareNativeStockAppendInteger(imported.Imported())
		if provider == nil {
			continue
		}
		q := &nativeAppendIntegerExample{provider: provider, pkg: p, root: root,
			sites: make(map[*ast.CallExpr]nativeAppendIntegerSite)}
		qualifiers := make(map[*ast.Ident]bool)
		for _, st := range root.Body.List {
			assign, _ := st.(*ast.AssignStmt)
			if assign == nil || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || assign.Tok != token.ASSIGN {
				continue
			}
			n, _ := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
			if n == nil || len(n.Args) != 3 || n.Ellipsis.IsValid() {
				continue
			}
			f := c.standardImportedFunc(p, n)
			target, operand := provider.operation(c, f)
			if target == "" {
				continue
			}
			receiver := appendFloatVar(p, n.Args[0], false)
			dst := appendFloatVar(p, assign.Lhs[0], false)
			if receiver == nil || dst != receiver || receiver.Pkg() != p.Type ||
				receiver.Parent() == p.Type.Scope() || !types.Identical(receiver.Type(), types.NewSlice(types.Typ[types.Byte])) {
				continue
			}
			base := p.Info.Types[ast.Unparen(n.Args[2])].Value
			if base == nil || base.Kind() != constant.Int {
				continue
			}
			radix, ok := constant.Int64Val(base)
			if !ok || radix < 2 || radix > 36 {
				continue
			}
			sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if sel == nil {
				continue
			}
			id, _ := ast.Unparen(sel.X).(*ast.Ident)
			if id == nil || p.Info.Uses[id] != imported {
				continue
			}
			qualifiers[id], q.sites[n] = true, nativeAppendIntegerSite{f, radix, operand, target}
		}
		if len(q.sites) == 0 {
			continue
		}
		ast.Inspect(root.Body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == imported && !qualifiers[id] {
				complete = false
			}
			return complete
		})
		if !complete {
			continue
		}
		q.log = c.planSingleExampleDormantStrconvLog(func(p *Package, f *ast.FuncDecl) bool {
			return p == q.pkg && f == q.root
		})
		c.nativeAppendIntegerExample = q
		return
	}
}

func (q *nativeAppendIntegerExample) render(e Emitter, n *ast.CallExpr) string {
	if q == nil || q.provider.compiler != e.c || q.pkg != e.p || !e.test || !e.example {
		return ""
	}
	site := q.sites[n]
	if site.fn == nil || e.c.standardImportedFunc(e.p, n) != site.fn {
		return ""
	}
	// Keep the existing stock decimal lane and backing semantics; the new
	// provider is only needed for unsigned or different verified bases.
	if site.target == "append_int" && site.base == 10 {
		return e.emitDecimalAppendInt(n)
	}
	e.checkSiblingTrapOrder(n.Args, "stock integer append operands mix calls with a possible trap")
	if arg := e.decimalAppendIntEffectfulOperand(n); arg != nil {
		e.reject(arg, "stock integer append requires evaluated local value operands before the append")
	}
	receiver := types.NewSlice(types.Typ[types.Byte])
	q.used = true
	e.c.usesSlice = true
	return "{ let _g_nai_dst = " + e.eval(n.Args[0], receiver) + "; let _g_nai_value = " + e.eval(n.Args[1], site.operand) +
		"; let _g_nai_base = " + e.eval(n.Args[2], types.Typ[types.Int]) + "; crate::go_native_append_integer::" +
		site.target + "(_g_nai_dst, _g_nai_value, _g_nai_base) }"
}

func (q *nativeAppendIntegerExample) emitRuntime(c *Compiler, out *strings.Builder) {
	if q == nil || !q.used {
		return
	}
	if q.provider.compiler != c || q.provider.root != c.heapGoRoot || !c.usesSlice || c.heapProfileName != heapMode {
		fail("codegen", "checked integer append lost the stock Go heap backing profile")
	}
	out.WriteString("#[cfg(test)]\nmod go_native_append_integer;\n")
	c.files["src/go_native_append_integer.rs"] = nativeAppendIntegerRuntime
	c.emitGo1263Licenses()
}
