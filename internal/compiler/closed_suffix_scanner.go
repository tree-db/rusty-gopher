package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// The optimization changes only the storage used by already-supported
// immutable string operations. Keep it off unless every string slice in the
// selected, one-package graph belongs to a checked suffix scan. Rejecting a
// candidate here must never reject otherwise valid source.
type suffixScanProof struct {
	c     *Compiler
	p     *Package
	files map[*ast.File]map[ast.Node]ast.Node
	views map[*ast.SliceExpr]bool
	slots map[*types.Var]bool
}

func suffixExactString(t types.Type) bool { return types.Identical(t, types.Typ[types.String]) }

func (s *suffixScanProof) ref(x ast.Expr) *types.Var {
	if x == nil {
		return nil
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := s.p.Info.Uses[id].(*types.Var)
	return v
}

func (s *suffixScanProof) def(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	v, _ := s.p.Info.Defs[id].(*types.Var)
	return v
}

func (s *suffixScanProof) bound(x ast.Expr) bool {
	if x == nil || !types.Identical(types.Default(s.p.Info.TypeOf(x)), types.Typ[types.Int]) {
		return false
	}
	if n := s.p.Info.Types[x].Value; n != nil {
		return n.Kind() == constant.Int && constant.Sign(n) >= 0
	}
	return localUnder(s.ref(x), s.p.Type)
}

func localUnder(v *types.Var, p *types.Package) bool {
	return v != nil && v.Pkg() == p && v.Parent() != p.Scope()
}

func (s *suffixScanProof) packageFunc(x ast.Expr) *types.Func {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	f, _ := s.p.Info.Uses[id].(*types.Func)
	if f == nil || f.Pkg() != s.p.Type || f.Parent() != s.p.Type.Scope() || f.Exported() {
		return nil
	}
	return f
}

func (s *suffixScanProof) knownMap(x ast.Expr) bool {
	return s.c.staticStringInt64Maps[s.ref(x)]
}

func suffixUncaptured(n ast.Node, up map[ast.Node]ast.Node) bool {
	for n != nil {
		switch n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
		n = up[n]
	}
	return true
}

func suffixInLoop(n ast.Node, up map[ast.Node]ast.Node) bool {
	for n != nil {
		if _, ok := n.(*ast.ForStmt); ok {
			return true
		}
		n = up[n]
	}
	return false
}

func (s *suffixScanProof) stringConst(x ast.Expr, nonempty bool) bool {
	v := s.p.Info.Types[x].Value
	return v != nil && v.Kind() == constant.String && (!nonempty || constant.StringVal(v) != "")
}

func (s *suffixScanProof) basicRead(x ast.Expr, up map[ast.Node]ast.Node) bool {
	switch n := up[x].(type) {
	case *ast.IndexExpr:
		return n.X == x && suffixExactString(s.p.Info.TypeOf(n.X))
	case *ast.BinaryExpr:
		if n.Op != token.EQL && n.Op != token.NEQ {
			return false
		}
		if n.X == x {
			return s.stringConst(n.Y, false)
		}
		return n.Y == x && s.stringConst(n.X, false)
	case *ast.CallExpr:
		id, ok := n.Fun.(*ast.Ident)
		return ok && s.p.Info.Uses[id] == types.Universe.Lookup("len") &&
			!n.Ellipsis.IsValid() && len(n.Args) == 1 && n.Args[0] == x
	}
	return false
}

// The sole nonlocal prefix consumer is a map lookup or an exact helper
// making owned text from a nonempty constant prefix plus the bytes.
// Neither can retain the slice as a substring. Plain diagnostics that
// cannot be certified simply keep the prior compiler mode.
func (s *suffixScanProof) quoteRead(x ast.Expr, up map[ast.Node]ast.Node) bool {
	n, ok := up[x].(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 1 || n.Args[0] != x {
		return false
	}
	fn := s.packageFunc(n.Fun)
	if fn == nil {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!suffixExactString(sig.Params().At(0).Type()) || !suffixExactString(sig.Results().At(0).Type()) {
		return false
	}
	e := Emitter{c: s.c, p: s.p}
	d := e.localBody(fn)
	if d == nil || len(d.Body.List) != 1 {
		return false
	}
	ret, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	x = ret.Results[0]
	for i := 0; i < 2; i++ {
		plus, ok := ast.Unparen(x).(*ast.BinaryExpr)
		if !ok || plus.Op != token.ADD {
			return false
		}
		if s.ref(plus.Y) == sig.Params().At(0) {
			return s.stringConst(plus.X, true)
		}
		if !s.stringConst(plus.Y, false) {
			return false
		}
		x = plus.X
	}
	return false
}

func (s *suffixScanProof) tupleHelper(fn *types.Func) (int, bool) {
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		!suffixExactString(sig.Params().At(0).Type()) || sig.Results().Len() < 2 {
		return 0, false
	}
	param := sig.Params().At(0)
	at := -1
	for i := 0; i < sig.Results().Len(); i++ {
		v := sig.Results().At(i)
		if !suffixExactString(v.Type()) {
			if !genericScalar(v.Type()) && !goError(v.Type()) {
				return 0, false
			}
			continue
		}
		if at >= 0 {
			return 0, false
		}
		at = i
	}
	e := Emitter{c: s.c, p: s.p}
	d := e.localBody(fn)
	if at < 0 || d == nil {
		return 0, false
	}
	up := parentNodes(d.Body)
	good, viewed := true, false
	localViews := map[*ast.SliceExpr]bool{}
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if !good {
			return false
		}
		if ret, ok := n.(*ast.ReturnStmt); ok {
			if len(ret.Results) != sig.Results().Len() || !suffixUncaptured(ret, up) {
				good = false
				return false
			}
			x := ret.Results[at]
			if s.stringConst(x, false) {
				return true
			}
			sl, ok := ast.Unparen(x).(*ast.SliceExpr)
			if !ok || sl.Slice3 || sl.High != nil || !s.bound(sl.Low) || s.ref(sl.X) != param {
				good = false
				return false
			}
			localViews[sl], viewed = true, true
		}
		if id, ok := n.(*ast.Ident); ok {
			if s.p.Info.Uses[id] == sig.Results().At(at) {
				good = false // explicit returns only, no use of the named result slot
				return false
			}
			if s.p.Info.Uses[id] != param {
				return true
			}
			x := fixtureOuter(id, up)
			if sl, ok := up[x].(*ast.SliceExpr); ok && sl.X == x && localViews[sl] {
				return true
			}
			good = suffixUncaptured(x, up) && s.basicRead(x, up)
		}
		return good
	})
	if good && viewed {
		for sl := range localViews {
			s.views[sl] = true
		}
		s.slots[param] = true
	}
	return at, good && viewed
}

func (s *suffixScanProof) root(d *ast.FuncDecl) bool {
	if d.Body == nil || d.Recv != nil || d.Type.TypeParams != nil {
		return false
	}
	f, ok := s.p.Info.Defs[d.Name].(*types.Func)
	if !ok {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || !suffixExactString(sig.Params().At(0).Type()) || sig.Results().Len() == 0 {
		return false
	}
	for i := 0; i < sig.Results().Len(); i++ {
		t := sig.Results().At(i).Type()
		if suffixExactString(t) || !genericScalar(t) && !goError(t) && stockDurationType(t) == nil {
			return false
		}
	}
	slot := sig.Params().At(0)
	up := parentNodes(d.Body)
	writes := map[*ast.AssignStmt]bool{}
	calls := map[*ast.CallExpr]bool{}
	helpers := map[*types.Func]int{}
	lookupKeys := map[*types.Var]bool{}
	loopAdvance := false
	var wholeCopy *ast.AssignStmt
	if len(d.Body.List) != 0 {
		if a, ok := d.Body.List[0].(*ast.AssignStmt); ok && a.Tok == token.DEFINE &&
			len(a.Lhs) == 1 && len(a.Rhs) == 1 && localUnder(s.def(a.Lhs[0]), s.p.Type) && s.ref(a.Rhs[0]) == slot {
			wholeCopy = a // independent whole-input value, before any advance
		}
	}
	ast.Inspect(d.Body, func(node ast.Node) bool {
		a, ok := node.(*ast.AssignStmt)
		if !ok || len(a.Rhs) != 1 || !suffixUncaptured(a, up) {
			return true
		}
		switch rhs := ast.Unparen(a.Rhs[0]).(type) {
		case *ast.SliceExpr:
			if len(a.Lhs) != 1 || rhs.Slice3 || s.ref(rhs.X) != slot {
				return true
			}
			if a.Tok == token.ASSIGN && s.ref(a.Lhs[0]) == slot && rhs.High == nil && s.bound(rhs.Low) {
				writes[a], s.views[rhs] = true, true
				loopAdvance = loopAdvance || suffixInLoop(a, up)
			}
			if a.Tok == token.DEFINE && rhs.Low == nil && s.bound(rhs.High) && suffixInLoop(a, up) {
				if v := s.def(a.Lhs[0]); localUnder(v, s.p.Type) && suffixExactString(v.Type()) {
					lookupKeys[v], s.views[rhs] = true, true
				}
			}
		case *ast.CallExpr:
			if a.Tok != token.ASSIGN || len(a.Lhs) < 2 || rhs.Ellipsis.IsValid() || len(rhs.Args) != 1 || s.ref(rhs.Args[0]) != slot {
				return true
			}
			fn := s.packageFunc(rhs.Fun)
			if fn == nil || len(a.Lhs) != fn.Type().(*types.Signature).Results().Len() {
				return true
			}
			i, seen := helpers[fn]
			if !seen {
				j, ok := s.tupleHelper(fn)
				if !ok {
					return true
				}
				i = j
			}
			if s.ref(a.Lhs[i]) == slot {
				helpers[fn], writes[a], calls[rhs] = i, true, true
			}
		}
		return true
	})
	if !loopAdvance || len(helpers) == 0 || len(lookupKeys) == 0 {
		return false
	}
	foundLookup, ok := false, true
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		id, isID := n.(*ast.Ident)
		if !isID {
			return true
		}
		v, _ := s.p.Info.Uses[id].(*types.Var)
		if v != slot && !lookupKeys[v] {
			return true
		}
		x := fixtureOuter(id, up)
		if !suffixUncaptured(x, up) {
			ok = false
			return false
		}
		if lookupKeys[v] {
			if ix, yes := up[x].(*ast.IndexExpr); yes && ix.Index == x && s.knownMap(ix.X) {
				foundLookup = true
				return true
			}
			ok = s.quoteRead(x, up)
			return ok
		}
		switch n := up[x].(type) {
		case *ast.SliceExpr:
			ok = n.X == x && s.views[n]
		case *ast.AssignStmt:
			ok = n == wholeCopy || writes[n]
		case *ast.CallExpr:
			ok = calls[n] || s.basicRead(x, up)
		default:
			ok = s.basicRead(x, up)
		}
		return ok
	})
	if !ok || !foundLookup {
		return false
	}
	// No alternate caller or value escape for a helper returning a view.
	// No out-of-component substring can silently acquire new retention.
	for _, f := range s.p.Files {
		up := s.files[f]
		ast.Inspect(f, func(n ast.Node) bool {
			if !ok {
				return false
			}
			switch n := n.(type) {
			case *ast.Ident:
				if fn, yes := s.p.Info.Uses[n].(*types.Func); yes {
					if _, tracked := helpers[fn]; tracked {
						x := fixtureOuter(n, up)
						call, _ := up[x].(*ast.CallExpr)
						ok = call != nil && call.Fun == x && calls[call]
					}
				}
			case *ast.SliceExpr:
				if goStr(s.p.Info.TypeOf(n.X)) {
					ok = s.views[n]
				}
			}
			return ok
		})
		if !ok {
			return false
		}
	}
	s.slots[slot] = true
	return true
}

