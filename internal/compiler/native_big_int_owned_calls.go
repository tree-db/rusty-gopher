package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// All dependencies refer to the same typed Go AST as the explicit startup
// graph. These are prepared tickets, not installed Rust flags. A bare shape
// census cannot be reused as approval for a native operation.
type nativeBigIntOwners struct {
	payloads map[*Package]*ordinaryAnyPayloadInstall
	binary   map[*types.Func]*ordinaryBinaryAnyPlan
	writer   *closedEncoderWriterPlan // typed proposal only; final proof must match
}

type nativeBigIntOwnedCalls struct {
	shapes *nativeBigIntShapes
	calls  map[*ast.CallExpr]nativeBigIntCallProof
	sinks  map[*ast.CallExpr]*nativeBigIntScratchConsumer // physical outer call
}

type nativeBigIntOwnershipRejection struct {
	where  ast.Node
	detail string
}

func nativeBigIntWordOperand(p *Package, raw ast.Expr, want types.Type) bool {
	if x := p.Info.Types[raw].Value; x != nil {
		return x.Kind() == constant.Int && types.Identical(p.Info.TypeOf(raw), want)
	}
	if nativeBigIntLocal(p, raw, want) != nil {
		return true
	}
	cast, _ := ast.Unparen(raw).(*ast.CallExpr)
	if cast == nil || len(cast.Args) != 1 || cast.Ellipsis.IsValid() ||
		!types.Identical(p.Info.TypeOf(cast), want) || !p.Info.Types[cast.Fun].IsType() {
		return false
	}
	f, _ := ast.Unparen(cast.Fun).(*ast.Ident)
	if f == nil {
		return false
	}
	kind := "int64"
	if types.Identical(want, types.Typ[types.Uint64]) {
		kind = "uint64"
	}
	if p.Info.Uses[f] != types.Universe.Lookup(kind) {
		return false
	}
	from := p.Info.TypeOf(cast.Args[0])
	if from == nil || nativeBigIntLocal(p, cast.Args[0], from) == nil {
		return false
	}
	basic, _ := types.Unalias(from).(*types.Basic)
	return basic != nil && basic.Info()&types.IsInteger != 0 &&
		(basic.Info()&types.IsUnsigned != 0) == (kind == "uint64")
}

// A fresh SetString can discard the receiver on a false result only when
// the original suffix uses the exact success binding. Its String producer
// is either an ordinary byte-preserving Go string or the checked original
// json.Number.String method on the same canonical nominal carrier.
func nativeBigIntOwnedDecimal(p *Package, fact nativeBigIntCallProof, call *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
	text := stockBigIntFreshDecimalInput(p, fact.provider, call)
	if text == nil {
		return false
	}
	out := fixtureOuter(call, parents)
	assign, _ := parents[out].(*ast.AssignStmt)
	if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 || assign.Rhs[0] != out {
		return false
	}
	branch, _ := parents[assign].(*ast.IfStmt)
	if branch == nil || branch.Init != assign || branch.Else != nil {
		return false
	}
	saved, _ := assign.Lhs[0].(*ast.Ident)
	okID, _ := assign.Lhs[1].(*ast.Ident)
	on, _ := ast.Unparen(branch.Cond).(*ast.Ident)
	if saved == nil || saved.Name == "_" || okID == nil || on == nil {
		return false
	}
	result, _ := p.Info.Defs[saved].(*types.Var)
	ok, _ := p.Info.Defs[okID].(*types.Var)
	if result == nil || ok == nil || !types.Identical(result.Type(), stockBigIntPointer(fact.provider)) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) || p.Info.Uses[on] != ok {
		return false
	}
	if val := p.Info.Types[text].Value; val != nil {
		return val.Kind() == constant.String
	}
	if nativeBigIntLocal(p, text, types.Typ[types.String]) != nil {
		return true
	}
	raw, _ := ast.Unparen(text).(*ast.CallExpr)
	if raw == nil || len(raw.Args) != 0 || raw.Ellipsis.IsValid() {
		return false
	}
	sel, _ := ast.Unparen(raw.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return false
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		!exactOrdinaryJSONNumber(m.Recv()) || nativeBigIntLocal(p, sel.X, m.Recv()) == nil {
		return false
	}
	f, _ := m.Obj().(*types.Func)
	return f != nil && f.Name() == "String" && f.Pkg() != nil && f.Pkg().Path() == "encoding/json" &&
		f.Origin() == f && exactCallSignatureTypes(f.Type().(*types.Signature), nil, []types.Type{types.Typ[types.String]})
}

