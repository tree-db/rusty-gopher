package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Use the same Go strconv.CanBackquote rule for a scalar and for every
// exact string element of a checked slice. The fallback handles raw bytes.
const sharpQuoteOperand = "{ let raw = (%[1]s).bytes(); if std::str::from_utf8(raw).is_ok_and(|v| !v.contains(char::from_u32(0xfeff).unwrap())) && raw.iter().all(|&b| (b >= 32 || b == 9) && b != 0x60 && b != 0x7f) { _g_error_line.push(0x60); _g_error_line.extend_from_slice(raw); _g_error_line.push(0x60); } else { _g_error_line.extend(crate::go_string::go_quote(&(%[1]s))); } } "

func (e Emitter) appendNominalDecimal(pre, out *strings.Builder, call *ast.CallExpr, x ast.Expr, slot string, d formatDirective) bool {
	if !e.production() || e.example || e.genericName != "" || d.verb != 'd' || d.decimalPadding != 0 ||
		!e.plainNominalDecimal(e.p.Info.TypeOf(x)) {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "fmt" || f.Pkg().Scope().Lookup(f.Name()) != f ||
		f.Name() != "Sprintf" && e.exactWrappedErrorOp(call) != wrapFormat {
		return false
	}
	e.checkStableScalarSnapshots(call.Args[1:], "nominal decimal formatting requires stable eager operands across sibling calls")
	fmt.Fprintf(pre, "let %s = %s; ", slot, e.eval(x, nil))
	fmt.Fprintf(out, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{}\", %s).unwrap(); } ", slot)
	return true
}

func (e Emitter) formatBytes(n *ast.CallExpr, diagnostics bool) string {
	return e.formatOutput(n, diagnostics, false)
}

func (e Emitter) formatOutput(n *ast.CallExpr, diagnostics, wrapping bool) string {
	return e.formatOutputChecked(n, diagnostics, wrapping, false)
}

func (e Emitter) formatOutputChecked(n *ast.CallExpr, diagnostics, wrapping, logf bool) string {
	if n.Ellipsis.IsValid() {
		e.reject(n, "formatted spread not lowered")
	}
	if len(n.Args) == 0 {
		e.reject(n, "formatted calls require a format")
	}
	tv := e.p.Info.Types[n.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		e.reject(n.Args[0], "formatted calls require a constant format")
	}
	e.checkSiblingTrapOrder(n.Args[1:], "formatted arguments mix calls with potentially trapping operands")
	f := constant.StringVal(tv.Value)
	borrowedStdout := e.borrowedProcessFmt(n, true)
	borrowedScalar := borrowedStdout || e.borrowedProcessFmt(n, false)
	stdout := e.c.nativePrintfs[n] != nil || borrowedStdout
	stringSliceSprintf := !diagnostics && !wrapping && !stdout && e.production() &&
		!e.example && e.genericName == "" && e.c.stringSliceSprintfCalls[n]
	intSliceSprintf := !diagnostics && !wrapping && !stdout && e.production() &&
		!e.example && e.genericName == "" && e.c.intSliceSprintfCalls[n]
	var decimalStringers []*types.Func
	if !diagnostics && !wrapping && !stdout {
		decimalStringers = e.constDecimalStringers(n, f)
	}
	var b, pre strings.Builder
	var cause string
	b.WriteString("let mut _g_error_line = Vec::<u8>::new(); ")
	arg := 1
	sliceDisplay := false
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			fmt.Fprintf(&b, "_g_error_line.push(%d); ", f[i])
			continue
		}
		if !diagnostics && !wrapping && !stdout && dynamicRuneWidthAt(f, i) {
			e.appendDynamicRuneFormat(&pre, &b, n, arg)
			arg += 2
			i += 2
			continue
		}
		var d formatDirective
		var issue string
		if wrapping && i+1 < len(f) && f[i+1] == 'w' {
			d = formatDirective{end: i + 1, verb: 'w'}
		} else if diagnostics && i+1 < len(f) && f[i+1] == 'p' {
			d = formatDirective{end: i + 1, verb: 'p'}
		} else if stdout && i+1 < len(f) && f[i+1] == 'x' {
			d = formatDirective{end: i + 1, verb: 'x'}
		} else {
			d, issue = readFormatDirective(f, i+1, diagnostics)
		}
		if issue != "" {
			e.reject(n, issue)
		}
		i = d.end
		if stdout && (d.decimalPadding != 0 || (!strings.ContainsRune("%cdxUsqt", rune(d.verb)) && !(d.verb == 'v' && (e.c.closedValueIfaceOrder || borrowedStdout)))) {
			e.reject(n, nativePrintfFeature+" supports bare %c, %d, %x, %#U, %s, %q, %t and %%")
		}
		testPaddedHex := d.verb == 'x' && d.decimalPadding != 0 && diagnostics && e.typedTestNumericDiagnostic(n)
		plainPaddedHexErrorf := !diagnostics && !wrapping && d.verb == 'x' && d.decimalPadding != 0 && e.directPaddedHexErrorf(n)
		wrappedPaddedHexErrorf := !diagnostics && wrapping && !stdout && d.verb == 'x' &&
			d.decimalPadding != 0 && e.production() && !e.example && e.genericName == "" &&
			e.exactWrappedErrorOp(n) == wrapFormat
		if plainPaddedHexErrorf || wrappedPaddedHexErrorf {
			e.checkStableScalarSnapshots(n.Args[1:], paddedHexErrorSnapshotDiagnostic)
		}
		if d.decimalPadding != 0 && !testPaddedHex && !e.directPaddedDecimalSprintf(n) && !plainPaddedHexErrorf && !wrappedPaddedHexErrorf {
			if d.verb == 'x' {
				e.reject(n, "zero-padded hex format requires direct fmt.Sprintf or nonwrapping fmt.Errorf")
			}
			e.reject(n, "zero-padded decimal format requires direct fmt.Sprintf")
		}
		if d.verb == '%' {
			b.WriteString("_g_error_line.push(37); ")
			continue
		}
		if arg >= len(n.Args) {
			e.reject(n, "format argument count mismatch")
		}
		x := n.Args[arg]
		arg++
		typ := e.p.Info.TypeOf(x)
		if logf && testLogfBinary64(typ) && d.verb != 'f' {
			e.reject(x, "Logf binary64 requires a fixed decimal %f directive")
		}
		if borrowedScalar {
			typ = types.Unalias(types.Default(typ))
			if d.verb == 'v' {
				// No flags, indexing, width, precision or method dispatch.
				d.verb = borrowedPrintfScalarVerb(typ)
			}
		}
		y := fmt.Sprintf("_g_format_arg_%d", arg)
		if diagnostics && !wrapping && d.bareValue {
			if code := e.emitStockSectionReaderFormat(n, x); code != "" {
				fmt.Fprintf(&pre, "let %s = %s; ", y, code)
				fmt.Fprintf(&b, "%s.append_stock_section_test_value(&mut _g_error_line); ", y)
				continue
			}
		}
		if d.verb == 'g' {
			if !diagnostics || wrapping || stdout || !e.stockTestGeneralFloat64(n, d, typ) {
				e.reject(x, "bare %g requires a checked builtin binary64 testing diagnostic")
			}
			e.c.usesGoShortestFloat = true
			e.markFloat()
			fmt.Fprintf(&pre, "let %s: f64 = %s; ", y, e.eval(x, types.Typ[types.Float64]))
			fmt.Fprintf(&b, "crate::go_string::append_go_shortest_f64(&mut _g_error_line, %s); ", y)
			continue
		}
		if p := e.c.wallStockFlow; p != nil && diagnostics && !wrapping && d.bareValue &&
			p.formatValue[n][ast.Unparen(x)] {
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, p.abi.stamp))
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice(%s.go_text().bytes()); ", y)
			continue
		}
		if e.c.wallCalendarUTCProfile && !diagnostics && !wrapping && !stdout && d.verb == 'q' &&
			i > 0 && f[i-1] == '%' && plainStockByteRuneDirective(d, i, typ) &&
			workerStockCall(e.c, e.p, n, "fmt", "Sprintf") {
			e.c.usesPlainByteRuneQuote = true
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, typ))
			fmt.Fprintf(&b, "crate::go_string::append_plain_byte_rune_quote(&mut _g_error_line, %s); ", y)
			continue
		}
		if diagnostics && e.example && e.p.rebuiltFmt == nil && !d.sharp && d.verb == 'v' && exactIntSlice(typ) {
			// Read the staged header only after every Go argument has run.
			e.c.usesExampleIntSlice = true
			sliceDisplay = true
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, typ))
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice(crate::go_example::render_ints(&%s).bytes()); ", y)
			continue
		}
		if stringSliceSprintf {
			// All operands are stable local header reads. Stage the headers
			// before touching their backing, as for other fmt arguments.
			e.c.usesSlice, e.c.usesStringSliceSprintf = true, true
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, typ))
			fmt.Fprintf(&b, "_g_error_line.push(b'['); %s.with_values(|data| { for (i, item) in data.iter().enumerate() { if i != 0 { _g_error_line.push(b' '); } _g_error_line.extend_from_slice(item.bytes()); } }); _g_error_line.push(b']'); ", y)
			continue
		}
		if d.verb == 'p' && diagnostics {
			if e.test && !e.example && scalarPointerElem(typ) == types.Typ[types.String] && e.typedTestNumericDiagnostic(n) {
				e.c.usesPtr, e.c.usesScalarPointerDiagnostic = true, true
				fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
				// Unlike %%v, bare %%p renders a typed nil as 0x0.
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{:#x}\", %s.scalar_diagnostic_address().unwrap_or(0)).unwrap(); } ", y)
				continue
			}
			if e.recursivePointer(typ) == nil {
				e.reject(x, "bare %p test diagnostic requires a proved recursive record pointer")
			}
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
			fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{:p}\", %s.diagnostic_address()).unwrap(); } ", y)
			continue
		}
		if intSliceSprintf {
			// Evaluate each header once before using the live visible backing.
			// Signed decimal needs no type dispatch for the checked []int ABI.
			e.c.usesSlice, e.c.usesIntSliceSprintf = true, true
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, typ))
			fmt.Fprintf(&b, "{ use std::io::Write as _; _g_error_line.push(b'['); %s.with_values(|data| { for (i, item) in data.iter().enumerate() { if i != 0 { _g_error_line.push(b' '); } write!(&mut _g_error_line, \"{}\", item).unwrap(); } }); _g_error_line.push(b']'); } ", y)
			continue
		}
		if d.verb == 'w' {
			if cause != "" || !goError(typ) {
				e.reject(x, "fmt.Errorf wrapping requires exactly one bare %w and a builtin error operand")
			}
			cause = y
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
			fmt.Fprintf(&b, "match &%s { Some(e)=>_g_error_line.extend_from_slice(%s), None=>_g_error_line.extend_from_slice(b\"%%!w(<nil>)\") }; ", y, e.errorByteView("e"))
			continue
		}
		if !diagnostics && !stdout && e.appendNominalDecimal(&pre, &b, n, x, y, d) {
			continue
		}
		if wrapping {
			// No new dynamic fmt method dispatch on another operand.
			if _, scalar := types.Unalias(typ).(*types.Basic); !scalar && !(d.verb == 'v' && goError(typ)) {
				e.reject(x, "fmt.Errorf with %w requires builtin formatting operands")
			}
		}
		if d.verb == 'v' && !diagnostics && !wrapping && !d.sharp && e.closedBareScalarFormat(n, typ) {
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
			if goStr(typ) {
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice(%s.bytes()); ", y)
			} else {
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice(%s.to_string().as_bytes()); ", y)
			}
			continue
		}
		stdoutErrorText := stdout && d.verb == 's' && goError(typ)
		if stdoutErrorText {
			e.checkErrorStdout(x)
		}
		if stdout && !stdoutErrorText {
			scalar, ok := typ.(*types.Basic)
			if !ok || scalar.Kind() == types.Uintptr {
				e.reject(x, nativePrintfFeature+" requires exact builtin formatting operands")
			}
			if d.verb == 'x' {
				if scalar.Info()&types.IsUnsigned == 0 {
					e.reject(x, nativePrintfFeature+" %x requires an exact builtin unsigned integer")
				}
				fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{:x}\", %s).unwrap(); } ", y)
				continue
			}
		}
		if wrapping && !diagnostics && !stdout && d.verb == 'v' && !d.sharp &&
			i > 0 && f[i-1] == '%' && e.appendWrappedDefaultFloat(&pre, &b, n, x, y) {
			continue
		}
		if goFloat32(typ) {
			e.reject(x, "Go binary32 formatting not lowered")
		}
		if diagnostics && i > 0 && f[i-1] == '%' && e.stockDurationTestFormat(n, typ) &&
			(d.verb == 's' || d.verb == 'v' || d.verb == 'q') {
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
			text := e.durationText(y)
			if d.verb == 'q' {
				fmt.Fprintf(&b, "_g_error_line.extend(crate::go_string::go_quote(&(%s))); ", text)
			} else {
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", text)
			}
			continue
		}
		if method := e.startupFmtNativeStringer(n, x, y); method != "" {
			if d.verb != 's' || d.sharp || diagnostics || wrapping || stdout {
				e.reject(n, "checked startup fmt.Stringer requires its exact bare text error formatter")
			}
			fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", method)
			continue
		}
		kind, stringer := e.formatExtension(d, typ, diagnostics)
		if m := e.c.nominalTextErrors[n]; m != nil && d.verb == 's' {
			if diagnostics || wrapping || !e.production() || e.example || e.genericName != "" {
				e.reject(n, nominalTextErrorFeature+" requires an ordinary production site")
			}
			typ = types.Unalias(typ)
			kind, stringer = stringerFormat, m
		}
		fmt.Fprintf(&pre, "let %s = %s; ", y, e.eval(x, nil))
		if decimalStringers != nil {
			method := e.emitStaticTestStringer(x, typ, decimalStringers[arg-2], y)
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", method)
			continue
		}
		if goBytes(typ) && (d.verb == 'q' || diagnostics && (d.verb == 'v' || d.verb == 's' || d.verb == 'x')) {
			e.c.noteByteContentsArgument(x)
			e.noteTestFixtureReadArg(n, arg-1)
		}
		if diagnostics {
			if form := e.numericTestDirective(d, typ); form != "" && (d.decimalPadding == 0 || testPaddedHex) {
				if !e.c.numericTestDiagOrder || (d.diagnosticDecimalWidth != 0 || d.diagnosticHexPrecision != 0) && !e.typedTestNumericDiagnostic(n) {
					e.reject(n, "missing scoped numeric test diagnostic proof")
				}
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, %s, %s).unwrap(); } ", quote(form), y)
				continue
			}
		}
		if d.diagnosticDecimalWidth != 0 || d.diagnosticHexPrecision != 0 {
			e.reject(x, "scoped decimal width or hex precision needs an exact builtin integer; hex requires unsigned")
		}
		if diagnostics && d.verb == 'x' && d.sharp && types.Identical(typ, types.Typ[types.Int32]) {
			e.c.usesRuneTestDiagnostics = true
			fmt.Fprintf(&b, "{ use std::io::Write as _; let v:i32=%s; let mut width=%dusize; if v<0 { _g_error_line.push(b'-'); width=width.saturating_sub(1); } _g_error_line.extend_from_slice(b\"0x\"); write!(&mut _g_error_line,\"{:0width$x}\",v.unsigned_abs()).unwrap(); } ", y, d.sharpZeroPadding)
			continue
		}
		if diagnostics && d.verb == 'x' && d.sharp && d.sharpZeroPadding == 0 && types.Identical(typ, types.Typ[types.String]) {
			fmt.Fprintf(&b, "{ let raw=%s.bytes(); if !raw.is_empty() { _g_error_line.extend_from_slice(b\"0x\"); } let hex=b\"0123456789abcdef\"; for &v in raw { _g_error_line.push(hex[(v >> 4) as usize]); _g_error_line.push(hex[(v & 15) as usize]); } } ", y)
			continue
		}
		if diagnostics && d.spacedHex {
			if !goBytes(typ) { e.reject(x, "test % x requires exact byte slice") }
			e.c.usesByteStringDiagnostics = true
			fmt.Fprintf(&b, "%s.with_values(|bytes| { let hex=b\"0123456789abcdef\"; for (i, &v) in bytes.iter().enumerate() { if i != 0 { _g_error_line.push(b' '); } _g_error_line.push(hex[(v >> 4) as usize]); _g_error_line.push(hex[(v & 15) as usize]); } }); ", y)
			continue
		}
		if diagnostics && d.sharpZeroPadding != 0 {
			e.reject(x, "test prefixed padded hex requires an exact builtin unsigned integer other than uintptr")
		}
		if diagnostics && d.sharp {
			switch {
			case d.verb == 'v' && types.Identical(typ, types.Typ[types.String]):
				// Go prints an exact string value as a quoted literal with %#v.
				fmt.Fprintf(&b, "_g_error_line.extend(crate::go_string::go_quote(&%s)); ", y)
			case e.example && d.verb == 'v' && testStringSlice(typ):
				// The exact unnamed []string never dispatches a formatter.
				// Preserve nil versus a nonnil empty header and quote bytes
				// (including invalid UTF-8) with the existing Go quote shim.
				sliceDisplay = true
				fmt.Fprintf(&b, "if %[1]s.is_nil() { _g_error_line.extend_from_slice(b\"[]string(nil)\"); } else { _g_error_line.extend_from_slice(b\"[]string{\"); %[1]s.with_values(|data| { for (i,item) in data.iter().enumerate() { if i!=0 { _g_error_line.extend_from_slice(b\", \"); } _g_error_line.extend(crate::go_string::go_quote(item)); } }); _g_error_line.push(b'}'); } ", y)
			case d.verb == 'v' && goBytes(typ):
				e.c.usesByteStringDiagnostics = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; if %[1]s.is_nil() { _g_error_line.extend_from_slice(b\"[]byte(nil)\"); } else { _g_error_line.extend_from_slice(b\"[]byte{\"); %[1]s.with_values(|data| { for (i, &v) in data.iter().enumerate() { if i != 0 { _g_error_line.extend_from_slice(b\", \"); } write!(&mut _g_error_line, \"{:#x}\", v).unwrap(); } }); _g_error_line.push(b'}'); } } ", y)
			case d.verb == 'q':
				if testStringSlice(typ) {
					if !e.c.sharpStringSliceOrder || !directSharpStringSliceDiagnostic(e.p, n) {
						e.reject(x, "test %#q string slices require a direct typed testing.T diagnostic")
					}
					// All arguments have already run. Inspect this copied
					// header's live backing, without cloning the elements.
					sliceDisplay = true
					fmt.Fprintf(&b, "_g_error_line.push(91); %s.with_values(|data| { for (i,item) in data.iter().enumerate() { if i != 0 { _g_error_line.push(32); } ", y)
					fmt.Fprintf(&b, sharpQuoteOperand, "item")
					b.WriteString("} }); _g_error_line.push(93); ")
					continue
				}
				if kind != sharpDiagnosticFormat {
					e.reject(x, "test %#q requires an exact builtin string or ordinary string slice")
				}
				// Go strconv.CanBackquote accepts valid UTF-8 other than
				// BOM and ASCII controls except tab, plus neither DEL nor
				// a backquote. Otherwise the ordinary Go quote is required.
				fmt.Fprintf(&b, sharpQuoteOperand, y)
			case d.verb == 'x':
				t, ok := types.Unalias(typ).(*types.Basic)
				if !ok || t.Kind() == types.Uintptr || t.Info()&types.IsUnsigned == 0 {
					e.reject(x, "test %#x requires an exact builtin unsigned integer")
				}
				e.basic(typ, x)
				e.c.usesUnsignedHexTestDiagnostics = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{:#x}\", %s).unwrap(); } ", y)
			default:
				e.reject(x, "test %#v requires an exact byte slice or a supported unsigned operand without a custom formatting hook")
			}
			continue
		}
		if diagnostics && d.verb == 'b' {
			t, builtin := types.Unalias(typ).(*types.Basic)
			if !builtin || t.Info()&types.IsUnsigned == 0 {
				if !e.example || e.p.rebuiltFmt == nil || !rebuiltFmtBinaryArgument(e.p.Info, x) {
					e.reject(x, "test %b requires an exact builtin unsigned integer")
				}
			}
			form := "{:b}"
			if d.binaryWidth > 0 {
				if d.binaryZero {
					form = fmt.Sprintf("{:0%db}", d.binaryWidth)
				} else {
					form = fmt.Sprintf("{:%db}", d.binaryWidth)
				}
			}
			fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, %s, %s).unwrap(); } ", quote(form), y)
			continue
		}
		if d.verb == 'x' && d.decimalPadding != 0 {
			if kind != paddedDecimalFormat {
				e.reject(x, "zero-padded hex format requires an exact builtin unsigned integer other than uintptr")
			}
			e.c.usesPaddedHex = true
			form := fmt.Sprintf("{:0%dx}", d.decimalPadding)
			fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, %s, %s).unwrap(); } ", quote(form), y)
			continue
		}
		if diagnostics && d.verb == 'x' {
			if testRuneSlice(typ) {
				e.c.usesRuneTestDiagnostics = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; _g_error_line.push(91); %s.with_values(|data| { for (i,&r) in data.iter().enumerate() { if i!=0 { _g_error_line.push(32); } if r<0 { _g_error_line.push(b'-'); } write!(&mut _g_error_line, \"{:x}\", r.unsigned_abs()).unwrap(); } }); _g_error_line.push(93); } ", y)
				continue
			}
			if types.Identical(typ, types.Typ[types.Int32]) {
				e.c.usesRuneTestDiagnostics = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; let r:i32=%s; if r<0 { _g_error_line.push(b'-'); } write!(&mut _g_error_line, \"{:x}\", r.unsigned_abs()).unwrap(); } ", y)
				continue
			}
			if ty, builtin := types.Unalias(typ).(*types.Basic); builtin && ty.Kind() != types.Uintptr && ty.Info()&types.IsUnsigned != 0 {
				e.basic(typ, x)
				e.c.usesUnsignedHexTestDiagnostics = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{:x}\", %s).unwrap(); } ", y)
				continue
			}
			if !goBytes(typ) {
				e.reject(x, "test %x requires an exact byte slice, rune slice, rune or builtin unsigned integer")
			}
			e.c.usesByteStringDiagnostics = true
			fmt.Fprintf(&b, "%s.with_values(|bytes| { let hex = b\"0123456789abcdef\"; for &v in bytes { _g_error_line.push(hex[(v >> 4) as usize]); _g_error_line.push(hex[(v & 15) as usize]); } }); ", y)
			continue
		}
		if d.verb == 'U' {
			if kind != sharpUnicodeFormat {
				e.reject(x, "format %#U requires a builtin integer other than uintptr")
			}
			e.basic(typ, x)
			if d.plainUnicode {
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line,\"U+{:04X}\",%s as u64).unwrap(); } ", y)
				continue
			}
			e.c.usesSharpUnicode = true
			fmt.Fprintf(&b, "crate::go_string::append_sharp_unicode(&mut _g_error_line, %s as u64); ", y)
			continue
		}
		if d.verb == 'f' {
			if e.c.officialRundirCase == "factimp" && !stdout && !wrapping && !diagnostics && i > 0 && f[i-1] == '%' &&
				types.Identical(types.Unalias(types.Default(typ)), types.Typ[types.Int]) &&
				workerStockCall(e.c, e.p, n, "fmt", "Sprintf") {
				fmt.Fprintf(&b, `{ use std::io::Write as _; write!(&mut _g_error_line, "%%!f(int={})", %s).unwrap(); } `, y)
				continue
			}
			if kind != fixedBinary64Format {
				e.reject(x, "format %f requires builtin binary64")
			}
			e.markFloat()
			e.c.floatFixedFormat = true
			fmt.Fprintf(&b, "{ use std::io::Write as _; let v: f64 = %s; if v.is_nan() { _g_error_line.extend_from_slice(b\"NaN\"); } else if v == f64::INFINITY { _g_error_line.extend_from_slice(b\"+Inf\"); } else if v == f64::NEG_INFINITY { _g_error_line.extend_from_slice(b\"-Inf\"); } else { write!(&mut _g_error_line, \"{:.%d}\", v).unwrap(); } } ", y, d.precision)
			continue
		}

		if diagnostics && !stdout && !wrapping && testBareScalarRuneQuote(d, typ) {
			e.c.usesScalarRuneQuote = true
			fmt.Fprintf(&b, "crate::go_string::append_test_scalar_rune_quote(&mut _g_error_line, %s); ", y)
			continue
		}
		if diagnostics && d.verb == 'q' && !d.sharp && testRuneSlice(typ) &&
			(e.c.runeCtorDiagnostics[x] || (e.localTestRuneSliceRead(x) && e.runeFixtureDiagnostic(n, x))) {
			if !e.c.runeCtorDiagnostics[x] {
				e.c.usesSlice = true
			}
			e.c.usesRuneCtorQuote = true
			sliceDisplay = true
			fmt.Fprintf(&b, "crate::go_string::append_rune_fixture_quote(&mut _g_error_line, &%s); ", y)
			continue
		}
		if diagnostics && d.verb == 'q' && testStringSlice(typ) {
			fmt.Fprintf(&b, "_g_error_line.push(91); for (i, item) in %s.to_vec().iter().enumerate() { if i != 0 { _g_error_line.push(32); } _g_error_line.extend(crate::go_string::go_quote(item)); } _g_error_line.push(93); ", y)
			continue
		}

		if diagnostics && d.verb == 'v' {
			if sl, ok := types.Unalias(typ).(*types.Slice); ok && types.Identical(sl.Elem(), types.Typ[types.Float64]) {
				e.c.usesShortFloatDiag = true
				sliceDisplay = true
				fmt.Fprintf(&b, "_g_error_line.push(b'['); %s.with_values(|data| { for (i, &v) in data.iter().enumerate() { if i != 0 { _g_error_line.push(b' '); } crate::go_string::append_test_short_f64(&mut _g_error_line, v); } }); _g_error_line.push(b']'); ", y)
				continue
			}
		}
		if diagnostics && d.verb == 'v' && i > 0 && f[i-1] == '%' {
			if e.example && e.p.rebuiltFmt != nil && rebuiltFmtUnsignedSlice(typ) {
				// The argument above stages the Go slice header. Read the
				// backing only after all arguments have been evaluated.
				e.c.usesSlice = true
				sliceDisplay = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; _g_error_line.push(b'['); %s.with_values(|data| { for (i, &v) in data.iter().enumerate() { if i != 0 { _g_error_line.push(b' '); } write!(&mut _g_error_line, \"{}\", v).unwrap(); } }); _g_error_line.push(b']'); } ", y)
				continue
			}
			if e.localIntMatrixRowSink(n, true) && plainRaggedIntPrint(typ) {
				e.c.usesSlice, e.c.usesPlainSlicePrint, e.c.usesPlainRaggedIntPrint = true, true, true
				sliceDisplay = true
				fmt.Fprintf(&b, "crate::go_slice::append_print_ragged_ints(&mut _g_error_line, &%s); ", y)
				continue
			}
			// Bare %%v on an ordinary builtin scalar pointer in a real
			// testing.T.Fatalf prints its process-local address, not the
			// value under that pointer or a stable cross-process token.
			sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if e.test && scalarPointerElem(typ) != nil && e.typedTestNumericDiagnostic(n) && sel.Sel.Name == "Fatalf" {
				e.c.usesPtr = true
				e.c.usesScalarPointerDiagnostic = true
				fmt.Fprintf(&b, "{ use std::io::Write as _; match %s.scalar_diagnostic_address() { Some(a) => write!(&mut _g_error_line, \"{:#x}\", a).unwrap(), None => _g_error_line.extend_from_slice(b\"<nil>\") }; } ", y)
				continue
			}
			if e.test && !e.example && len(e.testHandles) != 0 && exactIntSlice(typ) && e.typedTestNumericDiagnostic(n) &&
				(sel.Sel.Name == "Fatalf" || sel.Sel.Name == "Errorf") {
				e.requireConcreteIntSliceTest(n)
				e.c.usesIntSliceTestDisplay = true
				sliceDisplay = true
				fmt.Fprintf(&b, "crate::go_slice::append_test_int_slice(&mut _g_error_line, &%s); ", y)
				continue
			}
			if code := e.testFlatRecordSliceDiagnostic(typ, y); code != "" {
				sliceDisplay = true
				b.WriteString(code)
				continue
			}
		}
		if diagnostics && d.verb == 'v' && testStringSlice(typ) {
			sliceDisplay = true
			fmt.Fprintf(&b, "_g_error_line.push(91); for (i, item) in %s.to_vec().iter().enumerate() { if i != 0 { _g_error_line.push(32); } _g_error_line.extend_from_slice(item.bytes()); } _g_error_line.push(93); ", y)
			continue
		}
		if diagnostics && d.verb == 's' && goBytes(types.Unalias(typ)) {
			e.c.usesByteStringDiagnostics = true
			e.c.noteByteContentsArgument(x)
			// The staged argument is a copied slice header. Apply formatting
			// to its live backing only after evaluating every argument, as Go
			// does. No encoding conversion or intermediary slice copy.
			sliceDisplay = true
			fmt.Fprintf(&b, "(%s).with_values(|raw| _g_error_line.extend_from_slice(raw)); ", y)
			continue
		}
		if diagnostics && d.verb == 'v' && goBytes(typ) {
			e.c.noteByteContentsArgument(x)
			fmt.Fprintf(&b, "{ use std::io::Write as _; _g_error_line.push(91); for i in 0..%s.len() as usize { if i != 0 { _g_error_line.push(32); } write!(&mut _g_error_line, \"{}\", %s.get(i)).unwrap(); } _g_error_line.push(93); } ", y, y)
			continue
		}
		if goBytes(typ) && d.verb == 'q' {
			e.c.noteByteContentsArgument(x)
			fmt.Fprintf(&b, "_g_error_line.extend(crate::go_string::go_quote(&crate::go_string::Str::new(&(%s).to_vec()))); ", y)
			continue
		}
		if goError(typ) && (d.verb == 'v' || diagnostics && d.verb == 's' || stdoutErrorText ||
			(!diagnostics && !wrapping && !stdout && !d.sharp && d.verb == 's' && e.liveCLIJSONParseCauseText(n, x))) {
			nilText := "<nil>"
			if d.verb == 's' {
				nilText = "%!s(<nil>)"
			}
			fmt.Fprintf(&b, "match &%s { Some(e)=>_g_error_line.extend_from_slice(%s), None=>_g_error_line.extend_from_slice(b%s) }; ", y, e.errorByteView("e"), quote(nilText))
			continue
		}
		if stringer != nil {
			if a, ok := types.Unalias(typ).(*types.Array); ok {
				e.c.usesValueRecordPaths = true
				fmt.Fprintf(&b, "_g_error_line.push(91); for (i, item) in %s.into_iter().enumerate() { if i != 0 { _g_error_line.push(32); } _g_error_line.extend_from_slice((%s).bytes()); } _g_error_line.push(93); ",
					y, e.emitStaticTestStringer(x, a.Elem(), stringer, "item"))
			} else {
				if d.verb == 's' || !e.c.checkPlainRecord(typ, false) {
					e.c.usesValueRecordPaths = true
				}
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", e.emitStaticTestStringer(x, typ, stringer, y))
			}
			continue
		}
		// Keep production formatting byte-exact. Test failures may report
		// numeric values in Rust's display format, without claiming Go's
		// exact float diagnostic spelling or implicit method dispatch.
		if diagnostics && d.verb == 'v' {
			if goStr(typ) && types.NewMethodSet(typ).Len() == 0 {
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", y)
				continue
			}
			if _, ok := typ.Underlying().(*types.Struct); ok && e.c.checkPlainRecord(typ, false) && types.NewMethodSet(typ).Len() == 0 {
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice(format!(\"{:?}\", %s).as_bytes()); ", y)
				continue
			}

			if e.nominalScalar(typ) != nil && goFloat64(typ) {
				set := types.NewMethodSet(typ)
				if set.Lookup(nil, "Format") == nil && set.Lookup(nil, "Error") == nil && set.Lookup(nil, "String") == nil {
					e.c.usesShortFloatDiag = true
					fmt.Fprintf(&b, "crate::go_string::append_test_short_f64(&mut _g_error_line, %s); ", y)
					continue
				}
			}
			bt, _ := typ.Underlying().(*types.Basic)
			if bt != nil && bt.Info()&(types.IsInteger|types.IsBoolean|types.IsFloat) != 0 && types.NewMethodSet(typ).Len() == 0 {
				e.basic(typ, x)
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).to_string().as_bytes()); ", y)
				continue
			}
		}
		ty, ok := typ.(*types.Basic)
		if !ok && diagnostics {
			ty, ok = e.unitCallableAlias(typ).(*types.Basic)
		}
		if !ok {
			e.reject(x, "format supports exact builtin scalars")
		}
		switch d.verb {
		case 'c':
			if ty.Info()&types.IsInteger == 0 {
				e.reject(x, "format %c requires integer")
			}
			// fmt checks range before conversion: truncating a large
			// integer to u32 could incorrectly turn it into valid UTF-8.
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice(u32::try_from(%s).ok().and_then(char::from_u32).unwrap_or(char::REPLACEMENT_CHARACTER).encode_utf8(&mut [0u8;4]).as_bytes()); ", y)
		case 'd':
			// Go writes mismatch diagnostics for exact built-in float64
			// and strings. Preserve the value's original bytes.
			if kind == decimalMismatchFormat && !stdout && !wrapping && workerStockCall(e.c, e.p, n, "fmt", "Sprintf") {
				switch ty.Kind() {
				case types.Float64:
					e.c.usesGoShortestFloat = true
					e.markFloat()
					if e.production() {
						e.c.usesSprintfFloat64DecimalMismatch = true
					}
					fmt.Fprintf(&b, `_g_error_line.extend_from_slice(b"%%!d(float64="); crate::go_string::append_go_shortest_f64(&mut _g_error_line, %s); _g_error_line.push(b')'); `, y)
					continue
				case types.String:
					fmt.Fprintf(&b, `_g_error_line.extend_from_slice(b"%%!d(string="); _g_error_line.extend_from_slice(%s.bytes()); _g_error_line.push(b')'); `, y)
					continue
				}
			}
			if ty.Info()&types.IsInteger == 0 {
				e.reject(x, "format %d requires integer")
			}
			if d.decimalPadding != 0 {
				if kind != paddedDecimalFormat {
					e.reject(x, "zero-padded decimal format requires an exact builtin integer other than uintptr")
				}
				e.c.usesPaddedDecimal = true
				// Rust Display's sign-aware zero padding counts the sign
				// in the minimum width, just like Go fmt's %0Nd. Write
				// to the existing byte buffer rather than making a String.
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{:0%d}\", %s).unwrap(); } ", d.decimalPadding, y)
			} else if wrapping && e.production() && !diagnostics && !stdout {
				// Use the same builtin integer Display without a temporary
				// String. Arguments already live in evaluated-once slots.
				fmt.Fprintf(&b, "{ use std::io::Write as _; write!(&mut _g_error_line, \"{}\", %s).unwrap(); } ", y)
			} else {
				fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).to_string().as_bytes()); ", y)
			}
		case 't':
			if kind != booleanFormat {
				e.reject(x, "format %t requires boolean")
			}
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).to_string().as_bytes()); ", y)
		case 's':
			if !goStr(ty) {
				e.reject(x, "format %s requires string")
			}
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice((%s).bytes()); ", y)
		case 'q':
			if !goStr(ty) {
				e.reject(x, "format %q requires string")
			}
			fmt.Fprintf(&b, "_g_error_line.extend(crate::go_string::go_quote(&(%s))); ", y)
		default:
			e.reject(n, "unsupported format verb for this value")
		}
	}
	if arg != len(n.Args) {
		e.reject(n, "format argument count mismatch")
	}
	if sliceDisplay {
		e.checkTestPrintOrder(n)
	}
	if wrapping {
		if cause == "" {
			e.reject(n, "fmt.Errorf wrapping requires a single bare %w")
		}
		return "{ " + pre.String() + b.String() + " crate::go_error::new_wrap(crate::go_string::Str::new(&_g_error_line), " + cause + ") }"
	}
	return "{ " + pre.String() + b.String() + " _g_error_line }"
}
func (e Emitter) testFailure(line string, fatal bool, legacy string) string {
	mark := ""
	if !fatal || e.readableTestRoot == nil {
		mark = e.markTestFailure()
	}
	s := "{ let mut _g_error_line = " + line + "; " + mark + " _g_error_line.push(10); { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(&_g_error_line); } "
	if fatal && e.c.usesSubtests {
		s += "std::panic::resume_unwind(Box::new(crate::go_subtest::Fatal)); "
	} else if fatal {
		s += "std::panic::resume_unwind(Box::new(" + quote(legacy) + ")); "
	}
	return s + "}"
}

