package compiler

// A relative startup edge, not a native strconv operation. The selected
// ordinary flag command already requires the canonical fmt -> strconv
// dependency before an earlier local package, and has an independent
// active ParseUint owner in its entry. A single directly imported but
// unentered ParseUint wrapper must not introduce a second stock action.
// Do not change standardUses, NumError owners, or any other profile.
import (
 "bytes"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
)

type typedIRFlagRedundantFile struct{
 id IRFileID
 file *ast.File
 digest string
}
type typedIRFlagRedundantStrconv struct{
 edge typedIRFlagBoundaryEdge
 console,active *types.Package
 dormant *types.Func
 decl *ast.FuncDecl
 call *ast.CallExpr
 files []typedIRFlagRedundantFile
 fmtInventory *typedIRStockInventoryReceipt
 number *typedIRNumErrorOwner
 numberBox *typedIRInterfaceBox
 numberDynamic *typedIRDynamicType
 entry *IRFunction
 activeCall *ast.CallExpr
 activeBlock IRBlockID
 activeIndex int
 activeInstruction IRInstr
 formatFrame *IRFunction
 formatCall *ast.CallExpr
 formatBlock IRBlockID
 formatIndex int
 formatInstruction IRInstr
 formatPieces []typedIRFmtPiece
 closureCount int
}

func(r *typedIRFlagRedundantStrconv) same(now *typedIRFlagRedundantStrconv)bool{
 if r==nil||now==nil{return r==now}
 return r.edge==now.edge&&r.console==now.console&&r.active==now.active&&r.dormant==now.dormant&&
  r.decl==now.decl&&r.call==now.call&&reflect.DeepEqual(r.files,now.files)&&
  r.fmtInventory.same(now.fmtInventory)&&r.number==now.number&&r.numberBox==now.numberBox&&r.numberDynamic==now.numberDynamic&&r.entry==now.entry&&
  r.activeCall==now.activeCall&&r.activeBlock==now.activeBlock&&r.activeIndex==now.activeIndex&&
  reflect.DeepEqual(r.activeInstruction,now.activeInstruction)&&r.formatFrame==now.formatFrame&&
  r.formatCall==now.formatCall&&r.formatBlock==now.formatBlock&&r.formatIndex==now.formatIndex&&
  reflect.DeepEqual(r.formatInstruction,now.formatInstruction)&&reflect.DeepEqual(r.formatPieces,now.formatPieces)&&r.closureCount==now.closureCount
}

// Full checked type contact for the earlier local package's admitted IR;
// the active entry's independently owned NumError metadata is not a
// demand from the dormant local source. Visit underlying/argument types
// without interning new objects or demanding a method set.
func typedIRFlagRedundantTypeContact(t types.Type,stock *types.Package,seen map[types.Type]bool)bool{
 if typedIRImportOnlyAbsent(t)||seen[t]{return false};seen[t]=true
 here:=func(o types.Object)bool{return o!=nil&&o.Pkg()!=nil&&o.Pkg().Path()==stock.Path()}
 check:=func(x types.Type)bool{return typedIRFlagRedundantTypeContact(x,stock,seen)}
 args:=func(a *types.TypeList)bool{if a!=nil{for j:=0;j<a.Len();j++{if check(a.At(j)){return true}}};return false}
 switch x:=t.(type){
 case *types.Basic:return false
 case *types.Named:return here(x.Obj())||here(x.Origin().Obj())||args(x.TypeArgs())||check(x.Underlying())
 case *types.Alias:return here(x.Obj())||here(x.Origin().Obj())||args(x.TypeArgs())||check(x.Rhs())
 case *types.Pointer:return check(x.Elem())
 case *types.Array:return check(x.Elem())
 case *types.Slice:return check(x.Elem())
 case *types.Chan:return check(x.Elem())
 case *types.Map:return check(x.Key())||check(x.Elem())
 case *types.Tuple:
  for j:=0;j<x.Len();j++{v:=x.At(j);if here(v)||check(v.Type()){return true}}
 case *types.Struct:
  for j:=0;j<x.NumFields();j++{v:=x.Field(j);if here(v)||check(v.Type()){return true}}
 case *types.Signature:
  if x.Recv()!=nil&&(here(x.Recv())||check(x.Recv().Type())){return true}
  return typedIRParamLen(x.TypeParams())!=0||typedIRParamLen(x.RecvTypeParams())!=0||check(x.Params())||check(x.Results())
 case *types.Interface:
  x.Complete()
  for j:=0;j<x.NumMethods();j++{m:=x.Method(j);if here(m)||check(m.Type()){return true}}
  for j:=0;j<x.NumEmbeddeds();j++{if check(x.EmbeddedType(j)){return true}}
 default:return true
 }
 return false
}

