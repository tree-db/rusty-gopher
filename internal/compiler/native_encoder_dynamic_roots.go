package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Exact root argument census, not a data-production claim. The real
// selected command must close the argument provenance at every call
// below, including error methods, Preview forwarding, and any recursive
// child that the private writer visits.
type nativeEncoderRootCall struct {
	pkg *Package
	file *ast.File
	callee *types.Func
	call *ast.CallExpr
	arg ast.Expr
}

type nativeEncoderDynamicRoots struct {
	compiler *Compiler
	init *closedPackageInitPlan
	source *nativeEncoderFallbackFmtProspect
	encode *types.Func
	entry map[*types.Func]int // actual formal used as the dynamic operand
	dynamic []nativeEncoderRootCall
	strings []nativeEncoderRootCall
	children []nativeEncoderRootCall
}

func encoderRootEnclosingDecl(parents map[ast.Node]ast.Node,n ast.Node) *ast.FuncDecl {
	for x:=parents[n];x!=nil;x=parents[x] {
		switch q:=x.(type) {
		case *ast.FuncDecl: return q
		case *ast.FuncLit: return nil // no unchecked callback escape
		}
	}
	return nil
}

func encoderRootSelection(p *Package,call *ast.CallExpr) *types.Func {
	if p==nil || call==nil || call.Ellipsis.IsValid() { return nil }
	s,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s==nil { return nil }
	m:=p.Info.Selections[s]
	if m==nil || m.Kind()!=types.MethodVal { return nil }
	fn,_:=m.Obj().(*types.Func)
	return fn
}

// Match the actual selected identifier occurrence to one immediate call.
// A function value, method expression, differently imported function or
// escaping callback is deliberately not certified by this root census.
func nativeEncoderDirectRootCall(p *Package,parents map[ast.Node]ast.Node,id *ast.Ident,fn *types.Func) *ast.CallExpr {
	if p==nil || id==nil || fn==nil || p.Info.Uses[id]!=fn { return nil }
	var fun ast.Expr=id
	s,_:=parents[id].(*ast.SelectorExpr)
	if s!=nil && s.Sel==id {
		if m:=p.Info.Selections[s];m!=nil {
			if m.Kind()!=types.MethodVal || m.Obj()!=fn { return nil }
		} else {
			binding,_:=logicalID(p.Info,s.X,false).(*types.PkgName)
			if fn.Type().(*types.Signature).Recv()!=nil || binding==nil || binding.Imported()!=fn.Pkg() { return nil }
		}
		fun=s
	} else if fn.Pkg()!=p.Type || fn.Type().(*types.Signature).Recv()!=nil {
		return nil
	}
	host:=fixtureOuter(fun,parents)
	call,_:=parents[host].(*ast.CallExpr)
	if call==nil || call.Fun!=host || call.Ellipsis.IsValid() ||
		len(call.Args)!=fn.Type().(*types.Signature).Params().Len() { return nil }
	return call
}

func encoderRootStringMethod(p *Package,plan *closedEncoderFallback,owner *types.Named) *types.Func {
	if plan==nil || plan.switchSite==nil { return nil }
	var out *types.Func
	for _, raw:=range plan.switchSite.Body.List {
		arm,_:=raw.(*ast.CaseClause)
		if arm==nil || len(arm.List)!=1 || !types.Identical(p.Info.TypeOf(arm.List[0]),types.Typ[types.String]) { continue }
		if len(arm.Body)!=1 || out!=nil { return nil }
		stmt,_:=arm.Body[0].(*ast.ExprStmt)
		if stmt==nil { return nil }
		call:=logicalCall(stmt.X)
		fn:=encoderRootSelection(p,call)
		if fn==nil || len(call.Args)!=1 || logicalID(p.Info,call.Args[0],false)!=p.Info.Implicits[arm] ||
			!encoderOwnedPtr(fn.Type().(*types.Signature).Recv().Type(),owner) { return nil }
		out=fn
	}
	return out
}

func nativeEncoderImmediateBoxCall(p *Package,parents map[ast.Node]ast.Node,lit *ast.CompositeLit) *ast.CallExpr {
	x:=fixtureOuter(lit,parents)
	a,_:=parents[x].(*ast.UnaryExpr)
	if a==nil || a.Op!=token.AND || a.X!=x { return nil }
	host:=fixtureOuter(a,parents)
	sel,_:=parents[host].(*ast.SelectorExpr)
	if sel==nil || sel.X!=host { return nil }
	fun:=fixtureOuter(sel,parents)
	call,_:=parents[fun].(*ast.CallExpr)
	if call==nil || call.Fun!=fun || call.Ellipsis.IsValid() || len(call.Args)!=1 { return nil }
	return call
}

