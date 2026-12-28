package compiler

// Source-only receipt for the bounded canonical ordinary strings.Builder
// case. The existing comparable Index source receipt remains unchanged.
// No import owner, runtime representation, unsafe lowering, or emitter
// chooses this receipt. It observes only actual checked source and IR.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIRBuilderSourceFacts struct{
 stock *types.Package
 named *types.Named
 pointer *types.Pointer
 write,stringMethod *types.Func
}
type typedIRBuilderSourceSite struct{
 block IRBlockID
 address,method,call int
 kind string
}
type typedIRBuilderSourceReceipt struct{
 source *typedIRStringIndexSource
 frame *IRFunction
 local *types.Var
 slot IRSymbolID
 entryBlock IRBlockID
 declare,zero,store int
 sites []typedIRBuilderSourceSite
}

// Rejoin independent selected source and the real imported object
// without retaining noncomparable reparsed AST/Info pointers in the
// existing Index transaction.
func typedIRBuilderCheckedType(pkg *types.Package)(*typedIRBuilderSourceFacts,error){
 fail:=func()(*typedIRBuilderSourceFacts,error){return nil,fmt.Errorf("different canonical strings.Builder declaration/method set")}
 if pkg==nil||pkg.Path()!="strings"||!pkg.Complete(){return fail()}
 obj,ok:=pkg.Scope().Lookup("Builder").(*types.TypeName)
 if !ok||obj==nil||obj.Pkg()!=pkg||obj.IsAlias(){return fail()}
 named,ok:=obj.Type().(*types.Named)
 if !ok||named.Obj()!=obj||typedIRParamLen(named.TypeParams())!=0{return fail()}
 pointer:=types.NewPointer(named)
 record,ok:=named.Underlying().(*types.Struct)
 if !ok||record.NumFields()!=2{return fail()}
 addr,buf:=record.Field(0),record.Field(1)
 if addr.Name()!="addr"||buf.Name()!="buf"||addr.Pkg()!=pkg||buf.Pkg()!=pkg||addr.Embedded()||buf.Embedded()||record.Tag(0)!=""||record.Tag(1)!=""||
  !types.Identical(addr.Type(),pointer)||!types.Identical(buf.Type(),types.NewSlice(types.Typ[types.Uint8])){return fail()}
 method:=func(name string,params,results []types.Type)*types.Func{
  sel:=types.NewMethodSet(pointer).Lookup(pkg,name)
  if sel==nil||len(sel.Index())!=1{return nil}
  fn,ok:=sel.Obj().(*types.Func)
  if !ok||fn==nil||fn.Pkg()!=pkg||fn.Origin()!=fn{return nil}
  sig,ok:=fn.Type().(*types.Signature)
  if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),pointer)||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
    !irStdSignature(typedIRSignatureWithoutReceiver(sig),false,params,results){return nil}
  return fn
 }
 write:=method("WriteString",[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()})
 stringMethod:=method("String",nil,[]types.Type{types.Typ[types.String]})
 if write==nil||stringMethod==nil{return fail()}
 return &typedIRBuilderSourceFacts{pkg,named,pointer,write,stringMethod},nil
}

