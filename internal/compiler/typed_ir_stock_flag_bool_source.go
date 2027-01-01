package compiler

// A bounded typed flag source/IR nomination. It intentionally supplies
// neither a startup action nor permission to omit an os.Args observer.
// The eventual action/operation owners must consume this exact receipt
// before the existing process source observer veto can be changed.

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

const typedIRFlagBoolStockDigest = "eb3238110346601e8e014dac5e5fa873bde7c94bb2f33053f92fd175c1b2a1f1"

type typedIRFlagBoolStockSource struct {
 inventory *typedIRStockInventoryReceipt
 osArgs *types.Var
 // Exact physical byte offsets in selected official flag.go, in source
 // order: global Usage, Parse, explicit init len, explicit init name.
 observerOffsets [4][2]int
 initNames [4]string
}
type typedIRFlagBoolSite struct {
 source *Package
 call *ast.CallExpr
 block IRBlockID
 index int
 instruction IRInstr
}
type typedIRFlagBoolSourcePlan struct {
 p *IRProgram
 b *typedIRInstanceBindings
 canonical,os,console *types.Package
 stock typedIRFlagBoolStockSource
 entry *IRFunction
 boolDecl,parseDecl *types.Func
 registration,parse typedIRFlagBoolSite
 slot IRSymbolID
 slotPlace IRPlaceID
 storeIndex int
 store IRInstr
 name,usage string
 initial bool
}

func typedIRFlagBoolProfile(p *IRProgram,b *typedIRInstanceBindings)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||
  p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||b.Graph.archiveCutObservation!=nil||
  b.Graph.selectedSourceProgram!=nil||b.Graph.manualPlan!=nil||
  p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||typedIRHasGoSource(p)||
  !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRProcessExitOrdinary(p){return false}
 profile:=p.StockProfile
 return profile.GoVersion=="go1.26.3"&&profile.GoOS=="linux"&&profile.GoArch=="amd64"&&
  profile.GoAMD64=="v1"&&profile.GoFlags==""&&profile.GoExperiment==""
}