func (c *Compiler) prepareNativeEncoderDynamicRoots(init *closedPackageInitPlan,order []*Package,
	source *nativeEncoderFallbackFmtProspect) *nativeEncoderDynamicRoots {
	if c==nil || source==nil || !source.owns(c,source.pkg,source.file,source.spec) ||
		init==nil || init.stockTestOnly || c.closedPackageInit!=nil && c.closedPackageInit!=init ||
		len(order)!=len(c.pkgs) || len(order)==0 || order[len(order)-1]==nil || order[len(order)-1].Name!="main" {
		return nil
	}
	core,d:=source.pkg,source.domain
	if d==nil || d.owners==nil || d.owners.owner==nil || d.preview==nil { return nil }
	owner:=d.owners.owner
	encode:=encoderRootSelection(core,d.preview.encode)
	shape:=planClosedEncoderFallback(core,d,nil,false)
	if encode==nil || shape==nil || encode.Pkg()!=core.Type || encode.Type().(*types.Signature).Params().Len()!=1 ||
		shape.argument!=encode.Type().(*types.Signature).Params().At(0) {
		return nil
	}
	stringsMethod:=encoderRootStringMethod(core,shape,owner)
	if stringsMethod==nil || stringsMethod==encode { return nil }
	out:=&nativeEncoderDynamicRoots{compiler:c,init:init,source:source,encode:encode,entry:make(map[*types.Func]int)}
	stringEntries:=make(map[*types.Func]int)
	boxCalls:=make(map[*ast.CallExpr]bool)
	families:=make(map[encoderWriterFamily]int)
	var limited *types.Func
	for _,f:=range core.Files {
		parents:=parentNodes(f)
		for n:=range ast.Preorder(f) {
			lit,_:=n.(*ast.CompositeLit)
			box,ok:=d.owners.boxes[lit]
			if !ok { continue }
			call:=nativeEncoderImmediateBoxCall(core,parents,lit)
			method:=encoderRootSelection(core,call)
			decl:=encoderRootEnclosingDecl(parents,lit)
			if call==nil || method==nil || decl==nil || decl.Recv!=nil || decl.Body==nil { return nil }
			fn,_:=core.Info.Defs[decl.Name].(*types.Func)
			if fn==nil || fn.Pkg()!=core.Type || fn.Parent()!=core.Type.Scope() || core.Type.Scope().Lookup(fn.Name())!=fn { return nil }
			sig:=fn.Type().(*types.Signature)
			if sig.Recv()!=nil || sig.Variadic() || sig.TypeParams().Len()!=0 { return nil }
			if _,yes:=out.entry[fn];yes { return nil }
			if _,yes:=stringEntries[fn];yes { return nil }
			ix:=0
			switch {
			case method==encode && box.family==encoderWriterBuffer:
				if sig.Params().Len()!=1 || sig.Results().Len()!=2 || !goBytes(sig.Results().At(0).Type()) ||
					!goError(sig.Results().At(1).Type()) { return nil }
			case method==encode && box.family==encoderWriterBuilder:
				if sig.Params().Len()!=1 || sig.Results().Len()!=1 ||
					!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]) { return nil }
			case method==encode && box.family==encoderWriterLocal:
				if decl!=d.preview.declaration || sig.Params().Len()!=2 || sig.Results().Len()!=1 ||
					!goBytes(sig.Results().At(0).Type()) || !types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int]) { return nil }
				limited=fn
			case method==stringsMethod && box.family==encoderWriterBuilder:
				if sig.Params().Len()!=2 || sig.Results().Len()!=0 ||
					!types.Identical(sig.Params().At(1).Type(),types.Typ[types.String]) ||
					logicalID(core.Info,box.expression,false)!=sig.Params().At(0) { return nil }
				ix=1
				stringEntries[fn]=ix
			default:return nil
			}
			if logicalID(core.Info,call.Args[0],false)!=sig.Params().At(ix) { return nil }
			if method==encode {
				if !exactRecursiveEmptyInterface(sig.Params().At(ix).Type()) { return nil }
				out.entry[fn]=ix
			}
			families[box.family]++
			boxCalls[call]=true
		}
	}
	if limited==nil || len(boxCalls)!=len(d.owners.boxes) || len(out.entry)!=3 || len(stringEntries)!=1 ||
		families[encoderWriterBuffer]!=1 || families[encoderWriterBuilder]!=2 || families[encoderWriterLocal]!=1 {
		return nil
	}

	// The real bounded writer is reached through one ordinary public
	// forwarding function. Establish that function's exact original
	// first-statement operand before collecting all of its own callers.
	var wrapper *types.Func
	for _,f:=range core.Files {
		parents:=parentNodes(f)
		for n:=range ast.Preorder(f) {
			id,_:=n.(*ast.Ident)
			if id==nil || core.Info.Uses[id]!=limited { continue }
			call:=nativeEncoderDirectRootCall(core,parents,id,limited)
			decl:=encoderRootEnclosingDecl(parents,id)
			if call==nil || decl==nil || decl.Body==nil || len(decl.Body.List)==0 || wrapper!=nil { return nil }
			_,first:=logicalInitCall(core.Info,decl.Body.List[0])
			fn,_:=core.Info.Defs[decl.Name].(*types.Func)
			if first!=call || fn==nil || fn.Pkg()!=core.Type || fn.Parent()!=core.Type.Scope() { return nil }
			sig:=fn.Type().(*types.Signature)
			if sig.Recv()!=nil || sig.Variadic() || sig.Params().Len()!=1 || sig.Results().Len()!=1 ||
				!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
				!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]) ||
				logicalID(core.Info,call.Args[0],false)!=sig.Params().At(0) {
				return nil
			}
			wrapper=fn
		}
	}
	if wrapper==nil { return nil }
	if _,yes:=out.entry[wrapper];yes { return nil }
	out.entry[wrapper]=0
	seenPkg:=make(map[*Package]bool)
	seenUses:=make(map[*ast.Ident]bool)
	seenBox:=make(map[*ast.CallExpr]bool)
	for _,p:=range order {
		if p==nil || p.Type==nil || p.Info==nil || seenPkg[p] || p.ForTest!="" || c.selectedInitPackage(p.Type)!=p {
			return nil
		}
		seenPkg[p]=true
		for i,f:=range p.Files {
			if f==nil || !c.explicitInitSelectedFile(p,i,f) { return nil }
			parents:=parentNodes(f)
			for n:=range ast.Preorder(f) {
				id,_:=n.(*ast.Ident)
				if id==nil { continue }
				fn,_:=p.Info.Uses[id].(*types.Func)
				ix,isDynamic:=out.entry[fn]
				if !isDynamic {
					ix,isDynamic=stringEntries[fn]
					if isDynamic {
						call:=nativeEncoderDirectRootCall(p,parents,id,fn)
						if call==nil || !types.Identical(types.Default(p.Info.TypeOf(call.Args[ix])),types.Typ[types.String]) { return nil }
						out.strings=append(out.strings,nativeEncoderRootCall{p,f,fn,call,call.Args[ix]})
						seenUses[id]=true
						continue
					}
					if fn!=encode { continue }
				}
				call:=nativeEncoderDirectRootCall(p,parents,id,fn)
				if call==nil || ix>=len(call.Args) { return nil }
				seenUses[id]=true
				row:=nativeEncoderRootCall{p,f,fn,call,call.Args[ix]}
				if fn!=encode {
					out.dynamic=append(out.dynamic,row);continue
				}
				if p!=core { return nil }
				if boxCalls[call] { seenBox[call]=true;out.dynamic=append(out.dynamic,row);continue }
				if !nativeEncoderRecursiveChild(core,d,parents,call) { return nil }
				out.children=append(out.children,row)
			}
		}
		for id,obj:=range p.Info.Uses {
			fn,_:=obj.(*types.Func)
			_,a:=out.entry[fn];_,b:=stringEntries[fn]
			if (a||b||fn==encode) && !seenUses[id] { return nil }
		}
	}
	// String-only box invokes encodeString, never encode. All three
	// actual dynamic construction args and both recursive visits remain.
	if !seenPkg[core] || len(seenBox)!=3 || len(out.children)!=2 || len(out.dynamic)<=3 || len(out.strings)==0 { return nil }
	return out
}

