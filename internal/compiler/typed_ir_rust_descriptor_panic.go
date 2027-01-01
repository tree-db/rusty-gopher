package compiler

import (
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
)

// A terminal-only descriptor data-word projection. These sources own
// the precise Go 1.26.3 concrete interface data-word and fatal spelling;
// this is not an arbitrary interface box, unwind or callback provider.
func typedIRDescriptorPanicPins()map[string]string{
 return map[string]string{
  "runtime/error.go":"138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f",
  "runtime/panic.go":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190",
  "runtime/print.go":"28e2bbcd7e43215d955849acc00e9d65e7007ab12e061d853835cfb670ea2810",
  "runtime/iface.go":"3b4fe9c60e47cedac3dc34ed87adf8e8af5b7275510e876c2e77801b05d25cd7",
  "cmd/compile/internal/types/type.go":"f23998882e44360400d52182535f9803b52376e6197fe119e1c0de8b735e9913",
  "cmd/compile/internal/types/fmt.go":"b33c77a55f1ad00801149a117c549ad15a1fcabc60661a5d20db7b1c1ccc1a2d",
  "cmd/compile/internal/walk/convert.go":"dff79da5df66cd29cb7352291d09a457b4a81e4575028fc4537a227f565156b5",
 }
}

func typedIRDescriptorPanicSDK(p *IRProgram)bool{
 return typedIRDescriptorPanicSDKWithPins(p,typedIRDescriptorPanicPins())
}
func typedIRDescriptorPanicSDKWithPins(p *IRProgram,pins map[string]string)bool{
 if p==nil||p.Compiler==nil||p.StockProfile==nil||p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
    len(pins)!=len(typedIRDescriptorPanicPins())||os.Getenv("GOEXPERIMENT")!=""||os.Getenv("GOCOMPILEDEBUG")!=""||!p.Compiler.literalNumericProfile(){return false}
 s:=p.StockProfile
 if s.GoVersion!="go1.26.3"||s.GoOS!="linux"||s.GoArch!="amd64"||s.GoAMD64!="v1"||s.GoFlags!=""||s.GoExperiment!=""||!filepath.IsAbs(s.GoRoot){return false}
 root,err:=filepath.EvalSymlinks(s.GoRoot);if err!=nil||!filepath.IsAbs(root){return false}
 effective,err:=p.Compiler.literalNumericDriver("env","GOROOT").Output();if err!=nil{return false}
 actual,err:=filepath.EvalSymlinks(strings.TrimSpace(string(effective)));if err!=nil||actual!=root{return false}
 for path:=range typedIRDescriptorPanicPins(){
  digest,ok:=pins[path];if !ok{return false}
  file:=filepath.Join(root,"src",filepath.FromSlash(path))
  canonical,err:=filepath.EvalSymlinks(file);if err!=nil||canonical!=file{return false}
  info,err:=os.Lstat(file);if err!=nil||!info.Mode().IsRegular(){return false}
  raw,err:=os.ReadFile(file);if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=digest{return false}
 }
 return true
}

// Reflection-style names, not go/types source spellings or Rust names.
// Reuse the existing checked spelling for named/basic leaves; unnamed
// channels need Go's actual TCHAN direction/parenthesization rules.
func typedIRDescriptorPanicTypeName(p *IRProgram,t types.Type,depth int)(string,bool){
 if p==nil||t==nil||depth>64{return "",false}
 switch a:=types.Unalias(t).(type){
 case *types.Named:
  obj:=a.Obj()
  if obj==nil||obj.Pkg()==nil||!obj.Pkg().Complete()||obj.Pkg().Scope().Lookup(obj.Name())!=obj||
     obj.Type()!=a||a.Origin()!=a||a.TypeParams().Len()!=0||a.TypeArgs().Len()!=0||p.packageIDs[obj.Pkg()]==0{return "",false}
  return typedIRFmtTypeSpelling(a)
 case *types.Basic:
  if a.Kind()==types.Invalid||a.Kind()==types.UnsafePointer||a.Info()&types.IsUntyped!=0{return "",false}
  return typedIRFmtTypeSpelling(a)
 case *types.Slice:
  name,ok:=typedIRDescriptorPanicTypeName(p,a.Elem(),depth+1)
  if ok{return "[]"+name,true}
 case *types.Chan:
  elem,ok:=typedIRDescriptorPanicTypeName(p,a.Elem(),depth+1);if !ok{return "",false}
  switch a.Dir(){
  case types.RecvOnly:return "<-chan "+elem,true
  case types.SendOnly:return "chan<- "+elem,true
  case types.SendRecv:
   if nested,ok:=types.Unalias(a.Elem()).(*types.Chan);ok&&nested.Dir()==types.RecvOnly{elem="("+elem+")"}
   return "chan "+elem,true
  }
 }
 return "",false
}

