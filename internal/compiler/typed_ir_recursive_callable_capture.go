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
 for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{
  n:=0;for _,id:=range group{if id==slot{n++}}
  if n>1{return 0,false};count+=n
 }
 borrowed:=0
 for _,id:=range f.Captures{if id==slot{borrowed++}}
 if borrowed==0&&count==1{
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