func authenticateTypedIRBuilderSource(p *IRProgram,stock *types.Package)(*typedIRStringIndexSource,*typedIRBuilderSourceFacts,error){
 fail:=func(reason string)(*typedIRStringIndexSource,*typedIRBuilderSourceFacts,error){return nil,nil,fmt.Errorf("stock Builder source-only receipt: %s",reason)}
 // Existing exact inventory/startup source authentication alone is not
 // a provider grant. Reuse it without adding any startup edge or call.
 receipt,e:=authenticateTypedIRStringIndexSource(p,stock)
 if e!=nil{return nil,nil,e}
 actual,e:=typedIRBuilderCheckedType(stock);if e!=nil{return nil,nil,e}
 fs:=token.NewFileSet()
 files,selection,e:=typedIRMathPureSelected(p.StockProfile,"strings",typedIRStringIndexPins(),fs)
 if e!=nil||selection!=receipt.selections[1]{return fail("different independently selected strings source")}
 info:=typedIRMathPureInfo()
 conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(dep string)(*types.Package,error){
  if dep=="unsafe"{return types.Unsafe,nil}
  meta,ok:=p.StockProfile.packages[dep]
  if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=dep||meta.ForTest!=""||meta.Export==""{return nil,fmt.Errorf("missing exact Builder dependency export: %s",dep)}
  pkg,e:=p.Compiler.ext.Import(dep)
  if e!=nil||pkg==nil||pkg.Path()!=dep||!pkg.Complete()||p.packageIDs[pkg]!=0{return nil,fmt.Errorf("different exact Builder dependency export: %s",dep)}
  return pkg,nil
 })}
 checked,e:=conf.Check("strings",fs,files,info);if e!=nil{return fail(e.Error())}
 source,e:=typedIRBuilderCheckedType(checked);if e!=nil{return nil,nil,e}
 if len(info.InitOrder)!=1||len(info.InitOrder[0].Lhs)!=1||info.InitOrder[0].Lhs[0]!=checked.Scope().Lookup("asciiSpace")||
  !typedIRMathPureConstantInit(info,info.InitOrder[0].Rhs){return fail("different independently checked private strings initializer")}
 var write,stringDecl,copyCheck *ast.FuncDecl
 for _,file:=range files{for _,raw:=range file.Decls{
  fn,ok:=raw.(*ast.FuncDecl);if !ok||fn.Recv==nil{continue}
  obj,ok:=info.Defs[fn.Name].(*types.Func);if !ok||obj==nil{continue}
  sig,ok:=obj.Type().(*types.Signature);if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),source.pointer){continue}
  switch{
  case obj==source.write:if write!=nil{return fail("duplicate selected WriteString")};write=fn
  case obj==source.stringMethod:if stringDecl!=nil{return fail("duplicate selected String")};stringDecl=fn
  case fn.Name.Name=="copyCheck":if copyCheck!=nil{return fail("duplicate selected copy check")};copyCheck=fn
  }
 }}
 if write==nil||stringDecl==nil||copyCheck==nil||write.Body==nil||stringDecl.Body==nil||copyCheck.Body==nil||len(write.Body.List)!=3||len(stringDecl.Body.List)!=1||len(copyCheck.Body.List)!=1{return fail("different exact selected Builder bodies")}
 // The pinned write method checks self ownership, appends, then returns
 // len(s), nil. The String view uses exactly the pinned buf projection.
 // These bodies are authenticated source facts, never executed here.
 writeInfo:=source.write.Type().(*types.Signature)
 recv,arg:=writeInfo.Recv(),writeInfo.Params().At(0)
 self,ok:=write.Body.List[0].(*ast.ExprStmt);if !ok{return fail("different original copy guard")}
 guard,ok:=self.X.(*ast.CallExpr);if !ok||len(guard.Args)!=0{return fail("different original copy guard")}
 gs,ok:=guard.Fun.(*ast.SelectorExpr)
 if !ok{return fail("different checked copy guard selector")}
 gid,gok:=ast.Unparen(gs.X).(*ast.Ident)
 if !gok||info.Uses[gs.Sel]!=info.Defs[copyCheck.Name]||info.Uses[gid]!=recv{return fail("different checked copy guard receiver")}
 buf:=source.named.Underlying().(*types.Struct).Field(1)
 field:=func(x ast.Expr,owner *types.Var)bool{
  sel,ok:=ast.Unparen(x).(*ast.SelectorExpr);if !ok{return false}
  id,ok:=ast.Unparen(sel.X).(*ast.Ident)
  return ok&&info.Uses[id]==owner&&info.Uses[sel.Sel]==buf&&info.Selections[sel]!=nil&&info.Selections[sel].Obj()==buf
 }
 appendStmt,ok:=write.Body.List[1].(*ast.AssignStmt)
 if !ok||appendStmt.Tok!=token.ASSIGN||len(appendStmt.Lhs)!=1||len(appendStmt.Rhs)!=1||!field(appendStmt.Lhs[0],recv){return fail("different original builder append destination")}
 app,ok:=appendStmt.Rhs[0].(*ast.CallExpr)
 if !ok||len(app.Args)!=2||!app.Ellipsis.IsValid()||!field(app.Args[0],recv){return fail("different original builder append")}
 aid,aok:=app.Fun.(*ast.Ident);sid,sok:=app.Args[1].(*ast.Ident)
 if !aok||!sok||info.Uses[aid]!=types.Universe.Lookup("append")||info.Uses[sid]!=arg{return fail("different checked append/source argument")}
 ret,ok:=write.Body.List[2].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=2{return fail("different original WriteString return")}
 length,ok:=ret.Results[0].(*ast.CallExpr);nilID,nok:=ret.Results[1].(*ast.Ident)
 if !ok||!nok||len(length.Args)!=1||info.Uses[nilID]!=types.Universe.Lookup("nil"){return fail("different WriteString return operands")}
 lid,lok:=length.Fun.(*ast.Ident);rid,rok:=length.Args[0].(*ast.Ident)
 if !lok||!rok||info.Uses[lid]!=types.Universe.Lookup("len")||info.Uses[rid]!=arg{return fail("different checked WriteString length")}
 viewRet,ok:=stringDecl.Body.List[0].(*ast.ReturnStmt);if !ok||len(viewRet.Results)!=1{return fail("different String view source")}
 view,ok:=viewRet.Results[0].(*ast.CallExpr);if !ok||len(view.Args)!=2{return fail("different String view source call")}
 vs,vok:=view.Fun.(*ast.SelectorExpr);data,dok:=view.Args[0].(*ast.CallExpr);n,nnok:=view.Args[1].(*ast.CallExpr)
 if !vok||!dok||!nnok||len(data.Args)!=1||len(n.Args)!=1||info.Uses[vs.Sel]!=types.Unsafe.Scope().Lookup("String"){return fail("different checked String view operators")}
 ds,dsok:=data.Fun.(*ast.SelectorExpr);ln,lnok:=n.Fun.(*ast.Ident)
 stringRecv:=source.stringMethod.Type().(*types.Signature).Recv()
 if !dsok||!lnok||info.Uses[ds.Sel]!=types.Unsafe.Scope().Lookup("SliceData")||info.Uses[ln]!=types.Universe.Lookup("len")||
  !field(data.Args[0],stringRecv)||!field(n.Args[0],stringRecv){return fail("different exact checked String buf view")}
 return receipt,actual,nil
}

