package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
 "regexp"
 "strings"
)

// Existing ordinary slice-read owner supplies only the independently
// selected serial command scope. This plan owns a different actual
// pointer-field IRLoad and derived runtime, never a slice/field address.
type typedIRImmediateFieldReadPlan struct {
 program *IRProgram
 used int
}

const typedIRImmediateFieldReadBaseSHA="2c712e64a4d58f2cd38e69ba3466bb80bd92bde65593bb0acc88c805d4afb681"
const typedIRImmediateFieldReadDirectSHA="cfd74297e7117220c3ee2141bf98e6a69381eacae9b98de3b983c8bef6a35322"
const typedIRImmediateFieldReadRangeSHA="622c967312b0c9bcce006f24d877206c59720cee508aa8e73e33664cbe2d0e55"

func typedIRImmediateFieldReadRuntime(before string)(string,bool){
 var want string
 switch typedIRManualDigest([]byte(before)){
 case typedIRImmediateSliceReadBaseSHA:want=typedIRImmediateFieldReadBaseSHA
 case typedIRImmediateSliceReadV1SHA:want=typedIRImmediateFieldReadDirectSHA
 case typedIRImmediateSliceRangeReadV1SHA:want=typedIRImmediateFieldReadRangeSHA
 default:return "",false
 }
 const anchor=`    pub fn field<U: 'static>(
`
 const addition=`    // Immediate value-only read of one already sampled field.
    // No projected place, observable field identity or escaping reference.
    pub fn read_field_value<U: Clone + 'static>(&self, read: fn(&T) -> &U) -> U {
        let mut result = None;
        self.location.read(&mut |value| result = Some(read(value).clone()));
        result.expect("location read did not produce a value")
    }

`
 if strings.Count(before,anchor)!=1{return "",false}
 out:=strings.Replace(before,anchor,addition+anchor,1)
 if typedIRManualDigest([]byte(out))!=want{return "",false}
 return out,true
}

func newTypedIRImmediateFieldReadPlan(e irRustEmitter)*typedIRImmediateFieldReadPlan{
 if e.p==nil||e.immediateSliceReads==nil||e.immediateSliceReads.program!=e.p{return nil}
 if _,ok:=typedIRImmediateFieldReadRuntime(genericMemoryRuntime);!ok{return nil}
 if _,ok:=typedIRImmediateFieldReadRuntime(e.immediateSliceReads.runtime);!ok{return nil}
 return &typedIRImmediateFieldReadPlan{program:e.p}
}

