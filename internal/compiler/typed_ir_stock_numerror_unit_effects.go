package compiler

// Canonical ParseUint returned-error formatting in actual same-package
// original Test roots. This is a separate effect receipt; the command
// profile, other factory origins, startup registry and formatter are unchanged.
import (
 "bytes"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

func typedIRNumErrorUnitScope(q *typedIRInterfacePlanner)(map[IRSymbolID]bool,error){
 bad:=func()(map[IRSymbolID]bool,error){return nil,fmt.Errorf("unproved ordinary returned NumError unit scope")}
 if q==nil||q.program==nil||q.familyBindings==nil{return bad()}
 p,b:=q.program,q.familyBindings
 if !typedIRMathPureOrdinaryUnit(p,p.StockProfile)||!typedIRNativeReturnedOrdinaryProfile(p)||p.pureSDKDiagnostic!=nil||p.exampleSourceProofMode||
  p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||p.Compiler==nil||p.Compiler.ext==nil||
  p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||p.Compiler.heapProfileName!=""||
  b.Program!=p||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.manualPlan!=nil||
  b.Graph.constantEarlyReturnProgram!=nil||b.Graph.expanded!=len(b.Graph.instances)||len(b.Graph.localResourceCallbacks)!=0||
  len(p.Packages)!=2||len(p.Functions)>128||len(p.InitPackages)!=1||p.InitPackages[0]!=p.Packages[1].ID{return bad()}
 src:=p.Packages[1].Source
 if src==nil||src.Type==nil||src.Info==nil||p.packageIDs[src.Type]!=p.Packages[1].ID||!p.testingOwnsStandardImport(src.Type,p.TestingPackage){return bad()}
 actual,e:=p.Compiler.ext.Import("testing")
 if e!=nil||actual!=p.TestingPackage{return bad()}
 for j,x:=range b.Graph.instances{if x==nil||x.ID!=IRInstanceID(j+1)||x.constantEarlyReturn!=nil{return bad()}}
 // Interface inventory is still provisional, before the established
 // bindTypedIRTestRoots call. Resolve actual source root objects through
 // the current graph without mutating p.TestRoots or lending authority
 // to their pre-reconstruction Symbol ordinals. Final rejoin below
 // independently requires the normal bound symbols.
 testing,e:=typedIRTestingProfile(p.TestingGoVersion,p.TestingGoRoot)
 if e!=nil||!bytes.Equal(testing,p.TestingProfile){return bad()}
 roots:=[]IRSymbolID{};seen:=map[IRSymbolID]bool{}
 for _,r:=range p.TestRoots{
  if r.Object==nil||r.Package!=p.Packages[1].ID{return bad()}
  id,ok:=b.Graph.concreteOrigin(r.Object,nil);if !ok{return bad()}
  symbol:=b.functions[id];f:=p.Function(symbol)
  if seen[symbol]||!typedIRNumErrorUnitRoot(q,f){return bad()}
  seen[symbol]=true;roots=append(roots,symbol)
 }
 startup:=[]IRSymbolID{};pkg:=p.Packages[1]
 if pkg.InitFunction!=0{startup=append(startup,pkg.InitFunction)}
 startup=append(startup,pkg.InitFuncs...)
 reach,_,e:=typedIRTestingShortReach(p,roots,false)
 if e!=nil||len(reach)==0{return bad()}
 prior,unknown,e:=typedIRTestingShortReach(p,startup,true)
 if e!=nil||unknown{return bad()}
 for id:=range prior{
  f:=p.Function(id);if f==nil{return bad()}
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{switch op.Op{
   case IRGo,IRGoClosure,IRGoIndirect,IRGoMethod:return bad()
  }}}
  delete(reach,id)
 }
 for _,id:=range roots{if !reach[id]{return bad()}}
 return reach,nil
}

