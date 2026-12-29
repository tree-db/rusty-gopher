package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
)

// A separate finite nonnil callable-formal transfer receipt. It never
// grants a callable environment, nil signal, deferred callable, or a
// new panic kind. Ordinary Func ABI and the existing recover marker
// remain responsible for invocation and unwind.
type typedIRRecoverFormalOwner struct{
 slot IRSymbolID
 origin *types.Func
 variable *types.Var
 ordinal int
}
type typedIRRecoverFormalPlan struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 owners map[*IRFunction]typedIRRecoverFormalOwner
 calls,formations,incoming,loads map[typedIRRecoverSite]IRInstr
 targets map[*IRFunction][]*IRFunction
 places map[typedIRRecoverSite]IRPlace
}

func typedIRRecoverFormalType(p *IRProgram,id IRTypeID)types.Type{
 if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
 return p.Types[id].Go
}
func typedIRRecoverFormalValue(p *IRProgram,f *IRFunction,id IRValueID)types.Type{
 if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
 return typedIRRecoverFormalType(p,f.Values[id].Type)
}
func (s *typedIRRecoverFormalPlan) owns(f *IRFunction,slot IRSymbolID)bool{
 if s==nil{return false};v,ok:=s.owners[f];return ok&&v.slot==slot
}
func typedIRRecoverFormalFrame(f *IRFunction)bool{
 return f!=nil&&!f.InitOwner&&f.Receiver==0&&f.Closure==0&&f.Decl!=nil&&f.Decl.Recv==nil&&
    f.Body!=nil&&f.Decl.Body==f.Body&&len(f.Captures)==0&&len(f.CapturedCells)==0&&
    f.RangeDeferOwner==0&&f.ManualAdapter==0&&f.localResource==nil
}
func(s *typedIRRecoverFormalPlan) site(k typedIRRecoverSite)bool{
 if s==nil{return false}
 _,a:=s.calls[k];_,b:=s.formations[k];_,c:=s.incoming[k];_,d:=s.loads[k]
 return a||b||c||d
}
func typedIRRecoverFormalStandalone(f *IRFunction,call *ast.CallExpr)bool{
 if f==nil||f.Body==nil||call==nil{return false}
 count:=0
 ast.Inspect(f.Body,func(node ast.Node)bool{
    if _,nested:=node.(*ast.FuncLit);nested{return false}
    if stmt,ok:=node.(*ast.ExprStmt);ok&&ast.Unparen(stmt.X)==call{count++}
    return true
 })
 return count==1
}
// Direct zero-result call source statements cannot be nested samples.
// Preserve actual ordering against other nonoverlapping call/defer
// statements in this physical block; overlapping operand spans retain
// the ordinary evaluation proof, not a lexical ordering assumption.
func typedIRRecoverFormalOrder(k typedIRRecoverSite,i IRInstr)bool{
 if i.Span.File==0||i.Span.End<=i.Span.Start{return false}
 for j,other:=range k.owner.Blocks[k.block].Instrs{
    if j==k.index||other.Op!=IRCall&&other.Op!=IRDefer||other.Span.File!=i.Span.File||
       other.Span.End<=other.Span.Start{continue}
    if other.Span.End<=i.Span.Start&&j>k.index||i.Span.End<=other.Span.Start&&j<k.index{return false}
 }
 return true
}
func typedIRRecoverFormalAt(f *IRFunction,k typedIRRecoverSite)IRInstr{
 return f.Blocks[k.block].Instrs[k.index]
}
func typedIRRecoverFormalUniqueDef(f *IRFunction,id IRValueID)(typedIRRecoverSite,bool){
 var found typedIRRecoverSite;count:=0
 for _,block:=range f.Blocks[1:]{for n,i:=range block.Instrs{for _,v:=range i.Results{if v==id{found=typedIRRecoverSite{f,block.ID,n};count++}}}}
 return found,count==1
}
func typedIRRecoverFormalSoleUse(f *IRFunction,id IRValueID,consumer typedIRRecoverSite)bool{
 count:=0
 for _,block:=range f.Blocks[1:]{
    for _,v:=range block.Term.Inputs{if v==id{return false}}
    for n,i:=range block.Instrs{
       at:=typedIRRecoverSite{f,block.ID,n}
       if i.Callee==id{if at!=consumer{return false};count++}
       for _,v:=range i.Inputs{if v==id{if at!=consumer{return false};count++}}
    }
 }
 for _,pl:=range f.Places[1:]{if pl.Base==id||pl.Index==id{return false}}
 return count==1
}