func typedIRFlagBoolActualStockSource(p *IRProgram,flag,os *types.Package)(typedIRFlagBoolStockSource,error){
 var out typedIRFlagBoolStockSource
 fail:=func(detail string)(typedIRFlagBoolStockSource,error){return typedIRFlagBoolStockSource{},fmt.Errorf("unproved canonical flag.Bool/Parse stock %s",detail)}
 if p==nil||p.Compiler==nil||p.Compiler.ext==nil||p.StockProfile==nil||
  flag==nil||flag.Path()!="flag"||!flag.Complete()||os==nil||!os.Complete(){return fail("owner")}
 out.osArgs=typedIRProcessArgsVariable(os)
 if out.osArgs==nil{return fail("shared os.Args object")}
 spec:=typedIRStockInventorySpec{path:"flag",name:"flag",selected:[]string{"flag.go"},
  sources:map[string]string{"flag.go":typedIRFlagBoolStockDigest}}
 var err error
 out.inventory,err=authenticateTypedIRStockInventory(p.StockProfile,spec)
 if err!=nil{return out,err}
 meta:=p.StockProfile.packages["flag"]
 if !typedIRStockInventorySameSet(meta.Imports,[]string{"encoding","errors","fmt","io","os","reflect","runtime","slices","strconv","strings","time"}){
  return fail("actual direct import set")
 }
 fset,files,err:=typedIRPrivateInitParseSelected(p.StockProfile,spec,out.inventory)
 if err!=nil{return out,err}
 if len(files)!=1{return fail("source member")}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
  Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{}}
 // A separate source checker with the actual configured importer. The
 // temporary flag package must NEVER replace the canonical export object.
 config:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
 checked,err:=config.Check("flag",fset,files,info)
 if err!=nil{return out,err}
 if checked==nil||!checked.Complete()||checked==flag||len(info.InitOrder)!=4{return fail("exact typed InitOrder")}
 for i,name:=range []string{"ErrHelp","errParse","errRange","Usage"}{
  row:=info.InitOrder[i]
  if row==nil||len(row.Lhs)!=1||row.Lhs[0]!=checked.Scope().Lookup(name)||row.Lhs[0].Pkg()!=checked{return fail("exact typed initializer identity/order")}
  if i<3{
   call,ok:=row.Rhs.(*ast.CallExpr);if !ok||len(call.Args)!=1{return fail("sentinel initializer")}
   sel,ok:=call.Fun.(*ast.SelectorExpr);if !ok||info.Selections[sel]!=nil{return fail("sentinel constructor")}
   obj,ok:=info.Uses[sel.Sel].(*types.Func);if !ok||obj.Pkg()==nil||obj.Pkg().Path()!="errors"||obj.Pkg().Scope().Lookup("New")!=obj{return fail("sentinel constructor owner")}
   tv:=info.Types[call.Args[0]]
   want:=[]string{"flag: help requested","parse error","value out of range"}[i]
   if tv.Value==nil||tv.Value.Kind()!=constant.String||constant.StringVal(tv.Value)!=want{return fail("sentinel initializer operand")}
  }else if _,ok:=row.Rhs.(*ast.FuncLit);!ok{return fail("Usage initializer")}
  out.initNames[i]=name
 }
 if v,ok:=checked.Scope().Lookup("CommandLine").(*types.Var);!ok||v.Pkg()!=checked{return fail("CommandLine source identity")}
 for _,name:=range []string{"Bool","Parse"}{
  actual,ok:=flag.Scope().Lookup(name).(*types.Func);source,ok2:=checked.Scope().Lookup(name).(*types.Func)
  if !ok||!ok2||actual.Pkg()!=flag||source.Pkg()!=checked||!types.Identical(actual.Type(),source.Type()){return fail("export ABI/source rejoin")}
 }
 parents:=parentNodes(files[0])
 expected:=[4][2]int{{20195,20202},{39298,39305},{39730,39737},{39827,39834}}
 // Check precise original AST ordinal and object use, not just spelling
 // or the exact member's hash. No other same-object stock use is allowed.
 used:=map[*ast.Ident]bool{}
 var failure bool
 count,initCount:=0,0
 ast.Inspect(files[0],func(n ast.Node)bool{
  if failure{return false}
  if d,ok:=n.(*ast.FuncDecl);ok&&d.Recv==nil&&d.Name.Name=="init"{initCount++}
  sel,ok:=n.(*ast.SelectorExpr);if !ok||info.Uses[sel.Sel]!=out.osArgs{return true}
  id,ok:=sel.X.(*ast.Ident);if !ok{failure=true;return false}
  pkg,ok:=info.Uses[id].(*types.PkgName)
  if !ok||pkg.Pkg()!=checked||pkg.Imported()!=os||info.Selections[sel]!=nil||count>=len(expected)||
   [2]int{fset.Position(sel.Pos()).Offset,fset.Position(sel.End()).Offset}!=expected[count]{failure=true;return false}
  var owner *ast.FuncDecl
  var usage *ast.FuncLit
  for x:=ast.Node(sel);x!=nil;x=parents[x]{
   if decl,ok:=x.(*ast.FuncDecl);ok{owner=decl;break}
   if lit,ok:=x.(*ast.FuncLit);ok{usage=lit}
  }
  switch count{
  case 0:
   ix,ok:=parents[sel].(*ast.IndexExpr)
   if !ok||ix.X!=sel||owner!=nil||usage==nil||info.InitOrder[3].Rhs!=usage{failure=true}
  case 1:
   view,ok:=parents[sel].(*ast.SliceExpr)
   if !ok||view.X!=sel||view.Slice3||owner==nil||owner.Recv!=nil||owner.Name.Name!="Parse"{failure=true}
  case 2:
   call,ok:=parents[sel].(*ast.CallExpr)
   if !ok||len(call.Args)!=1||call.Args[0]!=sel||owner==nil||owner.Name.Name!="init"{failure=true
   }else if ident,ok:=call.Fun.(*ast.Ident);!ok||info.Uses[ident]!=types.Universe.Lookup("len"){failure=true}
  case 3:
   ix,ok:=parents[sel].(*ast.IndexExpr)
   if !ok||ix.X!=sel||owner==nil||owner.Name.Name!="init"{failure=true}
  }
  if failure{return false}
  used[sel.Sel]=true;out.observerOffsets[count]=expected[count];count++
  return true
 })
 if failure||count!=4||initCount!=1{return fail("four exact typed os.Args source observations")}
 for id,obj:=range info.Uses{if obj==out.osArgs&&!used[id]{return fail("additional typed os.Args use")}}
 return out,nil
}