// Bind the original selected field object and operand to the actual
// source frame, not a same-shaped pointer or field spelling. Only the
// direct local identifier receiver sampled immediately before this load
// is admitted. A pointer VALUE can retain/escape as before; the projected
// FIELD PLACE cannot be addressed, stored, reused or further projected.
func typedIRImmediateFieldReadSource(e irRustEmitter, i IRInstr, field,parent IRPlace,record IRType,baseType IRTypeID) bool{
 p,f,q:=e.p,e.fn,e.interfaces
 if p==nil||p.IntBits!=64||f==nil||p.Function(f.Symbol)!=f||f.Instance==0||
  f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||f.ManualAdapter!=0||
  f.localResource!=nil||f.RangeDeferOwner!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
  q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
  q.familyBindings.Program!=p||q.familyBindings.Graph==nil||i.Span.File==0||
  i.Span.File!=f.File||i.Span!=field.Span||i.Span!=parent.Span{return false}
 b:=q.familyBindings
 pkg,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 if pkg==nil||pkg.Info==nil||inst==nil||inst.ID!=f.Instance||inst.External||
  inst.Origin==nil||inst.Signature==nil||inst.Decl!=f.Decl||f.Decl.Name==nil||
  pkg.Info.Defs[f.Decl.Name]!=inst.Origin||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
  p.Symbols[f.Symbol].Object!=inst.Origin||b.functions[f.Instance]!=f.Symbol||
  len(inst.Args)!=0||len(roots)!=1||roots[0]!=f.Body{return false}
 sig,ok:=inst.Origin.Type().(*types.Signature)
 if !ok||(sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0)||
  (sig.RecvTypeParams()!=nil&&sig.RecvTypeParams().Len()!=0){return false}
 var exact *ast.SelectorExpr
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  if r,ok:=n.(*ast.RangeStmt);ok&&b.Graph.RangeClosure(f.Instance,r)!=nil{return false}
  if s,ok:=n.(*ast.SelectorExpr);ok&&p.SpanNode(s)==i.Span{exact=s;count++}
  return true
 })
 if count!=1||exact==nil{return false}
 ident,ok:=exact.X.(*ast.Ident);if !ok{return false}
 object,ok:=pkg.Info.Uses[ident].(*types.Var);if !ok||object==nil{return false}
 checked:=pkg.Info.TypeOf(ident);if checked==nil{return false}
 receiver,ok:=types.Unalias(checked).(*types.Pointer);if !ok{return false}
 if baseType==0||int(baseType)>=len(p.Types)||p.Types[baseType].Go==nil||
  !types.Identical(receiver,p.Types[baseType].Go){return false}
 sourceRecord,ok:=receiver.Elem().Underlying().(*types.Struct);if !ok||
  record.Go==nil||!types.Identical(sourceRecord,record.Go){return false}
 sel:=pkg.Info.Selections[exact];if sel==nil||sel.Kind()!=types.FieldVal||
  !sel.Indirect()||!types.Identical(sel.Recv(),checked)||len(sel.Index())!=1||
  sel.Index()[0]!=field.Field[0]{return false}
 idx:=field.Field[0]
 if idx<0||idx>=sourceRecord.NumFields()||idx>=len(record.Fields){return false}
 obj:=sourceRecord.Field(idx)
 if obj==nil||obj.Embedded()||sel.Obj()!=obj||record.Fields[idx].Go!=obj||
  record.Fields[idx].Embedded||pkg.Info.Uses[exact.Sel]!=obj{return false}
 selected:=pkg.Info.TypeOf(exact)
 if selected==nil||field.Type==0||int(field.Type)>=len(p.Types)||p.Types[field.Type].Go==nil||
  !types.Identical(selected,obj.Type())||!types.Identical(selected,p.Types[field.Type].Go){return false}
 if _,ok:=types.Unalias(selected).(*types.Pointer);!ok{return false}
 // Rejoin the exact original local variable and physical immediately
 // preceding pointer load. No source expression is evaluated again.
 owner:=b.locals[f.Instance][object]
 if owner==0||int(owner)>=len(p.Symbols){return false}
 sym:=p.Symbols[owner]
 if sym.ID!=owner||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Object!=object||
  sym.Package!=f.Package||sym.Type!=baseType{return false}
 local:=f.Receiver==owner
 for _,ids:=range [][]IRSymbolID{f.Params,f.Locals}{for _,id:=range ids{if id==owner{local=true}}}
 if !local||e.instructionIndex<1{return false}
 sample:=f.Blocks[e.block].Instrs[e.instructionIndex-1]
 if sample.Op!=IRLoad||sample.Type!=baseType||len(sample.Results)!=1||sample.Results[0]!=parent.Base||
  len(sample.Inputs)!=0||len(sample.Places)!=1||sample.Callee!=0||sample.Symbol!=0||
  sample.Closure!=0||sample.Instance!=0||sample.Span!=p.SpanNode(ident){return false}
 src:=sample.Places[0];if src==0||int(src)>=len(f.Places){return false}
 slot:=f.Places[src]
 if slot.ID!=src||slot.Kind!=IRPlaceSymbol||slot.Symbol!=owner||slot.Type!=baseType||
  slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||
  slot.Span!=p.SpanNode(ident)||f.Values[parent.Base].Span!=p.SpanNode(ident){return false}
 defs:=0
 for _,block:=range f.Blocks{for _,op:=range block.Instrs{for _,id:=range op.Results{if id==parent.Base{defs++}}}}
 return defs==1
}

