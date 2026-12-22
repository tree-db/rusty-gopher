package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const nativeRandomFeature = "closed native rand/v2 scalar command"

type randomKind uint8

const (
	randomInt randomKind = iota + 1
	randomUint
	randomFloat
	randomString
	randomSource
	randomRand
)

type randomValue struct {
	code string
	kind randomKind
	// Sources and their Rand wrappers can alias exactly the same fresh
	// local PCG. No pointer identity or other use of either may escape.
	borrowed bool
	positive bool // exact positive constant int or immutable alias
}

type nativeRandomPlan struct {
	main                     *ast.FuncDecl
	body                     string
	imports                  map[*ast.ImportSpec]bool
	global, seeded, floating bool
}

type randomLowerer struct {
	p                                *Package
	stock                            *types.Package
	pcg, rand, source                types.Type
	locals                           map[*types.Var]randomValue
	staged, global, seeded, floating bool
}

func (l *randomLowerer) kind(t types.Type) randomKind {
	switch {
	case types.Identical(t, types.Typ[types.Int]):
		return randomInt
	case types.Identical(t, types.Typ[types.Uint64]):
		return randomUint
	case types.Identical(t, types.Typ[types.Float64]):
		return randomFloat
	case types.Identical(t, types.Typ[types.String]):
		return randomString
	case types.Identical(t, l.pcg):
		return randomSource
	case types.Identical(t, l.rand):
		return randomRand
	}
	return 0
}

func exactRandomSignature(f *types.Func, stock *types.Package, recv, result types.Type, params ...types.Type) bool {
	if f == nil || f.Pkg() != stock {
		return false
	}
	s, ok := f.Type().(*types.Signature)
	if !ok || s.Variadic() || s.TypeParams().Len() != 0 || s.RecvTypeParams().Len() != 0 ||
		s.Params().Len() != len(params) || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), result) {
		return false
	}
	if recv == nil && s.Recv() != nil || recv != nil && (s.Recv() == nil || !types.Identical(s.Recv().Type(), recv)) {
		return false
	}
	for i, want := range params {
		if !types.Identical(s.Params().At(i).Type(), want) {
			return false
		}
	}
	return true
}

func (l *randomLowerer) value(x ast.Expr, want randomKind, depth int) (randomValue, bool) {
	var no randomValue
	if depth >= 64 || want == 0 {
		return no, false
	}
	info := l.p.Info
	// A surrounding call or assignment may supply the final type to
	// the outer parenthesized expression. Only unwrap its syntax.
	tv := info.Types[x]
	x = ast.Unparen(x)
	if v := tv.Value; v != nil {
		if l.kind(types.Default(tv.Type)) != want {
			return no, false
		}
		switch want {
		case randomInt:
			n, ok := constant.Int64Val(v)
			if !ok {
				return no, false
			}
			code := fmt.Sprintf("%di64", n)
			if n == math.MinInt64 {
				code = "i64::MIN"
			}
			return randomValue{code: code, kind: want, positive: n > 0}, true
		case randomUint:
			n, ok := constant.Uint64Val(v)
			return randomValue{code: fmt.Sprintf("%du64", n), kind: want}, ok
		case randomFloat:
			f, _ := constant.Float64Val(v)
			if math.IsInf(f, 0) || math.IsNaN(f) {
				return no, false
			}
			if f == 0 {
				f = 0 // Go has no negative constant zero, even after underflow.
			}
			l.floating = true
			return randomValue{code: fmt.Sprintf("f64::from_bits(0x%016xu64)", math.Float64bits(f)), kind: want}, true
		case randomString:
			raw := constant.StringVal(v)
			if len(raw) > 4096 {
				return no, false
			}
			return randomValue{code: rustByteLiteral(raw), kind: want}, true
		}
		return no, false
	}
	if l.kind(tv.Type) != want {
		return no, false
	}
	switch n := x.(type) {
	case *ast.Ident:
		v, _ := info.Uses[n].(*types.Var)
		decl, ok := l.locals[v]
		return decl, ok && decl.kind == want
	case *ast.BinaryExpr:
		// No traps, side effects other than the ordered calls themselves,
		// or platform-dependent FMA in the qualified amd64-v1 profile.
		if want != randomFloat || (n.Op != token.MUL && n.Op != token.ADD && n.Op != token.SUB) {
			return no, false
		}
		left, lok := l.value(n.X, want, depth+1)
		right, rok := l.value(n.Y, want, depth+1)
		l.floating = true
		return randomValue{code: "(" + left.code + " " + n.Op.String() + " " + right.code + ")", kind: want}, lok && rok
	case *ast.CallExpr:
		if !n.Ellipsis.IsValid() {
			return l.call(n, want, depth)
		}
	}
	return no, false
}