// A candidate can nominate ordinary flag source independently of all
// stock providers. It never records standard uses or edits the existing
// process Args veto. All other ordinary import/operation gates remain.
func prepareTypedIRFlagBoolSourcePlan(p *IRProgram,b *typedIRInstanceBindings)(*typedIRFlagBoolSourcePlan,error){
 fail:=func(detail string)(*typedIRFlagBoolSourcePlan,error){return nil,fmt.Errorf("unproved ordinary flag.Bool/Parse candidate %s",detail)}
 if !typedIRFlagBoolProfile(p,b){return fail("profile")}
 f:=p.Function(p.Entry)
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil||f.Decl==nil||f.Body!=f.Decl.Body||f.Entry==0||f.InitOwner||f.Closure!=0||f.Receiver!=0{
  return fail("exact lexical entry")
 }
 r:=&typedIRFlagBoolSourcePlan{p:p,b:b,entry:f,storeIndex:-1}
 // Actual checked direct dependencies, not export-data transitive lists.
 for _,dep:=range source.Type.Imports(){
  if dep==nil{continue}
  switch dep.Path(){case "flag":r.canonical=dep;case "os":r.os=dep;case "fmt":r.console=dep}
 }
 if r.canonical==nil||r.os==nil||r.console==nil||!r.canonical.Complete()||!r.os.Complete()||!r.console.Complete(){
  return fail("same source canonical flag/os/fmt dependencies")
 }
 for _,dep:=range []*types.Package{r.canonical,r.os,r.console}{
  if p.packageIDs[dep]!=0||!p.StockPaths[dep.Path()]{return fail("ordinary selected stock dependency")}
 }
 r.boolDecl,_=r.canonical.Scope().Lookup("Bool").(*types.Func)
 r.parseDecl,_=r.canonical.Scope().Lookup("Parse").(*types.Func)
 st,bt,pt:=types.Typ[types.String],types.Typ[types.Bool],types.NewPointer(types.Typ[types.Bool])
 if r.boolDecl==nil||r.parseDecl==nil||r.boolDecl.Pkg()!=r.canonical||r.parseDecl.Pkg()!=r.canonical{return fail("canonical functions")}
 bs,_:=r.boolDecl.Type().(*types.Signature);ps,_:=r.parseDecl.Type().(*types.Signature)
 if !irStdSignature(bs,false,[]types.Type{st,bt,st},[]types.Type{pt})||!irStdSignature(ps,false,nil,nil){
  return fail("canonical signatures")
 }
 var boolCall,parseCall *ast.CallExpr
 var lhs *ast.Ident
 var assignment *ast.AssignStmt
 allowed:=map[*ast.Ident]bool{}
 callOwner:=func(call *ast.CallExpr,fn *types.Func)bool{
  if call==nil||call.Ellipsis.IsValid(){return false}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=fn||source.Info.Selections[sel]!=nil{return false}
  id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return false}
  qual,ok:=source.Info.Uses[id].(*types.PkgName)
  owner,inst:=typedIRMethodSiteSourceOwner(b,f,call)
  if !ok||qual.Pkg()!=source.Type||qual.Imported()!=r.canonical||owner!=source||inst==nil||allowed[sel.Sel]{return false}
  allowed[sel.Sel]=true
  return true
 }
 // The first profile requires both direct sites in the original entry
 // block, not arbitrary dominance inference over loops, defers or branches.
 // Other ordinary entry statements remain untouched.
 for _,stmt:=range f.Body.List{
  switch x:=stmt.(type){
  case *ast.AssignStmt:
   if len(x.Rhs)!=1{continue};call,ok:=ast.Unparen(x.Rhs[0]).(*ast.CallExpr);if !ok{continue}
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=r.boolDecl{continue}
   if boolCall!=nil||parseCall!=nil||x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(call.Args)!=3||!callOwner(call,r.boolDecl){
    return fail("direct dominating Bool assignment")
   }
   lhs,ok=ast.Unparen(x.Lhs[0]).(*ast.Ident);if !ok||lhs.Name=="_"{return fail("fresh result variable")}
   boolCall,assignment=call,x
  case *ast.ExprStmt:
   call,ok:=ast.Unparen(x.X).(*ast.CallExpr);if !ok{continue}
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=r.parseDecl{continue}
   if boolCall==nil||parseCall!=nil||len(call.Args)!=0||!callOwner(call,r.parseDecl){return fail("direct Parse after registration")}
   parseCall=call
  }
 }
 if boolCall==nil||parseCall==nil||len(allowed)!=2{return fail("complete direct source pair")}
 v,ok:=source.Info.Defs[lhs].(*types.Var)
 if !ok||v.Pkg()!=source.Type||!types.Identical(v.Type(),pt){return fail("fresh typed bool pointer")}
 r.slot=b.locals[f.Instance][v]
 if r.slot==0||int(r.slot)>=len(p.Symbols)||p.Symbols[r.slot].Object!=v||p.Symbols[r.slot].Global||p.Symbols[r.slot].External{
  return fail("fresh local pointer slot")
 }
 // Complete selected original source census, including unentered code.
 flagImports:=0
 for _,row:=range p.Packages[1:]{
  src:=row.Source
  if src==nil||src.Type==nil||src.Info==nil||p.SourcePackage(row.ID)!=src||len(row.Files)!=len(src.Files){return fail("complete original source roster")}
  // Initial bounded writable-stream/error representation does not
  // admit additional directly imported stock effect/heap observers.
  // Each accepted direct edge still needs its own actual provider.
  for _,dep:=range src.Type.Imports(){
   if dep==nil{return fail("actual direct source dependency")}
   if p.packageIDs[dep]!=0{continue}
   if !p.StockPaths[dep.Path()]{return fail("unowned direct source dependency")}
   switch dep.Path(){case "flag","fmt","os","strconv":default:return fail("additional direct stock effect observer")}
  }
  remaining:=map[*ast.File]bool{}
  for _,file:=range src.Files{if file==nil||remaining[file]{return fail("original source file")};remaining[file]=true}
  for _,fid:=range row.Files{
   if fid==0||int(fid)>=len(p.Files){return fail("actual file owner")}
   file:=p.Files[fid]
   if file.ID!=fid||file.Package!=row.ID||file.AST==nil||!remaining[file.AST]||p.fileIDs[file.AST]!=fid{return fail("actual file identity")}
   delete(remaining,file.AST)
   for _,im:=range file.AST.Imports{
    pn:=src.Info.PkgNameOf(im)
    if pn==nil||pn.Imported()==nil||pn.Imported().Path()!="flag"{continue}
    if src!=source||pn.Imported()!=r.canonical||pn.Pkg()!=src.Type||pn.Name()=="."||pn.Name()=="_"{return fail("direct canonical flag import")}
    flagImports++
   }
  }
  for id,obj:=range src.Info.Uses{
   if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="flag"&&
    (src!=source||obj.Pkg()!=r.canonical||!allowed[id]){return fail("additional selected flag source observation")}
  }
 }
 if flagImports!=1{return fail("exact flag import count")}
 constants:=make([]constant.Value,3)
 for i,arg:=range boolCall.Args{
  tv:=source.Info.Types[ast.Unparen(arg)]
  if tv.Type==nil||tv.Value==nil{return fail("constant registration arguments")}
  constants[i]=tv.Value
 }
 if constants[0].Kind()!=constant.String||constants[1].Kind()!=constant.Bool||constants[2].Kind()!=constant.String{return fail("constant argument kinds")}
 r.name,r.initial,r.usage=constant.StringVal(constants[0]),constant.BoolVal(constants[1]),constant.StringVal(constants[2])
 // First output-effect contract is single-line printable ASCII syntax;
 // do not make unsupported default usage formatting silently active.
 if r.name==""||strings.HasPrefix(r.name,"-")||strings.Contains(r.name,"=")||strings.Contains(r.usage,"`"){return fail("bounded valid name/usage")}
 for _,s:=range []string{r.name,r.usage}{for _,c:=range []byte(s){if c<32||c>126{return fail("bounded name/usage bytes")}}}
 // Physical stock operation census across every lowered function, with
 // exactly the two original canonical calls and one retained pointer
 // result store before Parse in the actual Entry block.
 for _,frame:=range p.Functions{
  if frame==nil{return fail("physical frame")}
  for _,place:=range frame.Places[1:]{if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
   obj:=p.Symbols[place.Symbol].Object;if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="flag"{return fail("unowned flag storage")}
  }}
  for _,block:=range frame.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
   obj:=p.Symbols[i.Symbol].Object
   if obj==nil||obj.Pkg()==nil||obj.Pkg().Path()!="flag"{continue}
   if frame!=f||block.ID!=f.Entry||obj.Pkg()!=r.canonical||i.Op!=IRCall||checkTypedIRStockExternalInstance(p,b,i)!=nil{return fail("physical canonical direct call")}
   var call *ast.CallExpr
   var want *typedIRFlagBoolSite
   var params,results []types.Type
   switch obj{case r.boolDecl:call,want,params,results=boolCall,&r.registration,[]types.Type{st,bt,st},[]types.Type{pt}
   case r.parseDecl:call,want=parseCall,&r.parse
   default:return fail("unowned flag physical operation")}
   if want.call!=nil||i.Span!=p.SpanNode(call)||len(i.Inputs)!=len(params)||len(i.Results)!=len(results){
    return fail("actual unique physical call and arity")
   }
   // All other instruction fields must be the ordinary direct form.
   normal:=IRInstr{Op:IRCall,Type:i.Type,Span:i.Span,Symbol:i.Symbol,Instance:i.Instance,Inputs:i.Inputs,Results:i.Results}
   if !reflect.DeepEqual(normal,i){return fail("ordinary direct instruction envelope")}
   if i.Type==0||int(i.Type)>=len(p.Types)||!irStdSignature(typedIRStockCallableSignature(p.Types[i.Type].Go),false,params,results){
    return fail("physical concrete signature")
   }
   for k,id:=range i.Inputs{if !typedIRFlagBoolConstant(p,f,block.ID,j,id,ast.Unparen(call.Args[k]),source.Info.TypeOf(ast.Unparen(call.Args[k])),constants[k],params[k],i.Span){
    return fail("physical checked argument constant")
   }}
   for k,id:=range i.Results{if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Values[id].Span!=i.Span||
    !typedIRFlagBoolValueType(p,f,id,results[k]){return fail("physical actual pointer result")}}
   *want=typedIRFlagBoolSite{source:source,call:call,block:block.ID,index:j,instruction:typedIRRecoverCopiedInstruction(i)}
  }}
 }
 if r.registration.call==nil||r.parse.call==nil||r.registration.index>=r.parse.index{return fail("physical call chronology")}
 result:=r.registration.instruction.Results[0]
 uses:=0
 for _,place:=range f.Places[1:]{if place.Base==result{uses++};if place.Index==result{uses++}}
 for _,block:=range f.Blocks[1:]{
  for _,id:=range block.Term.Inputs{if id==result{uses++}}
  for j,i:=range block.Instrs{
   for _,id:=range i.Inputs{if id==result{uses++}}
   for _,c:=range i.SelectCases{if c.Channel==result{uses++};if c.Send==result{uses++}}
   if i.Callee==result{uses++}
   if i.Op!=IRStore||len(i.Inputs)!=1||i.Inputs[0]!=result{continue}
   if r.storeIndex>=0||block.ID!=f.Entry||j<=r.registration.index||j>=r.parse.index||i.Span!=p.SpanNode(assignment)||
    len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){return fail("physical result store chronology")}
   pl:=f.Places[i.Places[0]]
   if pl.ID!=i.Places[0]||pl.Kind!=IRPlaceSymbol||pl.Symbol!=r.slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
    len(pl.Field)!=0||pl.Span!=p.SpanNode(lhs)||pl.Type==0||int(pl.Type)>=len(p.Types)||!types.Identical(p.Types[pl.Type].Go,pt){
    return fail("actual retained pointer slot")
   }
   r.storeIndex,r.slotPlace,r.store=j,pl.ID,typedIRRecoverCopiedInstruction(i)
  }
 }
 if uses!=1||r.storeIndex<0{return fail("unique evaluated result stored in actual local")}
 if !reflect.DeepEqual(r.store,IRInstr{Op:IRStore,Span:p.SpanNode(assignment),Inputs:[]IRValueID{result},Places:[]IRPlaceID{r.slotPlace}}){return fail("physical actual result store envelope")}
 var err error
 r.stock,err=typedIRFlagBoolActualStockSource(p,r.canonical,r.os)
 if err!=nil{return nil,err}
 return r,nil
}

