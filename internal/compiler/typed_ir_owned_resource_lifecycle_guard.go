package compiler

// Narrow independent checked-source lifecycle guard theorem for a
// sequential private bool-state resource. It authenticates actual
// original nil/closed sentinel returns and exact direct bool retirement.
// It does not grant state substitution or infer atomics/locks/concurrency,
// error initialization, cleanup effects, or path-sensitive caller flow.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type typedIROwnedLifecycleGuard struct{
	Contract *typedIROwnedLifecycleContract
	Closed *types.Var
	Receiver *types.Var
	SourceError *types.Var // exact selected original global, later startup join required
	Guard *ast.IfStmt
	Return *ast.ReturnStmt
	Parent *types.Var
	ParentClosed *types.Var
}

func typedIROwnedLifecycleNil(info *types.Info,e ast.Expr)bool{
	id,ok:=ast.Unparen(e).(*ast.Ident)
	return ok&&info.Uses[id]==types.Universe.Lookup("nil")
}
func typedIROwnedLifecycleLocal(info *types.Info,e ast.Expr,v *types.Var)bool{
	id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==v
}
func typedIROwnedLifecycleNilTest(info *types.Info,e ast.Expr,match func(ast.Expr)bool)bool{
	b,ok:=ast.Unparen(e).(*ast.BinaryExpr)
	return ok&&b.Op==token.EQL&&((match(b.X)&&typedIROwnedLifecycleNil(info,b.Y))||(match(b.Y)&&typedIROwnedLifecycleNil(info,b.X)))
}
func typedIROwnedLifecycleBoolZero(info *types.Info,e ast.Expr)bool{
	v,ok:=info.Types[e]
	return ok&&v.Value!=nil&&v.Value.Kind()==constant.Bool&&!constant.BoolVal(v.Value)
}
func typedIROwnedLifecycleZero(info *types.Info,e ast.Expr,t types.Type)bool{
	if t==nil{return false}
	switch x:=types.Unalias(t).Underlying().(type){
	case *types.Pointer,*types.Interface,*types.Slice:
		return typedIROwnedLifecycleNil(info,e)
	case *types.Basic:
		if x.Kind()==types.Bool{return typedIROwnedLifecycleBoolZero(info,e)}
		v,ok:=info.Types[e]
		if !ok||v.Value==nil{return false}
		switch v.Value.Kind(){case constant.Int,constant.Float:return constant.Sign(v.Value)==0;case constant.String:return constant.StringVal(v.Value)==""}
	}
	return false
}

