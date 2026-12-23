package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const stockBigIntPath = "math/big"

// The first stock Int adapter has a closed execution boundary: one selected
// external Example, no application init or retained helper, and only direct
// local uses of allocated *Int owners. It does not admit the math/big import
// in other files, package startup, or an opaque any payload.
type stockBigIntExample struct {
	body    []stockBigIntStmt
	imports map[*ast.ImportSpec]bool
}

type stockBigIntOp uint8

const (
	stockBigIntNew stockBigIntOp = iota + 1
	stockBigIntNewInt
	stockBigIntNewUnsignedWord
	stockBigIntSetUnsignedWord
	stockBigIntIsSignedWord
	stockBigIntReadSignedWord
	stockBigIntSign
	stockBigIntText
	stockBigIntGuardedSignedPrint
	stockBigIntStringInput
	stockBigIntFreshDecimalPrint
	stockBigIntAlias
	stockBigIntSetString
	stockBigIntCmp
	stockBigIntPrint
)

type stockBigIntStmt struct {
	op              stockBigIntOp
	dst, lhs, rhs *types.Var
	digits        string
	base          int64
	value         int64
	word          uint64
	scalarPrint   bool
}

func stockBigIntPointer(pkg *types.Package) types.Type {
	if pkg == nil || pkg.Path() != stockBigIntPath {
		return nil
	}
	v, ok := pkg.Scope().Lookup("Int").(*types.TypeName)
	if !ok || v.IsAlias() {
		return nil
	}
	n, ok := v.Type().(*types.Named)
	if !ok || n.Obj() != v || n.TypeParams().Len() != 0 {
		return nil
	}
	return types.NewPointer(n)
}

func stockBigIntSelected(p *Package, c *ast.CallExpr, pkg *types.Package, name string) *types.Signature {
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil || c.Ellipsis.IsValid() {
		return nil
	}
	sel := p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 ||
		!types.Identical(sel.Recv(), stockBigIntPointer(pkg)) {
		return nil
	}
	f, _ := sel.Obj().(*types.Func)
	if f == nil || f.Pkg() != pkg || f.Name() != name || f.Origin() != f ||
		p.Info.Uses[s.Sel] != f {
		return nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), sel.Recv()) ||
		sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != len(c.Args) {
		return nil
	}
	return sig
}

// Go and the external implementation are only bridged for a complete,
// nonempty ASCII magnitude in base 8 or 10, and an optional leading sign.
// There is no lowering of malformed text, prefix autodetection or underscores.
func stockBigIntSetStringArgs(p *Package, c *ast.CallExpr) (string, int64, bool) {
	if len(c.Args) != 2 {
		return "", 0, false
	}
	v, k := p.Info.Types[c.Args[0]].Value, p.Info.Types[c.Args[1]].Value
	if v == nil || v.Kind() != constant.String || k == nil || k.Kind() != constant.Int {
		return "", 0, false
	}
	base, exact := constant.Int64Val(k)
	if !exact || base != 8 && base != 10 {
		return "", 0, false
	}
	s := constant.StringVal(v)
	if len(s) == 0 || len(s) > 4096 {
		return "", 0, false
	}
	digits := s
	if digits[0] == '+' || digits[0] == '-' {
		digits = digits[1:]
	}
	if len(digits) == 0 {
		return "", 0, false
	}
	for _, b := range []byte(digits) {
		if b < '0' || int64(b-'0') >= base {
			return "", 0, false
		}
	}
	return s, base, true
}

