package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

type wallStockFlowPlan struct {
	abi *wallStockABI
	calls map[*ast.CallExpr]wallStockCall
	locations map[*ast.SelectorExpr]string
	zeroes map[*ast.CompositeLit]bool
	compare map[*ast.BinaryExpr]bool
	formatValue map[*ast.CallExpr]map[ast.Expr]bool
	imports map[*ast.ImportSpec]bool
	timestampParsing bool
	timestampFormatting bool
}

type wallFlowAnalysis struct {
	c *Compiler
	plan *wallStockFlowPlan
	parents map[ast.Node]ast.Node
	owners map[ast.Node]*types.Func
	values map[*types.Var]bool
	functions map[*types.Func]bool
	directUses map[*ast.Ident]bool
}

func (a *wallFlowAnalysis) wallValue(t types.Type) bool {
	return t != nil && (types.Identical(t, a.plan.abi.stamp) || types.Identical(t, a.plan.abi.location))
}

func (a *wallFlowAnalysis) wallNumber(t types.Type) bool {
	return t != nil && (types.Identical(t, a.plan.abi.month) || types.Identical(t, a.plan.abi.weekday))
}

func (a *wallFlowAnalysis) wallType(t types.Type) bool {
	return a.wallValue(t) || a.wallNumber(t)
}

func (a *wallFlowAnalysis) rememberLocal(p *Package, id *ast.Ident) {
	if v, ok := p.Info.Defs[id].(*types.Var); ok && !v.IsField() && v.Pkg() == p.Type &&
		v.Parent() != p.Type.Scope() && a.wallType(v.Type()) {
		a.values[v] = true
	}
}

func (a *wallFlowAnalysis) wallTuple(t *types.Tuple) bool {
	for i := 0; i < t.Len(); i++ {
		if a.wallType(t.At(i).Type()) {
			return true
		}
	}
	return false
}

func (a *wallFlowAnalysis) census(p *Package, f *ast.File) {
	var stack []ast.Node
	var owner *types.Func
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			if _, ok := stack[len(stack)-1].(*ast.FuncDecl); ok {
				owner = nil
			}
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			a.parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		switch d := n.(type) {
		case *ast.FuncDecl:
			owner, _ = p.Info.Defs[d.Name].(*types.Func)
			if owner != nil && d.Body != nil && d.Recv == nil {
				s := owner.Type().(*types.Signature)
				if !s.Variadic() && s.TypeParams().Len() == 0 &&
					(a.wallTuple(s.Params()) || a.wallTuple(s.Results())) {
					a.functions[owner] = true
				}
			}
		case *ast.Field:
			for _, id := range d.Names {
				a.rememberLocal(p, id)
			}
		case *ast.ValueSpec:
			for _, id := range d.Names {
				a.rememberLocal(p, id)
			}
		case *ast.AssignStmt:
			if d.Tok == token.DEFINE {
				for _, x := range d.Lhs {
					if id, ok := x.(*ast.Ident); ok {
						a.rememberLocal(p, id)
					}
				}
			}
		case *ast.CallExpr:
			if site, ok := a.plan.abi.directStockCall(p.Info, d); ok {
				a.plan.calls[d] = site
			} else if site, ok := a.plan.abi.stockMethod(p.Info, d); ok {
				a.plan.calls[d] = site
			}
		case *ast.SelectorExpr:
			if op := a.plan.abi.stockLocation(p.Info, d); op != "" {
				a.plan.locations[d] = op
			}
		}
		if owner != nil {
			a.owners[n] = owner
		}
		return true
	})
}

func (a *wallFlowAnalysis) outsideParens(n ast.Node) ast.Node {
	for {
		w, ok := a.parents[n].(*ast.ParenExpr)
		if !ok {
			return n
		}
		n = w
	}
}

func wallDirectFunc(info *types.Info, x ast.Expr) (*types.Func, *ast.Ident) {
	var name *ast.Ident
	switch y := ast.Unparen(x).(type) {
	case *ast.Ident:
		name = y
	case *ast.SelectorExpr:
		if info.Selections[y] == nil {
			name = y.Sel
		}
	}
	if name == nil {
		return nil, nil
	}
	f, _ := info.ObjectOf(name).(*types.Func)
	return f, name
}

