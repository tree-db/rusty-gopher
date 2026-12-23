package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// at is the first byte after an unescaped %. Both lowering and enclosing
// order detection use the same fixed-decimal grammar.
func fixedBinary64Verb(f string, at int) (end, precision int, issue string) {
	switch f[at] {
	case 'f':
		return at, 6, ""
	case '.':
		start, value := at+1, 0
		for at = start; at < len(f) && f[at] >= '0' && f[at] <= '9'; at++ {
			value = value*10 + int(f[at]-'0')
			if value > 32 {
				return at, -1, "fixed binary64 precision exceeds 32"
			}
		}
		if at == start || at == len(f) || f[at] != 'f' {
			return at, -1, "fixed binary64 format requires %f or a literal precision %.Nf"
		}
		return at, value, ""
	default:
		return at, -1, ""
	}
}

type formatDirective struct {
	plainUnicode bool
	plainDecimal bool
	bareValue    bool
	spacedHex bool
	end, precision         int
	verb                   byte
	binaryWidth            int
	binaryZero             bool
	decimalPadding         int
	diagnosticDecimalWidth int
	diagnosticHexPrecision int
	sharp                  bool
	sharpZeroPadding       int
}

// readFormatDirective is shared by the order preflight and formatBytes.
// at points just after %, including a second % for an escaped percent.
func readFormatDirective(f string, at int, diagnostics bool) (formatDirective, string) {
	if at == len(f) {
		return formatDirective{}, "incomplete format"
	}
	if f[at] == '#' && at+1 < len(f) && f[at+1] == 'U' {
		return formatDirective{end: at + 1, verb: 'U'}, ""
	}
	if diagnostics && f[at] == 'g' {
		return formatDirective{end: at, precision: -1, verb: 'g'}, ""
	}
	if diagnostics && f[at] == 'U' {
		return formatDirective{end: at, verb: 'U', plainUnicode: true}, ""
	}
	if diagnostics && f[at] == ' ' && at+1 < len(f) && f[at+1] == 'x' {
		return formatDirective{end: at + 1, verb: 'x', spacedHex: true}, ""
	}
	if diagnostics && f[at] == '#' && at+1 < len(f) && (f[at+1] == 'x' || f[at+1] == 'v' || f[at+1] == 'q') {
		return formatDirective{end: at + 1, verb: f[at+1], sharp: true}, ""
	}
	if diagnostics && at+2 < len(f) && f[at] == '#' && f[at+1] == '0' && f[at+2] >= '1' && f[at+2] <= '9' {
		j, width := at+2, 0
		for j < len(f) && f[j] >= '0' && f[j] <= '9' {
			if width <= 128 {
				width = width*10 + int(f[j]-'0')
			}
			j++
		}
		if j < len(f) && f[j] == 'x' && width <= 128 {
			return formatDirective{end: j, verb: 'x', sharp: true, sharpZeroPadding: width}, ""
		}
		return formatDirective{}, "test prefixed padded hex requires %#0Nx with width 1..128"
	}
	// Only canonical integer literals %0Nd / %0Nx, 1 <= N <= 128. Do not consume
	// other numeric-width directives (e.g. the diagnostic %016b).
	if f[at] == '0' && at+1 < len(f) && f[at+1] >= '1' && f[at+1] <= '9' {
		j, width := at+1, 0
		for j < len(f) && f[j] >= '0' && f[j] <= '9' {
			if width <= 128 {
				width = width*10 + int(f[j]-'0')
			}
			j++
		}
		if j < len(f) && (f[j] == 'd' || f[j] == 'x') {
			if width > 128 && f[j] == 'x' {
				return formatDirective{}, "zero-padded hex format width exceeds 128"
			}
			if width > 128 {
				return formatDirective{}, "zero-padded decimal format width exceeds 128"
			}
			return formatDirective{end: j, verb: f[j], decimalPadding: width}, ""
		}
	}
	// Scoped diagnostics can use a literal decimal width or hex
	// precision. Neither accepts a flag, argument index or star.
	if diagnostics && (f[at] == '.' || f[at] >= '1' && f[at] <= '9') {
		j, width := at, 0
		hex := f[at] == '.'
		if hex {
			j++
		}
		start := j
		for j < len(f) && f[j] >= '0' && f[j] <= '9' {
			if width <= 128 {
				width = width*10 + int(f[j]-'0')
			}
			j++
		}
		if j > start && j < len(f) && (hex && f[j] == 'x' || !hex && f[j] == 'd') {
			if width < 1 || width > 128 {
				return formatDirective{}, "numeric test diagnostic width or precision must be 1..128"
			}
			if hex {
				return formatDirective{end: j, verb: 'x', diagnosticHexPrecision: width}, ""
			}
			return formatDirective{end: j, verb: 'd', diagnosticDecimalWidth: width}, ""
		}
	}
	// Fmt only acts on zero-padding with a present width. Match this
	// exact no-width binary64 spelling with the existing %.Nf grammar.
	// A real width, other flags, dynamic arguments, and indexes stay out.
	if f[at] == '0' && at+1 < len(f) && f[at+1] == '.' {
		at++
	}
	end, precision, issue := fixedBinary64Verb(f, at)
	if issue != "" {
		return formatDirective{}, issue
	}
	if diagnostics && f[end] == '+' && end+1 < len(f) && f[end+1] == 'v' {
		end++
	}
	if diagnostics {
		j, width := end, 0
		for j < len(f) && f[j] >= '0' && f[j] <= '9' && width <= 4096 {
			width = width*10 + int(f[j]-'0')
			j++
		}
		if j < len(f) && f[j] == 'b' && width <= 4096 {
			return formatDirective{end: j, verb: 'b', binaryWidth: width, binaryZero: f[end] == '0'}, ""
		}
		if f[end] == 'x' {
			return formatDirective{end: end, verb: 'x'}, ""
		}
	}
	if !strings.ContainsRune("%cdsqvtf", rune(f[end])) {
		return formatDirective{}, "unsupported format verb (supported: %c, %d, %s, %q, %v in scoped uses, %t, %f/%.Nf, bare %#U and %%)"
	}
	return formatDirective{end: end, precision: precision, verb: f[end],
		plainDecimal: end == at && f[end] == 'd', bareValue: end == at && f[end] == 'v'}, ""
}

