package compiler

// Private source/IR tuple custody experiment. No provider installation,
// product admission, generated crate, original GPL source, or target run.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const rgPrivateTupleModule="example.invalid/native-tuple-source"
const rgPrivateTupleLibrary=`package radix
import "strconv"
func Decode(s string)(uint64,error){ return strconv.ParseUint(s,7,64) }
`
const rgPrivateTupleMain=`package main
import (
 "fmt"
 "example.invalid/native-tuple-source/radix"
)
func main(){
 before := "other"
 _, spare := radix.Decode(before)
 _ = spare
 input := "invalid"
 number, err := radix.Decode(input)
 if err != nil {
  fmt.Println(err)
  return
 }
 fmt.Println(number)
}
`

type rgPrivateTupleSite struct {
 block IRBlockID
 row int
 op IRInstr
}
type rgPrivateNumErrorTupleSourceReceipt struct {
 caller,callee *IRFunction
 source,calleeSource *Package
 stock *types.Package
 local,parse *types.Func
 slot IRSymbolID
 load,outer,inner rgPrivateTupleSite
 write typedIRLocalErrorWriteObservation
 retBlock IRBlockID
 returned IRTerminator
 base,bitSize int64
}
func rgPrivateTupleResult(f *IRFunction,v IRValueID)(rgPrivateTupleSite,bool){
 var out rgPrivateTupleSite
 if f==nil||v==0||int(v)>=len(f.Values){return out,false}
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   for _,id:=range op.Results{if id==v{
    if out.block!=0{return rgPrivateTupleSite{},false}
    out=rgPrivateTupleSite{block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)}
   }}
  }
 }
 return out,out.block!=0
}
func rgPrivateTupleType(p *IRProgram,f *IRFunction,v IRValueID,want types.Type)bool{
 got,err:=irInterfaceValueType(p,f,v)
 return err==nil&&got!=nil&&types.Identical(got,want)
}
func rgPrivateTupleDirectCall(i IRInstr)bool{
 return i.Op==IRCall&&i.Symbol!=0&&i.Instance!=0&&i.Callee==0&&i.Closure==0&&
  i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.Places)==0&&len(i.FieldPath)==0&&!i.Ellipsis&&!i.Spread&&
  len(i.SelectCases)==0&&!i.SelectDefault
}
func rgPrivateTupleSourceSelector(s *Package,call *ast.CallExpr,want *types.Func)bool{
 if s==nil||s.Info==nil||s.Type==nil||call==nil||want==nil||want.Pkg()==nil||call.Ellipsis.IsValid(){return false}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||s.Info.Selections[sel]!=nil||s.Info.Uses[sel.Sel]!=want{return false}
 id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return false}
 qualifier,_:=s.Info.Uses[id].(*types.PkgName)
 if qualifier==nil||qualifier.Pkg()!=s.Type||qualifier.Imported()!=want.Pkg()||!types.Identical(s.Info.TypeOf(call.Fun),want.Type()){return false}
 count:=0;for _,dep:=range s.Type.Imports(){if dep==want.Pkg(){count++}}
 return count==1&&want.Origin()==want&&want.Pkg().Scope().Lookup(want.Name())==want
}
func rgPrivateTupleSampledIdent(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,s *Package,x ast.Expr,v IRValueID,obj *types.Var)bool{
 id,ok:=ast.Unparen(x).(*ast.Ident);if !ok||obj==nil||s.Info.Uses[id]!=obj{return false}
 got,yes:=rgPrivateTupleResult(f,v)
 if !yes||got.op.Op!=IRLoad||len(got.op.Places)!=1||len(got.op.Results)!=1||got.op.Span!=p.SpanNode(x)||!rgPrivateTupleType(p,f,v,obj.Type()){return false}
 pid:=got.op.Places[0]
 if pid==0||int(pid)>=len(f.Places){return false}
 place:=f.Places[pid]
 return place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&
  p.Symbols[place.Symbol].Object==obj&&b.locals[f.Instance][obj]==place.Symbol&&place.Span==p.SpanNode(x)
}
func rgPrivateTupleSampledInt(p *IRProgram,f *IRFunction,s *Package,x ast.Expr,v IRValueID)(int64,bool){
 tv:=s.Info.Types[x]
 if tv.Value==nil||tv.Value.Kind()!=constant.Int||!rgPrivateTupleType(p,f,v,types.Typ[types.Int]){return 0,false}
 n,ok:=constant.Int64Val(tv.Value);if !ok{return 0,false}
 for steps:=0;steps<2;steps++{
  got,ok:=rgPrivateTupleResult(f,v)
  if !ok||got.op.Span!=p.SpanNode(x)||len(got.op.Results)!=1{return 0,false}
  if got.op.Op==IRConst&&got.op.Constant!=nil&&got.op.Constant.Kind()==constant.Int&&
   constant.Compare(got.op.Constant,token.EQL,tv.Value){return n,true}
  if got.op.Op!=IRConvert||len(got.op.Inputs)!=1{return 0,false}
  v=got.op.Inputs[0]
 }
 return 0,false
}

