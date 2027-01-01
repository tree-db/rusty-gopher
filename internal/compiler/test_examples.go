package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/doc"
	"go/types"
	"sort"
	"strings"
)

type testExample struct{ wanted string }

func wrapGoExampleBody(code string, ex testExample) string {
	return "crate::go_example::run(|| {\n" + code + "}, " + rustByteLiteral(ex.wanted) + ");\n"
}

// Apply the same runnable-output discovery as cmd/go; not every function
// whose name starts with Example is an executable documentation test.
func (c *Compiler) collectTestExamples() {
	var external []*types.Func
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			if !strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			funcs := map[string]*ast.FuncDecl{}
			for _, d := range f.Decls {
				if n, ok := d.(*ast.FuncDecl); ok && n.Recv == nil {
					funcs[n.Name.Name] = n
				}
			}
			for _, d := range doc.Examples(f) {
				if d.Output == "" && !d.EmptyOutput {
					continue
				}
				n := funcs["Example"+d.Name]
				if n == nil {
					c.bad(f.Pos(), "example", "missing Go example declaration")
				}
				fn, ok := p.Info.Defs[n.Name].(*types.Func)
				if !ok {
					c.bad(n.Pos(), "example", "invalid Go example root")
				}
				sig := fn.Type().(*types.Signature)
				if n.Body == nil || sig.Params().Len() != 0 || sig.Results().Len() != 0 || sig.TypeParams().Len() != 0 || d.Unordered {
					c.bad(n.Pos(), "example", "only ordered Example roots without parameters or returns are supported")
				}
				if c.testExamples == nil {
					c.testExamples = map[*types.Func]testExample{}
				}
				c.testExamples[fn] = testExample{strings.TrimSpace(d.Output)}
				if p.ForTest != "" {
					external = append(external, fn)
				}
			}
		}
	}
	if len(c.testExamples) == 0 {
		return
	}
	// The Rust test is a harness entry, not a general Go callable:
	// an ordinary call would not redirect stdout and assert the transcript.
	for _, key := range c.keys() {
		var refs []*ast.Ident
		for id, obj := range c.pkgs[key].Info.Uses {
			if fn, ok := obj.(*types.Func); ok {
				if _, harness := c.testExamples[fn]; harness {
					refs = append(refs, id)
				}
			}
		}
		sort.Slice(refs, func(i, j int) bool { return refs[i].Pos() < refs[j].Pos() })
		if len(refs) != 0 {
			c.bad(refs[0].Pos(), "example", "runnable Example must not be invoked as an ordinary function")
		}
	}
	c.collectExamplePipes()
	if len(external) != 0 {
		c.collectExampleOncePlans()
		c.checkExternalExampleExecution(external)
	}
}

