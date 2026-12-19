package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const freshBufferFormatFeature = "closed fresh bytes.Buffer Fprintf"

type freshBufferFormat struct {
	call        *ast.CallExpr
	left, right string
}

func (e Emitter) freshBufferVar(a ast.Stmt) *types.Var {
	s, ok := a.(*ast.AssignStmt)
	if !ok || s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	id, _ := s.Lhs[0].(*ast.Ident)
	n, _ := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
	if id == nil || id.Name == "_" || n == nil || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return nil
	}
	v, _ := e.p.Info.Defs[id].(*types.Var)
	fun, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if v == nil || e.readerKind(v.Type()) != byteBuffer || fun == nil || e.p.Info.Uses[fun] != types.Universe.Lookup("new") {
		return nil
	}
	o, name := exactFlagQualified(e.p, n.Args[0], "bytes")
	t, ok := o.(*types.TypeName)
	if !ok || name != "Buffer" || t.IsAlias() || !types.Identical(v.Type(), types.NewPointer(t.Type())) {
		return nil
	}
	return v
}

func freshBufferFprintfIdentity(f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Name() != "Fprintf" || f.Pkg().Scope().Lookup("Fprintf") != f {
		return false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.Params().Len() != 3 || s.Results().Len() != 2 ||
		!types.Identical(s.Params().At(1).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(2).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) || !goError(s.Results().At(1).Type()) {
		return false
	}
	w, ok := types.Unalias(s.Params().At(0).Type()).(*types.Named)
	return ok && w.Obj().Pkg() != nil && w.Obj().Pkg().Path() == "io" && w.Obj().Pkg().Scope().Lookup("Writer") == w.Obj()
}

func (e Emitter) freshBufferStringSite(n *ast.CallExpr, s *ast.SelectorExpr) bool {
	sel := e.p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 ||
		len(n.Args) != 0 || n.Ellipsis.IsValid() {
		return false
	}
	f, _ := sel.Obj().(*types.Func)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "bytes" || f.Name() != "String" {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() != nil && e.readerKind(sig.Recv().Type()) == byteBuffer && sig.Params().Len() == 0 &&
		sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}

func (e Emitter) freshBufferStringOperand(x ast.Expr) bool {
	x = ast.Unparen(x)
	tv := e.p.Info.Types[x]
	if !types.Identical(tv.Type, types.Typ[types.String]) && !types.Identical(tv.Type, types.Typ[types.UntypedString]) {
		return false // No String or Format method dispatch.
	}
	if tv.Value != nil {
		return tv.Value.Kind() == constant.String
	}
	id, _ := x.(*ast.Ident)
	if id == nil {
		return false
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	return v != nil && !v.IsField() && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
}

func (c *Compiler) collectFreshBufferFormats() {
	if !c.standardFmtErrors || !c.stockFreshFormatBytes || c.pkgs["fmt"] != nil || c.pkgs["bytes"] != nil || c.pkgs["io"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				e.planFreshBufferFormats(f)
			}
		}
	}
	if len(c.freshBufferFormats) != 0 {
		c.stampFreshBufferFormats()
	}
}

func (e Emitter) planFreshBufferFormats(f *ast.FuncDecl) {
	owners := map[*types.Var]bool{}
	for _, s := range f.Body.List {
		if v := e.freshBufferVar(s); v != nil {
			owners[v] = true
		}
	}
	if len(owners) == 0 {
		return
	}
	owned := func(x ast.Expr) (*ast.Ident, *types.Var) {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil, nil
		}
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if !owners[v] {
			return nil, nil
		}
		return id, v
	}
	allowed := map[*ast.Ident]bool{}
	type site struct {
		stmt   *ast.ExprStmt
		owner  *types.Var
		format freshBufferFormat
	}
	var sites []site
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false // A second full walk will reject captured owners.
		case *ast.ExprStmt:
			call, _ := ast.Unparen(x.X).(*ast.CallExpr)
			if call == nil || len(call.Args) != 3 || call.Ellipsis.IsValid() ||
				!freshBufferFprintfIdentity(e.c.standardImportedFunc(e.p, call)) {
				break
			}
			id, v := owned(call.Args[0])
			format, _ := ast.Unparen(call.Args[1]).(*ast.BasicLit)
			if v == nil || format == nil || format.Kind != token.STRING || !e.freshBufferStringOperand(call.Args[2]) {
				break
			}
			value := e.p.Info.Types[format].Value
			if value == nil || value.Kind() != constant.String {
				break
			}
			text := constant.StringVal(value)
			l, r, ok := strings.Cut(text, "%s")
			if !ok || len(text) > 4096 || strings.Contains(l, "%") || strings.Contains(r, "%") {
				break // Exactly one bare directive; no flags, width, indexing, or %%.
			}
			allowed[id] = true
			sites = append(sites, site{x, v, freshBufferFormat{call, l, r}})
		case *ast.CallExpr:
			s, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			if s == nil {
				break
			}
			if id, v := owned(s.X); v != nil && e.freshBufferStringSite(x, s) {
				allowed[id] = true
			}
		}
		return true
	})
	if len(sites) == 0 {
		return
	}
	escaped := map[*types.Var]bool{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if _, v := owned(id); v != nil && !allowed[id] {
				escaped[v] = true
			}
		}
		return true
	})
	for _, s := range sites {
		if !escaped[s.owner] {
			if e.c.freshBufferFormats == nil {
				e.c.freshBufferFormats = map[*ast.ExprStmt]freshBufferFormat{}
			}
			e.c.freshBufferFormats[s.stmt] = s.format
		}
	}
}