func typedIROwnedLifecycleGuardFor(p *IRProgram,c *typedIROwnedLifecycleContract,
	parent,parentClosed *types.Var)(*typedIROwnedLifecycleGuard,error){
	fail:=func()(*typedIROwnedLifecycleGuard,error){return nil,fmt.Errorf("unproved exact original owned-resource nil/closed guard")}
	if p==nil||c==nil||c.Owner==nil||c.Origin==nil||c.Mode=="construct_owned"||c.Mode=="generated_method"{return fail()}
	actual,err:=typedIROwnedLifecycleContractFor(p,c.Owner,c.Origin,c.Mode,c.Derived)
	if err!=nil||actual.ABI!=c.ABI||actual.Declaration.decl!=c.Declaration.decl||actual.Declaration.BodySHA256!=c.Declaration.BodySHA256{return fail()}
	pkg,_,decl,err:=typedIROwnedLifecycleSource(p,c.Origin)
	if err!=nil{return nil,err}
	sig:=c.Origin.Type().(*types.Signature)
	recv:=sig.Recv()
	if recv==nil||pkg.Info==nil||decl.Recv==nil||len(decl.Recv.List)!=1||len(decl.Recv.List[0].Names)!=1||
		pkg.Info.Defs[decl.Recv.List[0].Names[0]]!=recv||len(decl.Body.List)==0{return fail()}
	info:=pkg.Info
	ifStmt,ok:=decl.Body.List[0].(*ast.IfStmt)
	if !ok||ifStmt.Init!=nil||ifStmt.Else!=nil||ifStmt.Body==nil||len(ifStmt.Body.List)!=1{return fail()}
	ret,ok:=ifStmt.Body.List[0].(*ast.ReturnStmt)
	if !ok||len(ret.Results)!=sig.Results().Len()||len(ret.Results)==0{return fail()}
	parts:=[]ast.Expr{}
	var flatten func(ast.Expr)
	flatten=func(x ast.Expr){
		if b,ok:=ast.Unparen(x).(*ast.BinaryExpr);ok&&b.Op==token.LOR{flatten(b.X);flatten(b.Y);return}
		parts=append(parts,ast.Unparen(x))
	}
	flatten(ifStmt.Cond)
	if len(parts)!=2&&len(parts)!=4{return fail()}
	receiver:=func(x ast.Expr)bool{return typedIROwnedLifecycleLocal(info,x,recv)}
	if !typedIROwnedLifecycleNilTest(info,parts[0],receiver){return fail()}
	directField:=func(e ast.Expr,base func(ast.Expr)bool)(*types.Var,bool){
		x,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok||!base(x.X){return nil,false}
		sel:=info.Selections[x];if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1{return nil,false}
		f,ok:=sel.Obj().(*types.Var);return f,ok
	}
	closed,ok:=directField(parts[1],receiver)
	if !ok||!types.Identical(closed.Type(),types.Typ[types.Bool])||closed.Exported(){return fail()}
	if len(parts)==4{
		if parent==nil||parentClosed==nil||parentClosed.Exported()||!types.Identical(parentClosed.Type(),types.Typ[types.Bool]){return fail()}
		parentExpr:=func(x ast.Expr)bool{f,ok:=directField(x,receiver);return ok&&f==parent}
		if !typedIROwnedLifecycleNilTest(info,parts[2],parentExpr){return fail()}
		f,ok:=directField(parts[3],parentExpr);if !ok||f!=parentClosed{return fail()}
	}else if parent!=nil||parentClosed!=nil{return fail()}
	errType:=types.Universe.Lookup("error").Type()
	last:=len(ret.Results)-1
	if !types.Identical(sig.Results().At(last).Type(),errType){return fail()}
	for j:=0;j<last;j++{if !typedIROwnedLifecycleZero(info,ret.Results[j],sig.Results().At(j).Type()){return fail()}}
	var root *types.Var
	if c.Mode=="retire_idempotent"{
		if last!=0||!typedIROwnedLifecycleNil(info,ret.Results[last])||len(parts)!=2{return fail()}
	}else{
		id,ok:=ast.Unparen(ret.Results[last]).(*ast.Ident)
		if !ok{return fail()}
		root,ok=info.Uses[id].(*types.Var)
		if !ok||root.Pkg()!=pkg.Type||root.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(root.Name())!=root||
			!types.Identical(root.Type(),errType){return fail()}
	}
	return &typedIROwnedLifecycleGuard{Contract:c,Closed:closed,Receiver:recv,SourceError:root,Guard:ifStmt,Return:ret,
		Parent:parent,ParentClosed:parentClosed},nil
}

func typedIROwnedLifecycleDirectBoolRetire(p *IRProgram,g *typedIROwnedLifecycleGuard)error{
	fail:=func()error{return fmt.Errorf("unproved exact original direct bool retirement")}
	if g==nil||g.Contract==nil||g.Contract.Mode!="retire_idempotent"||g.SourceError!=nil||g.Closed==nil{return fail()}
	actual,err:=typedIROwnedLifecycleGuardFor(p,g.Contract,nil,nil)
	if err!=nil||actual.Guard!=g.Guard||actual.Closed!=g.Closed||actual.Receiver!=g.Receiver{return fail()}
	pkg,_,decl,err:=typedIROwnedLifecycleSource(p,g.Contract.Origin)
	if err!=nil||len(decl.Body.List)!=3{return fail()}
	a,ok:=decl.Body.List[1].(*ast.AssignStmt)
	if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return fail()}
	x,ok:=ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
	if !ok||!typedIROwnedLifecycleLocal(pkg.Info,x.X,g.Receiver){return fail()}
	sel:=pkg.Info.Selections[x]
	if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||sel.Obj()!=g.Closed{return fail()}
	v,ok:=pkg.Info.Types[a.Rhs[0]]
	if !ok||v.Value==nil||v.Value.Kind()!=constant.Bool||!constant.BoolVal(v.Value){return fail()}
	ret,ok:=decl.Body.List[2].(*ast.ReturnStmt)
	if !ok||len(ret.Results)!=1||!typedIROwnedLifecycleNil(pkg.Info,ret.Results[0]){return fail()}
	return nil
}
