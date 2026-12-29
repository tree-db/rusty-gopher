package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
)

// This ephemeral ordinary-emission receipt belongs to exact checked
// function/value identities. It is never an interface planner field,
// capsule state, or a predicate authorizing arbitrary complex boxing.
type typedIRComplexFmtBoxes map[*IRFunction]map[IRValueID]bool

func typedIRPlainComplexFmtSpec(spec *typedIRFmtSpec)bool{
 return spec!=nil&&spec.flags==0&&spec.width==-1&&spec.precision==-1&&
  strings.ContainsRune("vfFeEgG",rune(spec.verb))
}
func typedIRPredeclaredComplex(t types.Type)bool{
 if t==nil{return false}
 t=types.Default(t)
 return types.Identical(t,types.Typ[types.Complex64])||types.Identical(t,types.Typ[types.Complex128])
}

// Rejoin actual source calls, the current checked fmt directive pieces,
// sampled direct pack and sole-use concrete boxes. Repeated complex
// sites share one existing producer/use census per selected function.
// Unproved boxes simply do not enter this separate receipt.
func typedIRComplexDirectFmtBoxes(p *IRProgram,q *typedIRInterfacePlanner)typedIRComplexFmtBoxes{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
  q.stock==nil||!q.stock.matches(p,q)||q.stock.bindings!=q.familyBindings||
  len(q.fmtPieces)==0{return nil}
 stock,err:=q.actualStockPackage("fmt")
 if err!=nil||stock==nil||!stock.Complete(){return nil}
 out:=typedIRComplexFmtBoxes{}
 b:=q.familyBindings
 var files *typedIRRecursiveMethodFileIndex
 for _,f:=range p.Functions{
  if f==nil{continue}
  source:=p.SourcePackage(f.Package)
  if source==nil||source.Type==nil||source.Info==nil||!q.ownsStandardImport(source.Type,stock){continue}
  var domain *typedIRFmtDomain
  type point struct{block IRBlockID;row int}
  var points map[IRValueID]point
  for _,block:=range f.Blocks{
   for callRow,i:=range block.Instrs{
    if i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.Ellipsis||
     i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||len(i.Inputs)!=2{continue}
    fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
    if !ok||fn==nil||fn.Pkg()!=stock||fn.Origin()!=fn||stock.Scope().Lookup(fn.Name())!=fn||
     (fn.Name()!="Printf"&&fn.Name()!="Sprintf"){continue}
    pieces,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}]
    if !ok||len(pieces)==0||q.stock.checkExternalInstance(i)!=nil{continue}
    if domain==nil{
     domain,err=q.nativeFmtDomainCensus(f)
     if err!=nil||domain==nil{return nil}
     // The usual fmt census covers source SSA, place and terminator
     // operands; explicitly include selection descriptor uses here.
     points=map[IRValueID]point{}
     for _,blk:=range f.Blocks{for row,op:=range blk.Instrs{
      for _,v:=range op.Results{points[v]=point{blk.ID,row}}
      for _,c:=range op.SelectCases{
       domain.uses[c.Channel]++
       if c.Send!=0{domain.uses[c.Send]++}
      }
     }}
    }
    packed,err:=domain.packedValues(i.Inputs[1]);if err!=nil{continue}
    candidate:=false
    for _,v:=range packed{
     box,ok:=domain.defs[v];if !ok||box.Op!=IRBox||len(box.Inputs)!=1{continue}
     src,e:=irInterfaceValueType(p,f,box.Inputs[0]);if e==nil&&typedIRPredeclaredComplex(src){candidate=true;break}
    }
    if !candidate{continue}
    format,err:=domain.formatLiteral(i.Inputs[0],map[IRValueID]bool{});if err!=nil{continue}
    checked,err:=parseTypedIRFmt(format,len(packed));if err!=nil||len(checked)!=len(pieces){continue}
    same:=true
    for j:=range checked{if checked[j]!=pieces[j]{same=false;break}}
    if !same{continue}
    // Only a matching canonical source call in this exact owner.
    if files==nil{files=newTypedIRRecursiveMethodFileIndex(p)}
    expr,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(x ast.Expr)bool{
     call,ok:=ast.Unparen(x).(*ast.CallExpr)
     if !ok||call.Ellipsis.IsValid()||len(call.Args)!=len(packed)+1{return false}
     var id *ast.Ident
     switch name:=ast.Unparen(call.Fun).(type){case *ast.SelectorExpr:id=name.Sel;case *ast.Ident:id=name}
     if id==nil||source.Info.Uses[id]!=fn{return false}
     ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
     return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==fn&&ref.Instance==i.Instance
    },files)
    if !ok||owner!=source||expr==nil{continue}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{continue}
    sourceFormat:=source.Info.Types[ast.Unparen(call.Args[0])].Value
    if sourceFormat==nil||sourceFormat.Kind()!=constant.String||constant.StringVal(sourceFormat)!=format{continue}
    packPoint,ok:=points[i.Inputs[1]]
    if !ok||packPoint.block!=block.ID||packPoint.row>=callRow{continue}
    useCounts:=make([]int,len(packed))
    nonplain:=make([]bool,len(packed))
    for _,piece:=range checked{
     if piece.index>=0&&piece.index<len(packed){
      useCounts[piece.index]++
      if !typedIRPlainComplexFmtSpec(&piece.spec){nonplain[piece.index]=true}
     }
    }
    lastComplexRoot:=-1
    var siteBoxes []IRValueID
    siteOK:=true
    for j,v:=range packed{
     box,ok:=domain.defs[v]
     if !ok||box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=v||
      domain.uses[v]!=1||box.Span!=i.Span{continue}
     src,e:=irInterfaceValueType(p,f,box.Inputs[0])
     dst,e2:=irInterfaceValueType(p,f,v)
     original:=ast.Unparen(call.Args[j+1])
     checkedType:=source.Info.TypeOf(original)
     if e!=nil||e2!=nil||!typedIRPredeclaredComplex(src)||!typedIRPredeclaredComplex(checkedType)||
      !types.Identical(types.Default(src),types.Default(checkedType))||
      !types.Identical(dst,types.Universe.Lookup("any").Type()){continue}
     // The box span covers the whole original call, so the sampled
     // producer's actual source extent and chronological position must
     // independently identify this precise typed original operand.
     root:=box.Inputs[0]
     producer,exists:=domain.defs[root]
     rootPoint,rootOK:=points[root];boxPoint,boxOK:=points[v]
     if !exists||!rootOK||!boxOK||producer.Span!=p.SpanNode(original)||
      rootPoint.block!=block.ID||boxPoint.block!=block.ID||rootPoint.row<=lastComplexRoot||
      rootPoint.row>=boxPoint.row||boxPoint.row>=packPoint.row{siteOK=false;break}
     if tv:=source.Info.Types[original];tv.Value!=nil{
      if producer.Op!=IRConst||producer.Constant==nil||producer.Constant.Kind()!=tv.Value.Kind()||
       !constant.Compare(producer.Constant,token.EQL,tv.Value){siteOK=false;break}
     }else if id,identifier:=original.(*ast.Ident);identifier{
      // A direct checked variable sample must retain its original
      // actual symbol place, not merely a same-typed load span.
      variable,valid:=source.Info.Uses[id].(*types.Var)
      if !valid||variable==nil||producer.Op!=IRLoad||len(producer.Inputs)!=0||len(producer.Places)!=1||
       root==0||int(root)>=len(f.Values)||f.Values[root].ID!=root||producer.Type!=f.Values[root].Type{siteOK=false;break}
      want:=b.locals[f.Instance][variable]
      global:=variable.Pkg()!=nil&&variable.Parent()==variable.Pkg().Scope()
      ownerID:=f.Package
      if global{want=p.symbolIDs[variable];ownerID=p.packageIDs[variable.Pkg()]}
      placeID:=producer.Places[0]
      if want==0||int(want)>=len(p.Symbols)||ownerID==0||placeID==0||int(placeID)>=len(f.Places){siteOK=false;break}
      symbol:=p.Symbols[want]
      if symbol.ID!=want||symbol.Object!=variable||symbol.Kind!=IRSymbolVar||symbol.Package!=ownerID||
       symbol.External||symbol.Global!=global||symbol.Type!=producer.Type{siteOK=false;break}
      place:=f.Places[placeID]
      if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=want||place.Type!=producer.Type||
       place.Span!=p.SpanNode(id)||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{siteOK=false;break}
     }
     lastComplexRoot=rootPoint.row
     if useCounts[j]!=1||nonplain[j]{siteOK=false;break}
     siteBoxes=append(siteBoxes,v)
    }
    if siteOK&&len(siteBoxes)!=0{
     if out[f]==nil{out[f]=map[IRValueID]bool{}}
     for _,v:=range siteBoxes{out[f][v]=true}
    }
   }
  }
 }
 return out
}
