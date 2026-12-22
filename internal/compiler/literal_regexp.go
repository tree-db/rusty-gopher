package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"
)

const literalRegexpFeature = "pinned constant regexp"
const (
	maxRegexpPattern = 256
	maxRegexpGroups  = 16
	maxRegexpInput   = 2048
	maxRegexpRows    = 512
	maxRegexpCells   = 8192
)

type regexLiteral struct {
	value      string
	slice      bool
	tuple      bool
	runeDelete []rune
}
type regexBinding struct {
	pattern        string
	v              *types.Var
	newDeclaration bool
}
type literalRegexpPlan struct {
	bindings map[*ast.AssignStmt]regexBinding
	values   map[*ast.CallExpr]regexLiteral
	prints   map[*ast.ExprStmt]map[*ast.Ident]*types.Var
}

func (c *Compiler) literalRegexpGraph() bool { return c.literalRegexp != nil }
func (c *Compiler) exactRegexpPrintOperand(x ast.Expr) bool {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || !c.literalRegexpGraph() {
		return false
	}
	_, ok = c.literalRegexp.values[n]
	return ok
}

func regexString(p *Package, x ast.Expr, max int) (string, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	s := constant.StringVal(v)
	return s, len(s) <= max
}
func regexLimit(p *Package, x ast.Expr) (int, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Int64Val(v)
	return int(n), ok && n >= -maxRegexpRows && n <= maxRegexpRows
}
func regexBytes(t types.Type) bool {
	return goBytes(types.Unalias(t))
}
func regexByteLiteral(p *Package, x ast.Expr) ([]byte, bool) {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(n.Args) != 1 || n.Ellipsis.IsValid() || !p.Info.Types[n.Fun].IsType() || !regexBytes(p.Info.TypeOf(n)) {
		return nil, false
	}
	s, ok := regexString(p, n.Args[0], maxRegexpInput)
	return []byte(s), ok
}
func (c *Compiler) exactRegexFunc(p *Package, n *ast.CallExpr, name string) bool {
	f := c.standardImportedFunc(p, n)
	return f != nil && f.Pkg().Path() == "regexp" && f.Name() == name &&
		f.Pkg().Scope().Lookup(name) == f && !n.Ellipsis.IsValid()
}
func exactRegexType(t types.Type) bool {
	pt, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	n, ok := pt.Elem().(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "regexp" &&
		n.Obj().Pkg().Scope().Lookup("Regexp") == n.Obj()
}
func exactRegexCallback(p *Package, x ast.Expr) bool {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || s.Sel.Name != "ToUpper" || p.Info.Selections[s] != nil {
		return false
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return false
	}
	pkg, ok := p.Info.ObjectOf(id).(*types.PkgName)
	f, ok2 := p.Info.ObjectOf(s.Sel).(*types.Func)
	if !ok || !ok2 || pkg.Imported().Path() != "bytes" || f.Pkg() != pkg.Imported() || f.Pkg().Scope().Lookup("ToUpper") != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		regexBytes(sig.Params().At(0).Type()) && regexBytes(sig.Results().At(0).Type())
}

func rxRust(s string) string {
	return "crate::go_string::Str::new(" + rustByteLiteral(s) + ")"
}

const (
	rxIntElement    = "i64"
	rxStringElement = "crate::go_string::Str"
	rxRowElement    = "crate::go_slice::Slice<i64>"
	rxByteElement   = "u8"
)

func rxSlice(element string, wasNil bool, values []string) regexLiteral {
	// Even a result observed only through len or a nil comparison must
	// retain its exact Go element type; Rust cannot infer it from either.
	slice := "crate::go_slice::Slice::<" + element + ">"
	if wasNil {
		return regexLiteral{value: slice + "::default()", slice: true}
	}
	return regexLiteral{value: slice + "::literal(vec![" + strings.Join(values, ", ") + "])", slice: true}
}
func rxInts(v []int) regexLiteral {
	args := make([]string, len(v))
	for i, n := range v {
		args[i] = fmt.Sprintf("(%di64)", n)
	}
	return rxSlice(rxIntElement, v == nil, args)
}
func rxStrings(v []string) (regexLiteral, bool) {
	if len(v) > maxRegexpRows {
		return regexLiteral{}, false
	}
	args := make([]string, len(v))
	bytes := 0
	for i, s := range v {
		bytes += len(s)
		if bytes > maxRegexpCells {
			return regexLiteral{}, false
		}
		args[i] = rxRust(s)
	}
	return rxSlice(rxStringElement, v == nil, args), true
}
func rxRagged(v [][]int) (regexLiteral, bool) {
	if len(v) > maxRegexpRows {
		return regexLiteral{}, false
	}
	args := make([]string, len(v))
	cells := 0
	for i, row := range v {
		cells += len(row)
		if cells > maxRegexpCells {
			return regexLiteral{}, false
		}
		args[i] = rxInts(row).value
	}
	return rxSlice(rxRowElement, v == nil, args), true
}

func rxExactMethod(p *Package, call *ast.CallExpr) (*ast.Ident, string) {
	s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil, ""
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !exactRegexType(m.Recv()) ||
		m.Obj().Pkg() != types.Unalias(m.Recv()).(*types.Pointer).Elem().(*types.Named).Obj().Pkg() {
		return nil, ""
	}
	r, _ := ast.Unparen(s.X).(*ast.Ident)
	return r, m.Obj().Name()
}

type rxByteState struct {
	data []byte
	v    *types.Var
}

func (e Emitter) evaluateRegexMethod(re *regexp.Regexp, n *ast.CallExpr, op string, data map[*types.Var]rxByteState, allowed map[*ast.Ident]bool) (regexLiteral, bool) {
	o := regexLiteral{}
	if len(n.Args) < 1 || len(n.Args) > 2 {
		return o, false
	}
	if op == "Match" || op == "ReplaceAllFunc" {
		b, ok := regexByteLiteral(e.p, n.Args[0])
		if id, yes := ast.Unparen(n.Args[0]).(*ast.Ident); !ok && yes {
			v, _ := e.p.Info.ObjectOf(id).(*types.Var)
			if d, exact := data[v]; exact {
				b, ok, allowed[id] = d.data, true, true
			}
		}
		if !ok {
			return o, false
		}
		if op == "Match" && len(n.Args) == 1 {
			return regexLiteral{value: strconv.FormatBool(re.Match(b))}, true
		}
		if op != "ReplaceAllFunc" || len(n.Args) != 2 || e.c.pkgs["bytes"] != nil || !exactRegexCallback(e.p, n.Args[1]) {
			return o, false
		}
		out := re.ReplaceAllFunc(b, bytes.ToUpper)
		if len(out) > maxRegexpCells {
			return o, false
		}
		parts := make([]string, len(out))
		for i, b := range out {
			parts[i] = fmt.Sprintf("%du8", b)
		}
		return rxSlice(rxByteElement, out == nil, parts), true
	}
	s, ok := regexString(e.p, n.Args[0], maxRegexpInput)
	if !ok {
		return o, false
	}
	if len(n.Args) == 1 {
		switch op {
		case "MatchString":
			return regexLiteral{value: strconv.FormatBool(re.MatchString(s))}, true
		case "FindString":
			return regexLiteral{value: rxRust(re.FindString(s))}, true
		case "FindStringIndex":
			return rxInts(re.FindStringIndex(s)), true
		case "FindStringSubmatch":
			return rxStrings(re.FindStringSubmatch(s))
		case "FindStringSubmatchIndex":
			return rxInts(re.FindStringSubmatchIndex(s)), true
		}
	}
	if len(n.Args) == 2 {
		switch op {
		case "FindAllString", "FindAllStringSubmatchIndex":
			limit, ok := regexLimit(e.p, n.Args[1])
			if !ok {
				return o, false
			}
			if op == "FindAllString" {
				return rxStrings(re.FindAllString(s, limit))
			}
			return rxRagged(re.FindAllStringSubmatchIndex(s, limit))
		case "ReplaceAllString":
			repl, ok := regexString(e.p, n.Args[1], maxRegexpInput)
			// Conservative bound before Go executes the substitution.
			if !ok || len(repl)*(len(s)+1) > maxRegexpCells {
				return o, false
			}
			out := re.ReplaceAllString(s, repl)
			if len(out) <= maxRegexpCells {
				return regexLiteral{value: rxRust(out)}, true
			}
		}
	}
	return o, false
}

func rxOwner(p *Package, expr ast.Expr) (*types.Var, *ast.Ident) {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, id
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	return v, id
}

func (e Emitter) acceptRegexSliceUse(x ast.Expr, parents map[ast.Node]ast.Node) bool {
	for p, ok := parents[x].(*ast.ParenExpr); ok; p, ok = parents[x].(*ast.ParenExpr) {
		x = p
	}
	switch outer := parents[x].(type) {
	case *ast.CallExpr:
		if len(outer.Args) == 1 && outer.Args[0] == x && !outer.Ellipsis.IsValid() {
			if e.p.Info.Types[outer.Fun].IsType() && goStr(e.p.Info.TypeOf(outer)) && regexBytes(e.p.Info.TypeOf(x)) {
				return true
			}
			id, ok := ast.Unparen(outer.Fun).(*ast.Ident)
			if ok && e.p.Info.ObjectOf(id) == types.Universe.Lookup("len") {
				return true
			}
		}
		if _, stmt := parents[outer].(*ast.ExprStmt); !stmt ||
			!plainPrintlnIdentity(e.c.standardImportedFunc(e.p, outer)) || !e.plainSlicePrintSite(outer) {
			return false
		}
		for _, a := range outer.Args {
			if a == x {
				return true
			}
		}
	case *ast.BinaryExpr:
		return (outer.Op == token.EQL || outer.Op == token.NEQ) &&
			(outer.X == x && e.nilLiteral(outer.Y) || outer.Y == x && e.nilLiteral(outer.X))
	case *ast.ExprStmt:
		_, isCall := ast.Unparen(x).(*ast.CallExpr)
		return isCall
	}
	return false
}

func (c *Compiler) collectLiteralRegexpCalls() {
	if !c.stockLiteralRegexp || c.pkgs["regexp"] != nil {
		return
	}
	plan := &literalRegexpPlan{map[*ast.AssignStmt]regexBinding{}, map[*ast.CallExpr]regexLiteral{}, map[*ast.ExprStmt]map[*ast.Ident]*types.Var{}}
	var first token.Pos
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if ok && f.Recv == nil && f.Body != nil && f.Type.TypeParams == nil && f.Name.Name != "init" {
					e := Emitter{c: c, p: p}
					if at := e.collectRegexFunction(f, plan); at.IsValid() && (!first.IsValid() || at < first) {
						first = at
					}
				}
			}
		}
	}
	if first.IsValid() {
		if !c.literalNumericProfile() {
			c.bad(first, "unsupported", literalRegexpFeature+" requires exact Go1.26.3 Linux amd64-v1 compiler and target")
		}
		c.literalRegexp = plan
	}
}

