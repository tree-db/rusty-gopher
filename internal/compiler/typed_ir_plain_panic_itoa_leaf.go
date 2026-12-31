package compiler

import (
 "go/types"
 "reflect"
)

// Retained canonical Itoa is a generated caller invoking the already
// checked decimal carrier, not an opaque native callback into generated
// code. This is an independent whole-import leaf for ordinary plain
// panic only; it neither prepares a stock owner nor changes startup.
func typedIRPlainPanicItoaLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
 if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||
  !imported.Complete()||imported.Path()!="strconv"||!q.ownsStandardImport(source,imported){return false}
 actual,err:=q.actualStockPackage("strconv")
 if err!=nil||actual!=imported{return false}
 o:=q.nativeNumError
 if o==nil||o.q!=q||o.stockTxn!=q.stock||o.profile!=p.StockProfile||o.stock!=imported||
  !o.owns(p,source,imported)||o.unitItoa!=nil||o.box!=nil||o.radixUsed||
  len(o.parseFloatSites)!=0||len(o.factoryMethods)!=0||
  q.demanded[o.unwrapKey]||len(o.itoaReferences)!=1||
  !typedIRPlainPanicItoaNoNativeReceiver(p,q,o,imported){return false}
 b:=q.stock.bindings
 if b==nil||b.Program!=p||b.Graph==nil{return false}
 ownerID:=p.packageIDs[source]
 if ownerID==0||int(ownerID)>=len(p.Packages){return false}
 src:=p.SourcePackage(ownerID)
 if src==nil||src.Type!=source||src.Info==nil||p.Packages[ownerID].Source!=src||
  !typedIRItoaSelectedBodies(b,src,ownerID){return false}
 origin,ok:=imported.Scope().Lookup("Itoa").(*types.Func)
 if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=imported||o.itoa!=origin{return false}
 r:=o.itoaReferences[0]
 if r==nil||r.ref==nil{return false}
 site:=r.ref
 if site.program!=p||site.bindings!=b||site.source!=src||site.origin!=origin||
  site.caller==nil||site.caller.Package!=ownerID||p.Function(site.caller.Symbol)!=site.caller||
  site.expression==nil||site.use==nil||src.Info.Uses[site.use]!=origin||
  site.instance==nil||site.instance.Origin!=origin||!site.instance.External||
  b.Graph.Instance(site.instance.ID)!=site.instance||
  site.signature==nil||!irStdSignature(site.signature,false,[]types.Type{types.Typ[types.Int]},[]types.Type{types.Typ[types.String]})||
  site.instruction.Op!=IRFuncRef||site.instruction.Symbol!=site.symbol||site.instruction.Instance!=site.instance.ID{return false}
 actualOwner,actualInstance:=typedIRMethodSiteSourceOwner(b,site.caller,site.expression)
 if actualOwner!=src||actualInstance==nil||actualInstance.ID!=site.caller.Instance{return false}
 // The ordinary retained owner authenticates all source operands, the
 // immutable helper formal, every terminal, and the exact current
 // physical reference. Rebuild it via the existing source owner once.
 if o.revalidate()!=nil{return false}

 // Independent full checked lexical import census, including dormant
 // source uses; no same-signature alternate object or additional
 // direct/native operation receives authority through this leaf.
 lexical:=0
 seenPackages:=map[*types.Package]bool{}
 for _,pkg:=range p.Packages[1:]{
  actualSource:=pkg.Source
  if actualSource==nil||actualSource.Type==nil||actualSource.Info==nil||
   seenPackages[actualSource.Type]{return false}
  seenPackages[actualSource.Type]=true
  for id,obj:=range actualSource.Info.Uses{
   if obj==nil||obj.Pkg()!=imported{continue}
   if actualSource!=src||id!=site.use||obj!=origin{return false}
   lexical++
  }
 }
 if lexical!=1{return false}
 // The selected external instance/physical use roster is independent
 // of the lexical count and of the native owner's retained-ref census.
 instances:=0
 for _,inst:=range b.Graph.Instances(){
  if inst==nil||inst.Origin==nil||inst.Origin.Pkg()!=imported{continue}
  if inst!=site.instance||inst.Origin!=origin{return false}
  instances++
 }
 if instances!=1{return false}
 physical:=0
 importedSymbol:=func(id IRSymbolID)bool{
  if id==0{return false}
  if int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return true}
  obj:=p.Symbols[id].Object
  return obj!=nil&&obj.Pkg()==imported
 }
 // Globals are part of the physical owner inventory even if no
 // load/store currently names them. Do not rely on a copied symbol's
 // numeric package slot to prove its actual Go object ownership.
 for _,pkg:=range p.Packages[1:]{
  for _,global:=range pkg.Globals{if global==0||importedSymbol(global){return false}}
 }
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return false}
  if importedSymbol(f.Receiver){return false}
  for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
   for _,id:=range group{if importedSymbol(id){return false}}
  }
  for _,place:=range f.Places{if importedSymbol(place.Symbol){return false}}
  for _,block:=range f.Blocks{
   for j,i:=range block.Instrs{
    fromImport:=importedSymbol(i.Symbol)
    if i.Instance!=0{
     inst:=b.Graph.Instance(i.Instance)
     if inst==nil{return false}
     if inst.Origin!=nil&&inst.Origin.Pkg()==imported{fromImport=true}
    }
    if !fromImport{continue}
    if f!=site.caller||block.ID!=site.block||j!=site.index||
     i.Op!=IRFuncRef||i.Symbol!=site.symbol||i.Instance!=site.instance.ID||
     !reflect.DeepEqual(i,site.instruction){return false}
    physical++
   }
  }
 }
 return physical==1
}

