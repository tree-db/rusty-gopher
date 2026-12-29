package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const (
	externalFixedInitBudget = 1 << 20
	externalFixedShapeLimit = 4096
	externalFixedGuardLimit = 128
)

type externalFixedInt struct {
	width  uint
	signed bool
}

func externalFixedIntType(t types.Type) (externalFixedInt, bool) {
	b, ok := types.Unalias(t).(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
		return externalFixedInt{}, false
	}
	if b.Info()&types.IsUntyped != 0 {
		// An untyped operand is a constant. Preserve all 64 bits of
		// oversized nonnegative shift counts.
		return externalFixedInt{width: 64, signed: true}, true
	}
	size, _ := fixedRecordFieldStorage(b)
	return externalFixedInt{uint(size * 8), b.Info()&types.IsUnsigned == 0}, size != 0
}

func (t externalFixedInt) wrap(v uint64) uint64 {
	// Normalize to Go's width, sign extending when the value is signed.
	shift := 64 - t.width
	if t.signed {
		return uint64(int64(v<<shift) >> shift)
	}
	return (v << shift) >> shift
}

func (t externalFixedInt) constant(v constant.Value) (uint64, bool) {
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	if u, ok := constant.Uint64Val(v); ok {
		return t.wrap(u), true
	}
	i, ok := constant.Int64Val(v)
	return t.wrap(uint64(i)), ok
}

func (t externalFixedInt) apply(op token.Token, a, b uint64) uint64 {
	switch op {
	case token.ADD:
		return t.wrap(a + b)
	case token.SUB:
		return t.wrap(a - b)
	case token.AND:
		return a & b
	case token.OR:
		return a | b
	case token.XOR:
		return a ^ b
	case token.AND_NOT:
		return a &^ b
	case token.SHL:
		return t.wrap(a << b)
	case token.SHR:
		if t.signed {
			return uint64(int64(a) >> b)
		}
		return a >> b
	}
	panic("invalid certified fixed table integer operation")
}

func externalFixedIntOp(op token.Token) bool {
	switch op {
	case token.ADD, token.SUB, token.AND, token.OR, token.XOR, token.AND_NOT, token.SHL, token.SHR:
		return true
	}
	return false
}

func externalFixedAssignmentOp(op token.Token) token.Token {
	switch op {
	case token.ADD_ASSIGN:
		return token.ADD
	case token.SUB_ASSIGN:
		return token.SUB
	case token.AND_ASSIGN:
		return token.AND
	case token.OR_ASSIGN:
		return token.OR
	case token.XOR_ASSIGN:
		return token.XOR
	case token.AND_NOT_ASSIGN:
		return token.AND_NOT
	case token.SHL_ASSIGN:
		return token.SHL
	case token.SHR_ASSIGN:
		return token.SHR
	}
	return token.ILLEGAL
}

type externalFixedValue func([]uint64) (uint64, bool)
type externalFixedStep func(*externalFixedMachine) string

type externalFixedMachine struct {
	locals []uint64
	row    []uint64
	left   int
}

func (m *externalFixedMachine) charge(cost int) bool {
	m.left -= cost
	return m.left >= 0
}

type externalFixedProgram struct {
	p      *Package
	table  *types.Var
	index  *types.Var
	record *types.Struct
	slots  map[*types.Var]int
	names  map[string]bool
	fields uint32
	nodes  int
}

func (q *externalFixedProgram) value(x ast.Expr, depth int) externalFixedValue {
	q.nodes++
	if depth > 24 || q.nodes > externalFixedShapeLimit {
		return nil
	}
	info := q.p.Info
	tv := info.Types[x]
	kind, intType := externalFixedIntType(tv.Type)
	if !intType {
		return nil
	}
	if tv.Value != nil {
		v, ok := kind.constant(tv.Value)
		if !ok {
			return nil
		}
		return func([]uint64) (uint64, bool) { return v, true }
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		if v, _ := info.Uses[n].(*types.Var); v != nil {
			if slot, ok := q.slots[v]; ok {
				return func(vars []uint64) (uint64, bool) { return vars[slot], true }
			}
		}
	case *ast.CallExpr:
		if len(n.Args) == 1 && info.Types[n.Fun].IsType() && !n.Ellipsis.IsValid() {
			if read := q.value(n.Args[0], depth+1); read != nil {
				return func(vars []uint64) (uint64, bool) {
					v, ok := read(vars)
					return kind.wrap(v), ok
				}
			}
		}
	case *ast.BinaryExpr:
		if !externalFixedIntOp(n.Op) {
			break
		}
		left, right := q.value(n.X, depth+1), q.value(n.Y, depth+1)
		if left != nil && right != nil {
			signedCount := externalFixedSignedShiftCount(info, n.Y)
			return func(vars []uint64) (uint64, bool) {
				a, aok := left(vars)
				b, bok := right(vars)
				if !aok || !bok || !externalFixedShiftOK(n.Op, signedCount, b) {
					return 0, false
				}
				return kind.apply(n.Op, a, b), true
			}
		}
	}
	return nil
}

