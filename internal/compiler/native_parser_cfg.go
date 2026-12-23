package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeParserBlock struct {
	label *types.Label
	body  []ast.Stmt
}

// The generated parser has top-level labels and shared prologue state.
// Keep its real grammar actions, typed token/stack and control edges;
// only translate the checked lexical label transitions to Rust blocks.
type nativeParserCFG struct {
	parser  *nativeParserInterfaces
	decl    *ast.FuncDecl
	recv    *types.Var
	clear   *types.Var
	cleanup *ast.DeferStmt
	before  []ast.Stmt
	after   []ast.Stmt
	blocks  []nativeParserBlock
	entry   *types.Label
	targets map[*ast.BranchStmt]*types.Label
	labels  map[*types.Label]bool
}

func prepareNativeParserCFG(parser *nativeParserInterfaces) *nativeParserCFG {
	if parser == nil || parser.p == nil || parser.p.Info == nil || parser.parser == nil || parser.dispatch == nil {
		return nil
	}
	p := parser.p
	d := logicalDecl(p, parser.dispatch)
	sig, _ := parser.dispatch.Type().(*types.Signature)
	if d == nil || d.Body == nil || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), types.NewPointer(parser.parser)) ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	q := &nativeParserCFG{parser: parser, decl: d, recv: sig.Recv(),
		targets: make(map[*ast.BranchStmt]*types.Label), labels: make(map[*types.Label]bool)}
	var prefix []ast.Stmt
	for _, n := range d.Body.List {
		if l, _ := n.(*ast.LabeledStmt); l != nil {
			id, _ := p.Info.Defs[l.Label].(*types.Label)
			if id == nil || q.labels[id] || l.Stmt == nil {
				return nil
			}
			if _, nextLabel := l.Stmt.(*ast.LabeledStmt); nextLabel {
				return nil
			}
			q.labels[id] = true
			q.blocks = append(q.blocks, nativeParserBlock{id, []ast.Stmt{l.Stmt}})
		} else if len(q.blocks) == 0 {
			prefix = append(prefix, n)
		} else {
			tail := &q.blocks[len(q.blocks)-1]
			tail.body = append(tail.body, n)
		}
	}
	if len(q.blocks) == 0 || len(prefix) < 2 {
		return nil
	}
	jump, _ := prefix[len(prefix)-1].(*ast.BranchStmt)
	if jump == nil || jump.Tok != token.GOTO || jump.Label == nil {
		return nil
	}
	q.entry, _ = p.Info.Uses[jump.Label].(*types.Label)
	if !q.labels[q.entry] || !q.prepareCleanup(prefix[:len(prefix)-1]) || !q.checkLocalBlocks() {
		return nil
	}
	for _, body := range [][]ast.Stmt{q.before, q.after} {
		for _, n := range body {
			for x := range ast.Preorder(n) {
				if a, _ := x.(*ast.BranchStmt); a != nil && a.Tok == token.GOTO {
					return nil
				}
			}
		}
	}
	for _, b := range q.blocks {
		for _, n := range b.body {
			for x := range ast.Preorder(n) {
				switch s := x.(type) {
				case *ast.FuncLit, *ast.LabeledStmt, *ast.DeferStmt, *ast.GoStmt:
					return nil
				case *ast.BranchStmt:
					if s.Tok != token.GOTO {
						if s.Label != nil {
							return nil
						}
						continue
					}
					if s.Label == nil {
						return nil
					}
					dest, _ := p.Info.Uses[s.Label].(*types.Label)
					if !q.labels[dest] {
						return nil
					}
					q.targets[s] = dest
				}
			}
		}
	}
	tail := q.blocks[len(q.blocks)-1].body
	if len(q.targets) == 0 || !q.terminal(tail[len(tail)-1]) {
		return nil
	}
	return q
}

func (q *nativeParserCFG) prepareCleanup(prefix []ast.Stmt) bool {
	p := q.parser.p
	for i, n := range prefix {
		d, _ := n.(*ast.DeferStmt)
		if d == nil {
			continue
		}
		if q.cleanup != nil || d.Call == nil || len(d.Call.Args) != 0 || d.Call.Ellipsis.IsValid() {
			return false
		}
		f, _ := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
		if f == nil || f.Body == nil || len(f.Body.List) != 3 || !nativeVMRootScopeFnType(p.Info.TypeOf(f), nil) {
			return false
		}
		locals := map[*types.Var]bool{}
		for _, j := range []int{0, 2} {
			a := nativeVMF64Assignment(f.Body.List[j], token.ASSIGN, 1, 1)
			if a == nil || !nativeVMEntryInt(p, a.Rhs[0], -1) {
				return false
			}
			v := ordinaryIteratorVariable(p.Info, a.Lhs[0])
			if v == nil || locals[v] || !types.Identical(v.Type(), types.Typ[types.Int]) {
				return false
			}
			locals[v] = true
		}
		write := nativeVMF64Assignment(f.Body.List[1], token.ASSIGN, 1, 1)
		if write == nil || !nativeVMEntryInt(p, write.Rhs[0], -1) {
			return false
		}
		char := nativeVMEntryDirectField(p, write.Lhs[0], q.recv)
		if char == nil || !types.Identical(char.Type(), types.Typ[types.Int]) {
			return false
		}
		// The two locals are unaddressed scratch, and this is the
		// sole original defer/closure. On exit only the receiver's
		// real Lookahead state outlives this function.
		escapes, found := false, false
		for x := range ast.Preorder(q.decl.Body) {
			switch a := x.(type) {
			case *ast.FuncLit:
				if a != f {
					escapes = true
				}
			case *ast.UnaryExpr:
				if a.Op == token.AND && locals[ordinaryIteratorVariable(p.Info, a.X)] {
					escapes = true
				}
			case *ast.DeferStmt:
				if a != d {
					escapes = true
				}
			case *ast.AssignStmt:
				if a.Pos() >= d.Pos() {
					continue
				}
				if a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 &&
					nativeVMEntryDirectField(p, a.Lhs[0], q.recv) == char && nativeVMEntryInt(p, a.Rhs[0], -1) {
					found = true
				}
			}
		}
		if escapes || !found {
			return false
		}
		q.cleanup, q.clear, q.before, q.after = d, char, prefix[:i], prefix[i+1:]
	}
	return q.cleanup != nil && nativeCompilerHeaderStableReceiver(p, q.decl.Body, q.recv)
}

