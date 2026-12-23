package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The original int field is addressable through one private pointer owner.
// Store a per-owner Ptr<i64> for the projection, never a Ptr of a copied
// integer or a borrow of the containing record across getContents.
type logicalDecoderLinePlan struct {
	ticket      *logicalDecoderFieldTicket
	owner       *types.Named
	field       *types.Var
	receiver    *types.Var
	address     *ast.UnaryExpr
	add         *ast.AssignStmt
	composite   *ast.CompositeLit
	currentRead *ast.SelectorExpr
	syntax      *ast.TypeAssertExpr
	offsetAddr  *ast.UnaryExpr
	lineLocal   *types.Var
	offsetLocal *types.Var
}

func logicalLineVar(info *types.Info, x ast.Expr, def bool) *types.Var {
	v, _ := logicalID(info, x, def).(*types.Var)
	return v
}

func logicalTakeAddress(x ast.Expr) *ast.UnaryExpr {
	a, _ := ast.Unparen(x).(*ast.UnaryExpr)
	if a == nil || a.Op != token.AND {
		return nil
	}
	return a
}

func logicalPointerBasic(t types.Type, k types.BasicKind) bool {
	if t == nil {
		return false
	}
	p, _ := types.Unalias(t).(*types.Pointer)
	return p != nil && types.Identical(p.Elem(), types.Typ[k])
}