func (a *wallFlowAnalysis) localStorage(info *types.Info, x ast.Expr, typ types.Type) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, _ := info.ObjectOf(id).(*types.Var)
	return a.values[v] && types.Identical(v.Type(), typ)
}

func (a *wallFlowAnalysis) ordinaryOrigin(p *Package, x ast.Expr) bool {
	typ := p.Info.TypeOf(x)
	if a.wallNumber(typ) {
		if v := p.Info.Types[x].Value; v != nil {
			return v.Kind() == constant.Int
		}
		switch n := x.(type) {
		case *ast.BinaryExpr:
			switch n.Op {
			case token.ADD, token.SUB:
				return true
			}
		case *ast.CallExpr:
			if p.Info.Types[n.Fun].IsType() && len(n.Args) == 1 {
				b, ok := types.Unalias(p.Info.TypeOf(n.Args[0])).(*types.Basic)
				return ok && b.Info()&types.IsInteger != 0
			}
		}
	}
	switch n := x.(type) {
	case *ast.Ident:
		v, _ := p.Info.ObjectOf(n).(*types.Var)
		return a.values[v]
	case *ast.SelectorExpr:
		if a.plan.locations[n] != "" {
			return true
		}
		return a.c.wallCalendarFixtures[p] != nil && a.c.wallCalendarFixtures[p].timeFields[n]
	case *ast.CallExpr:
		if _, ok := a.plan.calls[n]; ok {
			return true
		}
		fn, id := wallDirectFunc(p.Info, n.Fun)
		if a.functions[fn] {
			a.directUses[id] = true
			return true
		}
	case *ast.CompositeLit:
		if len(n.Elts) == 0 && types.Identical(p.Info.TypeOf(n), a.plan.abi.stamp) {
			a.plan.zeroes[n] = true
			return true
		}
	}
	return false
}

func (a *wallFlowAnalysis) knownArgument(p *Package, parent *ast.CallExpr, child ast.Node, t types.Type) bool {
	if site, ok := a.plan.calls[parent]; ok {
		// The site's signature proof covers these parameters already.
		// The only fused nonvalue lexical destination is stock UTC.
		for i, x := range parent.Args {
			if x == child && (i < len(site.argTypes) && types.Identical(site.argTypes[i], t) ||
				site.op == "unix_utc" && a.plan.abi.stockLocation(p.Info, x) == "utc") {
				return true
			}
		}
	}
	f, id := wallDirectFunc(p.Info, parent.Fun)
	if a.functions[f] {
		a.directUses[id] = true
		s := f.Type().(*types.Signature)
		for i, x := range parent.Args {
			if x == child && i < s.Params().Len() && types.Identical(s.Params().At(i).Type(), t) {
				return true
			}
		}
	}
	x, ok := child.(ast.Expr)
	return ok && a.plan.formatValue[parent][ast.Unparen(x)]
}

func wallExactNumericConstant(info *types.Info, x ast.Expr, want types.Type) bool {
	value := info.Types[ast.Unparen(x)]
	return value.Value != nil && value.Value.Kind() == constant.Int && types.Identical(value.Type, want)
}