// A true original Test root, not a lexical Test-like name or a callable
// sampled from a local field. The separately authenticated testing reach
// proof is consumed by the effect transaction, not this local observer.
func typedIRNumErrorUnitRoot(q *typedIRInterfacePlanner,f *IRFunction)bool{
 if q==nil||q.program==nil||q.familyBindings==nil||f==nil{return false}
 p,b:=q.program,q.familyBindings
 if b.Program!=p||b.Graph==nil||p.Entry!=0||p.Function(f.Symbol)!=f||f.Instance==0||b.functions[f.Instance]!=f.Symbol||
  f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||f.InitOwner||f.Receiver!=0||f.Closure!=0||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=1||len(f.Results)!=0{return false}
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil||src.Info==nil||!p.testingOwnsStandardImport(src.Type,p.TestingPackage)||
  f.Params[0]==0||int(f.Params[0])>=len(p.Symbols){return false}
 obj,_:=src.Info.Defs[f.Decl.Name].(*types.Func)
 formal,_:=p.Symbols[f.Params[0]].Object.(*types.Var)
 if obj==nil||obj.Pkg()!=src.Type||obj.Origin()!=obj||src.Type.Scope().Lookup(obj.Name())!=obj||
  formal==nil||b.locals[f.Instance][formal]!=f.Params[0]||!testingActualHandle(p,formal.Type()){return false}
 count:=0
 for _,r:=range p.TestRoots{if r.Object==obj{
  id,ok:=b.Graph.concreteOrigin(r.Object,nil)
  if !ok||id!=f.Instance||b.functions[id]!=f.Symbol||!q.inventoryPending&&r.Symbol!=f.Symbol||r.Package!=f.Package||r.File!=f.File||r.Name!=obj.Name()||r.File==0||int(r.File)>=len(p.Files)||
   !strings.HasSuffix(p.Files[r.File].Path,"_test.go"){return false}
  count++
 }}
 return count==1
}

type typedIRNumErrorUnitErrorfReceipt struct{
 q *typedIRInterfacePlanner
 f *IRFunction
 source *Package
 canonical *types.Func
 sourceCall *ast.CallExpr
 call,receiver,format,pack typedIRNumErrorTupleSite
 samples,boxes []typedIRNumErrorTupleSite
 pieces []typedIRFmtPiece
 tuples map[int]*typedIRNumErrorTupleSourceReceipt
}

