package compiler

import(
 "go/ast"
 "go/constant"
 "go/types"
 "reflect"
)

// Initial recoverable slice lane: the actual single local package has
// one immutable original checked global descriptor, initialized by a
// constant-length canonical make. Every physical descriptor use is the
// initializer store or a sampled, checked read-only element place.
type typedIRRecoverSliceIndexReceipt struct{
 instruction IRInstr
 place IRPlace
}
type typedIRRecoverSliceIndexPlan struct{
 global IRSymbolID
 typ IRTypeID
 makeSite,storeSite typedIRRecoverSite
 headerSites map[typedIRRecoverSite]bool
 sites map[typedIRRecoverSite]typedIRRecoverSliceIndexReceipt
 values map[*IRFunction]map[IRValueID]bool
 places map[*IRFunction]map[IRPlaceID]bool
}
func(s *typedIRRecoverSliceIndexPlan) value(f *IRFunction,v IRValueID)bool{
 return s!=nil&&s.values[f][v]
}
func(s *typedIRRecoverSliceIndexPlan) place(f *IRFunction,v IRPlaceID)bool{
 return s!=nil&&s.places[f][v]
}
func typedIRRecoverSliceIndexes(p *IRProgram)(*typedIRRecoverSliceIndexPlan,bool){
 if p==nil{return nil,false}
 var row IRSymbol
 for _,r:=range p.Symbols[1:]{
    if r.Kind!=IRSymbolVar||!r.Global||r.Type==0||int(r.Type)>=len(p.Types){continue}
    t:=p.Types[r.Type].Go
    if t==nil{continue}
    if _,ok:=t.Underlying().(*types.Slice);ok{
       if row.ID!=0{return nil,false};row=r
    }
 }
 if row.ID==0{return nil,true}
 if len(p.Packages)!=2||row.Package!=1||row.External||len(p.InitPackages)!=1||p.InitPackages[0]!=row.Package{return nil,false}
 pkg:=p.Packages[row.Package];src:=p.SourcePackage(row.Package)
 if src==nil||src.Type==nil||src.Info==nil||len(src.Type.Imports())!=0||len(pkg.InitFuncs)!=0||
    len(pkg.InitOrder)!=1||len(src.Info.InitOrder)!=1||pkg.InitOrder[0]!=src.Info.InitOrder[0]{return nil,false}
 obj,ok:=row.Object.(*types.Var)
 sl,ok2:=p.Types[row.Type].Go.(*types.Slice)
 if !ok||!ok2||obj==nil||!typedIRRecoverScalar(sl.Elem())||!types.Identical(obj.Type(),sl){return nil,false}
 // Exclude named/untyped elements and reference-containing shapes.
 basic,ok:=types.Unalias(sl.Elem()).(*types.Basic);if !ok||basic.Info()&types.IsUntyped!=0{return nil,false}
 init:=pkg.InitOrder[0]
 if init==nil||len(init.Lhs)!=1||init.Lhs[0]!=obj{return nil,false}
 call,ok:=init.Rhs.(*ast.CallExpr)
 if !ok||len(call.Args)!=2{return nil,false}
 tv:=src.Info.Types[call.Args[1]]
 if tv.Value==nil||tv.Value.Kind()!=constant.Int{return nil,false}
 n,ok:=constant.Int64Val(tv.Value)
 if !ok||n<0||n>65536{return nil,false}
 initfn:=p.Function(pkg.InitFunction)
 if initfn==nil||!initfn.InitOwner{return nil,false}
 q:=newTypedIRSliceDiagnosticCapacityProof(irRustEmitter{p:p,fn:initfn})
 if !q.globalDescriptor(row,row.Type){return nil,false}
 plan:=&typedIRRecoverSliceIndexPlan{global:row.ID,typ:row.Type,headerSites:map[typedIRRecoverSite]bool{},sites:map[typedIRRecoverSite]typedIRRecoverSliceIndexReceipt{},values:map[*IRFunction]map[IRValueID]bool{},places:map[*IRFunction]map[IRPlaceID]bool{}}
 // A complete physical value/place census, including uses embedded
 // in place metadata, terminators, and every ordinary operand.
 for _,f:=range p.Functions{
    if f==nil||len(f.Values)>4096||len(f.Places)>4096{return nil,false}
    values:=map[IRValueID]bool{};plan.values[f]=values
    places:=map[IRPlaceID]bool{};plan.places[f]=places
    defs:=map[IRValueID]typedIRRecoverSite{}
    inputUses:=map[IRValueID]int{}
    placeUses:=map[IRPlaceID]int{}
    baseUses:=map[IRValueID]int{}
    for j,v:=range f.Values{
       if j==0{continue};if v.ID!=IRValueID(j){return nil,false}
       if v.Type==row.Type{values[v.ID]=true}
    }
    for j,x:=range f.Places{
       if j==0{continue};if x.ID!=IRPlaceID(j){return nil,false}
       if x.Base!=0{baseUses[x.Base]++}
       if x.Index!=0{inputUses[x.Index]++}
       if x.Parent!=0{placeUses[x.Parent]++}
       if x.Symbol==row.ID&&!typedIRDiagnosticGlobalHeaderPlace(x,row.ID,row.Type){return nil,false}
       if x.Type==row.Type&&x.Symbol!=row.ID{return nil,false}
    }
    for _,b:=range f.Blocks[1:]{
       for _,v:=range b.Term.Inputs{inputUses[v]++}
       for j,i:=range b.Instrs{
          site:=typedIRRecoverSite{f,b.ID,j}
          for _,v:=range i.Inputs{inputUses[v]++}
          if i.Callee!=0{inputUses[i.Callee]++}
          for _,id:=range i.Places{placeUses[id]++}
          for _,v:=range i.Results{if _,exists:=defs[v];exists{return nil,false};defs[v]=site}
          switch i.Op{
          case IRMake:
             if f!=initfn||i.Type!=row.Type||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
                p.Symbols[i.Symbol].Object!=types.Universe.Lookup("make")||plan.makeSite.owner!=nil||
                len(i.Results)!=1||!values[i.Results[0]]||len(i.Inputs)!=1{return nil,false}
             plan.makeSite=site
          case IRStore:
             for k,id:=range i.Places{
                if id==0||int(id)>=len(f.Places)||k>=len(i.Inputs){return nil,false}
                x:=f.Places[id]
                if x.Symbol==row.ID{
                   if f!=initfn||plan.storeSite.owner!=nil||len(i.Places)!=1||!values[i.Inputs[k]]{return nil,false}
                   plan.storeSite=site
                }
             }
          case IRLoad:
             if len(i.Places)!=1{continue}
             id:=i.Places[0];if id==0||int(id)>=len(f.Places){return nil,false}
             x:=f.Places[id]
             if x.Symbol==row.ID{
                if f==initfn||len(i.Results)!=1||!values[i.Results[0]]{return nil,false}
                plan.headerSites[site]=true
             }
          }
       }
    }
    for j,x:=range f.Places{
       if j==0||!values[x.Base]{continue}
       if x.Kind!=IRPlaceIndex||x.Parent!=0||x.Symbol!=0||len(x.Field)!=0||
          x.Index==0||int(x.Index)>=len(f.Values)||placeUses[x.ID]!=1||baseUses[x.Base]!=1||inputUses[x.Base]!=0{return nil,false}
       header,ok:=defs[x.Base];idx,ok2:=defs[x.Index]
       if !ok||!ok2||!plan.headerSites[header]||header.block!=idx.block||header.index+1!=idx.index{return nil,false}
       block:=f.Blocks[header.block]
       at:=idx.index+1
       if at>=len(block.Instrs){return nil,false}
       i:=block.Instrs[at];site:=typedIRRecoverSite{f,block.ID,at}
       if i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Places)!=1||i.Places[0]!=x.ID||len(i.Results)!=1||
          i.Span!=x.Span||i.Type!=x.Type||inputUses[x.Index]!=1||baseUses[x.Index]!=0{return nil,false}
       if !typedIRRecoverSliceIndexSource(p,site,i,x,header,idx,row,sl){return nil,false}
       if len(plan.sites)>=32{return nil,false}
       plan.sites[site]=typedIRRecoverSliceIndexReceipt{typedIRRecoverCopiedInstruction(i),x};places[x.ID]=true
    }
    for v:=range values{
       site,ok:=defs[v];if !ok{return nil,false}
       if site==plan.makeSite{
          if inputUses[v]!=1||baseUses[v]!=0{return nil,false}
       }else if !plan.headerSites[site]||inputUses[v]!=0||baseUses[v]!=1{return nil,false}
    }
 }
 if plan.makeSite.owner==nil||plan.storeSite.owner!=initfn||len(plan.sites)==0||
    plan.makeSite.block!=plan.storeSite.block||
    !typedIRDiagnosticInitializerGuaranteedPair(initfn,plan.makeSite.block,plan.makeSite.index,plan.storeSite.index){return nil,false}
 m:=initfn.Blocks[plan.makeSite.block].Instrs[plan.makeSite.index]
 st:=initfn.Blocks[plan.storeSite.block].Instrs[plan.storeSite.index]
 if len(st.Inputs)!=1||st.Inputs[0]!=m.Results[0]{return nil,false}
 return plan,true
}

