package compiler

// Exact reached ordinary direct forwarding proof. The source roster
// can include dormant bodies; only actual current bound IRCall sites
// receive this receipt. The old direct-only profile never invokes it.
import (
 "fmt"
 "go/types"
 "sort"
)

type typedIROwnedForwardedIRSite struct{
 source typedIROwnedForwarderCallSource
 caller,target *IRFunction
 instance IRInstanceID
 block IRBlockID
 index int
}
type typedIROwnedForwardedIRProof struct{
 source *typedIROwnedForwarderSourcePlan
 bindings *typedIRInstanceBindings
 sites []typedIROwnedForwardedIRSite
}
func(q *typedIROwnedForwarderSourcePlan) revalidate(p *IRProgram,contracts []*typedIROwnedLifecycleContract)error{
 if q==nil||q.program!=p||q.owner==nil{return fmt.Errorf("different retained ordinary owner forwarding source")}
 now,err:=prepareTypedIROwnedForwarderSourcePlan(p,q.owner,contracts)
 if err!=nil{return err}
 if len(now.byOrigin)!=len(q.byOrigin)||len(now.calls)!=len(q.calls){return fmt.Errorf("different actual ordinary owner forwarding roster")}
 for origin,old:=range q.byOrigin{
  got:=now.byOrigin[origin]
  if old==nil||got==nil||old.origin!=got.origin||old.pkg!=got.pkg||old.decl!=got.decl||old.file!=got.file||old.id!=got.id||len(old.params)!=len(got.params){return fmt.Errorf("different actual ordinary owner forwarder")}
  for j,v:=range old.params{if got.params[j]!=v{return fmt.Errorf("different actual original owner parameter")}}
 }
 for j,a:=range q.calls{
  b:=now.calls[j]
  if a.target.origin!=b.target.origin||a.caller!=b.caller||a.pkg!=b.pkg||a.call!=b.call||a.span!=b.span||
   a.file!=b.file||a.fileSHA!=b.fileSHA||a.callSHA!=b.callSHA||a.start!=b.start||a.end!=b.end{return fmt.Errorf("different actual owner forwarding source call")}
 }
 return nil
}
func typedIROwnedForwarderPointerType(p *IRProgram,id IRTypeID,owner *types.Named)bool{
 if p==nil||owner==nil||id==0||int(id)>=len(p.Types){return false}
 row:=p.Types[id]
 return row.ID==id&&row.Kind==IRTypePointer&&row.Go!=nil&&types.Identical(row.Go,types.NewPointer(owner))&&
  row.Elem!=0&&int(row.Elem)<len(p.Types)&&p.Types[row.Elem].ID==row.Elem&&
  p.Types[row.Elem].Go==owner&&p.Types[row.Elem].Kind==IRTypeNamed&&p.Types[row.Elem].Underlying==0
}
func prepareTypedIROwnedForwardedIR(p *IRProgram,b *typedIRInstanceBindings,
 source *typedIROwnedForwarderSourcePlan,contracts []*typedIROwnedLifecycleContract)(*typedIROwnedForwardedIRProof,error){
 fail:=func(reason string)(*typedIROwnedForwardedIRProof,error){return nil,fmt.Errorf("unproved actual generated owner forwarding IR: %s",reason)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||source==nil||source.program!=p||p.ownedV7==nil||
  !p.ownedV7.terminal(p,source.owner)||b.Graph.expanded!=len(b.Graph.instances){return fail("exact current owner terminal and complete bound instance graph")}
 if err:=source.revalidate(p,contracts);err!=nil{return nil,err}
 out:=&typedIROwnedForwardedIRProof{source:source,bindings:b}
 // Every reached ordinary helper must have the original canonical
 // declaration/parameter objects and actual same opaque Ptr carrier.
 actual:=map[*types.Func]*IRFunction{}
 for _,x:=range b.Graph.Instances(){
  if x==nil||x.Origin==nil{continue}
  row:=source.byOrigin[x.Origin]
  if row==nil{continue}
  if x.External||x.InitOwner||x.Decl!=row.decl||x.Package!=row.pkg||x.Manual!=nil||len(x.Args)!=0||
   x.Signature==nil||!types.Identical(x.Signature,row.origin.Type())||actual[row.origin]!=nil{return fail("actual ordinary forwarder instance")}
  symbol:=b.functions[x.ID];f:=p.Function(symbol)
  sig:=row.origin.Type().(*types.Signature)
  if f==nil||f.Symbol!=symbol||f.Instance!=x.ID||f.ManualAdapter!=0||f.Receiver!=0||f.Closure!=0||
   len(f.Params)!=sig.Params().Len()||len(f.Results)!=sig.Results().Len()||symbol==0||int(symbol)>=len(p.Symbols)||
   p.Symbols[symbol].Object!=row.origin{return fail("actual original ordinary forwarder shell")}
  for j,v:=range row.params{
   id:=f.Params[j]
   if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=v||p.Symbols[id].Global||
    !typedIROwnedForwarderPointerType(p,p.Symbols[id].Type,source.owner){return fail("actual checked owner forwarder formal slot")}
  }
  actual[row.origin]=f
 }
 seen:=map[struct{f *IRFunction;span IRSpan}]bool{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return fail("actual generated function")}
  if f.ManualAdapter!=0{continue}
  for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
   var row *typedIROwnedForwarderSource
   if i.Op==IRCall&&i.Callee==0&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
    if fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func);ok{row=source.byOrigin[fn.Origin()]}
   }
   if row==nil{
    // Ordinary call inputs carrying this opaque owner require an
    // actual direct forwarding target. Existing direct hand method
    // references independently consume the receiver in IRMethodRef,
    // not as an unproved ordinary IRCall argument.
    if i.Op==IRCall||i.Op==IRCallInterface||i.Op==IRGo||i.Op==IRGoMethod||i.Op==IRGoClosure||i.Op==IRGoIndirect||i.Op==IRDefer||i.Op==IRBox||i.Op==IRMakeClosure{
     for _,id:=range i.Inputs{
      if id!=0&&int(id)<len(f.Values)&&typedIROwnedForwarderPointerType(p,f.Values[id].Type,source.owner){return fail("unexpected actual owner-bearing call or escape")}
     }
    }
    continue
   }
   target:=actual[row.origin]
   inst:=b.Graph.Instance(i.Instance)
   if target==nil||inst==nil||inst.Origin!=row.origin||inst.ID!=target.Instance||b.functions[i.Instance]!=i.Symbol||
    i.Symbol!=target.Symbol||i.Callee!=0||i.Closure!=0||len(i.Inputs)!=len(target.Params)||
    !typedIRDiagnosticDirectCallSource(b,f,i,inst){return fail("actual original direct forwarded call")}
   parent:=b.Graph.Instance(f.Instance)
   if parent==nil||parent.Origin==nil||f.Closure!=0{return fail("actual ordinary forwarding source caller instance")}
   var matched *typedIROwnedForwarderCallSource
   for j:=range source.calls{
    site:=&source.calls[j]
    if site.target==row&&site.caller==parent.Origin&&site.span==i.Span{
     if matched!=nil{return fail("unique original source call site")};matched=site
    }
   }
   if matched==nil||seen[struct{f *IRFunction;span IRSpan}{f,i.Span}]{return fail("exact actual physical forwarding site")}
   seen[struct{f *IRFunction;span IRSpan}{f,i.Span}]=true
   for j:=range row.params{
    value:=i.Inputs[j]
    if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value||
     !typedIROwnedForwarderPointerType(p,f.Values[value].Type,source.owner){return fail("same actual canonical owner pointer input")}
   }
   out.sites=append(out.sites,typedIROwnedForwardedIRSite{*matched,f,target,i.Instance,block.ID,index})
  }}
 }
 if len(out.sites)==0{return fail("actual reached ordinary forwarding sites")}
 sort.Slice(out.sites,func(i,j int)bool{a,b:=out.sites[i],out.sites[j];if a.source.file!=b.source.file{return a.source.file<b.source.file};if a.source.start!=b.source.start{return a.source.start<b.source.start};return a.caller.Instance<b.caller.Instance})
 return out,nil
}