func (e Emitter) testFormatted(n *ast.CallExpr, fatal bool) string {
	return e.testFailure(e.formatBytes(n, true), fatal, "Go test Fatalf")
}

func (e Emitter) testPlainError(n *ast.CallExpr) string {
	if len(n.Args) == 1 && !n.Ellipsis.IsValid() {
		x := n.Args[0]
		if b, ok := types.Unalias(e.p.Info.TypeOf(x)).(*types.Basic); ok && goStr(b) {
			return e.testFailure("("+e.eval(x, types.Typ[types.String])+").bytes().to_vec()", false, "")
		}
	}
	return e.testPrintln(n, false)
}

func (e Emitter) testFatalError(x ast.Expr) string {
	v := e.eval(x, e.p.Info.TypeOf(x))
	return e.testFailure("match "+v+" { Some(err) => "+e.errorByteView("err")+".to_vec(), None => b\"<nil>\".to_vec() }", true, "Go test Fatal")
}

func (e Emitter) testErrorf(n *ast.CallExpr) string { return e.testFormatted(n, false) }

func testLogfBinary64(t types.Type) bool {
	// The established scalar reader can lower an actual builtin value.
	// Keep aliases (like defined types) out until their own value lowering
	// is supported; identical Go types are not enough to prove emission.
	b, ok := t.(*types.Basic)
	return ok && goFloat64(b)
}

