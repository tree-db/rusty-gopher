package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Scoped admissions can expose a previously unreachable Go trap. Require a
// static bound or a checked direct callee only in those admissions, without
// treating dynamic bounds or Rust's panic status as equivalent.
type scopedExtent struct{ length, capacity int64 }

type scopedRuntimeProof struct {
	e         Emitter
	prefix    string
	follow    bool
	noCopy    bool                 // reachable through a captured-write continuation; aliasing is unproved
	functions map[*types.Func]bool // present=false means the proof is in progress
}

// Keep the command's existing call/order diagnostics authoritative. The
// additional audit runs after emission into memory and before publication.
func (c *Compiler) checkClosedBoolRuntimeOperands() {
	if len(c.closedCommandBools) == 0 {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			e.checkScopedRuntimeOperands(file, "mutable bool commands require ", false)
		}
	}
}

func (e Emitter) checkScopedRuntimeOperands(root ast.Node, prefix string, follow bool) {
	p := scopedRuntimeProof{e: e, prefix: prefix, follow: follow, functions: make(map[*types.Func]bool)}
	p.inspect(root, false)
}

func scopedBound(info *types.Info, x ast.Expr) (int64, bool) {
	if x == nil {
		return 0, false
	}
	v := info.Types[ast.Unparen(x)].Value
	if v == nil {
		return 0, false
	}
	n, ok := constant.Int64Val(constant.ToInt(v))
	return n, ok && n >= 0
}

func scopedMakeExtent(info *types.Info, call *ast.CallExpr) (scopedExtent, bool) {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id == nil || info.Uses[id] != types.Universe.Lookup("make") || len(call.Args) < 2 || len(call.Args) > 3 {
		return scopedExtent{}, false
	}
	t, ok := types.Unalias(info.TypeOf(call)).(*types.Slice)
	if !ok {
		return scopedExtent{}, false
	}
	if _, ok := types.Unalias(t.Elem()).(*types.Basic); !ok {
		return scopedExtent{}, false
	}
	length, ok := scopedBound(info, call.Args[1])
	if !ok {
		return scopedExtent{}, false
	}
	capacity := length
	if len(call.Args) == 3 {
		capacity, ok = scopedBound(info, call.Args[2])
	}
	return scopedExtent{length, capacity}, ok && length <= capacity && capacity <= 1<<20
}

// A directly made, unnamed scalar slice has a known header until rebound or
// addressed. A copied header cannot mutate the original, and unnamed slices
// have no implicit address-taking method calls.
func (e Emitter) scopedSliceExtents(root ast.Node) map[*types.Var]scopedExtent {
	info := e.p.Info
	facts := make(map[*types.Var]scopedExtent)
	changed := make(map[*types.Var]bool)
	invalidate := func(expr ast.Expr) {
		if id, ok := ast.Unparen(expr).(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				changed[v] = true
			}
		}
	}
	record := func(id *ast.Ident, value ast.Expr) {
		call, _ := ast.Unparen(value).(*ast.CallExpr)
		v, _ := info.Defs[id].(*types.Var)
		if v == nil || call == nil || info.TypeOf(call) == nil || !types.Identical(v.Type(), info.TypeOf(call)) {
			return
		}
		if bound, ok := scopedMakeExtent(info, call); ok {
			facts[v] = bound
		}
	}
	skip := map[ast.Node]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		if skip[n] {
			return false
		}
		if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		e.markScopedRuntimeSkippedChildren(skip, n, true)
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				invalidate(lhs)
			}
			if x.Tok == token.DEFINE && len(x.Lhs) == 1 && len(x.Rhs) == 1 {
				id, _ := x.Lhs[0].(*ast.Ident)
				record(id, x.Rhs[0])
			}
		case *ast.ValueSpec:
			if len(x.Names) == 1 && len(x.Values) == 1 {
				record(x.Names[0], x.Values[0])
			}
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				invalidate(x.Key)
				invalidate(x.Value)
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				invalidate(x.X)
			}
		}
		return true
	})
	for v := range changed {
		delete(facts, v)
	}
	return facts
}

func scopedExtentOf(info *types.Info, x ast.Expr, facts map[*types.Var]scopedExtent) (scopedExtent, bool) {
	x = ast.Unparen(x)
	if t := info.TypeOf(x); t != nil {
		if a, ok := types.Unalias(t).Underlying().(*types.Array); ok {
			return scopedExtent{a.Len(), a.Len()}, true
		}
	}
	if v := info.Types[x].Value; v != nil && v.Kind() == constant.String {
		n := int64(len(constant.StringVal(v)))
		return scopedExtent{n, n}, true
	}
	if id, ok := x.(*ast.Ident); ok {
		v, _ := info.Uses[id].(*types.Var)
		b, exists := facts[v]
		return b, exists
	}
	return scopedExtent{}, false
}

