package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "sort"
)

// This receipt proves only that the existing ordinary source initializer
// schedule already equals the local projection of the complete actual
// selected package DAG. It grants no stock startup action or provider.
// Other ordinary import, startup action, and source checks remain
// responsible for their own physical effects.
func typedIRWholeSelectedLocalStartupProjection(p *IRProgram)([32]byte,bool){
 var zero [32]byte
 if p==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||
    !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||len(p.Packages)<3{return zero,false}
 profile:=p.StockProfile
 rows:=map[string][]string{}
 locals:=map[string]IRPackageID{}
 add:=func(path string,deps []string,remap map[string]string)bool{
  if _,ok:=rows[path];ok||path==""{return false}
  for from,to:=range remap{if from!=to{return false}}
  seen:=map[string]bool{}
  for _,dep:=range deps{if dep==""||seen[dep]{return false};seen[dep]=true}
  rows[path]=append([]string(nil),deps...)
  sort.Strings(rows[path])
  return true
 }
 if len(profile.packages)!=len(p.StockPaths){return zero,false}
 for path,m:=range profile.packages{
  if m.ImportPath!=path||!m.Standard||!m.Goroot||m.ForTest!=""||
     !p.StockPaths[path]||!add(path,m.Imports,m.ImportMap){return zero,false}
 }
 main:=p.Function(p.Entry)
 if main==nil||main.Package==0||int(main.Package)>=len(p.Packages){return zero,false}
 mainPath:=""
 for i:=1;i<len(p.Packages);i++{
  row:=&p.Packages[i];source:=p.SourcePackage(row.ID)
  if row.ID!=IRPackageID(i)||source==nil||source.Type==nil||!source.Type.Complete()||
     source.Type.Path()!=row.Path||source.ImportPath!=row.Path||source.Standard||source.Goroot||
     source.Module==nil||!source.Module.Main||source.Module.Dir==""||source.ForTest!=""||
     p.packageIDs[source.Type]!=row.ID{return zero,false}
  if _,ok:=locals[row.Path];ok{return zero,false}
  if row.ID==main.Package{
   if source.DepOnly||source.Name!="main"||source.Type.Name()!="main"{return zero,false}
   mainPath=row.Path
  }else if !source.DepOnly{return zero,false}
  locals[row.Path]=row.ID
  checked:=make([]string,0,len(source.Type.Imports()))
  for _,dep:=range source.Type.Imports(){
   if dep==nil||!dep.Complete(){return zero,false}
   if id:=p.packageIDs[dep];id!=0{
    if selected:=p.SourcePackage(id);selected==nil||selected.Type!=dep{return zero,false}
   }else{
    if !p.StockPaths[dep.Path()]{return zero,false}
    selected,err:=p.Compiler.ext.Import(dep.Path())
    if err!=nil||selected!=dep{return zero,false}
   }
   checked=append(checked,dep.Path())
  }
  if !typedIRStockInventorySameSet(source.Imports,checked)||!add(row.Path,source.Imports,source.ImportMap){return zero,false}
 }
 if mainPath==""{return zero,false}
 names:=make([]string,0,len(rows))
 for path,deps:=range rows{
  names=append(names,path)
  for _,dep:=range deps{if _,ok:=rows[dep];!ok{return zero,false}}
 }
 sort.Strings(names)
 // Every selected row must belong to this actual command dependency
 // closure. Do not manufacture a ready task for an unrelated stock row.
 reachable:=map[string]bool{}
 var visit func(string)
 visit=func(path string){if reachable[path]{return};reachable[path]=true;for _,dep:=range rows[path]{visit(dep)}}
 visit(mainPath)
 if len(reachable)!=len(rows){return zero,false}
 seen:=map[string]bool{}
 full:=make([]string,0,len(names))
 projected:=make([]IRPackageID,0,len(locals))
 for len(full)<len(names){
  next:=""
  for _,path:=range names{
   if seen[path]{continue}
   ready:=true
   for _,dep:=range rows[path]{if !seen[dep]{ready=false;break}}
   if ready{next=path;break}
  }
  if next==""{return zero,false}
  seen[next]=true;full=append(full,next)
  if id:=locals[next];id!=0{projected=append(projected,id)}
 }
 if len(projected)!=len(locals)||len(p.InitPackages)!=len(locals){return zero,false}
 for j,id:=range projected{if id!=p.InitPackages[j]{return zero,false}}
 // The comparable receipt rejoins the complete selected row/edge
 // roster and projected local IR identities during provider revalidation.
 // Quoted fields preserve unambiguous boundaries.
 var fingerprint bytes.Buffer
 fmt.Fprintf(&fingerprint,"entry=%q\n",mainPath)
 for _,path:=range names{
  fmt.Fprintf(&fingerprint,"row=%q local=%d deps=%d\n",path,locals[path],len(rows[path]))
  for _,dep:=range rows[path]{fmt.Fprintf(&fingerprint,"edge=%q\n",dep)}
 }
 for _,path:=range full{fmt.Fprintf(&fingerprint,"ready=%q\n",path)}
 for _,id:=range projected{fmt.Fprintf(&fingerprint,"local=%d\n",id)}
 return sha256.Sum256(fingerprint.Bytes()),true
}