func externalFixedSignedShiftCount(info *types.Info, x ast.Expr) bool {
	tv := info.Types[x]
	b, ok := types.Unalias(tv.Type).(*types.Basic)
	if !ok || b.Info()&types.IsUnsigned != 0 {
		return false
	}
	return tv.Value == nil || constant.Sign(tv.Value) < 0
}

func externalFixedShiftOK(op token.Token, signedCount bool, n uint64) bool {
	return op != token.SHL && op != token.SHR || !signedCount || int64(n) >= 0
}

func (q *externalFixedProgram) guard(x ast.Expr) func([]uint64) (bool, bool) {
	n, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if n == nil || n.Op != token.EQL && n.Op != token.NEQ && n.Op != token.LSS {
		return nil
	}
	// Constant comparisons use Go's exact values, including untyped
	// integers that cannot be represented by the machine's slots.
	if folded := q.p.Info.Types[n].Value; folded != nil {
		if folded.Kind() != constant.Bool {
			return nil
		}
		more := constant.BoolVal(folded)
		return func([]uint64) (bool, bool) { return more, true }
	}
	kind, ok := externalFixedIntType(q.p.Info.TypeOf(n.X))
	left, right := q.value(n.X, 0), q.value(n.Y, 0)
	if !ok || left == nil || right == nil {
		return nil
	}
	return func(vars []uint64) (bool, bool) {
		a, aok := left(vars)
		b, bok := right(vars)
		if !aok || !bok {
			return false, false
		}
		switch n.Op {
		case token.EQL:
			return a == b, true
		case token.NEQ:
			return a != b, true
		default:
			if kind.signed {
				return int64(a) < int64(b), true
			}
			return a < b, true
		}
	}
}

func (q *externalFixedProgram) compile(body *ast.BlockStmt, inner bool) ([]externalFixedStep, string) {
	var steps []externalFixedStep
	for _, stmt := range body.List {
		if q.nodes >= externalFixedShapeLimit {
			return nil, "fixed table expression or operation budget exceeded"
		}
		q.nodes++
		step, reason := q.statement(stmt, inner)
		if reason != "" {
			return nil, reason
		}
		steps = append(steps, step)
	}
	return steps, ""
}

func (q *externalFixedProgram) statement(stmt ast.Stmt, inner bool) (externalFixedStep, string) {
	switch n := stmt.(type) {
	case *ast.AssignStmt:
		if len(n.Lhs) == 1 && len(n.Rhs) == 1 {
			return q.assign(n, inner)
		}
	case *ast.IncDecStmt:
		id, _ := ast.Unparen(n.X).(*ast.Ident)
		v, _ := q.p.Info.Uses[id].(*types.Var)
		slot, ok := q.slots[v]
		if !ok || v == q.index {
			return nil, "fixed table may only update its own integer locals"
		}
		kind, _ := externalFixedIntType(v.Type())
		increment := uint64(1)
		if n.Tok == token.DEC {
			increment = ^uint64(0)
		}
		return func(m *externalFixedMachine) string {
			if !m.charge(1) {
				return "fixed table operation budget exceeded"
			}
			m.locals[slot] = kind.wrap(m.locals[slot] + increment)
			return ""
		}, ""
	case *ast.ForStmt:
		if !inner && n.Init == nil && n.Post == nil && n.Cond != nil {
			return q.loop(n)
		}
		return nil, "fixed table wants simple guarded inner integer loops"
	}
	return nil, "fixed table may only update its own locals and current row fields"
}