func typedIRNumErrorUnitErrorfSource(q *typedIRInterfacePlanner,f *IRFunction,call IRInstr)(*typedIRNumErrorUnitErrorfReceipt,error){
 bad:=func(why string)(*typedIRNumErrorUnitErrorfReceipt,error){return nil,fmt.Errorf("NumError unit Errorf source %s",why)}
 if !typedIRNumErrorUnitRoot(q,f){return bad("actual bound Test root")}
 p,b:=q.program,q.familyBindings
 if call.Op!=IRCall||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||call.Instance==0||call.Callee!=0||call.Closure!=0||
  call.Receiver!=IRReceiverPointer||call.DeclaringReceiver!=0||len(call.Places)!=0||len(call.Inputs)!=3||len(call.Results)!=0||call.Ellipsis||call.Spread||
  call.Token!=0||call.Index!=0||call.BoundMask!=0||call.Constant!=nil||len(call.CompositeKeys)!=0||len(call.SelectCases)!=0||call.SelectDefault||
  checkTypedIRStockExternalInstance(p,b,call)!=nil{return bad("actual direct canonical testing call")}
 actual,ok:=typedIRNumErrorPrintfSite(f,call);if !ok{return bad("physical call")}
 fn,_:=p.Symbols[call.Symbol].Object.(*types.Func)
 selection:=testingCanonicalMethod(p,fn)
 if fn==nil||fn.Name()!="Errorf"||fn.Origin()!=fn||selection==nil{return bad("canonical testing method")}
 e:=irRustEmitter{p:p,fn:f,interfaces:q}
 runtime,formatted,operands,handled,err:=e.testingFormatOperands(call)
 if err!=nil||!handled||!formatted||runtime!="error"||len(operands)!=2{return bad("actual existing testing formatter ABI")}
 src:=p.SourcePackage(f.Package)
 var sourceCall *ast.CallExpr
 var ref typedIRCallableRef
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  st,ok:=n.(*ast.ExprStmt);if !ok{return true}
  c,ok:=ast.Unparen(st.X).(*ast.CallExpr);if !ok||p.SpanNode(c)!=call.Span||c.Ellipsis.IsValid()||len(c.Args)<2||len(c.Args)>5{return true}
  sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok{return true}
  actualSel:=src.Info.Selections[sel]
  if actualSel==nil||actualSel.Kind()!=types.MethodVal||actualSel.Obj()!=fn||!types.Identical(actualSel.Recv(),selection.Recv())||
   !reflect.DeepEqual(actualSel.Index(),selection.Index()){return true}
  rr,ok:=b.Graph.Resolve(f.Instance,c.Fun)
  if !ok||rr.Kind!=typedIRBoundMethod||rr.Origin!=fn||rr.Instance!=call.Instance||rr.Selection!=actualSel||rr.ReceiverBase!=sel.X||rr.DynamicInterface||
   !reflect.DeepEqual(rr.ReceiverPath,call.FieldPath)||rr.Signature==nil||call.Type==0||int(call.Type)>=len(p.Types)||!types.Identical(p.Types[call.Type].Go,rr.Signature){return true}
  if t,yes,e:=testingNativeReceiver(p,rr);e!=nil||!yes||!testingActualHandle(p,t){return true}
  sourceCall=c;ref=rr;count++
  return true
 })
 if count!=1||sourceCall==nil{return bad("sole checked expression statement")}
 formal,_:=p.Symbols[f.Params[0]].Object.(*types.Var)
 rid,ok:=ast.Unparen(ref.ReceiverBase).(*ast.Ident)
 if !ok||!typedIRPrivatePointerLocalLexical(src,rid,formal){return bad("actual lexical Test receiver")}
 receiver,ok:=typedIRNumErrorTupleResult(f,call.Inputs[0])
 if !ok||!typedIRNumErrorTupleSampledIdent(p,b,f,src,ref.ReceiverBase,call.Inputs[0],formal)||typedIRNumErrorPrintfUses(f,call.Inputs[0])!=1{return bad("sampled actual Test root receiver")}
 literal,ok:=ast.Unparen(sourceCall.Args[0]).(*ast.BasicLit)
 if !ok||literal.Kind!=token.STRING||src.Info.Types[literal].Value==nil||src.Info.Types[literal].Value.Kind()!=constant.String{return bad("literal format")}
 text:=constant.StringVal(src.Info.Types[literal].Value)
 argc:=len(sourceCall.Args)-1
 verbs:=[]byte{}
 for j:=0;j<len(text);j++{if text[j]=='%'{
  if j+1>=len(text)||!strings.ContainsRune("sdv",rune(text[j+1])){return bad("plain sequential format directive")}
  j++;verbs=append(verbs,text[j])
 }}
 if len(verbs)!=argc{return bad("exact format arity")}
 pieces,err:=parseTypedIRFmtMode(text,argc,false)
 if err!=nil{return bad("existing literal formatter domain")}
 vi:=0
 for _,piece:=range pieces{if piece.index>=0{
  if vi>=argc||piece.index!=vi||piece.spec.verb!=verbs[vi]||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return bad("plain sequential parsed directives")}
  vi++
 }}
 if vi!=argc{return bad("complete parsed directives")}
 format,ok:=typedIRNumErrorTupleResult(f,operands[0])
 if !ok||format.op.Op!=IRConst||!typedIRNumErrorPrintfPlain(format.op)||len(format.op.Inputs)!=0||len(format.op.Places)!=0||
  len(format.op.Results)!=1||format.op.Span!=p.SpanNode(literal)||format.op.Constant==nil||format.op.Constant.Kind()!=constant.String||
  constant.StringVal(format.op.Constant)!=text||!typedIRNumErrorTupleType(p,f,operands[0],types.Typ[types.String])||typedIRNumErrorPrintfUses(f,operands[0])!=1{return bad("actual sole literal sample")}
 anyType:=types.Universe.Lookup("any").Type()
 errType:=types.Universe.Lookup("error").Type()
 pack,ok:=typedIRNumErrorTupleResult(f,operands[1])
 if !ok||pack.op.Op!=IRComposite||!typedIRNumErrorPrintfPlain(pack.op)||pack.op.Constant!=nil||len(pack.op.Places)!=0||
  pack.op.Index!=argc||len(pack.op.Results)!=1||len(pack.op.Inputs)!=argc||len(pack.op.CompositeKeys)!=argc||pack.op.Span!=call.Span||
  !typedIRNumErrorTupleType(p,f,operands[1],types.NewSlice(anyType))||typedIRNumErrorPrintfUses(f,operands[1])!=1{return bad("fresh ordered private pack")}
 r:=&typedIRNumErrorUnitErrorfReceipt{q:q,f:f,source:src,canonical:fn,sourceCall:sourceCall,call:actual,receiver:receiver,format:format,pack:pack,pieces:append([]typedIRFmtPiece(nil),pieces...),tuples:map[int]*typedIRNumErrorTupleSourceReceipt{}}
 for j,boxID:=range pack.op.Inputs{
  if len(pack.op.CompositeKeys[j])!=1||pack.op.CompositeKeys[j][0]!=j{return bad("ordered pack index")}
  box,ok:=typedIRNumErrorTupleResult(f,boxID)
  if !ok||box.op.Op!=IRBox||!typedIRNumErrorPrintfPlain(box.op)||box.op.Constant!=nil||len(box.op.Places)!=0||len(box.op.Results)!=1||
   len(box.op.Inputs)!=1||box.op.Span!=call.Span||box.op.Index!=0||len(box.op.CompositeKeys)!=0||
   !typedIRNumErrorTupleType(p,f,boxID,anyType)||typedIRNumErrorPrintfUses(f,boxID)!=1{return bad("sole private argument box")}
  sampleID:=box.op.Inputs[0];arg:=sourceCall.Args[j+1]
  sample,ok:=typedIRNumErrorTupleResult(f,sampleID)
  if !ok||sample.op.Op!=IRLoad||!typedIRNumErrorPrintfPlain(sample.op)||len(sample.op.Results)!=1||len(sample.op.Inputs)!=0||len(sample.op.Places)!=1||
   sample.op.Span!=p.SpanNode(arg)||typedIRNumErrorPrintfUses(f,sampleID)!=1{return bad("single actual argument sample")}
  switch verbs[j]{
  case 's':
   if !typedIRNumErrorUnitSample(q,f,src,arg,sampleID,types.Typ[types.String]){return bad("actual string sample")}
  case 'd':
   if !typedIRNumErrorUnitSample(q,f,src,arg,sampleID,types.Typ[types.Uint64]){return bad("actual uint64 sample")}
  case 'v':
   if !typedIRNumErrorUnitSample(q,f,src,arg,sampleID,errType){return bad("actual returned lexical error sample")}
   t,e:=typedIRDirectNumErrorUnitTupleSource(q,f,sample.op,sampleID)
   if e!=nil||t==nil{return bad("exact local returned NumError tuple")}
   r.tuples[j]=t
  }
  r.samples=append(r.samples,sample);r.boxes=append(r.boxes,box)
 }
 // Evaluation has one exact receiver and format, then all actual scalar
 // samples in Go's source order, then their private boxes and pack.
 if receiver.block!=actual.block||format.block!=actual.block||pack.block!=actual.block||
  receiver.row+1!=format.row||pack.row+1!=actual.row{return bad("receiver and pack chronology")}
 for j,sample:=range r.samples{
  box:=r.boxes[j]
  if sample.block!=actual.block||box.block!=actual.block||sample.row!=format.row+1+j||box.row!=format.row+1+argc+j{return bad("sample/box chronology")}
 }
 if pack.row!=format.row+1+2*argc{return bad("exact last pack position")}
 return r,nil
}
func(r *typedIRNumErrorUnitErrorfReceipt) revalidateSource()error{
 if r==nil{return fmt.Errorf("missing actual unit Errorf source receipt")}
 fresh,e:=typedIRNumErrorUnitErrorfSource(r.q,r.f,r.call.op)
 if e!=nil{return e}
 if !reflect.DeepEqual(fresh,r){return fmt.Errorf("different final exact unit Errorf source receipt")}
 return nil
}
func typedIRNumErrorUnitTupleFinal(q *typedIRInterfacePlanner,s *preparedTypedIRStock,t *typedIRNumErrorTupleSourceReceipt,f *IRFunction,sample IRValueID)error{
 p:=q.program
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
 frame:=q.directFamilies.functions[f]
 if frame==nil||frame.f!=f{return fmt.Errorf("missing actual final caller family")}
 want:=typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyNil}:true,
  typedIRDirectAtom{kind:directFamilyNativeReturned,typ:o.pointerID,native:receipt.contract}:true}
 if !reflect.DeepEqual(frame.values[sample],want){
  return fmt.Errorf("different final sampled actual native-or-nil family")
 }
 return nil
}
func(r *typedIRNumErrorUnitErrorfReceipt) revalidatePrepared(s *preparedTypedIRStock)error{
 if e:=r.revalidateSource();e!=nil{return e}
 q,p:=r.q,r.q.program
 if s==nil||s.program!=p||s.owner!=q||s.bindings!=q.familyBindings||s.profile!=p.StockProfile||q.inventoryPending||q.nativeReturnBuilding||q.stock!=nil&&q.stock!=s||
  !p.testingOwnsStandardImport(r.source.Type,p.TestingPackage){return fmt.Errorf("different final actual unit testing transaction")}
 c:=r.call.op;key:=typedIRFmtSite{fn:r.f,format:c.Inputs[1],pack:c.Inputs[2],symbol:c.Symbol}
 pieces,ok:=q.fmtPieces[key]
 if !ok||!reflect.DeepEqual(pieces,r.pieces){return fmt.Errorf("missing independent final unit Errorf formatter pieces")}
 for j,sample:=range r.samples{if t:=r.tuples[j];t!=nil{if e:=typedIRNumErrorUnitTupleFinal(q,s,t,r.f,sample.op.Results[0]);e!=nil{return e}}}
 return nil
}