func (e Emitter) collectRegexFunction(f *ast.FuncDecl, plan *literalRegexpPlan) token.Pos {
	p := e.p
	parents := map[ast.Node]ast.Node{}
	stack := []ast.Node{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	handles := map[*types.Var]*regexp.Regexp{}
	knownBytes := map[*types.Var]rxByteState{}
	usedRefs := map[*ast.Ident]bool{}
	sliceOwners := map[*types.Var]bool{}
	var first token.Pos
	note := func(x ast.Node) {
		if !first.IsValid() || x.Pos() < first {
			first = x.Pos()
		}
	}
	for _, stmt := range f.Body.List {
		a, assign := stmt.(*ast.AssignStmt)
		if assign && len(a.Rhs) == 1 {
			if a.Tok == token.DEFINE && len(a.Lhs) == 1 {
				if v, _ := rxOwner(p, a.Lhs[0]); v != nil {
					if b, ok := regexByteLiteral(p, a.Rhs[0]); ok {
						knownBytes[v] = rxByteState{b, v}
					}
				}
			}
			if call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); ok && len(call.Args) == 1 {
				compile := a.Tok == token.DEFINE && len(a.Lhs) == 2 && e.c.exactRegexFunc(p, call, "Compile")
				must := len(a.Lhs) == 1 && (a.Tok == token.DEFINE || a.Tok == token.ASSIGN) && e.c.exactRegexFunc(p, call, "MustCompile")
				blank := false
				if compile {
					_, id := rxOwner(p, a.Lhs[1])
					blank = id != nil && id.Name == "_"
				}
				if compile && blank || must {
					v, id := rxOwner(p, a.Lhs[0])
					pattern, ok := regexString(p, call.Args[0], maxRegexpPattern)
					fresh := a.Tok == token.DEFINE
					if ok && v != nil && exactRegexType(v.Type()) && (fresh || handles[v] != nil) {
						re, err := regexp.Compile(pattern)
						if err != nil || re.NumSubexp() > maxRegexpGroups {
							e.reject(call, literalRegexpFeature+" requires a successful bounded stock regexp.Compile")
						}
						handles[v] = re
						usedRefs[id] = true
						plan.bindings[a] = regexBinding{pattern, v, fresh}
						note(a)
						continue
					}
				}
			}
		}
		if s, ok := stmt.(*ast.ExprStmt); ok {
			if n, ok := ast.Unparen(s.X).(*ast.CallExpr); ok && !n.Ellipsis.IsValid() &&
				plainPrintlnIdentity(e.c.standardImportedFunc(p, n)) {
				seen := map[*ast.Ident]*types.Var{}
				possible := true
				for _, x := range n.Args {
					v, id := rxOwner(p, x)
					if handles[v] != nil {
						seen[id] = v
					} else {
						val := p.Info.Types[x].Value
						b, basic := types.Unalias(p.Info.TypeOf(x)).(*types.Basic)
						possible = possible && val != nil && basic && b.Kind() != types.Uintptr &&
							b.Info()&(types.IsString|types.IsInteger|types.IsBoolean) != 0
					}
				}
				if possible && len(seen) != 0 {
					plan.prints[s] = seen
					for id := range seen {
						usedRefs[id] = true
					}
					continue
				}
			}
		}
		ast.Inspect(stmt, func(x ast.Node) bool {
			if _, nested := x.(*ast.FuncLit); nested {
				return false
			}
			n, ok := x.(*ast.CallExpr)
			if !ok {
				return true
			}
			if e.c.exactRegexFunc(p, n, "MatchString") && len(n.Args) == 2 {
				pat, a := regexString(p, n.Args[0], maxRegexpPattern)
				s, b := regexString(p, n.Args[1], maxRegexpInput)
				if a && b {
					re, err := regexp.Compile(pat)
					if err != nil || re.NumSubexp() > maxRegexpGroups {
						e.reject(n, literalRegexpFeature+" requires a successful bounded stock regexp.Compile")
					}
					plan.values[n] = regexLiteral{value: strconv.FormatBool(re.MatchString(s)), tuple: true}
					note(n)
				}
				return true
			}
			id, method := rxExactMethod(p, n)
			var v *types.Var
			if id != nil {
				v, _ = p.Info.Uses[id].(*types.Var)
			}
			if re := handles[v]; re != nil {
				result, ok := e.evaluateRegexMethod(re, n, method, knownBytes, usedRefs)
				if !ok {
					result, ok = e.planRegexpRuneClassDelete(stmt, n, re, method)
				}
				if ok {
					if result.slice && !e.acceptRegexSliceUse(n, parents) {
						owner, valid := parents[n].(*ast.AssignStmt)
						if !valid || owner != stmt || owner.Tok != token.DEFINE ||
							len(owner.Rhs) != 1 || len(owner.Lhs) != 1 {
							e.reject(n, literalRegexpFeature+" slice results must remain local with unobservable capacity")
						}
						local, _ := rxOwner(p, owner.Lhs[0])
						if local == nil {
							e.reject(n, literalRegexpFeature+" slice result requires a local binding")
						}
						sliceOwners[local] = true
					}
					plan.values[n] = result
					usedRefs[id] = true
					note(n)
				}
			}
			return true
		})
	}
	if first.IsValid() {
		// Deterministic source order for proof failures. No range over
		// Info.Uses is allowed to pick the published diagnostic location.
		consumedBytes := map[*types.Var]bool{}
		for id := range usedRefs {
			v, _ := p.Info.Uses[id].(*types.Var)
			if _, candidate := knownBytes[v]; candidate {
				consumedBytes[v] = true
			}
		}
		ast.Inspect(f.Body, func(x ast.Node) bool {
			id, ok := x.(*ast.Ident)
			if !ok {
				return true
			}
			v, _ := p.Info.Uses[id].(*types.Var)
			if (handles[v] != nil || consumedBytes[v]) && !usedRefs[id] {
				e.reject(id, literalRegexpFeature+" opaque handle or input escapes its checked static usage")
			}
			if sliceOwners[v] && !e.acceptRegexSliceUse(id, parents) {
				e.reject(id, literalRegexpFeature+" slice results must remain local with unobservable capacity")
			}
			return true
		})
	}
	return first
}

