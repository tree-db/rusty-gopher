package compiler

// Private source/IR receipt only. Companion rgPrivateDirectNumErrorTupleSource
// proves the sampled local forwarding tuple. No hook, emitter, provider factory,
// formatter-domain invocation, native family creation or startup permission.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

type rgPrivateNumErrorPrintfReceipt struct {
 q *typedIRInterfacePlanner
 f *IRFunction
 source *Package
 canonical *types.Func
 call,format,pack,box,sample rgPrivateTupleSite
 samplePlace IRPlace
 sampleObject *types.Var
 sourceCall *ast.CallExpr
 verb byte
 pieces []typedIRFmtPiece
 tuple *rgPrivateNumErrorTupleSourceReceipt
}

// A producer receipt is not complete until every physical operand use
// has been counted, including select and saved-place operands.
func rgPrivatePrintfUses(f *IRFunction,v IRValueID)int{
 if f==nil||v==0{return -1}
 count:=0
 add:=func(id IRValueID){if id==v{count++}}
 for _,p:=range f.Places{add(p.Base);add(p.Index)}
 for _,b:=range f.Blocks{
  for _,id:=range b.Term.Inputs{add(id)}
  for _,i:=range b.Instrs{
   for _,id:=range i.Inputs{add(id)}
   add(i.Callee)
   for _,sel:=range i.SelectCases{add(sel.Channel);add(sel.Send)}
  }
 }
 return count
}
func rgPrivatePrintfPlain(i IRInstr)bool{
 return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&
  i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.FieldPath)==0&&
  !i.Spread&&!i.Ellipsis&&i.Token==0&&i.BoundMask==0&&
  len(i.SelectCases)==0&&!i.SelectDefault
}
func rgPrivatePrintfSite(f *IRFunction,i IRInstr)(rgPrivateTupleSite,bool){
 var r rgPrivateTupleSite
 for _,b:=range f.Blocks[1:]{for j,x:=range b.Instrs{
  if x.Op!=IRCall||x.Span!=i.Span{continue}
  if r.block!=0||!reflect.DeepEqual(x,i){return rgPrivateTupleSite{},false}
  r=rgPrivateTupleSite{b.ID,j,typedIRInterfaceInventoryCloneInstruction(x)}
 }}
 return r,r.block!=0
}

