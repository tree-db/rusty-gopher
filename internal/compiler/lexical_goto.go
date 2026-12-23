package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type lexicalGotoRegion struct {
	label *types.Label
	stmts []ast.Stmt
}

type lexicalGotoPlan struct {
	prefix  []ast.Stmt
	regions []lexicalGotoRegion
	jumps   map[*ast.BranchStmt]int
}

// A dispatch target is separate from the Go loop's break/continue targets.
// In particular, taking a Go goto must not run a Go for statement's post.
type lexicalGotoBinding struct {
	plan                 *lexicalGotoPlan
	emitted              map[*ast.BranchStmt]bool
	state, dispatch, typ string
}

// Existing specialized emitters pass subsequences to seq. Only admit a
// complete checked source block: an apparent label in a projected tail does
// not justify moving declarations or relocating jumps outside that tail.
func (e Emitter) lexicalGotoOwner(stmts []ast.Stmt) (*ast.BlockStmt, bool) {
	if len(stmts) == 0 {
		return nil, false
	}
	hasLabel := false
	for _, s := range stmts {
		if _, ok := s.(*ast.LabeledStmt); ok {
			hasLabel = true
			break
		}
	}
	if !hasLabel {
		return nil, false
	}
	matches := func(b *ast.BlockStmt) bool {
		if b == nil || len(b.List) != len(stmts) || b.List[0] != stmts[0] {
			return false
		}
		for i, s := range stmts {
			if s != b.List[i] {
				return false
			}
		}
		return true
	}

	var owner *ast.BlockStmt
	functionBody := false
	for _, f := range e.p.Files {
		if f.Pos() > stmts[0].Pos() || f.End() < stmts[len(stmts)-1].End() {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if owner != nil {
				return false
			}
			switch s := n.(type) {
			case *ast.FuncDecl:
				if matches(s.Body) {
					owner, functionBody = s.Body, true
					return false
				}
			case *ast.FuncLit:
				return false
			case *ast.BlockStmt:
				if matches(s) {
					owner = s
					return false
				}
			}
			return true
		})
		if owner != nil {
			break
		}
	}
	return owner, functionBody
}

func planLexicalGoto(block *ast.BlockStmt, info *types.Info) *lexicalGotoPlan {
	if block == nil || info == nil {
		return nil
	}
	labels := map[*types.Label]int{}
	direct := map[*ast.LabeledStmt]*types.Label{}
	first := len(block.List)
	for i, stmt := range block.List {
		site, _ := stmt.(*ast.LabeledStmt)
		if site == nil {
			continue
		}
		label, _ := info.Defs[site.Label].(*types.Label)
		if label == nil || site.Stmt == nil || labels[label] != 0 {
			return nil
		}
		// A single backward restart on an actual labeled Go loop is
		// a distinct compiler route, not a lexical label region.
		switch site.Stmt.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SelectStmt, *ast.LabeledStmt:
			return nil
		}
		labels[label], direct[site] = len(labels)+1, label
		if i < first {
			first = i
		}
	}
	if len(direct) == 0 || len(direct) > 32 {
		return nil
	}

	parents := parentNodes(block)
	jumps, used := map[*ast.BranchStmt]int{}, map[*types.Label]bool{}
	for i, stmt := range block.List {
		valid := true
		ast.Inspect(stmt, func(n ast.Node) bool {
			if !valid || n == nil {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SelectStmt:
				valid = false
				return false
			case *ast.LabeledStmt:
				valid = direct[x] != nil
				return valid
			case *ast.BranchStmt:
				want, _ := info.Uses[x.Label].(*types.Label)
				if x.Tok == token.GOTO {
					to := labels[want]
					if to == 0 || !lexicalGotoSynchronousPath(block, x, parents) {
						valid = false
						return false
					}
					jumps[x], used[want] = to, true
					if i < first {
						first = i
					}
				} else if x.Label != nil && labels[want] != 0 {
					valid = false
					return false
				}
			}
			return true
		})
		if !valid {
			return nil
		}
	}
	if len(jumps) == 0 || len(used) != len(labels) {
		return nil
	}

	p := &lexicalGotoPlan{prefix: block.List[:first], regions: make([]lexicalGotoRegion, len(labels)+1), jumps: jumps}
	current := 0
	for _, stmt := range block.List[first:] {
		if site, ok := stmt.(*ast.LabeledStmt); ok {
			label := direct[site]
			current = labels[label]
			p.regions[current].label = label
			stmt = site.Stmt
		}
		// Never move Go declarations across Rust match arms. The ordinary
		// lexical prefix keeps live shared bindings; nested control body
		// locals are still emitted inside their original child scopes.
		switch s := stmt.(type) {
		case *ast.DeclStmt:
			return nil
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				return nil
			}
		}
		p.regions[current].stmts = append(p.regions[current].stmts, stmt)
	}
	return p
}

