package compiler

// A narrowly separate ordinary Test-only scalar source witness for a
// native returned-family closed-effect transaction. No format provider,
// import, dynamic family, or startup authority is issued here.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

func typedIRNumErrorUnitScalarScope(q *typedIRInterfacePlanner,f *IRFunction,src *Package)bool{
 if q==nil||q.program==nil||q.familyBindings==nil||f==nil||src==nil||src.Type==nil||src.Info==nil{return false}
 p,b:=q.program,q.familyBindings
 if b.Program!=p||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.selectedSourceProgram!=nil||
  b.Graph.manualPlan!=nil||b.Graph.constantEarlyReturnProgram!=nil||b.Graph.expanded!=len(b.Graph.instances)||
  !typedIRMathPureOrdinaryUnit(p,p.StockProfile)||!typedIRNativeReturnedOrdinaryProfile(p)||
  p.pureSDKDiagnostic!=nil||p.exampleSourceProofMode||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
  p.Compiler==nil||p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||
  len(p.Functions)>128||p.Function(f.Symbol)!=f||b.functions[f.Instance]!=f.Symbol||
  p.SourcePackage(f.Package)!=src||f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||
  f.InitOwner||f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{return false}
 // The command constant-early-return graph predicate deliberately excludes
 // ordinary Tests. Instead independently require the actual complete,
 // unreduced physical graph and exact selected checked source instance.
 for j,i:=range b.Graph.instances{
  if i==nil||i.ID!=IRInstanceID(j+1)||i.constantEarlyReturn!=nil{return false}
 }
 i:=b.Graph.Instance(f.Instance)
 fn,_:=src.Info.Defs[f.Decl.Name].(*types.Func)
 return i!=nil&&!i.External&&!i.InitOwner&&i.Manual==nil&&i.LocalResource==nil&&
  fn!=nil&&fn.Pkg()==src.Type&&fn.Origin()==fn&&i.Origin==fn&&i.Package==src&&i.Decl==f.Decl&&
  len(i.Args)==0&&src.Type.Scope().Lookup(fn.Name())==fn
}

