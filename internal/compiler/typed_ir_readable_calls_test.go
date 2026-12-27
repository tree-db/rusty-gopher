package compiler

import (
 "go/ast"
 "go/types"
 "go/token"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Independent source/IR observation of the actual ordinary typed call
// graph. These are not provider, operation or runtime admission rules.
const readableDirectCallSource=`package main
var total int64
func mark(n int64)int64{total=total*10+n;println(n);return n}
func show(n int64){print(n)}
func compute(flag bool,n int64)int64{
 a:=mark(n)
 show(a)
 if flag{a+=mark(2)}else{a-=mark(3)}
 return a+mark(4)
}
func main(){println(compute(true,1),compute(false,5))}
`

type readableDirectCallObservation struct {
 code IRInstr
 name string
 instruction int
}

// Match exact checked source call sites to real IRCall operations and
// verify the ordinary direct or builtin binding. No name-based target
// lookup and no new instance or symbol allocation.
func observeReadableDirectCalls(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,fn *IRFunction)map[IRBlockID][]readableDirectCallObservation{
 t.Helper()
 if b==nil||b.Program!=p||b.Graph==nil||fn==nil||p.Function(fn.Symbol)!=fn||fn.Decl==nil||fn.Decl.Body!=fn.Body{t.Fatal("different actual checked call owner")}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked call package")}
 sites:=make(map[IRSpan]*ast.CallExpr)
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if _,literal:=node.(*ast.FuncLit);literal{return false}
  call,ok:=node.(*ast.CallExpr)
  if !ok{return true}
  span:=p.Span(fn.File,call)
  if sites[span]!=nil{t.Fatal("duplicate actual call source span")}
  sites[span]=call
  return true
 })
 actual:=make(map[IRBlockID][]readableDirectCallObservation)
 valueType:=func(id IRValueID)types.Type{
  t.Helper()
  if id==0||int(id)>=len(fn.Values)||fn.Values[id].ID!=id||!typedIRReadableScalarType(p,fn.Values[id].Type){t.Fatal("different actual scalar operand",id)}
  return p.Types[fn.Values[id].Type].Go
 }
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if op.Op!=IRCall{continue}
   site:=sites[op.Span]
   if site==nil||site.Ellipsis.IsValid()||op.Ellipsis||op.Spread||op.Callee!=0||op.Receiver!=0||len(op.FieldPath)!=0||
    op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||len(op.Places)!=0{t.Fatal("different actual direct call shape",block.ID,index)}
   delete(sites,op.Span)
   ident,ok:=ast.Unparen(site.Fun).(*ast.Ident)
   if !ok{t.Fatal("different actual direct source expression")}
   sourceObject:=pkg.Info.Uses[ident]
   symbol:=p.Symbols[op.Symbol]
   if symbol.ID!=op.Symbol||symbol.Object!=sourceObject||symbol.External{t.Fatal("different actual checked call symbol")}
   switch object:=sourceObject.(type){
   case *types.Builtin:
    if object==nil||types.Universe.Lookup(object.Name())!=object||symbol.Kind!=IRSymbolBuiltin||
     (object.Name()!="print"&&object.Name()!="println")||op.Instance!=0||
     len(op.Results)!=0||len(op.Inputs)!=len(site.Args){t.Fatal("different actual builtin call identity")}
    for _,value:=range op.Inputs{valueType(value)}
   case *types.Func:
    ref,known:=b.Graph.Resolve(fn.Instance,site.Fun)
    target:=p.Function(op.Symbol)
    instance:=b.Graph.Instance(op.Instance)
    if !known||ref.Kind!=typedIRDirectFunction||ref.Instance!=op.Instance||ref.Origin!=object||
     op.Instance==0||b.functions[op.Instance]!=op.Symbol||instance==nil||instance.External||instance.Origin!=object||
     len(instance.Args)!=0||instance.Decl==nil||target==nil||target.Instance!=op.Instance||target.Decl!=instance.Decl||
     target.Closure!=0||target.Receiver!=0||target.ManualAdapter!=0||target.localResource!=nil||
     symbol.Kind!=IRSymbolFunc||ref.Signature==nil||ref.Signature.Recv()!=nil||ref.Signature.Variadic()||
     op.Type==0||int(op.Type)>=len(p.Types)||!types.Identical(ref.Signature,p.Types[op.Type].Go)||
     len(op.Inputs)!=ref.Signature.Params().Len()||len(op.Results)!=ref.Signature.Results().Len()||len(op.Results)>1{
     t.Fatal("different actual direct call graph identity or signature",object.Name())
    }
    for i,id:=range op.Inputs{if !types.Identical(valueType(id),ref.Signature.Params().At(i).Type()){t.Fatal("different actual coerced argument type")}}
    for i,id:=range op.Results{
     if !types.Identical(valueType(id),ref.Signature.Results().At(i).Type())||fn.Values[id].Span!=op.Span{t.Fatal("different actual direct result")}
    }
   default:t.Fatal("unbound actual direct source object")
   }
   name:=sourceObject.Name()
   // Chosen scalar fixture uses a simple sampled first argument at
   // direct effect sites. Keep the observation tied to that AST node.
   if name!="print"&&name!="println"&&len(site.Args)>0{
    switch value:=ast.Unparen(site.Args[0]).(type){
    case *ast.Ident:name+=":"+value.Name
    case *ast.BasicLit:name+=":"+value.Value
    default:t.Fatal("different actual scalar witness argument")
    }
   }
   actual[block.ID]=append(actual[block.ID],readableDirectCallObservation{op,name,index})
  }
 }
 if len(sites)!=0{t.Fatal("unmatched actual source call sites",len(sites))}
 return actual
}