func (a *wallFlowAnalysis) ordinaryUse(p *Package, x ast.Expr) bool {
	n := a.outsideParens(x)
	t := p.Info.TypeOf(x)
	switch parent := a.parents[n].(type) {
	case *ast.AssignStmt:
		for _, l := range parent.Lhs {
			if l == n {
				return a.localStorage(p.Info, x, t)
			}
		}
		for i, r := range parent.Rhs {
			if r == n && len(parent.Lhs) == len(parent.Rhs) &&
				a.localStorage(p.Info, parent.Lhs[i], t) {
				return true
			}
		}
	case *ast.ValueSpec:
		for i, r := range parent.Values {
			if r == n && len(parent.Values) == len(parent.Names) &&
				a.localStorage(p.Info, parent.Names[i], t) {
				return true
			}
		}
	case *ast.ReturnStmt:
		if f := a.owners[parent]; a.functions[f] && !a.insideWallLiteral(parent) {
			res := f.Type().(*types.Signature).Results()
			for i, r := range parent.Results {
				if r == n && res.Len() == len(parent.Results) && types.Identical(res.At(i).Type(), t) {
					return true
				}
			}
		}
	case *ast.SelectorExpr:
		if call, ok := a.parents[a.outsideParens(parent)].(*ast.CallExpr); ok && ast.Unparen(call.Fun) == parent {
			if _, checked := a.plan.calls[call]; checked {
				return true
			}
		}
	case *ast.CallExpr:
		if a.wallNumber(t) && p.Info.Types[parent.Fun].IsType() && len(parent.Args) == 1 && parent.Args[0] == n {
			destination := p.Info.TypeOf(parent)
			if d, ok := types.Unalias(destination).(*types.Basic); ok && d.Info()&types.IsInteger != 0 {
				return true
			}
			// go/types contextually types an integer constant operand
			// of Month(...) or Weekday(...) as the exact same named type.
			// Both checked values are emitted as a single folded integer.
			return wallExactNumericConstant(p.Info, x, t) && wallExactNumericConstant(p.Info, parent, t)
		}
		return a.knownArgument(p, parent, n, t)
	case *ast.UnaryExpr:
		// The checker can also record a contextual type on a nested
		// operand of a folded integer; do not admit runtime unary uses.
		return a.wallNumber(t) && (parent.Op == token.ADD || parent.Op == token.SUB || parent.Op == token.XOR) &&
			wallExactNumericConstant(p.Info, x, t) && wallExactNumericConstant(p.Info, parent, t)
	case *ast.IndexExpr:
		return a.wallNumber(t) && parent.Index == n
	case *ast.BinaryExpr:
		if a.wallNumber(t) {
			switch parent.Op {
			case token.ADD, token.SUB, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				// Accepted named-number operations cannot implicitly box.
				r := p.Info.TypeOf(parent)
				return types.Identical(r, t) || types.Identical(r, types.Typ[types.UntypedBool]) ||
					types.Identical(r, types.Typ[types.Bool])
			}
		}
		if (parent.Op == token.EQL || parent.Op == token.NEQ) &&
			types.Identical(p.Info.TypeOf(parent.X), a.plan.abi.stamp) &&
			types.Identical(p.Info.TypeOf(parent.Y), a.plan.abi.stamp) {
			a.plan.compare[parent] = true
			return true
		}
	case *ast.KeyValueExpr:
		if fixtures := a.c.wallCalendarFixtures[p]; fixtures != nil {
			if call, ok := x.(*ast.CallExpr); ok {
				if parent.Value != n {
					return false
				}
				// A table Date is typed/const checked by its intact ValueSpec.
				// Do not grant another struct field a generic wall ABI.
				for cur := ast.Node(parent); cur != nil; cur = a.parents[cur] {
					if spec, ok := cur.(*ast.ValueSpec); ok {
						for _, table := range fixtures.order {
							if table.spec == spec {
								_, found := fixtures.checkedDate(p.Info, call)
								return found
							}
						}
						break
					}
				}
				return false
			}
		}
	}
	return false
}

