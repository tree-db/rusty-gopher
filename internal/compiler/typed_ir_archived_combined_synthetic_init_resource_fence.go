package compiler

// Combined candidate-only fence required before entry-shaped resource
// observation helpers skip a synthetic original InitOwner frame.
// Actual ordinary source function bodies reached from startup remain
// in their same combined graph and are scanned by those helpers.
import (
 "fmt"
 "go/ast"
 "go/types"
)

func typedIROwnedArchivedCombinedResourceType(c *typedIROwnedArchivedCombinedStartupCandidate,t types.Type)bool{
 if c==nil||c.dynamic==nil||c.dynamic.roster==nil{return true}
 seen:=map[types.Type]bool{}
 var visit func(types.Type)bool
 visit=func(t types.Type)bool{
  if t==nil{return false}
  switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
  t=types.Unalias(t)
  if types.Identical(t,c.dynamic.owner)||types.Identical(t,c.dynamic.roster.child)||types.Identical(t,c.dynamic.roster.target){return true}
  if seen[t]{return false};seen[t]=true
  switch x:=t.(type){
   case *types.Named:for j:=0;j<typedIRArgLen(x.TypeArgs());j++{if visit(x.TypeArgs().At(j)){return true}};return visit(x.Underlying())
   case *types.Pointer:return visit(x.Elem())
   case *types.Array:return visit(x.Elem())
   case *types.Slice:return visit(x.Elem())
   case *types.Map:return visit(x.Key())||visit(x.Elem())
   case *types.Chan:return visit(x.Elem())
   case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
   case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
   case *types.Signature:if x.Recv()!=nil&&visit(x.Recv().Type()){return true};return visit(x.Params())||visit(x.Results())
   case *types.Interface:x.Complete();for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}};for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
   case *types.TypeParam:return visit(x.Constraint())
   case *types.Union:for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
  }
  return false
 }
 return visit(t)
}

func typedIROwnedArchivedCombinedSyntheticResourceSourceFence(source *IRProgram,q *typedIRInstanceGraph,x *typedIRInstance)error{
 fail:=func(detail string)error{return fmt.Errorf("unproved actual combined synthetic initializer resource separation: %s",detail)}
 if !typedIROwnedArchivedCombinedSourceScope(source,q)||x==nil||!x.InitOwner||x.Package==nil||x.Package.Type==nil||
 x.Package.Info==nil||q.Initializer(x.Package.Type)!=x.ID{return fail("exact synthetic original initializer owner")}
 cut:=q.archiveCutObservation;c:=cut.combinedStartup
 selected:=0
 for ordinal,root:=range x.Package.Info.InitOrder{
  keep,e:=cut.checkedProjectedInitializer(x.Package,ordinal,root);if e!=nil{return e};if !keep{continue};selected++
  if root==nil||root.Rhs==nil{return fail("actual selected root RHS")}
  for _,lhs:=range root.Lhs{if lhs==nil||typedIROwnedArchivedCombinedResourceType(c,lhs.Type()){return fail("opaque resource global initializer")}}
  invalid:=false
  ast.Inspect(root.Rhs,func(n ast.Node)bool{
   if n==nil||invalid{return false}
   switch a:=n.(type){
   case *ast.FuncLit:invalid=true;return false
   case *ast.Ident:
    if o:=x.Package.Info.Uses[a];o!=nil{
     if fn,ok:=o.(*types.Func);ok&&cut.rows[fn.Origin()].ID!=""{invalid=true;return false}
     if typedIROwnedArchivedCombinedResourceType(c,o.Type()){invalid=true;return false}
    }
   case *ast.CallExpr:
    if ref,ok:=q.Resolve(x.ID,a.Fun);ok{
     if ref.DynamicInterface||ref.Origin!=nil&&cut.rows[ref.Origin].ID!=""||typedIROwnedArchivedCombinedResourceType(c,ref.Signature){invalid=true;return false}
    }
   }
   if e,ok:=n.(ast.Expr);ok{if tv,known:=x.Package.Info.Types[e];known&&typedIROwnedArchivedCombinedResourceType(c,tv.Type){invalid=true;return false}}
   return true
  })
  if invalid{return fail("actual selected startup RHS can observe/pass the owned resource or has unresolved dynamic/closure use")}
 }
 if selected==0{return fail("no actual selected synthetic source roots")}
 return nil
}