func planStockBigIntExample(c *Compiler, p *Package, d *ast.FuncDecl, big *types.Package) *stockBigIntExample {
	ptr := stockBigIntPointer(big)
	if ptr == nil || d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) > 128 {
		return nil
	}
	out := &stockBigIntExample{}
	locals := map[*types.Var]bool{}
	allocation, print := false, false
	varOf := func(a ast.Expr, binding bool) *types.Var {
		id, _ := ast.Unparen(a).(*ast.Ident)
		if id == nil || id.Name == "_" {
			return nil
		}
		o := p.Info.Uses[id]
		if binding {
			o = p.Info.Defs[id]
		}
		v, _ := o.(*types.Var)
		if v == nil || v.Pkg() != p.Type || !binding && !locals[v] {
			return nil
		}
		return v
	}
	isPtr := func(v *types.Var) bool { return v != nil && types.Identical(v.Type(), ptr) }
	isInt := func(v *types.Var) bool { return v != nil && types.Identical(v.Type(), types.Typ[types.Int]) }
	isPrintScalar := func(v *types.Var) bool {
		if v == nil {
			return false
		}
		for _, k := range []types.BasicKind{types.Int, types.Int64, types.Bool, types.String} {
			if types.Identical(v.Type(), types.Typ[k]) {
				return true
			}
		}
		return false
	}
	for _, stmt := range d.Body.List {
		switch n := stmt.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
				return nil
			}
			dst := varOf(n.Lhs[0], true)
			if dst == nil {
				return nil
			}
			if types.Identical(dst.Type(), types.Typ[types.String]) {
				x := p.Info.Types[n.Rhs[0]].Value
				if x != nil && x.Kind() == constant.String {
					raw := constant.StringVal(x)
					if len(raw) > 4096 {
						return nil
					}
					out.body = append(out.body, stockBigIntStmt{op: stockBigIntStringInput, dst: dst, digits: raw})
					locals[dst] = true
					continue
				}
			}
			if rhs := varOf(n.Rhs[0], false); isPtr(dst) && isPtr(rhs) {
				out.body = append(out.body, stockBigIntStmt{op: stockBigIntAlias, dst: dst, lhs: rhs})
				locals[dst] = true
				continue
			}
			call, _ := ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
			if call == nil || call.Ellipsis.IsValid() {
				return nil
			}
			if stockBigIntNewExpr(p, call, big) {
				if !isPtr(dst) {
					return nil
				}
				out.body = append(out.body, stockBigIntStmt{op: stockBigIntNew, dst: dst})
				locals[dst], allocation = true, true
				continue
			}
			if factory := c.standardImportedFunc(p, call); factory != nil && factory == big.Scope().Lookup("NewInt") {
				sig := factory.Type().(*types.Signature)
				if !isPtr(dst) || len(call.Args) != 1 || sig.Recv() != nil || sig.Variadic() ||
					sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
					!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int64]) ||
					!types.Identical(sig.Results().At(0).Type(), ptr) {
					return nil
				}
				v := p.Info.Types[call.Args[0]].Value
				if v == nil || v.Kind() != constant.Int {
					return nil
				}
				n, ok := constant.Int64Val(v)
				if !ok {
					return nil
				}
				out.body = append(out.body, stockBigIntStmt{op: stockBigIntNewInt, dst: dst, value: n})
				locals[dst], allocation = true, true
				continue
			}
			if op := stockBigIntWordMethod(p, call, big); op != 0 {
				sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				lhs := varOf(sel.X, false)
				switch op {
				case stockBigIntSetUnsignedWord:
					fresh, _ := ast.Unparen(sel.X).(*ast.CallExpr)
					v, ok := stockBigIntWordConstant(p, call.Args[0])
					if !ok || !isPtr(dst) || !stockBigIntNewExpr(p, fresh, big) {
						return nil
					}
					out.body = append(out.body, stockBigIntStmt{op: stockBigIntNewUnsignedWord, dst: dst, word: v})
					locals[dst], allocation = true, true
				case stockBigIntIsSignedWord, stockBigIntSign, stockBigIntText:
					if !isPtr(lhs) || !isPrintScalar(dst) {
						return nil
					}
					out.body = append(out.body, stockBigIntStmt{op: op, dst: dst, lhs: lhs})
					locals[dst] = true
				default:
					return nil // A free Int64 call has no proven value range.
				}
				continue
			}
			sig := stockBigIntSelected(p, call, big, "Cmp")
			if !isInt(dst) || sig == nil || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
				!types.Identical(sig.Params().At(0).Type(), ptr) ||
				!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
				return nil
			}
			sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			lhs, rhs := varOf(sel.X, false), varOf(call.Args[0], false)
			if !isPtr(lhs) || !isPtr(rhs) {
				return nil
			}
			out.body = append(out.body, stockBigIntStmt{op: stockBigIntCmp, dst: dst, lhs: lhs, rhs: rhs})
			locals[dst] = true
		case *ast.ExprStmt:
			call, _ := ast.Unparen(n.X).(*ast.CallExpr)
			if call == nil || call.Ellipsis.IsValid() {
				return nil
			}
			if stockBigIntWordMethod(p, call, big) == stockBigIntSetUnsignedWord {
				owner := stockBigIntReceiver(p, call)
				v, ok := stockBigIntWordConstant(p, call.Args[0])
				if !ok || !isPtr(owner) || !locals[owner] {
					return nil
				}
				out.body = append(out.body, stockBigIntStmt{op: stockBigIntSetUnsignedWord, lhs: owner, word: v})
				continue
			}
			s := stockBigIntSelected(p, call, big, "SetString")
			if s != nil {
				if s.Params().Len() != 2 || s.Results().Len() != 2 ||
					!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
					!types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) ||
					!types.Identical(s.Results().At(0).Type(), ptr) ||
					!types.Identical(s.Results().At(1).Type(), types.Typ[types.Bool]) {
					return nil
				}
				sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				dst := varOf(sel.X, false)
				raw, base, ok := stockBigIntSetStringArgs(p, call)
				if !isPtr(dst) || !ok {
					return nil
				}
				out.body = append(out.body, stockBigIntStmt{op: stockBigIntSetString, lhs: dst, digits: raw, base: base})
				continue
			}
			if len(call.Args) != 1 || !plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
				return nil
			}
			v := varOf(call.Args[0], false)
			if !isPtr(v) && !isPrintScalar(v) {
				return nil
			}
			out.body = append(out.body, stockBigIntStmt{op: stockBigIntPrint, lhs: v, scalarPrint: isPrintScalar(v)})
			print = true
		case *ast.IfStmt:
			if clause := planStockBigIntFreshDecimalExample(c, p, big, n); clause != nil {
				if !locals[clause.lhs] {
					return nil
				}
				out.body = append(out.body, *clause)
				allocation, print = true, true
				continue
			}
			// For the selected Example, use a deliberately closed observable
			// arm. The exact typed guard checker is separately reusable by
			// typed Go callers with their own ownership/admission plans.
			if n.Else != nil || n.Body == nil || len(n.Body.List) != 2 {
				return nil
			}
			owner, first := stockBigIntInt64Guard(p, big, n)
			bind, _ := n.Body.List[0].(*ast.AssignStmt)
			sink, _ := n.Body.List[1].(*ast.ExprStmt)
			if !isPtr(owner) || !locals[owner] || first == nil || bind == nil || sink == nil {
				return nil
			}
			v := varOf(bind.Lhs[0], true)
			c0, _ := ast.Unparen(sink.X).(*ast.CallExpr)
			if v == nil || c0 == nil || c0.Ellipsis.IsValid() || len(c0.Args) != 1 ||
				!plainPrintlnIdentity(c.standardImportedFunc(p, c0)) {
				return nil
			}
			id, _ := ast.Unparen(c0.Args[0]).(*ast.Ident)
			if id == nil || p.Info.Uses[id] != v {
				return nil
			}
			out.body = append(out.body, stockBigIntStmt{op: stockBigIntGuardedSignedPrint, lhs: owner, dst: v})
			print = true
		default:
			return nil
		}
	}
	if !allocation || !print {
		return nil
	}
	return out
}

