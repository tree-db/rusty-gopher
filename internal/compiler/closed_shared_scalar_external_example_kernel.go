package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Discover the actual selected external source's one retained local wrapper,
// constructed through the same typed producer at a second scalar
// instantiation. No specific upstream module, record, method or root name
// is used for this permission.
func (q *closedSharedValueUnitKernel) prepareExternalSharedByteUnit(c *Compiler, ext *Package) bool {
	if c==nil||q==nil||q.owner==nil||q.decl==nil||q.layout==nil||ext==nil||
		ext.externalOwner!=q.owner||ext.ForTest!=q.owner.ImportPath||len(ext.Files)!=1||
		q.byteLayout!=nil||q.externalRoot!=nil {return false}
	file,p:=ext.Files[0],q.owner
	roots:=c.testFileRoots(ext,file)
	if len(roots)!=1||roots[0].Kind!="example" {return false}
	root:=roots[0].decl
	if root==nil||root.Body==nil||len(root.Body.List)!=3 {return false}
	_,raw:=listAssign(root.Body.List[0],token.DEFINE)
	lit,_:=ast.Unparen(raw).(*ast.CompositeLit)
	if lit==nil||len(lit.Elts)!=1 {return false}
	kv,_:=lit.Elts[0].(*ast.KeyValueExpr)
	if kv==nil {return false}
	ctor:=sharedValueSliceConstructorCall(kv.Value)
	if ctor==nil{return false}
	origin,_:=sharedValueGenericFunction(ext,ctor.Fun,3)
	if origin==nil||origin.Pkg()!=p.Type {return false}

	// The external method and provider setter must be the physically
	// selected typed call origins of the next two source statements.
	selected:=func(s ast.Stmt)*types.Func {
		call:=externalSharedValueExprCall(s)
		if call==nil{return nil}
		x,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if x==nil{return nil}
		sel:=ext.Info.Selections[x]
		if sel==nil||sel.Kind()!=types.MethodVal||sel.Indirect()||len(sel.Index())!=1{return nil}
		f,_:=sel.Obj().(*types.Func)
		if f==nil{return nil}
		return f.Origin()
	}
	setter,printer:=selected(root.Body.List[1]),selected(root.Body.List[2])
	if setter==nil||setter.Pkg()!=p.Type||printer==nil||printer.Pkg()!=ext.Type {return false}

	t,err:=types.Instantiate(nil,q.layout.named.Origin(),[]types.Type{types.Typ[types.Uint8]},true)
	if err!=nil{return false}
	layout:=checkedConcreteSharedScalarSliceValue(t)
	if layout==nil||types.Identical(layout.named,q.layout.named) {return false}
	var production *ast.File
	for _,f:=range p.Files {
		for _,raw:=range f.Decls {
			g,_:=raw.(*ast.GenDecl)
			if g==nil||g.Tok!=token.TYPE {continue}
			for _,spec:=range g.Specs {
				if spec==q.decl {if production!=nil{return false};production=f}
			}
		}
	}
	if production==nil{return false}
	symbol:=q.symbol+"_uint8"
	spec:=c.prepareSharedValueUnitSpecialization(p,production,layout,symbol)
	j:=spec.jagged[origin]
	ex:=prepareExternalSharedValueExample(ext,p,root,j,spec.bodies,setter,printer)
	if ex==nil {return false}
	var record *ast.TypeSpec
	var body *ast.FuncDecl
	for _,raw:=range file.Decls {
		switch d:=raw.(type) {
		case *ast.GenDecl:
			if d.Tok!=token.TYPE {continue}
			for _,raw:=range d.Specs {
				s,_:=raw.(*ast.TypeSpec)
				if s!=nil&&ext.Info.Defs[s.Name]==ex.layout.named.Obj() {
					if record!=nil{return false};record=s
				}
			}
		case *ast.FuncDecl:
			f,_:=ext.Info.Defs[d.Name].(*types.Func)
			if f!=nil&&f.Origin()==printer {if body!=nil{return false};body=d}
		}
	}
	if record==nil||body==nil||body.Body==nil{return false}

	// Two distinct zero-operand integer property readers feed the
	// original counted loops. Their source order is enough; no Width or
	// Height spelling is necessary because every actual bound evaluates
	// its own original checked method. The concrete two-coordinate byte
	// observation has a separate typed signature and body.
	available:=map[*types.Func]bool{}
	for d,b:=range spec.bodies {
		f,_:=p.Info.Defs[d.Name].(*types.Func)
		if f!=nil&&b.code!="" {available[f.Origin()]=true}
	}
	var extents []*types.Func
	var cell *types.Func
	valid:=true
	ast.Inspect(body.Body,func(n ast.Node)bool {
		if !valid{return false}
		call,_:=n.(*ast.CallExpr)
		if call==nil{return true}
		sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel==nil{return true}
		m:=ext.Info.Selections[sel]
		if m==nil||m.Kind()!=types.MethodVal||!types.Identical(m.Recv(),layout.named){return true}
		f,_:=m.Obj().(*types.Func)
		sig,_:=m.Type().(*types.Signature)
		if f==nil||!available[f.Origin()]||m.Indirect()||len(m.Index())!=1||sig==nil||sig.Variadic()||
			sig.Results().Len()!=1||sig.Params().Len()!=len(call.Args) {valid=false;return false}
		f=f.Origin()
		switch {
		case len(call.Args)==0&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]):
			for _,prior:=range extents {if prior==f{return true}}
			extents=append(extents,f)
			valid=len(extents)<=2
		case len(call.Args)==2&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.Uint8])&&
			types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])&&types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int]):
			valid=cell==nil||cell==f;cell=f
		default:valid=false
		}
		return valid
	})
	if !valid||len(extents)!=2||cell==nil {return false}
	prepared:=prepareExternalBoardPrinter(c,ex,p,body,extents[0],extents[1],cell,spec.bodies,symbol)
	if prepared==nil{return false}
	e:=Emitter{c:c,p:ext}
	if !e.preparedSharedSliceOrder(root.Body)||!e.preparedSharedSliceOrder(body.Body) {return false}
	exampleBody:=renderPreparedExternalBoardExample(prepared,ex,j,setter)
	recordBody:=ex.layout.rustDecl(prepared.record)
	if exampleBody==""||recordBody=="" {return false}
	// Commit only after the whole second producer and actual external
	// root (including its sole printer call target) are checked. The
	// ordinary int specialization remains unchanged in each source leaf.
	for d,b:=range spec.leaves {
		prior:=q.leaves[d]
		if prior.code==""||prior.extraPrivateSymbol!=""||b.code==""||
			b.privateSymbol!=""&&b.privateSymbol==prior.privateSymbol {return false}
	}
	for d,b:=range spec.leaves {
		prior:=q.leaves[d]
		prior.code+=b.code
		prior.extraPrivateSymbol=b.privateSymbol
		q.leaves[d]=prior
	}
	q.byteLayout,q.byteSymbol=layout,symbol
	q.externalRecordSpec,q.externalRecordCode,q.externalRoot=record,recordBody,root
	q.leaves[body]=sharedSliceEmission{code:prepared.source}
	// The ordinary example collector will separately bind the actual
	// go/doc output expectation and wrap this source body exactly once.
	q.leaves[root]=sharedSliceEmission{code:exampleBody}
	q.panicsText=q.panicsText||spec.panicsText
	q.builderText=true
	q.builderByte=true
	return true
}