type typedIRNumErrorUnitEffectSite struct{
 f *IRFunction
 op IRInstr
 errorf *typedIRNumErrorUnitErrorfReceipt
 sprintf *typedIRNumErrorUnitSprintfReceipt
}
type typedIRNumErrorUnitEffects struct{
 q *typedIRInterfacePlanner
 program *IRProgram
 bindings *typedIRInstanceBindings
 origin *types.Func
 reach map[IRSymbolID]bool
 producers []typedIRNumErrorPrintfProducerSite
 sites []typedIRNumErrorUnitEffectSite
}

func typedIRNumErrorUnitProducerSites(q *typedIRInterfacePlanner,origin *types.Func,reach map[IRSymbolID]bool)([]typedIRNumErrorPrintfProducerSite,error){
 p:=q.program
 actual,e:=q.actualStockPackage("strconv")
 if e!=nil||actual==nil||!actual.Complete()||origin==nil||origin.Pkg()!=actual||origin.Origin()!=origin||actual.Scope().Lookup("ParseUint")!=origin||
  !irStdSignature(typedIRStockCallableSignature(origin.Type()),false,[]types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]},[]types.Type{types.Typ[types.Uint64],types.Universe.Lookup("error").Type()}){
  return nil,fmt.Errorf("unit effects require actual canonical ParseUint")
 }
 var out []typedIRNumErrorPrintfProducerSite
 seen:=map[typedIRNativeReturnSite]bool{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return nil,fmt.Errorf("invalid actual unit function")}
  for _,block:=range f.Blocks{for j,op:=range block.Instrs{
   if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
   fn,_:=p.Symbols[op.Symbol].Object.(*types.Func)
   if !typedIRNumErrorReturnFamilyCandidate(fn,1){continue}
   if fn!=origin||!p.Symbols[op.Symbol].External||block.ID==0||!reach[f.Symbol]||!typedIRNumErrorTupleDirectCall(op)||len(op.Results)!=2||op.Results[1]==0{
    return nil,irUnsupported(op.Span,"unit effects require one direct ParseUint producer declaration")
   }
   src,got,e:=q.checkedNativeReturnProducer(f,op,1)
   if e!=nil||src==nil||got!=origin{return nil,irUnsupported(op.Span,"different actual unit ParseUint producer")}
   key:=typedIRNativeReturnSite{function:f,result:op.Results[1]}
   if seen[key]{return nil,irUnsupported(op.Span,"duplicate actual unit ParseUint producer")}
   seen[key]=true;out=append(out,typedIRNumErrorPrintfProducerSite{f,src,typedIRNumErrorTupleSite{block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)}})
  }}
 }
 if len(out)==0{return nil,fmt.Errorf("missing actual unit ParseUint producer")}
 return out,nil
}

