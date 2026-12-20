package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const bufferedScannerFeature = "bufio.Scanner (typed Reader and stock ScanLines/ScanBytes/ScanWords)"

//go:embed runtime/native_scanner.rs
var nativeScannerRuntime []byte

func (e Emitter) emitScannerConstructor(call *ast.CallExpr, fn *types.Func) string {
	sig := fn.Type().(*types.Signature)
	if fn.Pkg() == nil || fn.Pkg().Path() != "bufio" || e.c.pkgs["bufio"] != nil ||
		fn.Pkg().Scope().Lookup("NewScanner") != fn || sig.Recv() != nil ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		e.readerKind(sig.Params().At(0).Type()) != streamReader ||
		e.readerKind(sig.Results().At(0).Type()) != bufferedScanner {
		e.reject(call, "requires the exact stock bufio.NewScanner constructor")
	}
	e.markStreamIO(bufferedScanner)
	return "crate::go_io::Scanner::new(" + e.readerCallArgs(call, sig) + ")"
}

func (e Emitter) emitBufferedScannerMethod(call *ast.CallExpr, fn *types.Func, receiver ast.Expr) string {
	sig := fn.Type().(*types.Signature)
	if fn.Pkg() == nil || fn.Pkg().Path() != "bufio" || e.c.pkgs["bufio"] != nil ||
		sig.Recv() == nil || e.readerKind(sig.Recv().Type()) != bufferedScanner {
		e.reject(call, "requires a direct stock *bufio.Scanner method")
	}
	e.markStreamIO(bufferedScanner)
	if fn.Name() == "Split" {
		// Function values, custom callbacks, and even effectful
		// expressions returning a built-in split are excluded.
		if len(call.Args) != 1 || call.Ellipsis.IsValid() {
			e.reject(call, "requires direct stock bufio.ScanLines, bufio.ScanBytes or bufio.ScanWords")
		}
		s, _ := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
		if s == nil || e.p.Info.Selections[s] != nil {
			e.reject(call, "requires direct stock bufio.ScanLines, bufio.ScanBytes or bufio.ScanWords")
		}
		p, _ := ast.Unparen(s.X).(*ast.Ident)
		pkg, _ := e.p.Info.Uses[p].(*types.PkgName)
		split, _ := e.p.Info.Uses[s.Sel].(*types.Func)
		if pkg == nil || pkg.Imported() != fn.Pkg() || split == nil ||
			split.Pkg() != fn.Pkg() || split.Parent() != fn.Pkg().Scope() {
			e.reject(call, "requires direct stock bufio.ScanLines, bufio.ScanBytes or bufio.ScanWords")
		}
		var mode string
		switch split.Name() {
		case "ScanLines":
			mode = "Lines"
		case "ScanBytes":
			mode = "Bytes"
		case "ScanWords":
			mode = "Words"
		default:
			e.reject(call.Args[0], "only stock ScanLines, ScanBytes and ScanWords split modes are lowered")
		}
		return "(" + e.eval(receiver, nil) + ").set_split(crate::go_io::ScannerSplit::" + mode + ")"
	}
	method := map[string]string{
		"Scan": "scan", "Bytes": "bytes", "Text": "text", "Err": "err", "Buffer": "buffer",
	}[fn.Name()]
	if method == "" {
		e.reject(call, "unsupported direct stock *bufio.Scanner method")
	}
	return e.emitStreamMethodCall(call, receiver, sig, method)
}