func (c *Compiler) collectStockBigIntExample() {
	if !c.stdoutExampleSelection || !c.workspaceOff || !c.stockBigInt || !c.standardFmtErrors ||
		c.pkgs["fmt"] != nil || c.pkgs[stockBigIntPath] != nil || c.rustLayout != nil ||
		c.closedPackageInit != nil || c.stdlibCallAudit != nil || c.http1Static != nil ||
		len(c.pkgs) != 2 || len(c.testExamples) != 1 || c.heapProfileName != "" {
		return
	}
	var external *Package
	for _, p := range c.pkgs {
		if p.Info == nil || len(p.Info.InitOrder) != 0 || exampleNativeInputs(p.GoPackage) {
			return
		}
		if p.ForTest != "" {
			if external != nil {
				return
			}
			external = p
			continue
		}
		for _, f := range p.Files {
			if len(f.Decls) != 0 || !closedExampleDirectives(f) {
				return
			}
		}
	}
	if external == nil || external.rebuiltFmt != nil || len(external.Files) != 1 || c.pkgs[external.ForTest] == nil {
		return
	}
	f := external.Files[0]
	if !closedExampleDirectives(f) {
		return
	}
	var big *types.Package
	var dormantLog *ast.ImportSpec
	imports := map[*ast.ImportSpec]bool{}
	paths := map[string]bool{}
	for _, im := range f.Imports {
		pkg := testImportObject(external, im)
		if pkg == nil || pkg.Name() == "_" || pkg.Name() == "." || pkg.Imported() == nil {
			return
		}
		path := pkg.Imported().Path()
		if paths[path] || c.pkgs[path] != nil {
			return
		}
		paths[path] = true
		switch path {
		case stockBigIntPath:
			big = pkg.Imported()
			imports[im] = true
		case "fmt":
		case "math", "log":
			for _, o := range external.Info.Uses {
				if o == pkg {
					return // Must be dormant after the original test-root selection.
				}
			}
			if path == "log" {
				if !c.stockClassicLog {
					return
				}
				dormantLog = im
			} else if !c.standardMathPredicates {
				return
			}
		default:
			return
		}
	}
	if big == nil || !paths["fmt"] {
		return
	}
	var decl *ast.FuncDecl
	for _, raw := range f.Decls {
		if d, ok := raw.(*ast.GenDecl); ok && d.Tok == token.IMPORT {
			continue
		}
		d, ok := raw.(*ast.FuncDecl)
		if !ok || decl != nil {
			return
		}
		decl = d
	}
	if decl == nil {
		return
	}
	fn, _ := external.Info.Defs[decl.Name].(*types.Func)
	if _, selected := c.testExamples[fn]; !selected {
		return
	}
	plan := planStockBigIntExample(c, external, decl, big)
	if plan == nil {
		return
	}
	if !c.literalNumericProfile() {
		c.bad(decl.Pos(), "stdlib-profile", "stock big.Int Example requires Go 1.26.3 linux/amd64 v1")
	}
	// The pinned dormant log init only creates its private logger/pool and
	// installs its internal output hook. With no retained log/slog use, no
	// other user package, and no package initializer, none can observe it.
	// This is not permission to drop a general import with side effects.
	if dormantLog != nil {
		b, err := c.literalNumericDriver("env", "GOROOT").Output()
		root := strings.TrimSpace(string(b))
		if err != nil || !filepath.IsAbs(root) {
			return
		}
		logfile := filepath.Join(root, "src", "log", "log.go")
		info, err := os.Lstat(logfile)
		if err != nil || !info.Mode().IsRegular() || info.Size() != 13840 {
			return
		}
		input, err := os.Open(logfile)
		if err != nil {
			return
		}
		before, statErr := input.Stat()
		raw, readErr := io.ReadAll(io.LimitReader(input, 13840+1))
		closeErr := input.Close()
		if statErr != nil || !os.SameFile(info, before) || readErr != nil || closeErr != nil ||
			fmt.Sprintf("%x", sha256.Sum256(raw)) != "57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0" {
			return
		}
		imports[dormantLog] = true
	}
	plan.imports = imports
	c.stockBigIntExample = plan
	c.stockBigIntRoot = fn
}