// Match a source lexical scalar (or the lexical error sample whose
// independently owned tuple must be proved by its caller), or one direct
// checked scalar field of a local value record. A scalar field's copied
// value has no dynamic interface alias irrespective of earlier writes
// to the record. This is NOT a theorem about an immutable range, a
// particular iteration/value, or the family's reaching Store.
func typedIRNumErrorUnitSample(q *typedIRInterfacePlanner,f *IRFunction,src *Package,x ast.Expr,v IRValueID,want types.Type)bool{
 if !typedIRNumErrorUnitScalarScope(q,f,src)||x==nil||want==nil{return false}
 p,b:=q.program,q.familyBindings
 errType:=types.Universe.Lookup("error").Type()
 scalar:=types.Identical(want,types.Typ[types.String])||types.Identical(want,types.Typ[types.Uint64])
 if !scalar&&!types.Identical(want,errType){return false}
 same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,t)}
 if src.Info.TypeOf(x)==nil||!types.Identical(src.Info.TypeOf(x),want)||v==0||int(v)>=len(f.Values)||
  f.Values[v].ID!=v||f.Values[v].Span!=p.SpanNode(x)||!same(f.Values[v].Type,want)||
  typedIRNumErrorPrintfUses(f,v)!=1{return false}
 loc,ok:=typedIRNumErrorTupleResult(f,v)
 if !ok{return false}
 op:=loc.op
 if op.Op!=IRLoad||!typedIRNumErrorPrintfPlain(op)||op.Constant!=nil||len(op.Inputs)!=0||
  len(op.Results)!=1||op.Results[0]!=v||len(op.Places)!=1||op.Index!=0||len(op.CompositeKeys)!=0||
  !same(op.Type,want)||op.Span!=p.SpanNode(x)||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false}
 pl:=f.Places[op.Places[0]]
 if pl.ID!=op.Places[0]||pl.Span!=op.Span||!same(pl.Type,want)||pl.Base!=0||pl.Index!=0{return false}
 lexical:=func(id *ast.Ident,place IRPlace)bool{
  obj,_:=src.Info.Uses[id].(*types.Var)
  if obj==nil||obj.Pkg()!=src.Type||!typedIRPrivatePointerLocalLexical(src,id,obj)||
   src.Info.TypeOf(id)==nil||!types.Identical(src.Info.TypeOf(id),obj.Type())||
   place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
   place.Span!=p.SpanNode(id)||!same(place.Type,obj.Type())||
   place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return false}
  sym:=p.Symbols[place.Symbol]
  return sym.ID==place.Symbol&&sym.Object==obj&&sym.Kind==IRSymbolVar&&!sym.Global&&!sym.External&&
   sym.Package==f.Package&&same(sym.Type,obj.Type())&&b.locals[f.Instance][obj]==place.Symbol
 }
 switch expr:=ast.Unparen(x).(type){
 case *ast.Ident:
  return lexical(expr,pl)
 case *ast.SelectorExpr:
  if !scalar||pl.Kind!=IRPlaceField||pl.Symbol!=0||pl.Parent==0||int(pl.Parent)>=len(f.Places)||len(pl.Field)!=1{return false}
  id,ok:=ast.Unparen(expr.X).(*ast.Ident);if !ok||!src.Info.Types[expr.X].Addressable(){return false}
  parent:=f.Places[pl.Parent]
  if parent.ID!=pl.Parent||!lexical(id,parent){return false}
  base:=src.Info.TypeOf(expr.X);if base==nil{return false}
  record,ok:=base.Underlying().(*types.Struct);if !ok||record.NumFields()==0||record.NumFields()>16{return false}
  sel:=src.Info.Selections[expr]
  col:=pl.Field[0]
  if sel==nil||sel.Kind()!=types.FieldVal||sel.Indirect()||len(sel.Index())!=1||sel.Index()[0]!=col||
   col<0||col>=record.NumFields()||!types.Identical(sel.Recv(),base)||
   !types.Identical(sel.Type(),want)||sel.Obj()!=record.Field(col)||src.Info.Uses[expr.Sel]!=sel.Obj()||
   record.Field(col).Embedded()||!types.Identical(record.Field(col).Type(),want){return false}
  return true
 }
 return false
}

type typedIRNumErrorUnitSprintfReceipt struct {
 q *typedIRInterfacePlanner
 f *IRFunction
 source *Package
 canonical *types.Func
 sourceCall *ast.CallExpr
 call,format,sample,box,pack typedIRNumErrorTupleSite
 samplePlace IRPlace
 sampleObject *types.Var
 returned IRTerminator
 pieces []typedIRFmtPiece
}