// Enumerate the small acyclic observation fixture's real paths, retaining
// branch successor order. A cycle or excessive path count is not evidence.
func readableDirectCallPaths(t *testing.T,fn *IRFunction,sites map[IRBlockID][]readableDirectCallObservation)[]string{
 t.Helper()
 visiting:=make(map[IRBlockID]bool)
 var paths []string
 var walk func(IRBlockID,[]string)
 walk=func(id IRBlockID,previous []string){
  if id==0||int(id)>=len(fn.Blocks)||fn.Blocks[id].ID!=id||visiting[id]||len(paths)>=8{t.Fatal("unexpected actual call path shape")}
  visiting[id]=true
  names:=append([]string(nil),previous...)
  for _,site:=range sites[id]{names=append(names,site.name)}
  term:=fn.Blocks[id].Term
  switch term.Kind{
  case IRReturn:paths=append(paths,strings.Join(names,","))
  case IRJump:
   if len(term.Targets)!=1{t.Fatal("different actual call path jump")}
   walk(term.Targets[0],names)
  case IRBranch:
   if len(term.Targets)!=2{t.Fatal("different actual call path branch")}
   walk(term.Targets[0],names);walk(term.Targets[1],names)
  default:t.Fatal("different actual call path terminator")
  }
  delete(visiting,id)
 }
 walk(fn.Entry,nil)
 return paths
}