// Deliberately independent of all formatter pack roles. Given an actual
// checked lexical error load, seal the physical reaching Store and both
// checked call/return result ordinals, not the spelling of a wrapper.
// This observation must never make a closed-effects or provider grant.
func rgPrivateDirectNumErrorTupleSource(q *typedIRInterfacePlanner,caller *IRFunction,load IRInstr,value IRValueID)(*rgPrivateNumErrorTupleSourceReceipt,error){
 fail:=func(s string)(*rgPrivateNumErrorTupleSourceReceipt,error){return nil,fmt.Errorf("private returned NumError tuple %s",s)}
 if q==nil||q.program==nil||q.familyBindings==nil||caller==nil{return fail("actual planner/bindings")}
 p,b:=q.program,q.familyBindings
 if !typedIRLocalErrorOrdinaryProfile(p,b)||b.Graph.constantEarlyReturnProgram!=p||!b.Graph.constantEarlyReturnOrdinaryGraph()||
  b.Graph.expanded!=len(b.Graph.instances)||p.Function(caller.Symbol)!=caller||caller.Receiver!=0||caller.Closure!=0||caller.InitOwner{return fail("complete ordinary caller")}
 for j,f:=range b.Graph.instances{if f==nil||f.ID!=IRInstanceID(j+1)||f.constantEarlyReturn!=nil{return fail("actual unreduced instance graph")}}
 source:=p.SourcePackage(caller.Package)
 if source==nil||source.Info==nil||source.Type==nil||caller.Decl==nil||caller.Body!=caller.Decl.Body{return fail("actual caller source")}
 errType:=types.Universe.Lookup("error").Type()
 actualLoad,ok:=rgPrivateTupleResult(caller,value)
 if !ok||!reflect.DeepEqual(actualLoad.op,load)||load.Op!=IRLoad||len(load.Places)!=1||
  len(load.Results)!=1||load.Results[0]!=value||!rgPrivateTupleType(p,caller,value,errType){return fail("actual lexical error sample")}
 pid:=load.Places[0]
 if pid==0||int(pid)>=len(caller.Places){return fail("error place")}
 place:=caller.Places[pid]
 if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return fail("error slot")}
 obj,_:=p.Symbols[place.Symbol].Object.(*types.Var)
 if obj==nil||b.locals[caller.Instance][obj]!=place.Symbol{return fail("actual error object")}
 var samples int
 ast.Inspect(caller.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&source.Info.Uses[id]==obj&&p.SpanNode(id)==load.Span&&place.Span==load.Span{samples++}
  return true
 })
 if samples!=1{return fail("exact checked lexical error use")}
 write,ok:=typedIRObserveLocalErrorWrite(p,b,caller,obj,value)
 if !ok||write.Block==0||int(write.Block)>=len(caller.Blocks)||write.Row<0||write.Row>=len(caller.Blocks[write.Block].Instrs){return fail("singleton actual reaching write")}
 store:=caller.Blocks[write.Block].Instrs[write.Row]
 if store.Op!=IRStore||write.Ordinal<0||write.Ordinal>=len(store.Inputs)||len(store.Places)!=len(store.Inputs)||
  store.Inputs[write.Ordinal]!=write.Value||store.Places[write.Ordinal]==0||int(store.Places[write.Ordinal])>=len(caller.Places)||
  caller.Places[store.Places[write.Ordinal]].Symbol!=place.Symbol{return fail("actual error store ordinal")}
 outer,ok:=rgPrivateTupleResult(caller,write.Value)
 if !ok||!rgPrivateTupleDirectCall(outer.op)||len(outer.op.Inputs)!=1||len(outer.op.Results)!=2||
  outer.op.Results[1]!=write.Value||outer.block!=write.Block||outer.row>=write.Row||
  !rgPrivateTupleType(p,caller,outer.op.Results[0],types.Typ[types.Uint64])||!rgPrivateTupleType(p,caller,outer.op.Results[1],errType)||
  int(outer.op.Symbol)>=len(p.Symbols)||p.Symbols[outer.op.Symbol].External||outer.op.Type==0||int(outer.op.Type)>=len(p.Types){return fail("actual local call ordinal 1")}
 local,_:=p.Symbols[outer.op.Symbol].Object.(*types.Func)
 if local==nil||local.Pkg()==nil||p.packageIDs[local.Pkg()]==0||local.Pkg()==source.Type||
  !irStdSignature(typedIRStockCallableSignature(local.Type()),false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.Uint64],errType})||
  !types.Identical(p.Types[outer.op.Type].Go,local.Type()){return fail("actual local receiverless tuple declaration")}
 var assigned *ast.AssignStmt
 var callerCall *ast.CallExpr
 matches:=0
 ast.Inspect(caller.Body,func(n ast.Node)bool{
  st,ok:=n.(*ast.AssignStmt);if !ok||st.Tok!=token.DEFINE||len(st.Lhs)!=2||len(st.Rhs)!=1||p.SpanNode(st)!=store.Span{return true}
  id,ok:=st.Lhs[1].(*ast.Ident);if !ok||source.Info.Defs[id]!=obj||p.SpanNode(id)!=caller.Places[store.Places[write.Ordinal]].Span{return true}
  call,ok:=ast.Unparen(st.Rhs[0]).(*ast.CallExpr);if !ok||len(call.Args)!=1||p.SpanNode(call)!=outer.op.Span||!rgPrivateTupleSourceSelector(source,call,local){return true}
  ref,ok:=b.Graph.Resolve(caller.Instance,call.Fun)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=local||ref.Instance!=outer.op.Instance||
   ref.Signature==nil||!types.Identical(ref.Signature,local.Type()){return true}
  matches++;assigned=st;callerCall=call
  return true
 })
 if matches!=1||assigned==nil||callerCall==nil{return fail("exact source assignment local result ordinal")}
 callerArg,ok:=ast.Unparen(callerCall.Args[0]).(*ast.Ident)
 if !ok{return fail("actual sampled caller string source")}
 argObj,_:=source.Info.Uses[callerArg].(*types.Var)
 if !rgPrivateTupleSampledIdent(p,b,caller,source,callerArg,outer.op.Inputs[0],argObj){return fail("actual sampled caller string")}
 callee:=p.Function(outer.op.Symbol)
 if callee==nil||callee.Instance!=outer.op.Instance||b.functions[callee.Instance]!=callee.Symbol||
  callee.Receiver!=0||callee.Closure!=0||len(callee.Captures)!=0||len(callee.CapturedCells)!=0||
  callee.InitOwner||callee.Decl==nil||callee.Body!=callee.Decl.Body||len(callee.Body.List)!=1||len(callee.Params)!=1{return fail("actual local forwarding body")}
 calleeSource:=p.SourcePackage(callee.Package)
 if calleeSource==nil||calleeSource.Type!=local.Pkg()||calleeSource.Info==nil||calleeSource.Info.Defs[callee.Decl.Name]!=local{return fail("actual checked callee owner")}
 ret,ok:=callee.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail("single source returned tuple")}
 innerCall,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
 if !ok||len(innerCall.Args)!=3{return fail("single source returned stock call")}
 var inner rgPrivateTupleSite
 var returned IRTerminator
 var retBlock IRBlockID
 for _,block:=range callee.Blocks[1:]{
  if block.Term.Kind==IRReturn{
   if retBlock!=0||block.Term.UseResultSlots||len(block.Term.Inputs)!=2||len(block.Term.Targets)!=0||block.Term.Span!=p.SpanNode(ret){return fail("actual direct return tuple")}
   retBlock=block.ID;returned=block.Term
  }
  for j,op:=range block.Instrs{if op.Op==IRCall{
   if inner.block!=0||!rgPrivateTupleDirectCall(op)||op.Span!=p.SpanNode(innerCall)||len(op.Inputs)!=3||len(op.Results)!=2{return fail("sole actual direct stock call")}
   inner=rgPrivateTupleSite{block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)}
  }}
 }
 if retBlock==0||inner.block!=retBlock||!reflect.DeepEqual(returned.Inputs,inner.op.Results){return fail("same two actual returned result ordinals")}
 if !rgPrivateTupleType(p,callee,inner.op.Results[0],types.Typ[types.Uint64])||!rgPrivateTupleType(p,callee,inner.op.Results[1],errType){return fail("actual inner result types")}
 actualSource,parse,err:=q.checkedNativeReturnProducer(callee,inner.op,1)
 if err!=nil||actualSource!=calleeSource.Type||parse==nil||parse.Pkg()==nil||parse.Pkg().Path()!="strconv"||parse.Name()!="ParseUint"||
  !irStdSignature(typedIRStockCallableSignature(parse.Type()),false,[]types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]},[]types.Type{types.Typ[types.Uint64],errType})||
  !rgPrivateTupleSourceSelector(calleeSource,innerCall,parse){return fail("actual canonical stock ParseUint ordinal 1")}
 reference,ok:=b.Graph.Resolve(callee.Instance,innerCall.Fun)
 if !ok||reference.Kind!=typedIRDirectFunction||reference.Origin!=parse||reference.Instance!=inner.op.Instance||
  reference.Signature==nil||!types.Identical(reference.Signature,parse.Type()){return fail("actual checked stock call instance")}
 a,ok:=ast.Unparen(innerCall.Args[0]).(*ast.Ident)
 if !ok||callee.Params[0]==0||int(callee.Params[0])>=len(p.Symbols){return fail("actual inner forwarding formal")}
 formal,_:=p.Symbols[callee.Params[0]].Object.(*types.Var)
 if !rgPrivateTupleSampledIdent(p,b,callee,calleeSource,a,inner.op.Inputs[0],formal){return fail("actual inner sampled string formal")}
 base,ok1:=rgPrivateTupleSampledInt(p,callee,calleeSource,innerCall.Args[1],inner.op.Inputs[1])
 bits,ok2:=rgPrivateTupleSampledInt(p,callee,calleeSource,innerCall.Args[2],inner.op.Inputs[2])
 if !ok1||!ok2||base<2||base>36||bits!=64{return fail("actual sampled admitted radix and bit size")}
 returned.Inputs=append([]IRValueID(nil),returned.Inputs...)
 returned.Targets=append([]IRBlockID(nil),returned.Targets...)
 return &rgPrivateNumErrorTupleSourceReceipt{caller:caller,callee:callee,source:source,calleeSource:calleeSource,stock:parse.Pkg(),local:local,parse:parse,
  slot:place.Symbol,load:actualLoad,outer:outer,inner:inner,write:write,retBlock:retBlock,returned:returned,base:base,bitSize:bits},nil
}