func testLogfArg(t types.Type) bool {
	// Unlike scalar display, binary64 is only a candidate here: the
	// formatter must pair it with its own checked fixed decimal directive.
	return testPrintScalar(t) != nil || goError(t) || goBytes(t) || testStringSlice(t) || testLogfBinary64(t)
}

// Use the Rust harness's capture for ordinary text. An invalid-UTF-8 Go
// string has no Rust Display representation; keep its original bytes by
// writing them directly. Neither path touches the test's failure cell.
func (e Emitter) testLogf(n *ast.CallExpr) string {
	for _, arg := range n.Args[1:] {
		t := e.p.Info.TypeOf(arg)
		if !testLogfArg(t) && !e.stockDurationTestFormat(n, t) {
			e.reject(arg, "Logf requires exact builtin scalars, byte or string slices, or supported errors")
		}
	}
	e.checkTestPrintOrder(n)
	return e.testLogLine(e.formatOutputChecked(n, true, false, true))
}

func (e Emitter) testLogLine(line string) string {
	return "{ let mut _g_test_log = " + line + "; " +
		"if _g_test_log.last() != Some(&10) { _g_test_log.push(10); } " +
		"match std::str::from_utf8(&_g_test_log) { Ok(text) => eprint!(\"{}\", text), " +
		"Err(_) => { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(&_g_test_log); } } }"
}

func testRuneSlice(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.Int32]))
}