// A source branch must execute in the same Rust frame as the dispatcher.
// A range (or a specialized nested loop) can enter a generated callback;
// continuing a Rust outer label from that callback would not be valid.
// Ordinary surrounding for loops still get their own for-post/body frame.
func lexicalGotoSynchronousPath(owner *ast.BlockStmt, site *ast.BranchStmt, parents map[ast.Node]ast.Node) bool {
	for node := parents[site]; node != owner; node = parents[node] {
		switch node.(type) {
		case *ast.BlockStmt, *ast.IfStmt, *ast.LabeledStmt,
			*ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.CaseClause:
		default:
			return false
		}
	}
	return true
}

func lexicalGotoFallsThrough(region lexicalGotoRegion) bool {
	for i := len(region.stmts) - 1; i >= 0; i-- {
		switch s := region.stmts[i].(type) {
		case *ast.EmptyStmt:
			continue
		case *ast.ReturnStmt:
			return false
		case *ast.BranchStmt:
			if s.Tok == token.GOTO || s.Tok == token.BREAK || s.Tok == token.CONTINUE {
				return false
			}
		}
		return true
	}
	return true
}

func (e Emitter) lexicalGotoBranch(stmt *ast.BranchStmt) string {
	if here := e.lexicalGoto; here != nil {
		if n, owned := here.plan.jumps[stmt]; owned {
			here.emitted[stmt] = true
			return fmt.Sprintf("%s = %s::Region%d;\ncontinue %s;\n", here.state, here.typ, n, here.dispatch)
		}
	}
	return ""
}

func (e Emitter) lexicalGotoSequence(stmts []ast.Stmt, ret types.Type) (string, bool) {
	if e.c.rustLayout != nil || e.lexicalGoto != nil {
		return "", false
	}
	block, functionBody := e.lexicalGotoOwner(stmts)
	// Whole functions returning values need an independent terminating
	// dispatcher proof. A nested block may fall through to its parent.
	if block == nil || (functionBody && ret != nil) {
		return "", false
	}
	plan := planLexicalGoto(block, e.p.Info)
	if plan == nil {
		return "", false
	}
	pos := block.Pos()
	here := &lexicalGotoBinding{
		plan: plan, emitted: make(map[*ast.BranchStmt]bool, len(plan.jumps)),
		state: fmt.Sprintf("_go_goto_state_%d", pos),
		typ: fmt.Sprintf("GoGotoState%d", pos), dispatch: fmt.Sprintf("'go_goto_dispatch_%d", pos),
	}
	child := e
	child.lexicalGoto = here
	var b strings.Builder
	b.WriteString(e.seq(plan.prefix, ret))
	fmt.Fprintf(&b, "enum %s {", here.typ)
	for j := range plan.regions {
		fmt.Fprintf(&b, "Region%d,", j)
	}
	fmt.Fprintf(&b, "}\nlet mut %s = %s::Region0;\n%s: loop {\nmatch %s {\n", here.state, here.typ, here.dispatch, here.state)
	for j, region := range plan.regions {
		fmt.Fprintf(&b, "%s::Region%d => {\n", here.typ, j)
		if region.label != nil {
			fmt.Fprintf(&b, "// Go label %s\n", region.label.Name())
		}
		b.WriteString(child.seq(region.stmts, ret))
		if lexicalGotoFallsThrough(region) {
			if j+1 < len(plan.regions) {
				fmt.Fprintf(&b, "%s = %s::Region%d;\n", here.state, here.typ, j+1)
			} else {
				fmt.Fprintf(&b, "break %s;\n", here.dispatch)
			}
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n}\n")
	var missing *ast.BranchStmt
	for branch := range plan.jumps {
		if !here.emitted[branch] && (missing == nil || branch.Pos() < missing.Pos()) {
			missing = branch
		}
	}
	if missing != nil {
		e.reject(missing, "lexical goto lost a checked branch during emission")
	}
	return b.String(), true
}
