package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const advancedStdoutFeature = "typed native fixed-format stdout/stderr"

type fixedOutputPart struct {
	literal                 string
	verb                    byte
	width, precision        int
	left, fields, goLiteral bool
}

// Do not replace the existing fmt sites. Use a new grammar for more
// directives on the authenticated limited output path only.
func parseFixedOutputFormat(text string) (parts []fixedOutputPart, extended, valid bool) {
	if len(text) > 4096 {
		return nil, false, false
	}
	for i := 0; i < len(text); {
		at := strings.IndexByte(text[i:], '%')
		if at == -1 {
			parts = append(parts, fixedOutputPart{literal: text[i:]})
			break
		}
		if at != 0 {
			parts = append(parts, fixedOutputPart{literal: text[i : i+at]})
		}
		i += at + 1
		if i == len(text) {
			return nil, false, false
		}
		if text[i] == '%' {
			parts = append(parts, fixedOutputPart{literal: "%"})
			i++
			continue
		}
		p := fixedOutputPart{precision: -1}
		switch text[i] {
		case '-':
			p.left = true
			i++
		case '+':
			p.fields = true
			i++
		case '#':
			p.goLiteral = true
			i++
		}
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			if p.width == 0 && text[i] == '0' {
				return nil, false, false // zero padding not in this grammar
			}
			p.width = p.width*10 + int(text[i]-'0')
			if p.width > 128 {
				return nil, false, false
			}
			i++
		}
		if i < len(text) && text[i] == '.' {
			i++
			start := i
			p.precision = 0
			for i < len(text) && text[i] >= '0' && text[i] <= '9' {
				p.precision = p.precision*10 + int(text[i]-'0')
				if p.precision > 32 {
					return nil, false, false
				}
				i++
			}
			if i == start {
				return nil, false, false
			}
		}
		if i == len(text) {
			return nil, false, false
		}
		p.verb = text[i]
		i++
		if !strings.ContainsRune("vTptdbxcqsfEe", rune(p.verb)) ||
			(p.fields || p.goLiteral) && (p.verb != 'v' || p.width != 0) ||
			p.width != 0 && !strings.ContainsRune("dsf", rune(p.verb)) ||
			p.left && p.width == 0 ||
			p.precision >= 0 && !strings.ContainsRune("fEe", rune(p.verb)) {
			return nil, false, false
		}
		if p.precision < 0 && strings.ContainsRune("fEe", rune(p.verb)) {
			p.precision = 6
		}
		extended = extended || p.width != 0 || p.fields || p.goLiteral || strings.ContainsRune("TpbfEe", rune(p.verb))
		parts = append(parts, p)
	}
	return parts, extended, true
}

type advancedStdoutPlan struct {
	scope  *plainSlicePrintScope
	parts  []fixedOutputPart
	stderr bool
}

func (c *Compiler) advancedStdoutGraph() bool { return len(c.advancedStdout) != 0 }

