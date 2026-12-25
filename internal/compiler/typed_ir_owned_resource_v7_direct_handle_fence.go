package compiler

// First v7 generated-caller scope: checked local pointer handles,
// immediate selected direct methods, alias copies and nil/pointer
// identity comparisons. No interface escape, forwarding, container,
// callback, goroutine, deferred operation or opaque field access.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

func typedIROwnedLifecycleDirectHandleFence(p *IRProgram,owner *types.Named,
	contracts []*typedIROwnedLifecycleContract)error{
	return typedIROwnedLifecycleHandleFence(p,owner,contracts,nil)
}

func typedIROwnedLifecycleHandleFence(p *IRProgram,owner *types.Named,
	contracts []*typedIROwnedLifecycleContract,forward *typedIROwnedForwarderSourcePlan)error{
	fail:=func(reason string)error{return fmt.Errorf("unproved checked direct owned-resource handle use: %s",reason)}
	if err:=typedIROwnedLifecycleLayoutFence(p,owner,nil,contracts);err!=nil{return err}
	pointer:=types.NewPointer(owner)
	isHandle:=func(t types.Type)bool{return t!=nil&&types.Identical(t,pointer)}
	selected:=map[*types.Func]*typedIROwnedLifecycleContract{}
	bodies:=map[*ast.FuncDecl]bool{}
	var construct *typedIROwnedLifecycleContract
	for _,c:=range contracts{
		if c==nil||c.Owner!=owner||c.Derived!=nil||c.Mode=="generated_method"||selected[c.Origin]!=nil{return fail("actual direct hand owner contract")}
		selected[c.Origin]=c;bodies[c.Declaration.decl]=true
		if c.Mode=="construct_owned"{
			if construct!=nil{return fail("one exact selected direct constructor")};construct=c
		}
	}
	if construct==nil{return fail("actual checked owned constructor")}
	containsHandle:=func(t types.Type)bool{return typedIROwnedLifecycleMentions(owner,t)}
	if forward!=nil&&(forward.program!=p||forward.owner!=owner||len(forward.byOrigin)==0){return fail("actual checked ordinary owner forwarding roster")}
	isForwarder:=func(fn *types.Func)bool{return forward!=nil&&fn!=nil&&forward.byOrigin[fn.Origin()]!=nil}
	for _,file:=range p.Files[1:]{
		pkg:=p.SourcePackage(file.Package)
		if pkg==nil||pkg.Info==nil||file.AST==nil{return fail("actual checked source file")}
		info:=pkg.Info;parents:=typedIRDiagnosticParents(file.AST)
		local:=func(e ast.Expr)bool{
			id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return false}
			v,_:=info.ObjectOf(id).(*types.Var)
			return v!=nil&&isHandle(v.Type())&&v.Pkg()==pkg.Type&&v.Parent()!=nil&&v.Parent()!=pkg.Type.Scope()
		}
		climb:=func(node ast.Node)ast.Node{
			for {x,ok:=parents.parent[node].(*ast.ParenExpr);if !ok||x.X!=node{return node};node=x}
		}
		directCall:=func(expr ast.Expr,fn *types.Func)bool{
			node:=climb(expr)
			call,ok:=parents.parent[node].(*ast.CallExpr)
			if !ok||call.Fun!=node{return false}
			for ancestor:=parents.parent[call];ancestor!=nil;ancestor=parents.parent[ancestor]{
				switch ancestor.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return false}
			}
			return selected[fn]!=nil||isForwarder(fn)
		}
		var problem ast.Node
		ast.Inspect(file.AST,func(n ast.Node)bool{
			if n==nil||problem!=nil{return false}
			switch x:=n.(type){
			case *ast.FuncDecl:
				if bodies[x]{return false}
				fn,_:=info.Defs[x.Name].(*types.Func)
				if fn!=nil&&containsHandle(fn.Type())&&!isForwarder(fn){problem=n;return false}
			case *ast.TypeSpec:
				obj,_:=info.Defs[x.Name].(*types.TypeName)
				if obj==owner.Obj(){return false}
				if obj!=nil&&containsHandle(obj.Type()){problem=n;return false}
			case *ast.GoStmt,*ast.DeferStmt:
				// First scoped runtime is deliberately single-thread
				// and no deferred original operation.
				problem=n;return false
			case *ast.Ident:
				if v,ok:=info.Defs[x].(*types.Var);ok&&containsHandle(v.Type()){
					if !isHandle(v.Type())||!local(x){problem=n;return false}
				}
				if fn,ok:=info.Uses[x].(*types.Func);ok&&(selected[fn.Origin()]!=nil||isForwarder(fn)){
					ref:=ast.Expr(x)
					if sel,ok:=parents.parent[x].(*ast.SelectorExpr);ok&&sel.Sel==x{ref=sel}
					if !directCall(ref,fn.Origin()){problem=n;return false}
				}
			}
			e,ok:=n.(ast.Expr);if !ok{return true}
			tv,ok:=info.Types[e]
			if !ok||tv.IsType()||tv.Type==nil{return true}
			// Constructor tuple must be materialized into actual local
			// pointer and ordinary error slots, never returned or boxed.
			if tuple,ok:=types.Unalias(tv.Type).(*types.Tuple);ok&&containsHandle(tuple){
				call,ok:=ast.Unparen(e).(*ast.CallExpr)
				if !ok{problem=n;return false}
				var obj types.Object
				switch f:=ast.Unparen(call.Fun).(type){
				case *ast.Ident:obj=info.Uses[f]
				case *ast.SelectorExpr:
					if info.Selections[f]!=nil{problem=n;return false}
					qual,ok:=f.X.(*ast.Ident);if !ok{problem=n;return false}
					imp,ok:=info.Uses[qual].(*types.PkgName)
					if !ok||imp.Imported()!=construct.Origin.Pkg(){problem=n;return false}
					obj=info.Uses[f.Sel]
				}
				fn,ok:=obj.(*types.Func)
				if !ok||fn.Origin()!=construct.Origin{problem=n;return false}
				whole:=climb(call)
				a,ok:=parents.parent[whole].(*ast.AssignStmt)
				if !ok||len(a.Rhs)!=1||a.Rhs[0]!=whole||len(a.Lhs)!=2||!local(a.Lhs[0]){problem=n;return false}
				errName,ok:=ast.Unparen(a.Lhs[1]).(*ast.Ident)
				if !ok||errName.Name=="_"{problem=n;return false}
				errVar,ok:=info.ObjectOf(errName).(*types.Var)
				if !ok||errVar.Pkg()!=pkg.Type||errVar.Parent()==nil||errVar.Parent()==pkg.Type.Scope()||
					!types.Identical(errVar.Type(),types.Universe.Lookup("error").Type()){problem=n;return false}
				return true
			}
			if isHandle(tv.Type){
				// Parenthesized expression is checked at its original
				// inner operand once; all parent context is retained.
				if _,ok:=e.(*ast.ParenExpr);ok{return true}
				if !local(e){
					if forward!=nil&&typedIROwnedLifecycleNil(info,e){
						node:=climb(e)
						if call,ok:=parents.parent[node].(*ast.CallExpr);ok{
							if target:=forward.directTarget(info,call);target!=nil&&directCall(call.Fun,target.origin){
								for j,arg:=range call.Args{if arg==node&&target.params[j]!=nil{return true}}
							}
						}
					}
					problem=n;return false
				}
				node:=climb(e)
				for parent:=parents.parent[node];parent!=nil;parent=parents.parent[parent]{
					if _,ok:=parent.(*ast.FuncLit);ok{problem=n;return false}
				}
				switch parent:=parents.parent[node].(type){
				case *ast.AssignStmt:
					for j,rhs:=range parent.Rhs{
						if rhs==node&&len(parent.Rhs)==len(parent.Lhs)&&local(parent.Lhs[j]){return true}
					}
					for _,lhs:=range parent.Lhs{if lhs==node&&local(e){return true}}
				case *ast.ValueSpec:
					for j,v:=range parent.Values{if v==node&&len(parent.Values)==len(parent.Names)&&local(parent.Names[j]){return true}}
				case *ast.BinaryExpr:
					if parent.Op==token.EQL||parent.Op==token.NEQ{
						other:=parent.X;if parent.X==node{other=parent.Y}
						if typedIROwnedLifecycleNil(info,other)||local(other){return true}
					}
				case *ast.CallExpr:
					if forward!=nil{
						if target:=forward.directTarget(info,parent);target!=nil&&directCall(parent.Fun,target.origin){
							for j,arg:=range parent.Args{if arg==node&&target.params[j]!=nil{return true}}
						}
					}
				case *ast.SelectorExpr:
					if parent.X==node{
						sel:=info.Selections[parent]
						if sel!=nil&&sel.Kind()==types.MethodVal&&len(sel.Index())==1{
							fn,ok:=sel.Obj().(*types.Func)
							if ok&&directCall(parent,fn.Origin()){return true}
						}
					}
				}
				problem=n;return false
			}
			// Function signatures are inspected at checked declarations
			// and selected references; other aggregate values carrying
			// this handle cannot be silently passed or stored.
			if _,ok:=types.Unalias(tv.Type).(*types.Signature);!ok&&containsHandle(tv.Type){
				problem=n;return false
			}
			return true
		})
		if problem!=nil{return fail(p.Compiler.fs.PositionFor(problem.Pos(),false).String())}
	}
	return nil
}