func prepareTypedIRBuilderSourceReceipt(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(*typedIRBuilderSourceReceipt,error){
 fail:=func(reason string)(*typedIRBuilderSourceReceipt,error){return nil,fmt.Errorf("stock Builder checked source-only frame: %s",reason)}
 if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||f==nil||p.Function(f.Symbol)!=f||
  !typedIRChannelOrdinaryOwnership(p)||f.Instance==0||f.Closure!=0||f.InitOwner||f.Receiver!=0||f.Decl==nil||f.Body==nil||len(f.Blocks)>65||len(f.Values)>1025||len(f.Places)>513||verifyTypedIR(p)!=nil{return fail("different bounded verified ordinary source frame")}
 b:=q.familyBindings;source,_,roots:=typedIRMethodSiteSourceRoots(b,f)
 if source==nil||len(roots)!=1||roots[0]!=f.Body{return fail("different checked source owner")}
 var stock *types.Package
 for _,d:=range source.Type.Imports(){if d.Path()=="strings"{if stock!=nil{return fail("duplicate canonical import")};stock=d}}
 checked,typesFact,e:=authenticateTypedIRBuilderSource(p,stock);if e!=nil{return nil,e}
 info:=source.Info
 var spec *ast.ValueSpec
 var obj *types.Var
 for _,stmt:=range f.Body.List{
  d,ok:=stmt.(*ast.DeclStmt);if !ok{continue};g,ok:=d.Decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
  for _,raw:=range g.Specs{v,ok:=raw.(*ast.ValueSpec);if !ok{continue}
   for _,id:=range v.Names{who,ok:=info.Defs[id].(*types.Var);if !ok||who==nil||!types.Identical(who.Type(),typesFact.named){continue}
    if spec!=nil||len(v.Names)!=1||v.Type==nil||len(v.Values)!=0||!types.Identical(info.TypeOf(v.Type),typesFact.named){return fail("only one actual zero local Builder")};spec,obj=v,who
   }
  }
 }
 if spec==nil||obj==nil||obj.Parent()==nil||obj.Parent()==source.Type.Scope(){return fail("missing actual zero local Builder")}
 slot:=b.locals[f.Instance][obj]
 if slot==0||int(slot)>=len(p.Symbols){return fail("missing actual canonical Builder instance slot")}
 sym:=p.Symbols[slot]
 if sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Global||sym.External||!types.Identical(typedIRMethodSiteType(p,sym.Type),typesFact.named){return fail("different canonical Builder instance slot")}
 count:=0
 for _,id:=range f.Locals{if id==0||int(id)>=len(p.Symbols){return fail("different ordinary local roster")};if p.Symbols[id].Object==obj{if id!=slot{return fail("different copied Builder symbol")};count++}}
 if count!=1{return fail("different unique owned local Builder")}
 for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range group{
  if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object==obj{return fail("Builder not exclusively local")}
 }}
 parents:=parentNodes(f.Body)
 type siteSource struct{call *ast.CallExpr;selector *ast.SelectorExpr;id *ast.Ident;method *types.Func}
 sites:=map[IRSpan]siteSource{}
 allowedUses:=map[*ast.Ident]bool{}
 for id,value:=range info.Uses{
  if value!=obj{continue}
  sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.X!=id{return fail("Builder copy, escape, or nonreceiver source use")}
  call,ok:=parents[sel].(*ast.CallExpr);if !ok||call.Fun!=sel||call.Ellipsis.IsValid(){return fail("Builder not an immediate direct source method")}
  selection:=info.Selections[sel];if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||!types.Identical(selection.Recv(),typesFact.named)||!info.Types[id].Addressable(){return fail("different checked local receiver selection")}
  method,ok:=selection.Obj().(*types.Func);if !ok||info.Uses[sel.Sel]!=method{return fail("different checked method identity")}
  switch method{
  case typesFact.write:
   statement,ok:=parents[call].(*ast.ExprStmt)
   if !ok||statement.X!=call||len(call.Args)!=1||info.TypeOf(call.Args[0])==nil||!types.AssignableTo(info.TypeOf(call.Args[0]),types.Typ[types.String]){return fail("only discarded direct WriteString with checked string argument")}
  case typesFact.stringMethod:
   if len(call.Args)!=0{return fail("different checked String arity")}
  default:return fail("unproved canonical Builder method")
  }
  span:=p.SpanNode(sel)
  if sites[span].call!=nil||len(sites)>=16{return fail("different bounded distinct Builder source sites")}
  sites[span]=siteSource{call,sel,id,method};allowedUses[sel.Sel]=true
 }
 if len(sites)==0{return fail("missing direct source Builder methods")}
 // Complete actual strings-source use census. A type name or other
 // method in another source frame may not borrow this local receipt.
 switch x:=spec.Type.(type){case *ast.SelectorExpr:allowedUses[x.Sel]=true;case *ast.Ident:allowedUses[x]=true;default:return fail("different direct checked Builder type source")}
 for id,value:=range info.Uses{if value!=nil&&value.Pkg()==stock&&!allowedUses[id]{return fail("unproved other strings source use")}}
 type point struct{block IRBlockID;row int;op IRInstr}
 defs:=map[IRValueID]point{};uses:=map[IRValueID]int{}
 declaration,zero,store:=point{},point{},point{}
 addresses:=map[IRValueID]point{};methods:=map[IRValueID]point{};calls:=map[IRValueID]point{}
 ownedPlaces:=map[IRPlaceID]bool{}
 sourceSpan:=p.SpanNode(spec)
 for _,pl:=range f.Places[1:]{
  if pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols)&&p.Symbols[pl.Symbol].Object==obj&&pl.Symbol!=slot{return fail("different copied Builder place slot")}
  if pl.Symbol==slot{
  if pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail("different actual whole Builder place")}
  ownedPlaces[pl.ID]=true
 }}
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   pos:=point{block.ID,j,op}
   for _,v:=range op.Results{if v==0||int(v)>=len(f.Values)||defs[v].block!=0{return fail("different unique ordinary SSA producer")};defs[v]=pos}
   for _,v:=range op.Inputs{uses[v]++};if op.Callee!=0{uses[op.Callee]++}
   for _,s:=range op.SelectCases{if s.Channel!=0{uses[s.Channel]++};if s.Send!=0{uses[s.Send]++}}
   if op.Symbol==slot{
    if op.Op!=IRDeclare||op.Span!=sourceSpan||declaration.block!=0||op.Type!=sym.Type||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=0{return fail("different exact Builder local declaration")};declaration=pos
   }
   for _,id:=range op.Places{if ownedPlaces[id]{
    if len(op.Places)!=1{return fail("unproved Builder multi-place operation")}
    switch op.Op{
    case IRStore:
     if store.block!=0||op.Span!=sourceSpan||len(op.Inputs)!=1||len(op.Results)!=0{return fail("unproved Builder store/copy")};store=pos
    case IRAddress:
     if len(op.Results)!=1||len(op.Inputs)!=0||!types.Identical(typedIRMethodSiteValueType(p,f,op.Results[0]),typesFact.pointer){return fail("different actual Builder receiver address")};addresses[op.Results[0]]=pos
    default:return fail("unproved Builder load/address escape or storage effect")
    }
   }}
   if op.Op==IRMethodRef&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols){
    method:=p.Symbols[op.Symbol].Object
    if method==typesFact.write||method==typesFact.stringMethod{
     if len(op.Results)!=1||len(op.Inputs)!=1{return fail("different actual sampled Builder method")};methods[op.Results[0]]=pos
    }
   }
   if op.Op==IRCall&&op.Callee!=0{if calls[op.Callee].block!=0{return fail("duplicate physical callable use")};calls[op.Callee]=pos}
  }
  for _,v:=range block.Term.Inputs{uses[v]++}
 }
 for _,pl:=range f.Places[1:]{
  if pl.Base!=0{uses[pl.Base]++};if pl.Index!=0{uses[pl.Index]++}
  if ownedPlaces[pl.Parent]{return fail("unproved derived Builder place")}
 }
 if declaration.block!=f.Entry||store.block!=declaration.block||store.row!=declaration.row+2||len(store.op.Inputs)!=1{return fail("different exact Builder zero-local declaration chronology")}
 zero=defs[store.op.Inputs[0]]
 if zero.block!=declaration.block||zero.row!=declaration.row+1||zero.op.Op!=IRZero||zero.op.Type!=sym.Type||zero.op.Span!=sourceSpan||len(zero.op.Results)!=1||len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||uses[zero.op.Results[0]]!=1{return fail("different exact Builder zero initialization")}
 if len(addresses)!=len(sites)||len(methods)!=len(sites){return fail("different source/physical Builder address/method count")}
 usedSites:=map[IRSpan]bool{};usedAddress:=map[IRValueID]bool{}
 out:=&typedIRBuilderSourceReceipt{source:checked,frame:f,local:obj,slot:slot,entryBlock:f.Entry,declare:declaration.row,zero:zero.row,store:store.row}
 for v,method:=range methods{
  original,ok:=sites[method.op.Span];if !ok||usedSites[method.op.Span]||uses[v]!=1{return fail("different unique source Builder method/call")}
  receipt,e:=b.checkedBoundMethodSite(f,method.op)
  if e!=nil||receipt==nil||receipt.selector!=original.selector||receipt.ref.Origin!=original.method||receipt.instructionIndex!=method.row||receipt.block!=method.block||
    method.op.Receiver!=IRReceiverPointer||len(method.op.FieldPath)!=0||len(method.op.Inputs)!=1{return fail("different actual checked Builder method formation")}
  addressID:=method.op.Inputs[0];address,ok:=addresses[addressID]
  call,ok2:=calls[v]
  if !ok||!ok2||usedAddress[addressID]||uses[addressID]!=1||address.block!=method.block||address.row>=method.row||call.block!=method.block||call.row<=method.row||
   address.op.Span!=method.op.Span||len(address.op.Places)!=1||f.Places[address.op.Places[0]].Span!=p.SpanNode(original.id)||
   !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{declaration.block,store.row},typedIRStaticCallablePosition{address.block,address.row})||
   call.op.Span!=p.SpanNode(original.call)||call.op.Callee!=v||call.op.Symbol!=0||call.op.Instance!=0||call.op.Receiver!=IRReceiverNone||len(call.op.Places)!=0||
   !types.Identical(typedIRMethodSiteType(p,call.op.Type),receipt.ref.Signature){return fail("different exact sampled Builder receiver/call")}
  kind:="String"
  if original.method==typesFact.write{
   kind="WriteString"
   if len(call.op.Inputs)!=1||len(call.op.Results)!=0||!types.Identical(typedIRMethodSiteValueType(p,f,call.op.Inputs[0]),types.Typ[types.String]){return fail("different actual discarded WriteString ABI")}
  }else if len(call.op.Inputs)!=0||len(call.op.Results)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,call.op.Results[0]),types.Typ[types.String]){return fail("different actual String return ABI")}
  usedSites[method.op.Span]=true;usedAddress[addressID]=true
  out.sites=append(out.sites,typedIRBuilderSourceSite{method.block,address.row,method.row,call.row,kind})
 }
 for _,v:=range f.Values[1:]{typ:=typedIRMethodSiteType(p,v.Type)
  if typ==nil||types.Identical(typ,typesFact.named)&&v.ID!=zero.op.Results[0]||types.Identical(typ,typesFact.pointer)&&!usedAddress[v.ID]{return fail("unproved additional Builder value or pointer")}
 }
 sort.Slice(out.sites,func(i,j int)bool{a,b:=out.sites[i],out.sites[j];return a.block<b.block||a.block==b.block&&a.method<b.method})
 return out,nil
}