// Check single-result arguments, tuple output boundaries and closed
// format observations before the individual Time/Location use census.
func (a *wallFlowAnalysis) checkCall(p *Package, call *ast.CallExpr) bool {
	if site, ok := a.plan.calls[call]; ok {
		switch site.op {
		case "mst":
			if !a.c.closedWallMSTErrorUse(p, call, a.parents) {
				return false
			}
			site.sealedMST = true
			a.plan.calls[call] = site
		case "parse_short_timestamp":
			if !a.closedWallTimestampLayout(p, call) || !a.closedWallTimestampErrorUse(p, call) {
				return false
			}
			a.plan.timestampParsing = true
			site.sealedTimestamp = true
			a.plan.calls[call] = site
		case "format_rfc3339", "format_rfc3339_nano":
			a.plan.timestampFormatting = true
		}
	}
	if f, id := wallDirectFunc(p.Info, call.Fun); a.functions[f] {
		a.directUses[id] = true
	}
	t := p.Info.TypeOf(call.Fun)
	if t == nil {
		return false
	}
	s, ok := t.Underlying().(*types.Signature)
	if !ok {
		// Type conversions with wall inputs are handled by the individual
		// typed-use census, not mistaken for function calls here.
		return true
	}
	for i := 0; i < s.Params().Len(); i++ {
		want := s.Params().At(i).Type()
		if !a.wallType(want) {
			continue
		}
		// No tuple-as-arguments or potentially nil Location coercions.
		if len(call.Args) != s.Params().Len() || !types.Identical(p.Info.TypeOf(call.Args[i]), want) {
			return false
		}
		if !a.knownArgument(p, call, call.Args[i], want) {
			return false
		}
	}
	if t, ok := p.Info.TypeOf(call).(*types.Tuple); ok && a.wallTuple(t) {
		// No tuple function values, interface returns or untyped nil.
		if _, stock := a.plan.calls[call]; !stock {
			f, _ := wallDirectFunc(p.Info, call.Fun)
			if !a.functions[f] {
				return false
			}
		}
		child := a.outsideParens(call)
		switch parent := a.parents[child].(type) {
		case *ast.AssignStmt:
			if len(parent.Rhs) != 1 || len(parent.Lhs) != t.Len() {
				return false
			}
			for i, x := range parent.Lhs {
				if r := t.At(i).Type(); a.wallType(r) && !a.localStorage(p.Info, x, r) {
					return false
				}
			}
		case *ast.ReturnStmt:
			fn := a.owners[parent]
			if !a.functions[fn] || a.insideWallLiteral(parent) || len(parent.Results) != 1 {
				return false
			}
			ret := fn.Type().(*types.Signature).Results()
			if ret.Len() != t.Len() {
				return false
			}
			for i := 0; i < t.Len(); i++ {
				if a.wallType(t.At(i).Type()) && !types.Identical(t.At(i).Type(), ret.At(i).Type()) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

func (a *wallFlowAnalysis) insideWallLiteral(n ast.Node) bool {
	for next := a.parents[n]; next != nil; next = a.parents[next] {
		switch next.(type) {
		case *ast.FuncLit:
			return true
		case *ast.FuncDecl:
			return false
		}
	}
	return false
}

// Check the target, not only the typed expressions. Go's untyped nil can
// otherwise enter a Location slot on an assignment or result edge.
func (a *wallFlowAnalysis) wallWriteType(info *types.Info, typ types.Type, i, count int, right []ast.Expr) bool {
	if len(right) == count {
		return types.Identical(info.TypeOf(right[i]), typ)
	}
	if len(right) == 1 {
		if tuple, ok := info.TypeOf(right[0]).(*types.Tuple); ok && tuple.Len() == count {
			return types.Identical(tuple.At(i).Type(), typ)
		}
	}
	return false
}

func (a *wallFlowAnalysis) checkDecl(p *Package, s *ast.ValueSpec) bool {
	for i, id := range s.Names {
		if v, ok := p.Info.Defs[id].(*types.Var); ok && a.wallType(v.Type()) {
			if !a.values[v] {
				return false
			}
			if len(s.Values) == 0 {
				if types.Identical(v.Type(), a.plan.abi.location) {
					return false
				}
				continue
			}
			if !a.wallWriteType(p.Info, v.Type(), i, len(s.Names), s.Values) {
				return false
			}
		}
	}
	return true
}

func (a *wallFlowAnalysis) checkAssign(p *Package, n *ast.AssignStmt) bool {
	for i, x := range n.Lhs {
		if typ := p.Info.TypeOf(x); a.wallType(typ) &&
			(!a.localStorage(p.Info, x, typ) || !a.wallWriteType(p.Info, typ, i, len(n.Lhs), n.Rhs)) {
			return false
		}
	}
	return true
}

func (a *wallFlowAnalysis) checkReturn(p *Package, n *ast.ReturnStmt) bool {
	if a.insideWallLiteral(n) {
		return true // any typed wall result/parameter of a literal is rejected below
	}
	f := a.owners[n]
	if f == nil {
		return false
	}
	res := f.Type().(*types.Signature).Results()
	for i := 0; i < res.Len(); i++ {
		v := res.At(i)
		if !a.wallType(v.Type()) {
			continue
		}
		if !a.functions[f] {
			return false
		}
		if len(n.Results) == 0 {
			if types.Identical(v.Type(), a.plan.abi.location) {
				return false
			}
		} else if !a.wallWriteType(p.Info, v.Type(), i, res.Len(), n.Results) {
			return false
		}
	}
	return true
}

func (a *wallFlowAnalysis) checkFunctionType(t types.Type, namedResults bool) bool {
	s, ok := t.(*types.Signature)
	if !ok || !namedResults {
		return ok && !a.wallTuple(s.Params()) && !a.wallTuple(s.Results())
	}
	for i := 0; i < s.Results().Len(); i++ {
		r := s.Results().At(i)
		if r.Name() != "" && types.Identical(r.Type(), a.plan.abi.location) {
			return false
		}
	}
	return true
}

func (a *wallFlowAnalysis) addFormatProof(p *Package, n *ast.CallExpr) bool {
	info := p.Info
	hasWall := false
	for _, x := range n.Args {
		hasWall = hasWall || types.Identical(info.TypeOf(x), a.plan.abi.stamp)
	}
	if !hasWall {
		return true
	}
	owner := a.owners[n]
	if b := a.c.standardImportedFunc(p, n); b != nil && b.Pkg().Path() == "fmt" && b.Name() == "Println" &&
		b.Pkg().Scope().Lookup("Println") == b {
		if _, ex := a.c.testExamples[owner]; !ex || len(n.Args) != 1 || n.Ellipsis.IsValid() ||
			!a.c.standardFmtErrors {
			return false
		}
		if _, ok := a.parents[a.outsideParens(n)].(*ast.ExprStmt); !ok {
			return false
		}
		a.plan.formatValue[n] = map[ast.Expr]bool{ast.Unparen(n.Args[0]): true}
		return true
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return true // normal typed direct wall argument is checked elsewhere
	}
	pick := info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal {
		return true
	}
	f, ok := pick.Obj().(*types.Func)
	if !ok || f.Pkg() == nil || f.Pkg().Path() != "testing" ||
		(f.Name() != "Errorf" && f.Name() != "Fatalf") {
		return true
	}
	if !a.c.testOnly[p.ImportPath] || n.Ellipsis.IsValid() || len(n.Args) < 2 {
		return false
	}
	fn := f.Type().(*types.Signature)
	if fn.Recv() == nil || !fn.Variadic() || fn.Params().Len() != 2 || fn.Results().Len() != 0 {
		return false
	}
	if a.c.pkgs["testing"] != nil || !exactWallTestPrintSelection(info.TypeOf(sel.X), pick, f) ||
		!sameWallStockTuple(fn.Params(), []types.Type{
			types.Typ[types.String], types.NewSlice(types.Universe.Lookup("any").Type()),
		}) {
		return false
	}
	v := info.Types[ast.Unparen(n.Args[0])].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	format := constant.StringVal(v)
	values := map[ast.Expr]bool{}
	arg := 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		d, issue := readFormatDirective(format, i+1, true)
		if issue != "" {
			return false
		}
		bareValue := d.bareValue && !d.sharp
		i = d.end
		if d.verb == '%' {
			continue
		}
		if arg >= len(n.Args) {
			return false
		}
		x := ast.Unparen(n.Args[arg])
		if types.Identical(info.TypeOf(x), a.plan.abi.stamp) {
			if !bareValue {
				return false
			}
			values[x] = true
		}
		arg++
	}
	if len(values) == 0 || arg != len(n.Args) {
		return false
	}
	a.plan.formatValue[n] = values
	return true
}

// In Go 1.26.3 testing.T embeds the actual testing.common, which owns
// Errorf/Fatalf. Distinguish the selected receiver from the declaring
// method receiver. No other promoted wrapper or testing.TB is admitted.
func exactWallTestPrintSelection(recv types.Type, selection *types.Selection, fn *types.Func) bool {
	if recv == nil || !standardTestT(recv) || !types.Identical(recv, selection.Recv()) {
		return false
	}
	ptr, ok := types.Unalias(recv).(*types.Pointer)
	if !ok {
		return false
	}
	testingT, ok := ptr.Elem().(*types.Named)
	if !ok || testingT.Obj().Pkg() != fn.Pkg() ||
		fn.Pkg().Scope().Lookup("T") != testingT.Obj() {
		return false
	}
	structure, ok := testingT.Underlying().(*types.Struct)
	index := selection.Index()
	if !ok || len(index) != 2 || index[0] < 0 || index[0] >= structure.NumFields() {
		return false
	}
	field := structure.Field(index[0])
	common, ok := field.Type().(*types.Named)
	if !ok || field.Name() != "common" || !field.Embedded() ||
		fn.Pkg().Scope().Lookup("common") != common.Obj() ||
		!types.Identical(fn.Type().(*types.Signature).Recv().Type(), types.NewPointer(common)) {
		return false
	}
	ms := types.NewMethodSet(recv).Lookup(fn.Pkg(), fn.Name())
	if ms == nil || ms.Obj() != fn || len(ms.Index()) != len(index) {
		return false
	}
	return ms.Index()[0] == index[0] && ms.Index()[1] == index[1]
}

func (a *wallFlowAnalysis) approvedStockSelector(p *Package, x *ast.SelectorExpr) bool {
	v := p.Info.Uses[x.Sel]
	if v == nil || v.Pkg() != a.plan.abi.stock || v.Parent() != a.plan.abi.stock.Scope() ||
		a.plan.abi.stock.Scope().Lookup(v.Name()) != v {
		return false
	}
	switch q := v.(type) {
	case *types.Var:
		return a.plan.locations[x] != ""
	case *types.Func:
		call, ok := a.parents[a.outsideParens(x)].(*ast.CallExpr)
		if ok && ast.Unparen(call.Fun) == x {
			_, ok := a.plan.calls[call]
			return ok
		}
	case *types.TypeName:
		switch q.Name() {
		case "Time", "Location", "Month", "Weekday":
			return true
		}
	case *types.Const:
		return types.Identical(q.Type(), a.plan.abi.month) || types.Identical(q.Type(), a.plan.abi.weekday) ||
			a.closedWallTimestampFormatSelector(x, q)
	}
	return false
}

func (a *wallFlowAnalysis) validate(p *Package, f *ast.File) bool {
	valid := true
	var denied ast.Node
	stockIDs := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
				if im, ok := p.Info.Uses[id].(*types.PkgName); ok && im.Imported() == a.plan.abi.stock {
					valid = a.approvedStockSelector(p, x)
					stockIDs[id] = true
				}
			}
		case *ast.ValueSpec:
			valid = a.checkDecl(p, x)
		case *ast.AssignStmt:
			valid = a.checkAssign(p, x)
		case *ast.FuncDecl:
			if fn, ok := p.Info.Defs[x.Name].(*types.Func); ok {
				s := fn.Type().(*types.Signature)
				if a.wallTuple(s.Params()) || a.wallTuple(s.Results()) || s.Recv() != nil && a.wallType(s.Recv().Type()) {
					valid = a.functions[fn] && a.checkFunctionType(s, true)
				}
			}
		case *ast.FuncLit:
			valid = a.checkFunctionType(p.Info.TypeOf(x), false)
		case *ast.ReturnStmt:
			valid = a.checkReturn(p, x)
		case *ast.CallExpr:
			valid = a.checkCall(p, x)
		case *ast.Ident:
			if pkg, ok := p.Info.Uses[x].(*types.PkgName); ok && pkg.Imported() == a.plan.abi.stock && !stockIDs[x] {
				valid = false
			}
			if fn, ok := p.Info.Uses[x].(*types.Func); ok && a.functions[fn] && !a.directUses[x] {
				valid = false
			}
			// Refuse side effects even when assigned as an uncalled value;
			// a direct-call-only scan does not close the environment edge.
			if fn, ok := p.Info.Uses[x].(*types.Func); ok && fn.Pkg() != nil {
				switch fn.Pkg().Path() {
				case "os", "syscall":
					if fn.Name() == "Setenv" || fn.Name() == "Unsetenv" || fn.Name() == "Clearenv" {
						valid = false
					}
				case "testing":
					if fn.Name() == "Setenv" {
						valid = false
					}
				}
			}
		case *ast.GoStmt:
			// A wall value is backed by Rust's thread-local string model.
			// Thread transfer needs its own certified representation.
			valid = false
		}
		if valid {
			if e, ok := n.(ast.Expr); ok && e == ast.Unparen(e) {
				tv := p.Info.Types[e]
				if tv.IsValue() && a.wallType(tv.Type) {
					valid = a.ordinaryOrigin(p, e) && a.ordinaryUse(p, e)
				}
			}
		}
		if !valid {
			denied = n
		}
		return valid
	})
	if denied != nil {
		a.c.bad(denied.Pos(), "closed-wall-calendar-utc",
			fmt.Sprintf("typed %T is not a closed wall calendar use", denied))
	}
	return valid
}