// The shared Error method key is demanded by the formatter contract
// even for scalar operands. A native method can actually be selected
// only for a concrete boxed or nested receiver (the same activation
// predicate as dynamicMethodRoots/bindDynamicMethods). This receipt
// checks absence of those native receivers and actual bound selections,
// without changing or clearing any shared method demand.
func typedIRPlainPanicItoaNoNativeReceiver(p *IRProgram,q *typedIRInterfacePlanner,o *typedIRNumErrorOwner,imported *types.Package)bool{
 if p==nil||q==nil||q.program!=p||o==nil||o.q!=q||o.stock!=imported||imported==nil||
  o.record==nil||o.ptr==nil||q.nativeNumErrorMethods==nil||len(q.nativeNumErrorMethods)!=0{return false}
 for _,row:=range []struct{id IRTypeID;typ types.Type}{{o.recordID,o.record},{o.pointerID,o.ptr}}{
  if row.id==0||int(row.id)>=len(p.Types)||p.Types[row.id].ID!=row.id||p.Types[row.id].Go==nil||
   !types.Identical(p.Types[row.id].Go,row.typ)||q.boxed[row.id]||q.fmtNestedMethods[row.id]!=0{return false}
 }
 seen:=map[IRTypeID]bool{}
 for _,d:=range q.dynamic{
  if d==nil||d.ID==0||int(d.ID)>=len(p.Types)||p.Types[d.ID].ID!=d.ID||d.Go==nil||
   p.Types[d.ID].Go==nil||!types.Identical(p.Types[d.ID].Go,d.Go)||seen[d.ID]{return false}
  seen[d.ID]=true
  boxed,nested:=q.boxed[d.ID],q.fmtNestedMethods[d.ID]
  if (types.Identical(d.Go,o.record)||types.Identical(d.Go,o.ptr))&&(boxed||nested!=0){return false}
  for _,m:=range d.Methods{
   if m.Method==nil||m.Selection==nil||m.Selection.Obj()!=m.Method||
    m.Signature==nil||m.ID==0||m.SignatureID==0||int(m.SignatureID)>=len(p.Types)||
    p.Types[m.SignatureID].ID!=m.SignatureID||p.Types[m.SignatureID].Go==nil||
    !types.Identical(p.Types[m.SignatureID].Go,m.Signature){return false}
   if m.Method.Pkg()==imported&&(boxed&&q.demanded[m.ID]||nested==m.ID){return false}
  }
 }
 // A malformed or copied generic symbol binding must not stand in
 // for a selected native method either.
 for selection:=range q.methodSymbols{
  if selection==nil||selection.Obj()==nil||selection.Obj().Pkg()==imported{return false}
 }
 return true
}