func typedIRFlagBoolValueType(p *IRProgram,f *IRFunction,id IRValueID,want types.Type)bool{
 if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return false}
 t:=f.Values[id].Type
 return t!=0&&int(t)<len(p.Types)&&types.Identical(p.Types[t].Go,want)
}
func typedIRFlagBoolConstant(p *IRProgram,f *IRFunction,block IRBlockID,before int,id IRValueID,
 expr ast.Expr,sourceType types.Type,value constant.Value,want types.Type,callSpan IRSpan)bool{
 if !typedIRFlagBoolValueType(p,f,id,want){return false}
 find:=func(v IRValueID)(IRInstr,int,bool){
  def,at,found:=IRInstr{},0,false
  for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{for _,res:=range i.Results{
   if res!=v{continue}
   if found||b.ID!=block||j>=before{return IRInstr{},0,false}
   def,at,found=i,j,true
  }}}
  return def,at,found
 }
 q,j,ok:=find(id);if !ok{return false}
 if q.Op==IRConvert{
  if len(q.Inputs)!=1||q.Span!=callSpan||!reflect.DeepEqual(q,IRInstr{Op:IRConvert,Type:f.Values[id].Type,Span:callSpan,Inputs:q.Inputs,Results:[]IRValueID{id}}){return false}
  id=q.Inputs[0];if id==0||int(id)>=len(f.Values){return false}
  before=j;q,_,ok=find(id);if !ok{return false}
 }
 if sourceType==nil||!typedIRFlagBoolValueType(p,f,id,sourceType)||!types.AssignableTo(sourceType,want)||q.Op!=IRConst||q.Span!=p.SpanNode(expr)||q.Constant==nil||q.Constant.Kind()!=value.Kind()||
  !constant.Compare(q.Constant,token.EQL,value)||q.Type!=f.Values[id].Type||f.Values[id].Span!=q.Span{return false}
 raw:=q;raw.Constant=nil
 return reflect.DeepEqual(raw,IRInstr{Op:IRConst,Type:q.Type,Span:q.Span,Results:[]IRValueID{id}})
}

