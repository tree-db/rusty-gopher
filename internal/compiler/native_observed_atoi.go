package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// The numeric error is observed only by a nil guard and as the exact
// typed cause of a standard fmt.Errorf. Keep that cause with its nominal
// identity; the older nil-only Atoi adapter remains byte-for-byte intact.
type nativeObservedAtoiSite struct {
	pkg  *Package
	call *ast.CallExpr
	fn   *types.Func
	wrap *ast.CallExpr
	err  *types.Var
}

type preparedNativeObservedAtoi struct {
	compiler *Compiler
	root     string
	sites    map[*ast.CallExpr]*nativeObservedAtoiSite
}

func proveNativeObservedAtoi(c *Compiler, p *Package, d *ast.FuncDecl, n *ast.CallExpr, f *types.Func) *nativeObservedAtoiSite {
	if c == nil || p == nil || p.Info == nil || d == nil || d.Body == nil || n == nil || f == nil ||
		c.standardImportedFunc(p, n) != f || n.Ellipsis.IsValid() || len(n.Args) != 1 ||
		!exactLiteralNumericalSignature(f, "strconv", "Atoi", []types.BasicKind{types.String}, types.Int, true) {
		return nil
	}
	parents := parentNodes(d.Body)
	node := fixtureOuter(n, parents)
	assign, _ := parents[node].(*ast.AssignStmt)
	if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 ||
		len(assign.Rhs) != 1 || assign.Rhs[0] != node {
		return nil
	}
	number, er := nativeInputDef(p, assign.Lhs[0]), nativeInputDef(p, assign.Lhs[1])
	if number == nil || er == nil || er.Name() == "_" || !goError(er.Type()) {
		return nil
	}
	block, _ := parents[assign].(*ast.BlockStmt)
	if block == nil {
		return nil
	}
	i := slices.Index(block.List, ast.Stmt(assign))
	if i < 0 || i+1 >= len(block.List) {
		return nil
	}
	guard, _ := block.List[i+1].(*ast.IfStmt)
	if guard == nil || guard.Init != nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	check, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if check == nil || check.Op != token.NEQ || !p.Info.Types[check.Y].IsNil() {
		return nil
	}
	nilUse := nativeInputIdent(check.X)
	if nilUse == nil || p.Info.Uses[nilUse] != er {
		return nil
	}
	ret, _ := guard.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) == 0 {
		return nil
	}
	wrapped, _ := ast.Unparen(ret.Results[len(ret.Results)-1]).(*ast.CallExpr)
	e := Emitter{c: c, p: p}
	if wrapped == nil || len(wrapped.Args) < 2 || e.exactWrappedErrorOp(wrapped) != wrapFormat {
		return nil
	}
	// The final operand is the exact error, and this constant format
	// has precisely one unescaped, unindexed use of %w. The ordinary
	// formatter still decides whether the rest of the format is supported.
	wrapUse := nativeInputIdent(wrapped.Args[len(wrapped.Args)-1])
	if wrapUse == nil || p.Info.Uses[wrapUse] != er {
		return nil
	}
	tv := p.Info.Types[wrapped.Args[0]].Value
	if tv == nil || tv.Kind() != constant.String {
		return nil
	}
	format := constant.StringVal(tv)
	var args int
	for j := 0; j < len(format); j++ {
		if format[j] != '%' {
			continue
		}
		j++
		if j == len(format) {
			return nil
		}
		switch format[j] {
		case '%':
		case 's':
			args++
			if args >= len(wrapped.Args)-1 || p.Info.TypeOf(wrapped.Args[args]) != types.Typ[types.String] {
				return nil
			}
		case 'w':
			args++
			if j != len(format)-1 || args != len(wrapped.Args)-1 {
				return nil
			}
		default:
			return nil
		}
	}
	if args != len(wrapped.Args)-1 || !strings.HasSuffix(format, "%w") {
		return nil
	}
	for use, obj := range p.Info.Uses {
		if obj == er && use != nilUse && use != wrapUse {
			return nil
		}
	}
	return &nativeObservedAtoiSite{pkg: p, call: n, fn: f, wrap: wrapped, err: er}
}

