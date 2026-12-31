package compiler

import (
 "go/types"
 "strconv"
)

// The existing no-work class owns only independently authenticated
// selected native startup. Encoding contributes no callable provider.
func typedIRStockEncodingSourceSpec() typedIRStockInventorySpec{
 return typedIRStockInventorySpec{
  path:"encoding",name:"encoding",selected:[]string{"encoding.go"},
  sources:map[string]string{"encoding.go":"aacbbaa46c79ac0a47469a880b51b8e967e5dba80e2ea39ec0d6ec72441db08c"},
 }
}

// Preserve the historical singleton descriptor on every other profile,
// including the fixed capsule observer's exact cmp-only contract.
func typedIRStockOrdinaryNoopSpecs(q *typedIRInterfacePlanner)[]typedIRStockInventorySpec{
 specs:=[]typedIRStockInventorySpec{typedIRStockCmpSourceSpec()}
 if q==nil{return specs}
 p:=q.program
 if !typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)||p.Entry==0||int(p.Entry)>=len(p.Symbols)||
  p.StockProfile==nil||p.manualResourcePlan!=nil||p.selectedSubsetUse!=nil||p.selectedSubsetEndian!=nil||
  p.externalValueEmission!=nil||p.externalManualProvider!=nil||p.dependencyCapsuleProgram!=nil||
  !p.StockPaths["encoding"]{return specs}
 entry:=p.Symbols[p.Entry]
 origin,ok:=entry.Object.(*types.Func)
 src:=p.SourcePackage(entry.Package)
 f:=p.Function(p.Entry)
 if !ok||origin==nil||src==nil||src.Type==nil||src.Info==nil||entry.ID!=p.Entry||entry.Kind!=IRSymbolFunc||
  entry.External||entry.Package==0||p.packageIDs[src.Type]!=entry.Package||origin.Pkg()!=src.Type||
  origin.Origin()!=origin||src.Type.Scope().Lookup("main")!=origin||f==nil||f.Symbol!=p.Entry||
  f.Package!=entry.Package||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||src.Info.Defs[f.Decl.Name]!=origin||
  f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil{return specs}
 dep,err:=q.actualStockPackage("encoding")
 if err!=nil||dep==nil||dep.Path()!="encoding"||dep.Name()!="encoding"||!dep.Complete()||p.packageIDs[dep]!=0{return specs}
 edges:=0
 for j,row:=range p.Packages[1:]{
  source:=row.Source
  if row.ID!=IRPackageID(j+1)||source==nil||source.Type==nil||source.Info==nil||
   p.SourcePackage(row.ID)!=source||p.packageIDs[source.Type]!=row.ID{return specs}
  actual:=false
  for _,d:=range source.Type.Imports(){
   if d==nil{return specs}
   if d.Path()!="encoding"{continue}
   if actual||d!=dep{return specs}
   actual=true
  }
  sourceSpecs:=0
  for _,file:=range source.Files{
   if file==nil{return specs}
   fid:=p.fileIDs[file]
   if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=file||p.Files[fid].Package!=row.ID{return specs}
   for _,imp:=range file.Imports{
    if imp==nil||imp.Path==nil{return specs}
    path,e:=strconv.Unquote(imp.Path.Value)
    if e!=nil{return specs}
    if path!="encoding"{continue}
    var binding types.Object
    if imp.Name==nil{binding=source.Info.Implicits[imp]}else{binding=source.Info.Defs[imp.Name]}
    pkgName,ok:=binding.(*types.PkgName)
    if !ok||pkgName==nil||pkgName.Pkg()!=source.Type||pkgName.Imported()!=dep{return specs}
    sourceSpecs++
   }
  }
  if actual!=(sourceSpecs!=0){return specs}
  if actual{edges++}
 }
 if edges!=0{specs=append(specs,typedIRStockEncodingSourceSpec())}
 return specs
}