func (e Emitter) emitStockBigIntExample(d *ast.FuncDecl, fn *types.Func) string {
	p := e.c.stockBigIntExample
	if !e.test || p == nil || fn != e.c.stockBigIntRoot {
		return ""
	}
	var b strings.Builder
	local := func(v *types.Var) string { return e.object(v, v.Name()) }
	for _, stmt := range p.body {
		switch stmt.op {
		case stockBigIntNew:
			fmt.Fprintf(&b, "let %s = crate::go_big_int::new_zero();\n", local(stmt.dst))
		case stockBigIntNewInt:
			value := fmt.Sprintf("%di64", stmt.value)
			if stmt.value == -1<<63 {
				value = "i64::MIN"
			}
			fmt.Fprintf(&b, "let %s = crate::go_big_int::new_i64(%s);\n", local(stmt.dst), value)
		case stockBigIntNewUnsignedWord:
			fmt.Fprintf(&b, "let %s = crate::go_big_int::new_u64(%du64);\n", local(stmt.dst), stmt.word)
		case stockBigIntSetUnsignedWord:
			fmt.Fprintf(&b, "crate::go_big_int::set_u64(&%s, %du64);\n", local(stmt.lhs), stmt.word)
		case stockBigIntIsSignedWord:
			fmt.Fprintf(&b, "let %s = crate::go_big_int::is_i64(&%s);\n", local(stmt.dst), local(stmt.lhs))
		case stockBigIntSign:
			fmt.Fprintf(&b, "let %s = crate::go_big_int::sign(&%s);\n", local(stmt.dst), local(stmt.lhs))
		case stockBigIntText:
			fmt.Fprintf(&b, "let %s = crate::go_string::Str::new(crate::go_big_int::decimal(&%s).as_bytes());\n", local(stmt.dst), local(stmt.lhs))
		case stockBigIntStringInput:
			fmt.Fprintf(&b, "let %s = crate::go_string::Str::new(%s);\n", local(stmt.dst), rustLiteralByteString(stmt.digits))
		case stockBigIntFreshDecimalPrint:
			fmt.Fprintf(&b, "{ let (%s, %s) = crate::go_big_int::fresh_decimal(%s.bytes());\n", local(stmt.dst), local(stmt.rhs), local(stmt.lhs))
			fmt.Fprintf(&b, "let line = if %s { crate::go_big_int::decimal(&%s) } else { %s.to_string() };\n",
				local(stmt.rhs), local(stmt.dst), local(stmt.rhs))
			b.WriteString("crate::go_example::append(line.as_bytes());\ncrate::go_example::append(b\"\\n\"); }\n")
		case stockBigIntGuardedSignedPrint:
			fmt.Fprintf(&b, "if crate::go_big_int::is_i64(&%s) { let %s = crate::go_big_int::checked_i64(&%s);\n", local(stmt.lhs), local(stmt.dst), local(stmt.lhs))
			fmt.Fprintf(&b, "let line = %s.to_string();\n", local(stmt.dst))
			b.WriteString("crate::go_example::append(line.as_bytes());\ncrate::go_example::append(b\"\\n\"); }\n")
		case stockBigIntAlias:
			fmt.Fprintf(&b, "let %s = %s.clone();\n", local(stmt.dst), local(stmt.lhs))
		case stockBigIntSetString:
			fmt.Fprintf(&b, "crate::go_big_int::set_string(&%s, %s, %du32);\n", local(stmt.lhs), rustLiteralByteString(stmt.digits), stmt.base)
		case stockBigIntCmp:
			fmt.Fprintf(&b, "let %s = crate::go_big_int::cmp(&%s, &%s);\n", local(stmt.dst), local(stmt.lhs), local(stmt.rhs))
		case stockBigIntPrint:
			if types.Identical(stmt.lhs.Type(), types.Typ[types.String]) {
				fmt.Fprintf(&b, "crate::go_example::append(%s.bytes());\ncrate::go_example::append(b\"\\n\");\n", local(stmt.lhs))
				continue
			}
			if stmt.scalarPrint {
				fmt.Fprintf(&b, "{ let line = %s.to_string();\n", local(stmt.lhs))
			} else {
				fmt.Fprintf(&b, "{ let line = crate::go_big_int::decimal(&%s);\n", local(stmt.lhs))
			}
			b.WriteString("crate::go_example::append(line.as_bytes());\ncrate::go_example::append(b\"\\n\"); }\n")
		}
	}
	e.c.usesPtr, e.c.usesStockBigInt = true, true
	return "#[test]\nfn " + e.c.readableName(fn, d.Name.Name) + "() {\n" +
		wrapGoExampleBody(b.String(), e.c.testExamples[fn]) + "}\n"
}