func (c *Compiler) prepareNativeObservedAtoi(order []*Package) *preparedNativeObservedAtoi {
	if c == nil || c.closedPackageInit != nil || c.heapProfileName != heapMode ||
		c.heapClasses == "" || !c.standardLiteralStrconv || !c.standardFmtErrors || !c.literalNumericProfile() {
		return nil
	}
	q := &preparedNativeObservedAtoi{compiler: c, root: c.heapGoRoot, sites: map[*ast.CallExpr]*nativeObservedAtoiSite{}}
	for _, p := range order {
		if p == nil || p.ForTest != "" || p.Info == nil || c.testOnly[p.ImportPath] || c.pkgs[p.ImportPath] != p {
			return nil
		}
		if c.ownsWholeExternalLiteralStartup(p) {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				d, _ := raw.(*ast.FuncDecl)
				if d == nil || d.Body == nil {
					continue
				}
				ast.Inspect(d.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					call, _ := node.(*ast.CallExpr)
					if call != nil {
						f := c.standardImportedFunc(p, call)
						if s := proveNativeObservedAtoi(c, p, d, call, f); s != nil {
							q.sites[call] = s
						}
					}
					return true
				})
			}
		}
	}
	if len(q.sites) == 0 {
		return nil
	}
	return q
}

func (q *preparedNativeObservedAtoi) owns(c *Compiler, p *Package, call *ast.CallExpr, fn *types.Func) bool {
	if q == nil || c == nil || q.compiler != c || c.heapGoRoot != q.root ||
		c.heapProfileName != heapMode || !c.standardLiteralStrconv || !c.standardFmtErrors {
		return false
	}
	s := q.sites[call]
	return s != nil && s.pkg == p && s.call == call && s.fn == fn && s.wrap != nil && s.err != nil
}

func (e Emitter) emitNativeObservedAtoiCall(n *ast.CallExpr) string {
	q := e.c.nativeObservedAtoi
	if q == nil || q.sites[n] == nil || !e.production() || e.genericName != "" {
		return ""
	}
	if e.c.closedPackageInit == nil || !e.c.wrappedErrorOrder || !e.c.usesErrorValues() ||
		!q.owns(e.c, e.p, n, e.c.standardImportedFunc(e.p, n)) {
		e.reject(n, "checked Atoi requires the original wrapped tagged error owner")
	}
	e.c.usesNativeObservedAtoi, e.c.usesDynamicDecimalAtoi = true, true
	return "crate::go_atoi::parse_observed(" + e.eval(n.Args[0], types.Typ[types.String]) + ")"
}

func nativeAtoiTaggedRuntime(rust string) string {
	for _, x := range []struct{ old, new string }{
		{"Text(Rc<Str>),", "Text(Rc<Str>),\n    Atoi(Rc<AtoiNumError>),"},
		{"Self::Text(s) => s.as_ref().clone(),", "Self::Text(s) => s.as_ref().clone(),\n            Self::Atoi(s) => s.text.clone(),"},
		{"Self::Text(_)", "Self::Atoi(_) | Self::Text(_)"},
		{"(Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),", "(Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),\n            (Self::Atoi(l), Self::Atoi(r)) => Rc::ptr_eq(l, r),"},
		{"Some(Value::Wrapped(w)) => w.cause.clone(),", "Some(Value::Wrapped(w)) => w.cause.clone(),\n        Some(Value::Atoi(e)) => e.cause.clone(),"},
		{"Value::Wrapped(w) => err = &w.cause,", "Value::Wrapped(w) => err = &w.cause,\n            Value::Atoi(e) => err = &e.cause,"},
	} {
		if !strings.Contains(rust, x.old) {
			fail("observed-native-atoi", "tagged error ABI has lost a required constructor or cause match")
		}
		rust = strings.ReplaceAll(rust, x.old, x.new)
	}
	return rust + nativeAtoiTagRust
}

const nativeAtoiTagRust = `
#[derive(Clone, Debug)]
pub struct AtoiNumError {
    // Same Go pointer value for all clones of this error interface.
    pub(crate) num: Str,
    cause: GoError,
    text: Str,
}

thread_local! {
    static ATOI_SYNTAX: Rc<Str> = Rc::new(Str::new(b"invalid syntax"));
    static ATOI_RANGE: Rc<Str> = Rc::new(Str::new(b"value out of range"));
}

pub(crate) fn new_atoi_error(num: Str, text: Str) -> Value {
    let cause = if text.bytes().ends_with(b": invalid syntax") {
        ATOI_SYNTAX.with(Clone::clone)
    } else if text.bytes().ends_with(b": value out of range") {
        ATOI_RANGE.with(Clone::clone)
    } else {
        unreachable!("classic Go Atoi parser returned an unclassified result")
    };
    Value::Atoi(Rc::new(AtoiNumError { num, cause: Some(Value::Text(cause)), text }))
}
`

const nativeAtoiObservedRust = `
pub(crate) fn parse_observed(src: Str) -> (i64, crate::go_error::GoError) {
    let (n, error) = parse(src.clone());
    (n, error.map(|text| crate::go_error::new_atoi_error(src, text)))
}
`