// Keep the existing flag boundary's complete stock/local order and
// canonical selected import graph. The only newly accepted missing
// ownership is one earlier, two-import local package, no local state
// or closures, with one source-only direct scalar ParseUint wrapper.
func typedIRFlagRedundantDirectSource(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,src *Package,i IRInstr,stock *types.Package,fn *types.Func)*ast.CallExpr{
 if f==nil||f.Body==nil||src==nil||src.Info==nil||fn==nil{return nil}
 var candidate *ast.CallExpr
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  call,ok:=n.(*ast.CallExpr);if !ok||p.SpanNode(call)!=i.Span{return true}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||src.Info.Uses[sel.Sel]!=fn||src.Info.Selections[sel]!=nil{return true}
  id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return true}
  pn,ok:=src.Info.Uses[id].(*types.PkgName)
  ref,refOK:=b.Graph.Resolve(f.Instance,sel)
  if ok&&pn.Pkg()==src.Type&&pn.Imported()==stock&&refOK&&ref.Kind==typedIRDirectFunction&&ref.Origin==fn&&ref.Instance==i.Instance{
   candidate=call;count++
  }
  return true
 })
 if count!=1{return nil}
 return candidate
}

func prepareTypedIRFlagRedundantStrconv(r *typedIRFlagStartupBoundary,s *preparedTypedIRStock,edge typedIRFlagBoundaryEdge)(*typedIRFlagRedundantStrconv,error){
 fail:=func(detail string)(*typedIRFlagRedundantStrconv,error){return nil,fmt.Errorf("unproved redundant ordinary flag strconv baseline: %s",detail)}
 if r==nil||s==nil||r.nomination==nil||r.b==nil||r.p==nil||s.program!=r.p||s.bindings!=r.b||
  !s.matches(r.p,s.owner)||s.flagBool==nil||s.flagBool.boundary!=r||s.flagBool.plan!=r.nomination||
  !typedIRFlagBoolProfile(r.p,r.b)||len(r.order)!=2||len(r.prior)!=1||edge.id!=r.prior[0]||
  edge.source==nil||edge.dep==nil||edge.dep.Path()!="strconv"{return fail("same bounded ordinary flag transaction")}
 p,b,q:=r.p,r.b,s.owner
 g:=b.Graph
 if g.expanded!=len(g.instances)||len(g.order)!=2||g.order[0]!=p.SourcePackage(edge.id)||
  g.order[1]!=p.SourcePackage(r.owner)||len(p.Packages)!=3||r.order[0]!=edge.id||r.order[1]!=r.owner{
  return fail("complete earlier-to-entry source order and expanded graph")
 }
 src,entry:=p.SourcePackage(edge.id),r.nomination.entry
 if src==nil||src.Type!=edge.source||src.Info==nil||entry==nil||entry.Package!=r.owner||
  p.SourcePackage(entry.Package)!=r.nomination.registration.source||p.packageIDs[src.Type]!=edge.id{
  return fail("actual local source owners")
 }
 active:=p.SourcePackage(entry.Package)
 if active==nil||active.Info==nil||active.Type==nil||active.Type==src.Type{return fail("actual active entry")}
 stock,err:=typedIRFlagBoundaryCanonicalStock(p,"strconv")
 if err!=nil||stock!=edge.dep{return fail("canonical selected strconv export")}
 console,err:=typedIRFlagBoundaryCanonicalStock(p,"fmt")
 if err!=nil||console!=r.nomination.console{return fail("canonical selected fmt export")}
 importOnce:=func(a,d *types.Package)bool{
  n:=0;for _,x:=range a.Imports(){if x==d{n++}else if x==nil||x.Path()==d.Path(){return false}}
  return n==1
 }
 if len(src.Type.Imports())!=2||!importOnce(src.Type,console)||!importOnce(src.Type,stock)||
  !importOnce(active.Type,src.Type)||!importOnce(active.Type,stock)||
  !typedIRStockInventorySameSet(src.Imports,[]string{"fmt","strconv"})||q.standardUses[src.Type][stock]||
  !q.standardUses[src.Type][console]||!q.ownsStandardImport(src.Type,console)||
  !q.standardUses[active.Type][stock]||!q.ownsStandardImport(active.Type,stock){
  return fail("same earlier independently owned fmt and active entry ParseUint edges")
 }
 o:=q.nativeNumError
 if o==nil||o.stockTxn!=s||o.stock!=stock||o.source==nil||o.box==nil||
  len(o.owners)!=1||!o.owners[active.Type]||o.owners[src.Type]||o.unitItoa!=nil||len(o.factoryMethods)!=0||
  o.parse==nil||stock.Scope().Lookup("ParseUint")!=o.parse||o.revalidatePrepared(s)!=nil{
  return fail("independent existing active NumError owner")
 }
 // The active ParseUint result remains the exact existing canonical
 // NumError/error-interface box; do not accept a changed planner box
 // merely because an earlier source has no runtime stock operation.
 if o.ptr==nil||o.record==nil||o.record.Obj()!=stock.Scope().Lookup("NumError")||
  !types.Identical(o.ptr.Elem(),o.record)||o.pointerID==0||int(o.pointerID)>=len(p.Types)||
  p.Types[o.pointerID].ID!=o.pointerID||p.Types[o.pointerID].Kind!=IRTypePointer||
  !types.Identical(p.Types[o.pointerID].Go,o.ptr)||o.errorKey==0||int(o.errorKey)>len(q.methods)||
  o.box.Nil||o.box.ReuseDynamic||!types.Identical(o.box.Source,o.ptr)||
  !types.Identical(o.box.Target,types.Universe.Lookup("error").Type())||
  len(o.box.Required)!=1||o.box.Required[0]!=o.errorKey||o.box.Dynamic==nil||
  o.box.Dynamic.ID!=o.pointerID||!types.Identical(o.box.Dynamic.Go,o.ptr)||!o.box.Dynamic.Comparable||!q.boxed[o.pointerID]{
  return fail("different actual active NumError box")
 }
 dynamicCount:=0
 for _,d:=range q.dynamic{
  if d==nil{return fail("missing actual active dynamic metadata")}
  if d.ID==o.pointerID||types.Identical(d.Go,o.ptr){
   if d!=o.box.Dynamic||d.ID!=o.pointerID||!types.Identical(d.Go,o.ptr){return fail("different actual canonical NumError dynamic row")}
   dynamicCount++
  }
 }
 if dynamicCount!=1{return fail("missing unique actual canonical NumError dynamic row")}
 // Authenticate every selected fmt source and the actual checked fmt
 // import, not merely a path in an export's exposed signature graph.
 spec,ok:=typedIRErrorWrappingInventory("fmt")
 if !ok{return fail("actual stock fmt inventory spec")}
 inv,err:=authenticateTypedIRStockInventory(p.StockProfile,spec)
 if err!=nil{return nil,err}
 fs,files,err:=typedIRPrivateInitParseSelected(p.StockProfile,spec,inv)
 if err!=nil{return nil,err}
 config:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
 checked,err:=config.Check("fmt",fs,files,nil)
 if err!=nil{return nil,err}
 if checked==nil||checked==console||!checked.Complete()||!importOnce(checked,stock)||
  !typedIRProcessExitContainsOnce(p.StockProfile.packages["fmt"].Imports,"strconv"){
  return fail("actual checked selected fmt -> strconv dependency")
 }
 imports:=[]string{}
 for _,d:=range checked.Imports(){if d==nil{return fail("checked fmt import")};imports=append(imports,d.Path())}
 if !typedIRStockInventorySameSet(imports,p.StockProfile.packages["fmt"].Imports){return fail("complete checked fmt imports")}
 before,err:=typedIRFlagBoundaryStockClosure(p,[]string{"fmt","strconv"});if err!=nil{return nil,err}
 after,err:=typedIRFlagBoundaryStockClosure(p,[]string{"fmt"});if err!=nil{return nil,err}
 if !after["strconv"]||!reflect.DeepEqual(before,after){return fail("same earlier transitive startup relation")}
 result:=&typedIRFlagRedundantStrconv{edge:edge,console:console,active:active.Type,fmtInventory:inv,number:o,numberBox:o.box,numberDynamic:o.box.Dynamic,entry:entry,activeIndex:-1,formatIndex:-1,closureCount:len(before)}
 if len(p.Packages[edge.id].Globals)!=0||len(src.Info.InitOrder)!=0||g.initOwners[src.Type]!=0{
  return fail("earlier source state or initializer")
 }
 // Complete two-package physical source inventory, and exactly one
 // ordinary qualified import and one direct source ParseUint selector in
 // the earlier package. No earlier lexical variable or type declaration.
 var qual *types.PkgName
 var qualUse,memberUse *ast.Ident
 localDecls:=0
 for _,row:=range p.Packages[1:]{
  sp:=row.Source
  if sp==nil||sp.Type==nil||sp.Info==nil||len(row.Files)!=len(sp.Files){return fail("complete local selected source files")}
  remaining:=map[*ast.File]bool{}
  for _,f:=range sp.Files{if f==nil||remaining[f]{return fail("local file census")};remaining[f]=true}
  for _,fid:=range row.Files{
   if fid==0||int(fid)>=len(p.Files){return fail("local physical file ID")}
   f:=p.Files[fid]
   if f.ID!=fid||f.Package!=row.ID||f.AST==nil||!remaining[f.AST]||p.fileIDs[f.AST]!=fid||
    f.Source==nil||!filepath.IsAbs(f.Physical){return fail("same local physical source file")}
   delete(remaining,f.AST)
   path,e:=filepath.EvalSymlinks(f.Physical);st,se:=os.Lstat(f.Physical)
   raw,re:=os.ReadFile(f.Physical)
   if e!=nil||path!=f.Physical||se!=nil||!st.Mode().IsRegular()||re!=nil||!bytes.Equal(raw,f.Source)||
     p.Compiler.fs.File(f.AST.Pos())==nil||p.Compiler.fs.File(f.AST.Pos()).Size()!=len(raw){return fail("physical local checked source bytes")}
   result.files=append(result.files,typedIRFlagRedundantFile{fid,f.AST,externalSHA(raw)})
   if sp!=src{continue}
   for _,im:=range f.AST.Imports{
    pn:=src.Info.PkgNameOf(im);if pn==nil||pn.Pkg()!=src.Type||pn.Imported()==nil{return fail("actual earlier import object")}
    if pn.Imported().Path()!="strconv"{continue}
    if qual!=nil||pn.Imported()!=stock||pn.Name()=="_"||pn.Name()=="."{return fail("unique ordinary strconv qualifier")}
    qual=pn
   }
   for _,d:=range f.AST.Decls{
    if gen,ok:=d.(*ast.GenDecl);ok{
     if gen.Tok!=token.IMPORT{return fail("earlier package declaration other than import/function")}
     continue
    }
    fn,ok:=d.(*ast.FuncDecl)
    if !ok||fn.Recv!=nil||fn.Body==nil||fn.Name.Name=="init"||fn.Type.TypeParams!=nil{return fail("earlier receiverless declarations only")}
    localDecls++
    // Select the only function which actually references canonical
    // strconv. Its entire sole return is the direct stock call.
    count:=0
    ast.Inspect(fn.Body,func(n ast.Node)bool{
     id,ok:=n.(*ast.Ident);if !ok{return true}
     ob:=src.Info.Uses[id]
     if ob!=nil&&ob.Pkg()!=nil&&ob.Pkg().Path()=="strconv"{count++}
     return true
    })
    if count==0{continue}
    if count!=1||result.dormant!=nil||len(fn.Body.List)!=1{return fail("single dormant direct wrapper")}
    ret,ok:=fn.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("direct returned tuple")}
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);if !ok||len(call.Args)!=3||call.Ellipsis.IsValid(){return fail("direct returned ParseUint call")}
    selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||src.Info.Selections[selector]!=nil||src.Info.Uses[selector.Sel]!=o.parse{return fail("canonical dormant ParseUint selector")}
    qualUse,ok=ast.Unparen(selector.X).(*ast.Ident);if !ok||src.Info.Uses[qualUse]!=qual{return fail("same actual qualifier")}
    memberUse=selector.Sel
    obj,ok:=src.Info.Defs[fn.Name].(*types.Func)
    if !ok||obj.Pkg()!=src.Type||obj.Origin()!=obj||obj.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(obj.Name())!=obj{return fail("actual dormant declaration identity")}
    sig,_:=obj.Type().(*types.Signature)
    if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.Uint64],types.Universe.Lookup("error").Type()})||
     typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail("dormant scalar signature")}
    arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident);if !ok||src.Info.Uses[arg]!=sig.Params().At(0){return fail("actual dormant independent parameter")}
    for _,a:=range call.Args[1:]{
     tv:=src.Info.Types[ast.Unparen(a)]
     if tv.Value==nil||tv.Value.Kind()!=constant.Int||tv.Type==nil||!types.AssignableTo(tv.Type,types.Typ[types.Int]){return fail("dormant scalar constant arguments")}
    }
    result.dormant,result.decl,result.call=obj,fn,call
   }
  }
  if len(remaining)!=0{return fail("missing local source file")}
 }
 if qual==nil||memberUse==nil||qualUse==nil||result.dormant==nil||localDecls<2{return fail("actual dormant source roster")}
 if d,ok:=g.decls[result.dormant];!ok||d.p!=src||d.decl!=result.decl||len(g.byOrigin[result.dormant])!=0||
  p.symbolIDs[result.dormant]!=0{return fail("dormant source not excluded from actual demand graph")}
 // Include all checked original lexical uses, even unentered bodies.
 for _,row:=range p.Packages[1:]{
  sp:=row.Source
  for id,obj:=range sp.Info.Uses{
   if obj==result.dormant{return fail("additional local dormant callable observation")}
   if sp!=src||obj==nil{continue}
   if pn,ok:=obj.(*types.PkgName);ok&&pn.Imported()!=nil&&pn.Imported().Path()=="strconv"{
    if pn!=qual||id!=qualUse{return fail("additional earlier strconv qualifier observation")}
   }
   if obj.Pkg()!=nil&&obj.Pkg().Path()=="strconv"&&(obj!=o.parse||id!=memberUse){
    return fail("additional earlier strconv member observation")
   }
  }
 }
 checkType:=func(t types.Type)bool{return typedIRFlagRedundantTypeContact(t,stock,map[types.Type]bool{})}
 checkObject:=func(obj types.Object)bool{
  if typedIRImportOnlyAbsent(obj){return false}
  if obj==result.dormant||obj.Pkg()!=nil&&obj.Pkg().Path()=="strconv"{return true}
  if pn,ok:=obj.(*types.PkgName);ok{return pn.Imported()!=nil&&pn.Imported().Path()=="strconv"}
  return checkType(obj.Type())
 }
 for _,inst:=range g.Instances(){
  if inst==nil||inst.Origin==result.dormant||inst.Decl==result.decl{return fail("actual dormant instance demand")}
  if inst.Package!=src{continue}
  if inst.External||inst.InitOwner||len(inst.Args)!=0||inst.Signature==nil||checkType(inst.Signature){return fail("earlier local callable type demand")}
 }
 for _,cl:=range g.Closures(){
  if cl==nil||cl.Package==src||cl.LexicalOwner==result.decl{return fail("earlier local callback/capture demand")}
 }
 for id,refs:=range g.refs{
  inst:=g.Instance(id);if inst==nil{return fail("actual callable reference owner")}
  for _,ref:=range refs{
   if ref.Origin==result.dormant{return fail("retained dormant callable reference")}
   if inst.Package==src&&(ref.Kind!=typedIRDirectFunction||checkObject(ref.Origin)||
    checkType(ref.Signature)||checkType(ref.ReceiverType)||checkType(ref.DeclaredReceiver)||ref.Selection!=nil||ref.Closure!=0){
    return fail("earlier local callable reference demand")
   }
  }
 }
 for _,symbol:=range p.Symbols[1:]{
  if symbol.Object==result.dormant||symbol.Package==edge.id&&checkObject(symbol.Object){return fail("earlier local symbol demand")}
 }
 typeID:=func(id IRTypeID)bool{
  return id!=0&&(int(id)>=len(p.Types)||p.Types[id].Go==nil||checkType(p.Types[id].Go))
 }
 symbolID:=func(id IRSymbolID)bool{
  return id!=0&&(int(id)>=len(p.Symbols)||checkObject(p.Symbols[id].Object)||typeID(p.Symbols[id].Type))
 }
 for _,f:=range p.Functions{
  if f==nil||f.Decl==result.decl{return fail("actual dormant IR function")}
  if f.Package==edge.id{
   if f.InitOwner||f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||typeID(f.Signature)||symbolID(f.Symbol){
    return fail("earlier local physical callable frame")
   }
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{if symbolID(id){return fail("earlier local physical slot")}}}
   for _,v:=range f.Values[1:]{if typeID(v.Type){return fail("earlier local physical value type")}}
   for _,pl:=range f.Places[1:]{if symbolID(pl.Symbol)||typeID(pl.Type){return fail("earlier local physical place")}}
  }
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol!=0&&int(i.Symbol)>=len(p.Symbols){return fail("invalid physical object")}
   if i.Symbol!=0&&p.Symbols[i.Symbol].Object==result.dormant{return fail("retained dormant IR symbol")}
   if f.Package==edge.id{
    if symbolID(i.Symbol)||typeID(i.Type)||typeID(i.DeclaringReceiver)||i.Callee!=0||i.Closure!=0||len(i.SelectCases)!=0||i.SelectDefault{
     return fail("earlier local physical callable/type use")
    }
    if i.Instance!=0{
     inst:=g.Instance(i.Instance);if inst==nil||checkObject(inst.Origin)||checkType(inst.Signature){return fail("earlier local actual external instance demand")}
    }
   }
   if f.Package==edge.id&&i.Symbol!=0{
    obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
    if ok&&obj.Pkg()==console{
     if obj!=console.Scope().Lookup("Sprintf")||i.Op!=IRCall||len(i.Inputs)!=2||len(i.Results)!=1||result.formatIndex>=0||
      s.checkExternalInstance(i)!=nil{return fail("one existing direct earlier fmt.Sprintf operation")}
     key:=typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
     pieces,ok:=q.fmtPieces[key]
     candidate:=typedIRFlagRedundantDirectSource(p,b,f,src,i,console,obj)
     if !ok||len(pieces)==0||candidate==nil{return fail("actual existing checked earlier fmt operation source/plan")}
     result.formatFrame,result.formatCall,result.formatBlock,result.formatIndex=f,candidate,block.ID,j
     result.formatInstruction=typedIRRecoverCopiedInstruction(i)
     result.formatPieces=append([]typedIRFmtPiece(nil),pieces...)
    }
   }
   if i.Symbol==0||p.Symbols[i.Symbol].Object!=o.parse{continue}
   if f!=entry||result.activeIndex>=0||o.checkCall(f,i)!=nil||s.checkExternalInstance(i)!=nil{
    return fail("one independently admitted active entry ParseUint call")
   }
   candidate:=typedIRFlagRedundantDirectSource(p,b,f,active,i,stock,o.parse)
   if candidate==nil{return fail("actual active checked call source and result tuple")}
   result.activeCall,result.activeBlock,result.activeIndex,result.activeInstruction=candidate,block.ID,j,typedIRRecoverCopiedInstruction(i)
  }}
 }
 if result.activeIndex<0||result.formatIndex<0{return fail("missing independently live entry ParseUint or earlier fmt.Sprintf")}
 return result,nil
}

// The final ordinary emitter's import check consumes the same already
// finalized flag transaction and relative source-only proof. Never
// manufacture a standardUses row or call the NumError provider for this
// earlier source. Revalidate the boundary, including current due order.
func(r *typedIRFlagBoolProvider) ownsRedundantStrconv(source,dep *types.Package)bool{
 if r==nil||r.boundary==nil||r.boundary.redundant==nil||!r.finalOwner(r.transaction){return false}
 edge:=r.boundary.redundant.edge
 if edge.source!=source||edge.dep!=dep||r.transaction.owner.standardUses[source][dep]{return false}
 return r.boundary.revalidateExistingOwners(r.transaction,r)==nil
}
