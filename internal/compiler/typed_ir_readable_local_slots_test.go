package compiler

import(
 "fmt"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

// Test-only independent original dispatcher prelude table. The
// ordinary renderer declares results then actual locals in their
// checked order, reserving parameters/captures before local rows.
type readableLocalSlotOracleRow struct{name,typ,zero,text string}
func readableLocalSlotOracleRows(t *testing.T,fn *IRFunction,old string)map[IRSymbolID]readableLocalSlotOracleRow{
 t.Helper()
 lines:=strings.Split(old,"\n")
 position:=1 // ordinary function signature
 seen:=map[IRSymbolID]bool{}
 for _,group:=range [][]IRSymbolID{fn.Captures,{fn.Receiver},fn.Params}{
  for _,id:=range group{seen[id]=true}
 }
 rows:=make(map[IRSymbolID]readableLocalSlotOracleRow)
 for _,group:=range [][]IRSymbolID{fn.Results,fn.Locals}{
  for _,id:=range group{
   if seen[id]{continue}
   seen[id]=true
   if position>=len(lines)||!strings.HasPrefix(lines[position],"let mut "){t.Fatal("different original readable local prelude row",id)}
   line:=lines[position]
   position++
   name,rest,ok:=strings.Cut(strings.TrimPrefix(line,"let mut "),": ")
   typ,zero,typed:=strings.Cut(rest," = ")
   if !ok||!typed||name==""||typ==""||!strings.HasSuffix(zero,";"){t.Fatal("different original typed local prelude row",line)}
   rows[id]=readableLocalSlotOracleRow{name,typ,strings.TrimSuffix(zero,";"),line}
  }
 }
 return rows
}

// The prior full region/SSA byte oracle still applies. Permit only
// moving the identical typed original local prelude to the one actual
// zero declaration assignment of an independently admitted local slot.
func readableLocalSlotsExpected(t *testing.T,p *IRProgram,fn *IRFunction,region *typedIRReadableRegionPlan,old,want,actual string)string{
 t.Helper()
 if region==nil{return want}
 plan:=planTypedIRReadableLocalSlots(p,fn,region.moduleOwner,region)
 if plan==nil{return want}
 rows:=readableLocalSlotOracleRows(t,fn,old)
 for id:=range plan.bindings{
  row,ok:=rows[id]
  if !ok{t.Fatal("missing original local declaration oracle",id)}
  if !typedIRReadableLocalPureZero(row.typ,row.zero){continue}
  assignment:="\n"+row.name+" = "+row.zero+";\n"
  if strings.Contains(actual,assignment){continue} // retained original fallback
  if strings.Count(old,assignment)!=1||strings.Count(want,assignment)!=1||
   strings.Count(want,"\n"+row.text+"\n")!=1||strings.Count(actual,"\n"+row.text+"\n")!=1{
   t.Fatal("different actual moved local declaration oracle",row.name)
  }
  want=strings.Replace(want,row.text+"\n","",1)
  want=strings.Replace(want,assignment,"\n"+row.text+"\n",1)
 }
 return want
}

const readableLocalSlotSource=`package main
func scoped(flag bool,n int64)int64{
 var total int64
 condition:=flag
 if condition{x:=n+1;total+=x}else{x:=n-1;total-=x}
 for i:=int64(0);i<n;i++{
  var inside int64
  inside+=i
  if inside==1{continue}
  total+=inside
 }
 return total
}
func effect(n int64)int64{println(n);return n+1}
func sampled(n int64)int64{a:=effect(n);return a}
func earlySlot(a,b bool,n int)int{
 x:=0
 for i:=0;i<n;i++{
  local:=i
  if a{if b{continue};x+=local}else{x-=local}
  x+=2
 }
 return x
}
func main(){println(scoped(true,4),scoped(false,3),sampled(5),earlySlot(true,true,3))}
`

func TestTypedIRReadableLocalSlotsActualSource(t *testing.T){
 local,_:=readableStraightActualOutput(t,readableLocalSlotSource,true,false)
 p,owner:=readableStraightActualOutput(t,readableLocalSlotSource,true,true)
 fn:=readableStraightActualFunction(t,p,"scoped")
 region:=typedIRReadableRegions(p,fn,owner)
 plan:=planTypedIRReadableLocalSlots(p,fn,owner,region)
 if plan==nil{t.Fatal("missing actual local slot scope plan")}
 baseline:=readableStraightFunctionText(t,local,readableStraightActualFunction(t,local,"scoped"))
 actual:=readableStraightFunctionText(t,p,fn)
 rows:=readableLocalSlotOracleRows(t,fn,baseline)
 counts:=map[string]int{}
 for id:=range plan.bindings{
  name:=p.Symbols[id].Name
  row:=rows[id]
  if strings.Count(actual,"\n"+row.text+"\n")!=1||strings.Contains(actual,"\n"+row.name+" = "+row.zero+";\n"){
   t.Fatal("actual source local was not moved exactly once",name,actual)
  }
  counts[name]++
 }
 if counts["total"]!=1||counts["condition"]!=1||counts["x"]!=2||counts["inside"]!=1||strings.Contains(actual,"match pc {"){
  t.Fatal("actual distinct branch/loop local identities not admitted",counts,actual)
 }
 // Go 1.22+ short for-init declarations establish a fresh slot on
 // the loop post path as well as the original initialization. This
 // is deliberately outside the one-physical-declaration scope.
 var sourceLoop *ast.ForStmt
 for _,stmt:=range fn.Body.List{if loop,ok:=stmt.(*ast.ForStmt);ok{sourceLoop=loop}}
 if sourceLoop==nil{t.Fatal("missing actual checked for statement")}
 init,ok:=sourceLoop.Init.(*ast.AssignStmt)
 if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1{t.Fatal("different actual checked loop initializer")}
 ident,ok:=ast.Unparen(init.Lhs[0]).(*ast.Ident)
 if !ok{t.Fatal("missing actual loop source identifier")}
 object:=p.SourcePackage(fn.Package).Info.Defs[ident]
 var loopSlot IRSymbolID
 for _,id:=range fn.Locals{if object!=nil&&p.Symbols[id].Object==object{loopSlot=id}}
 if loopSlot==0||plan.bindings[loopSlot]!=nil||counts["i"]!=0{t.Fatal("fresh iteration slot incorrectly moved")}
 var initBlock,postBlock IRBlockID
 count:=0
 for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRDeclare||op.Symbol!=loopSlot{continue}
  count++
  if !typedIRReadableLocalDeclareShape(op)||op.Type!=p.Symbols[loopSlot].Type{t.Fatal("different actual loop declaration")}
  switch op.Span{
  case p.Span(fn.File,init):initBlock=block.ID
  case p.Span(fn.File,sourceLoop):postBlock=block.ID
  default:t.Fatal("unexpected actual loop declaration source")
  }
 }}
 if count!=2||initBlock==0||postBlock==0||initBlock==postBlock{t.Fatal("missing original and fresh iteration declarations")}
 var postContinue bool
 for _,event:=range region.events{
  if event.kind==typedIRReadableRegionContinue&&event.block==postBlock{postContinue=true}
 }
 loopRow:=rows[loopSlot]
 reset:="\n"+loopRow.name+" = "+loopRow.zero+";\n"
 loopAt:=strings.Index(actual,"loop {")
 if !postContinue||loopRow.name==""||strings.Count(actual,"\n"+loopRow.text+"\n")!=1||
  strings.Count(actual,reset)!=2||strings.Index(actual,"\n"+loopRow.text+"\n")>=strings.Index(actual,reset)||
  strings.Index(actual,reset)>=loopAt||strings.LastIndex(actual,reset)<=loopAt{
  t.Fatal("fresh iteration declarations did not retain original prelude and ordered resets",actual)
 }
 for id,row:=range rows{
  if p.Symbols[id].Name=="inside"&&strings.Index(actual,"\n"+row.text+"\n")<strings.Index(actual,"loop {"){
   t.Fatal("actual iteration-local zero declaration moved before loop",actual)
  }
 }
 want:=readableSSAExpected(t,p,fn,region,readableRegionsExpected(t,baseline,fn,region),actual)
 if actual!=want{t.Fatalf("actual local slot body changed beyond exact declarations: %s\nwant: %s",actual,want)}
 // Actual source := evaluates the direct call before declaring the
 // destination. There is no first-store fusion or earlier call.
 sampled:=readableStraightActualFunction(t,p,"sampled")
 sampleBody:=readableStraightFunctionText(t,p,sampled)
 sampleBase:=readableStraightFunctionText(t,local,readableStraightActualFunction(t,local,"sampled"))
 sampleRows:=readableLocalSlotOracleRows(t,sampled,sampleBase)
 var sampledID IRValueID
 for _,block:=range sampled.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRCall&&len(op.Results)==1{sampledID=op.Results[0]}
 }}
 var slot readableLocalSlotOracleRow
 for id,row:=range sampleRows{if p.Symbols[id].Name=="a"{slot=row}}
 callAt:=strings.Index(sampleBody,fmt.Sprintf("\nt_%d = ",sampledID))
 declareAt:=strings.Index(sampleBody,"\n"+slot.text+"\n")
 storeAt:=strings.Index(sampleBody,fmt.Sprintf("\n%s = t_%d.clone();\n",slot.name,sampledID))
 if sampledID==0||slot.name==""||callAt<0||declareAt<=callAt||storeAt<=declareAt||
  strings.Count(sampleBody,"\n"+slot.text+"\n")!=1||strings.Contains(sampleBody,"match pc {"){
  t.Fatal("actual sampled direct effect/declaration/store order changed",sampleBody)
 }
 for _,profile:=range []struct{locals,modules bool}{{false,false},{true,false},{false,true}}{
  ordinary,_:=readableStraightActualOutput(t,readableLocalSlotSource,profile.locals,profile.modules)
  original:=readableStraightActualFunction(t,ordinary,"scoped")
  body:=readableStraightFunctionText(t,ordinary,original)
  for _,row:=range readableLocalSlotOracleRows(t,original,body){
   if strings.Index(body,"\n"+row.text+"\n")>strings.Index(body,"match pc {"){t.Fatal("default/separate local declaration moved",body)}
  }
 }
}