func (l *randomLowerer) call(n *ast.CallExpr, want randomKind, depth int) (randomValue, bool) {
	var no randomValue
	i, u, d := types.Typ[types.Int], types.Typ[types.Uint64], types.Typ[types.Float64]
	if obj, name := exactFlagQualified(l.p, n.Fun, goPCGPath); obj != nil {
		f, _ := obj.(*types.Func)
		switch {
		case name == "NewPCG" && want == randomSource && len(n.Args) == 2 &&
			exactRandomSignature(f, l.stock, nil, l.pcg, u, u):
			hi, hok := l.value(n.Args[0], randomUint, depth+1)
			lo, lok := l.value(n.Args[1], randomUint, depth+1)
			l.seeded = true
			return randomValue{code: "crate::go_pcg::Pcg::new(" + hi.code + ", " + lo.code + ")", kind: want}, hok && lok
		case name == "New" && want == randomRand && len(n.Args) == 1 &&
			exactRandomSignature(f, l.stock, nil, l.rand, l.source):
			v, ok := l.value(n.Args[0], randomSource, depth+1)
			if ok && v.borrowed {
				l.staged = true
			}
			v.kind = want
			return v, ok
		case name == "IntN" && want == randomInt && len(n.Args) == 1 &&
			exactRandomSignature(f, l.stock, nil, i, i):
			v, ok := l.value(n.Args[0], randomInt, depth+1)
			l.global = true
			return randomValue{code: "crate::go_random::global_intn(" + v.code + ")", kind: want}, ok && v.positive
		case name == "Float64" && want == randomFloat && len(n.Args) == 0 &&
			exactRandomSignature(f, l.stock, nil, d):
			l.global, l.floating = true, true
			return randomValue{code: "crate::go_random::word_float(crate::go_random::global_word())", kind: want}, true
		}
		return no, false
	}

	sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	m := l.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), l.rand) {
		return no, false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil {
		return no, false
	}
	// Only nonescaping, already materialized Rand locals. The source
	// map joins aliases without copying the independent PCG state.
	recv, ok := l.value(sel.X, randomRand, depth+1)
	if !ok || !recv.borrowed {
		return no, false
	}
	switch {
	case f.Name() == "IntN" && want == randomInt && len(n.Args) == 1 && exactRandomSignature(f, l.stock, l.rand, i, i):
		v, ok := l.value(n.Args[0], randomInt, depth+1)
		return randomValue{code: recv.code + ".int_n(" + v.code + ")", kind: want}, ok && v.positive
	case f.Name() == "Uint64" && want == randomUint && len(n.Args) == 0 && exactRandomSignature(f, l.stock, l.rand, u):
		return randomValue{code: recv.code + ".uint64()", kind: want}, true
	case f.Name() == "Float64" && want == randomFloat && len(n.Args) == 0 && exactRandomSignature(f, l.stock, l.rand, d):
		l.floating = true
		return randomValue{code: "crate::go_random::word_float(" + recv.code + ".uint64())", kind: want}, true
	}
	return no, false
}