// Discover only actual selected ordinary source formals. If the caller
// has none, return inert without inspecting unrelated package domains.
// The opt-in profile is intentionally import-free and non-captured.
func prepareTypedIRRecoverFormal(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRRecoverFormalPlan,bool){
 if p==nil||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil{return nil,false}
 b:=q.familyBindings
 s:=&typedIRRecoverFormalPlan{program:p,bindings:b,owners:map[*IRFunction]typedIRRecoverFormalOwner{},
    calls:map[typedIRRecoverSite]IRInstr{},formations:map[typedIRRecoverSite]IRInstr{},incoming:map[typedIRRecoverSite]IRInstr{},
    loads:map[typedIRRecoverSite]IRInstr{},targets:map[*IRFunction][]*IRFunction{},places:map[typedIRRecoverSite]IRPlace{}}
 for _,f:=range p.Functions{
    if f==nil{continue}
    for n,id:=range f.Params{
       if id==0||int(id)>=len(p.Symbols)||!typedIRRecoverCallable(typedIRRecoverFormalType(p,p.Symbols[id].Type)){continue}
       if _,dup:=s.owners[f];dup||len(s.owners)>=16||!typedIRRecoverFormalFrame(f)||p.Function(f.Symbol)!=f||
          f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||len(f.Results)!=0||f.Instance==0{return nil,false}
       pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil||pkg.Type==nil{return nil,false}
       origin,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
       if !ok||origin==nil||origin.Origin()!=origin||pkg.Info.Defs[f.Decl.Name]!=origin||
          origin.Pkg()!=pkg.Type||b.functions[f.Instance]!=f.Symbol{return nil,false}
       sig,ok:=origin.Type().(*types.Signature)
       if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=len(f.Params)||
          sig.Results().Len()!=0||n>=sig.Params().Len(){return nil,false}
       v:=sig.Params().At(n);row:=p.Symbols[id]
       if v==nil||!typedIRRecoverCallable(v.Type())||v.Name()==""||row.Name!=v.Name()||row.ID!=id||row.Object!=v||
          row.Kind!=IRSymbolVar||row.External||row.Global||row.Package!=f.Package||
          b.locals[f.Instance][v]!=id||!types.Identical(v.Type(),typedIRRecoverFormalType(p,row.Type)){return nil,false}
       s.owners[f]=typedIRRecoverFormalOwner{id,origin,v,n}
    }
 }
 if len(s.owners)==0{return nil,true}
 if len(p.Packages)!=2{return nil,false}
 pkg:=p.SourcePackage(1)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||!pkg.Type.Complete()||len(pkg.Type.Imports())!=0||
    len(pkg.Info.InitOrder)!=0||len(p.Packages[1].InitOrder)!=0||len(p.Packages[1].InitFuncs)!=0{return nil,false}
 // Checked function/formal references must be exhausted by authenticated
 // actual direct incoming source calls and direct formal invocations.
 wantOwners:=map[*types.Func]*IRFunction{}
 seenOwner:=map[*ast.Ident]bool{}
 seenFormal:=map[*ast.Ident]bool{}
 wantedFormal:=map[*types.Var]bool{}
 for f,o:=range s.owners{
    if f.Package!=1||wantOwners[o.origin]!=nil||wantedFormal[o.variable]{return nil,false}
    wantOwners[o.origin]=f;wantedFormal[o.variable]=true
 }
 for _,f:=range p.Functions{
    if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||len(f.Blocks)<2||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil,false}
    for n,block:=range f.Blocks[1:]{if block.ID!=IRBlockID(n+1){return nil,false}}
    formal,hasFormal:=s.owners[f]
    loadPlaces:=map[IRPlaceID]bool{}
    for _,block:=range f.Blocks[1:]{for n,i:=range block.Instrs{
       k:=typedIRRecoverSite{f,block.ID,n}
       // No callable formal slot is used as a declaration, store, alias,
       // or other operation. Its checked complete place census is below.
       if hasFormal&&i.Symbol==formal.slot{return nil,false}
       if i.Symbol!=0&&int(i.Symbol)>=len(p.Symbols){return nil,false}
       if target:=p.Function(i.Symbol);target!=nil{
          if targetFormal,selected:=s.owners[target];selected{
             if !typedIRRecoverFormalFrame(f)||f.Package!=1||i.Op!=IRCall||typedIRRecoverDirect(p,q,f,i)!=target{return nil,false}
             call:=typedIRRecoverSourceCall(p,f,i,false)
             if call==nil||!typedIRRecoverFormalStandalone(f,call)||!typedIRRecoverFormalOrder(k,i)||call.Ellipsis.IsValid()||len(call.Args)!=len(target.Params)||len(i.Inputs)!=len(call.Args)||len(s.calls)+len(s.incoming)>=128{return nil,false}
             name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
             if !ok||pkg.Info.Uses[name]!=targetFormal.origin||seenOwner[name]{return nil,false}
             arg,ok:=ast.Unparen(call.Args[targetFormal.ordinal]).(*ast.Ident)
             if !ok{return nil,false}
             ref,ok:=b.Graph.Resolve(f.Instance,arg)
             if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin==nil||pkg.Info.Uses[arg]!=ref.Origin||ref.Origin.Pkg()!=pkg.Type||
                ref.Signature==nil||!typedIRRecoverCallable(ref.Signature){return nil,false}
             v:=i.Inputs[targetFormal.ordinal]
             if !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
             def,ok:=typedIRRecoverFormalUniqueDef(f,v)
             if !ok||def.block!=k.block||def.index>=n||!typedIRRecoverFormalSoleUse(f,v,k){return nil,false}
             op:=typedIRRecoverFormalAt(f,def)
             actual,sig,err:=typedIRWorkerLocalFuncRef(b,f,op)
             if err!=nil||!typedIRRecoverFormalFrame(actual)||actual.Package!=1||actual.Instance!=ref.Instance||
                actual.Symbol!=b.functions[ref.Instance]||sig==nil||!types.Identical(sig,ref.Signature)||
                op.Span!=p.SpanNode(arg)||len(op.Results)!=1||op.Results[0]!=v||f.Values[v].Span!=op.Span||
                !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v))||len(actual.Params)!=0||len(actual.Results)!=0{return nil,false}
             if _,dup:=s.formations[def];dup{return nil,false}
             seenOwner[name]=true
             s.formations[def]=typedIRRecoverCopiedInstruction(op);s.incoming[k]=typedIRRecoverCopiedInstruction(i)
             s.targets[target]=append(s.targets[target],actual)
          }
       }
       if !hasFormal||i.Op!=IRCall||i.Callee==0{continue}
       source:=typedIRRecoverSourceCall(p,f,i,false)
       if source==nil{continue}
       name,ok:=ast.Unparen(source.Fun).(*ast.Ident)
       if !ok||pkg.Info.Uses[name]!=formal.variable{continue}
       if seenFormal[name]||!typedIRRecoverOrdinaryIndirectSource(p,q,f,i)||!typedIRRecoverFormalOrder(k,i)||len(s.calls)+len(s.incoming)>=128{return nil,false}
       v:=i.Callee;if !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
       def,ok:=typedIRRecoverFormalUniqueDef(f,v)
       if !ok||def.block!=k.block||def.index>=n||!typedIRRecoverFormalSoleUse(f,v,k){return nil,false}
       op:=typedIRRecoverFormalAt(f,def)
       if op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=v||len(op.Inputs)!=0||
          op.Callee!=0||op.Symbol!=0||op.Instance!=0||op.Closure!=0||op.Span!=p.SpanNode(name)||
          f.Values[v].Span!=op.Span||op.Type!=f.Values[v].Type||!typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
       place:=op.Places[0];if place==0||int(place)>=len(f.Places)||loadPlaces[place]{return nil,false}
       pl:=f.Places[place]
       if pl.ID!=place||pl.Kind!=IRPlaceSymbol||pl.Symbol!=formal.slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
          len(pl.Field)!=0||pl.Span!=p.SpanNode(name)||!typedIRRecoverSame(p,pl.Type,op.Type){return nil,false}
       seenFormal[name]=true;loadPlaces[place]=true
       s.calls[k]=typedIRRecoverCopiedInstruction(i);s.loads[def]=typedIRRecoverCopiedInstruction(op);s.places[def]=pl
    }}
    if hasFormal{
       for _,pl:=range f.Places[1:]{if pl.Symbol==formal.slot&&!loadPlaces[pl.ID]{return nil,false}}
       for _,block:=range f.Blocks[1:]{for n,i:=range block.Instrs{for _,id:=range i.Places{
          if !loadPlaces[id]{continue}
          k:=typedIRRecoverSite{f,block.ID,n}
          if old,ok:=s.loads[k];!ok||len(old.Places)!=1||old.Places[0]!=id{return nil,false}
       }}}
    }
 }
 for id,obj:=range pkg.Info.Uses{
    switch x:=obj.(type){
    case *types.Func:if wantOwners[x]!=nil&&!seenOwner[id]{return nil,false}
    case *types.Var:if wantedFormal[x]&&!seenFormal[id]{return nil,false}
    }
 }
 for f:=range s.owners{
    if len(s.targets[f])==0{return nil,false}
    called:=false;for site:=range s.calls{if site.owner==f{called=true}}
    if !called{return nil,false}
 }
 return s,true
}

// Rejoin complete current source and physical transfer, not just the
// signature of the current call instruction.
func(s *typedIRRecoverFormalPlan) current(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if s==nil||s.program!=p||q==nil||s.bindings!=q.familyBindings{return false}
 actual,ok:=prepareTypedIRRecoverFormal(p,q)
 return ok&&actual!=nil&&reflect.DeepEqual(s.owners,actual.owners)&&reflect.DeepEqual(s.calls,actual.calls)&&
    reflect.DeepEqual(s.formations,actual.formations)&&reflect.DeepEqual(s.incoming,actual.incoming)&&
    reflect.DeepEqual(s.loads,actual.loads)&&reflect.DeepEqual(s.targets,actual.targets)&&reflect.DeepEqual(s.places,actual.places)
}