func TestTypedIRReadableLocalSlotActualLatchFallback(t *testing.T){
 p:=readableStraightActualSource(t,readableLocalSlotSource)
 bindings,interfaces:=typedIRLocalReusablePrepare(t,p)
 owner,err:=planTypedIRReadableModules(p,bindings,nil,nil)
 if err!=nil||owner==nil{t.Fatal("missing actual local latch source owner",err)}
 fn:=readableStraightActualFunction(t,p,"earlySlot")
 region:=typedIRReadableRegions(p,fn,owner)
 original:=planTypedIRReadableLocalSlots(p,fn,owner,region)
 if original==nil{t.Fatal("missing actual local latch region")}
 var candidate IRSymbolID
 for id:=range original.bindings{if p.Symbols[id].Name=="local"{candidate=id}}
 if candidate==0{t.Fatal("missing actual body-declared scalar slot")}
 var latch IRBlockID
 for _,event:=range region.events{if event.kind==typedIRReadableRegionContinue{latch=event.block}}
 if latch==0{t.Fatal("missing actual loop latch")}
 var altered bool
 var oldPlaces []IRPlaceID
 var alteredIndex int
 oldPlaceCount:=len(fn.Places)
 for index,op:=range fn.Blocks[latch].Instrs{
  if op.Op!=IRLoad||len(op.Places)!=1{continue}
  prior:=fn.Places[op.Places[0]]
  if prior.Type!=p.Symbols[candidate].Type{continue}
  newPlace:=fn.NewPlace(IRPlace{Kind:IRPlaceSymbol,Symbol:candidate,Type:prior.Type,Span:prior.Span})
  alteredIndex,oldPlaces=index,op.Places
  fn.Blocks[latch].Instrs[index].Places=[]IRPlaceID{newPlace}
  altered=true
  break
 }
 if !altered{t.Fatal("missing actual scalar latch load")}
 defer func(){
  fn.Blocks[latch].Instrs[alteredIndex].Places=oldPlaces
  fn.Places=fn.Places[:oldPlaceCount]
 }()
 changed:=typedIRReadableRegions(p,fn,owner)
 if changed==nil||changed.dominators.lca(original.bindings[candidate].block,latch)!=original.bindings[candidate].block{
  t.Fatal("changed actual latch use is not CFG-dominated")
 }
 modified:=planTypedIRReadableLocalSlots(p,fn,owner,changed)
 if modified==nil||modified.bindings[candidate]!=nil{t.Fatal("out-of-scope latch use incorrectly moved local")}
 // Exercise both actual emitters while the verifier-valid scalar
 // place use remains changed. No source or executable is replayed.
 p.Compiler.typedIRReadableLocals=true
 statics,err:=prepareTypedIRReadableStaticNames(p)
 if err!=nil{t.Fatal(err)}
 emitter:=irRustEmitter{p:p,interfaces:interfaces,readableLocals:true,readableStatics:statics}
 baseline,err:=emitter.function(fn)
 if err!=nil{t.Fatal("actual local dispatcher",err)}
 p.Compiler.typedIRReadableModules=true
 p.readableModulePlan=owner
 actual,err:=emitter.function(fn)
 p.readableModulePlan=nil
 if err!=nil{t.Fatal("actual structured local latch",err)}
 rows:=readableLocalSlotOracleRows(t,fn,baseline)
 retained:=rows[candidate]
 bodyAt:=strings.Index(actual,"'rg_body_")
 declarationAt:=strings.Index(actual,"\n"+retained.text+"\n")
 resetAt:=strings.Index(actual,"\n"+retained.name+" = "+retained.zero+";\n")
 if bodyAt<0||declarationAt<0||declarationAt>=bodyAt||resetAt<=bodyAt||strings.Contains(actual,"match pc {"){
  t.Fatal("actual cross-latch local lost prelude/reset fallback",actual)
 }
 otherMoved:=false
 for id:=range modified.bindings{
  row:=rows[id]
  if strings.Count(actual,"\n"+row.text+"\n")==1&&!strings.Contains(actual,"\n"+row.name+" = "+row.zero+";\n"){otherMoved=true}
 }
 if !otherMoved{t.Fatal("cross-latch fallback disabled unrelated source locals",actual)}
 want:=readableSSAExpected(t,p,fn,changed,readableRegionsExpected(t,baseline,fn,changed),actual)
 if actual!=want{t.Fatalf("actual mutated local latch body differs: %s\nwant: %s",actual,want)}
}