// Exact source and physical occurrence, including the actual operand
// evaluation. The existing argument/storage proof authenticates the
// checked source load or computed ordinary value rather than accepting
// another same-type slot or other helper with a copied span.
func typedIRDescriptorPanicSite(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,t types.Type)bool{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.stock==nil||!q.stock.matches(p,q)||f==nil||p.Function(f.Symbol)!=f||
    f.InitOwner||f.Closure!=0||f.RangeDeferOwner!=0||f.Instance==0||f.Body==nil||f.Decl==nil||f.Decl.Body!=f.Body||
    len(f.Blocks)<2||len(f.Places)==0||f.File==0||int(f.File)>=len(p.Files)||i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
    p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("panic")||
    i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
    len(i.Inputs)!=1||len(i.Results)!=0||len(i.Places)!=0||i.Ellipsis||i.Spread{return false}
 b:=q.familyBindings
 if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||b.functions[f.Instance]!=f.Symbol{return false}
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil||src.Info==nil||p.Files[f.File].Package!=f.Package||p.Files[f.File].AST==nil||
    p.fileIDs[p.Files[f.File].AST]!=f.File{return false}
 call:=typedIRRecoverSourceCall(p,f,i,false)
 if call==nil||len(call.Args)!=1||call.Ellipsis.IsValid()||p.SpanNode(call)!=i.Span{return false}
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||src.Info.Uses[id]!=types.Universe.Lookup("panic"){return false}
 arg:=ast.Unparen(call.Args[0])
 sourceType:=src.Info.TypeOf(arg);if sourceType==nil{return false}
 actual,err:=b.Graph.ActualType(f.Instance,sourceType)
 if err!=nil||actual==nil||!typedIRMethodSiteIdentical(actual,t){return false}
 value:=i.Inputs[0]
 if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value||
    f.Values[value].Span!=p.SpanNode(arg)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,value),t){return false}
 var use typedIRStaticCallablePosition
 calls,uses:=0,0
 for j,block:=range f.Blocks[1:]{
  if block.ID!=IRBlockID(j+1){return false}
  for k,op:=range block.Instrs{
   if op.Span==i.Span&&op.Op==IRCall&&op.Symbol==i.Symbol{
    if !reflect.DeepEqual(op,i){return false}
    calls++;use=typedIRStaticCallablePosition{block.ID,k}
   }
   for _,v:=range op.Inputs{if v==value{uses++}}
   if op.Callee==value{uses++}
   for _,c:=range op.SelectCases{if c.Channel==value{uses++};if c.Send==value{uses++}}
  }
  for _,v:=range block.Term.Inputs{if v==value{uses++}}
 }
 for _,pl:=range f.Places[1:]{if pl.Base==value{uses++};if pl.Index==value{uses++}}
 if calls!=1||uses!=1{return false}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil{return false}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:src,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 return proof.value(arg,value,actual,use,0,true)
}

func(e irRustEmitter) plainDescriptorPanicOperand(i IRInstr,id IRTypeID,t types.Type)(string,bool,error){
 if t==nil{return "",false,nil}
 _,slice:=t.Underlying().(*types.Slice)
 _,channel:=t.Underlying().(*types.Chan)
 if !slice&&!channel{return "",false,nil}
 fail:=func(reason string)(string,bool,error){return "",true,fmt.Errorf("builtin descriptor panic %s",reason)}
 if e.p==nil||e.fn==nil||e.recoverPlan!=nil||e.sharedPointers!=nil||e.frozenArrays.worker(e.fn)||
    !typedIRChannelOrdinaryOwnership(e.p)||typedIRHasGoSource(e.p){return fail("requires the ordinary same-thread no-unwind owner")}
 if types.NewMethodSet(types.Unalias(t)).Len()!=0{return fail("with possible Error/String callback requires the unwind owner")}
 if !typedIRDescriptorPanicSite(e.p,e.interfaces,e.fn,i,t){return fail("requires its exact checked source/physical operand")}
 name,ok:=typedIRDescriptorPanicTypeName(e.p,t,0);if !ok||name==""{return fail("requires exact checked dynamic type spelling")}
 if !typedIRDescriptorPanicSDK(e.p){return fail("requires exact Go 1.26.3 Linux/amd64 interface/panic SDK sources")}
 if id==0||int(id)>=len(e.p.Types)||!typedIRMethodSiteIdentical(e.p.Types[id].Go,t){return fail("has a different checked operand type")}
 actual,err:=e.rustType(id);if err!=nil{return fail("has no checked carrier")}
 memory,handled,err:=e.memoryType(id)
 if err!=nil||!handled||actual!=memory{return fail("has no ordinary checked descriptor carrier")}
 v:=e.value(i.Inputs[0])
 var pointer string
 if slice{
  sl:=t.Underlying().(*types.Slice)
  shape,yes:=e.memoryShape(id)
  if !yes||shape.Kind!=IRTypeSlice||shape.Elem==0||int(shape.Elem)>=len(e.p.Types)||
     !typedIRMethodSiteIdentical(e.p.Types[shape.Elem].Go,sl.Elem())||e.p.GoSizes.Sizeof(t)!=24||
     !strings.HasPrefix(actual,"crate::go_memory::Slice<"){return fail("requires its actual copied slice header carrier")}
  // Same-thread real descriptor box; Clone retains the backing Rc
  // and copies offset/len/cap, never materializes or prints elements.
  pointer="let go_panic_box = Box::new(("+v+").clone());\nlet go_panic_pointer = (&*go_panic_box) as *const _;\n"
 }else{
  if _,err=e.checkedChannelRepresentation(id);err!=nil||e.p.GoSizes.Sizeof(t)!=8{return fail("requires its actual direct channel handle")}
  pointer="let go_panic_pointer = ("+v+").terminal_panic_data_pointer();\n"
 }
 return "{ "+pointer+"let mut go_panic_message = "+irByteString("panic: ("+name+") ")+".to_vec();\n"+
   "go_panic_message.extend_from_slice(format!(\"{:p}\", go_panic_pointer).as_bytes());\n"+
   "go_panic_message.push(b'\\n');\ncrate::typed_ir_runtime::write_bytes(&go_panic_message);\nstd::process::exit(2);\n}\n",true,nil
}
