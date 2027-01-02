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
 metadata:=map[string]GoPackage{}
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
  metadata[path]=m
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
  metadata[row.Path]=source.GoPackage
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
 // Go's actual archive tasks are not all go list vertices. In
 // particular a taskless leaf has no init-order edge, and a zero-action
 // carrier still constrains readiness. Use the actual selected archive
 // task roster and escaped linker names, not raw import-path ordering.
 tasks,ok:=typedIRSelectedStartupTaskCensus(p,metadata,mainPath)
 if !ok||len(tasks)!=len(rows)||tasks[mainPath].size<8{return zero,false}
 active:=[]string{};symbols:=map[string]bool{}
 for path,deps:=range rows{
  task,ok:=tasks[path];if !ok{return zero,false}
  if task.size>0{
   if symbols[task.symbol]{return zero,false}
   symbols[task.symbol]=true;active=append(active,path)
  }
  for _,dep:=range deps{
   // pkginit.MakeTask retains every direct imported task as a
   // dependency. A non-task cannot carry a task-bearing import.
   if task.size==0&&tasks[dep].size>0{return zero,false}
  }
 }
 reachableTask:=func(root string)map[string]bool{
  seen:=map[string]bool{}
  var visit func(string)
  visit=func(path string){if seen[path]||tasks[path].size==0{return};seen[path]=true;for _,dep:=range rows[path]{visit(dep)}}
  visit(root);return seen
 }
 // The native runtime root is executed separately before main. It may
 // have stock actions but must never import a generated local task.
 if tasks["runtime"].size<8{return zero,false}
 for path:=range reachableTask("runtime"){if locals[path]!=0{return zero,false}}
 if len(reachableTask(mainPath))!=len(active){return zero,false}
 sort.Slice(active,func(i,j int)bool{return tasks[active[i]].symbol<tasks[active[j]].symbol})
 seen:=map[string]bool{}
 full:=make([]string,0,len(active))
 projected:=[]IRPackageID{}
 for len(full)<len(active){
  next:=""
  for _,path:=range active{
   if seen[path]{continue}
   ready:=true
   for _,dep:=range rows[path]{if tasks[dep].size>0&&!seen[dep]{ready=false;break}}
   if ready{next=path;break}
  }
  if next==""{return zero,false}
  seen[next]=true;full=append(full,next)
  // A local task with actual functions has observable initialization
  // actions. A size-eight carrier orders other tasks but emits none.
  if id:=locals[next];id!=0&&tasks[next].size>8{projected=append(projected,id)}
 }
 // Preserve the ordinary full local initializer schedule and its
 // dependency constraints. Only its observable task projection is
 // compared to the native schedule; static/taskless local slots cannot
 // borrow an observable order proof or excuse a dependency inversion.
 if len(p.InitPackages)!=len(locals){return zero,false}
 positions:=map[IRPackageID]int{}
 observed:=[]IRPackageID{}
 for j,id:=range p.InitPackages{
  if id==0||int(id)>=len(p.Packages){return zero,false}
  path:=p.Packages[id].Path
  if locals[path]!=id{return zero,false}
  if _,ok:=positions[id];ok{return zero,false};positions[id]=j
  if tasks[path].size>8{observed=append(observed,id)}
 }
 for path,id:=range locals{
  for _,dep:=range rows[path]{
   if d:=locals[dep];d!=0&&positions[d]>=positions[id]{return zero,false}
  }
 }
 if len(projected)!=len(observed){return zero,false}
 for j,id:=range projected{if id!=observed[j]{return zero,false}}
 // Seal actual archive bytes, complete selected rows and task carrier
 // edges, escaped task readiness, and the full unchanged local order.
 var fingerprint bytes.Buffer
 fmt.Fprintf(&fingerprint,"entry=%q\\n",mainPath)
 for _,path:=range names{
  task:=tasks[path]
  fmt.Fprintf(&fingerprint,"row=%q local=%d deps=%d archive=%q bytes=%d digest=%x task=%q size=%d\\n",path,locals[path],len(rows[path]),task.export,task.bytes,task.digest,task.symbol,task.size)
  for _,dep:=range rows[path]{fmt.Fprintf(&fingerprint,"edge=%q\\n",dep)}
 }
 for _,path:=range full{fmt.Fprintf(&fingerprint,"ready=%q\\n",path)}
 for _,id:=range p.InitPackages{fmt.Fprintf(&fingerprint,"local=%d\\n",id)}
 for _,id:=range projected{fmt.Fprintf(&fingerprint,"observable=%d\\n",id)}
 return sha256.Sum256(fingerprint.Bytes()),true
}