func (c *Compiler) collectClosedSuffixScanner() {
	if len(c.pkgs) != 1 || len(c.staticStringInt64Maps) == 0 || len(c.stringSplitSeqSites) != 0 {
		return
	}
	for _, p := range c.pkgs {
		files := map[*ast.File]map[ast.Node]ast.Node{}
		for _, f := range p.Files {
			for _, im := range f.Imports {
				path, err := strconv.Unquote(im.Path.Value)
				if err != nil {
					return
				}
				// A stdlib adapter can return a substring without any source
				// SliceExpr (for example strings.SplitSeq). Do not infer
				// closed retention for libraries outside this small set.
				switch path {
				case "errors", "fmt", "testing", "time":
				default:
					return
				}
			}
			for _, g := range f.Comments {
				for _, line := range g.List {
					if strings.HasPrefix(line.Text, "//go:linkname") {
						return
					}
				}
			}
			files[f] = parentNodes(f)
		}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, node := range f.Decls {
				if d, ok := node.(*ast.FuncDecl); ok {
					s := &suffixScanProof{c, p, files, map[*ast.SliceExpr]bool{}, map[*types.Var]bool{}}
					if s.root(d) {
						c.closedSuffixScanSlots = s.slots
						return
					}
				}
			}
		}
	}
}

