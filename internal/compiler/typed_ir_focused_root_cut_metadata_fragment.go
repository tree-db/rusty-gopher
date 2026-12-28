package compiler

import(
 "fmt"
 "go/types"
)

// One explicit caller-owned metadata capability. The Rust token denotes
// only a stable opaque identity carried by the existing memory pointer;
// it is not a generated representation of the selected SDK type.
type typedIRFocusedRootCutMetadataABI struct{
 Call typedIRArchiveRootMetadataCallReceipt `json:"source_call"`
 RustName string `json:"rust_name"`
 Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
 Result typedIRFocusedMethodFragmentABI `json:"result"`
 OpaquePointee IRTypeID `json:"opaque_pointee_type_id"`
 OpaqueGoType string `json:"opaque_go_type"`
 OpaqueRustName string `json:"opaque_rust_name"`
 OpaqueRustSHA256 string `json:"opaque_rust_sha256"`
 CallerOwned bool `json:"caller_owned"`
 NeedsIndependentImplementation bool `json:"needs_independent_implementation"`
 PointeeLayoutAuthority bool `json:"pointee_layout_authority"`
 Calls int `json:"calls"`
 checkedPointee *types.Named
}

func(m *typedIRFocusedRootCutMetadataABI)tokenSource()string{
 if m==nil{return ""}
 return "#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+m.OpaqueRustName+";\n"
}
func(m *typedIRFocusedRootCutMetadataABI)matchesPointee(p *IRProgram,id IRTypeID)bool{
 if m==nil||p==nil||id==0||id!=m.OpaquePointee||int(id)>=len(p.Types)||m.checkedPointee==nil||
  m.checkedPointee.Obj()==nil||m.checkedPointee.Obj().Pkg()==nil||m.checkedPointee.Obj().Pkg().Path()!="os"||
  m.checkedPointee.Obj().Name()!="File"||m.checkedPointee.Obj().Pkg().Scope().Lookup("File")!=m.checkedPointee.Obj()||
  m.OpaqueGoType!="os.File"||!m.CallerOwned||!m.NeedsIndependentImplementation||m.PointeeLayoutAuthority{return false}
 row:=p.Types[id]
 return row.ID==id&&row.Go==m.checkedPointee
}