func(r *typedIRNumErrorUnitEffects) checkTupleOwners()error{
 if r==nil||len(r.producers)==0||len(r.sites)==0{return fmt.Errorf("missing actual unit native effect receipts")}
 seen:=map[typedIRNativeReturnSite]bool{}
 count:=0
 for _,site:=range r.sites{
  if site.errorf==nil{if site.sprintf==nil{return fmt.Errorf("missing actual unit scalar effect")};continue}
  if site.sprintf!=nil||site.errorf.q!=r.q{return fmt.Errorf("mixed actual unit effect receipt")}
  for _,t:=range site.errorf.tuples{
   if t==nil||t.parse!=r.origin||t.callee==nil||t.calleeSource==nil||len(t.inner.op.Results)!=2{return fmt.Errorf("missing actual unit error tuple")}
   matched:=0;for _,p:=range r.producers{if p.f==t.callee&&p.source==t.calleeSource.Type&&reflect.DeepEqual(p.site,t.inner){matched++}}
   if matched!=1{return fmt.Errorf("different actual unit tuple producer")}
   seen[typedIRNativeReturnSite{function:t.callee,result:t.inner.op.Results[1]}]=true;count++
  }
 }
 if count==0||len(seen)!=len(r.producers){return fmt.Errorf("unit effects require every native producer and actual error formatter")}
 return nil
}
func prepareTypedIRNumErrorUnitEffects(q *typedIRInterfacePlanner,origin *types.Func)(*typedIRNumErrorUnitEffects,error){
 if q==nil||!q.inventoryPending||!q.nativeReturnBuilding||q.stock!=nil{return nil,fmt.Errorf("missing actual provisional unit effects phase")}
 reach,e:=typedIRNumErrorUnitScope(q);if e!=nil{return nil,e}
 producers,e:=typedIRNumErrorUnitProducerSites(q,origin,reach);if e!=nil{return nil,e}
 r:=&typedIRNumErrorUnitEffects{q:q,program:q.program,bindings:q.familyBindings,origin:origin,reach:reach,producers:producers}
 if e=typedIRNativeReturnedClosedEffectsWithNumErrorUnit(q,func(f *IRFunction,op IRInstr)error{
  if !reach[f.Symbol]{return fmt.Errorf("unit formatter is outside actual post-initialization Test reach")}
  fn,_:=q.program.Symbols[op.Symbol].Object.(*types.Func)
  site:=typedIRNumErrorUnitEffectSite{f:f,op:typedIRInterfaceInventoryCloneInstruction(op)}
  var e error
  if fn!=nil&&fn.Pkg()==q.program.TestingPackage&&fn.Name()=="Errorf"{
   site.errorf,e=typedIRNumErrorUnitErrorfSource(q,f,op)
  }else{
   site.sprintf,e=typedIRNumErrorUnitSprintfSource(q,f,op)
  }
  if e!=nil{return e}
  if (site.errorf==nil)==(site.sprintf==nil){return fmt.Errorf("missing exact actual unit formatter source receipt")}
  r.sites=append(r.sites,site)
  return nil
 });e!=nil{return nil,e}
 if e=r.checkTupleOwners();e!=nil{return nil,e}
 return r,nil
}