func (c *Compiler) planWallStockFlow() *wallStockFlowPlan {
	const feature = "closed-wall-calendar-utc"
	if !c.stockWorkerTime || c.pkgs["time"] != nil || c.closedUTCCalendar != nil {
		fail(feature, "requires the one stock time export provider and no alternate calendar adapter")
		return nil
	}
	var stock *types.Package
	keys := c.keys()
	for _, k := range keys {
		p := c.pkgs[k]
		if p.Type == nil || p.Info == nil || exampleNativeInputs(p.GoPackage) {
			fail(feature, "missing closed typed Go metadata or unqualified native input: " + k)
			return nil
		}
		for _, im := range p.Type.Imports() {
			if im.Path() == "time" {
				if stock != nil && stock != im {
					fail(feature, "conflicting canonical stock time package in " + k)
					return nil
				}
				stock = im
			}
		}
	}
	abi := newWallStockABI(stock)
	if abi == nil {
		fail(feature, "missing exact stock Time, Location, Month or Weekday binding")
		return nil
	}
	q := &wallStockFlowPlan{
		abi: abi, calls: map[*ast.CallExpr]wallStockCall{}, locations: map[*ast.SelectorExpr]string{},
		zeroes: map[*ast.CompositeLit]bool{}, compare: map[*ast.BinaryExpr]bool{},
		formatValue: map[*ast.CallExpr]map[ast.Expr]bool{}, imports: map[*ast.ImportSpec]bool{},
	}
	a := &wallFlowAnalysis{
		c: c, plan: q, parents: map[ast.Node]ast.Node{}, owners: map[ast.Node]*types.Func{},
		values: map[*types.Var]bool{}, functions: map[*types.Func]bool{}, directUses: map[*ast.Ident]bool{},
	}
	for _, k := range keys {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if words := strings.Fields(comment.Text); len(words) != 0 && words[0] == "//go:linkname" {
						c.bad(comment.Pos(), feature, "arbitrary native link binding is not a closed wall-calendar use")
						return nil
					}
				}
			}
			for _, im := range f.Imports {
				if im.Path.Value == "\"time\"" {
					o := testImportObject(p, im)
					if o == nil || o.Imported() != stock || o.Name() == "." || o.Name() == "_" {
						c.bad(im.Pos(), feature, "time import is not the canonical typed alias")
						return nil
					}
					q.imports[im] = true
				}
			}
			a.census(p, f)
		}
	}
	if len(q.calls) == 0 {
		fail(feature, "no closed stock wall-calendar call was found in the selected graph")
		return nil
	}
	for _, k := range keys {
		p := c.pkgs[k]
		for _, f := range p.Files {
			ast.Inspect(f, func(node ast.Node) bool {
				if n, isCall := node.(*ast.CallExpr); isCall {
					if !a.addFormatProof(p, n) {
						c.bad(n.Pos(), feature, "wall value formatting is not an exact selected Example or bare testing.T diagnostic")
						return false
					}
					if fun, id := wallDirectFunc(p.Info, n.Fun); a.functions[fun] {
						a.directUses[id] = true
					}
				}
				return true
			})
		}
	}
	for _, k := range keys {
		p := c.pkgs[k]
		for _, f := range p.Files {
			if !a.validate(p, f) {
				return nil
			}
		}
	}
	return q
}