func(q *typedIROwnedForwardedIRProof) sameCurrent(now *typedIROwnedForwardedIRProof)bool{
 if q==nil||now==nil||q.source!=now.source||q.bindings!=now.bindings||len(q.sites)!=len(now.sites){return false}
 for j,a:=range q.sites{if a!=now.sites[j]{return false}}
 return true
}
type typedIROwnedForwarderParamReceipt struct{
 Index int `json:"index"`
 Name string `json:"name"`
}
type typedIROwnedForwarderDeclReceipt struct{
 ID string `json:"id"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 DeclarationSHA256 string `json:"declaration_sha256"`
 BodySHA256 string `json:"body_sha256"`
 OwnerParameters []typedIROwnedForwarderParamReceipt `json:"owner_parameters"`
}
type typedIROwnedForwarderCallReceipt struct{
 Caller string `json:"caller"`
 Target string `json:"target"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 CallSHA256 string `json:"call_sha256"`
 Start int `json:"start"`
 End int `json:"end"`
}
type typedIROwnedForwarderReachedReceipt struct{
 Source typedIROwnedForwarderCallReceipt `json:"source"`
 CallerInstance IRInstanceID `json:"caller_instance"`
 TargetInstance IRInstanceID `json:"target_instance"`
 CallerSymbol IRSymbolID `json:"caller_symbol"`
 TargetSymbol IRSymbolID `json:"target_symbol"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
}
type typedIROwnedForwardingReceipt struct{
 Schema string `json:"schema"`
 Declarations []typedIROwnedForwarderDeclReceipt `json:"declarations"`
 SourceCalls []typedIROwnedForwarderCallReceipt `json:"source_calls"`
 ReachedCalls []typedIROwnedForwarderReachedReceipt `json:"reached_calls"`
}
func typedIROwnedForwardCallReceipt(c typedIROwnedForwarderCallSource)typedIROwnedForwarderCallReceipt{
 return typedIROwnedForwarderCallReceipt{"go.func/v1:"+c.caller.Pkg().Path()+"#"+c.caller.Name(),c.target.id,c.file,c.fileSHA,c.callSHA,c.start,c.end}
}
func(q *typedIROwnedForwardedIRProof) receipt(p *IRProgram)(*typedIROwnedForwardingReceipt,error){
 if q==nil||q.source==nil||q.source.program!=p||q.bindings==nil||q.bindings.Program!=p||len(q.sites)==0{return nil,fmt.Errorf("missing actual ordinary owner forwarding receipt")}
 out:=&typedIROwnedForwardingReceipt{Schema:"go2rust-ordinary-owned-forwarding/v1",
  Declarations:[]typedIROwnedForwarderDeclReceipt{},SourceCalls:[]typedIROwnedForwarderCallReceipt{},ReachedCalls:[]typedIROwnedForwarderReachedReceipt{}}
 for _,row:=range q.source.byOrigin{
  if row==nil||row.file==0||int(row.file)>=len(p.Files)||row.decl==nil||row.decl.Body==nil{return nil,fmt.Errorf("different actual forwarder declaration receipt")}
  d,err:=typedIRManualMaintenanceRegionSHA(p,row.file,row.decl);if err!=nil{return nil,err}
  b,err:=typedIRManualMaintenanceRegionSHA(p,row.file,row.decl.Body);if err!=nil{return nil,err}
  r:=typedIROwnedForwarderDeclReceipt{ID:row.id,GoFile:p.Files[row.file].Path,GoSHA256:typedIRManualDigest(p.Files[row.file].Source),DeclarationSHA256:d,BodySHA256:b,OwnerParameters:[]typedIROwnedForwarderParamReceipt{}}
  for index,v:=range row.params{r.OwnerParameters=append(r.OwnerParameters,typedIROwnedForwarderParamReceipt{index,v.Name()})}
  sort.Slice(r.OwnerParameters,func(i,j int)bool{return r.OwnerParameters[i].Index<r.OwnerParameters[j].Index})
  out.Declarations=append(out.Declarations,r)
 }
 sort.Slice(out.Declarations,func(i,j int)bool{return out.Declarations[i].ID<out.Declarations[j].ID})
 for _,c:=range q.source.calls{out.SourceCalls=append(out.SourceCalls,typedIROwnedForwardCallReceipt(c))}
 for _,r:=range q.sites{
  if r.caller==nil||r.target==nil||p.Function(r.caller.Symbol)!=r.caller||p.Function(r.target.Symbol)!=r.target{return nil,fmt.Errorf("different actual reached ordinary owner forwarding receipt")}
  out.ReachedCalls=append(out.ReachedCalls,typedIROwnedForwarderReachedReceipt{typedIROwnedForwardCallReceipt(r.source),r.caller.Instance,r.target.Instance,r.caller.Symbol,r.target.Symbol,r.block,r.index})
 }
 return out,nil
}