func scopedSliceInBounds(info *types.Info, x *ast.SliceExpr, facts map[*types.Var]scopedExtent) bool {
	b, ok := scopedExtentOf(info, x.X, facts)
	if !ok {
		return false
	}
	low, high, max := int64(0), b.length, b.capacity
	for _, endpoint := range []struct {
		x ast.Expr
		n *int64
	}{{x.Low, &low}, {x.High, &high}, {x.Max, &max}} {
		if endpoint.x != nil {
			value, valid := scopedBound(info, endpoint.x)
			if !valid {
				return false
			}
			*endpoint.n = value
		}
	}
	return low <= high && high <= max && max <= b.capacity
}

// A proved scalar array is small even when Rust materializes a by-value
// snapshot. Bound dimensions and aggregate copies conservatively, as with
// the fixed-int array profile; dynamic buffers are handled separately.
func scopedArrayStackCells(t types.Type) (int64, bool) {
	n, rank := int64(1), 0
	for {
		a, ok := types.Unalias(t).Underlying().(*types.Array)
		if !ok {
			break
		}
		rank++
		l := a.Len()
		if rank > 4 || l > 256 || l != 0 && n > 4096/l {
			return 0, false
		}
		if l != 0 {
			n *= l
		}
		t = a.Elem()
	}
	if rank == 0 {
		return 0, true
	}
	_, scalar := types.Unalias(t).Underlying().(*types.Basic)
	return n, scalar
}

func (e Emitter) checkScopedArrayStackCells(x ast.Expr, prefix string, stackCells *int64) {
	info := e.p.Info
	t := info.TypeOf(x)
	if id, ok := x.(*ast.Ident); ok && t == nil {
		if v, ok := info.Defs[id].(*types.Var); ok {
			t = v.Type()
		}
	}
	if t != nil {
		cells, valid := scopedArrayStackCells(t)
		*stackCells += cells
		if !valid || *stackCells > 8192 {
			e.reject(x, prefix+"bounded fixed scalar array storage")
		}
	}
}

// scopedConstantSwitch identifies the one body selected by a scalar constant
// switch. Leave all cases unpruned when any label is nonconstant, has an
// unproved conversion, or can be reached by fallthrough.
func (e Emitter) scopedConstantSwitch(x *ast.SwitchStmt) (*ast.CaseClause, bool) {
	info := e.p.Info
	var tagType types.Type = types.Typ[types.Bool]
	tag := constant.MakeBool(true)
	if x.Tag != nil {
		tv := info.Types[ast.Unparen(x.Tag)]
		tagType, tag = tv.Type, tv.Value
	}
	if tagType == nil || tag == nil {
		return nil, false
	}
	basic, ok := types.Unalias(tagType).Underlying().(*types.Basic)
	if !ok || basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 {
		return nil, false
	}
	var selected, fallback *ast.CaseClause
	for _, entry := range x.Body.List {
		clause, ok := entry.(*ast.CaseClause)
		if !ok {
			return nil, false
		}
		for _, stmt := range clause.Body {
			if branch, ok := stmt.(*ast.BranchStmt); ok && branch.Tok == token.FALLTHROUGH {
				return nil, false
			}
		}
		if len(clause.List) == 0 {
			fallback = clause
		}
		for _, label := range clause.List {
			tv := info.Types[ast.Unparen(label)]
			if tv.Value == nil || tv.Type == nil || !types.Identical(tagType, tv.Type) {
				return nil, false
			}
			if selected == nil && constant.Compare(tag, token.EQL, tv.Value) {
				selected = clause
			}
		}
	}
	if selected == nil {
		selected = fallback
	}
	return selected, true
}

// markScopedRuntimeSkippedChildren marks only children Go does not evaluate.
// The statement's evaluated initializer and condition remain in the walk.
func (e Emitter) markScopedRuntimeSkippedChildren(skip map[ast.Node]bool, n ast.Node, skipDeadIf bool) {
	switch x := n.(type) {
	case *ast.RangeStmt:
		if e.unevaluatedIndexArrayRange(x) {
			skip[x.X] = true
		}
	case *ast.ForStmt:
		if x.Cond != nil {
			if v := e.p.Info.Types[ast.Unparen(x.Cond)].Value; v != nil && v.Kind() == constant.Bool && !constant.BoolVal(v) {
				skip[x.Body] = true
				if x.Post != nil {
					skip[x.Post] = true
				}
			}
		}
	case *ast.SwitchStmt:
		if selected, proved := e.scopedConstantSwitch(x); proved {
			for _, entry := range x.Body.List {
				clause := entry.(*ast.CaseClause) // checked by scopedConstantSwitch
				if clause != selected {
					for _, stmt := range clause.Body {
						skip[stmt] = true
					}
				}
			}
		}
	case *ast.IfStmt:
		if skipDeadIf {
			if v := e.p.Info.Types[ast.Unparen(x.Cond)].Value; v != nil && v.Kind() == constant.Bool {
				if !constant.BoolVal(v) {
					skip[x.Body] = true
				} else if x.Else != nil {
					skip[x.Else] = true
				}
			}
		}
	}
}

