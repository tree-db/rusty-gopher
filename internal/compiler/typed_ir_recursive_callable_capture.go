package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// A callable source object has one physical slot in the current specialized
// instance. The checked lexical object can have a raw type parameter type;
// only the instance's actual type is compared with the physical slot.
// A borrowed capture is admitted through the same original ordered capture
// roster as ordinary closure formation, never by a matching Rust ABI.
func(r *typedIRRecursiveCallablePlan)localCallableSlot(f *IRFunction,source *Package,obj *types.Var)(IRSymbolID,bool){
 p,b:=r.program,r.bindings
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.Info==nil||obj==nil||
    f.Instance==0||f.Symbol==0||p.Function(f.Symbol)!=f||p.SourcePackage(f.Package)!=source{return 0,false}
 actual,err:=b.Graph.ActualType(f.Instance,obj.Type())
 if err!=nil||actual==nil{return 0,false}
 slot:=b.locals[f.Instance][obj]
 if slot==0||int(slot)>=len(p.Symbols){return 0,false}
 sym:=p.Symbols[slot];physical:=typedIRRecursiveCallableType(p,sym.Type)
 if sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||
    physical==nil||!types.Identical(actual,physical){return 0,false}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.External||inst.InitOwner||inst.Package!=source{return 0,false}
 count:=0
 var membership [3]int
 for j,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{
  n:=0;for _,id:=range group{if id==slot{n++}}
  if n>1{return 0,false};membership[j]=n;count+=n
 }
 borrowed:=0
 for _,id:=range f.Captures{if id==slot{borrowed++}}
 // A named result is registered once as the original result formal and
 // once as the live body-local slot. Authenticate that exact dual role;
 // no other double registration or borrowed slot is an owned local.
 namedResult,resultExact:=r.namedResultCallableSlot(f,source,obj,slot)
 if borrowed==0&&(!namedResult&&count==1||namedResult&&resultExact&&membership==[3]int{0,1,1}){
  if f.Closure==0{
   if f.Decl==nil||inst.Decl!=f.Decl||f.Body!=inst.Decl.Body||b.functions[f.Instance]!=f.Symbol{return 0,false}
  }else if !r.literalFrame(f){return 0,false}
  for _,id:=range f.CapturedCells{if id==slot&&!typedIRWorkerLocalCells(b,f){return 0,false}}
  return slot,true
 }
 if borrowed!=1||count!=0||f.Closure==0||!r.literalFrame(f){return 0,false}
 closure:=b.Graph.Closure(f.Closure)
 for j,id:=range f.Captures{
  if id!=slot{continue}
  capture:=closure.Captures[j]
  return slot,capture.Var==obj&&capture.SharedCell&&capture.Owner!=nil&&
    types.Identical(capture.Type,actual)
 }
 return 0,false
}

// Rejoin the signature used by fillParams, not a synthetic or specialized
// result of equal type. The complete original result order and its exact
// physical slot map distinguish a named result's deliberate dual registration.
func(r *typedIRRecursiveCallablePlan) namedResultCallableSlot(f *IRFunction,source *Package,obj *types.Var,slot IRSymbolID)(bool,bool){
 p,b:=r.program,r.bindings
 if p==nil||b==nil||b.Graph==nil||f==nil||source==nil||source.Info==nil||obj==nil||obj.Name()==""||obj.Name()=="_"||slot==0{return false,false}
 var sig *types.Signature
 if f.Closure==0{
  inst:=b.Graph.Instance(f.Instance)
  if inst==nil||inst.Origin==nil||f.Decl==nil||f.Decl.Name==nil||inst.Decl!=f.Decl||inst.Decl.Body!=f.Body||source.Info.Defs[f.Decl.Name]!=inst.Origin{return false,false}
  sig,_=inst.Origin.Type().(*types.Signature)
 }else{
  if !r.literalFrame(f){return false,false}
  c:=b.Graph.Closure(f.Closure)
  sig,_=source.Info.TypeOf(c.Literal).(*types.Signature)
 }
 if sig==nil{return false,false}
 named:=false
 for j:=0;j<sig.Results().Len();j++{if sig.Results().At(j)==obj{named=true}}
 if !named||sig.Results().Len()!=len(f.Results){return named,false}
 found:=0;seen:=map[IRSymbolID]bool{}
 for j,id:=range f.Results{
  v:=sig.Results().At(j)
  if id==0||int(id)>=len(p.Symbols)||seen[id]||b.locals[f.Instance][v]!=id||p.Symbols[id].Object!=v{return true,false}
  seen[id]=true
  if v==obj&&id==slot{found++}
 }
 return true,found==1
}