// Pair the actual stock SyntaxError.Offset address with the original
// owning iterator's line address, and ensure the variable aliases never
// travel except through the checked original getContents arguments.
func planLogicalDecoderLine(p *Package, ticket *logicalDecoderFieldTicket) *logicalDecoderLinePlan {
	if p == nil || p.Info == nil || p.Type == nil || ticket == nil || ticket.consumer == nil ||
		ticket.contents == nil || len(ticket.contents.Args) != 2 || len(ticket.errorOutputs) != 1 {
		return nil
	}
	info := p.Info
	var owner *types.Named
	for _, source := range ticket.producers {
		r, _ := types.Unalias(info.TypeOf(source.record)).(*types.Named)
		if r == nil || owner != nil && r != owner {
			return nil
		}
		owner = r
	}
	if owner == nil {
		return nil
	}
	parents := make(map[ast.Node]ast.Node)
	for _, gofile := range p.Files {
		for n, up := range parentNodes(gofile) {
			parents[n] = up
		}
	}
	var f *ast.FuncDecl
	for n := ast.Node(ticket.consumer); n != nil; n = parents[n] {
		if decl, ok := n.(*ast.FuncDecl); ok {
			f = decl
			break
		}
	}
	if f == nil || f.Body == nil || info.Defs[f.Name] == nil {
		return nil
	}
	sig, _ := info.Defs[f.Name].Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !logicalPtr(sig.Recv().Type(), owner) {
		return nil
	}
	receiver := sig.Recv()
	off, line := logicalLineVar(info, ticket.contents.Args[0], false), logicalLineVar(info, ticket.contents.Args[1], false)
	if off == nil || line == nil || !logicalPointerBasic(off.Type(), types.Int64) || !logicalPointerBasic(line.Type(), types.Int) {
		return nil
	}
	_, composite := logicalAddrRecord(ticket.errorOutputs[0].payload)
	if composite == nil || len(composite.Elts) != 4 || logicalCall(composite.Elts[1]) != ticket.contents {
		return nil
	}
	read, selected := logicalSelector(info, composite.Elts[2], types.FieldVal, receiver)
	if read == nil || !types.Identical(info.TypeOf(read), types.Typ[types.Int]) {
		return nil
	}
	field, _ := selected.Obj().(*types.Var)
	if field == nil || field.Exported() || !field.IsField() {
		return nil
	}
	constructors := make(map[*ast.CompositeLit]bool)
	for _, row := range ticket.producers {
		constructors[row.record] = true
		for _, e := range row.record.Elts {
			kv, _ := e.(*ast.KeyValueExpr)
			if kv == nil || logicalID(info, kv.Key, false) == field {
				return nil // both original fields start as zero-valued private slots
			}
		}
	}
	out := &logicalDecoderLinePlan{ticket: ticket, owner: owner, field: field, receiver: receiver,
		composite: composite, currentRead: read, lineLocal: line, offsetLocal: off}
	allowed := map[*ast.Ident]bool{read.Sel: true}
	var pair *ast.AssignStmt
	for n := range ast.Preorder(f.Body) {
		a, _ := n.(*ast.AssignStmt)
		if a == nil {
			continue
		}
		if a.Tok == token.ADD_ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			slot, sel := logicalSelector(info, a.Lhs[0], types.FieldVal, receiver)
			if slot != nil && sel.Obj() == field {
				if out.add != nil || logicalStockFunc(info, logicalCall(a.Rhs[0]), "bytes", "Count") == nil {
					return nil
				}
				out.add, allowed[slot.Sel] = a, true
			}
		}
		if a.Tok != token.ASSIGN || len(a.Lhs) != 2 || len(a.Rhs) != 2 ||
			logicalID(info, a.Lhs[0], false) != off || logicalID(info, a.Lhs[1], false) != line {
			continue
		}
		lineAddr, offAddr := logicalTakeAddress(a.Rhs[1]), logicalTakeAddress(a.Rhs[0])
		if lineAddr == nil || offAddr == nil || pair != nil {
			return nil
		}
		projection, pick := logicalSelector(info, lineAddr.X, types.FieldVal, receiver)
		syntaxField, picked := logicalSelector(info, offAddr.X, types.FieldVal, nil)
		if projection == nil || pick.Obj() != field || syntaxField == nil || !logicalPointerBasic(info.TypeOf(offAddr), types.Int64) ||
			!liveFileStockPtr(picked.Recv(), "encoding/json", "SyntaxError") || picked.Obj().Name() != "Offset" {
			return nil
		}
		blk, _ := parents[a].(*ast.BlockStmt)
		arm, _ := parents[blk].(*ast.IfStmt)
		if blk == nil || arm == nil || arm.Body != blk || arm.Else != nil || len(blk.List) != 2 || blk.List[1] != a {
			return nil
		}
		init, _ := arm.Init.(*ast.AssignStmt)
		if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 {
			return nil
		}
		take, _ := ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
		payload := logicalLineVar(info, init.Lhs[0], true)
		okName := logicalLineVar(info, init.Lhs[1], true)
		if take == nil || take.Type == nil || !liveFileStockPtr(info.TypeOf(take.Type), "encoding/json", "SyntaxError") ||
			payload == nil || okName == nil || logicalID(info, arm.Cond, false) != okName ||
			logicalID(info, syntaxField.X, false) != payload || !info.Types[take].HasOk() {
			return nil
		}
		pullAssign, _ := parents[fixtureOuter(ticket.consumer, parents)].(*ast.AssignStmt)
		if pullAssign == nil || len(pullAssign.Lhs) != 2 ||
			logicalID(info, take.X, false) != logicalID(info, pullAssign.Lhs[1], true) {
			return nil
		}
		update, _ := blk.List[0].(*ast.AssignStmt)
		if update == nil || update.Tok != token.SUB_ASSIGN || len(update.Lhs) != 1 || len(update.Rhs) != 1 {
			return nil
		}
		_, destination := logicalSelector(info, update.Lhs[0], types.FieldVal, payload)
		_, originalOffset := logicalSelector(info, update.Rhs[0], types.FieldVal, receiver)
		if destination == nil || destination.Obj() != picked.Obj() || originalOffset == nil ||
			originalOffset.Obj() == field || !types.Identical(originalOffset.Type(), types.Typ[types.Int64]) {
			return nil
		}
		pair, out.address, out.offsetAddr, out.syntax = a, lineAddr, offAddr, take
		allowed[projection.Sel] = true
	}
	if out.address == nil || out.add == nil || pair == nil {
		return nil
	}
	// The only lexical declarations initialize both pointer locals to nil;
	// non-syntax diagnostics retain that pair and never use a fake offset.
	declared := 0
	for id, defined := range info.Defs {
		if defined == line || defined == off {
			v, _ := parents[id].(*ast.ValueSpec)
			if v == nil || v.Type == nil || len(v.Names) != 1 || len(v.Values) != 0 || v.Pos() >= pair.Pos() {
				return nil
			}
			declared++
		}
	}
	if declared != 2 {
		return nil
	}
	twoUses := map[*ast.Ident]bool{}
	for _, e := range []ast.Expr{pair.Lhs[0], pair.Lhs[1], ticket.contents.Args[0], ticket.contents.Args[1]} {
		id, _ := ast.Unparen(e).(*ast.Ident)
		if id == nil {
			return nil
		}
		twoUses[id] = true
	}
	for id, used := range info.Uses {
		if (used == field && !allowed[id]) || ((used == off || used == line) && !twoUses[id]) {
			return nil
		}
	}
	for _, gofile := range p.Files {
		for n := range ast.Preorder(gofile) {
			switch x := n.(type) {
			case *ast.StarExpr:
				if !info.Types[x].IsType() && info.TypeOf(x) == owner {
					return nil // a Go copy must not alias the projected slot
				}
			case *ast.CompositeLit:
				if info.TypeOf(x) == owner && !constructors[x] {
					return nil
				}
			case *ast.Ident:
				if info.Uses[x] == receiver {
					h := fixtureOuter(x, parents)
					s, _ := parents[h].(*ast.SelectorExpr)
					if s == nil || s.X != h {
						return nil // no owner rebind or retention from this method
					}
				}
			}
		}
	}
	return out
}

// These are only the exact already-proved slot representations. Type and
// constructor admission still require the real Decoder/Reader owner and
// one physical path shared by all line uses. No generic projection support.
func renderLogicalDecoderLineSlot(receiverRust, fieldRust string) string {
	return "{ let _g_json_line_owner = " + receiverRust +
		"; _g_json_line_owner.with(|_g_json_record| _g_json_record." + fieldRust + ".clone()) }"
}

func renderLogicalDecoderLineRead(slotRust string) string {
	return "(" + slotRust + ").with(|_g_json_line| *_g_json_line)"
}

func renderLogicalDecoderLineAdd(slotRust, rhsRust string) string {
	return "{ let _g_json_line_slot = " + slotRust +
		"; let _g_json_line_delta = " + rhsRust +
		"; _g_json_line_slot.with_mut(|_g_json_line| *_g_json_line = (*_g_json_line).wrapping_add(_g_json_line_delta)); }"
}