type formatOrder uint8

const (
	legacyFormat formatOrder = iota
	stringerFormat
	booleanFormat
	fixedBinary64Format
	sharpUnicodeFormat
	sharpDiagnosticFormat
	paddedDecimalFormat
	decimalMismatchFormat
)

func (k formatOrder) diagnostic() string {
	switch k {
	case decimalMismatchFormat:
		return "decimal format mismatch sibling expressions mix calls with potentially trapping operands"
	case paddedDecimalFormat:
		return "zero-padded decimal format sibling expressions mix calls with potentially trapping operands"
	case sharpUnicodeFormat:
		return "Unicode code-point format sibling expressions mix calls with potentially trapping operands"
	case fixedBinary64Format:
		return "fixed binary64 format sibling expressions mix calls with potentially trapping operands"
	case sharpDiagnosticFormat:
		return "sharp test diagnostic mixes calls with potentially trapping operands"
	case booleanFormat:
		return "boolean format sibling expressions mix calls with potentially trapping operands"
	default:
		return "static Stringer format sibling expressions mix calls with potentially trapping operands"
	}
}

// Both the renderer and the order walk use these same typed admission tests
// for the new behavior. Legacy directives retain their existing order policy.
func (e Emitter) formatExtension(d formatDirective, t types.Type, diagnostics bool) (formatOrder, *types.Func) {
	if d.sharp && diagnostics {
		if d.verb == 'q' && testStringSlice(t) {
			return sharpDiagnosticFormat, nil
		}
		t, basic := types.Unalias(t).(*types.Basic)
		if d.verb == 'v' || d.verb == 'q' && basic && t.Info()&types.IsString != 0 ||
			d.verb == 'x' && basic && t.Info()&types.IsUnsigned != 0 && t.Kind() != types.Uintptr {
			return sharpDiagnosticFormat, nil
		}
	}
	switch d.verb {
	case 'd':
		if d.plainDecimal && !diagnostics {
			if t, ok := t.(*types.Basic); ok && (t.Kind() == types.Float64 || t.Kind() == types.String) {
				return decimalMismatchFormat, nil
			}
		}
		t, ok := types.Unalias(t).(*types.Basic)
		if d.decimalPadding != 0 && ok && t.Info()&types.IsInteger != 0 && t.Kind() != types.Uintptr {
			return paddedDecimalFormat, nil
		}
	case 'x':
		t, ok := types.Unalias(t).(*types.Basic)
		if d.decimalPadding != 0 && ok && t.Info()&types.IsUnsigned != 0 && t.Kind() != types.Uintptr {
			return paddedDecimalFormat, nil
		}
	case 'U':
		if exactCodePointInteger(t) {
			return sharpUnicodeFormat, nil
		}
	case 'f':
		b, ok := types.Unalias(t).(*types.Basic)
		if (ok && goFloat64(b)) || diagnostics && e.nominalScalar(t) != nil && goFloat64(t) && types.NewMethodSet(t).Lookup(nil, "Format") == nil {
			return fixedBinary64Format, nil
		}
	case 't':
		b, ok := t.(*types.Basic)
		if ok && b.Info()&types.IsBoolean != 0 {
			return booleanFormat, nil
		}
	case 's', 'v':
		if diagnostics && d.bareValue {
			if method := e.finiteValueDiagnosticStringer(t); method != nil {
				return stringerFormat, method
			}
		}
		if d.verb == 's' || diagnostics {
			if method := e.staticTestStringer(t); method != nil {
				return stringerFormat, method
			}
			if a, ok := types.Unalias(t).(*types.Array); ok && diagnostics && d.verb == 'v' {
				if method := e.staticTestStringer(a.Elem()); method != nil {
					return stringerFormat, method
				}
			}
		}
	}
	return legacyFormat, nil
}