// A proven direct closure -> optional checked conversion -> store back
// into that same captured shared lexical cell creates a strong cycle in
// the existing Rc runtime. Refuse this concrete known edge; this is not
// a general graph cycle detector, weak ownership conversion or GC proof.
func(r *typedIRRecursiveCallablePlan) directSelfRetainingCapture(f *IRFunction,i IRInstr,target *IRFunction)bool{
 p,b:=r.program,r.bindings
 if p==nil||b==nil||b.Graph==nil||f==nil||target==nil||i.Op!=IRMakeClosure||len(i.Results)!=1||!r.literalFrame(target){return false}
 actual,_,err:=typedIRWorkerLocalClosure(b,f,i)
 if err!=nil||actual!=target{return false}
 closure:=b.Graph.Closure(target.Closure)
 if closure==nil||len(closure.Captures)!=len(target.Captures){return false}
 captured:=map[IRSymbolID]bool{}
 for j,c:=range closure.Captures{
  id:=target.Captures[j]
  if !c.SharedCell||c.Var==nil||id==0||int(id)>=len(p.Symbols)||!r.related[p.Symbols[id].Type]{continue}
  slot,ok:=r.localCallableSlot(f,p.SourcePackage(f.Package),c.Var)
  if ok&&slot==id{captured[id]=true}
 }
 if len(captured)==0{return false}
 from:=i.Results[0];if from==0||int(from)>=len(f.Values){return false}
 uniqueProducer:=func(value IRValueID,expected IRInstr)bool{
  if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value{return false}
  n:=0
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{if v==value{
   if !reflect.DeepEqual(op,expected){return false};n++
  }}}}
  return n==1
 }
 if !uniqueProducer(from,i){return false}
 // Store and optional exact checked conversion consume already sampled
 // physical values. A direct edge alone proves the known cycle can form.
 // We do not infer an unobserved clearing operation or conditional reset.
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   if !reflect.DeepEqual(op,i){continue}
   value:=from
   for k:=j+1;k<len(block.Instrs);k++{
    x:=block.Instrs[k]
    if x.Op==IRConvert&&len(x.Inputs)==1&&x.Inputs[0]==value&&value==from&&len(x.Results)==1&&uniqueProducer(x.Results[0],x)&&r.convert(f,x){
     value=x.Results[0];continue
    }
    if x.Op!=IRStore||len(x.Inputs)!=1||x.Inputs[0]!=value||len(x.Places)!=1||x.Places[0]==0||int(x.Places[0])>=len(f.Places){continue}
    pl:=f.Places[x.Places[0]]
    if captured[pl.Symbol]&&pl.Kind==IRPlaceSymbol&&pl.ID==x.Places[0]&&value!=0&&int(value)<len(f.Values)&&pl.Type==f.Values[value].Type&&
       reflect.DeepEqual(pl,IRPlace{ID:pl.ID,Kind:IRPlaceSymbol,Symbol:pl.Symbol,Type:pl.Type,Span:pl.Span})&&
       reflect.DeepEqual(x,IRInstr{Op:IRStore,Span:x.Span,Places:[]IRPlaceID{pl.ID},Inputs:[]IRValueID{value}}){
     expr,source,_,ok:=typedIRWorkerLocalSource(b,f,pl.Span,func(e ast.Expr)bool{_,yes:=ast.Unparen(e).(*ast.Ident);return yes})
     if !ok||source!=p.SourcePackage(f.Package){continue}
     ident,ok:=ast.Unparen(expr).(*ast.Ident)
     if !ok||source.Info==nil||source.Info.Uses[ident]!=p.Symbols[pl.Symbol].Object{continue}
     return true
    }
   }
  }
 }
 return false
}

