package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

//go:embed runtime/json_v2_record_decode.rs
var jsonV2RecordDecodeRuntime string

type jsonV2DecodeIndex struct {
	pos  int64
	text bool
}

func (c *Compiler) jsonV2DecodeSite(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) (*ast.AssignStmt, jsonV2BufferSite, bool) {
	var site jsonV2BufferSite
	if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, site, false
	}
	fn := c.standardImportedFunc(p, call)
	if fn == nil || fn.Pkg().Path() != jsonV2BufferPath || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return nil, site, false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 3 ||
		sig.Results().Len() != 1 || !goError(sig.Results().At(0).Type()) {
		return nil, site, false
	}
	switch fn.Name() {
	case "Unmarshal":
		if !goBytes(sig.Params().At(0).Type()) || !goBytes(p.Info.TypeOf(call.Args[0])) {
			return nil, site, false
		}
		site.arg = call.Args[0]
	case "UnmarshalRead":
		// A new opaque stock strings.Reader reads just the runtime string;
		// no caller state, custom errors, or I/O can be hidden in this expression.
		reader, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
		if reader == nil || len(reader.Args) != 1 || reader.Ellipsis.IsValid() || !goStr(p.Info.TypeOf(reader.Args[0])) {
			return nil, site, false
		}
		newReader := c.standardImportedFunc(p, reader)
		if newReader == nil || newReader.Pkg().Path() != "strings" || newReader.Pkg().Scope().Lookup("NewReader") != newReader {
			return nil, site, false
		}
		site.arg, site.decodeReader = reader.Args[0], true
	default:
		return nil, site, false
	}
	stmt, _ := parent[fixtureOuter(call, parent)].(*ast.AssignStmt)
	if stmt == nil || stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 || ast.Unparen(stmt.Rhs[0]) != call {
		return nil, site, false
	}
	blank, _ := ast.Unparen(stmt.Lhs[0]).(*ast.Ident)
	body, _ := parent[stmt].(*ast.BlockStmt)
	decl, _ := parent[body].(*ast.FuncDecl)
	if blank == nil || blank.Name != "_" || decl == nil || decl.Body != body || decl.Recv != nil || decl.Type.TypeParams != nil {
		return nil, site, false
	}
	site.record = jsonV2LocalRecord(p, p.Info.TypeOf(call.Args[1]))
	addr, _ := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if site.record == nil || c.recursiveRecords[site.record.typ] != nil || addr == nil || addr.Op != token.AND {
		return nil, site, false
	}
	id, _ := ast.Unparen(addr.X).(*ast.Ident)
	if id == nil {
		return nil, site, false
	}
	host, _ := p.Info.Uses[id].(*types.Var)
	if host == nil || !types.Identical(host.Type(), site.record.typ) {
		return nil, site, false
	}
	zero := false
	for _, raw := range body.List {
		if raw == stmt {
			break
		}
		a, ok := raw.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		v, _ := a.Lhs[0].(*ast.Ident)
		l, _ := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
		zero = zero || v != nil && p.Info.Defs[v] == host && l != nil && len(l.Elts) == 0 && types.Identical(p.Info.TypeOf(l), host.Type())
	}
	if !zero {
		return nil, site, false
	}
	indexes := map[*ast.IndexExpr]jsonV2DecodeIndex{}
	for use, ob := range p.Info.Uses {
		if ob == host && use != id && (use.Pos() <= stmt.End() || !c.jsonV2DecodeObservation(p, use, body, parent, indexes)) {
			return nil, site, false
		}
	}
	// A failed checked index must terminate exactly as Go with traceback off.
	// Do not admit this observer on a library entry or if any reachable source
	// could recover the panic, run deferred effects, or own another goroutine.
	if len(indexes) != 0 && (p.Name != "main" || len(c.pkgs) != 1 || !c.jsonV2TerminalPanicSafe()) {
		return nil, site, false
	}
	site.decodeIndexes, site.decode = indexes, call.Args[1]
	return stmt, site, true
}

