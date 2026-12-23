package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The original index-name arm supplies one ordinary string to its real code
// record without rewriting the query. The same opcode also permits other
// dynamic keys; do not infer that every instruction payload is a string.
type nativeWordIndexNameProducer struct {
	pkg       *Package
	named     *types.Var
	query     *types.Func
	compile   *types.Func
	operation *types.Const
	nameRet   *ast.ReturnStmt
	emit      *ast.CallExpr
	record    *ast.CompositeLit
}

func prepareNativeWordIndexNameProducer(p *Package, word *ordinaryWordRecordPlan, op *types.Const,
	query, compile, appendCode *types.Func, name *types.Var,
) *nativeWordIndexNameProducer {
	if p == nil || p.Info == nil || p.Type == nil || word == nil || word.pkg != p ||
		word.owner == nil || word.payload == nil || word.discriminant == nil ||
		op == nil || op.Pkg() != p.Type || !types.Identical(op.Type(), word.discriminant.Type()) ||
		query == nil || compile == nil || appendCode == nil || query.Pkg() != p.Type ||
		compile.Pkg() != p.Type || appendCode.Pkg() != p.Type ||
		name == nil || !name.IsField() || !types.Identical(name.Type(), types.Typ[types.String]) {
		return nil
	}
	qSig, _ := query.Type().(*types.Signature)
	cSig, _ := compile.Type().(*types.Signature)
	if qSig == nil || cSig == nil || qSig.Recv() == nil || cSig.Recv() == nil ||
		qSig.Variadic() || cSig.Variadic() || qSig.Params().Len() != 0 || qSig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(qSig.Results().At(0).Type()) || cSig.Params().Len() != 2 ||
		!types.Identical(cSig.Params().At(1).Type(), qSig.Recv().Type()) {
		return nil
	}
	var source, writer *ast.FuncDecl
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok {
				switch p.Info.Defs[d.Name] {
				case query:
					if source != nil {
						return nil
					}
					source = d
				case compile:
					if writer != nil {
						return nil
					}
					writer = d
				}
			}
		}
	}
	if source == nil || writer == nil || source.Body == nil || writer.Body == nil ||
		len(source.Body.List) < 1 || len(writer.Body.List) < 1 {
		return nil
	}
	named, _ := source.Body.List[0].(*ast.IfStmt)
	if named == nil || named.Init != nil || named.Body == nil || len(named.Body.List) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(named.Cond).(*ast.BinaryExpr)
	ret, _ := named.Body.List[0].(*ast.ReturnStmt)
	if cmp == nil || cmp.Op != token.NEQ || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	read, _ := ast.Unparen(cmp.X).(*ast.SelectorExpr)
	same, _ := ast.Unparen(ret.Results[0]).(*ast.SelectorExpr)
	empty := p.Info.Types[cmp.Y].Value
	if read == nil || same == nil || empty == nil || empty.Kind() != constant.String ||
		constant.StringVal(empty) != "" || nativeVMEntryDirectField(p, read, qSig.Recv()) != name ||
		nativeVMEntryDirectField(p, same, qSig.Recv()) != name {
		return nil
	}

	fast, _ := writer.Body.List[0].(*ast.IfStmt)
	if fast == nil || fast.Else != nil || fast.Body == nil || len(fast.Body.List) != 4 {
		return nil
	}
	init := nativeVMF64Assignment(fast.Init, token.DEFINE, 1, 1)
	cond, _ := ast.Unparen(fast.Cond).(*ast.BinaryExpr)
	if init == nil || cond == nil || cond.Op != token.NEQ {
		return nil
	}
	kID, _ := ast.Unparen(init.Lhs[0]).(*ast.Ident)
	k, _ := p.Info.Defs[kID].(*types.Var)
	get, _ := ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	null, _ := ast.Unparen(cond.Y).(*ast.Ident)
	if k == nil || !exactRecursiveEmptyInterface(k.Type()) || get == nil || len(get.Args) != 0 ||
		!nativeVMWireStackRef(p, nativeVMNamedIndexMethodReceiver(p, get, query), cSig.Params().At(1)) ||
		!nativeVMWireStackRef(p, cond.X, k) || null == nil || p.Info.Uses[null] != types.Universe.Lookup("nil") {
		return nil
	}
	emit, _ := fast.Body.List[2].(*ast.ExprStmt)
	if emit == nil {
		return nil
	}
	call, _ := ast.Unparen(emit.X).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!nativeVMWireStackRef(p, nativeVMNamedIndexMethodReceiver(p, call, appendCode), cSig.Recv()) {
		return nil
	}
	address, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND {
		return nil
	}
	lit, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 2 || !types.Identical(p.Info.TypeOf(lit), word.owner) {
		return nil
	}
	var marker, key *ast.Ident
	for _, part := range lit.Elts {
		kv, _ := part.(*ast.KeyValueExpr)
		if kv == nil {
			return nil
		}
		field, _ := ast.Unparen(kv.Key).(*ast.Ident)
		rhs, _ := ast.Unparen(kv.Value).(*ast.Ident)
		switch p.Info.Uses[field] {
		case word.discriminant:
			marker = rhs
		case word.payload:
			key = rhs
		default:
			return nil
		}
	}
	if marker == nil || key == nil || p.Info.Uses[marker] != op || p.Info.Uses[key] != k {
		return nil
	}
	condKey, _ := ast.Unparen(cond.X).(*ast.Ident)
	seen := 0
	for node := range ast.Preorder(fast.Body) {
		if id, ok := node.(*ast.Ident); ok && p.Info.Uses[id] == k {
			if id != key {
				return nil // a rewritten/rebound key needs separate proof
			}
			seen++
		}
	}
	if condKey == nil || seen != 1 {
		return nil
	}
	return &nativeWordIndexNameProducer{
		pkg: p, named: name, query: query, compile: compile, operation: op,
		nameRet: ret, emit: call, record: lit,
	}
}

func nativeVMNamedIndexMethodReceiver(p *Package, call *ast.CallExpr, fn *types.Func) ast.Expr {
	_, sel, obj := ordinaryNormalizeBoundCall(p, call)
	if sel == nil || obj != fn {
		return nil
	}
	return sel.X
}