// relatedSharedCallableWrites closes the newly admitted shared-cell mutation
// surface, rather than trying to recover arbitrary closure provenance from a
// load or a call. In this ordinary profile a captured body-local callable cell
// starts empty and may only be written with an exactly sampled nil or a direct
// receiverless function reference with no lexical environment. Consequently
// these writes cannot install an edge to any shared captured cell. Copies into
// noncaptured locals are not restricted by this proof. Unknown or even
// potentially acyclic captured-cell rebindings remain unsupported.
func(r *typedIRRecursiveCallablePlan) relatedSharedCallableWrites()bool{
 p,b:=r.program,r.bindings
 if p==nil||b==nil||b.Program!=p||b.Graph==nil{return false}
 shared:=map[IRSymbolID]bool{}
 for _,f:=range p.Functions{
  if !r.relatedCaptureFrame(f){return false}
  for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range group{
   if id==0||int(id)>=len(p.Symbols){return false}
   if !r.related[p.Symbols[id].Type]{continue}
   if !r.signature(p.Symbols[id].Type){return false}
   shared[id]=true
  }}
 }
 if len(shared)==0{return true}
 // An incoming captured formal has a different initialization/escape
 // proof obligation. Do not infer that here. Ordinary noncaptured named
 // results keep their independently checked dual-slot admission.
 for _,f:=range p.Functions{
  for _,group:=range [][]IRSymbolID{f.Params,f.Results}{for _,id:=range group{
   if shared[id]{return false}
  }}
 }
 type definition struct{op IRInstr;block IRBlockID;row,count int}
 for _,f:=range p.Functions{
  definitions:=map[IRValueID]definition{}
  for _,blk:=range f.Blocks[1:]{for row,op:=range blk.Instrs{for _,v:=range op.Results{
   d:=definitions[v];d.op=op;d.block=blk.ID;d.row=row;d.count++;definitions[v]=d
  }}}
  uniqueBefore:=func(v IRValueID,block IRBlockID,row int)(IRInstr,int,bool){
   if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return IRInstr{},0,false}
   d:=definitions[v]
   if d.count!=1||d.block!=block||d.row>=row||len(d.op.Results)!=1||d.op.Results[0]!=v||
      d.op.Type!=f.Values[v].Type||d.op.Span!=f.Values[v].Span{return IRInstr{},0,false}
   return d.op,d.row,true
  }
  captureFree:=func(v IRValueID,block IRBlockID,row int)bool{
   op,producerRow,ok:=uniqueBefore(v,block,row)
   if !ok{return false}
   // The same ordinary checked conversion receipt already required by
   // this plan may wrap the sampled direct or empty callable once.
   if op.Op==IRConvert{
    if len(op.Inputs)!=1||!r.convert(f,op){return false}
    v=op.Inputs[0];op,_,ok=uniqueBefore(v,block,producerRow)
    if !ok{return false}
   }
   if op.Op==IRZero{
    return r.signature(op.Type)&&reflect.DeepEqual(op,IRInstr{Op:IRZero,Type:op.Type,Span:op.Span,Results:[]IRValueID{v}})
   }
   if op.Op!=IRFuncRef{return false}
   target,_,err:=typedIRWorkerLocalFuncRef(b,f,op)
   // The declared target can allocate its own CapturedCells when called;
   // a direct FuncRef itself has no captured lexical environment.
   return err==nil&&target!=nil&&target.Decl!=nil&&target.Closure==0&&target.Receiver==0&&len(target.Captures)==0
  }
  for _,blk:=range f.Blocks[1:]{for row,op:=range blk.Instrs{
   if op.Op!=IRStore{continue}
   touches:=false
   for _,id:=range op.Places{
    if id==0||int(id)>=len(f.Places){return false}
    touches=touches||shared[f.Places[id].Symbol]
   }
   if !touches{continue}
   // This is the physical write census, not a reconstruction from the
   // spelling of an assignment. Join the destination to the original
   // checked lexical object and require the complete single-store shape.
   if len(op.Places)!=1||len(op.Inputs)!=1{return false}
   pl:=f.Places[op.Places[0]];v:=op.Inputs[0]
   if pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||!shared[pl.Symbol]||v==0||int(v)>=len(f.Values){return false}
   obj,ok:=p.Symbols[pl.Symbol].Object.(*types.Var);if !ok{return false}
   slot,ok:=r.localCallableSlot(f,p.SourcePackage(f.Package),obj)
   if !ok||slot!=pl.Symbol||pl.ID!=op.Places[0]||pl.Kind!=IRPlaceSymbol||pl.Type!=p.Symbols[slot].Type||pl.Type!=f.Values[v].Type||
      !reflect.DeepEqual(pl,IRPlace{ID:pl.ID,Kind:IRPlaceSymbol,Symbol:slot,Type:pl.Type,Span:pl.Span})||
      !reflect.DeepEqual(op,IRInstr{Op:IRStore,Span:op.Span,Places:[]IRPlaceID{pl.ID},Inputs:[]IRValueID{v}})||
      !captureFree(v,blk.ID,row){return false}
  }}
 }
 return true
}