func (e Emitter) actualProcessStderr(x ast.Expr) *ast.Ident {
	if !e.c.stockAdvancedStderr || e.c.pkgs["os"] != nil {
		return nil
	}
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || s.Sel.Name != "Stderr" || e.p.Info.Selections[s] != nil {
		return nil
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
	v, bound := e.p.Info.ObjectOf(s.Sel).(*types.Var)
	if !ok || !bound || pkg.Imported().Path() != "os" || v.Pkg() != pkg.Imported() ||
		pkg.Imported().Scope().Lookup("Stderr") != v {
		return nil
	}
	ptr, ok := types.Unalias(v.Type()).(*types.Pointer)
	if !ok {
		return nil
	}
	n, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || pkg.Imported().Scope().Lookup("File") != n.Obj() {
		return nil
	}
	return id
}

func (e Emitter) advancedStderrSite(n *ast.CallExpr) *ast.Ident {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Fprintf" || f.Pkg().Scope().Lookup("Fprintf") != f ||
		len(n.Args) < 2 || n.Ellipsis.IsValid() {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.Params().Len() != 3 || s.Results().Len() != 2 ||
		!types.Identical(s.Params().At(1).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(2).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) || !goError(s.Results().At(1).Type()) {
		return nil
	}
	w, ok := types.Unalias(s.Params().At(0).Type()).(*types.Named)
	if !ok || w.Obj().Pkg() == nil || w.Obj().Pkg().Path() != "io" || w.Obj().Pkg().Scope().Lookup("Writer") != w.Obj() {
		return nil
	}
	return e.actualProcessStderr(n.Args[0])
}

func (c *Compiler) onlyAdvancedStderrImport(p *Package, im *ast.ImportSpec) bool {
	if !c.advancedStdoutGraph() {
		return false
	}
	// The source token can be a raw or an interpreted Go literal. Only
	// this checked adapter decodes it; the wider import gates stay sealed.
	path, err := strconv.Unquote(im.Path.Value)
	if err != nil || path != "os" {
		return false
	}
	binding := testImportObject(p, im)
	if binding == nil || binding.Imported().Path() != path {
		return false
	}
	found := false
	for id, obj := range p.Info.Uses {
		if obj != binding {
			continue
		}
		if !c.advancedStderrIDs[id] {
			return false
		}
		found = true
	}
	return found
}

func (c *Compiler) collectAdvancedStdout() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.advancedStdout = map[*ast.CallExpr]advancedStdoutPlan{}
	c.advancedStderrIDs = map[*ast.Ident]bool{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(x ast.Node) bool {
					if _, nested := x.(*ast.FuncLit); nested {
						return false
					}
					stmt, ok := x.(*ast.ExprStmt)
					if !ok {
						return true
					}
					n, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
					if !ok || n.Ellipsis.IsValid() || len(n.Args) == 0 {
						return true
					}
					at, stderr := 0, e.advancedStderrSite(n)
					if stderr != nil {
						at = 1
					} else if !e.nativePrintfBinding(n) {
						return true
					}
					v := p.Info.Types[n.Args[at]].Value
					if v == nil || v.Kind() != constant.String {
						return true
					}
					parts, extended, valid := parseFixedOutputFormat(constant.StringVal(v))
					if valid && !extended {
						i := at + 1
						for _, part := range parts {
							if part.verb == 0 {
								continue
							}
							if i == len(n.Args) {
								break
							}
							t := p.Info.TypeOf(n.Args[i])
							if part.verb == 'v' {
								row, _ := advancedFormatRecord(p, t)
								extended = extended || row != nil
							}
							if part.verb == 'x' {
								b, ok := types.Default(types.Unalias(t)).(*types.Basic)
								// Leave the existing exact unsigned-hex path byte-for-byte.
								extended = extended || ok && b.Info()&(types.IsString|types.IsInteger) != 0 && b.Info()&types.IsUnsigned == 0
							}
							i++
						}
					}
					if valid && (extended || stderr != nil || c.nativeSHA256 != nil && c.nativeSHA256.prints[n]) {
						c.advancedStdout[n] = advancedStdoutPlan{scope, parts, stderr != nil}
						if stderr != nil {
							c.advancedStderrIDs[stderr] = true
						}
					}
					return true
				})
			}
		}
	}
}

func advancedFormatTypeName(t types.Type) string {
	w := types.Default(types.Unalias(t))
	if b, ok := w.(*types.Basic); ok && (recordStdoutScalar(b) || b.Kind() == types.Float64) {
		// go/types can retain the aliases byte and rune (including the
		// default for an untyped rune). Go runtime reflection uses the
		// canonical underlying built-in identity for these aliases.
		return types.Typ[b.Kind()].Name()
	}
	if n, ok := w.(*types.Named); ok {
		return n.Obj().Pkg().Name() + "." + n.Obj().Name()
	}
	return ""
}

func advancedFormatRecord(p *Package, t types.Type) (*types.Struct, string) {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil, ""
	}
	shape := recordStdoutType(p, n)
	if shape.row == nil {
		return nil, ""
	}
	return shape.row, advancedFormatTypeName(n)
}

func (e Emitter) nativeFormattedSlot(x ast.Expr) bool {
	switch v := ast.Unparen(x).(type) {
	case *ast.UnaryExpr:
		return v.Op == token.AND && e.slotVar(v.X) != nil
	case *ast.Ident:
		o, ok := e.p.Info.Uses[v].(*types.Var)
		return ok && o.Pkg() == e.p.Type && o.Parent() != e.p.Type.Scope()
	}
	return false
}

func advancedRecordText(b *strings.Builder, v, label string, r *types.Struct, part fixedOutputPart) {
	if part.goLiteral {
		fmt.Fprintf(b, "_g_field.extend_from_slice(%s); ", rustByteLiteral(label))
	}
	b.WriteString("_g_field.push(b'{'); ")
	for i := 0; i < r.NumFields(); i++ {
		if i != 0 {
			sep := " "
			if part.goLiteral {
				sep = ", "
			}
			fmt.Fprintf(b, "_g_field.extend_from_slice(%s); ", rustByteLiteral(sep))
		}
		f := r.Field(i)
		if part.fields || part.goLiteral {
			fmt.Fprintf(b, "_g_field.extend_from_slice(%s); ", rustByteLiteral(f.Name()+":"))
		}
		field := v + "." + name(f.Name())
		if goStr(f.Type()) {
			if part.goLiteral {
				fmt.Fprintf(b, "_g_field.extend(crate::go_string::go_quote(&%s)); ", field)
			} else {
				fmt.Fprintf(b, "_g_field.extend_from_slice(%s.bytes()); ", field)
			}
		} else if part.goLiteral && types.Unalias(f.Type()).(*types.Basic).Info()&types.IsUnsigned != 0 {
			fmt.Fprintf(b, "write!(&mut _g_field, \"{:#x}\", %s).unwrap(); ", field)
		} else {
			fmt.Fprintf(b, "write!(&mut _g_field, \"{}\", %s).unwrap(); ", field)
		}
	}
	b.WriteString("_g_field.push(b'}'); ")
}