// Bind the sampled metadata method to the same ordinary method-ref and
// indirect invocation renderer used by explicit checked local cuts.
// The local cut declaration registry and its actual source receipts stay
// separate; only this metadata ABI has the selected opaque caller token.
func typedIRFocusedRootCutMetadataBinding(e irRustEmitter,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,
 points map[IRValueID]typedIRArchiveRootCutProducer,abi func(IRTypeID)(typedIRFocusedMethodFragmentABI,error),
 copyOp func(IRInstr)IRInstr,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutMetadataABI,error){
 fail:=func(reason string)(*typedIRFocusedRootCutMetadataABI,error){return nil,fmt.Errorf("different exact readonly metadata cut ABI: %s",reason)}
 p,f,r:=e.p,e.fn,e.focusedRootCutFragment
 if p==nil||f==nil||r==nil||!r.matches(e)||plan==nil||plan.metadata==nil||local==nil||local.Metadata==nil||
  abi==nil||copyOp==nil||budget==nil{return fail("actual rejoined private metadata frame")}
 m:=local.Metadata.Call
 target:=plan.metadata.method
 if target==nil||target.Pkg()==nil||target.Pkg().Path()!="os"||target.Name()!="Name"||target.Origin()!=target||
  m.Symbol==0||int(m.Symbol)>=len(p.Symbols)||p.Symbols[m.Symbol].Object!=target||p.Symbols[m.Symbol].Kind!=IRSymbolFunc||
  !p.Symbols[m.Symbol].External||p.Function(m.Symbol)!=nil||m.Instance==0||!m.CallerOwned||
  m.SDKFile!="os/file.go"||m.SDKFileSHA256!=plan.metadata.sourceSHA||m.SDKDeclarationSHA256!=plan.metadata.declSHA||
  m.SDKFileSHA256!="85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"||m.SDKDeclarationSHA256!="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1"||
  m.Block==0||int(m.Block)>=len(f.Blocks)||m.Instruction<0||m.Instruction>=len(f.Blocks[m.Block].Instrs){return fail("canonical unexpanded caller-owned method")}
 sig,ok:=target.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){return fail("actual selected metadata signature")}
 get:=func(v IRValueID)IRTypeID{if v==0||int(v)>=len(f.Values){return 0};return f.Values[v].Type}
 recv,result:=get(m.ReceiverValue),get(m.Result)
 if recv==0||result==0||int(recv)>=len(p.Types)||int(result)>=len(p.Types)||!types.Identical(p.Types[recv].Go,sig.Recv().Type())||
  !types.Identical(p.Types[result].Go,sig.Results().At(0).Type()){return fail("exact checked caller metadata argument/result")}
 ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);if !ok{return fail("opaque checked pointer")}
 named,ok:=types.Unalias(ptr.Elem()).(*types.Named);if !ok{return fail("opaque checked nominal pointee")}
 shape,ok:=e.memoryShape(recv);if !ok||shape.Kind!=IRTypePointer||shape.Elem==0||int(shape.Elem)>=len(p.Types)||p.Types[shape.Elem].Go!=named{return fail("exact actual pointer carrier type")}
 // Explicitly exclude every materialized pointee value or dereference.
 // The pre/post physical root proof additionally covers all pointer uses.
 for _,v:=range f.Values[1:]{if v.Type==shape.Elem{return fail("opaque SDK pointee cannot materialize")}}
 for _,pl:=range f.Places[1:]{if pl.Type==shape.Elem||pl.Kind==IRPlaceDeref&&get(pl.Base)==recv{return fail("opaque SDK pointee cannot be dereferenced")}}
 receiver,err:=abi(recv);if err!=nil{return nil,err}
 ret,err:=abi(result);if err!=nil{return nil,err}
 item:=&typedIRFocusedRootCutMetadataABI{Call:m,RustName:fmt.Sprintf("metadata_name_%d",m.Symbol),Receiver:receiver,Result:ret,
  OpaquePointee:shape.Elem,OpaqueGoType:"os.File",OpaqueRustName:e.memoryRecordName(shape.Elem),
  CallerOwned:true,NeedsIndependentImplementation:true,Calls:1,checkedPointee:named}
 if !item.matchesPointee(p,shape.Elem)||receiver.GoType!="*os.File"||receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+item.OpaqueRustName+">"||
  ret.GoType!="string"||ret.RustType!="Vec<u8>"{return fail("exact opaque identity and raw-byte ABI")}
 item.OpaqueRustSHA256=externalSHA([]byte(item.tokenSource()))
 point,ok:=points[m.MethodValue];callSite:=typedIRFocusedRootCutSite{m.Block,m.Instruction}
 if !ok||point.block!=m.Block||point.index<0||point.index>=m.Instruction||
  point.op.Op!=IRMethodRef||point.op.Symbol!=m.Symbol||point.op.Instance!=m.Instance||len(point.op.Inputs)!=1||point.op.Inputs[0]!=m.ReceiverValue||
  len(point.op.Results)!=1||point.op.Results[0]!=m.MethodValue{return fail("exact sampled metadata method reference")}
 call:=f.Blocks[m.Block].Instrs[m.Instruction]
 if call.Op!=IRCall||call.Callee!=m.MethodValue||call.Symbol!=0||call.Instance!=0||len(call.Inputs)!=0||len(call.Places)!=0||
  len(call.Results)!=1||call.Results[0]!=m.Result{return fail("exact sampled metadata invocation")}
 methodSite:=typedIRFocusedRootCutSite{point.block,point.index}
 if _,ok:=r.original[methodSite];ok{return fail("unique metadata reference coordinate")}
 if _,ok:=r.original[callSite];ok{return fail("unique metadata call coordinate")}
 // The internal renderer binding deliberately is not a local-source
 // declaration receipt. The separately exposed metadata ABI is the
 // actual checked canonical SDK source and explicit caller contract.
 ordinary:=typedIRFocusedRootCutABI{Instance:m.Instance,Symbol:m.Symbol,RustName:item.RustName,
  Receiver:&item.Receiver,Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{item.Result},
  Calls:1,NeedsIndependentImplementation:true}
 binding:=typedIRFocusedRootCutBinding{abi:ordinary,target:target}
 r.methodRefs[methodSite]=binding;r.original[methodSite]=copyOp(point.op)
 r.cutCalls[callSite]=binding;r.original[callSite]=copyOp(call)
 if err:=budget.spendReceipt(1,item.RustName,item.OpaqueGoType,item.OpaqueRustName,item.OpaqueRustSHA256,item.tokenSource());err!=nil{return nil,err}
 return item,nil
}

func typedIRFocusedRootCutMetadataRuntime(assets []typedIRFocusedMethodFragmentAsset,budget *typedIRArchiveFocusBudget)([]typedIRFocusedRootObservationRuntimeSource,error){
 fail:=func()([]typedIRFocusedRootObservationRuntimeSource,error){return nil,fmt.Errorf("different exact readonly metadata runtime roster")}
 if budget==nil{return fail()}
 runtime:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),"typed_ir_runtime.rs":[]byte(typedIRRustRuntime)}
 seen:=map[string]bool{};out:=[]typedIRFocusedRootObservationRuntimeSource{}
 for _,row:=range assets{
  data:=runtime[row.Path]
  if seen[row.Path]||len(data)==0||len(data)>512<<10||row.SHA256!=externalSHA(data){return fail()}
  seen[row.Path]=true
  if e:=budget.spendReceipt(0,string(data));e!=nil{return nil,e}
  out=append(out,typedIRFocusedRootObservationRuntimeSource{Path:row.Path,SHA256:row.SHA256,Source:string(data)})
 }
 if !seen["go_memory.rs"]||!seen["go_callable.rs"]{return fail()}
 return out,nil
}