func TestTypedIRReadableDirectScalarCallActualSource(t *testing.T){
 p:=readableStraightActualSource(t,readableDirectCallSource)
 bindings,interfaces:=typedIRLocalReusablePrepare(t,p)
 owner,err:=planTypedIRReadableModules(p,bindings,nil,nil)
 if err!=nil||owner==nil{t.Fatal("actual call fixture declaration ownership",err)}
 p.Compiler.typedIRReadableLocals=true
 p.Compiler.typedIRReadableModules=true
 if err:=emitTypedIR(p,interfaces);err!=nil{t.Fatal("actual combined call fixture source emission",err)}
 wants:=map[string][]string{
  "mark":{"println"},
  "show":{"print"},
  "compute":{"mark:n,show:a,mark:2,mark:4","mark:n,show:a,mark:3,mark:4"},
  "main":{"compute:true,compute:false,println"},
 }
 for _,name:=range []string{"mark","show","compute","main"}{
  fn:=readableStraightActualFunction(t,p,name)
  actual:=observeReadableDirectCalls(t,p,bindings,fn)
  paths:=readableDirectCallPaths(t,fn,actual)
  want:=wants[name]
  if strings.Join(paths,"|")!=strings.Join(want,"|"){t.Fatalf("actual call order %s: got %v want %v",name,paths,want)}
  body:=readableStraightFunctionText(t,p,fn)
  assertReadableDirectStructured(t,p,owner,name)
  if name=="mark"{
   // Newly admitted exact ordinary scalar global access in the same
   // fixture. Preserve its actual checked source/physical read/store
   // receipt and emitted path, while the default/separate layouts below
   // still require the original dispatcher.
   pkg:=p.SourcePackage(fn.Package)
   if pkg==nil||pkg.Type==nil{t.Fatal("missing actual global callee package")}
   object,ok:=pkg.Type.Scope().Lookup("total").(*types.Var)
   if !ok||object==nil{t.Fatal("missing actual checked global total")}
   id:=p.symbolIDs[object]
   receipt,ok:=typedIRReadableGlobals(p,fn,owner)
   if id==0||owner.globalPresentation[id]==0||!ok||receipt==nil||len(receipt.operations)!=2{t.Fatal("missing actual admitted global read/store receipt")}
   for _,place:=range receipt.places{if place.symbol!=id{t.Fatal("different actual global callee receipt",place)}}
   emitter:=irRustEmitter{p:p}
   marker:="crate::"+owner.packages[fn.Package]+"::"+emitter.unqualified(id)+".with("
   if strings.Count(body,marker)!=2{t.Fatal("different actual structured global read/store op count",body)}
  }
  // One real rendered operation for every actual physical direct or
  // builtin call, preserving the original actual call order.
  expected:=make(map[string]int)
  emitter:=irRustEmitter{p:p}
  for _,rows:=range actual{
   for _,row:=range rows{
    symbol:=p.Symbols[row.code.Symbol]
    if symbol.Kind==IRSymbolBuiltin{
     expected["crate::typed_ir_runtime::write_bytes(&output);"]++
    }else{
     expected["crate::"+owner.packages[symbol.Package]+"::"+emitter.unqualified(symbol.ID)+"("]++
    }
   }
  }
  for marker,count:=range expected{
   if strings.Count(body,marker)!=count{t.Fatal("different actual ordinary emitted call census",name,marker,count,body)}
  }
  if name=="main"{
   // Both direct results are sampled separately then passed to the
   // original builtin in the actual source evaluation order.
   rows:=actual[fn.Entry]
   if len(rows)!=3||len(rows[0].code.Results)!=1||len(rows[1].code.Results)!=1||
    len(rows[2].code.Inputs)!=2||rows[2].code.Inputs[0]!=rows[0].code.Results[0]||
    rows[2].code.Inputs[1]!=rows[1].code.Results[0]||
    rows[0].instruction>=rows[1].instruction||rows[1].instruction>=rows[2].instruction{
    t.Fatal("actual nested direct results not consumed once in source order")
   }
  }
 }
 // Default and separate opt-ins retain their original dispatch.
 for _,profile:=range []struct{locals,modules bool}{{false,false},{true,false},{false,true}}{
  ordinary,_:=readableStraightActualOutput(t,readableDirectCallSource,profile.locals,profile.modules)
  for _,name:=range []string{"mark","show","compute","main"}{
   if !strings.Contains(readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,name)),"match pc {"){
    t.Fatal("actual default/separate direct-call presentation changed",name)
   }
  }
 }
 // Source identity and actual argument positions, not a shared
 // builtin signature or just two type-compatible scalar values.
 main:=readableStraightActualFunction(t,p,"main")
 show:=readableStraightActualFunction(t,p,"show")
 var printSymbol IRSymbolID
 for _,block:=range show.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRCall{printSymbol=op.Symbol}}}
 if printSymbol==0{t.Fatal("missing actual universe print witness")}
 var changed bool
 for index,op:=range main.Blocks[main.Entry].Instrs{
  if op.Op!=IRCall||len(op.Inputs)!=2||p.Symbols[op.Symbol].Kind!=IRSymbolBuiltin{continue}
  row:=&main.Blocks[main.Entry].Instrs[index]
  old:=*row
  row.Symbol=printSymbol
  if typedIRReadableRegions(p,main,owner)!=nil{t.Fatal("same-shaped different builtin source granted")}
  *row=old
  row.Inputs=[]IRValueID{old.Inputs[1],old.Inputs[0]}
  if typedIRReadableRegions(p,main,owner)!=nil{t.Fatal("same-type swapped actual source arguments granted")}
  *row=old
  changed=true
 }
 if !changed||typedIRReadableRegions(p,main,owner)==nil{t.Fatal("actual restored builtin direct proof missing")}
 wrong:=*owner
 wrong.bindings=nil
 if typedIRReadableRegions(p,main,&wrong)!=nil{t.Fatal("missing actual call binding graph admitted")}
 // Adjacent actual indirect callable: graph provenance never recovers
 // a fixed direct target from matching scalar signature or name.
 q,indirectOwner:=readableStraightActualOutput(t,`package main
func identity(n int64)int64{return n}
func relay(f func(int64)int64,n int64)int64{return f(n)}
func main(){println(relay(identity,3))}
`,true,true)
 graph:=indirectOwner.bindings
 relay:=readableStraightActualFunction(t,q,"relay")
 var indirect int
 ast.Inspect(relay.Body,func(node ast.Node)bool{
  call,ok:=node.(*ast.CallExpr)
  if !ok{return true}
  ref,known:=graph.Graph.Resolve(relay.Instance,call.Fun)
  if !known||ref.Kind!=typedIRIndirectFunction||ref.Instance!=0{t.Fatal("actual indirect source acquired a direct target")}
  for _,block:=range relay.Blocks[1:]{
   for _,op:=range block.Instrs{
    if op.Op==IRCall&&op.Span==q.Span(relay.File,call){
     if op.Callee==0||op.Symbol!=0||op.Instance!=0{t.Fatal("actual indirect call acquired a direct IR symbol")}
     indirect++
    }
   }
  }
  return true
 })
 if indirect!=1||typedIRReadableRegions(q,relay,indirectOwner)!=nil||
  !strings.Contains(readableStraightFunctionText(t,q,relay),"match pc {"){t.Fatal("missing actual adjacent indirect fallback")}
}

