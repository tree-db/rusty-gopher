package compiler

// Independent retained original source observer closure. A hand body
// need not have ordinary lowered IR, so final symbol/SSA checks alone
// cannot prove that its original source had no opaque resource entry.
// The explicitly selected local operation bodies have their own exact
// source contract; everything else remains in this independent census.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

func typedIRManualLocalResourceGoContains(t types.Type,named *types.Named)bool{
	seen:=map[types.Type]bool{}
	var visit func(types.Type)bool
	visit=func(t types.Type)bool{
		if t==nil{return false}
		if tuple,ok:=t.(*types.Tuple);ok&&tuple==nil{return false}
		t=types.Unalias(t)
		if types.Identical(t,named){return true}
		if seen[t]{return false}
		seen[t]=true
		switch x:=t.(type){
		case *types.Named:
			for j:=0;j<x.TypeArgs().Len();j++{if visit(x.TypeArgs().At(j)){return true}}
			return visit(x.Underlying())
		case *types.Pointer:return visit(x.Elem())
		case *types.Slice:return visit(x.Elem())
		case *types.Array:return visit(x.Elem())
		case *types.Map:return visit(x.Key())||visit(x.Elem())
		case *types.Chan:return visit(x.Elem())
		case *types.Struct:
			for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
		case *types.Tuple:
			for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
		case *types.Signature:
			if x.Recv()!=nil&&visit(x.Recv().Type()){return true}
			return visit(x.Params())||visit(x.Results())
		case *types.Interface:
			x.Complete()
			for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}}
			for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
		case *types.TypeParam:return visit(x.Constraint())
		case *types.Union:
			for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
		}
		return false
	}
	return visit(t)
}

func typedIRManualLocalResourceCallName(call *ast.CallExpr)*ast.Ident{
	if call==nil{return nil}
	switch fun:=ast.Unparen(call.Fun).(type){
	case *ast.Ident:return fun
	case *ast.SelectorExpr:return fun.Sel
	}
	return nil
}