func (c *Compiler) collectWallStockFlow() {
	if !c.wallCalendarUTCProfile {
		return
	}
	if !c.literalNumericProfile() || os.Getenv("TZ") != "UTC" {
		fail("closed-wall-calendar-utc", "requires pinned Go 1.26.3 linux/amd64/v1 and TZ=UTC")
	}
	raw, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSpace(string(raw))
	if err != nil || !filepath.IsAbs(root) {
		fail("closed-wall-calendar-utc", "cannot locate stock Go source root")
	}
	pins := []struct{ name, sha string }{
		{"time/time.go", "e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a"},
		{"time/format.go", "f288c56858ab25828551681778f006b591ed140fc12e60122b6a9a7e35b07eb7"},
		{"time/zoneinfo.go", "03bc9ba0ed7f4657121992620a83621f2ac7c5a6eb8b559d46600829e618211c"},
		{"time/zoneinfo_unix.go", "d2001a2351a080f1a47ebb3999be74f99caceb4a8f1ea6369a3c843fa0442f08"},
		{"testing/testing.go", "bb48f8fd36ad46a7d67dfe720dd367a25cdac91739f568830d1b0863ae0255ce"},
	}
	for _, pin := range pins {
		src, err := os.ReadFile(filepath.Join(root, "src", filepath.FromSlash(pin.name)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != pin.sha {
			fail("closed-wall-calendar-utc", "stock source differs: " + pin.name)
		}
	}
	c.wallStockFlow = c.planWallStockFlow()
	if c.wallStockFlow == nil {
		fail("closed-wall-calendar-utc", "the selected package graph has a wall time or location use outside this exact representation")
	}
	if c.wallStockFlow.timestampFormatting {
		const goRFC3339Source = "14b2a58fa295cca1a4f99467f5a5059418ed266a2298316124af97ffa014f271"
		raw, err := os.ReadFile(filepath.Join(root, "src", "time", "format_rfc3339.go"))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != goRFC3339Source {
			fail("closed-wall-calendar-utc", "stock source differs: time/format_rfc3339.go")
		}
	}
}

func (e Emitter) wallStockValueType(t types.Type) string {
	if t == nil || e.c == nil || e.c.wallStockFlow == nil {
		return ""
	}
	p := e.c.wallStockFlow.abi
	switch {
	case types.Identical(t, p.stamp):
		return "crate::go_wall_calendar::Wall"
	case types.Identical(t, p.location):
		return "crate::go_wall_calendar::Location"
	case types.Identical(t, p.month), types.Identical(t, p.weekday):
		return "i64"
	}
	return ""
}

func (e Emitter) wallStockInteger(t types.Type) types.Type {
	if e.wallStockValueType(t) == "i64" {
		return types.Typ[types.Int]
	}
	return t
}

func (e Emitter) emitWallStockValueCall(n *ast.CallExpr) string {
	if p := e.c.wallStockFlow; p != nil {
		if site, ok := p.calls[n]; ok {
			return e.renderWallStockCall(p.abi, site)
		}
	}
	return ""
}

func (e Emitter) emitWallStockSelector(n *ast.SelectorExpr) string {
	if p := e.c.wallStockFlow; p != nil {
		if name := p.locations[n]; name != "" {
			return "crate::go_wall_calendar::Location::" + name + "()"
		}
	}
	return ""
}

func (e Emitter) emitWallStockComparison(n *ast.BinaryExpr) string {
	p := e.c.wallStockFlow
	if p == nil || !p.compare[n] {
		return ""
	}
	e.checkNamedPanicOperands([]ast.Expr{n.X, n.Y}, "calendar comparison mixes calls with potentially trapping operands")
	not := ""
	if n.Op == token.NEQ {
		not = "!"
	}
	return "{ let _rg_wall_left = " + e.eval(n.X, p.abi.stamp) +
		"; let _rg_wall_right = " + e.eval(n.Y, p.abi.stamp) +
		"; " + not + "_rg_wall_left.same_repr(&_rg_wall_right) }"
}

func (e Emitter) emitWallStockExamplePrint(s *ast.ExprStmt) string {
	p := e.c.wallStockFlow
	if !e.example || p == nil {
		return ""
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || len(n.Args) != 1 || !p.formatValue[n][ast.Unparen(n.Args[0])] {
		return ""
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" || f.Pkg().Scope().Lookup("Println") != f {
		return ""
	}
	return "{ let _rg_wall_example_value = " + e.eval(n.Args[0], p.abi.stamp) +
		"; crate::go_example::append(_rg_wall_example_value.go_text().bytes()); crate::go_example::append(b\"\\n\"); }\n"
}