// The initial three cases are one unmodified predeclared string (%s),
// uint64 (%d), or the exact local sampled forwarding-tuple error (%v).
// All arguments are evaluated before the real private sequential []any
// pack. No arbitrary interface, named method callback, or formatting
// operation that retains the pack is selected here.
func rgPrivateNumErrorPrintfSource(q *typedIRInterfacePlanner,f *IRFunction,call IRInstr)(*rgPrivateNumErrorPrintfReceipt,error){
 fail:=func(s string)(*rgPrivateNumErrorPrintfReceipt,error){return nil,fmt.Errorf("private NumError Printf source %s",s)}
 if q==nil||q.program==nil||q.familyBindings==nil||f==nil{return fail("actual checked planner and binding")}
 p,b:=q.program,q.familyBindings
 if !typedIRLocalErrorOrdinaryProfile(p,b)||b.Graph.constantEarlyReturnProgram!=p||
  !b.Graph.constantEarlyReturnOrdinaryGraph()||b.Graph.expanded!=len(b.Graph.instances)||
  f.Symbol!=p.Entry||p.Function(f.Symbol)!=f||b.functions[f.Instance]!=f.Symbol||
  f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||f.InitOwner||
  f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{return fail("ordinary checked entry")}
 for j,instance:=range b.Graph.instances{
  if instance==nil||instance.ID!=IRInstanceID(j+1)||instance.constantEarlyReturn!=nil{return fail("full unreduced graph")}
 }
 if !rgPrivateTupleDirectCall(call)||len(call.Inputs)!=2||len(call.Results)!=0||
  call.Token!=0||call.BoundMask!=0||call.Index!=0||call.Constant!=nil||len(call.CompositeKeys)!=0||
  int(call.Symbol)>=len(p.Symbols)||!p.Symbols[call.Symbol].External||
  checkTypedIRStockExternalInstance(p,b,call)!=nil{return fail("actual direct discarded-result stock call")}
 actual,ok:=rgPrivatePrintfSite(f,call);if !ok{return fail("unique actual physical call")}
 canonical,err:=q.actualStockPackage("fmt")
 fn,_:=p.Symbols[call.Symbol].Object.(*types.Func)
 anyType:=types.Universe.Lookup("any").Type()
 errType:=types.Universe.Lookup("error").Type()
 packType:=types.NewSlice(anyType)
 if err!=nil||canonical==nil||!canonical.Complete()||fn==nil||fn.Pkg()!=canonical||
  fn.Origin()!=fn||canonical.Scope().Lookup("Printf")!=fn||
  !irStdSignature(typedIRStockCallableSignature(fn.Type()),true,
    []types.Type{types.Typ[types.String],packType},[]types.Type{types.Typ[types.Int],errType})||
  call.Type==0||int(call.Type)>=len(p.Types)||!types.Identical(p.Types[call.Type].Go,fn.Type()){
  return fail("canonical selected fmt.Printf ABI")
 }
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil{return fail("actual checked source")}
 var sourceCall *ast.CallExpr
 matches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  st,ok:=n.(*ast.ExprStmt);if !ok{return true}
  c,ok:=ast.Unparen(st.X).(*ast.CallExpr)
  if !ok||p.SpanNode(c)!=call.Span||len(c.Args)!=2||!rgPrivateTupleSourceSelector(source,c,fn){return true}
  ref,ok:=b.Graph.Resolve(f.Instance,c.Fun)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=call.Instance||ref.Origin!=fn||
   !types.Identical(ref.Signature,fn.Type()){return true}
  sourceCall=c;matches++
  return true
 })
 if matches!=1||sourceCall==nil{return fail("sole direct checked expression statement")}
 literal,ok:=ast.Unparen(sourceCall.Args[0]).(*ast.BasicLit)
 if !ok||literal.Kind!=token.STRING||source.Info.Types[literal].Value==nil||
  source.Info.Types[literal].Value.Kind()!=constant.String{return fail("checked literal format source")}
 formatText:=constant.StringVal(source.Info.Types[literal].Value)
 // No escaped, reindexed, flagged, multi-directive or width/precision
 // grammar is inferred from a successful parse.
 if strings.Count(formatText,"%")!=1{return fail("one plain format directive")}
 pieces,e:=parseTypedIRFmtMode(formatText,1,false)
 if e!=nil{return fail("actual supported literal format")}
 count:=0;var verb byte
 for _,piece:=range pieces{if piece.index>=0{
  if piece.index!=0||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return fail("ordinary one argument format")}
  count++;verb=piece.spec.verb
 }}
 if count!=1||!strings.ContainsRune("sdv",rune(verb))||
  !strings.Contains(formatText,"%"+string(verb)){return fail("plain scalar/error directive")}
 format,yes:=rgPrivateTupleResult(f,call.Inputs[0])
 if !yes||format.op.Op!=IRConst||!rgPrivatePrintfPlain(format.op)||
  len(format.op.Inputs)!=0||len(format.op.Places)!=0||format.op.Index!=0||len(format.op.CompositeKeys)!=0||
  len(format.op.Results)!=1||format.op.Span!=p.SpanNode(literal)||
  format.op.Constant==nil||format.op.Constant.Kind()!=constant.String||constant.StringVal(format.op.Constant)!=formatText||
  !rgPrivateTupleType(p,f,call.Inputs[0],types.Typ[types.String])||rgPrivatePrintfUses(f,call.Inputs[0])!=1{return fail("actual sole literal sample")}
 pack,yes:=rgPrivateTupleResult(f,call.Inputs[1])
 if !yes||pack.op.Op!=IRComposite||!rgPrivatePrintfPlain(pack.op)||pack.op.Constant!=nil||
  len(pack.op.Places)!=0||pack.op.Index!=1||len(pack.op.Results)!=1||
  len(pack.op.Inputs)!=1||len(pack.op.CompositeKeys)!=1||len(pack.op.CompositeKeys[0])!=1||pack.op.CompositeKeys[0][0]!=0||
  pack.op.Span!=call.Span||!rgPrivateTupleType(p,f,call.Inputs[1],packType)||
  rgPrivatePrintfUses(f,call.Inputs[1])!=1{return fail("fresh private sequential format pack")}
 boxID:=pack.op.Inputs[0]
 box,yes:=rgPrivateTupleResult(f,boxID)
 if !yes||box.op.Op!=IRBox||!rgPrivatePrintfPlain(box.op)||box.op.Constant!=nil||
  len(box.op.Places)!=0||box.op.Index!=0||len(box.op.CompositeKeys)!=0||len(box.op.Results)!=1||
  len(box.op.Inputs)!=1||box.op.Span!=call.Span||!rgPrivateTupleType(p,f,boxID,anyType)||
  rgPrivatePrintfUses(f,boxID)!=1{return fail("actual sole sampled operand box")}
 ident,yes:=ast.Unparen(sourceCall.Args[1]).(*ast.Ident)
 if !yes{return fail("checked sampled lexical object")}
 obj,_:=source.Info.Uses[ident].(*types.Var)
 var want types.Type
 switch verb{case 's':want=types.Typ[types.String];case 'd':want=types.Typ[types.Uint64];case 'v':want=errType}
 sampleID:=box.op.Inputs[0]
 sample,yes:=rgPrivateTupleResult(f,sampleID)
 if !yes||obj==nil||!types.Identical(obj.Type(),want)||!types.Identical(source.Info.TypeOf(ident),want)||
  sample.op.Op!=IRLoad||!rgPrivatePrintfPlain(sample.op)||sample.op.Constant!=nil||
  len(sample.op.Inputs)!=0||len(sample.op.Places)!=1||len(sample.op.Results)!=1||
  sample.op.Index!=0||len(sample.op.CompositeKeys)!=0||sample.op.Span!=p.SpanNode(ident)||
  !rgPrivateTupleType(p,f,sampleID,want)||rgPrivatePrintfUses(f,sampleID)!=1{return fail("actual sampled scalar/error load")}
 pid:=sample.op.Places[0]
 if pid==0||int(pid)>=len(f.Places){return fail("actual sampled symbol place")}
 place:=f.Places[pid]
 if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Span!=sample.op.Span||
  place.Type==0||int(place.Type)>=len(p.Types)||!types.Identical(p.Types[place.Type].Go,want){return fail("checked symbol place type")}
 row:=p.Symbols[place.Symbol]
 if row.Object!=obj||row.ID!=place.Symbol||row.External||row.Package!=f.Package||row.Kind!=IRSymbolVar{return fail("exact checked source variable")}
 if row.Global{
  if verb=='v'||obj.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(obj.Name())!=obj{return fail("ordinary scalar package variable")}
 }else if b.locals[f.Instance][obj]!=place.Symbol{return fail("actual local sampled symbol")}
 // One literal, one load, one box, one pack, one direct discarded
 // result call. No hidden effect may pass between those sampled rows.
 if format.block!=actual.block||sample.block!=actual.block||box.block!=actual.block||pack.block!=actual.block||
  format.row+1!=sample.row||sample.row+1!=box.row||box.row+1!=pack.row||pack.row+1!=actual.row{return fail("exact argument chronology")}
 r:=&rgPrivateNumErrorPrintfReceipt{q:q,f:f,source:source,canonical:fn,sourceCall:sourceCall,
  call:actual,format:format,pack:pack,box:box,sample:sample,samplePlace:place,sampleObject:obj,
  verb:verb,pieces:append([]typedIRFmtPiece(nil),pieces...)}
 if verb=='v'{
  r.tuple,e=rgPrivateDirectNumErrorTupleSource(q,f,sample.op,sampleID)
  if e!=nil||r.tuple==nil{return fail("exact returned local NumError tuple source")}
 }
 return r,nil
}