// Ordered transcript equality cannot qualify a traversal that the Go runtime
// deliberately randomizes. Follow typed references through emitted helpers
// (including passed callbacks), actual method sets, and pinned adapter
// callback calls. This is a conservative reachability check,
// not a proof that some use of a map is later sorted before it reaches stdout.
func (c *Compiler) checkExternalExampleExecution(roots []*types.Func) {
	type body struct {
		p *Package
		d *ast.BlockStmt
	}
	bodies := map[*types.Func]body{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				decl, ok := d.(*ast.FuncDecl)
				if !ok || decl.Body == nil {
					continue
				}
				fn, ok := p.Info.Defs[decl.Name].(*types.Func)
				if !ok {
					continue
				}
				bodies[fn.Origin()] = body{p, decl.Body}
			}
		}
	}
	seen := map[*types.Func]bool{}
	type dispatch struct {
		iface  *types.Interface
		method string
	}
	seenDispatch := map[dispatch]bool{}
	var receivers []types.Type
	var visit func(*types.Func)
	var visitMethod func(types.Type, *types.Func)
	visitMethod = func(t types.Type, wanted *types.Func) {
		if t == nil || wanted == nil {
			return
		}
		if iface, dynamic := t.Underlying().(*types.Interface); dynamic {
			key := dispatch{iface, wanted.Id()}
			if seenDispatch[key] {
				return
			}
			seenDispatch[key] = true
			if receivers == nil {
				receivers = c.exampleConcreteReceivers()
			}
			for _, r := range receivers {
				if types.Implements(r, iface) {
					visitMethod(r, wanted)
				}
			}
			return
		}
		m := types.NewMethodSet(t).Lookup(wanted.Pkg(), wanted.Name())
		if m == nil || !types.Identical(m.Obj().Type(), wanted.Type()) {
			return // signature identity ignores the receiver, not other arguments
		}
		fn := m.Obj().(*types.Func)
		// A promoted method through an embedded interface can dispatch
		// again. Its field's interface may differ from the outer one.
		if recv := fn.Type().(*types.Signature).Recv(); recv != nil {
			if _, dynamic := recv.Type().Underlying().(*types.Interface); dynamic {
				visitMethod(recv.Type(), fn)
				return
			}
		}
		visit(fn)
	}
	visit = func(fn *types.Func) {
		fn = fn.Origin()
		b, exists := bodies[fn]
		if !exists || seen[fn] {
			return
		}
		seen[fn] = true
		ast.Inspect(b.d, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.RangeStmt:
				if t := b.p.Info.TypeOf(x.X); t != nil {
					if _, isMap := t.Underlying().(*types.Map); isMap {
						c.bad(x.Pos(), "example", "external Example reaches unordered Go map iteration")
					}
				}
			case *ast.GoStmt:
				if !c.exampleOncePlans[fn].containsLaunch(x) && !c.examplePipes[fn].containsLaunch(x) {
					c.bad(x.Pos(), "example", "external Example cannot launch a goroutine")
				}
			case *ast.Ident:
				if g, ok := b.p.Info.ObjectOf(x).(*types.Func); ok {
					visit(g)
				}
			case *ast.SelectorExpr:
				s := b.p.Info.Selections[x]
				if s != nil && s.Kind() != types.FieldVal {
					if _, dynamic := s.Recv().Underlying().(*types.Interface); dynamic {
						visitMethod(s.Recv(), s.Obj().(*types.Func))
					}
				}
			case *ast.CallExpr:
				// These imported adapters invoke callbacks that are
				// not named by a selector in the original Go source.
				if f := c.exampleStdlibCall(b.p, x); f != nil {
					switch f.Pkg().Path() + "." + f.Name() {
					case "sort.Stable", "sort.Sort", "sort.IsSorted":
						e := Emitter{c: c, p: b.p}
						_, callbacks := e.concreteSortCallbacks(x, f.Name())
						for _, cb := range callbacks {
							visit(cb)
						}
					case "io.ReadAll", "io.ReadFull", "io.ReadAtLeast":
						params := f.Type().(*types.Signature).Params()
						if x.Ellipsis.IsValid() || len(x.Args) != params.Len() {
							break // not admitted by the positional reader adapter
						}
						if f.Name() == "ReadFull" && exampleEmptyReadWindow(b.p, x.Args[1]) {
							break // a statically empty window never enters Read
						}
						if f.Name() == "ReadAtLeast" {
							e := Emitter{c: c, p: b.p}
							if !e.exactReadAtLeast(x, f) || readAtLeastSkipsReader(b.p, x) {
								break // no admitted Read callback edge at this call
							}
						}
						read := types.NewMethodSet(params.At(0).Type()).Lookup(nil, "Read")
						if read != nil {
							visitMethod(b.p.Info.TypeOf(x.Args[0]), read.Obj().(*types.Func))
						}
					}
				}
			}
			return true
		})
	}
	for _, fn := range roots {
		visit(fn)
	}
}

// The exact io.ReadFull adapter's loop does not start for nil or a
// directly empty slice literal. Ordinary Go argument evaluation remains
// visible to the AST walk; this only suppresses the implicit Read edge.
func exampleEmptyReadWindow(p *Package, x ast.Expr) bool {
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		_, nilValue := p.Info.ObjectOf(x).(*types.Nil)
		return nilValue
	case *ast.CompositeLit:
		_, slice := p.Info.TypeOf(x).Underlying().(*types.Slice)
		return slice && len(x.Elts) == 0
	}
	return false
}

// Inspect only a resolved package-qualified standard call. A translated
// package's ordinary function body is already followed by the AST walk.
func (c *Compiler) exampleStdlibCall(p *Package, n *ast.CallExpr) *types.Func {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || c.pkgs[pkg.Imported().Path()] != nil {
		return nil
	}
	fn, ok := p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() != pkg.Imported() {
		return nil
	}
	return fn
}

