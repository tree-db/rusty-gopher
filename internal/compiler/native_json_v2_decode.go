package compiler

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

const jsonV2RecordDecodeFeature = jsonV2BufferPath + ".Unmarshal/UnmarshalRead"

//go:embed runtime/json_v2_record_decode.rs
var jsonV2RecordDecodeRuntime string

type jsonV2DecodeSite struct {
	input          ast.Expr      // original string operand; never decoded into compiler constants
	dest           ast.Expr      // original address of the same Go record slot
	byteConversion *ast.CallExpr // exact temporary []byte operand of Unmarshal, nil for UnmarshalRead
}

func jsonV2InputConstant(p *Package, x ast.Expr) (string, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

// Prove an exact value without replacing its runtime evaluation. Only an
// unescaped single local initialized by a constant in this same body can
// stand in for a constant expression. Copies of the string can still be read.
func jsonV2DecodeInput(p *Package, body *ast.BlockStmt, at *ast.AssignStmt, x ast.Expr, parent map[ast.Node]ast.Node) (string, bool) {
	if literal, ok := jsonV2InputConstant(p, x); ok {
		return literal, true
	}
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return "", false
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) {
		return "", false
	}
	var initializer ast.Expr
	for _, n := range body.List {
		if n == at {
			break
		}
		a, _ := n.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		if decl, ok := a.Lhs[0].(*ast.Ident); ok && p.Info.Defs[decl] == v {
			initializer = a.Rhs[0]
			break
		}
	}
	if initializer == nil {
		return "", false
	}
	for use, obj := range p.Info.Uses {
		if obj != v {
			continue
		}
		host := fixtureOuter(use, parent)
		switch n := parent[host].(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				return "", false
			}
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if lhs == host {
					return "", false
				}
			}
		case *ast.RangeStmt:
			if n.Key == host || n.Value == host {
				return "", false
			}
		}
	}
	return jsonV2InputConstant(p, initializer)
}

// encoding/json.Token is a recognizer here, not the generated decoder. This
// deliberately excludes Unicode escapes (v1 replaces unpaired surrogates),
// unknown fields, duplicates, options, and all array elements but strings
// and null. Within this finite UTF-8 grammar v1 and the pinned v2 accept the
// same syntax. Keep decimal integer range, and the exact object/member/array
// boundaries, rather than using a pre-decoded value as the code generator.
func jsonV2ValidRecordInput(raw string, record *jsonV2RecordPlan) bool {
	if len(raw) > 4096 || !utf8.ValidString(raw) || strings.Contains(raw, "\\u") || len(record.fields) > 16 {
		return false
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.UseNumber()
	t, err := d.Token()
	if err != nil {
		return false
	}
	eof := func() bool {
		_, err := d.Token()
		return err == io.EOF
	}
	if t == nil {
		return eof()
	}
	if t != json.Delim('{') {
		return false
	}
	kinds := make(map[string]string, len(record.fields))
	for _, f := range record.fields {
		kinds[f.member] = f.render
	}
	seen := make(map[string]bool, len(record.fields))
	for d.More() {
		k, err := d.Token()
		key, ok := k.(string)
		if err != nil || !ok || kinds[key] == "" || seen[key] {
			return false
		}
		seen[key] = true
		v, err := d.Token()
		if err != nil {
			return false
		}
		if v == nil {
			continue // v2 null sets the concrete field's zero value.
		}
		switch kinds[key] {
		case "int":
			number, ok := v.(json.Number)
			if !ok {
				return false
			}
			if _, err := strconv.ParseInt(string(number), 10, 64); err != nil {
				return false
			}
		case "bool":
			if _, ok := v.(bool); !ok {
				return false
			}
		case "string":
			if _, ok := v.(string); !ok {
				return false
			}
		case "strings":
			if v != json.Delim('[') {
				return false
			}
			for i := 0; d.More(); i++ {
				elem, err := d.Token()
				if err != nil || i == 32 {
					return false
				}
				if _, ok := elem.(string); elem != nil && !ok {
					return false
				}
			}
			if end, err := d.Token(); err != nil || end != json.Delim(']') {
				return false
			}
		default:
			return false
		}
	}
	end, err := d.Token()
	return err == nil && end == json.Delim('}') && eof()
}

func (c *Compiler) jsonV2StringReaderOperand(p *Package, expr ast.Expr) ast.Expr {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != "strings" || f.Pkg().Scope().Lookup("NewReader") != f ||
		!types.Identical(types.Default(p.Info.TypeOf(call.Args[0])), types.Typ[types.String]) {
		return nil
	}
	sig := f.Type().(*types.Signature)
	reader, _ := f.Pkg().Scope().Lookup("Reader").(*types.TypeName)
	if reader == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(), types.NewPointer(reader.Type())) {
		return nil
	}
	// An immediately consumed *strings.Reader has no external observers,
	// calls no user code and cannot fail before EOF. Its exact byte stream
	// is the string value itself, including NULs and decoded Go escapes.
	return call.Args[0]
}

