package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
)

// Format only a checked literal with ordinary string operands. Indexing
// does not duplicate evaluation, and all operand expressions are sampled
// at the original call, including operands used several times by the text.
type cliHeaderPiece struct {
	text string
	index int // -1 is literal output
}

func nativeCLIHeaderPieces(raw string, arity int) ([]cliHeaderPiece, bool) {
	if len(raw) > 32<<10 || arity < 1 || arity > 32 {
		return nil, false
	}
	var out []cliHeaderPiece
	var literal strings.Builder
	seen := make([]bool, arity)
	next := 0
	flush := func() {
		if literal.Len() != 0 {
			out = append(out, cliHeaderPiece{literal.String(), -1})
			literal.Reset()
		}
	}
	for i := 0; i < len(raw); {
		b := raw[i]
		i++
		if b != '%' {
			literal.WriteByte(b)
			continue
		}
		if i == len(raw) {
			return nil, false
		}
		if raw[i] == '%' {
			literal.WriteByte('%')
			i++
			continue
		}
		if raw[i] == '[' {
			i++
			if i == len(raw) || raw[i] < '1' || raw[i] > '9' {
				return nil, false
			}
			index := 0
			for i < len(raw) && '0' <= raw[i] && raw[i] <= '9' {
				index = 10*index + int(raw[i]-'0')
				if index > arity {
					return nil, false
				}
				i++
			}
			if i == len(raw) || raw[i] != ']' {
				return nil, false
			}
			next = index - 1
			i++
		}
		if i == len(raw) || raw[i] != 's' || next >= arity {
			return nil, false
		}
		flush()
		out = append(out, cliHeaderPiece{index: next})
		seen[next] = true
		next++
		i++
	}
	flush()
	for _, used := range seen {
		if !used {
			return nil, false
		}
	}
	return out, true
}

type nativeCLIHeaderPrint struct {
	call *ast.CallExpr
	version *ast.CallExpr
	fn, versionFn *types.Func
	pieces []cliHeaderPiece
}
type nativeCLIHeaderPlan struct {
	c *Compiler
	flag *preparedNativeCLIFlagSelection
	body *ast.FuncDecl
	output *types.Var
	help, version nativeCLIHeaderPrint
	display *ast.CallExpr
	displayFn *types.Func
	runtimeFile *ast.File
	runtimeImport *ast.ImportSpec
	runtimeBinding *types.PkgName
}

func nativeCLIHeaderPrintAt(p *Package, stmt ast.Stmt, recv, output *types.Var) nativeCLIHeaderPrint {
	n, f := nativeModulePathCall(p, nativeCLIProcessExpr(stmt), "fmt", "Fprintf", 6)
	if n == nil || !nativeCLIProcessField(p, n.Args[0], recv, output) {
		return nativeCLIHeaderPrint{}
	}
	x := p.Info.Types[n.Args[1]].Value
	if x == nil || x.Kind() != constant.String {
		return nativeCLIHeaderPrint{}
	}
	pieces, ok := nativeCLIHeaderPieces(constant.StringVal(x), len(n.Args)-2)
	if !ok {
		return nativeCLIHeaderPrint{}
	}
	for _, arg := range n.Args[2:] {
		if t := p.Info.TypeOf(arg); t == nil || !nativeModulePathAnyString(types.Default(t)) {
			return nativeCLIHeaderPrint{}
		}
	}
	// Runtime version is a stock pinned fact, not a mutable caller value.
	version, v := nativeModulePathCall(p, n.Args[5], "runtime", "Version", 0)
	if version == nil {
		return nativeCLIHeaderPrint{}
	}
	for _, arg := range n.Args[2:5] {
		id := nativeInputIdent(arg)
		if id == nil || p.Info.Uses[id] == nil || p.Info.Uses[id].Parent() != p.Type.Scope() {
			return nativeCLIHeaderPrint{}
		}
	}
	return nativeCLIHeaderPrint{n, version, f, v, pieces}
}