// Rejoin the actual checked literal frame and its entire ordered capture
// roster. Its single physical formation is independently checked below by
// typedIRWorkerLocalClosure, including the parent source variable cell.
func(r *typedIRRecursiveCallablePlan) literalFrame(f *IRFunction)bool{
 p,b:=r.program,r.bindings
 if p==nil||b==nil||b.Graph==nil||f==nil||f.Closure==0||f.Decl!=nil||f.Receiver!=0||
    f.InitOwner||f.RangeDeferOwner!=0||f.Instance==0||p.Function(f.Symbol)!=f{return false}
 c:=b.Graph.Closure(f.Closure);signature:=typedIRRecursiveCallableType(p,f.Signature)
 if signature==nil||c==nil||c.ID!=f.Closure||c.Instance!=f.Instance||c.Literal==nil||c.Range!=nil||
    c.Literal.Body!=f.Body||c.Package!=p.SourcePackage(f.Package)||b.closures[c.ID]!=f.Symbol||
    c.Signature==nil||!types.Identical(c.Signature,signature)||
    b.RangeReturnClosure(c.ID)!=nil||b.RangeBranchClosure(c.ID)!=nil{return false}
 slots,ok:=typedIRWorkerLocalCaptureSlots(b,c)
 if !ok||!typedIRRangeReturnIDsSame(slots,f.Captures){return false}
 seen:=map[IRSymbolID]bool{}
 for j,id:=range slots{
  if seen[id]||id==0||int(id)>=len(p.Symbols){return false};seen[id]=true
  v:=c.Captures[j];sym:=p.Symbols[id];physical:=typedIRRecursiveCallableType(p,sym.Type)
  if v.Var==nil||v.Owner==nil||!v.SharedCell||sym.Object!=v.Var||sym.Global||sym.External||
     sym.Kind!=IRSymbolVar||sym.Package!=f.Package||v.Type==nil||physical==nil||!types.Identical(v.Type,physical){return false}
  actual,err:=b.Graph.ActualType(f.Instance,v.Var.Type())
  if err!=nil||actual==nil||!types.Identical(actual,physical){return false}
 }
 return typedIRWorkerLocalCells(b,f)
}
func(r *typedIRRecursiveCallablePlan)relatedCaptureFrame(f *IRFunction)bool{
 if f==nil{return false}
 for k,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range group{
  if id==0||int(id)>=len(r.program.Symbols){return false}
  if !r.related[r.program.Symbols[id].Type]{continue}
  if k==0&&f.Closure==0||!typedIRWorkerLocalCells(r.bindings,f)||f.Closure!=0&&!r.literalFrame(f){return false}
  obj,ok:=r.program.Symbols[id].Object.(*types.Var);if !ok{return false}
  slot,ok:=r.localCallableSlot(f,r.program.SourcePackage(f.Package),obj)
  if !ok||slot!=id{return false}
 }}
 return true
}
func(r *typedIRRecursiveCallablePlan)relatedCapturedLoad(f *IRFunction,i IRInstr)bool{
 if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){return false}
 pl:=f.Places[i.Places[0]]
 capture:=false
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range group{if id!=0&&id==pl.Symbol{capture=true}}}
 if !capture{return true}
 if len(i.Results)!=1{return false}
 expr,source,_,ok:=typedIRWorkerLocalSource(r.bindings,f,i.Span,func(x ast.Expr)bool{_,yes:=ast.Unparen(x).(*ast.Ident);return yes})
 if !ok{return false}
 id,ok:=ast.Unparen(expr).(*ast.Ident)
 return ok&&r.localCallableSample(f,i.Results[0],source,id)
}