func(r *rgPrivateNumErrorPrintfReceipt) revalidateSource()error{
 if r==nil{return fmt.Errorf("missing private NumError Printf receipt")}
 now,err:=rgPrivateNumErrorPrintfSource(r.q,r.f,r.call.op)
 if err!=nil{return err}
 if !reflect.DeepEqual(now,r){return fmt.Errorf("different exact private NumError Printf source/physical receipt")}
 return nil
}

// Final check requires independent actual existing formatter and native
// producer receipts. The protected stock registry calls native-return
// revalidation just BEFORE attaching q.stock; this method accepts only
// its exact prepared owner/bindings and, if attached, the same pointer.
// It never calls provider.revalidate (which itself revisits closed
// effects), nor d.value, a family factory, or any fmt plan constructor.
func(r *rgPrivateNumErrorPrintfReceipt) revalidatePrepared(s *preparedTypedIRStock)error{
 if e:=r.revalidateSource();e!=nil{return e}
 q:=r.q;p:=q.program
 if s==nil||s.program!=p||s.owner!=q||s.bindings!=q.familyBindings||
  s.profile==nil||s.profile!=p.StockProfile||q.inventoryPending||q.nativeReturnBuilding||
  q.stock!=nil&&q.stock!=s{return fmt.Errorf("different actual prepared Printf stock transaction")}
 c:=r.call.op
 key:=typedIRFmtSite{fn:r.f,format:c.Inputs[0],pack:c.Inputs[1],symbol:c.Symbol}
 pieces,ok:=q.fmtPieces[key]
 if !ok||!reflect.DeepEqual(pieces,r.pieces)||!q.standardUses[r.source.Type][r.canonical.Pkg()]{
  return fmt.Errorf("missing independently prepared exact Printf domain and direct owner")
 }
 if r.verb!='v'{return nil}
 t:=r.tuple
 if t==nil||q.nativeReturned==nil||q.nativeReturned.q!=q||q.nativeReturned.bindings!=s.bindings||
  q.nativeNumError==nil||q.directFamilies==nil||q.directFamilies.q!=q{return fmt.Errorf("missing actual prepared native returned NumError")}
 proof,o:=q.nativeReturned,q.nativeNumError
 site:=typedIRNativeReturnSite{function:t.callee,result:t.inner.op.Results[1]}
 receipt:=proof.sites[site]
 if receipt==nil||receipt.site!=site||receipt.ordinal!=1||receipt.source!=t.calleeSource.Type||
  !reflect.DeepEqual(receipt.actual,t.inner.op)||receipt.contract==nil||
  proof.byDeclaration[typedIRNativeReturnDeclaration{fn:t.parse,ordinal:1}]!=receipt.contract{
  return fmt.Errorf("different final native tuple producer receipt")
 }
 count:=0;for _,x:=range proof.receipts{if x==receipt{count++}}
 if count!=1{return fmt.Errorf("missing unique actual native tuple result receipt")}
 native,ok:=receipt.contract.provider.(*typedIRNumErrorReturnFamily)
 if !ok||native==nil||native.owner==nil||native.origin!=t.parse||
  native.owner.q!=q||native.owner.profile!=s.profile||native.owner.stock!=o.stock||
  native.owner.pointerID!=o.pointerID||native.owner.errorKey!=o.errorKey||native.owner.errorMethod!=o.errorMethod||
  !types.Identical(native.owner.ptr,o.ptr)||!native.owner.source.same(o.source)||
  o.q!=q||o.stockTxn!=s||o.stock!=t.stock||o.parse!=t.parse||
  o.box==nil||o.box.Dynamic==nil||o.box.Dynamic.ID!=o.pointerID||!types.Identical(o.box.Dynamic.Go,o.ptr)||
  o.box.Nil||o.box.ReuseDynamic||!types.Identical(o.box.Source,o.ptr)||
  !types.Identical(o.box.Target,types.Universe.Lookup("error").Type())||
  len(o.box.Required)!=1||o.box.Required[0]!=o.errorKey||!q.boxed[o.pointerID]||!q.demanded[o.errorKey]||
  !o.owns(p,t.calleeSource.Type,t.stock){return fmt.Errorf("different independently prepared actual NumError owner")}
 dynamicCount:=0
 for _,d:=range q.dynamic{if d!=nil&&d.ID==o.pointerID{
  if d!=o.box.Dynamic{return fmt.Errorf("different final NumError dynamic pointer")}
  dynamicCount++
 }}
 if dynamicCount!=1{return fmt.Errorf("missing unique final NumError dynamic pointer")}
 frame:=q.directFamilies.functions[r.f]
 if frame==nil||frame.f!=r.f{return fmt.Errorf("missing actual final caller family")}
 want:=typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyNil}:true,
  typedIRDirectAtom{kind:directFamilyNativeReturned,typ:o.pointerID,native:receipt.contract}:true}
 if !reflect.DeepEqual(frame.values[r.sample.op.Results[0]],want){
  return fmt.Errorf("different final sampled actual native-or-nil family")
 }
 return nil
}