// A concrete value's full method set may come from promoted methods or
// from an instantiated named type. Look at declarations AND typed
// expressions in the loaded graph, in source order for stable diagnoses.
func (c *Compiler) exampleConcreteReceivers() []types.Type {
	out := []types.Type{}
	seen := map[types.Type]bool{}
	eligible := func(t types.Type) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		if seen[t] {
			return
		}
		seen[t] = true
		switch x := t.(type) {
		case *types.Named:
			if _, iface := x.Underlying().(*types.Interface); iface || x.TypeParams().Len() != x.TypeArgs().Len() {
				return
			}
		case *types.Struct:
			hasEmbedding := false
			for i := 0; i < x.NumFields(); i++ {
				hasEmbedding = hasEmbedding || x.Field(i).Embedded()
			}
			if !hasEmbedding {
				return
			}
		default:
			return
		}
		out = append(out, t, types.NewPointer(t))
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.TypeSpec:
					if o := p.Info.Defs[x.Name]; o != nil {
						eligible(o.Type())
					}
				case ast.Expr:
					eligible(p.Info.TypeOf(x))
				}
				return true
			})
		}
	}
	return out
}

// A selected stdout Example compares its own capture, not the process's
// standard output. One builtin string prints verbatim; one typed float64
// uses the same Go shortest renderer as Println but without a trailing newline.
// Leave fmt.Print results, other argument lists, and ordinary calls untouched.
func (e Emitter) examplePrintOneString(s *ast.ExprStmt) string {
	if !e.example || !e.c.stdoutExampleSelection || !e.c.standardFmtErrors || e.c.pkgs["fmt"] != nil {
		return ""
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return ""
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" ||
		f.Name() != "Print" || f.Pkg().Scope().Lookup("Print") != f {
		return ""
	}
	t := e.p.Info.TypeOf(n.Args[0])
	if types.Identical(types.Unalias(t), types.Typ[types.Float64]) && e.p.rebuiltFmt == nil {
		e.c.usesShortFloatDiag = true
		return "{ let _g_binary64 = " + e.eval(n.Args[0], types.Typ[types.Float64]) +
			"; let mut _g_raw = Vec::new(); crate::go_string::append_test_short_f64(&mut _g_raw, _g_binary64); crate::go_example::append(&_g_raw); }\n"
	}
	if !types.Identical(t, types.Typ[types.String]) && !types.Identical(t, types.Typ[types.UntypedString]) {
		return ""
	}
	return "{ let _g_example_print_string = " + e.eval(n.Args[0], types.Typ[types.String]) +
		"; crate::go_example::append(_g_example_print_string.bytes()); }\n"
}

// Literal precision goes through the very same parser and typed renderer
// as the final bytes. A recognized dot alone is not a format permission.
func (e Emitter) exampleFixedFloatPrecision(f string, at int, t types.Type) (int, bool) {
	if at >= len(f) || (f[at] != '.' && (f[at] != '0' || at+1 >= len(f) || f[at+1] != '.')) {
		return at, false
	}
	d, issue := readFormatDirective(f, at, false)
	if issue != "" || d.verb != 'f' || d.end <= at {
		return at, false
	}
	k, _ := e.formatExtension(d, t, false)
	return d.end, k == fixedBinary64Format
}

func (e Emitter) examplePrintf(s *ast.ExprStmt) string {
	if !e.example {
		return ""
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return ""
	}
	pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
	fn, isFn := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || !isFn || pkg.Imported() != fn.Pkg() || fn.Pkg().Path() != "fmt" || e.c.pkgs["fmt"] != nil || fn.Name() != "Printf" {
		return ""
	}
	if n.Ellipsis.IsValid() || len(n.Args) == 0 {
		e.reject(n, "Example fmt.Printf requires direct arguments and a constant format")
	}
	v := e.p.Info.Types[n.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		e.reject(n, "Example fmt.Printf requires a constant format")
	}
	if e.p.rebuiltFmt != nil {
		if !rebuiltFmtPrintfArguments(e.p.Info, n) {
			e.reject(n, "rebuilt fmt Example supports scoped %b/%d integers and bare %v on builtin uint32, uint64 and their ordinary slices")
		}
		return "crate::go_example::append(&" + e.formatBytes(n, true) + ");\n"
	}
	f := constant.StringVal(v)
	if exampleHasIndex(f) {
		return e.indexedExamplePrintf(n, f)
	}
	arg := 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		i++
		if i < len(f) && arg < len(n.Args) {
			t := e.p.Info.TypeOf(n.Args[arg])
			if end, ok := e.exampleFixedFloatPrecision(f, i, t); ok {
				i = end
				arg++
				continue
			}
			if f[i] == ' ' && i+1 < len(f) && f[i+1] == 'x' && goBytes(t) {
				i++
				arg++
				continue
			}
			if f[i] == '#' && i+1 < len(f) && f[i+1] == 'v' &&
				(types.Identical(t, types.Typ[types.String]) || testStringSlice(t)) {
				i++
				arg++
				continue
			}
			if f[i] == 'v' && e.staticFixedFloatStringer(t) != nil {
				arg++
				continue
			}
			if f[i] == 'v' && exactIntSlice(t) {
				arg++
				continue
			}
			if b, exact := t.(*types.Basic); exact {
				// The captured stdout must be Go-exact, unlike general test
				// failure diagnostics. No Float or dynamic fmt dispatch.
				if f[i] == 'c' && b.Info()&types.IsInteger != 0 ||
					f[i] == 'v' && b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) != 0 {
					arg++
					continue
				}
			}
			if f[i] == 'f' {
				if k, _ := e.formatExtension(formatDirective{verb: 'f', precision: 6}, t, true); k == fixedBinary64Format {
					arg++
					continue
				}
			}
		}
		if i == len(f) || !strings.ContainsRune("%dxsq", rune(f[i])) {
			e.reject(n, "Example fmt.Printf supports unadorned %d, %x, %s, %q and %%; bare %c and %v require scoped builtin operands")
		}
		if f[i] == '%' {
			continue
		}
		if f[i] == 'q' && arg < len(n.Args) {
			typ := types.Unalias(e.p.Info.TypeOf(n.Args[arg]))
			t, basic := typ.(*types.Basic)
			if (!basic || (t.Kind() != types.String && t.Kind() != types.UntypedString)) &&
				!(e.c.initialByteBufferGrowQuotes[n] && goBytes(typ)) {
				e.reject(n.Args[arg], "Example fmt.Printf %q requires a builtin string")
			}
		}
		arg++
	}
	return "crate::go_example::append(&" + e.formatBytes(n, true) + ");\n"
}