// Admit precisely one returned string from one scalar literal formatting
// operation. Source proof only: do not recurse into formatter domain,
// native-family solver, or final stock planner. The separate provider
// must retain every actual physical source receipt and rejoin it later.
func typedIRNumErrorUnitSprintfSource(q *typedIRInterfacePlanner,f *IRFunction,call IRInstr)(*typedIRNumErrorUnitSprintfReceipt,error){
 fail:=func(s string)(*typedIRNumErrorUnitSprintfReceipt,error){return nil,fmt.Errorf("NumError unit Sprintf source %s",s)}
 if q==nil||q.program==nil||f==nil{return fail("actual planner and function")}
 p,b:=q.program,q.familyBindings
 src:=p.SourcePackage(f.Package)
 if !typedIRNumErrorUnitScalarScope(q,f,src)||len(f.Body.List)!=1||len(f.Params)!=1{return fail("single ordinary unit helper body")}
 ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail("single returned source expression")}
 node,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
 if !ok||len(node.Args)!=2||p.SpanNode(node)!=call.Span{return fail("exact returned direct formatting call")}
 if !typedIRNumErrorTupleDirectCall(call)||len(call.Inputs)!=2||len(call.Results)!=1||
  call.Token!=0||call.BoundMask!=0||call.Index!=0||call.Constant!=nil||len(call.CompositeKeys)!=0||
  int(call.Symbol)>=len(p.Symbols)||!p.Symbols[call.Symbol].External||
  checkTypedIRStockExternalInstance(p,b,call)!=nil{return fail("actual direct selected stock call")}
 actual,ok:=typedIRNumErrorPrintfSite(f,call);if !ok{return fail("unique actual call")}
 canonical,e:=q.actualStockPackage("fmt")
 fn,_:=p.Symbols[call.Symbol].Object.(*types.Func)
 anyType:=types.Universe.Lookup("any").Type()
 packType:=types.NewSlice(anyType)
 if e!=nil||canonical==nil||!canonical.Complete()||fn==nil||fn.Pkg()!=canonical||
  fn.Origin()!=fn||canonical.Scope().Lookup("Sprintf")!=fn||
  !irStdSignature(typedIRStockCallableSignature(fn.Type()),true,[]types.Type{types.Typ[types.String],packType},[]types.Type{types.Typ[types.String]})||
  call.Type==0||int(call.Type)>=len(p.Types)||!types.Identical(p.Types[call.Type].Go,fn.Type())||
  !typedIRNumErrorTupleSourceSelector(src,node,fn){return fail("canonical selected fmt.Sprintf ABI")}
 ref,ok:=b.Graph.Resolve(f.Instance,node.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=call.Instance||ref.Origin!=fn||
  ref.Signature==nil||!types.Identical(ref.Signature,fn.Type())||b.functions[ref.Instance]!=call.Symbol{return fail("actual checked source instance")}
 lit,ok:=ast.Unparen(node.Args[0]).(*ast.BasicLit)
 if !ok||lit.Kind!=token.STRING||src.Info.Types[lit].Value==nil||src.Info.Types[lit].Value.Kind()!=constant.String{return fail("actual checked literal format")}
 formatText:=constant.StringVal(src.Info.Types[lit].Value)
 if len(formatText)>4096||strings.Count(formatText,"%")!=1||!strings.Contains(formatText,"%X"){return fail("one plain uppercase hexadecimal directive")}
 pieces,e:=parseTypedIRFmtMode(formatText,1,false)
 if e!=nil{return fail("actual supported literal format")}
 count:=0
 for _,r:=range pieces{if r.index>=0{
  count++
  if r.index!=0||r.spec.verb!='X'||r.spec.flags!=0||r.spec.width!=-1||r.spec.precision!=-1{return fail("plain scalar directive")}
 }}
 if count!=1{return fail("one literal argument")}
 format,ok:=typedIRNumErrorTupleResult(f,call.Inputs[0])
 if !ok||format.op.Op!=IRConst||!typedIRNumErrorPrintfPlain(format.op)||len(format.op.Inputs)!=0||
  len(format.op.Places)!=0||format.op.Index!=0||len(format.op.CompositeKeys)!=0||len(format.op.Results)!=1||
  format.op.Span!=p.SpanNode(lit)||format.op.Constant==nil||format.op.Constant.Kind()!=constant.String||
  constant.StringVal(format.op.Constant)!=formatText||!typedIRNumErrorTupleType(p,f,call.Inputs[0],types.Typ[types.String])||
  typedIRNumErrorPrintfUses(f,call.Inputs[0])!=1{return fail("actual sole literal sample")}
 pack,ok:=typedIRNumErrorTupleResult(f,call.Inputs[1])
 if !ok||pack.op.Op!=IRComposite||!typedIRNumErrorPrintfPlain(pack.op)||pack.op.Constant!=nil||
  len(pack.op.Places)!=0||pack.op.Index!=1||len(pack.op.Results)!=1||len(pack.op.Inputs)!=1||
  len(pack.op.CompositeKeys)!=1||len(pack.op.CompositeKeys[0])!=1||pack.op.CompositeKeys[0][0]!=0||
  pack.op.Span!=call.Span||!typedIRNumErrorTupleType(p,f,call.Inputs[1],packType)||
  typedIRNumErrorPrintfUses(f,call.Inputs[1])!=1{return fail("actual fresh private scalar pack")}
 bv:=pack.op.Inputs[0]
 box,ok:=typedIRNumErrorTupleResult(f,bv)
 if !ok||box.op.Op!=IRBox||!typedIRNumErrorPrintfPlain(box.op)||box.op.Constant!=nil||len(box.op.Places)!=0||
  box.op.Index!=0||len(box.op.CompositeKeys)!=0||len(box.op.Results)!=1||len(box.op.Inputs)!=1||
  box.op.Span!=call.Span||!typedIRNumErrorTupleType(p,f,bv,anyType)||typedIRNumErrorPrintfUses(f,bv)!=1{return fail("actual sole scalar operand box")}
 v:=box.op.Inputs[0]
 id,ok:=ast.Unparen(node.Args[1]).(*ast.Ident)
 if !ok||!typedIRNumErrorUnitSample(q,f,src,node.Args[1],v,types.Typ[types.Uint64])||
  f.Params[0]==0||int(f.Params[0])>=len(p.Symbols){return fail("actual sampled predeclared uint64 formal")}
 obj,_:=src.Info.Uses[id].(*types.Var)
 sample,ok:=typedIRNumErrorTupleResult(f,v)
 if !ok||obj==nil||p.Symbols[f.Params[0]].Object!=obj||len(sample.op.Places)!=1||
  f.Places[sample.op.Places[0]].Symbol!=f.Params[0]{return fail("same checked formal sample")}
 place:=f.Places[sample.op.Places[0]]
 if format.block!=actual.block||sample.block!=actual.block||box.block!=actual.block||pack.block!=actual.block||
  format.row+1!=sample.row||sample.row+1!=box.row||box.row+1!=pack.row||pack.row+1!=actual.row{return fail("exact argument chronology")}
 result:=call.Results[0]
 if !typedIRNumErrorTupleType(p,f,result,types.Typ[types.String])||typedIRNumErrorPrintfUses(f,result)!=1{return fail("sole actual scalar string result")}
 var returned IRTerminator
 for _,block:=range f.Blocks[1:]{
  if block.Term.Kind!=IRReturn{continue}
  if returned.Kind==IRReturn||block.ID!=actual.block||actual.row!=len(block.Instrs)-1||
   block.Term.UseResultSlots||len(block.Term.Targets)!=0||!reflect.DeepEqual(block.Term.Inputs,call.Results)||
   block.Term.Span!=p.SpanNode(ret){return fail("actual direct returned string")}
  returned=block.Term
 }
 if returned.Kind!=IRReturn{return fail("missing actual direct return")}
 returned.Inputs=append([]IRValueID(nil),returned.Inputs...)
 return &typedIRNumErrorUnitSprintfReceipt{q:q,f:f,source:src,canonical:fn,sourceCall:node,
  call:actual,format:format,sample:sample,box:box,pack:pack,samplePlace:place,sampleObject:obj,
  returned:returned,pieces:append([]typedIRFmtPiece(nil),pieces...)},nil
}
func(r *typedIRNumErrorUnitSprintfReceipt) revalidateSource()error{
 if r==nil{return fmt.Errorf("missing NumError unit Sprintf receipt")}
 now,e:=typedIRNumErrorUnitSprintfSource(r.q,r.f,r.call.op)
 if e!=nil{return e}
 if !reflect.DeepEqual(now,r){return fmt.Errorf("different exact NumError unit Sprintf source/physical receipt")}
 return nil
}
func(r *typedIRNumErrorUnitSprintfReceipt) revalidatePrepared(s *preparedTypedIRStock)error{
 if e:=r.revalidateSource();e!=nil{return e}
 q:=r.q;p:=q.program
 if s==nil||s.program!=p||s.owner!=q||s.bindings!=q.familyBindings||s.profile==nil||s.profile!=p.StockProfile||
  q.inventoryPending||q.nativeReturnBuilding||q.stock!=nil&&q.stock!=s{return fmt.Errorf("different actual prepared Sprintf stock transaction")}
 c:=r.call.op
 key:=typedIRFmtSite{fn:r.f,format:c.Inputs[0],pack:c.Inputs[1],symbol:c.Symbol}
 pieces,ok:=q.fmtPieces[key]
 if !ok||!reflect.DeepEqual(pieces,r.pieces)||!q.standardUses[r.source.Type][r.canonical.Pkg()]{
  return fmt.Errorf("missing independently prepared exact unit Sprintf domain and direct owner")
 }
 return nil
}
