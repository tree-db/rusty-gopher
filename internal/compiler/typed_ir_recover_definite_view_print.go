package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "slices"
)

// A slice-view print is never a formatting grant. Its descriptor may
// only be produced at a source-joined two-index expression that must
// panic before the immediate sole canonical println consumes it.
func typedIRRecoverDefinitelyFaultingSlicePrint(p *IRProgram,site typedIRRecoverSite,i IRInstr,header,at typedIRRecoverSite,obs IRInstr,row IRSymbol,sl *types.Slice,initLen ast.Expr,initSource *Package)bool{
 f:=site.owner
 if f==nil||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Decl.Body!=f.Body||f.Decl.Name==nil||f.Decl.Name.Name=="init"||
   !typedIRRecoverExactInstruction(p,site,i)||!typedIRRecoverExactInstruction(p,at,obs)||
   i.Op!=IRSliceView||i.Symbol!=0||i.Callee!=0||i.BoundMask!=3||len(i.Places)!=0||len(i.Inputs)!=3||len(i.Results)!=1||
   obs.Op!=IRCall||obs.Symbol==0||int(obs.Symbol)>=len(p.Symbols)||p.Symbols[obs.Symbol].Object!=types.Universe.Lookup("println")||
   obs.Callee!=0||len(obs.Results)!=0||len(obs.Places)!=0||len(obs.Inputs)!=1||obs.Inputs[0]!=i.Results[0]||
   at.block!=site.block||at.index!=site.index+1||initSource==nil||initSource.Info==nil{return false}
 tv:=initSource.Info.Types[initLen]
 if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
 capacity,ok:=constant.Int64Val(tv.Value)
 if !ok||capacity<0||capacity>65536{return false}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{return false}
 // Authenticate the sole original checked source println and the exact
 // two explicit source bounds, separately from its physical call row.
 var call *ast.CallExpr;count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
   if _,nested:=n.(*ast.FuncLit);nested{return false}
   if c,ok:=n.(*ast.CallExpr);ok&&p.SpanNode(c)==obs.Span{call=c;count++}
   return true
 })
 if count!=1||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
 fun,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||pkg.Info.Uses[fun]!=types.Universe.Lookup("println")||
    !typedIRRecoverBuiltinSource(p,f,obs,p.Symbols[obs.Symbol].Object){return false}
 source,ok:=ast.Unparen(call.Args[0]).(*ast.SliceExpr)
 if !ok||source.Slice3||source.Max!=nil||source.Low==nil||source.High==nil||
    p.SpanNode(source)!=i.Span||!types.Identical(pkg.Info.TypeOf(source),sl)||
    i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,sl){return false}
 base,ok:=ast.Unparen(source.X).(*ast.Ident)
 if !ok||pkg.Info.Uses[base]!=row.Object||!types.Identical(pkg.Info.TypeOf(source.X),sl){return false}
 hdr:=f.Blocks[header.block].Instrs[header.index]
 if hdr.Span!=p.SpanNode(base)||len(hdr.Results)!=1||hdr.Results[0]!=i.Inputs[0]{return false}
 result:=i.Results[0]
 if result==0||int(result)>=len(f.Values)||f.Values[result].ID!=result||f.Values[result].Type!=i.Type||f.Values[result].Span!=i.Span{return false}
 args:=[]ast.Expr{source.Low,source.High};expected:=make([]types.Type,2)
 for j,id:=range i.Inputs[1:]{
   if id==0||int(id)>=len(f.Values){return false}
   t:=f.Values[id].Type;if t==0||int(t)>=len(p.Types){return false}
   ty:=p.Types[t].Go
   if !types.Identical(ty,types.Typ[types.Int])&&!types.Identical(ty,types.Typ[types.UntypedInt]){return false}
   expected[j]=ty
 }
 if !typedIRRecoverSampledScalarValues(p,f,site,i.Inputs[1:],args,expected){return false}
 lo,ok1:=typedIRRecoverDefinitelyKnownBound(p,f,pkg,site,i.Inputs[1],args[0],site.index-2)
 hi,ok2:=typedIRRecoverDefinitelyKnownBound(p,f,pkg,site,i.Inputs[2],args[1],site.index-1)
 if !ok1||!ok2{return false}
 // Go two-index slice bounds check high against capacity before the
 // low-vs-high check; only prove certain faulting, not arbitrary
 // formatting or the panic marker itself (ordinary view handles that).
 return hi>capacity||hi<0||lo<0||lo>hi
}