// Run only the separately source-nominated unit Errorf sites inside the
// actual interface inventory's provisional native-family phase. This
// invokes the existing testing formatter planner, not a new formatter.
// The normal post-stock testing pass and final independent stock owner
// remain mandatory. Unrelated unit programs keep the old route.
func typedIRNumErrorUnitInventoryFinish(q *typedIRInterfacePlanner)error{
 if q==nil||q.program==nil||len(q.program.TestRoots)==0{return nil}
 return q.withNativeReturnFamilyProof(func()error{
  canonical,e:=q.actualStockPackage("strconv")
  if e!=nil||canonical==nil{return nil}
  origin,_:=canonical.Scope().Lookup("ParseUint").(*types.Func)
  nominated,e:=prepareTypedIRNumErrorUnitEffects(q,origin)
  if e!=nil||nominated==nil{return nil}
  for _,site:=range nominated.sites{
   if site.errorf==nil{continue}
   handled,e:=testingNativeFormatPlan(q,site.f,site.op)
   if e!=nil{return e}
   if !handled{return fmt.Errorf("missing independently actual nominated unit Errorf formatter")}
  }
  return nil
 })
}

func(r *typedIRNumErrorUnitEffects) revalidate(s *preparedTypedIRStock,owner *typedIRNumErrorReturnFamily)error{
 const bad="different final NumError unit effect transaction"
 if r==nil||r.q==nil||s==nil||owner==nil||owner.owner==nil||owner.unit!=r||owner.printf!=nil||
  s.owner!=r.q||s.program!=r.program||s.bindings!=r.bindings||r.q.program!=r.program||r.q.familyBindings!=r.bindings||
  r.q.inventoryPending||r.q.nativeReturnBuilding||s.profile==nil||s.profile!=r.program.StockProfile||r.q.stock!=nil&&r.q.stock!=s||
  owner.origin!=r.origin||owner.owner.q!=r.q||owner.owner.parse!=r.origin{return fmt.Errorf(bad)}
 reach,e:=typedIRNumErrorUnitScope(r.q)
 if e!=nil||!reflect.DeepEqual(reach,r.reach){return fmt.Errorf("different final actual unit root reach")}
 actual,e:=typedIRNumErrorUnitProducerSites(r.q,r.origin,reach)
 if e!=nil{return e}
 if !reflect.DeepEqual(actual,r.producers){return fmt.Errorf("different final ordered unit parser roster")}
 if e=r.checkTupleOwners();e!=nil{return e}
 proof:=r.q.nativeReturned
 if proof==nil||proof.q!=r.q||proof.bindings!=r.bindings||len(proof.contracts)!=1||len(proof.byDeclaration)!=1||len(proof.sites)!=len(r.producers)||len(proof.receipts)!=len(r.producers){return fmt.Errorf(bad)}
 contract:=proof.contracts[0]
 if contract==nil||contract.provider!=owner||proof.byDeclaration[typedIRNativeReturnDeclaration{fn:r.origin,ordinal:1}]!=contract{return fmt.Errorf(bad)}
 for _,p:=range r.producers{
  key:=typedIRNativeReturnSite{function:p.f,result:p.site.op.Results[1]}
  receipt:=proof.sites[key]
  if receipt==nil||receipt.site!=key||receipt.ordinal!=1||receipt.source!=p.source||receipt.contract!=contract||!reflect.DeepEqual(receipt.actual,p.site.op){return fmt.Errorf("different final retained unit native producer")}
  count:=0;for _,x:=range proof.receipts{if x==receipt{count++}}
  if count!=1{return fmt.Errorf("missing unique final unit producer")}
 }
 next:=0
 if e=typedIRNativeReturnedClosedEffectsWithNumErrorUnit(r.q,func(f *IRFunction,op IRInstr)error{
  if next>=len(r.sites){return fmt.Errorf("unexpected final unit effect site")}
  receipt:=r.sites[next];next++
  if receipt.f!=f||!reach[f.Symbol]||!reflect.DeepEqual(receipt.op,op){return fmt.Errorf("different final ordered unit effect site")}
  if receipt.errorf!=nil{return receipt.errorf.revalidatePrepared(s)}
  if receipt.sprintf==nil{return fmt.Errorf("missing final unit scalar effect receipt")}
  return receipt.sprintf.revalidatePrepared(s)
 });e!=nil{return e}
 if next!=len(r.sites){return fmt.Errorf("missing final retained unit effect sites")}
 return nil
}