func (e Emitter) emitAdvancedStdoutPart(b *strings.Builder, x ast.Expr, v string, part fixedOutputPart, nativeDigest bool) {
	t := types.Default(types.Unalias(e.p.Info.TypeOf(x)))
	basic, _ := t.(*types.Basic)
	row, label := advancedFormatRecord(e.p, t)
	b.WriteString("{ let mut _g_field = Vec::<u8>::new(); ")
	done := true
	switch {
	case part.verb == 'T' && (row != nil || basic != nil) && advancedFormatTypeName(t) != "":
		fmt.Fprintf(b, "_g_field.extend_from_slice(%s); ", rustByteLiteral(advancedFormatTypeName(t)))
	case part.verb == 'v' && row != nil:
		advancedRecordText(b, v, label, row, part)
	case part.verb == 'p':
		ptr, ok := t.(*types.Pointer)
		if !ok || !e.nativeFormattedSlot(x) || e.slotPointerElem(t) == nil {
			done = false
			break
		}
		r, _ := advancedFormatRecord(e.p, ptr.Elem())
		if r == nil || r.NumFields() == 0 {
			done = false
			break
		}
		e.c.usesPtr, e.c.usesAdvancedAddress = true, true
		fmt.Fprintf(b, "%s.append_fixed_format_address(&mut _g_field); ", v)
	case part.verb == 'x' && nativeDigest && plainSHA256Bytes(t):
		fmt.Fprintf(b, "%s.with_values(|data| crate::go_fixed_output::hex_bytes(&mut _g_field, data)); ", v)
	case basic == nil || basic.Kind() == types.Uintptr || part.fields || part.goLiteral:
		done = false
	case part.verb == 's' && goStr(t):
		fmt.Fprintf(b, "_g_field.extend_from_slice(%s.bytes()); ", v)
	case part.verb == 'q' && goStr(t):
		fmt.Fprintf(b, "_g_field.extend(crate::go_string::go_quote(&%s)); ", v)
	case part.verb == 'x' && goStr(t):
		fmt.Fprintf(b, "crate::go_fixed_output::hex_bytes(&mut _g_field, %s.bytes()); ", v)
	case part.verb == 't' && basic.Info()&types.IsBoolean != 0:
		fmt.Fprintf(b, "write!(&mut _g_field, \"{}\", %s).unwrap(); ", v)
	case strings.ContainsRune("dbxc", rune(part.verb)) && basic.Info()&types.IsInteger != 0:
		e.basic(t, x)
		switch part.verb {
		case 'd':
			fmt.Fprintf(b, "write!(&mut _g_field, \"{}\", %s).unwrap(); ", v)
		case 'c':
			fmt.Fprintf(b, "crate::go_fixed_output::codepoint(&mut _g_field, %s as u64); ", v)
		case 'b', 'x':
			if basic.Info()&types.IsUnsigned == 0 {
				fmt.Fprintf(b, "if %s < 0 { _g_field.push(b'-'); } ", v)
				v = "(" + v + " as i64).unsigned_abs()"
			}
			fmt.Fprintf(b, "write!(&mut _g_field, \"{:%c}\", %s).unwrap(); ", part.verb, v)
		}
	case strings.ContainsRune("fEe", rune(part.verb)) && basic.Kind() == types.Float64:
		e.markFloat()
		switch part.verb {
		case 'f':
			e.c.advancedFloatFormats |= advancedFloatDecimal
		case 'e':
			e.c.advancedFloatFormats |= advancedFloatLower
		case 'E':
			e.c.advancedFloatFormats |= advancedFloatUpper
		}
		fmt.Fprintf(b, "crate::go_fixed_output::float(&mut _g_field, %s, b'%c', %d); ", v, part.verb, part.precision)
	default:
		done = false
	}
	if !done {
		e.reject(x, advancedStdoutFeature+" requires an admitted typed operand for %"+string(part.verb))
	}
	if part.width == 0 {
		b.WriteString("_g_native_line.extend_from_slice(&_g_field); ")
	} else {
		e.c.usesAdvancedWidth = true
		fmt.Fprintf(b, "let _g_pad = %dusize.saturating_sub(crate::go_string::rune_offsets(&_g_field).count()); ", part.width)
		if !part.left {
			b.WriteString("_g_native_line.extend(std::iter::repeat_n(b' ', _g_pad)); ")
		}
		b.WriteString("_g_native_line.extend_from_slice(&_g_field); ")
		if part.left {
			b.WriteString("_g_native_line.extend(std::iter::repeat_n(b' ', _g_pad)); ")
		}
	}
	b.WriteString("} ")
}