const stockBigIntRuntime = `
use crate::go_ptr::Ptr;
use num_bigint::{BigInt, Sign};
use std::cmp::Ordering;

// Copying this value copies a Go pointer, not the integer it points at.
pub(crate) type Handle = Ptr<BigInt>;

pub(crate) fn new_zero() -> Handle {
    Ptr::new(BigInt::default())
}

pub(crate) fn new_i64(n: i64) -> Handle {
    Ptr::new(BigInt::from(n))
}

pub(crate) fn new_u64(n: u64) -> Handle {
    Ptr::new(BigInt::from(n))
}

pub(crate) fn set_u64(v: &Handle, n: u64) -> Handle {
    v.with_mut(|dst| *dst = BigInt::from(n));
    v.clone()
}

pub(crate) fn is_i64(v: &Handle) -> bool {
    v.with(|n| i64::try_from(n).is_ok())
}

pub(crate) fn checked_i64(v: &Handle) -> i64 {
    v.with(|n| i64::try_from(n).expect("proved stock Int64 range"))
}

pub(crate) fn sign(v: &Handle) -> i64 {
    v.with(|n| match n.sign() {
        Sign::Minus => -1,
        Sign::NoSign => 0,
        Sign::Plus => 1,
    })
}

pub(crate) fn fresh_decimal(text: &[u8]) -> (Handle, bool) {
    let digits = text.strip_prefix(b"+").or_else(|| text.strip_prefix(b"-")).unwrap_or(text);
    if digits.is_empty() || !digits.iter().all(|digit| digit.is_ascii_digit()) {
        return (Ptr::default(), false);
    }
    let raw = text.strip_prefix(b"+").unwrap_or(text);
    match BigInt::parse_bytes(raw, 10) {
        Some(value) => (Ptr::new(value), true),
        None => (Ptr::default(), false),
    }
}

pub(crate) fn set_string(v: &Handle, digits: &[u8], radix: u32) {
    let digits = digits.strip_prefix(b"+").unwrap_or(digits);
    // The source plan only emits statically valid full strings in base 8/10.
    let n = BigInt::parse_bytes(digits, radix).expect("checked stock Int digits");
    v.with_mut(|dst| *dst = n);
}

pub(crate) fn cmp(lhs: &Handle, rhs: &Handle) -> i64 {
    // Both borrows are shared, so comparing aliases cannot reborrow mutably.
    lhs.with(|a| rhs.with(|b| match a.cmp(b) {
        Ordering::Less => -1,
        Ordering::Equal => 0,
        Ordering::Greater => 1,
    }))
}

pub(crate) fn decimal(v: &Handle) -> String {
    if v.is_nil() { "<nil>".into() } else { v.with(|n| n.to_str_radix(10)) }
}
`

const stockBigIntCargo = `[package]
name = "go2rust-output"
version = "0.0.0"
edition = "2021"
publish = false

[dev-dependencies]
num-bigint = "=0.4.6"
`

const stockBigIntLock = `# Generated by go2rust.
version = 4

[[package]]
name = "autocfg"
version = "1.5.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "c08606f8c3cbf4ce6ec8e28fb0014a2c086708fe954eaa885384a6165172e7e8"

[[package]]
name = "go2rust-output"
version = "0.0.0"
dependencies = [
 "num-bigint",
]

[[package]]
name = "num-bigint"
version = "0.4.6"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "a5e44f723f1133c9deac646763579fdb3ac745e418f2a7af9cd0c431da1f20b9"
dependencies = [
 "num-integer",
 "num-traits",
]

[[package]]
name = "num-integer"
version = "0.1.46"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "7969661fd2958a5cb096e56c8e1ad0444ac2bbcd0061bd28660485a44879858f"
dependencies = [
 "num-traits",
]

[[package]]
name = "num-traits"
version = "0.2.19"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "071dfc062690e90b734c0b2273ce72ad0ffa95f0c74596bc250dcfd960262841"
dependencies = [
 "autocfg",
]
`