// Go can supply a single multi-result call to variadic Println. Keep this
// statement-only and in Example capture: evaluate the producer once, then
// format the fixed builtin bool and plain error values without interface
// boxing or a second call to the producer.
func (e Emitter) exampleTuplePrintln(s *ast.ExprStmt) string {
	if !e.example {
		return ""
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return ""
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" {
		return ""
	}
	t, tuple := e.p.Info.TypeOf(n.Args[0]).(*types.Tuple)
	if !tuple {
		return ""
	}
	_, call := ast.Unparen(n.Args[0]).(*ast.CallExpr)
	if !call || t.Len() != 2 || !types.Identical(t.At(0).Type(), types.Typ[types.Bool]) ||
		!goError(t.At(1).Type()) || e.c.hasTaggedErrors() {
		e.reject(n.Args[0], "Example fmt.Println tuple requires one (bool, error) call with plain errors")
	}
	e.checkSiblingTrapOrder(n.Args, "Example fmt.Println tuple mixes calls with potentially trapping operands")
	return "{ let (_g_example_yes, _g_example_error) = " + e.eval(n.Args[0], nil) +
		"; crate::go_example::append(if _g_example_yes { b\"true \" } else { b\"false \" });" +
		" if let Some(err) = &_g_example_error { crate::go_example::append(" + e.errorByteView("err") + "); }" +
		" else { crate::go_example::append(b\"<nil>\"); } crate::go_example::append(b\"\\n\"); }\n"
}