func assertReadableDirectStructured(t *testing.T,p *IRProgram,owner *typedIRReadableModulePlan,name string){
 t.Helper()
 fn:=readableStraightActualFunction(t,p,name)
 if typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("actual checked direct call not structured",name)}
 body:=readableStraightFunctionText(t,p,fn)
 if strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("actual direct call retained dispatcher",name,body)}
 count:=0
 for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRCall{continue}
  count++
  for _,id:=range op.Results{
   // The actual call result is still evaluated/assigned exactly once;
   // only the audited scalar single-expression operations become lets.
   if strings.Count(body,fmt.Sprintf("\nlet mut t_%d: ",id))!=1||
    strings.Count(body,fmt.Sprintf("\nt_%d = ",id))!=1||
    strings.Contains(body,fmt.Sprintf("\nlet t_%d: ",id)){
    t.Fatal("actual direct call result changed immutable SSA authority",name,id,body)
   }
  }
 }}
 if count==0{t.Fatal("missing actual physical call witness",name)}
}

func TestTypedIRReadableCallActualCrossPackageLoop(t *testing.T){
 const module="example.test/readable_effects"
 files:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import sample "example.test/readable_effects/ops"
func print(n int64)int64{return n+1}
func process(n int64)int64{
 var total int64
 for i:=int64(0);i<n;i++{
  if i==1{continue}
  total+=sample.Mark(print(i))
 }
 return total
}
func main(){println(process(4),sample.Count())}
`,
  "ops/values.go":`package mathops
var total int64
func Mark(n int64)int64{total=total*10+n;println(n);return n}
func Count()int64{return total}
`,
 }
 dir:=t.TempDir()
 for path,source:=range files{
  file:=filepath.Join(dir,filepath.FromSlash(path))
  if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(file,[]byte(source),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil{t.Fatal("actual cross-package effect source",err)}
 bindings,interfaces:=typedIRLocalReusablePrepare(t,p)
 owner,err:=planTypedIRReadableModules(p,bindings,nil,nil)
 if err!=nil||owner==nil{t.Fatal("actual cross-package call owner",err)}
 p.Compiler.typedIRReadableLocals=true
 p.Compiler.typedIRReadableModules=true
 if err:=emitTypedIR(p,interfaces);err!=nil{t.Fatal("actual cross-package combined source emission",err)}
 assertReadableDirectStructured(t,p,owner,"process")
 assertReadableDirectStructured(t,p,owner,"main")
 fn:=readableStraightActualFunction(t,p,"process")
 shadow:=readableStraightActualFunction(t,p,"print")
 mark:=readableStraightActualFunction(t,p,"Mark")
 plan:=typedIRReadableRegions(p,fn,owner)
 if plan==nil||plan.owner!=fn{t.Fatal("missing actual call loop plan")}
 var blockID IRBlockID
 shadowIndex,markIndex:=-1,-1
 for _,block:=range fn.Blocks[1:]{for index,op:=range block.Instrs{
  if op.Op!=IRCall{continue}
  if op.Symbol==shadow.Symbol{
   if shadowIndex!=-1{t.Fatal("duplicate actual shadowed print call")}
   blockID,shadowIndex=block.ID,index
  }
  if op.Symbol==mark.Symbol{
   if blockID!=block.ID||shadowIndex<0||markIndex!=-1||index<=shadowIndex||
    len(block.Instrs[shadowIndex].Results)!=1||len(op.Inputs)!=1||op.Inputs[0]!=block.Instrs[shadowIndex].Results[0]{
    t.Fatal("actual nested shadowed print result not sampled before qualified call")
   }
   markIndex=index
  }
 }}
 if blockID==0||markIndex<0{t.Fatal("missing actual cross-package call witnesses")}
 block:=&fn.Blocks[blockID]
 site:=block.Instrs[markIndex]
 pkg:=p.SourcePackage(fn.Package)
 var selectorOK bool
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  call,ok:=n.(*ast.CallExpr)
  if !ok||p.Span(fn.File,call)!=site.Span{return true}
  selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
  selectorOK=ok&&pkg.Info.Selections[selector]==nil&&pkg.Info.Uses[selector.Sel]==p.Symbols[mark.Symbol].Object
  return true
 })
 if !selectorOK||p.Symbols[shadow.Symbol].Object==types.Universe.Lookup("print"){t.Fatal("actual checked alias/shadow source identity differs")}
 var continueBlock IRBlockID
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  statement,ok:=n.(*ast.BranchStmt)
  if !ok||statement.Tok!=token.CONTINUE{return true}
  for _,b:=range fn.Blocks[1:]{if b.Term.Kind==IRJump&&b.Term.Span==p.Span(fn.File,statement){continueBlock=b.ID}}
  return true
 })
 if continueBlock==0||continueBlock==blockID||len(fn.Blocks[continueBlock].Term.Targets)!=1{t.Fatal("missing actual source loop continue bypass")}
 post:=fn.Blocks[continueBlock].Term.Targets[0]
 if post==blockID||len(fn.Blocks[post].Instrs)==0{t.Fatal("actual continue did not target ordinary post")}
 body:=readableStraightFunctionText(t,p,fn)
 emitter:=irRustEmitter{p:p}
 shadowCall:="crate::"+owner.packages[shadow.Package]+"::"+emitter.unqualified(shadow.Symbol)+"("
 targetCall:="crate::"+owner.packages[mark.Package]+"::"+emitter.unqualified(mark.Symbol)+"("
 if strings.Count(body,shadowCall)!=1||strings.Count(body,targetCall)!=1||
  strings.Index(body,shadowCall)>=strings.Index(body,targetCall)||!strings.Contains(body,"loop {")||!strings.Contains(body,"continue;"){
  t.Fatal("actual readable loop call/alias/source order differs",body)
 }
 // Even a generated same-signature replacement is not the checked
 // source target. The original complete call receipt must refuse it.
 block.Instrs[markIndex].Symbol=shadow.Symbol
 block.Instrs[markIndex].Instance=shadow.Instance
 if typedIRReadableRegions(p,fn,owner)!=nil{t.Fatal("forged generated same-signature target granted")}
 block.Instrs[markIndex]=site
 if typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("restored actual cross-package call proof refused")}
}