// Exact integer constant, or a single original local ValueSpec with
// an immutable constant initializer and one sampled checked load in
// the same verified physical block. No address/alias/capture, later
// stores, redeclarations or storage-zero metadata are admitted.
func typedIRRecoverDefinitelyKnownBound(p *IRProgram,f *IRFunction,pkg *Package,site typedIRRecoverSite,value IRValueID,arg ast.Expr,sampleIndex int)(int64,bool){
 tv:=pkg.Info.Types[arg]
 if tv.Value!=nil&&tv.Value.Kind()==constant.Int{return constant.Int64Val(tv.Value)}
 bad:=func()(int64,bool){return 0,false}
 id,ok:=ast.Unparen(arg).(*ast.Ident)
 if !ok||sampleIndex<0||site.block==0||int(site.block)>=len(f.Blocks){return bad()}
 obj,ok:=pkg.Info.Uses[id].(*types.Var)
 if !ok||obj==nil||!types.Identical(obj.Type(),types.Typ[types.Int]){return bad()}
 sample:=f.Blocks[site.block].Instrs[sampleIndex]
 if sample.Op!=IRLoad||len(sample.Results)!=1||sample.Results[0]!=value||len(sample.Places)!=1{return bad()}
 plid:=sample.Places[0];if plid==0||int(plid)>=len(f.Places){return bad()}
 slot:=f.Places[plid].Symbol
 if slot==0||int(slot)>=len(p.Symbols)||!slices.Contains(f.Locals,slot)||p.Symbols[slot].Object!=obj||
    p.Symbols[slot].Global||p.Symbols[slot].External||p.Symbols[slot].Type==0||int(p.Symbols[slot].Type)>=len(p.Types)||
    !types.Identical(p.Types[p.Symbols[slot].Type].Go,obj.Type()){return bad()}
 typ:=p.Symbols[slot].Type
 for _,r:=range f.Locals{if r!=slot&&r!=0&&int(r)<len(p.Symbols)&&p.Symbols[r].Object==obj{return bad()}}
 // Only an actual local var introduced by a top-level declarative
 // statement in this function and this one source identifier use.
 var spec *ast.ValueSpec;defs,uses:=0,0
 for _,stmt:=range f.Decl.Body.List{
   decl,ok:=stmt.(*ast.DeclStmt);if !ok{continue}
   g,ok:=decl.Decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
   for _,s:=range g.Specs{
     v,ok:=s.(*ast.ValueSpec);if !ok||len(v.Names)!=1||len(v.Values)!=1{continue}
     if pkg.Info.Defs[v.Names[0]]==obj{spec=v;defs++}
   }
 }
 ast.Inspect(f.Body,func(n ast.Node)bool{
   if a,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[a]==obj{uses++}
   return true
 })
 if defs!=1||uses!=1||spec==nil{return bad()}
 rhs:=ast.Unparen(spec.Values[0]);ct:=pkg.Info.Types[spec.Values[0]]
 if ct.Value==nil||ct.Value.Kind()!=constant.Int{return bad()}
 n,ok:=constant.Int64Val(ct.Value);if !ok{return bad()}
 whole:=func(pl IRPlaceID)bool{
  if pl==0||int(pl)>=len(f.Places){return false};x:=f.Places[pl]
  return x.ID==pl&&x.Kind==IRPlaceSymbol&&x.Symbol==slot&&x.Type==typ&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
 }
 // Any same-object storage alias, alternate symbol or projected place
 // is incompatible with exact immutable scalar sampling.
 for j,x:=range f.Places{if j==0{continue};if x.Symbol==slot&&!whole(IRPlaceID(j))||x.Parent!=0&&whole(x.Parent){return bad()}}
 loads,stores,declares:=0,0,0;declIndex,storeIndex:=-1,-1
 usesByPlace:=map[IRPlaceID]int{}
 for _,b:=range f.Blocks[1:]{for at,op:=range b.Instrs{
   if op.Symbol==slot{
     if op.Op!=IRDeclare||b.ID!=site.block||op.Type!=typ||op.Span!=p.SpanNode(spec)||
        len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||op.Callee!=0{return bad()}
     declares++;declIndex=at
   }
   for _,pl:=range op.Places{if whole(pl){
     usesByPlace[pl]++
     if b.ID!=site.block||op.Callee!=0||op.Symbol!=0||len(op.Places)!=1{return bad()}
     switch op.Op{
      case IRStore:
       if len(op.Inputs)!=1||len(op.Results)!=0||op.Span!=p.SpanNode(spec){return bad()}
       stores++;storeIndex=at
      case IRLoad:
       if at!=sampleIndex||len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=value{return bad()}
       loads++
      default:return bad()
     }
   }}
 }}
 for j:=range f.Places{if whole(IRPlaceID(j))&&usesByPlace[IRPlaceID(j)]!=1{return bad()}}
 if declares!=1||stores!=1||loads!=1||declIndex<=0||storeIndex!=declIndex+1||storeIndex>=sampleIndex{return bad()}
 ops:=f.Blocks[site.block].Instrs;producer:=ops[declIndex-1];store:=ops[storeIndex]
 if producer.Op!=IRConst||producer.Span!=p.SpanNode(rhs)||producer.Symbol!=0||producer.Callee!=0||
    len(producer.Places)!=0||len(producer.Inputs)!=0||len(producer.Results)!=1||producer.Constant==nil||
    producer.Constant.Kind()!=constant.Int||!constant.Compare(producer.Constant,token.EQL,ct.Value)||
    producer.Results[0]!=store.Inputs[0]||producer.Results[0]==0||int(producer.Results[0])>=len(f.Values){return bad()}
 v:=f.Values[producer.Results[0]]
 if v.ID!=producer.Results[0]||v.Type!=producer.Type||v.Span!=producer.Span||producer.Type==0||int(producer.Type)>=len(p.Types)||
    !types.Identical(p.Types[producer.Type].Go,types.Typ[types.Int])&&!types.Identical(p.Types[producer.Type].Go,types.Typ[types.UntypedInt]){return bad()}
 matches,usesSSA:=0,0
 for _,b:=range f.Blocks[1:]{
   for _,input:=range b.Term.Inputs{if input==v.ID{usesSSA++}}
   for _,op:=range b.Instrs{
     for _,r:=range op.Results{if r==v.ID{matches++}}
     for _,input:=range op.Inputs{if input==v.ID{usesSSA++}}
     if op.Callee==v.ID{usesSSA++}
   }
 }
 for _,place:=range f.Places{if place.Base==v.ID{usesSSA++};if place.Index==v.ID{usesSSA++}}
 if matches!=1||usesSSA!=1{return bad()}
 return n,true
}