func (q *nativeParserCFG) checkLocalBlocks() bool {
	p := q.parser.p
	locals := map[*types.Var]int{}
	for i, b := range q.blocks {
		for _, n := range b.body {
			for x := range ast.Preorder(n) {
				id, _ := x.(*ast.Ident)
				if id == nil {
					continue
				}
				v, _ := p.Info.Defs[id].(*types.Var)
				if v != nil && !v.IsField() {
					if old := locals[v]; old != 0 && old != i+1 {
						return false
					}
					locals[v] = i + 1
				}
			}
		}
	}
	for i, b := range q.blocks {
		for _, n := range b.body {
			for x := range ast.Preorder(n) {
				id, _ := x.(*ast.Ident)
				if id == nil {
					continue
				}
				v, _ := p.Info.Uses[id].(*types.Var)
				if from := locals[v]; from != 0 && from != i+1 {
					return false
				}
			}
		}
	}
	return true
}

func (q *nativeParserCFG) terminal(stmt ast.Stmt) bool {
	if _, ok := stmt.(*ast.ReturnStmt); ok {
		return true
	}
	j, _ := stmt.(*ast.BranchStmt)
	return j != nil && q.targets[j] != nil
}

const nativeParserStateLabel = "'go_parser_cfg"
const nativeParserStateType = "GoParserState"
const nativeParserStateSlot = "_g_parser_state"

func nativeParserState(id *types.Label) string {
	return nativeParserStateType + "::B_" + name(id.Name())
}

func (q *nativeParserCFG) rustBranch(s *ast.BranchStmt) string {
	if q == nil || s == nil || q.targets[s] == nil {
		return ""
	}
	return nativeParserStateSlot + " = " + nativeParserState(q.targets[s]) + "; continue " + nativeParserStateLabel + ";\n"
}

type nativeParserCFGReady struct {
	source *nativeParserCFG
	parser *nativeParserInterfaceEmission
}

func (q *nativeParserCFG) finish(parser *nativeParserInterfaceEmission,
	ownsCleanup func(*Package, *types.Func, *types.Var, *types.Var, *ast.DeferStmt) bool) *nativeParserCFGReady {
	if q == nil || parser == nil || parser.source != q.parser || ownsCleanup == nil ||
		!ownsCleanup(q.parser.p, q.parser.dispatch, q.recv, q.clear, q.cleanup) {
		return nil
	}
	return &nativeParserCFGReady{q, parser}
}

func (q *nativeParserCFGReady) ownsFunction(e Emitter, f *types.Func) bool {
	return q != nil && q.source != nil && q.parser.active(e) && f == q.source.parser.dispatch &&
		!e.slots[q.source.recv] && e.ptrElem(q.source.recv.Type()) != nil
}

func (q *nativeParserCFGReady) branch(e Emitter, n *ast.BranchStmt) string {
	if q == nil || !q.ownsFunction(e, q.source.parser.dispatch) {
		return ""
	}
	return q.source.rustBranch(n)
}

// Emit the original function body with its only actual finalizer once.
// Do not hold a borrow of the receiver while the grammar runs, and do
// not collapse the generated parser into parsing particular queries.
func (q *nativeParserCFGReady) body(e Emitter, f *types.Func) string {
	if !q.ownsFunction(e, f) {
		return ""
	}
	s := q.source
	ret := types.Typ[types.Int]
	var b strings.Builder
	b.WriteString("#[cfg(not(panic = \"unwind\"))] compile_error!(\"Go parser cleanup requires panic=unwind\");\n")
	b.WriteString(e.seq(s.before, ret))
	b.WriteString("#[allow(non_camel_case_types)] enum " + nativeParserStateType + " { ")
	for _, arm := range s.blocks {
		b.WriteString("B_" + name(arm.label.Name()) + ", ")
	}
	b.WriteString("}\nlet _g_parser_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| -> i64 {\n")
	b.WriteString(e.seq(s.after, ret))
	b.WriteString("let mut " + nativeParserStateSlot + " = " + nativeParserState(s.entry) + ";\n")
	b.WriteString(nativeParserStateLabel + ": loop { match " + nativeParserStateSlot + " {\n")
	for i, arm := range s.blocks {
		b.WriteString(nativeParserState(arm.label) + " => {\n")
		b.WriteString(e.seq(arm.body, ret))
		if !s.terminal(arm.body[len(arm.body)-1]) && i+1 < len(s.blocks) {
			b.WriteString(nativeParserStateSlot + " = " + nativeParserState(s.blocks[i+1].label) + "; continue " +
				nativeParserStateLabel + ";\n")
		}
		b.WriteString("}\n")
	}
	b.WriteString("} }\n}));\n")
	e.c.usesPtr = true
	b.WriteString(e.object(s.recv, s.recv.Name()) + ".with_mut(|p| p." + name(s.clear.Name()) + " = -1);\n")
	b.WriteString("match _g_parser_result { Ok(value) => value, Err(panic) => std::panic::resume_unwind(panic) }\n")
	return b.String()
}