func (q *externalFixedProgram) assign(a *ast.AssignStmt, inner bool) (externalFixedStep, string) {
	info := q.p.Info
	begin := q.nodes
	value := q.value(a.Rhs[0], 0)
	if value == nil {
		return nil, "fixed table requires a bounded integer expression over its own locals"
	}
	cost := q.nodes - begin + 1
	if sel, ok := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr); ok {
		ix := externalFixedTableScalarRead(q.p, q.table, sel)
		if inner || a.Tok != token.ASSIGN || ix == nil || !externalInitSameVar(q.p, ix.Index, q.index) {
			return nil, "fixed table may only initialize fields of the current row"
		}
		field, _ := info.Selections[sel].Obj().(*types.Var)
		i := externalFixedTableField(q.record, field)
		if i < 0 || q.fields&(uint32(1)<<i) != 0 {
			return nil, "fixed table must initialize every field exactly once"
		}
		q.fields |= uint32(1) << i
		return func(m *externalFixedMachine) string {
			if !m.charge(cost) {
				return "fixed table operation budget exceeded"
			}
			v, ok := value(m.locals)
			if !ok {
				return "fixed table has a negative shift count"
			}
			m.row[i] = v
			return ""
		}, ""
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	v, _ := info.ObjectOf(id).(*types.Var)
	slot, local := q.slots[v]
	if a.Tok == token.DEFINE && !inner && v != nil && id.Name != "_" && !q.names[id.Name] {
		if _, ok := externalFixedIntType(v.Type()); ok && info.Defs[id] == v {
			slot, local = len(q.slots), true
			q.slots[v], q.names[id.Name] = slot, true
		}
	}
	if !local || v == q.index {
		return nil, "fixed table may only update its own integer locals without shadowing"
	}
	kind, _ := externalFixedIntType(v.Type())
	op := externalFixedAssignmentOp(a.Tok)
	if a.Tok != token.DEFINE && a.Tok != token.ASSIGN && op == token.ILLEGAL {
		return nil, "fixed table has an unproved local integer operation"
	}
	signedCount := externalFixedSignedShiftCount(info, a.Rhs[0])
	return func(m *externalFixedMachine) string {
		if !m.charge(cost) {
			return "fixed table operation budget exceeded"
		}
		next, ok := value(m.locals)
		if !ok || !externalFixedShiftOK(op, signedCount, next) {
			return "fixed table has a negative shift count"
		}
		if op != token.ILLEGAL {
			next = kind.apply(op, m.locals[slot], next)
		}
		m.locals[slot] = next
		return ""
	}, ""
}

func (q *externalFixedProgram) loop(n *ast.ForStmt) (externalFixedStep, string) {
	begin := q.nodes
	condition := q.guard(n.Cond)
	if condition == nil {
		return nil, "fixed table needs a checked inner integer comparison"
	}
	cost := q.nodes - begin + 1
	steps, reason := q.compile(n.Body, true)
	if reason != "" {
		return nil, reason
	}
	return func(m *externalFixedMachine) string {
		// All inputs are concrete. Execute the pure operations with Go
		// integer semantics and require the guard to become false for
		// every admitted row, under both local and global work limits.
		for i := 0; ; i++ {
			if !m.charge(cost) {
				return "fixed table operation budget exceeded"
			}
			more, ok := condition(m.locals)
			if !ok {
				return "fixed table has a negative shift count"
			}
			if !more {
				return ""
			}
			if i == externalFixedGuardLimit {
				return "fixed table inner loop did not terminate within its bound"
			}
			for _, step := range steps {
				if reason := step(m); reason != "" {
					return reason
				}
			}
		}
	}, ""
}

func evaluateExternalFixedTable(p *Package, table, index *types.Var, body *ast.BlockStmt, seed []uint64, row *types.Struct, rows int) ([]uint64, string) {
	program := &externalFixedProgram{
		p: p, table: table, index: index, record: row,
		slots: map[*types.Var]int{index: 0}, names: map[string]bool{index.Name(): true},
	}
	steps, reason := program.compile(body, false)
	if reason != "" {
		return nil, reason
	}
	if program.fields != uint32(1)<<len(seed)-1 {
		return nil, "fixed table must initialize every field of every row"
	}
	values := make([]uint64, rows*len(seed))
	copy(values, seed)
	m := externalFixedMachine{locals: make([]uint64, len(program.slots)), left: externalFixedInitBudget}
	for i := 1; i < rows; i++ {
		clear(m.locals)
		m.locals[0] = uint64(i)
		m.row = values[i*len(seed) : (i+1)*len(seed)]
		for _, step := range steps {
			if reason := step(&m); reason != "" {
				return nil, reason
			}
		}
	}
	return values, ""
}