func (e irRustEmitter) memoryImmediateFieldRead(i IRInstr,legacy string)(string,bool){
 plan:=e.immediateFieldReads
 if plan==nil||plan.program!=e.p||e.immediateSliceReads==nil||e.immediateSliceReads.program!=e.p||
  e.fn==nil||e.sharedPointers!=nil||e.frozenArrays!=nil||e.sharedScalarArrays!=nil||
  e.ordinaryRegion||e.recoverPlan!=nil||e.negativeShift!=nil||e.functionHasDefer()||
  e.block==0||int(e.block)>=len(e.fn.Blocks)||e.fn.Blocks[e.block].ID!=e.block||
  e.instructionIndex<0||e.instructionIndex>=len(e.fn.Blocks[e.block].Instrs)||
  !reflect.DeepEqual(e.fn.Blocks[e.block].Instrs[e.instructionIndex],i)||
  i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1||
  i.Callee!=0||i.Symbol!=0||i.Closure!=0||i.Instance!=0{return "",false}
 f:=e.fn;id:=i.Places[0]
 if id==0||int(id)>=len(f.Places){return "",false}
 field:=f.Places[id]
 if field.ID!=id||field.Kind!=IRPlaceField||field.Parent==0||field.Parent>=id||
  field.Base!=0||field.Index!=0||field.Symbol!=0||len(field.Field)!=1{return "",false}
 parent:=f.Places[field.Parent]
 if parent.ID!=field.Parent||parent.Kind!=IRPlaceDeref||parent.Parent!=0||
  parent.Symbol!=0||parent.Index!=0||parent.Base==0||len(parent.Field)!=0{return "",false}
 baseID,ok:=e.memoryValueType(parent.Base)
 resultID,resultOK:=e.memoryValueType(i.Results[0])
 base,baseOK:=e.memoryShape(baseID)
 record,recordOK:=e.memoryShape(parent.Type)
 result,resultShape:=e.memoryShape(field.Type)
 if !ok||!resultOK||!baseOK||!recordOK||!resultShape||base.Kind!=IRTypePointer||
  base.ID!=baseID||base.Elem!=parent.Type||record.Kind!=IRTypeStruct||
  result.Kind!=IRTypePointer||result.ID!=field.Type||resultID!=field.Type||i.Type!=field.Type{return "",false}
 idx:=field.Field[0]
 if idx<0||idx>=len(record.Fields)||record.Fields[idx].Type!=field.Type{return "",false}
 // Require exactly one physical field-place use (this value load) and
 // exactly one parent-place child (this field), with no place identity
 // exported via address, store, another projection or other operation.
 fieldRefs,parentRefs,children:=0,0,0
 for _,pl:=range f.Places[1:]{
  if pl.Parent==id{return "",false}
  if pl.Parent==field.Parent{children++;if pl.ID!=id{return "",false}}
 }
 for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
  for _,pl:=range op.Places{
   if pl==field.Parent{parentRefs++}
   if pl==id{fieldRefs++;if block.ID!=e.block||at!=e.instructionIndex{return "",false}}
  }
 }}
 if fieldRefs!=1||parentRefs!=0||children!=1||
  !typedIRImmediateFieldReadSource(e,i,field,parent,record,baseID){return "",false}
 rustField:=e.memoryFieldName(idx,record.Fields[idx].Name)
 if !typedIRImmediateFieldReadName.MatchString(rustField){return "",false}
 ptr:="("+e.value(parent.Base)+").deref_place()"
 old:=fmt.Sprintf("((%s).field(%d, |v| &v.%s, |v| &mut v.%s)).load()",ptr,idx,rustField,rustField)
 if old!=legacy{return "",false}
 plan.used++
 return "("+ptr+").read_field_value(|v| &v."+rustField+")",true
}

var typedIRImmediateFieldReadName=regexp.MustCompile(`^f_[0-9]+_g_[A-Za-z0-9_]+$`)
var typedIRImmediateFieldReadRow=regexp.MustCompile(`(?m)^t_[0-9]+ = \(\(t_[0-9]+\)\.deref_place\(\)\)\.read_field_value\(\|v\| &v\.f_[0-9]+_g_[A-Za-z0-9_]+\);$`)

// Only final actually emitted rows choose the exact additive asset,
// after the existing independent slice-read variant has been selected.
// Zero demand leaves its exact previously selected runtime untouched.
func(s *typedIRImmediateFieldReadPlan) finish(out map[string][]byte)error{
 if s==nil{return nil}
 actual:=0
 for path,body:=range out{if strings.HasSuffix(path,".rs")&&path!="src/go_memory.rs"{actual+=len(typedIRImmediateFieldReadRow.FindAllIndex(body,-1))}}
 if actual!=s.used{return fmt.Errorf("different final immediate pointer-field value census")}
 if actual==0{return nil}
 runtime,ok:=typedIRImmediateFieldReadRuntime(string(out["src/go_memory.rs"]))
 if !ok{return fmt.Errorf("different exact predecessor for immediate pointer-field value runtime")}
 out["src/go_memory.rs"]=[]byte(runtime)
 return nil
}