// Only a typed owned local and a constant sibling can elide the receiver
// clone. The original emission must confirm that no slot or alias view
// lowering has changed the local's representation.
func (e Emitter) suffixScanBorrow(x ast.Expr, old string) (string, bool) {
	if !e.production() || e.genericName != "" {
		return "", false
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return "", false
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	if !e.c.closedSuffixScanSlots[v] || e.slots[v] || e.arraySlots[v] {
		return "", false
	}
	host := e.object(v, id.Name)
	return host, old == "("+host+").clone()"
}

// Shared Str normally derives Debug for its backing and both offsets.
// In a graph made shared solely by this scanner, retain the old Debug
// contract: print just the visible bytes as the one Str tuple field.
// Existing test record diagnostics must not expose any hidden prefix.
func (c *Compiler) preserveLegacyScannerStringDebug() {
	const path = "src/go_string.rs"
	const derived = "#[derive(Clone, Debug, Default)]\npub struct Str(Rc<Vec<u8>>, usize, usize);"
	const visible = "#[derive(Clone, Default)]\npub struct Str(Rc<Vec<u8>>, usize, usize);" + `
impl std::fmt::Debug for Str {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_tuple("Str").field(&self.bytes()).finish()
    }
}
`
	body := string(c.files[path])
	if strings.Count(body, derived) != 1 {
		fail("codegen", "unexpected shared scanner string runtime shape")
	}
	c.files[path] = []byte(strings.Replace(body, derived, visible, 1))
}