func (e Emitter) directPaddedDecimalSprintf(n *ast.CallExpr) bool {
	f := e.c.standardImportedFunc(e.p, n)
	return f != nil && f.Pkg().Path() == "fmt" && f.Pkg().Scope().Lookup("Sprintf") == f
}

const paddedHexErrorSnapshotDiagnostic = "padded fmt.Errorf sibling effect needs stable unaddressed lexical scalars or constants"

// Reuse the already checked unsigned renderer, not Go's dynamic format
// dispatch, and do not extend the separate %w or decimal-padding paths.
func (e Emitter) directPaddedHexErrorf(n *ast.CallExpr) bool {
	if len(n.Args) == 0 || hasBareErrorWrap(e.p.Info.Types[n.Args[0]]) {
		return false
	}
	f := e.c.standardImportedFunc(e.p, n)
	return f != nil && f.Pkg().Path() == "fmt" && f.Pkg().Scope().Lookup("Errorf") == f
}

// A caller can reach an exact stock Sprintf mismatch through an ordinary
// helper in another file. Select the same order proof before emitting it.
func (c *Compiler) collectDecimalMismatchOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && e.formatOrderCall(call) == decimalMismatchFormat {
					c.decimalMismatchOrder = true
				}
				return !c.decimalMismatchOrder
			})
			if c.decimalMismatchOrder {
				return
			}
		}
	}
}

func (c *Compiler) collectPaddedDecimalOrder() {
	// A caller can reach a padded formatter through an ordinary local
	// helper in another file. Demand the same ordering before emission.
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.paddedHexErrorOrder {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if ok && e.formatOrderCall(call) == paddedDecimalFormat {
					c.paddedDecimalOrder = true
					c.paddedHexErrorOrder = e.directPaddedHexErrorf(call)
					return !c.paddedHexErrorOrder
				}
				return true
			})
			if c.paddedHexErrorOrder {
				return
			}
		}
	}
}