func nativeBigIntOwnedScratch(candidate *nativeBigIntScratchConsumer, writer *closedEncoderWriterPlan) bool {
	if candidate == nil || candidate.owner == nil || candidate.method == nil || candidate.call == nil {
		return false
	}
	if candidate.writerField == nil {
		// A direct method already snapshots the exact local pointer
		// before its argument expressions; the C envelope keeps that
		// snapshot, the real append and the passive trailing header.
		return candidate.trailingBytes != nil
	}
	// The receiver census is pure, does not depend on an installed
	// Writer, and is not itself a proof of Preview panic semantics.
	if writer == nil || writer.owner == nil || !encoderOwnedPtr(candidate.owner.Type(), writer.owner) ||
		candidate.owner.Pkg() != writer.owner.Obj().Pkg() || candidate.writerField != writer.writer ||
		candidate.scratch != writer.scratch || candidate.trailingBytes != nil {
		return false
	}
	w, ok := writer.calls[candidate.call]
	return ok && w.field == ast.Unparen(candidate.selector.X) && w.method == candidate.method
}

func nativeBigIntPreparedCallbacks(p *Package, plans map[*types.Func]*ordinaryBinaryAnyPlan) map[*ast.FuncLit]bool {
	allowed := map[*ast.FuncLit]bool{}
	for f, plan := range plans {
		if plan == nil || plan.pkg != p || plan.fn != f {
			continue
		}
		for _, args := range plan.calls {
			for _, arg := range args {
				if arg.lit != nil {
					allowed[arg.lit] = true
				}
			}
		}
	}
	return allowed
}

func nativeBigIntUntakenCallback(call *ast.CallExpr, parents map[ast.Node]ast.Node, approved map[*ast.FuncLit]bool) bool {
	for n := parents[call]; n != nil; n = parents[n] {
		if f, ok := n.(*ast.FuncLit); ok && !approved[f] {
			return true
		}
	}
	return false
}

func (c *Compiler) proveNativeBigIntOwnedCalls(order []*Package, deps nativeBigIntOwners) (*nativeBigIntOwnedCalls, *nativeBigIntOwnershipRejection) {
	shapes := proposeNativeBigIntShapes(order)
	out := &nativeBigIntOwnedCalls{
		shapes: shapes, calls: map[*ast.CallExpr]nativeBigIntCallProof{},
		sinks: map[*ast.CallExpr]*nativeBigIntScratchConsumer{},
	}
	for _, p := range order {
		if p == nil || p.Type == nil || p.Info == nil {
			return nil, &nativeBigIntOwnershipRejection{detail: "native Int requires the complete checked production graph"}
		}
		literals := nativeBigIntPreparedCallbacks(p, deps.binary)
		for _, file := range p.Files {
			parents := parentNodes(file)
			var problem *nativeBigIntOwnershipRejection
			ast.Inspect(file, func(n ast.Node) bool {
				if problem != nil {
					return false
				}
				call, _ := n.(*ast.CallExpr)
				fact, known := shapes.calls[call]
				if !known {
					return true
				}
				if fact.pkg != p || fact.provider == nil {
					problem = &nativeBigIntOwnershipRejection{call, "native Int operation lost its original typed owner"}
					return false
				}
				carrier := deps.payloads[p]
				ptr := stockBigIntPointer(fact.provider)
				if ptr == nil || carrier == nil || carrier.pkg != p || carrier.roles.bigInt == nil ||
					!types.Identical(carrier.roles.bigInt, ptr) {
					problem = &nativeBigIntOwnershipRejection{call, "native Int operation needs its package's exact prepared payload carrier"}
					return false
				}
				if nativeBigIntUntakenCallback(call, parents, literals) {
					problem = &nativeBigIntOwnershipRejection{call, "native Int operation needs its original closed callback owner"}
					return false
				}
				if fact.target == nil {
					if !stockBigIntNewExpr(p, call, fact.provider) {
						problem = &nativeBigIntOwnershipRejection{call, "native Int construction lost its exact fresh receiver"}
						return false
					}
				} else {
					switch fact.target.Name() {
					case "NewInt", "SetUint64":
						want := types.Type(types.Typ[types.Int64])
						if fact.target.Name() == "SetUint64" {
							want = types.Typ[types.Uint64]
						}
						if len(call.Args) != 1 || !nativeBigIntWordOperand(p, call.Args[0], want) {
							problem = &nativeBigIntOwnershipRejection{call, "native Int constructor needs one exact passive Go word operand"}
						}
					case "SetString":
						if !nativeBigIntOwnedDecimal(p, fact, call, parents) {
							problem = &nativeBigIntOwnershipRejection{call, "native Int decimal construction needs a guarded success and owned raw string"}
						}
					case "Append":
						writer := shapes.consumers[call]
						if !nativeBigIntOwnedScratch(writer, deps.writer) {
							problem = &nativeBigIntOwnershipRejection{call, "native Int live append needs the exact original ordered writer recipient"}
						} else {
							out.sinks[writer.call] = writer
						}
					case "Cmp", "Sign", "String", "IsInt64", "Int64", "Abs", "Neg", "Add", "Sub", "Mul", "DivMod", "Rem":
						// The typed proposal for these names contains only
						// original local pointer reads and, where required,
						// the checked exact fresh receiver/guard. The
						// closed app's enclosing order checks still run.
					default:
						problem = &nativeBigIntOwnershipRejection{call, "native Int operation has no closed production lowering"}
					}
				}
				if problem != nil {
					return false
				}
				out.calls[call] = fact
				return true
			})
			if problem != nil {
				return nil, problem
			}
		}
	}
	if len(out.calls) == 0 || checkNativeBigIntProgram(c, order, out.calls) == nil {
		return nil, &nativeBigIntOwnershipRejection{detail: "not every original math/big binding and operation has a complete native ledger"}
	}
	return out, nil
}