func typedIRRecoverSliceIndexSource(p *IRProgram,site typedIRRecoverSite,i IRInstr,x IRPlace,header,idx typedIRRecoverSite,row IRSymbol,sl *types.Slice)bool{
 f:=site.owner
 if f==nil||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Decl.Body==nil||f.Decl.Name==nil||
    f.Decl.Name.Name=="init"||f.Body!=f.Decl.Body||!typedIRRecoverExactInstruction(p,site,i){return false}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{return false}
 var source *ast.IndexExpr;count:=0
 ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
    if _,nested:=n.(*ast.FuncLit);nested{return false}
    if a,ok:=n.(*ast.IndexExpr);ok&&p.SpanNode(a)==i.Span{source=a;count++}
    return true
 })
 if count!=1||!types.Identical(pkg.Info.TypeOf(source),sl.Elem())||x.Type==0||int(x.Type)>=len(p.Types)||
    !types.Identical(p.Types[x.Type].Go,sl.Elem()){return false}
 base,ok:=ast.Unparen(source.X).(*ast.Ident)
 if !ok||pkg.Info.Uses[base]!=row.Object||!types.Identical(pkg.Info.TypeOf(source.X),sl){return false}
 h:=f.Blocks[header.block].Instrs[header.index]
 if h.Span!=p.SpanNode(base)||len(h.Results)!=1||h.Results[0]!=x.Base{return false}
 // The actual signed Go int (or untyped int constant) has the same
 // i64 domain as the ordinary Go1.26.3 linux/amd64 memory index.
 v:=f.Values[x.Index]
 if v.Type==0||int(v.Type)>=len(p.Types){return false}
 actual:=p.Types[v.Type].Go
 if !types.Identical(actual,types.Typ[types.Int])&&!types.Identical(actual,types.Typ[types.UntypedInt]){return false}
 if idx.block!=site.block||idx.index+1!=site.index{return false}
 return typedIRRecoverSampledScalarValues(p,f,site,[]IRValueID{x.Index},[]ast.Expr{source.Index},[]types.Type{actual})
}

func(s *typedIRRecoverSliceIndexPlan) matches(p *IRProgram,k typedIRRecoverSite,i IRInstr)bool{
 if s==nil{return false};old,ok:=s.sites[k];if !ok||!reflect.DeepEqual(old.instruction,i){return false}
 fresh,ok:=typedIRRecoverSliceIndexes(p);return ok&&fresh!=nil&&reflect.DeepEqual(s,fresh)
}