func TestTypedIRReadableLocalSlotActualCaptureAndMarkerCustody(t *testing.T){
 p,owner:=readableStraightActualOutput(t,readableLocalSlotSource,true,true)
 fn:=readableStraightActualFunction(t,p,"sampled")
 region:=typedIRReadableRegions(p,fn,owner)
 for _,mode:=range []string{"exact","provider","wrong-site","duplicate","mismatch"}{
  plan:=planTypedIRReadableLocalSlots(p,fn,owner,region)
  if plan==nil{t.Fatal("missing actual scalar local declaration",mode)}
  var id IRSymbolID
  for candidate:=range plan.bindings{if p.Symbols[candidate].Name=="a"{id=candidate}}
  if id==0{t.Fatal("missing actual source slot",mode)}
  row:=plan.bindings[id]
  op:=fn.Blocks[row.block].Instrs[row.instruction]
  if plan.prepare(id,"Vec<i64>","0")||plan.prepare(id,"i64","effect()")||!plan.prepare(id,"i64","0"){
   t.Fatal("actual pure scalar prelude admission differs",mode)
  }
  template:=&typedIRReadableLocalTemplate{owner:fn}
  // The real template requires every actual function binding to
  // appear at least once. Supply exact ordinary test rows for the
  // other bindings, leaving the selected slot entirely to the plan.
  names,err:=typedIRReadableLocalNames(p,fn,[]string{"let","mut","i64"})
  if err!=nil{t.Fatal(err)}
  prefix,wantPrefix:="{\n","{\n"
  seen:=map[IRSymbolID]bool{0:true,id:true}
  for _,group:=range [][]IRSymbolID{fn.Captures,{fn.Receiver},fn.Params,fn.Results,fn.Locals}{
   for _,other:=range group{
    if seen[other]{continue}
    seen[other]=true
    prefix+="let mut "+template.issue(fn,other)+": i64 = 0;\n"
    wantPrefix+="let mut "+names[other]+": i64 = 0;\n"
   }
  }
  marker:=template.issue(fn,id)
  baseline:=marker+" = 0;\n"
  plan.begin(fn,row.block,row.instruction,op)
  switch mode{
  case "exact","mismatch":plan.observe(fn,row.block,row.instruction,op,marker,"0",baseline)
  case "wrong-site":plan.observe(fn,row.block,row.instruction+1,op,marker,"0",baseline)
  case "duplicate":
   plan.observe(fn,row.block,row.instruction,op,marker,"0",baseline)
   plan.observe(fn,row.block,row.instruction,op,marker,"0",baseline)
  }
  if mode=="mismatch"{baseline+="// retained actual handler output\n"}
  body:=plan.finish(fn,row.block,row.instruction,op,baseline)
  raw,err:=plan.assemble(prefix+body+"}\n",len(prefix),[]typedIRReadableLocalPreludeRow{{id:id}},func(id IRSymbolID)string{return template.issue(fn,id)})
  if err!=nil{t.Fatal("actual local prelude assembly",mode,err)}
  actual,err:=template.finish(p,fn,raw)
  if err!=nil{t.Fatal("actual template occurrence custody",mode,err)}
  want:=wantPrefix+"let mut "+names[id]+": i64 = 0;\n"
  if mode!="exact"{want+=names[id]+" = 0;\n"}
  if mode=="mismatch"{want+="// retained actual handler output\n"}
  want+="}\n"
  if actual!=want||row.declared!=(mode=="exact"){t.Fatal("actual local capture/fallback differs",mode,actual,want)}
 }
}