func (l *randomLowerer) print(e Emitter, s *ast.ExprStmt, body *strings.Builder) bool {
	n, _ := ast.Unparen(s.X).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) > 32 {
		return false
	}
	f := e.c.standardImportedFunc(l.p, n)
	if !plainPrintlnIdentity(f) && !exactRandomPrint(f) {
		return false
	}
	ln := f.Name() == "Println"
	var values []randomValue
	for _, arg := range n.Args {
		kind := l.kind(types.Default(l.p.Info.TypeOf(arg)))
		if kind == 0 || kind > randomString {
			return false
		}
		v, ok := l.value(arg, kind, 0)
		if !ok {
			return false
		}
		values = append(values, v)
	}
	body.WriteString("{\n")
	for i, v := range values {
		// Evaluate all random draws before the single write.
		fmt.Fprintf(body, "let _g_random_arg%d = %s;\n", i, v.code)
	}
	body.WriteString("let mut bytes = Vec::<u8>::new();\n")
	for i, v := range values {
		if i > 0 && (ln || v.kind != randomString && values[i-1].kind != randomString) {
			body.WriteString("bytes.push(b' ');\n")
		}
		switch v.kind {
		case randomString:
			fmt.Fprintf(body, "bytes.extend_from_slice(_g_random_arg%d);\n", i)
		case randomFloat:
			fmt.Fprintf(body, "crate::go_string::append_go_shortest_f64(&mut bytes, _g_random_arg%d);\n", i)
		default:
			fmt.Fprintf(body, "bytes.extend_from_slice(_g_random_arg%d.to_string().as_bytes());\n", i)
		}
	}
	if ln {
		body.WriteString("bytes.push(b'\\n');\n")
	}
	if ln || len(values) > 0 {
		body.WriteString("crate::go_random::write_stdout(&bytes);\n")
	}
	body.WriteString("}\n")
	return true
}

func exactRandomPrint(f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Name() != "Print" || f.Pkg().Scope().Lookup("Print") != f {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && s.TypeParams().Len() == 0 && s.Variadic() && s.Params().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) &&
		s.Results().Len() == 2 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) &&
		types.Identical(s.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}

func (c *Compiler) collectNativeRandom() {
	if len(c.pkgs) != 1 || !c.standardPCG || !c.standardFmtErrors || c.pkgs["fmt"] != nil || c.pkgs[goPCGPath] != nil {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		physical := c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, g := range file.Comments {
			for _, x := range g.List {
				if strings.HasPrefix(x.Text, "//go:") {
					return
				}
			}
		}
		l := &randomLowerer{p: p, locals: map[*types.Var]randomValue{}}
		e := Emitter{c: c, p: p}
		plan := &nativeRandomPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, decl := range file.Decls {
			switch n := decl.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, s := range n.Specs {
					im := s.(*ast.ImportSpec)
					pn := testImportObject(p, im)
					if pn == nil || pn.Name() == "_" || pn.Name() == "." {
						return
					}
					switch pn.Imported().Path() {
					case "fmt":
					case goPCGPath:
						l.stock = pn.Imported()
					default:
						return
					}
					plan.imports[im] = true
				}
			case *ast.FuncDecl:
				if plan.main != nil || n.Name.Name != "main" || n.Recv != nil || n.Type.TypeParams != nil || n.Body == nil {
					return
				}
				plan.main = n
			default:
				return
			}
		}
		if plan.main == nil || l.stock == nil || len(plan.main.Body.List) > 512 {
			return
		}
		pcg, _ := l.stock.Scope().Lookup("PCG").(*types.TypeName)
		rand, _ := l.stock.Scope().Lookup("Rand").(*types.TypeName)
		src, _ := l.stock.Scope().Lookup("Source").(*types.TypeName)
		if pcg == nil || pcg.IsAlias() || rand == nil || rand.IsAlias() || src == nil || src.IsAlias() {
			return
		}
		l.pcg, l.rand, l.source = types.NewPointer(pcg.Type()), types.NewPointer(rand.Type()), src.Type()
		var body strings.Builder
		for _, stmt := range plan.main.Body.List {
			switch n := stmt.(type) {
			case *ast.EmptyStmt:
			case *ast.AssignStmt:
				if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
					return
				}
				id, _ := n.Lhs[0].(*ast.Ident)
				o, _ := p.Info.Defs[id].(*types.Var)
				if o == nil || o.Name() == "_" {
					return
				}
				kind := l.kind(o.Type())
				v, ok := l.value(n.Rhs[0], kind, 0)
				if !ok {
					return
				}
				if !v.borrowed {
					name := fmt.Sprintf("_g_random_local%d", len(l.locals))
					fmt.Fprintf(&body, "let %s = %s;\n", name, v.code)
					v.code = name
					v.borrowed = v.kind == randomSource || v.kind == randomRand
				}
				l.locals[o] = v
			case *ast.ExprStmt:
				if !l.print(e, n, &body) {
					return
				}
			default:
				return
			}
		}
		// Leave the preexisting nested New(NewPCG(...)) lowering and its
		// already qualified generated output alone.
		if !l.global && !l.staged {
			return
		}
		if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", nativeRandomFeature+" requires pinned Go1.26.3 Linux amd64-v1 without another profile or stdlib audit")
		}
		c.recordNativeRandom(l.global, l.seeded)
		plan.global, plan.seeded, plan.floating = l.global, l.seeded, l.floating
		plan.body = "pub fn g_main() {\n#[cfg(not(all(target_os=\"linux\",target_arch=\"x86_64\")))]\ncompile_error!(\"closed rand/v2 command requires Linux x86_64\");\n" + body.String() + "}\n"
		c.nativeRandom = plan
	}
}