func jsonV2DecodeStringSlice(t types.Type) bool {
	return types.Identical(t, types.NewSlice(types.Typ[types.String]))
}

// Do not expose a slice header with a model-specific spare capacity.
// The fresh decoded record may be printed as a value, and ordinary scalar
// field reads are unrestricted. A []string field may be read by index,
// nil comparison, len, or range; the slice header itself may not escape.
func (c *Compiler) jsonV2RecordAfterDecode(p *Package, owner *types.Var, addressUse *ast.Ident, at *ast.AssignStmt, parent map[ast.Node]ast.Node) bool {
	for id, obj := range p.Info.Uses {
		if obj != owner || id == addressUse {
			continue
		}
		if id.Pos() <= at.End() || parent[id] == nil {
			return false
		}
		host := fixtureOuter(id, parent)
		switch n := parent[host].(type) {
		case *ast.CallExpr:
			if len(n.Args) != 1 || n.Args[0] != host || n.Ellipsis.IsValid() ||
				!plainPrintlnIdentity(c.standardImportedFunc(p, n)) {
				return false
			}
			if stmt, ok := parent[fixtureOuter(n, parent)].(*ast.ExprStmt); !ok || ast.Unparen(stmt.X) != n {
				return false
			}
		case *ast.SelectorExpr:
			sel := p.Info.Selections[n]
			if n.X != host || sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
				return false
			}
			if !jsonV2DecodeStringSlice(p.Info.TypeOf(n)) {
				continue
			}
			field := fixtureOuter(n, parent)
			switch use := parent[field].(type) {
			case *ast.IndexExpr:
				if use.X != field {
					return false
				}
			case *ast.CallExpr:
				fn, _ := ast.Unparen(use.Fun).(*ast.Ident)
				if fn == nil || p.Info.Uses[fn] != types.Universe.Lookup("len") ||
					len(use.Args) != 1 || use.Args[0] != field || use.Ellipsis.IsValid() {
					return false
				}
			case *ast.BinaryExpr:
				other := use.X
				if use.X == field {
					other = use.Y
				} else if use.Y != field {
					return false
				}
				n, _ := ast.Unparen(other).(*ast.Ident)
				if (use.Op != token.EQL && use.Op != token.NEQ) || n == nil || p.Info.Uses[n] != types.Universe.Lookup("nil") {
					return false
				}
			case *ast.RangeStmt:
				if use.X != field {
					return false
				}
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (c *Compiler) jsonV2RecordDecodeSite(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) (*ast.AssignStmt, jsonV2BufferSite, bool) {
	var site jsonV2BufferSite
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil, site, false
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != jsonV2BufferPath ||
		(f.Name() != "Unmarshal" && f.Name() != "UnmarshalRead") || f.Pkg().Scope().Lookup(f.Name()) != f {
		return nil, site, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(1).Type(), types.Universe.Lookup("any").Type()) || !goError(sig.Results().At(0).Type()) {
		return nil, site, false
	}
	stmt, _ := parent[fixtureOuter(call, parent)].(*ast.AssignStmt)
	if stmt == nil || stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 ||
		ast.Unparen(stmt.Rhs[0]) != call {
		return nil, site, false
	}
	drop, _ := stmt.Lhs[0].(*ast.Ident)
	body, _ := parent[stmt].(*ast.BlockStmt)
	fn, _ := parent[body].(*ast.FuncDecl)
	if drop == nil || drop.Name != "_" || fn == nil || fn.Body != body || fn.Recv != nil || fn.Type.TypeParams != nil {
		return nil, site, false
	}
	noJump := true
	ast.Inspect(body, func(n ast.Node) bool {
		if j, ok := n.(*ast.BranchStmt); ok && j.Tok == token.GOTO {
			noJump = false
		}
		return noJump
	})
	if !noJump {
		return nil, site, false
	}
	addr, _ := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil, site, false
	}
	id, _ := ast.Unparen(addr.X).(*ast.Ident)
	if id == nil {
		return nil, site, false
	}
	owner, _ := p.Info.Uses[id].(*types.Var)
	record := jsonV2LocalRecord(p, p.Info.TypeOf(call.Args[1]))
	if owner == nil || record == nil || owner.Type() != record.typ || c.recursiveRecords[record.typ] != nil ||
		record.typ.Underlying().(*types.Struct).NumFields() != len(record.fields) {
		return nil, site, false
	}
	fresh := false
	for _, n := range body.List {
		if n == stmt {
			break
		}
		a, _ := n.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		out, _ := a.Lhs[0].(*ast.Ident)
		if out == nil || p.Info.Defs[out] != owner {
			continue
		}
		lit, _ := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
		fresh = lit != nil && len(lit.Elts) == 0 && p.Info.TypeOf(lit) == record.typ
		break
	}
	if !fresh || !c.jsonV2RecordAfterDecode(p, owner, id, stmt, parent) {
		return nil, site, false
	}
	var input ast.Expr
	var byteConversion *ast.CallExpr
	if f.Name() == "Unmarshal" {
		byteSlice := types.NewSlice(types.Typ[types.Byte])
		cast, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
		if cast != nil && len(cast.Args) == 1 && !cast.Ellipsis.IsValid() && p.Info.Types[cast.Fun].IsType() &&
			types.Identical(p.Info.TypeOf(cast), byteSlice) &&
			types.Identical(types.Default(p.Info.TypeOf(cast.Args[0])), types.Typ[types.String]) &&
			types.Identical(sig.Params().At(0).Type(), byteSlice) {
			input, byteConversion = cast.Args[0], cast // The ephemeral copy cannot escape.
		}
	} else {
		param, _ := types.Unalias(sig.Params().At(0).Type()).(*types.Named)
		if param != nil && param.Obj().Pkg() != nil && param.Obj().Pkg().Path() == "io" &&
			param.Obj().Pkg().Scope().Lookup("Reader") == param.Obj() {
			input = c.jsonV2StringReaderOperand(p, call.Args[0])
		}
	}
	if input == nil {
		return nil, site, false
	}
	raw, ok := jsonV2DecodeInput(p, body, stmt, input, parent)
	if !ok || !jsonV2ValidRecordInput(raw, record) {
		return nil, site, false
	}
	site.record = record
	site.decode = &jsonV2DecodeSite{input: input, dest: call.Args[1], byteConversion: byteConversion}
	return stmt, site, true
}

func (c *Compiler) jsonV2DecodeCertifiedRecord(t *types.Named) bool {
	return c.jsonV2Buffer != nil && c.jsonV2Buffer.decodedRecords[t]
}

func (e Emitter) emitJSONV2RecordDecode(stmt *ast.AssignStmt, site jsonV2BufferSite) string {
	if !e.production() || e.genericName != "" {
		e.reject(stmt, "JSON v2 decoding requires the proved ordinary local record slot")
	}
	e.c.jsonV2Buffer.decoded = true
	e.c.usesSlice, e.c.usesPtr = true, true
	var out strings.Builder
	fmt.Fprintf(&out, "{ let _g_json_input = %s; let _g_json_dst = %s;\n",
		e.eval(site.decode.input, types.Typ[types.String]), e.eval(site.decode.dest, types.NewPointer(site.record.typ)))
	out.WriteString("crate::go_json_v2_decode::decode_record(_g_json_input.bytes(), _g_json_dst, |_g_json_key, _g_json, _g_rec| {\n")
	out.WriteString("match _g_json_key {\n")
	for _, f := range site.record.fields {
		fmt.Fprintf(&out, "b%q => { _g_rec.%s = _g_json.read_%s()?; Ok(()) },\n", f.member, name(f.field), f.render)
	}
	out.WriteString("_ => Err(crate::go_json_v2_decode::DecodeError),\n")
	out.WriteString("} }).expect(\"certified JSON v2 input must parse\"); }\n")
	if cast := site.decode.byteConversion; cast != nil {
		// This emitted site consumes only the original string's bytes.
		// Its temporary Go []byte header has no runtime observer.
		e.c.noteByteContentsArgument(cast)
	}
	return out.String()
}