func (e Emitter) emitLiteralRegexCall(n *ast.CallExpr) string {
	if e.c.literalRegexp == nil {
		return ""
	}
	r, ok := e.c.literalRegexp.values[n]
	if !ok {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(n, literalRegexpFeature+" requires ordinary production code")
	}
	if r.runeDelete != nil {
		return e.emitRegexpRuneClassDelete(n, r.runeDelete)
	}
	if r.slice {
		e.c.usesSlice = true
	}
	if r.tuple {
		return "(" + r.value + ", <" + e.errorType() + ">::default())"
	}
	return r.value
}
func (e Emitter) emitLiteralRegexBind(n *ast.AssignStmt) string {
	if e.c.literalRegexp == nil {
		return ""
	}
	b, ok := e.c.literalRegexp.bindings[n]
	if !ok {
		return ""
	}
	bind := ""
	if b.newDeclaration {
		bind = "let mut "
	}
	return bind + e.object(b.v, b.v.Name()) + " = " + rxRust(b.pattern) + ";\n"
}
func (e Emitter) emitLiteralRegexPrint(s *ast.ExprStmt) string {
	if e.c.literalRegexp == nil || e.c.literalRegexp.prints[s] == nil {
		return ""
	}
	a := ast.Unparen(s.X).(*ast.CallExpr)
	pieces := make([]string, len(a.Args))
	for i, x := range a.Args {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v := e.c.literalRegexp.prints[s][id]; v != nil {
				pieces[i] = "(" + e.object(v, v.Name()) + ").clone()"
				continue
			}
		}
		pieces[i] = e.eval(x, nil)
		if !goStr(e.p.Info.TypeOf(x)) {
			pieces[i] = "crate::go_string::display(" + pieces[i] + ")"
		}
	}
	return "crate::go_string::line(&[" + strings.Join(pieces, ", ") + "]);\n"
}