func (c *Compiler) emitBufferedScanner(rt []byte) []byte {
	if !c.literalNumericProfile() {
		fail("stdlib-profile", "native Scanner requires Go 1.26.3 linux/amd64-v1")
	}
	c.emitGo1263Licenses()
	// A local Reader box retained inside a Scanner must not itself
	// retain the scanner/outer owner. Use the same conservative
	// leaf proof as the native Reader and Writer adapters.
	var first token.Pos
	for owner, at := range c.localIOBoxes {
		if !ioLeafReceiver(owner) && (!first.IsValid() || at < first) {
			first = at
		}
	}
	if first.IsValid() {
		c.bad(first, "unsupported", "native Scanner Reader callbacks require leaf-owned receivers")
	}
	if c.usesNativeBufio {
		// Go's buffered Reader and Scanner both return the exact same
		// io.ErrNoProgress. Preserve identity only in the combined graph;
		// legacy native bufio output stays byte-identical by itself.
		before := "fn no_progress() -> GError { NO_PROGRESS.with(|x| Some(x.clone())) }"
		after := "fn no_progress() -> GError { crate::go_io::scanner_err_no_progress() }"
		legacy := string(c.files["src/go_native_bufio.rs"])
		if strings.Count(legacy, before) != 1 {
			fail("stdlib-profile", "could not link Scanner and Reader no-progress sentinels")
		}
		c.files["src/go_native_bufio.rs"] = []byte(strings.Replace(legacy, before, after, 1))
	}
	// Inline a child module so scanner EOF uses the existing I/O
	// sentinel identity. The normal tagged-I/O pass runs afterward.
	return append(rt, nativeScannerRuntime...)
}

// Gated as an ignored statement in selected stdout Examples only; no os.File
// value can leak into Rust. The exact os alias check rejects every other live
// use of this import. The stderr bytes are not part of the example's stdout.
func (c *Compiler) collectScannerExampleStderr() {
	if !c.stdoutExampleSelection || !c.nativeBufioGraph || c.pkgs["fmt"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok || d.Body == nil {
					continue
				}
				obj, _ := p.Info.Defs[d.Name].(*types.Func)
				if _, ok := c.testExamples[obj]; !ok {
					continue
				}
				ast.Inspect(d.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested { return false }
					s, ok := n.(*ast.ExprStmt)
					if !ok { return true }
					call, ok := ast.Unparen(s.X).(*ast.CallExpr)
					if !ok || (len(call.Args) != 2 && len(call.Args) != 3) || call.Ellipsis.IsValid() {
						return true
					}
					if len(call.Args) == 3 {
						// Only a constant label plus a direct local plain error
						// read. No custom fmt dispatch or argument effects.
						id, _ := ast.Unparen(call.Args[2]).(*ast.Ident)
						v, _ := p.Info.Uses[id].(*types.Var)
						if p.Info.Types[call.Args[1]].Value == nil || v == nil ||
							v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
							!goError(v.Type()) || c.usesErrorValues() {
							return true
						}
					}
					fn := c.standardImportedFunc(p, call)
					if fn == nil || fn.Pkg().Path() != "fmt" || fn.Pkg().Scope().Lookup("Fprintln") != fn ||
						!types.Identical(types.Default(p.Info.TypeOf(call.Args[1])), types.Typ[types.String]) {
						return true
					}
					id := e.actualProcessStderr(call.Args[0])
					if id == nil { return true }
					if c.scannerExampleStderr == nil { c.scannerExampleStderr = map[*ast.CallExpr]bool{} }
					if c.exampleStdoutUses == nil { c.exampleStdoutUses = map[*ast.Ident]bool{} }
					c.scannerExampleStderr[call] = true
					c.exampleStdoutUses[id] = true
					return true
				})
			}
		}
	}
}

func (e Emitter) emitScannerExampleStderr(n *ast.ExprStmt) string {
	call, ok := ast.Unparen(n.X).(*ast.CallExpr)
	if !ok || !e.example || !e.c.scannerExampleStderr[call] {
		return ""
	}
	emit := "{ use std::io::Write as _; let _rg_line = " + e.eval(call.Args[1], types.Typ[types.String]) +
		"; let mut _rg_frame = _rg_line.bytes().to_vec(); "
	if len(call.Args) == 3 {
		if e.c.usesErrorValues() {
			e.reject(call, "selected Example Scanner stderr requires plain-text errors")
		}
		emit += "let _rg_diagnostic = " + e.eval(call.Args[2], nil) +
			"; _rg_frame.push(b' '); if let Some(err) = &_rg_diagnostic { " +
			"_rg_frame.extend_from_slice(" + e.errorByteView("err") + "); } else { " +
			"_rg_frame.extend_from_slice(b\"<nil>\"); } "
	}
	return emit + "_rg_frame.push(b'\\n'); let _ = std::io::stderr().lock().write_all(&_rg_frame); }\n"
}