// Contextual assignment conversion is owned by the actual assignment,
// not by a coincidentally equal function signature. Join a checked
// destination object and RHS ordinal to the unique already evaluated
// original producer, conversion, and one physical store. Initializers,
// return conversions, explicit conversions and tuple expansion retain
// their separate paths.
func(r *typedIRRecursiveCallablePlan)assignmentConvert(f *IRFunction,i IRInstr,a,z types.Type)bool{
 p,b:=r.program,r.bindings
 if p==nil||b==nil||b.Graph==nil||f==nil||f.Body==nil||len(i.Inputs)!=1||len(i.Results)!=1||
    i.Span.File==0||a==nil||z==nil||!types.AssignableTo(a,z)||types.Identical(a,z){return false}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil{return false}
 var assign *ast.AssignStmt;found:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  if x,ok:=n.(*ast.AssignStmt);ok&&p.SpanNode(x)==i.Span{assign=x;found++}
  return true
 })
 if found!=1||assign==nil||assign.Tok!=token.ASSIGN||len(assign.Lhs)==0||len(assign.Lhs)!=len(assign.Rhs){return false}
 from,to:=i.Inputs[0],i.Results[0]
 if from==0||to==0||from==to||int(from)>=len(f.Values)||int(to)>=len(f.Values){return false}
 v,result:=f.Values[from],f.Values[to]
 if v.ID!=from||result.ID!=to||result.Span!=i.Span||
    !reflect.DeepEqual(i,IRInstr{Op:IRConvert,Type:result.Type,Span:i.Span,Inputs:[]IRValueID{from},Results:[]IRValueID{to}}){return false}
 ordinal:=-1
 for j,raw:=range assign.Rhs{
  if p.SpanNode(ast.Unparen(raw))==v.Span{if ordinal!=-1{return false};ordinal=j}
 }
 if ordinal<0{return false}
 rhs:=ast.Unparen(assign.Rhs[ordinal])
 lhs,ok:=ast.Unparen(assign.Lhs[ordinal]).(*ast.Ident)
 if !ok||lhs.Name=="_"{return false}
 obj,ok:=source.Info.Uses[lhs].(*types.Var)
 if !ok{return false}
 slot,ok:=r.localCallableSlot(f,source,obj)
 if !ok||p.Symbols[slot].Type!=result.Type{return false}
 expr,owner,_,ok:=typedIRWorkerLocalSource(b,f,v.Span,func(x ast.Expr)bool{return ast.Unparen(x)==rhs})
 if !ok||ast.Unparen(expr)!=rhs||owner!=source{return false}
 raw,rawTarget:=source.Info.TypeOf(rhs),source.Info.TypeOf(lhs)
 if raw==nil||rawTarget==nil{return false}
 actual,err:=b.Graph.ActualType(f.Instance,raw)
 target,err2:=b.Graph.ActualType(f.Instance,rawTarget)
 if err!=nil||err2!=nil||!types.Identical(actual,a)||!types.Identical(target,z){return false}
 var producer IRInstr
 var pb,cb,sb IRBlockID
 pi,ci,si:=-1,-1,-1
 pc,cc,sc:=0,0,0
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   for _,value:=range op.Results{
    if value==from{producer=op;pb=block.ID;pi=j;pc++}
    if value==to{if !reflect.DeepEqual(op,i){return false};cb=block.ID;ci=j;cc++}
   }
   for _,value:=range op.Inputs{
    if value!=to{continue}
    if op.Op!=IRStore||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false}
    pl:=f.Places[op.Places[0]]
    if !reflect.DeepEqual(pl,IRPlace{ID:op.Places[0],Kind:IRPlaceSymbol,Symbol:slot,Type:result.Type,Span:p.SpanNode(lhs)})||
       !reflect.DeepEqual(op,IRInstr{Op:IRStore,Span:i.Span,Inputs:[]IRValueID{to},Places:[]IRPlaceID{pl.ID}}){return false}
    sb=block.ID;si=j;sc++
   }
  }
  for _,value:=range block.Term.Inputs{if value==to{return false}}
 }
 if pc!=1||cc!=1||sc!=1||pb!=cb||cb!=sb||pi>=ci||ci>=si||producer.Span!=v.Span{return false}
 switch producer.Op{
 case IRMakeClosure:
  _,ok:=rhs.(*ast.FuncLit);if !ok{return false}
  _,sig,err:=typedIRWorkerLocalClosure(b,f,producer)
  return err==nil&&sig!=nil&&types.Identical(sig,a)
 case IRFuncRef:
  _,sig,err:=typedIRWorkerLocalFuncRef(b,f,producer);return err==nil&&sig!=nil&&types.Identical(sig,a)
 case IRLoad:
  id,ok:=rhs.(*ast.Ident);return ok&&r.localCallableSample(f,from,source,id)
 case IRCall:return r.call(f,producer)
 }
 return false
}