func nativeEncoderRecursiveChild(core *Package,d *closedEncoderGoPanicDomain,parents map[ast.Node]ast.Node,call *ast.CallExpr) bool {
	if d==nil || d.owners==nil { return false }
	return nativeEncoderRecursiveChildForOwner(core,d.owners.owner,d.mapSnapshot,parents,call)
}

func nativeEncoderRecursiveChildForOwner(core *Package,owner *types.Named,snapshot *closedEncoderMapSnapshot,
	parents map[ast.Node]ast.Node,call *ast.CallExpr) bool {
	if owner==nil || call==nil || len(call.Args)!=1 || snapshot==nil { return false }
	var r *ast.RangeStmt
	for n:=parents[call];n!=nil;n=parents[n] {
		if _,nested:=n.(*ast.FuncLit);nested { return false }
		if rr,ok:=n.(*ast.RangeStmt);ok { r=rr;break }
		if _,end:=n.(*ast.FuncDecl);end { break }
	}
	if r==nil || r.Tok!=token.DEFINE { return false }
	value,_:=logicalID(core.Info,r.Value,true).(*types.Var)
	if value==nil { return false }
	if r==snapshot.out {
		field,selection:=logicalSelector(core.Info,call.Args[0],types.FieldVal,nil)
		return field!=nil && selection!=nil && !selection.Indirect() &&
			selection.Obj()==snapshot.fields.Field(1) &&
			logicalID(core.Info,field.X,false)==value
	}
	decl:=encoderRootEnclosingDecl(parents,call)
	if decl==nil { return false }
	fn,_:=core.Info.Defs[decl.Name].(*types.Func)
	if fn==nil { return false }
	sig:=fn.Type().(*types.Signature)
	return sig.Recv()!=nil && encoderOwnedPtr(sig.Recv().Type(),owner) && sig.Params().Len()==1 &&
		ordinaryAnyCollectionTag(sig.Params().At(0).Type())=="Array" &&
		logicalID(core.Info,r.X,false)==sig.Params().At(0) &&
		logicalID(core.Info,call.Args[0],false)==value
}