func (e Emitter) emitAdvancedStdout(stmt *ast.ExprStmt) string {
	call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	plan, ok := e.c.advancedStdout[call]
	if !ok {
		return ""
	}
	first, stream := 1, "stdout"
	if plan.stderr {
		first, stream = 2, "stderr"
	}
	args := call.Args[first:]
	e.checkSiblingTrapOrder(args, advancedStdoutFeature+" mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(args, advancedStdoutFeature+" mixes calls with potentially trapping operands")
	if len(args) > 1 {
		plan.scope.prepare(e)
		for _, a := range args {
			if !plan.scope.stable(e, a) && !plan.scope.directCall(e, a) {
				e.reject(a, advancedStdoutFeature+" with siblings requires stable local operands or direct calls")
			}
		}
	}
	e.c.usesAdvancedStdout = true
	var b strings.Builder
	b.WriteString("{ use std::io::Write as _; ")
	for i, a := range args {
		fmt.Fprintf(&b, "let _g_native_arg%d = %s; ", i, e.eval(a, types.Default(e.p.Info.TypeOf(a))))
	}
	b.WriteString("let mut _g_native_line = Vec::<u8>::new(); ")
	i := 0
	for _, part := range plan.parts {
		if part.verb == 0 {
			fmt.Fprintf(&b, "_g_native_line.extend_from_slice(%s); ", rustByteLiteral(part.literal))
			continue
		}
		if i == len(args) {
			e.reject(call, advancedStdoutFeature+" has a format argument count mismatch")
		}
		e.emitAdvancedStdoutPart(&b, args[i], fmt.Sprintf("_g_native_arg%d", i), part, e.c.nativeSHA256 != nil && e.c.nativeSHA256.prints[call])
		i++
	}
	if i != len(args) {
		e.reject(call, advancedStdoutFeature+" has a format argument count mismatch")
	}
	fmt.Fprintf(&b, "let mut _g_native_stream = std::io::%s().lock(); let _ = _g_native_stream.write_all(&_g_native_line); let _ = _g_native_stream.flush(); }\n", stream)
	return b.String()
}

const advancedNativeFormatRuntime = `
pub(crate) fn hex_bytes(out: &mut Vec<u8>, raw: &[u8]) {
    let hex = b"0123456789abcdef";
    for &v in raw { out.push(hex[(v >> 4) as usize]); out.push(hex[(v & 15) as usize]); }
}

pub(crate) fn codepoint(out: &mut Vec<u8>, v: u64) {
    let ch = u32::try_from(v).ok().and_then(char::from_u32).unwrap_or('\u{fffd}');
    let mut raw = [0u8; 4];
    out.extend_from_slice(ch.encode_utf8(&mut raw).as_bytes());
}

pub(crate) fn float(out: &mut Vec<u8>, v: f64, verb: u8, precision: usize) {
    use std::io::Write as _;
    if v.is_nan() { out.extend_from_slice(b"NaN"); return; }
    if v == f64::INFINITY { out.extend_from_slice(b"+Inf"); return; }
    if v == f64::NEG_INFINITY { out.extend_from_slice(b"-Inf"); return; }
    if verb == b'f' {
        write!(out, "{:.*}", precision, v).unwrap();
        return;
    }
    let text = format!("{:.*e}", precision, v);
    let (mantissa, exponent) = text.split_once('e').unwrap();
    let exponent: i32 = exponent.parse().unwrap();
    out.extend_from_slice(mantissa.as_bytes());
    out.push(verb);
    out.push(if exponent < 0 { b'-' } else { b'+' });
    write!(out, "{:02}", exponent.unsigned_abs()).unwrap();
}
`

// Called only for a proved ordinary local named record slot, never an
// inline/static live row. Address bytes are real and process-dependent.
const advancedAddressFormatRuntime = `
impl<T> Ptr<T> {
    pub(crate) fn append_fixed_format_address(&self, out: &mut Vec<u8>) {
        use std::io::Write as _;
        if let Some(slot) = self.0.as_ref() { write!(out, "{:p}", slot.as_ptr()).unwrap(); }
        else { out.extend_from_slice(b"0x0"); }
    }
}
`