// A direct captured Println statement can use the existing Go-compatible
// binary64 shortest renderer. Do not enable it for calls used as values,
// for a user-defined Float or Formatter, or for production stdout.
func (e Emitter) exampleFloatPrintln(s *ast.ExprStmt) string {
	if !e.example || e.p.rebuiltFmt != nil || e.c.pkgs["fmt"] != nil {
		return ""
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() {
		return ""
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" {
		return ""
	}
	hasFloat := false
	for _, arg := range n.Args {
		hasFloat = hasFloat || builtinExampleF64(e.p.Info.TypeOf(arg))
	}
	if !hasFloat {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "Example float stdout arguments mix calls with potentially trapping operands")
	e.checkNamedPanicOperands(n.Args, "fmt.Println mixes calls with potentially trapping operands")
	var pre, out strings.Builder
	out.WriteString("let mut _g_example_line = Vec::<u8>::new(); ")
	for i, arg := range n.Args {
		t := e.p.Info.TypeOf(arg)
		symbol := fmt.Sprintf("_g_example_arg_%d", i)
		if i != 0 {
			out.WriteString("_g_example_line.push(b' '); ")
		}
		if builtinExampleF64(t) {
			fmt.Fprintf(&pre, "let %s = %s; ", symbol, e.eval(arg, types.Typ[types.Float64]))
			fmt.Fprintf(&out, "crate::go_string::append_test_short_f64(&mut _g_example_line, %s); ", symbol)
			continue
		}
		if testPrintScalar(t) == nil {
			e.reject(arg, "Example float fmt.Println accepts only builtin binary64, integer, bool or string arguments")
		}
		fmt.Fprintf(&pre, "let %s = %s; ", symbol, e.eval(arg, nil))
		if goStr(t) {
			fmt.Fprintf(&out, "_g_example_line.extend_from_slice((%s).bytes()); ", symbol)
		} else {
			fmt.Fprintf(&out, "{ use std::io::Write as _; write!(&mut _g_example_line, \"{}\", %s).unwrap(); } ", symbol)
		}
	}
	e.c.usesShortFloatDiag = true
	out.WriteString("_g_example_line.push(b'\\n'); crate::go_example::append(&_g_example_line);")
	return "{ " + pre.String() + out.String() + " }\n"
}

func builtinExampleF64(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && (b.Kind() == types.Float64 || b.Kind() == types.UntypedFloat)
}

func (c *Compiler) emitExamples(top *strings.Builder) {
	if len(c.testExamples) == 0 {
		return
	}
	const before = "pub fn line(values: &[Str]) {\n"
	const after = before + "    #[cfg(test)]\n    if crate::go_example::capture_line(values) { return; }\n"
	src := string(c.files["src/go_string.rs"])
	if strings.Count(src, before) != 1 {
		fail("example", "unexpected stdout adapter shape")
	}
	c.files["src/go_string.rs"] = []byte(strings.Replace(src, before, after, 1))
	runtime := exampleRuntime
	if c.observeExamplePretrim || c.recursiveIntExample != nil || c.closedSharedValueUnit != nil && c.closedSharedValueUnit.externalRoot != nil {
		// Only these complete selected, test-only Example profiles add a way
		// to observe the real buffer. No normal trimming rule or other
		// generated example's runtime changes.
		const assertion = "    assert_eq!(trim_space(&bytes),expected,\"Go Example stdout differs\");\n"
		const pretrimReceipt = `
    if let Some(path) = std::env::var_os("GO2RUST_EXAMPLE_PRETRIM_PATH") {
        use std::io::Write as _;
        assert!(bytes.len() <= 65536, "Example pretrim receipt is too large");
        let mut receipt = std::fs::OpenOptions::new().write(true).create_new(true)
            .open(path).expect("create separate Example pretrim receipt");
        receipt.write_all(&bytes).expect("write Example pretrim receipt");
    }
`
		if strings.Count(runtime, assertion) != 1 {
			fail("example", "unexpected trimmed Example assertion shape")
		}
		runtime = strings.Replace(runtime, assertion, pretrimReceipt+assertion, 1)
	}
	if len(c.exampleStreamCloses) != 0 {
		runtime += exampleStreamCloseRuntime
	}
	if c.usesExampleIntSlice {
		runtime += exampleIntSliceRuntime
	}
	if c.usesExampleByteSlice {
		runtime += exampleByteSliceRuntime
	}
	if c.usesExampleSignedWidthSlice {
		runtime += exampleSignedWidthSliceRuntime
	}
	c.files["src/go_example.rs"] = []byte(runtime)
	top.WriteString("#[cfg(test)] mod go_example;\n")
}

func rustByteLiteral(s string) string {
	var b strings.Builder
	b.WriteString("&[")
	for i := 0; i < len(s); i++ {
		fmt.Fprintf(&b, "%d,", s[i])
	}
	b.WriteString("]")
	return b.String()
}

const orderedExampleTrimRuntime = `// Go's strings.TrimSpace on raw bytes: trim the Unicode White_Space
// scalars, without interpreting or rewriting invalid UTF-8 at either end.
const SPACE: &[&[u8]] = &[
    b"\t",b"\n",b"\x0b",b"\x0c",b"\r",b" ","\u{85}".as_bytes(),"\u{a0}".as_bytes(),
    "\u{1680}".as_bytes(),"\u{2000}".as_bytes(),"\u{2001}".as_bytes(),"\u{2002}".as_bytes(),
    "\u{2003}".as_bytes(),"\u{2004}".as_bytes(),"\u{2005}".as_bytes(),"\u{2006}".as_bytes(),
    "\u{2007}".as_bytes(),"\u{2008}".as_bytes(),"\u{2009}".as_bytes(),"\u{200a}".as_bytes(),
    "\u{2028}".as_bytes(),"\u{2029}".as_bytes(),"\u{202f}".as_bytes(),"\u{205f}".as_bytes(),"\u{3000}".as_bytes()
];
fn trim_space(mut b: &[u8]) -> &[u8] {
    while let Some(s)=SPACE.iter().find(|s| b.starts_with(s)){b=&b[s.len()..];}
    while let Some(s)=SPACE.iter().find(|s| b.ends_with(s)){b=&b[..b.len()-s.len()];}
    b
}
`

const exampleRuntime = `
use std::cell::RefCell;
use crate::go_string::Str;

std::thread_local! {
    static OUT: RefCell<Option<Vec<u8>>> = const { RefCell::new(None) };
}
pub(crate) fn append(b: &[u8]) {
    OUT.with(|out| out.borrow_mut().as_mut().expect("Example stdout not captured").extend_from_slice(b));
}
pub(crate) fn capture_line(values: &[Str]) -> bool {
    OUT.with(|slot| {
        let mut v=slot.borrow_mut();
        let Some(out)=v.as_mut() else {return false};
        for (i,s) in values.iter().enumerate(){
            if i!=0 {out.push(b' ');}
            out.extend_from_slice(s.bytes());
        }
        out.push(b'\n');
        true
    })
}
struct Clear;
impl Drop for Clear {
    fn drop(&mut self) {OUT.with(|out| {out.borrow_mut().take();});}
}
` + orderedExampleTrimRuntime + `pub(crate) fn run(body: impl FnOnce(), expected: &[u8]) {
    OUT.with(|out| {
        let mut out=out.borrow_mut();
        assert!(out.is_none(),"nested Example capture");
        *out=Some(Vec::new());
    });
    let _guard=Clear;
    body();
    let bytes=OUT.with(|out| out.borrow_mut().take().unwrap());
    assert_eq!(trim_space(&bytes),expected,"Go Example stdout differs");
}
`

// Exact default []int formatting for Println and bare %v in native examples.
const exampleIntSliceRuntime = `
pub(crate) fn render_ints(values: &crate::go_slice::Slice<i64>) -> Str {
    use std::fmt::Write as _;
    values.with_values(|items| {
        let mut out = String::from("[");
        for (i, value) in items.iter().enumerate() {
            if i != 0 { out.push(' '); }
            write!(&mut out, "{}", value).unwrap();
        }
        out.push(']');
        Str::new(out.as_bytes())
    })
}
`

// Go's default Println displays byte slices as unsigned decimal elements,
// not a UTF-8 string, including when the Go slice is nil.
const exampleByteSliceRuntime = `
pub(crate) fn render_bytes(values: &crate::go_slice::Slice<u8>) -> Str {
    use std::fmt::Write as _;
    values.with_values(|items| {
        let mut out = String::from("[");
        for (i, value) in items.iter().enumerate() {
            if i != 0 { out.push(' '); }
            write!(&mut out, "{}", value).unwrap();
        }
        out.push(']');
        Str::new(out.as_bytes())
    })
}
`