func rgPrivateTupleLoad(t *testing.T,main,lib string)*IRProgram{
 t.Helper()
 dir:=t.TempDir()
 if err:=os.Mkdir(filepath.Join(dir,"radix"),0700);err!=nil{t.Fatal(err)}
 for n,s:=range map[string]string{"go.mod":"module "+rgPrivateTupleModule+"\n\ngo 1.26.0\n","main.go":main,"radix/radix.go":lib}{
  if err:=os.WriteFile(filepath.Join(dir,n),[]byte(s),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil{t.Fatal("actual checked private source",err)}
 return p
}
func rgPrivateTupleProvisional(t *testing.T,main,lib string)(*IRProgram,*typedIRInterfaceInventory,IRInstr,IRValueID){
 t.Helper();p:=rgPrivateTupleLoad(t,main,lib)
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0||inventory.validate()!=nil{t.Fatal("complete actual bounded interface inventory",err)}
 f:=p.Function(p.Entry);source:=p.SourcePackage(f.Package)
 var sample *ast.Ident
 ast.Inspect(f.Body,func(n ast.Node)bool{
  c,ok:=n.(*ast.CallExpr);if !ok{return true}
  for _,a:=range c.Args{if id,ok:=ast.Unparen(a).(*ast.Ident);ok&&id.Name=="err"{
   if sample!=nil{t.Fatal("multiple actual test sink samples")};sample=id
  }}
  return true
 })
 if sample==nil||source.Info.Uses[sample]==nil{t.Fatal("actual test sink lexical sample")}
 var load IRInstr
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRLoad&&len(op.Results)==1&&op.Span==p.SpanNode(sample){
   if len(load.Results)!=0{t.Fatal("duplicate actual sample")};load=op
  }
 }}
 if len(load.Results)!=1{t.Fatal("missing actual error load")}
 return p,inventory,load,load.Results[0]
}
func TestTypedIRPrivateDirectNumErrorTupleSourceAndClosedEffects(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,row:=range []struct{name,main string;admitted bool}{
  {"existing-println",rgPrivateTupleMain,true},
  {"returned-error-printf",strings.Replace(rgPrivateTupleMain,"fmt.Println(err)","fmt.Printf(\"error: %v\\n\", err)",1),false},
  {"scalar-printf",strings.Replace(rgPrivateTupleMain,"fmt.Println(number)","fmt.Printf(\"%d\\n\", number)",1),false},
 }{t.Run(row.name,func(t *testing.T){
  p,inventory,load,v:=rgPrivateTupleProvisional(t,row.main,rgPrivateTupleLibrary)
  q:=inventory.q;caller:=p.Function(p.Entry)
  r,err:=rgPrivateDirectNumErrorTupleSource(q,caller,load,v)
  if err!=nil||r==nil||r.base!=7||r.bitSize!=64{t.Fatal("actual exact local source tuple",err)}
  if err=q.withNativeReturnFamilyProof(func()error{
   family,owned,e:=q.nativeReturnedFamily(r.callee,r.inner.op,1)
   if !owned{return fmt.Errorf("canonical actual native return factory not selected")}
   if row.admitted{
    if e!=nil||q.nativeReturned==nil||len(q.nativeReturned.receipts)!=1{return fmt.Errorf("existing actual provisional family: %v",e)}
    if !family[typedIRDirectAtom{kind:directFamilyNil}]||len(family)!=2{return fmt.Errorf("actual maybe-nil native family")}
   }else if e==nil||!strings.Contains(e.Error(),"unproved opaque interface operation")||q.nativeReturned!=nil{return fmt.Errorf("actual early family closed effect failure: %v",e)}
   s:=prepareTypedIRDirectFamilies(q)
   target:=s.target(caller,r.outer.op)
   if target==nil||target.f!=r.callee||len(target.returns)!=2||s.functions[caller]==nil{return fmt.Errorf("actual generic direct target")}
   calleeFamily:=target.returns[1]
   callerFamily:=s.value(s.functions[caller],r.outer.op.Results[1])
   if !reflect.DeepEqual(calleeFamily,callerFamily){return fmt.Errorf("different actual returned ordinal family and caller sample")}
   if row.admitted{
    if !reflect.DeepEqual(family,calleeFamily)||len(target.returns[0])!=0{return fmt.Errorf("different actual preserved native result ordinal")}
   }else if !reflect.DeepEqual(calleeFamily,directFamilyAtom(directFamilyUnknown))||q.nativeReturned!=nil{return fmt.Errorf("actual existing family Unknown not closed")}
   return nil
  });err!=nil{t.Fatal("actual provisional direct family classification",err)}
  if q.stock!=nil||len(q.standardUses)!=0||len(q.fmtPieces)!=0||len(p.Compiler.files)!=0{t.Fatal("private provisional probe gained final authority")}
  // Independent genuine ordinary preparation: source-first old owner
  // success vs existing actual refusal, never reuse the provisional q.
  p=rgPrivateTupleLoad(t,row.main,rgPrivateTupleLibrary)
  final,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if row.admitted{
   if e!=nil||final==nil||stock==nil||final.nativeReturned==nil||final.nativeNumError==nil||len(final.nativeReturned.receipts)!=1||
    final.nativeReturned.revalidate(stock)!=nil||verifyTypedIR(p)!=nil{t.Fatal("actual existing final native family",e)}
  }else if e==nil||!strings.Contains(e.Error(),"native fmt direct result 2 has an unresolved dynamic family"){
   t.Fatal("different existing actual family refusal",e)
  }
  if len(p.Compiler.files)!=0{t.Fatal("private proof emitted code")}
 })}
}
func TestTypedIRPrivateDirectNumErrorTupleCopiedStore(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,inventory,load,v:=rgPrivateTupleProvisional(t,rgPrivateTupleMain,rgPrivateTupleLibrary);q:=inventory.q
 f:=p.Function(p.Entry)
 r,err:=rgPrivateDirectNumErrorTupleSource(q,f,load,v)
 if err!=nil||r==nil{t.Fatal("actual source tuple",err)}
 var alternate IRValueID
 for j,op:=range f.Blocks[r.outer.block].Instrs{
  if j<r.outer.row&&op.Op==IRCall&&op.Symbol==r.outer.op.Symbol&&len(op.Results)==2&&op.Results[1]!=r.outer.op.Results[1]{
   if alternate!=0{t.Fatal("multiple actual earlier same-callee calls")};alternate=op.Results[1]
  }
 }
 if alternate==0||!rgPrivateTupleType(p,f,alternate,types.Universe.Lookup("error").Type()){t.Fatal("missing actual earlier same-type ordinal")}
 store:=&f.Blocks[r.write.Block].Instrs[r.write.Row]
 old:=typedIRInterfaceInventoryCloneInstruction(*store)
 copied:=typedIRInterfaceInventoryCloneInstruction(old);copied.Inputs[r.write.Ordinal]=alternate;*store=copied
 ordinary:=verifyTypedIR(p);other,e:=rgPrivateDirectNumErrorTupleSource(q,f,load,v)
 *store=old
 restored,re:=rgPrivateDirectNumErrorTupleSource(q,f,load,v)
 if ordinary!=nil||other!=nil||e==nil||!strings.Contains(e.Error(),"exact source assignment local result ordinal")||re!=nil||
  !reflect.DeepEqual(r,restored)||inventory.validate()!=nil||verifyTypedIR(p)!=nil{t.Fatal("same-type copied other-call result did not fail source join and restore",ordinary,e,re)}
 // Legal distinct radix source, not an invitation to broaden this
 // operation or the existing stock runtime.
 bad:=strings.Replace(rgPrivateTupleLibrary,",7,64",",0,64",1)
 pp,ii,ll,vv:=rgPrivateTupleProvisional(t,rgPrivateTupleMain,bad)
 if got,e:=rgPrivateDirectNumErrorTupleSource(ii.q,pp.Function(pp.Entry),ll,vv);got!=nil||e==nil||
  !strings.Contains(e.Error(),"actual sampled admitted radix and bit size"){t.Fatal("adjacent exact source radix",e)}
}