func typedIROwnedLifecycleMentions(owner *types.Named,t types.Type)bool{
	if owner==nil{return false}
	pointer:=types.NewPointer(owner)
	isHandle:=func(t types.Type)bool{return t!=nil&&types.Identical(t,pointer)}
		seen:=map[types.Type]bool{}
		var visit func(types.Type)bool
		visit=func(t types.Type)bool{
			if t==nil{return false}
			switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
			t=types.Unalias(t)
			if isHandle(t)||types.Identical(t,owner){return true}
			if seen[t]{return false};seen[t]=true
			switch x:=t.(type){
			case *types.Named:
				for j:=0;j<x.TypeArgs().Len();j++{if visit(x.TypeArgs().At(j)){return true}}
				return visit(x.Underlying())
			case *types.Pointer:return visit(x.Elem())
			case *types.Array:return visit(x.Elem())
			case *types.Slice:return visit(x.Elem())
			case *types.Map:return visit(x.Key())||visit(x.Elem())
			case *types.Chan:return visit(x.Elem())
			case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
			case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
			case *types.Signature:
				if x.Recv()!=nil&&visit(x.Recv().Type()){return true};return visit(x.Params())||visit(x.Results())
			case *types.Interface:
				x.Complete();for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}}
				for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
			case *types.TypeParam:return visit(x.Constraint())
			case *types.Union:for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
			}
			return false
		}
		return visit(t)
}