func (c *Compiler) jsonV2DecodeObservation(p *Package, use *ast.Ident, body *ast.BlockStmt, parent map[ast.Node]ast.Node, indexes map[*ast.IndexExpr]jsonV2DecodeIndex) bool {
	var x ast.Node = fixtureOuter(use, parent)
	if sel, ok := parent[x].(*ast.SelectorExpr); ok && sel.X == x {
		s := p.Info.Selections[sel]
		if s == nil || s.Kind() != types.FieldVal || s.Indirect() || len(s.Index()) != 1 {
			return false
		}
		x = fixtureOuter(sel, parent)
		if idx, ok := parent[x].(*ast.IndexExpr); ok && idx.X == x {
			value := p.Info.Types[idx.Index].Value
			if value == nil {
				return false
			}
			at, ok := constant.Int64Val(constant.ToInt(value))
			text := goStr(p.Info.TypeOf(idx.X))
			if !ok || at < 0 || !text && !types.Identical(p.Info.TypeOf(idx.X), types.NewSlice(types.Typ[types.String])) {
				return false
			}
			indexes[idx] = jsonV2DecodeIndex{pos: at, text: text}
			x = fixtureOuter(idx, parent)
		} else if comp, ok := parent[x].(*ast.BinaryExpr); ok && (comp.Op == token.EQL || comp.Op == token.NEQ) {
			other := comp.X
			if other == x {
				other = comp.Y
			}
			id, _ := ast.Unparen(other).(*ast.Ident)
			if id == nil || p.Info.Uses[id] != types.Universe.Lookup("nil") {
				return false
			}
			x = fixtureOuter(comp, parent)
		} else if lenCall, ok := parent[x].(*ast.CallExpr); ok && len(lenCall.Args) == 1 && lenCall.Args[0] == x {
			if n, ok := ast.Unparen(lenCall.Fun).(*ast.Ident); ok && p.Info.Uses[n] == types.Universe.Lookup("len") {
				x = fixtureOuter(lenCall, parent)
			}
		}
	}
	print, _ := parent[x].(*ast.CallExpr)
	if print == nil || print.Ellipsis.IsValid() {
		return false
	}
	used := false
	for _, a := range print.Args {
		used = used || a == x
	}
	if !used {
		return false
	}
	fn := c.standardImportedFunc(p, print)
	stmt, _ := parent[fixtureOuter(print, parent)].(*ast.ExprStmt)
	return fn != nil && fn.Pkg().Path() == "fmt" && fn.Pkg().Scope().Lookup("Println") == fn &&
		stmt != nil && parent[stmt] == body
}

func (e Emitter) emitJSONV2DecodeIndex(n *ast.IndexExpr) string {
	p := e.c.jsonV2Buffer
	if p == nil {
		return ""
	}
	proof, ok := p.decodeIndexes[n]
	if !ok {
		return ""
	}
	get := "record_strings_index"
	if proof.text {
		get = "record_string_byte"
	}
	return fmt.Sprintf("crate::go_json_v2_record_decode::%s(%s, %di64)", get, e.eval(n.X, nil), proof.pos)
}

func (e Emitter) emitJSONV2Decode(stmt *ast.AssignStmt, site jsonV2BufferSite) string {
	if !e.production() || e.genericName != "" {
		e.reject(stmt, "JSON v2 Unmarshal requires the proved ordinary fresh zero local")
	}
	e.c.jsonV2Buffer.read, e.c.usesSlice, e.c.usesPtr = true, true, true
	var out strings.Builder
	read, src := "read_record", ""
	if site.decodeReader {
		e.c.jsonV2Buffer.readReader = true
		read, src = "read_record_string", e.eval(site.arg, types.Typ[types.String])
	} else {
		e.c.jsonV2Buffer.readBytes = true
		e.c.noteByteContentsArgument(site.arg)
		src = e.evalReadOnlySlice(site.arg, types.NewSlice(types.Typ[types.Byte]))
	}
	ptr := e.eval(site.decode, types.NewPointer(site.record.typ))
	fmt.Fprintf(&out, "crate::go_json_v2_record_decode::%s(%s, %s, |_g_read, _g_row, _g_key| {\nmatch _g_key {\n", read, src, ptr)
	for _, f := range site.record.fields {
		switch f.render {
		case "strings":
			fmt.Fprintf(&out, "b%q => _g_read.read_strings(&mut _g_row.%s),\n", f.member, name(f.field))
		default:
			fmt.Fprintf(&out, "b%q => { _g_row.%s = _g_read.read_%s()?; Ok(()) },\n", f.member, name(f.field), f.render)
		}
	}
	out.WriteString("_ => _g_read.skip(),\n}\n});\n")
	return out.String()
}