// Unselected and dead syntax does not make an unsupported translation
// harmless. Any emitted sharp diagnostic can enable its whole source graph.
func (c *Compiler) collectSharpDiagnosticOrder() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.sharpDiagnosticOrder {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) < 2 || call.Ellipsis.IsValid() {
					return true
				}
				sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if sel == nil {
					return true
				}
				m := p.Info.Selections[sel]
				if m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "testing" {
					return true
				}
				switch m.Obj().Name() {
				case "Errorf", "Fatalf", "Logf":
					f := p.Info.Types[call.Args[0]].Value
					if f != nil && f.Kind() == constant.String {
						s := constant.StringVal(f)
						for i := 0; i+1 < len(s); i++ {
							if s[i] != '%' {
								continue
							}
							if s[i+1] == '%' {
								i++
								continue
							}
							if i+2 < len(s) && s[i+1] == '#' && (s[i+2] == 'v' || s[i+2] == 'x') {
								c.sharpDiagnosticOrder = true
								return false
							}
						}
					}
				}
				return true
			})
			if c.sharpDiagnosticOrder {
				return
			}
		}
	}
}

// These are the direct typed routes to the extended formatBytes renderer.
// The local formatted reporter has its own order check and its narrower
// grammar does not admit any of these extensions.
func (e Emitter) formatOrderCall(call *ast.CallExpr) formatOrder {
	if len(call.Args) < 2 || call.Ellipsis.IsValid() {
		return legacyFormat
	}
	tv := e.p.Info.Types[call.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return legacyFormat
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return legacyFormat
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return legacyFormat
	}
	fn, ok := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return legacyFormat
	}
	diagnostics, logf := false, false
	switch fn.Pkg().Path() {
	case "fmt":
		pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
		if !ok || pkg.Imported() != fn.Pkg() || e.c.pkgs["fmt"] != nil ||
			fn.Name() != "Sprintf" && fn.Name() != "Errorf" {
			return legacyFormat
		}
	case "testing":
		m := e.p.Info.Selections[sel]
		if m == nil || m.Kind() != types.MethodVal || m.Obj() != fn || !e.testHandle(id) ||
			fn.Name() != "Errorf" && fn.Name() != "Fatalf" && fn.Name() != "Logf" {
			return legacyFormat
		}
		logf = fn.Name() == "Logf"
		if logf {
			for _, a := range call.Args[1:] {
				if !testLogfArg(e.p.Info.TypeOf(a)) {
					return legacyFormat
				}
			}
		}
		diagnostics = true
	default:
		return legacyFormat
	}
	f := constant.StringVal(tv.Value)
	order, arg := legacyFormat, 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		if dynamicRuneWidthAt(f, i) {
			if diagnostics {
				return legacyFormat
			}
			if _, _, ok := e.dynamicRuneFormatTypes(call, arg); !ok {
				return legacyFormat
			}
			arg += 2
			i += 2
			continue
		}
		d, issue := readFormatDirective(f, i+1, diagnostics)
		if issue != "" {
			return legacyFormat
		}
		i = d.end
		if d.decimalPadding != 0 && !e.directPaddedDecimalSprintf(call) &&
			!(d.verb == 'x' && e.directPaddedHexErrorf(call)) {
			return legacyFormat
		}
		if d.verb == '%' {
			continue
		}
		if arg == len(call.Args) {
			return legacyFormat
		}
		typ := e.p.Info.TypeOf(call.Args[arg])
		if logf && testLogfBinary64(typ) && d.verb != 'f' {
			return legacyFormat
		}
		kind, _ := e.formatExtension(d, typ, diagnostics)
		if kind == decimalMismatchFormat && (fn.Pkg().Path() != "fmt" || fn.Name() != "Sprintf") {
			return legacyFormat
		}
		if (d.verb == 'f' || d.verb == 't' || d.verb == 'U' || d.decimalPadding != 0) && kind == legacyFormat {
			return legacyFormat
		}
		order = max(order, kind)
		arg++
	}
	if arg != len(call.Args) {
		return legacyFormat
	}
	return order
}