func (c *Compiler) recordNativeRandom(global, seeded bool) {
	cmd := c.literalNumericDriver("env", "GOROOT")
	out, err := cmd.Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("random-profile", "cannot locate the stock Go root")
	}
	pins := map[string]string{
		"fmt/print.go":         "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"math/rand/v2/rand.go": "a0b0f516652e66ee56de089ec01457f5f786e0463cd08b2453eb025cd6ad6f58",
		"math/rand/v2/pcg.go":  "6ebd291420193e3d127c3c5bc46e7b3ee99eb5db6c3729e3ac9786c912a0ffa5",
	}
	for _, path := range []string{"fmt/print.go", "math/rand/v2/rand.go", "math/rand/v2/pcg.go"} {
		data, err := os.ReadFile(filepath.Join(root, "src", path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != pins[path] {
			fail("random-profile", "toolchain source differs: "+path)
		}
	}
	entropy := ""
	if global {
		entropy = "Linux OS entropy; no reproducible sequence"
	}
	data, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Global  string            `json:"global,omitempty"`
		Seeded  bool              `json:"seeded_pcg"`
		Pins    map[string]string `json:"go_source_sha256"`
	}{nativeRandomFeature, entropy, seeded, pins}, "", "  ")
	c.files["go2rust-random-profile.json"] = append(data, '\n')
}

func (c *Compiler) emitNativeRandom(top *strings.Builder) {
	p := c.nativeRandom
	if p == nil {
		return
	}
	top.WriteString("mod go_random;\n")
	runtime := nativeRandomOutput
	if p.global {
		runtime += nativeRandomGlobal
	}
	if p.floating {
		runtime += nativeRandomFloat
	}
	c.files["src/go_random.rs"] = []byte(runtime)
	if p.floating {
		c.usesFloat, c.floatProduction, c.usesGoShortestFloat = true, true, true
	}
	c.usedPCG = c.usedPCG || p.seeded
}

const nativeRandomOutput = `
pub(crate) fn write_stdout(bytes: &[u8]) {
    use std::io::Write as _;
    // Same writable-stdio scope as the other native fmt adapters.
    let mut dst = std::io::stdout().lock();
    let _ = dst.write_all(bytes);
    let _ = dst.flush();
}
`

const nativeRandomFloat = `
pub(crate) fn word_float(word: u64) -> f64 {
    ((word & ((1u64 << 53) - 1)) as f64) / ((1u64 << 53) as f64)
}
`

const nativeRandomGlobal = nativeRandomGlobalPrefix + `    // Only the closed ordinary main may access the sampler. Use
` + nativeRandomGlobalSuffix

const nativeRandomGlobalPrefix = `
use std::cell::RefCell;
use std::fs::File;
use std::io::Read as _;

thread_local! {
`

const nativeRandomGlobalSuffix = `    // existing Linux entropy, never a fixed seed or a clock as entropy.
    static ENTROPY: RefCell<Option<File>> = const { RefCell::new(None) };
}

pub(crate) fn global_word() -> u64 {
    ENTROPY.with(|slot| {
        let mut slot = slot.borrow_mut();
        let fd = slot.get_or_insert_with(|| File::open("/dev/urandom").expect("Linux OS entropy unavailable"));
        let mut raw = [0u8; 8];
        fd.read_exact(&mut raw).expect("Linux OS entropy read failed");
        u64::from_ne_bytes(raw)
    })
}

pub(crate) fn global_intn(n: i64) -> i64 {
    debug_assert!(n > 0);
    let n = n as u64;
    if n.is_power_of_two() {
        return (global_word() & (n - 1)) as i64;
    }
    // Accept complete groups of n values; do not reduce the biased tail.
    let threshold = n.wrapping_neg() % n;
    loop {
        let word = global_word();
        if word >= threshold {
            return (word % n) as i64;
        }
    }
}
`
