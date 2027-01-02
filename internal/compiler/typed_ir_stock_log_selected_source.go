package compiler

// Unsealed selected stock source corroboration for a deterministic
// standard logger; separate from actual user original call/IR plan.
// Never register this as a provider or execute a user Go command.
import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

type typedIRLogSelectedSource struct{
 log,internal *types.Package
 imports map[string]*types.Package
 inventory,internalInventory *typedIRStockInventoryReceipt
 checkedSource *types.Package
 checkedInfo *types.Info
 selectedFile *ast.File
 geometry typedIRLogSelectedOutputGeometry
}
func prepareTypedIRLogSelectedSource(p *IRProgram,canonical *types.Package)(typedIRLogSelectedSource,error){
 bad:=func(detail string)(typedIRLogSelectedSource,error){return typedIRLogSelectedSource{},fmt.Errorf("unproved selected ordinary log source ownership: %s",detail)}
 out:=typedIRLogSelectedSource{log:canonical,imports:map[string]*types.Package{}}
 if p==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||canonical==nil||canonical.Path()!="log"||canonical.Name()!="log"||!canonical.Complete()||
  p.StockPaths["log/slog"]{return bad("actual bounded logger owner and no unadmitted slog callback observer")}
 actual,err:=typedIRFlagBoundaryCanonicalStock(p,"log");if err!=nil||actual!=canonical{return bad("actual checked canonical log export owner")}
 const logDigest="57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0"
 const internalDigest="8b55b6f684fde5bec66a1717b2475de06a050dca76aa0bdaf914a781e526eea0"
 spec:=typedIRStockInventorySpec{path:"log",name:"log",selected:[]string{"log.go"},sources:map[string]string{"log.go":logDigest}}
 internalSpec:=typedIRStockInventorySpec{path:"log/internal",name:"internal",selected:[]string{"internal.go"},sources:map[string]string{"internal.go":internalDigest}}
 out.inventory,err=authenticateTypedIRStockInventory(p.StockProfile,spec);if err!=nil{return out,err}
 out.internalInventory,err=authenticateTypedIRStockInventory(p.StockProfile,internalSpec);if err!=nil{return out,err}
 meta:=p.StockProfile.packages["log"];inside:=p.StockProfile.packages["log/internal"]
 expected:=[]string{"fmt","io","log/internal","os","runtime","sync","sync/atomic","time"}
 if !typedIRStockInventorySameSet(meta.Imports,expected)||len(meta.ImportMap)!=0||len(inside.Imports)!=0||len(inside.ImportMap)!=0{return bad("actual selected source direct dependency metadata")}
 // The exported gc package graph is observably truncated and initially
 // lazy. Resolve every actual selected source edge through the existing
 // canonical importer rather than comparing to canonical.Imports().
 for _,path:=range expected{
  dep,e:=typedIRFlagBoundaryCanonicalStock(p,path);if e!=nil||dep==nil||!dep.Complete(){return bad("actual selected stock source import "+path)}
  out.imports[path]=dep
 }
 out.internal=out.imports["log/internal"]
 for _,dep:=range canonical.Imports(){
  if dep==nil{return bad("actual imported export package identity")}
  if selected:=out.imports[dep.Path()];selected!=nil&&selected!=dep{return bad("conflicting actual selected source/export identity "+dep.Path())}
 }
 fs,files,e:=typedIRPrivateInitParseSelected(p.StockProfile,spec,out.inventory)
 if e!=nil||len(files)!=1{return bad("actual selected log source member")}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{}}
 cfg:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
 checked,e:=cfg.Check("log",fs,files,info);if e!=nil||checked==nil||checked==canonical||!checked.Complete(){return bad("independent selected source checker")}
 imports:=map[string]*types.Package{}
 for _,dep:=range checked.Imports(){if dep==nil||imports[dep.Path()]!=nil||out.imports[dep.Path()]!=dep{return bad("actual independently checked direct source import identity")};imports[dep.Path()]=dep}
 if len(imports)!=len(out.imports){return bad("complete independently checked selected source import roster")}
 ifs,ifiles,e:=typedIRPrivateInitParseSelected(p.StockProfile,internalSpec,out.internalInventory)
 if e!=nil||len(ifiles)!=1{return bad("actual selected log/internal source member")}
 iinfo:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
 icfg:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
 checkedInternal,e:=icfg.Check("log/internal",ifs,ifiles,iinfo)
 if e!=nil||checkedInternal==nil||checkedInternal==out.internal||!checkedInternal.Complete()||len(checkedInternal.Imports())!=0||len(iinfo.InitOrder)!=0{return bad("independent actual log/internal source checker")}
 internalVar,ok:=checkedInternal.Scope().Lookup("DefaultOutput").(*types.Var)
 actualVar,ok2:=out.internal.Scope().Lookup("DefaultOutput").(*types.Var)
 if !ok||!ok2||internalVar.Pkg()!=checkedInternal||actualVar.Pkg()!=out.internal||!types.Identical(internalVar.Type(),actualVar.Type())||
  !irStdSignature(typedIRStockCallableSignature(internalVar.Type()),false,[]types.Type{types.Typ[types.Uintptr],types.NewSlice(types.Typ[types.Byte])},[]types.Type{types.Universe.Lookup("error").Type()}){return bad("actual private slog callback slot ABI")}
 std,ok:=checked.Scope().Lookup("std").(*types.Var);logger,ok2:=checked.Scope().Lookup("Logger").(*types.TypeName);constructor,ok3:=checked.Scope().Lookup("New").(*types.Func)
 if !ok||!ok2||!ok3||std.Pkg()!=checked||logger.Pkg()!=checked||constructor.Pkg()!=checked||!types.Identical(std.Type(),types.NewPointer(logger.Type())){return bad("actual default logger state type")}
 buffer,ok:=checked.Scope().Lookup("bufferPool").(*types.Var)
 if !ok||buffer.Pkg()!=checked||len(info.InitOrder)!=2{return bad("actual logger startup state and private buffer pool roster")}
 idIs:=func(expr ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(expr).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
 var stdInit,poolInit *types.Initializer
 for _,row:=range info.InitOrder{
  if row==nil||row.Rhs==nil||len(row.Lhs)!=1{return bad("actual checker initializer rows")}
  switch row.Lhs[0]{case std:if stdInit!=nil{return bad("duplicate std init")};stdInit=row
  case buffer:if poolInit!=nil{return bad("duplicate private pool init")};poolInit=row
  default:return bad("unexpected selected logger initializer")}
 }
 if stdInit==nil||poolInit==nil{return bad("missing actual selected startup rows")}
 initCall,ok:=ast.Unparen(stdInit.Rhs).(*ast.CallExpr)
 if !ok||len(initCall.Args)!=3||!idIs(initCall.Fun,constructor){return bad("actual std New constructor")}
 stream,ok:=ast.Unparen(initCall.Args[0]).(*ast.SelectorExpr)
 stderr,ok2:=out.imports["os"].Scope().Lookup("Stderr").(*types.Var)
 if !ok||!ok2||info.Uses[stream.Sel]!=stderr||info.Selections[stream]!=nil{return bad("actual std inherited stderr startup")}
 prefix:=info.Types[ast.Unparen(initCall.Args[1])].Value;flags:=checked.Scope().Lookup("LstdFlags")
 if prefix==nil||prefix.Kind()!=constant.String||constant.StringVal(prefix)!=""||!idIs(initCall.Args[2],flags){return bad("actual initial prefix and flags")}
 if _,ok:=ast.Unparen(poolInit.Rhs).(*ast.CompositeLit);!ok{return bad("actual private buffer pool initializer")}
 sourceFuncs:=map[string]*types.Func{};decls:=map[string]*ast.FuncDecl{}
 for _,name:=range []string{"SetFlags","SetPrefix","Printf","Fatalf"}{
  a,aok:=canonical.Scope().Lookup(name).(*types.Func);x,xok:=checked.Scope().Lookup(name).(*types.Func)
  if !aok||!xok||a.Pkg()!=canonical||x.Pkg()!=checked||!types.Identical(a.Type(),x.Type()){return bad("actual source/export ABI "+name)}
  sourceFuncs[name]=x
 }
 var initDecl *ast.FuncDecl
 for _,row:=range files[0].Decls{
  d,ok:=row.(*ast.FuncDecl);if !ok||d.Recv!=nil||d.Name==nil{continue}
  name:=d.Name.Name
  if name=="init"{if initDecl!=nil{return bad("duplicate actual log startup")};initDecl=d}
  if fn:=sourceFuncs[name];fn!=nil{
   if decls[name]!=nil||info.Defs[d.Name]!=fn||d.Body==nil{return bad("actual selected wrapper source "+name)}
   decls[name]=d
  }
 }
 if len(decls)!=4||initDecl==nil||initDecl.Body==nil||len(initDecl.Body.List)!=1{return bad("complete selected wrappers and real init")}
 member:=func(name string)types.Object{x,_,_:=types.LookupFieldOrMethod(std.Type(),true,checked,name);return x}
 exprCall:=func(stmt ast.Stmt)*ast.CallExpr{e,ok:=stmt.(*ast.ExprStmt);if !ok{return nil};c,_:=ast.Unparen(e.X).(*ast.CallExpr);return c}
 methodCall:=func(c *ast.CallExpr,want types.Object,num int)bool{
  if c==nil||want==nil||len(c.Args)!=num{return false}
  s,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok||!idIs(s.X,std){return false}
  sel:=info.Selections[s];return sel!=nil&&sel.Kind()==types.MethodVal&&sel.Obj()==want
 }
 for _,name:=range []string{"SetFlags","SetPrefix"}{
  d:=decls[name];sig:=sourceFuncs[name].Type().(*types.Signature)
  if len(d.Body.List)!=1||sig.Params().Len()!=1{return bad("actual selected setter body")}
  call:=exprCall(d.Body.List[0])
  if !methodCall(call,member(name),1)||!idIs(call.Args[0],sig.Params().At(0)){return bad("actual standard logger setter forwarding")}
 }
 fmtAppend,_:=out.imports["fmt"].Scope().Lookup("Appendf").(*types.Func)
 exit,_:=out.imports["os"].Scope().Lookup("Exit").(*types.Func)
 for _,name:=range []string{"Printf","Fatalf"}{
  d:=decls[name];sig:=sourceFuncs[name].Type().(*types.Signature);want:=1;if name=="Fatalf"{want=2}
  if len(d.Body.List)!=want||sig.Params().Len()!=2{return bad("actual selected formatter wrapper body")}
  call:=exprCall(d.Body.List[0]);if !methodCall(call,member("output"),3){return bad("actual standard logger output call")}
  lit,ok:=ast.Unparen(call.Args[2]).(*ast.FuncLit);if !ok||lit.Body==nil||len(lit.Body.List)!=1{return bad("actual selected formatter closure")}
  ret,ok:=lit.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return bad("actual selected formatter closure return")}
  fmtCall,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);if !ok||!fmtCall.Ellipsis.IsValid()||len(fmtCall.Args)!=3{return bad("actual canonical fmt.Appendf wrapping")}
  csig,ok:=info.Types[lit].Type.(*types.Signature)
  if !ok||csig.Params().Len()!=1||csig.Results().Len()!=1||!types.Identical(csig.Params().At(0).Type(),types.NewSlice(types.Typ[types.Byte]))||!types.Identical(csig.Results().At(0).Type(),types.NewSlice(types.Typ[types.Byte])){return bad("actual selected buffer formatter closure ABI")}
  sf,ok:=ast.Unparen(fmtCall.Fun).(*ast.SelectorExpr);if !ok||info.Uses[sf.Sel]!=fmtAppend||info.Selections[sf]!=nil||!idIs(fmtCall.Args[0],csig.Params().At(0))||!idIs(fmtCall.Args[1],sig.Params().At(0))||!idIs(fmtCall.Args[2],sig.Params().At(1)){return bad("actual buffer, format and original variadic arguments forwarded")}
  if want==2{
   c:=exprCall(d.Body.List[1]);if c==nil||len(c.Args)!=1{return bad("actual Fatalf terminal call")}
   sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);v:=info.Types[ast.Unparen(c.Args[0])].Value
   if !ok||info.Uses[sel.Sel]!=exit||v==nil||v.Kind()!=constant.Int||!constant.Compare(v,token.EQL,constant.MakeInt64(1)){return bad("actual Fatalf Exit(1) after write")}
  }
 }
 assign,ok:=initDecl.Body.List[0].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return bad("actual log/internal callback installation")}
 lhs,ok:=ast.Unparen(assign.Lhs[0]).(*ast.SelectorExpr);rhs,ok2:=ast.Unparen(assign.Rhs[0]).(*ast.FuncLit)
 if !ok||!ok2||info.Uses[lhs.Sel]!=actualVar||info.Selections[lhs]!=nil||rhs.Body==nil||len(rhs.Body.List)!=1{return bad("actual selected private default-output hook identity")}
 rsig,ok:=info.Types[rhs].Type.(*types.Signature)
 outer,ok2:=rhs.Body.List[0].(*ast.ReturnStmt)
 if !ok||!ok2||rsig.Params().Len()!=2||len(outer.Results)!=1{return bad("actual selected private callback return")}
 forwarded,ok:=ast.Unparen(outer.Results[0]).(*ast.CallExpr)
 if !ok||!methodCall(forwarded,member("output"),3)||!idIs(forwarded.Args[0],rsig.Params().At(0)){return bad("actual selected default callback forwards receiver and PC")}
 zero:=info.Types[ast.Unparen(forwarded.Args[1])].Value
 if zero==nil||zero.Kind()!=constant.Int||!constant.Compare(zero,token.EQL,constant.MakeInt64(0)){return bad("actual selected callback depth")}
 inner,ok:=ast.Unparen(forwarded.Args[2]).(*ast.FuncLit)
 if !ok||inner.Body==nil||len(inner.Body.List)!=1{return bad("actual selected nested buffer callback")}
 isig,ok:=info.Types[inner].Type.(*types.Signature);ret,ok2:=inner.Body.List[0].(*ast.ReturnStmt)
 if !ok||!ok2||isig.Params().Len()!=1||len(ret.Results)!=1{return bad("actual selected nested callback ABI")}
 appendCall,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
 if !ok||len(appendCall.Args)!=2||!appendCall.Ellipsis.IsValid()||!idIs(appendCall.Fun,types.Universe.Lookup("append"))||!idIs(appendCall.Args[0],isig.Params().At(0))||!idIs(appendCall.Args[1],rsig.Params().At(1)){return bad("actual selected nested callback forwards buffer and original data")}
 geometry,e:=observeTypedIRLogSelectedOutputGeometry(checked,info,files[0],out.imports)
 if e!=nil{return bad(e.Error())}
 out.checkedSource=checked;out.checkedInfo=info;out.selectedFile=files[0];out.geometry=geometry
 return out,nil
}