func(r *typedIRManualLocalResourceUseProof) checkOriginalSourceUses()error{
	if r==nil||r.program==nil||r.source==nil||r.source.named==nil{return fmt.Errorf("missing actual local resource original source scope")}
	p,named:=r.program,r.source.named
	expected:=map[*ast.Ident]*types.Func{}
	for _,site:=range r.sites{
		id:=typedIRManualLocalResourceCallName(site.expression)
		if id==nil||site.caller.Info.Uses[id]!=site.member.Origin||expected[id]!=nil{
			return fmt.Errorf("different actual local resource original direct operation references")
		}
		expected[id]=site.member.Origin
	}
	for _,edge:=range r.forwards{
		id:=typedIRManualLocalResourceCallName(edge.expression)
		q:=p.SourcePackage(edge.from.function.Package)
		if id==nil||q==nil||q.Info==nil||expected[id]!=nil{return fmt.Errorf("different original local resource forward reference")}
		origin,_:=q.Info.Uses[id].(*types.Func)
		x:=r.bindings.Graph.Instance(edge.to.function.Instance)
		if origin==nil||x==nil||origin!=x.Origin{return fmt.Errorf("different actual original local resource forward target")}
		expected[id]=origin
	}
	allowedVars:=map[*types.Var]bool{}
	for _,slot:=range r.slots{
		if slot.variable==nil{return fmt.Errorf("different actual local resource original variable")}
		allowedVars[slot.variable]=true
	}
	seenIDs:=map[*ast.Ident]bool{}
	seenCalls:=map[*ast.Ident]bool{}
	typeCache:=map[types.Type]bool{}
	contains:=func(t types.Type)bool{
		if result,ok:=typeCache[t];ok{return result}
		result:=typedIRManualLocalResourceGoContains(t,named)
		typeCache[t]=result
		return result
	}
	scan:=func(pkg *Package,node ast.Node)error{
		if pkg==nil||pkg.Info==nil||node==nil{return fmt.Errorf("missing actual retained local resource original source region")}
		span:=p.SpanNode(node)
		if span.File==0||int(span.File)>=len(p.Files){return fmt.Errorf("missing actual retained local resource physical source region")}
		file:=p.Files[span.File]
		if file.ID!=span.File||file.AST==nil||file.Source==nil||p.SourcePackage(file.Package)!=pkg||
			p.fileIDs[file.AST]!=file.ID||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
			return fmt.Errorf("different actual retained local resource physical source owner")
		}
		var problem error
		ast.Inspect(node,func(n ast.Node)bool{
			if problem!=nil{return false}
			if sel,ok:=n.(*ast.SelectorExpr);ok{
				if selected:=pkg.Info.Selections[sel];selected!=nil{
					if origin,ok:=selected.Obj().(*types.Func);ok&&r.source.resourceMethod(origin.Origin()){
						if pkg.Info.Uses[sel.Sel]!=origin||expected[sel.Sel]!=origin{
							problem=irUnsupported(p.SpanNode(sel),"unproved original local resource method observer");return false
						}
					}
				}
			}
			id,ok:=n.(*ast.Ident)
			if !ok||seenIDs[id]{return true}
			obj:=pkg.Info.ObjectOf(id)
			if obj==nil{return true}
			seenIDs[id]=true
			switch v:=obj.(type){
			case *types.Func:
				if r.source.resourceMethod(v.Origin())||contains(v.Type()){
					if expected[id]!=v{
						problem=irUnsupported(p.SpanNode(id),"unproved original local resource callable observer");return false
					}
					seenCalls[id]=true
				}
			case *types.Var:
				if contains(v.Type())&&!allowedVars[v]{
					problem=irUnsupported(p.SpanNode(id),"unproved original local resource variable/field observer");return false
				}
			case *types.TypeName:
				if contains(v.Type()){
					problem=irUnsupported(p.SpanNode(id),"unproved original local resource value/type materialization");return false
				}
			}
			return true
		})
		return problem
	}
	// Actual local hand operation shells retain the original source
	// but were authenticated separately, including their original
	// private/internal edges. Only those exact bodies are excluded.
	// All other reached bodies, including ordinary hand bodies and
	// lexical closure frames, retain their original observer scope.
	for _,f:=range p.Functions{
		if f==nil{return fmt.Errorf("missing actual retained local resource original function")}
		if r.shells[f]!=nil{continue}
		if f.Body==nil{
            // The explicit v3 startup-only original bodyless declaration
            // has no Go body to scan. Its exact selected native source,
            // single original InitOrder use, bool ABI and generated
            // manual shell were independently bound. No resource type
            // crosses that ABI. Ordinary handwritten Go bodies and all
            // other absent body cases retain the original fence.
            if f.ManualAdapter!=0&&typedIRManualArchivedStartupProfile(p){
                if !typedIRManualArchivedResourcePlanAllowed(p){return fmt.Errorf("different actual explicit startup-only resource source observer")}
                own:=p.manualBodies[f.Symbol]
                if own==nil||own.bindings!=r.bindings||own.function!=f||own.decl!=p.manualPlan.decls[0]||
                    f.Decl!=own.decl.decl||f.Decl==nil||f.Decl.Body!=nil||f.localResource!=nil||
                    contains(own.decl.signature){
                    return fmt.Errorf("different actual explicit startup-only bodyless local resource observer")
                }
                if err:=verifyTypedIRManualBody(p,f);err!=nil{return err}
                continue
            }
			if f.Decl!=nil||f.ManualAdapter!=0{return fmt.Errorf("missing original retained local resource body")}
			continue
		}
		if err:=scan(p.SourcePackage(f.Package),f.Body);err!=nil{return err}
	}
	// Full original global declaration and checked initializer order
	// still exist. No unlowered source initializer or private global
	// may act as an implicit third resource observer.
	for _,row:=range p.Packages[1:]{
		pkg:=p.SourcePackage(row.ID)
		if pkg==nil||pkg.Info==nil{return fmt.Errorf("missing actual original local resource package source")}
		for _,file:=range pkg.Files{
			for _,decl:=range file.Decls{
				if group,ok:=decl.(*ast.GenDecl);ok&&group.Tok==token.VAR{
					if err:=scan(pkg,group);err!=nil{return err}
				}
			}
		}
		for _,init:=range pkg.Info.InitOrder{
			if init==nil||init.Rhs==nil{return fmt.Errorf("missing actual original local resource initializer")}
			if err:=scan(pkg,init.Rhs);err!=nil{return err}
		}
	}
	if len(seenCalls)!=len(expected){return fmt.Errorf("incomplete actual original local resource direct callable census")}
	for id:=range expected{if !seenCalls[id]{return fmt.Errorf("missing actual retained original local resource direct call")}}
	return nil
}
