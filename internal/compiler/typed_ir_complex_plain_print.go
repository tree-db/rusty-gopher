package compiler

import (
 "go/ast"
 "go/types"
)

// A separate ordinary default-format receipt. The preexisting formatted
// Printf/Sprintf (including its other callers) is not widened by this proof.
func typedIRComplexPlainPrintBoxes(p *IRProgram,q *typedIRInterfacePlanner)typedIRComplexFmtBoxes{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
  q.familyBindings.Program!=p||q.stock==nil||!q.stock.matches(p,q)||
  q.stock.bindings!=q.familyBindings||len(q.fmtPieces)==0{return nil}
 stock,err:=q.actualStockPackage("fmt")
 if err!=nil||stock==nil||!stock.Complete(){return nil}
 b:=q.familyBindings
 out:=typedIRComplexFmtBoxes{}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{continue}
  source:=p.SourcePackage(f.Package)
  if source==nil||source.Type==nil||source.Info==nil||!q.ownsStandardImport(source.Type,stock){continue}
  var domain *typedIRFmtDomain
  var frame *typedIRFormatFloatFrame
  for _,block:=range f.Blocks[1:]{for row,i:=range block.Instrs{
   if i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||
    i.DeclaringReceiver!=0||i.Ellipsis||i.Spread||len(i.Places)!=0||len(i.FieldPath)!=0||
    len(i.Results)!=0||len(i.Inputs)!=1||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
   fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
   if !ok||fn==nil||fn.Pkg()!=stock||fn.Origin()!=fn||stock.Scope().Lookup(fn.Name())!=fn||
    (fn.Name()!="Print"&&fn.Name()!="Println")||q.stock.checkExternalInstance(i)!=nil{continue}
   pack:=i.Inputs[0]
   pieces,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:pack,symbol:i.Symbol}]
   if !ok||pieces!=nil{continue}
   if domain==nil{
    domain,err=q.nativeFmtDomainCensus(f)
    frame=typedIRStockScalarProducerFrame(p,f,nil)
    if err!=nil||domain==nil||frame==nil{return nil}
    for _,blk:=range f.Blocks[1:]{for _,op:=range blk.Instrs{for _,c:=range op.SelectCases{
     domain.uses[c.Channel]++;if c.Send!=0{domain.uses[c.Send]++}
    }}}
   }
   packed,err:=domain.packedValues(pack);if err!=nil||len(packed)==0{continue}
   at:=typedIRFormatFloatPoint{block.ID,row}
   packOp,packAt,ok:=frame.producer(f,pack,at)
   if !ok||packAt.block!=at.block||packOp.Op!=IRComposite||packOp.Span!=i.Span||domain.uses[pack]!=1{continue}
   expr,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(x ast.Expr)bool{
    call,ok:=ast.Unparen(x).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=len(packed){return false}
    var id *ast.Ident
    switch name:=ast.Unparen(call.Fun).(type){case *ast.SelectorExpr:id=name.Sel;case *ast.Ident:id=name}
    if id==nil||source.Info.Uses[id]!=fn{return false}
    ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
    return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==fn&&ref.Instance==i.Instance
   },files)
   if !ok||owner!=source||expr==nil{continue}
   call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{continue}
   var siteBoxes []IRValueID
   valid:=true
   last,budget:=-1,256
   // Every sampled scalar sibling joins its own checked source and
   // physical order; an unrelated interface/aggregate is not silently
   // ignored in the initial direct scalar composition corridor.
   for j,v:=range packed{
    box,boxAt,ok:=frame.producer(f,v,packAt)
    if !ok||box.Op!=IRBox||box.Span!=i.Span||len(box.Inputs)!=1||len(box.Results)!=1||
     box.Results[0]!=v||domain.uses[v]!=1||boxAt.block!=at.block{valid=false;break}
    src,e:=irInterfaceValueType(p,f,box.Inputs[0])
    dst,e2:=irInterfaceValueType(p,f,v)
    original:=ast.Unparen(call.Args[j])
    checked,e3:=b.Graph.ActualType(f.Instance,source.Info.TypeOf(original))
    if e!=nil||e2!=nil||e3!=nil||src==nil||checked==nil||
     !types.Identical(types.Default(src),types.Default(checked))||
     !types.Identical(dst,types.Universe.Lookup("any").Type()){valid=false;break}
    scalar,ok:=types.Unalias(src).Underlying().(*types.Basic)
    if !ok||scalar.Kind()==types.Uintptr||scalar.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)==0{valid=false;break}
    _,sample,yes:=typedIRStockSampledScalarArgument(p,f,frame,i,boxAt,original,box.Inputs[0],src,false)
    if !yes||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,boxAt,sample,original,box.Inputs[0],src,0,&budget,&last){valid=false;break}
    if scalar.Info()&types.IsComplex!=0{
     if !typedIRPredeclaredComplex(src){valid=false;break}
     siteBoxes=append(siteBoxes,v)
    }
   }
   if valid&&len(siteBoxes)!=0{
    if out[f]==nil{out[f]=map[IRValueID]bool{}}
    for _,v:=range siteBoxes{out[f][v]=true}
   }
  }}
 }
 return out
}