func (p *scopedRuntimeProof) inspect(root ast.Node, helper bool) {
	info := p.e.p.Info
	facts := p.e.scopedSliceExtents(root)
	skip := map[ast.Node]bool{}
	var stackCells int64
	ast.Inspect(root, func(n ast.Node) bool {
		if skip[n] {
			return false
		}
		if x, ok := n.(ast.Expr); ok {
			if p.e.unevaluatedOrderExpr(x) {
				return false
			}
			p.e.checkScopedArrayStackCells(x, p.prefix, &stackCells)
		}
		p.e.markScopedRuntimeSkippedChildren(skip, n, true)
		p.e.checkScopedArithmeticOperand(n, p.prefix)
		switch x := n.(type) {
		case *ast.IndexExpr:
			if defaultIntPackageStaticIndex(info, x) {
				break
			}
			b, found := scopedExtentOf(info, x.X, facts)
			i, constant := scopedBound(info, x.Index)
			if !found || !constant || i >= b.length {
				p.e.reject(x, p.prefix+"a proved in-bounds index")
			}
		case *ast.SliceExpr:
			if !scopedSliceInBounds(info, x, facts) {
				p.e.reject(x, p.prefix+"proved slice bounds")
			}
		case *ast.TypeAssertExpr:
			p.e.reject(x, p.prefix+"no type assertions")
		case *ast.StarExpr:
			if !info.Types[x].IsType() {
				p.e.reject(x, p.prefix+"no pointer dereference")
			}
		case *ast.SelectorExpr:
			if sel := info.Selections[x]; sel != nil && sel.Indirect() {
				p.e.reject(x, p.prefix+"no implicit pointer dereference")
			}
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt:
			p.e.reject(x, p.prefix+"an auditable synchronous body")
		case *ast.UnaryExpr:
			if x.Op == token.ARROW {
				p.e.reject(x, p.prefix+"an auditable synchronous body")
			}
		case *ast.CallExpr:
			p.call(x, helper)
		}
		return true
	})
}

func (p *scopedRuntimeProof) call(call *ast.CallExpr, helper bool) {
	info := p.e.p.Info
	callee := ast.Unparen(call.Fun)
	if info.Types[callee].IsType() {
		out := types.Unalias(info.TypeOf(call)).Underlying()
		if _, ok := out.(*types.Basic); ok {
			return
		}
		if len(call.Args) == 1 && goBytes(info.TypeOf(call)) && goStr(info.TypeOf(call.Args[0])) {
			return
		}
		p.e.reject(call, p.prefix+"a proved nontrapping conversion")
	}
	if f := p.e.c.standardImportedFunc(p.e.p, call); f != nil && f.Pkg().Path() == "fmt" &&
		f.Pkg().Scope().Lookup("Println") == f && !call.Ellipsis.IsValid() {
		for _, arg := range call.Args {
			if _, ok := types.Unalias(info.TypeOf(arg)).(*types.Basic); !ok {
				p.e.reject(arg, p.prefix+"scalar fmt.Println arguments without method dispatch")
			}
		}
		return
	}
	id, _ := callee.(*ast.Ident)
	if id != nil {
		switch f := info.Uses[id].(type) {
		case *types.Builtin:
			switch f.Name() {
			case "copy":
				if p.noCopy {
					p.e.reject(call, p.prefix+"copy independent of the captured write")
				}
				return
			case "print", "println", "cap", "len", "min", "max":
				return
			case "panic":
				if !helper && p.follow {
					return // the immediate literal validates its own panic sites
				}
				if !p.follow {
					_, integer := p.e.c.terminalIntegerPanicSites[call]
					_, slot := p.e.c.defaultIntPackagePanics[call]
					_, closedString := p.e.c.closedBoolStringPanics[call]
					text := p.e.c.terminalTextPanicSites[call] != nil && !p.e.c.unprovedTextPanicSites[call]
					if integer || slot || closedString || text {
						return
					}
					p.e.reject(call, p.prefix+"a proved terminal panic lowering")
				}
			case "make":
				if _, ok := scopedMakeExtent(info, call); ok {
					return
				}
				p.e.reject(call, p.prefix+"proved scalar slice allocation bounds")
			}
		case *types.Func:
			if body := p.e.localBody(f); body != nil && body.Recv == nil && body.Type.TypeParams == nil {
				if !p.follow {
					return // the closed command separately checks its entire file graph
				}
				if checked, present := p.functions[f]; present {
					if !checked {
						p.e.reject(call, p.prefix+"a nonrecursive audited local helper")
					}
					return
				}
				p.functions[f] = false
				p.inspect(body.Body, true)
				p.functions[f] = true
				return
			}
		}
	}
	p.e.reject(call, p.prefix+"an audited direct call")
}