func typedIROwnedArchivedCombinedSyntheticResourceIRFence(p *IRProgram,b *typedIRInstanceBindings,source *IRProgram,f *IRFunction)error{
 fail:=func(detail string)error{return fmt.Errorf("unproved actual combined synthetic initializer resource IR separation: %s",detail)}
 if !typedIROwnedArchivedCombinedIRScope(p,b,source)||f==nil||!f.InitOwner||p.Function(f.Symbol)!=f||
 f.Closure!=0||len(f.Captures)!=0||f.Receiver!=0{return fail("exact combined synthetic startup IR frame")}
 q:=b.Graph;c:=q.archiveCutObservation.combinedStartup
 if e:=typedIROwnedArchivedCombinedSyntheticResourceSourceFence(source,q,q.Instance(f.Instance));e!=nil{return e}
 checked:=func(id IRTypeID)bool{return id>0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil&&!typedIROwnedArchivedCombinedResourceType(c,p.Types[id].Go)}
 for _,v:=range f.Values[1:]{if !checked(v.Type){return fail("actual emitted synthetic initializer resource value type")}}
 for _,v:=range f.Places[1:]{if v.Kind==IRPlaceBlank&&v.Type==0{continue};if !checked(v.Type){return fail("actual synthetic initializer resource place type")}}
 for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
  if i.Op==IRCallInterface||i.Op==IRMakeClosure||i.Op==IRManualInvoke||i.Op==IRManualLocalResourceInvoke||len(i.SelectCases)!=0{return fail("unexpected dynamic, closure or manual initializer resource IR")}
  if i.Instance!=0&&q.archiveCutObservation.seen[i.Instance]!=""{return fail("selected hand resource call in synthetic initializer")}
  if i.Type!=0&&!checked(i.Type){
   // Go signature identity ignores receiver metadata. TypeID may
   // therefore retain the same-shaped checked method signature from
   // an earlier concrete child shell even for a later actual direct
   // receiverless startup bool call. Rejoin only this exact selected
   // source/IR operation, not an arbitrary signature or method.
   if !typedIROwnedArchivedCombinedSyntheticStartupCallType(p,b,source,f,i){
    row:=IRType{};if int(i.Type)<len(p.Types){row=p.Types[i.Type]}
    path:="";if i.Span.File!=0&&int(i.Span.File)<len(source.Files){path=source.Files[i.Span.File].Path}
    name:="";if f.Symbol!=0&&int(f.Symbol)<len(p.Symbols){name=p.Symbols[f.Symbol].Name}
    return fail(fmt.Sprintf("actual synthetic initializer operation type owner=%s source=%s:%d..%d instance=%d block=%d instruction=%d op=%d type=%d kind=%d Go=%v",name,path,i.Span.Start,i.Span.End,f.Instance,block.ID,index,i.Op,i.Type,row.Kind,row.Go))
   }
  }
 }}
 return nil
}


func typedIROwnedArchivedCombinedSyntheticStartupCallType(p *IRProgram,b *typedIRInstanceBindings,source *IRProgram,f *IRFunction,i IRInstr)bool{
 if !typedIROwnedArchivedCombinedIRScope(p,b,source)||f==nil||!f.InitOwner||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
 i.Closure!=0||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Inputs)!=0||len(i.SelectCases)!=0||
 i.Spread||i.Ellipsis||i.Type==0||int(i.Type)>=len(p.Types)||i.Instance==0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return false}
 q:=b.Graph;cut:=q.archiveCutObservation;c:=cut.combinedStartup
 if c.startup==nil||cut.startup!=c.startup||c.startup.program!=source{return false}
 callee:=q.Instance(i.Instance);owner:=q.Instance(f.Instance)
 if callee==nil||callee.Origin==nil||callee.Signature==nil||callee.Signature.Recv()!=nil||callee.Signature.Variadic()||
 callee.Signature.Params().Len()!=0||len(callee.Args)!=0||!callee.External||callee.Decl==nil||callee.Decl.Body!=nil||
 owner==nil||!owner.InitOwner||owner.Package==nil||owner.Package.Info==nil||owner.Package.Type!=callee.Origin.Pkg()||
 q.Initializer(owner.Package.Type)!=owner.ID||b.functions[i.Instance]!=i.Symbol||p.Symbols[i.Symbol].Object!=callee.Origin{return false}
 selected:=c.startup.byOrigin[callee.Origin]
 if selected==nil||selected.source==nil||selected.call==nil||callee.Decl!=selected.source.decl||
 selected.receipt.Source.RootKind!="variable_initializer"||source.SpanNode(selected.call)!=i.Span{return false}
 id,ok:=c.startup.checkUse(callee.Origin,selected.use)
 if !ok||cut.startupSeen[i.Instance]!=id||cut.startupUses[callee.Origin]!=id{return false}
 ordinal:=selected.receipt.Source.RootOrdinal
 if ordinal<0||ordinal>=len(owner.Package.Info.InitOrder){return false}
 root:=owner.Package.Info.InitOrder[ordinal]
 keep,e:=cut.checkedProjectedInitializer(owner.Package,ordinal,root)
 if e!=nil||!keep||root==nil||ast.Unparen(root.Rhs)!=selected.call{return false}
 ref,ok:=q.Resolve(owner.ID,selected.call.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=callee.Origin||ref.Instance!=callee.ID||ref.DynamicInterface||
 ref.ReceiverMode!=typedIRNoReceiver||!types.Identical(ref.Signature,callee.Signature){return false}
 row:=p.Types[i.Type]
 retained,ok:=row.Go.(*types.Signature)
 if !ok||retained.Recv()==nil||row.Kind!=IRTypeSignature||!typedIRStockBoundSignatureMatches(retained,callee.Signature){return false}
 // The retained canonical signature object can hold unrelated
 // receiver metadata. Only its callable shape and exact checked
 // receiverless actual origin are relevant here.
 canonical:=typedIRSignatureWithoutReceiver(retained)
 if canonical==nil||typedIROwnedArchivedCombinedResourceType(c,canonical)||typedIROwnedArchivedCombinedResourceType(c,callee.Signature){return false}
 count:=selected.receipt.Source.ResultCount
 if count<1||count>2||callee.Signature.Results().Len()!=count||len(i.Results)!=count||len(row.Results)!=count||len(row.Params)!=0{return false}
 for k,v:=range i.Results{
  if v==0||int(v)>=len(f.Values){return false}
  t:=f.Values[v].Type
  if t==0||int(t)>=len(p.Types)||row.Results[k]!=t||!types.Identical(p.Types[t].Go,types.Typ[types.Bool])||
   !types.Identical(callee.Signature.Results().At(k).Type(),types.Typ[types.Bool]){return false}
 }
 return true
}