// Prepare the complete native provider together with its operand ledger.
// The phase owner may now test import/order against this private program;
// it must not publish it until all other prepared roles are ready.
func (c *Compiler) prepareOwnedNativeBigIntProgram(order []*Package, deps nativeBigIntOwners, goRoot string) (*preparedNativeBigIntProgram, *nativeBigIntOwnershipRejection) {
	ledger, unproved := c.proveNativeBigIntOwnedCalls(order, deps)
	if unproved != nil {
		return nil, unproved
	}
	out := c.prepareNativeBigIntProgram(order, ledger.shapes, ledger.calls, goRoot)
	if out == nil {
		return nil, &nativeBigIntOwnershipRejection{detail: "native Int requires its exact Go provider and approved append profile"}
	}
	out.program.sinks = ledger.sinks
	out.program.sinkCallees = make(map[ast.Expr]*nativeBigIntScratchConsumer, len(ledger.sinks))
	for call, site := range ledger.sinks {
		out.program.sinkCallees[call.Fun] = site
		if site.writerField != nil {
			out.writerShape = deps.writer
		}
	}
	return out, nil
}

// Check one exact outer [Fun, Args...] group, even while the program is
// only prepared. No child group borrows this exception. In particular the
// caller must still walk the scratch view, arguments and enclosing code.
func (e Emitter) nativeBigIntStagedScratchGroup(prog *nativeBigIntProgram, group []ast.Expr) bool {
	if prog == nil || len(group) == 0 || e.p == nil || e.test {
		return false
	}
	site := prog.sinkCallees[group[0]]
	if site == nil || site.owner.Pkg() != e.p.Type || site.call.Fun != group[0] || len(group) != len(site.call.Args)+1 {
		return false
	}
	for i, arg := range site.call.Args {
		if group[i+1] != arg {
			return false
		}
	}
	return true
}

// This exact outer call must be checked before the ordinary D Writer
// dispatch. The local concrete receiver uses the existing method emitter's
// owned receiver snapshot and lexical argument evaluation. The interface
// receiver clones its live Writer header before evaluating the same scratch.
func (e Emitter) emitNativeBigIntScratchConsumer(n *ast.CallExpr) string {
	q := e.c.nativeBigInt
	if q == nil || n == nil || !e.production() || e.genericName != "" {
		return ""
	}
	site := q.sinks[n]
	if site == nil {
		return ""
	}
	m := e.p.Info.Selections[site.selector]
	if site.owner.Pkg() != e.p.Type || m == nil || m.Obj() != site.method {
		e.reject(n, "native Int scratch consumer lost its original receiver")
	}
	if site.writerField == nil {
		return e.methodCall(n, site.selector, m)
	}
	field, _ := ast.Unparen(site.selector.X).(*ast.SelectorExpr)
	if field == nil {
		e.reject(n, "native Int scratch consumer lost its original Writer slot")
	}
	base, slot, ok := e.pointerPlace(field)
	if !ok || slot == "" {
		e.reject(n, "native Int scratch consumer requires the retained Writer field")
	}
	receiver := "{ let _g_bigint_writer_ptr = " + base +
		"; _g_bigint_writer_ptr.with(|_g_bigint_owner| _g_bigint_owner" + slot + ".clone()) }"
	appendRust := e.eval(site.appendSite.call, types.NewSlice(types.Typ[types.Uint8]))
	code := renderNativeBigIntScratchConsumption(site, receiver, appendRust, "",
		func(receiver, bytes, trailing string) string {
			return e.renderClosedEncoderWriterInvocation(n, receiver, bytes, trailing)
		})
	if code == "" {
		e.reject(n, "native Int scratch consumer lacks its live Writer renderer")
	}
	return code
}