func (e Emitter) emitFreshBufferFormat(s *ast.ExprStmt) string {
	p, ok := e.c.freshBufferFormats[s]
	if !ok {
		return ""
	}
	if e.c.stdlibCallAudit != nil {
		e.reject(s, freshBufferFormatFeature+" has no full stdlib adapter catalog entry")
	}
	e.markStreamIO(byteBuffer)
	e.c.usesSlice = true
	e.noteBufferWrite(p.call)
	// Read both Go values before mutating the buffer. The format and its
	// left/right byte lengths are true constants; a bare builtin string has
	// no String or Format method to dispatch before the concrete write.
	operands := "{ let _g_fmt_buf = " + e.eval(p.call.Args[0], nil) + "; let _g_fmt_text = " +
		e.eval(p.call.Args[2], types.Typ[types.String])
	if !e.c.usesByteBufferViews {
		return operands + "; _g_fmt_buf.write_fresh_format_parts(" + rustByteLiteral(p.left) +
			", _g_fmt_text.bytes(), " + rustByteLiteral(p.right) + "); }\n"
	}
	// Preserve the old single-write path for the alias-visible bytes.Buffer
	// runtime. Its Go growth and alias behavior are modeled separately.
	return operands + "; let mut _g_fmt_bytes = Vec::new(); _g_fmt_bytes.extend_from_slice(" +
		rustByteLiteral(p.left) + "); _g_fmt_bytes.extend_from_slice(_g_fmt_text.bytes()); _g_fmt_bytes.extend_from_slice(" +
		rustByteLiteral(p.right) + "); let _ = _g_fmt_buf.write(crate::go_slice::Slice::literal(_g_fmt_bytes)); }\n"
}

func (c *Compiler) stampFreshBufferFormats() {
	cmd := c.literalNumericDriver("env", "-json", "GOROOT", "GOVERSION")
	raw, err := cmd.Output()
	var profile struct{ GOROOT, GOVERSION string }
	if err != nil || json.Unmarshal(raw, &profile) != nil || profile.GOVERSION != "go1.26.3" || !filepath.IsAbs(profile.GOROOT) {
		fail("fresh-buffer-fprintf-profile", "requires the pinned Go1.26.3 stock sources")
	}
	sources := []struct{ path, sum string }{
		{"fmt/print.go", "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1"},
		{"fmt/format.go", "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335"},
		{ownedBufferPath, ownedBufferHash},
	}
	pins := map[string]string{}
	for _, source := range sources {
		b, err := os.ReadFile(filepath.Join(profile.GOROOT, "src", source.path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != source.sum {
			fail("fresh-buffer-fprintf-profile", "toolchain source differs: "+source.path)
		}
		pins[source.path] = source.sum
	}
	receipt, _ := json.MarshalIndent(struct {
		Scope   string            `json:"scope"`
		Sources map[string]string `json:"go_source_sha256"`
	}{freshBufferFormatFeature, pins}, "", "  ")
	c.files["go2rust-fresh-buffer-fprintf.json"] = append(receipt, '\n')
}
