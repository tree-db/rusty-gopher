package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Discover the selected producer roles from concrete method calls of
// the original typed root. Method names, file names and package names
// do not grant a role. Ambiguous same-signature operations stay outside
// this closed caller rather than being assigned a hard-coded role.
func selectedRectangularRoles(p *Package, root *ast.FuncDecl, layout *concreteSharedScalarSliceValue,
	bodies map[*ast.FuncDecl]preparedSharedValueSliceBody) (rectangularSharedRoles, bool) {
	var roles rectangularSharedRoles
	if root==nil||root.Body==nil||layout==nil {return roles,false}
	known:=map[*types.Func]bool{}
	for d,body:=range bodies {
		f,_:=p.Info.Defs[d.Name].(*types.Func)
		if f!=nil&&body.code!="" {known[f.Origin()]=true}
	}
	okay:=true
	bind:=func(slot **types.Func,f *types.Func) {
		if *slot!=nil&&(*slot).Origin()!=f.Origin() {okay=false;return}
		*slot=f.Origin()
	}
	ast.Inspect(root.Body,func(n ast.Node)bool {
		if !okay{return false}
		call,_:=n.(*ast.CallExpr)
		if call==nil{return true}
		sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel==nil{return true}
		pick:=p.Info.Selections[sel]
		if pick==nil||pick.Kind()!=types.MethodVal||!types.Identical(pick.Recv(),layout.named) {return true}
		fn,_:=pick.Obj().(*types.Func)
		sig,_:=pick.Type().(*types.Signature)
		if fn==nil||sig==nil||!known[fn.Origin()]||pick.Indirect()||len(pick.Index())!=1||
			sig.Variadic()||call.Ellipsis.IsValid()||sig.Params().Len()!=len(call.Args)||sig.Results().Len()>1 {
			okay=false;return false
		}
		for i:=0;i<sig.Params().Len();i++ {
			if !types.Identical(sig.Params().At(i).Type(),types.Typ[types.Int]) {okay=false;return false}
		}
		var result types.Type
		if sig.Results().Len()==1 {result=sig.Results().At(0).Type()}
		switch {
		case len(call.Args)==1&&result!=nil&&types.Identical(result,plainMatrixSeedSlice(1)): bind(&roles.row,fn)
		case len(call.Args)==3&&result!=nil&&types.Identical(result,plainMatrixSeedSlice(1)): bind(&roles.span,fn)
		case len(call.Args)==2&&result!=nil&&types.Identical(result,types.Typ[types.Int]): bind(&roles.get,fn)
		case len(call.Args)==0&&result!=nil&&types.Identical(result,types.Typ[types.String]): bind(&roles.stringer,fn)
		case len(call.Args)==0&&result!=nil&&types.Identical(result,layout.named): bind(&roles.copy,fn)
		case len(call.Args)==3&&result==nil: bind(&roles.set,fn)
		case len(call.Args)==5&&result==nil: bind(&roles.fill,fn)
		default: okay=false
		}
		return okay
	})
	return roles,okay&&rectangularPreparedRoles(p,layout,roles,bodies)
}

// Each prepared root is selected only by its actual typed domain,
// initialization, owner factory/copy and local callback use graph.
func (q *closedSharedValueUnitKernel) prepareRectangularTestRoot(c *Compiler, root *ast.FuncDecl,
	factories map[*types.Func]preparedSharedValueConstructor, jagged map[*types.Func]*preparedSharedValueJagged,
	bodies map[*ast.FuncDecl]preparedSharedValueSliceBody) string {
	if c==nil||q==nil||q.owner==nil||root==nil||!goTestSyntax(root,"T")||q.layout==nil||q.layout.element!=types.Typ[types.Int] {
		return ""
	}
	p:=q.owner
	domain:=c.prepareClosedSubtestIntPairDomain(p,root)
	if domain==nil{return ""}
	seed:=prepareBoundedIntMatrixSeed(p,domain)
	if seed==nil||len(domain.child.Body.List)<10 {return ""}
	body:=domain.child.Body.List
	_, first:=listAssign(body[4],token.DEFINE)
	_, second:=matrixSeedStore(p,body[9])
	firstCall,secondCall:=sharedValueSliceConstructorCall(first),sharedValueSliceConstructorCall(second)
	if firstCall==nil||secondCall==nil{return ""}
	f1,_:=sharedValueGenericFunction(p,firstCall.Fun,1)
	f2,_:=sharedValueGenericFunction(p,secondCall.Fun,1)
	invoke:=rectangularExprCall(body[8])
	if invoke==nil||len(invoke.Args)!=1{return ""}
	copyCall:=sharedValueSliceConstructorCall(invoke.Args[0])
	if copyCall==nil{return ""}
	f3,_:=sharedValueGenericFunction(p,copyCall.Fun,3)
	plain,filled,j:=factories[f1],factories[f2],jagged[f3]
	roles,ok:=selectedRectangularRoles(p,root,q.layout,bodies)
	if !ok{return ""}
	proof:=c.prepareRectangularSharedChecker(seed,plain,filled,j,roles,bodies)
	if proof==nil{return ""}
	// Use the same existing sibling-order group checker before any
	// dedicated rendering. The one seed proven from actual checked
	// allocations/indexed stores is already a complete independent
	// order grammar. Descend separately into the two actual synchronous
	// closures; an ordinary emitter never receives this bounded row ticket.
	e:=Emitter{c:c,p:p,test:true,testHandles:map[*types.Var]bool{proof.handle:true},rectangularOrder:proof}
	suffix:=append([]ast.Stmt{body[0]},body[3:]...)
	if !e.preparedSharedSliceOrder(root.Body)||
		!e.preparedSharedSliceOrder(&ast.BlockStmt{List:suffix})||
		!e.preparedSharedSliceOrder(proof.check.Body) {
		return ""
	}
	return renderPreparedRectangularRoot(proof,root,plain,filled,j,roles,bodies,q.symbol)
}