func (c *Compiler) prepareNativeCLIHeaders(flag *preparedNativeCLIFlagSelection, io *preparedNativeCommandIO, output *types.Var) *nativeCLIHeaderPlan {
	if c == nil || flag == nil || flag.compiler != c || flag.position == nil || flag.position.source == nil ||
		io == nil || io.compiler != c || io.aux == nil || io.argv == nil || io.argv.binding == nil ||
		c.pkgs["runtime"] != nil || c.pkgs["fmt"] != nil || output == nil || nativeInputCanonical(output.Type(), "io", "Writer") == nil {
		return nil
	}
	src := flag.position.source
	if src.pkg == nil || io.aux.pkg != src.pkg {
		return nil
	}
	stdout := 0
	for _, f := range io.argv.binding.fields {
		if f.field == output && f.role == borrowedProcessStdout {
			stdout++
		}
	}
	if stdout != 1 {
		return nil
	}
	p := src.pkg
	body := logicalDecl(p, src.run)
	sig, recv := nativeInputOwner(p, body)
	if sig == nil || recv == nil || len(body.Body.List) < 5 || src.options == nil {
		return nil
	}
	h, _ := body.Body.List[3].(*ast.IfStmt)
	v, _ := body.Body.List[4].(*ast.IfStmt)
	if h == nil || v == nil || h.Init != nil || v.Init != nil || h.Else != nil || v.Else != nil ||
		len(h.Body.List) != 3 || len(v.Body.List) != 2 ||
		!nativeCLIColorFlag(p, h.Cond, src.options, "help", "h") ||
		!nativeCLIColorFlag(p, v.Cond, src.options, "version", "v") ||
		!nativeCLIProcessBuiltin(p, nativeCLIProcessPlainReturn(h.Body.List[2]), "nil") ||
		!nativeCLIProcessBuiltin(p, nativeCLIProcessPlainReturn(v.Body.List[1]), "nil") {
		return nil
	}
	help, version := nativeCLIHeaderPrintAt(p, h.Body.List[0], recv, output), nativeCLIHeaderPrintAt(p, v.Body.List[0], recv, output)
	show, println := nativeModulePathCall(p, nativeCLIProcessExpr(h.Body.List[1]), "fmt", "Fprintln", 2)
	if help.call == nil || version.call == nil || help.fn != version.fn || help.versionFn != version.versionFn ||
		show == nil || !nativeCLIProcessField(p, show.Args[0], recv, output) ||
		ast.Unparen(show.Args[1]) != flag.display || !nativeModulePathAnyString(p.Info.TypeOf(show.Args[1])) {
		return nil
	}
	for i := 2; i < 5; i++ {
		if p.Info.Uses[nativeInputIdent(help.call.Args[i])] != p.Info.Uses[nativeInputIdent(version.call.Args[i])] {
			return nil
		}
	}
	s1, _ := ast.Unparen(help.version.Fun).(*ast.SelectorExpr)
	s2, _ := ast.Unparen(version.version.Fun).(*ast.SelectorExpr)
	first, last := nativeInputIdent(s1.X), nativeInputIdent(s2.X)
	binding, _ := p.Info.Uses[first].(*types.PkgName)
	if binding == nil || p.Info.Uses[last] != binding || binding.Pkg() != p.Type {
		return nil
	}
	var physical *ast.File
	var spec *ast.ImportSpec
	for i, file := range p.Files {
		if !slices.Contains(file.Decls, ast.Decl(body)) {
			continue
		}
		if physical != nil || i >= len(p.GoFiles) || !c.explicitInitSelectedFile(p, i, file) {
			return nil
		}
		physical = file
		for _, im := range file.Imports {
			if checkedInitImport(p, im) == binding {
				if spec != nil || im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") {
					return nil
				}
				spec = im
			}
		}
	}
	if physical == nil || spec == nil {
		return nil
	}
	seen := 0
	for id, obj := range p.Info.Uses {
		b, _ := obj.(*types.PkgName)
		if b == nil || b.Imported() != help.versionFn.Pkg() {
			continue
		}
		if b != binding || id != first && id != last {
			return nil
		}
		seen++
	}
	if seen != 2 || !c.literalNumericProfile() || !pinnedProcessStockSource(c.heapGoRoot, "src/runtime/extern.go", 19968,
		"1afbe8b480e8c6b6a4d54b0f88f07606077a061f653198fa150e5d2a45e2bc8a") {
		return nil
	}
	return &nativeCLIHeaderPlan{c, flag, body, output, help, version, show, println, physical, spec, binding}
}

func (q *nativeCLIHeaderPlan) ownsRuntime(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c == q.c && q.flag != nil && q.flag.binding != nil && p == q.flag.binding.pkg &&
		f == q.runtimeFile && im == q.runtimeImport && checkedInitImport(p, im) == q.runtimeBinding
}

// The Writer callback is still selected by the actual borrowed stdout
// plan. A generic interface, another writer or an unconstrained owned
// runtime may not consume these staged byte ropes.
type nativeCLIHeaderWriter func(Emitter, *ast.CallExpr, *types.Func, *types.Var, string, string) string

func (q *nativeCLIHeaderPlan) render(e Emitter, d *ast.FuncDecl, n *ast.CallExpr,
	owner *nativeCLIFlagSelectionRender, write nativeCLIHeaderWriter,
) string {
	if q == nil || owner == nil || q.c != e.c || d != q.body || owner.source != q.flag ||
		!owner.matches(e) || write == nil || n == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("{\n")
	if n == q.display {
		call := owner.formatArgument(e, q.flag.display)
		if call == nil {
			return ""
		}
		b.WriteString("let _g_header_writer = " + e.eval(n.Args[0], nil) + ";\n")
		b.WriteString("let _g_header_text = " + e.renderReadOnlyReflectCall(q.flag.display, call) + ";\n")
		b.WriteString("let mut _g_header_bytes = _g_header_text.bytes().to_vec();\n_g_header_bytes.push(b'\\n');\n")
		put := write(e, n, q.displayFn, q.output, "_g_header_writer", "&_g_header_bytes")
		if put == "" {
			return ""
		}
		return b.String() + put + "\n}\n"
	}
	header := q.help
	if n == q.version.call {
		header = q.version
	}
	if n != header.call || len(header.pieces) == 0 {
		return ""
	}
	b.WriteString("let _g_header_writer = " + e.eval(n.Args[0], nil) + ";\n")
	for i, arg := range n.Args[2:] {
		code := "crate::go_string::Str::new(b\"go1.26.3\")"
		if ast.Unparen(arg) != header.version {
			code = e.eval(arg, types.Typ[types.String])
		}
		fmt.Fprintf(&b, "let _g_header_part%d = %s;\n", i, code)
	}
	b.WriteString("let mut _g_header_bytes = Vec::new();\n")
	for _, s := range header.pieces {
		src := readOnlyReflectByteLiteral(s.text)
		if s.index >= 0 {
			src = fmt.Sprintf("_g_header_part%d.bytes()", s.index)
		}
		fmt.Fprintf(&b, "_g_header_bytes.extend_from_slice(%s);\n", src)
	}
	put := write(e, n, header.fn, q.output, "_g_header_writer", "&_g_header_bytes")
	if put == "" {
		return ""
	}
	return b.String() + put + "\n}\n"
}