func(r *typedIRFlagBoolSourcePlan) same(other *typedIRFlagBoolSourcePlan)bool{
 if r==nil||other==nil{return r==other}
 if r.p!=other.p||r.b!=other.b||r.canonical!=other.canonical||r.os!=other.os||r.console!=other.console||
  r.entry!=other.entry||r.boolDecl!=other.boolDecl||r.parseDecl!=other.parseDecl||
  r.slot!=other.slot||r.slotPlace!=other.slotPlace||r.storeIndex!=other.storeIndex||
  r.name!=other.name||r.usage!=other.usage||r.initial!=other.initial||
  r.stock.osArgs!=other.stock.osArgs||r.stock.observerOffsets!=other.stock.observerOffsets||
  r.stock.initNames!=other.stock.initNames||!r.stock.inventory.same(other.stock.inventory){return false}
 return reflect.DeepEqual(r.registration,other.registration)&&reflect.DeepEqual(r.parse,other.parse)&&reflect.DeepEqual(r.store,other.store)
}
func(r *typedIRFlagBoolSourcePlan) revalidate()error{
 if r==nil{return fmt.Errorf("missing actual flag source/IR nomination")}
 fresh,err:=prepareTypedIRFlagBoolSourcePlan(r.p,r.b)
 if err!=nil{return err}
 if !r.same(fresh){return fmt.Errorf("different final ordinary flag.Bool/Parse source/IR nomination")}
 return nil
}
