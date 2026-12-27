package compiler

// Exact finite cross-owner checked source function bodies, report only.
// The registry contains two originating functions and their actual owner/file
// objects, never all declarations or startup roots of either package.
// Byte-slice operations use ordinary lowering and verification; no renderer
// or provider authorization is returned from this diagnostic.
import (
 "bytes"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "slices"
 "strconv"
)

type typedIRArchiveFocusOwnerRegistry struct {
 program *IRProgram
 root *typedIRArchiveFocusDecl
 declarations []*typedIRArchiveFocusDecl
 order []*Package
 files []typedIRArchiveFocusFile
}
type typedIRArchiveFocusCrossConstant struct{
 object *types.Const
 use *ast.Ident
 start,end int
 sha string
 value []byte
}
type typedIRArchiveFocusCrossStock struct{
 call *ast.CallExpr
 selector,receiver *ast.SelectorExpr
 owner *typedIREndianOwner
 method *typedIREndianMethod
}
type typedIRArchiveFocusCrossBody struct{
 decl *typedIRArchiveFocusDecl
 sig *types.Signature
 sites map[[2]int]typedIRArchiveDiagnosticFocusedCall
 calls map[*ast.CallExpr]typedIRArchiveDiagnosticFocusedCall
 direct *ast.CallExpr
 stocks map[*ast.CallExpr]*typedIRArchiveFocusCrossStock
 constants map[*ast.Ident]*typedIRArchiveFocusCrossConstant
 localVars map[*types.Var]bool
}
func typedIRArchiveFocusCrossOwnerFunctionCandidate(root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls)bool{
 if root==nil||focus==nil||!focus.Complete||focus.Root!=root.row.ID||len(focus.Bodies)!=2||
    focus.Bodies[0]!=root.row||root.row.Role!="function"||focus.Bodies[1].Role!="function"{return false}
 a,ok:=typedIRArchiveDiagnosticFocusOwner(root.row.ID)
 b,ok2:=typedIRArchiveDiagnosticFocusOwner(focus.Bodies[1].ID)
 return ok&&ok2&&a!=b
}
func typedIRArchiveFocusCrossByteSlice(t types.Type)bool{
 return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}
func typedIRArchiveFocusCrossValueType(t types.Type,untyped bool)bool{
 if t==nil{return false}
 if typedIRArchiveFocusCrossByteSlice(t){return true}
 b,ok:=types.Unalias(t).(*types.Basic)
 if !ok{return false}
 switch b.Kind(){
 case types.Bool,types.Int,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.String:return true
 case types.UntypedBool,types.UntypedInt,types.UntypedRune,types.UntypedString:return untyped
 }
 return false
}
func typedIRArchiveFocusCrossInteger(t types.Type)bool{
 if t==nil{return false}
 b,ok:=types.Unalias(t).(*types.Basic)
 return ok&&b.Info()&types.IsInteger!=0&&typedIRArchiveFocusCrossValueType(t,true)
}
func typedIRArchiveFocusCrossSignature(d *typedIRArchiveFocusDecl)(*types.Signature,error){
 sig,owner,err:=typedIRArchiveFocusLocalSignature(d)
 if err!=nil||owner!=nil||sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()==0||sig.Params().Len()>8||
    sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!typedIRArchiveFocusCrossByteSlice(sig.Results().At(0).Type()){
  return nil,fmt.Errorf("finite cross-owner byte function requires exact receiverless checked signature")
 }
 for j:=0;j<sig.Params().Len();j++{p:=sig.Params().At(j);if p.Name()==""||!typedIRArchiveFocusCrossValueType(p.Type(),false){
  return nil,fmt.Errorf("finite cross-owner byte function has unsupported formal type")
 }}
 return sig,nil
}

func newTypedIRArchiveFocusOwnerRegistry(l *typedIRLoader,root *typedIRArchiveFocusDecl,indexes map[string]*typedIRArchiveFocusIndex,
 focus *typedIRArchiveDiagnosticFocusedCalls)(*typedIRArchiveFocusOwnerRegistry,error){
 fail:=func(reason string)(*typedIRArchiveFocusOwnerRegistry,error){return nil,fmt.Errorf("finite focused owner registry: %s",reason)}
 if l==nil||l.c==nil||l.c.fs==nil||!typedIRArchiveFocusCrossOwnerFunctionCandidate(root,focus)||len(indexes)!=2||
    focus.VisitedNodes<=0||focus.VisitedNodes>4096||len(focus.Sites)==0||len(focus.Sites)>32{return fail("different exact bounded source focus")}
 rootName,_:=typedIRArchiveDiagnosticFocusOwner(root.row.ID)
 childName,_:=typedIRArchiveDiagnosticFocusOwner(focus.Bodies[1].ID)
 ri,ci:=indexes[rootName],indexes[childName]
 if ri==nil||ci==nil||ri==ci||ri.byID[root.row.ID]!=root{return fail("different exact checked root/child owner index")}
 child:=ci.byID[focus.Bodies[1].ID]
 if child==nil||child==root||child.row!=focus.Bodies[1]||child.owner==root.owner||child.file==root.file{
  return fail("different actual checked cross-owner child")
 }
 if _,err:=typedIRArchiveFocusCrossSignature(root);err!=nil{return nil,err}
 if _,err:=typedIRArchiveFocusCrossSignature(child);err!=nil{return nil,err}
 width:=l.sizes.Sizeof(types.Typ[types.Int])*8
 if width!=32&&width!=64{return fail("different checked target width")}
 p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,3),Files:make([]IRFile,1),Types:make([]IRType,1),
  Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
  packageIDs:map[*types.Package]IRPackageID{},fileIDs:map[*ast.File]IRFileID{},
  symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
 // Actual source dependency order: child then caller, but neither
 // package's initializer is a graph root or expanded body.
 reg:=&typedIRArchiveFocusOwnerRegistry{program:p,root:root,declarations:[]*typedIRArchiveFocusDecl{root,child},
  order:[]*Package{child.owner,root.owner}}
 totalInit:=0
 for j,d:=range []*typedIRArchiveFocusDecl{child,root}{
  name,_:=typedIRArchiveDiagnosticFocusOwner(d.row.ID);idx:=indexes[name]
  if idx==nil||d.owner==nil||d.owner.Type==nil||d.owner.Info==nil||d.owner.State!=2||
     d.owner.ImportPath!=name||d.owner.Type.Path()!=name||l.c.pkgs[name]!=d.owner||
     p.packageIDs[d.owner.Type]!=0||p.fileIDs[d.file]!=0||d.row.End-d.row.Start>64<<10{
   return fail("unregistered or different exact checked owner/file declaration")
  }
  file,ok:=idx.files[d.file]
  tf:=l.c.fs.File(d.file.Pos())
  if !ok||tf==nil||tf.Size()!=len(file.raw.raw)||file.raw.logical!=d.raw.logical||file.sha!=d.fileSHA||
     file.sha!=d.row.GoSHA256||len(file.raw.raw)>8<<20||!bytes.Equal(file.raw.raw,d.raw.raw){
   return fail("different actual authenticated owner source file")
  }
  if len(d.owner.Info.InitOrder)>4096-totalInit{return fail("bounded initializer metadata exceeds extent")}
  totalInit+=len(d.owner.Info.InitOrder)
  pkgID,fileID:=IRPackageID(j+1),IRFileID(j+1)
  p.packageIDs[d.owner.Type]=pkgID;p.fileIDs[d.file]=fileID
  p.Packages[pkgID]=IRPackage{ID:pkgID,Path:name,Name:d.owner.Name,Source:d.owner,
   Files:[]IRFileID{fileID},InitOrder:append([]*types.Initializer(nil),d.owner.Info.InitOrder...)}
  p.Files=append(p.Files,IRFile{ID:fileID,Package:pkgID,Path:file.raw.logical,
   Physical:l.c.fs.PositionFor(d.file.Pos(),false).Filename,Source:bytes.Clone(file.raw.raw),AST:d.file})
  reg.files=append(reg.files,file)
 }
 return reg,nil
}
func(r *typedIRArchiveFocusOwnerRegistry)matches(s *typedIRArchiveFocusLocalScope,order []*Package,roots []typedIRRoot)bool{
 if r==nil||s==nil||s.ownerRegistry!=r||s.methodClosure!=nil||s.root!=r.root||s.program!=r.program||
    r.program==nil||len(r.declarations)!=2||r.declarations[0]!=r.root||len(r.order)!=2||len(r.files)!=2||
    len(order)!=2||len(roots)!=1||roots[0].Func!=r.root.origin||len(roots[0].TypeArgs)!=0{return false}
 p:=r.program
 if p.Entry!=0||len(p.InitPackages)!=0||len(p.Packages)!=3||len(p.Files)!=3||
    len(p.packageIDs)!=2||len(p.fileIDs)!=2||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
    len(p.Functions)!=0||len(p.Symbols)!=1||len(p.Types)!=1{return false}
 for name,ok:=range p.StockPaths{if name!="encoding/binary"||!ok{return false}}
 for j,d:=range []*typedIRArchiveFocusDecl{r.declarations[1],r.root}{
  if d==nil||d.owner==nil||d.file==nil||order[j]!=r.order[j]||order[j]!=d.owner||
     d.owner.Info==nil||d.owner.Info.Defs[d.decl.Name]!=d.origin{return false}
  if _,err:=typedIRArchiveFocusCrossSignature(d);err!=nil{return false}
  pkgID,fileID:=IRPackageID(j+1),IRFileID(j+1)
  f,pkg,raw:=p.Files[fileID],p.Packages[pkgID],r.files[j]
  if p.SourcePackage(pkgID)!=d.owner||p.packageIDs[d.owner.Type]!=pkgID||p.fileIDs[d.file]!=fileID||
     pkg.ID!=pkgID||pkg.Path!=d.owner.ImportPath||pkg.Name!=d.owner.Name||len(pkg.Files)!=1||pkg.Files[0]!=fileID||
     pkg.InitFunction!=0||len(pkg.InitFuncs)!=0||f.ID!=fileID||f.Package!=pkgID||f.AST!=d.file||
     f.Path!=d.raw.logical||raw.sha!=d.fileSHA||!bytes.Equal(f.Source,d.raw.raw){return false}
 }
 return true
}

func typedIRArchiveFocusCrossStringConstant(l *typedIRLoader,d *typedIRArchiveFocusDecl,id *ast.Ident,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusCrossConstant,error){
 fail:=func()(*typedIRArchiveFocusCrossConstant,error){return nil,fmt.Errorf("byte append string is not exact checked same-file immutable literal")}
 info:=d.owner.Info
 c,ok:=info.Uses[id].(*types.Const)
 if !ok||c==nil||c.Pkg()!=d.owner.Type||c.Parent()!=d.owner.Type.Scope()||d.owner.Type.Scope().Lookup(c.Name())!=c||
    c.Val()==nil||c.Val().Kind()!=constant.String||len(constant.StringVal(c.Val()))>1024||len(d.file.Decls)>4096{return fail()}
 actual:=info.Types[id].Value
 if actual==nil||actual.Kind()!=constant.String||!constant.Compare(actual,token.EQL,c.Val()){return fail()}
 tf:=l.c.fs.File(d.file.Pos())
 if tf==nil{return fail()}
 var selected *ast.ValueSpec
 count:=0
 for _,raw:=range d.file.Decls{
  gd,ok:=raw.(*ast.GenDecl);if !ok||gd.Tok!=token.CONST{continue}
  if len(gd.Specs)>4096-count{return fail()};count+=len(gd.Specs)
  for _,item:=range gd.Specs{
   spec,ok:=item.(*ast.ValueSpec);if !ok||len(spec.Names)>4096-count{return fail()}
   count+=len(spec.Names)
   for k,name:=range spec.Names{if info.Defs[name]!=c{continue}
    if selected!=nil||name.Pos()!=c.Pos()||name.Name!=c.Name()||len(spec.Names)!=len(spec.Values){return fail()}
    lit,ok:=ast.Unparen(spec.Values[k]).(*ast.BasicLit)
    value:=info.Types[spec.Values[k]].Value
    if !ok||lit.Kind!=token.STRING||value==nil||value.Kind()!=constant.String||!constant.Compare(value,token.EQL,c.Val()){return fail()}
    selected=spec
   }
  }
 }
 if selected==nil||l.c.fs.File(selected.Pos())!=tf||l.c.fs.File(selected.End())!=tf{return fail()}
 start,end:=tf.Offset(selected.Pos()),tf.Offset(selected.End())
 if start<0||end<=start||end>len(d.raw.raw)||end-start>2048{return fail()}
 if err:=budget.spendHash(end-start);err!=nil{return nil,err}
 return &typedIRArchiveFocusCrossConstant{object:c,use:id,start:start,end:end,sha:externalSHA(d.raw.raw[start:end]),
  value:[]byte(constant.StringVal(c.Val()))},nil
}

func typedIRArchiveFocusCrossBodySource(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,
 entries map[string]*typedIRArchiveDiagnosticSourcePackage,r *typedIRArchiveFocusOwnerRegistry,d *typedIRArchiveFocusDecl,
 focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusCrossBody,error){
 fail:=func(reason string)(*typedIRArchiveFocusCrossBody,error){return nil,fmt.Errorf("focused byte function source: %s",reason)}
 sig,err:=typedIRArchiveFocusCrossSignature(d);if err!=nil{return nil,err}
 info:=d.owner.Info;tf:=l.c.fs.File(d.file.Pos())
 if tf==nil||tf.Size()!=len(d.raw.raw){return fail("different actual checked source file")}
 b:=&typedIRArchiveFocusCrossBody{decl:d,sig:sig,sites:map[[2]int]typedIRArchiveDiagnosticFocusedCall{},
  calls:map[*ast.CallExpr]typedIRArchiveDiagnosticFocusedCall{},stocks:map[*ast.CallExpr]*typedIRArchiveFocusCrossStock{},
  constants:map[*ast.Ident]*typedIRArchiveFocusCrossConstant{},localVars:map[*types.Var]bool{}}
 for j:=0;j<sig.Params().Len();j++{b.localVars[sig.Params().At(j)]=true}
 for _,edge:=range focus.Sites{
  row:=edge.Site;if row.Owner!=d.row.ID{continue}
  key:=[2]int{row.Start,row.End}
  if row.GoFile!=d.row.GoFile||row.GoSHA256!=d.fileSHA||row.Invocation!="call"||row.ClosureDepth!=0||row.Generic||
     row.Start<d.row.Start||row.End<=row.Start||row.End>d.row.End||row.End>len(d.raw.raw){
   return fail("different exact checked call source")
  }
  if _,exists:=b.sites[key];exists{return fail("duplicate actual checked call source")}
  if e:=budget.spendHash(row.End-row.Start);e!=nil{return nil,e}
  if externalSHA(d.raw.raw[row.Start:row.End])!=row.SHA256{return fail("different actual checked call physical hash")}
  b.sites[key]=edge
 }
 if len(b.sites)==0||len(b.sites)>16{return fail("bounded actual local call inventory differs")}
 // The actual checker, not source spelling, supplies every lexical local.
 // Refuse other AST families before building the private graph; no hidden
 // function values, package globals, receiver projections or startup.
 var problem string
 nodes:=0
 ast.Inspect(d.decl.Body,func(n ast.Node)bool{
  if problem!=""||n==nil{return false}
  nodes++;if nodes>4096{problem="bounded source body exceeds node extent";return false}
  switch x:=n.(type){
  case *ast.BlockStmt,*ast.IfStmt,*ast.ReturnStmt,*ast.ExprStmt,*ast.CallExpr,*ast.SelectorExpr,*ast.ParenExpr,*ast.BasicLit,*ast.ArrayType,*ast.EmptyStmt:
  case *ast.AssignStmt:
   if x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN{problem="unsupported checked byte assignment";return false}
   for _,lhs:=range x.Lhs{switch ast.Unparen(lhs).(type){case *ast.Ident,*ast.IndexExpr:default:problem="unsupported checked byte assignment place";return false}}
  case *ast.BinaryExpr:
   switch x.Op{case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,token.AND,token.OR,token.XOR,token.AND_NOT,
    token.SHL,token.SHR,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:
    default:problem="unsupported checked byte expression";return false}
  case *ast.UnaryExpr:
   if x.Op!=token.ADD&&x.Op!=token.SUB&&x.Op!=token.XOR&&x.Op!=token.NOT{problem="unsupported checked byte unary expression";return false}
  case *ast.IndexExpr:
   if !typedIRArchiveFocusCrossByteSlice(info.TypeOf(x.X))||!typedIRArchiveFocusCrossInteger(info.TypeOf(x.Index)){
    problem="unsupported checked byte slice index";return false
   }
  case *ast.SliceExpr:
   if !typedIRArchiveFocusCrossByteSlice(info.TypeOf(x.X))||!typedIRArchiveFocusCrossByteSlice(info.TypeOf(x)){
    problem="unsupported checked byte slice view";return false
   }
   for _,expr:=range []ast.Expr{x.Low,x.High,x.Max}{if expr!=nil&&!typedIRArchiveFocusCrossInteger(info.TypeOf(expr)){problem="unsupported checked byte slice bound";return false}}
  case *ast.DeclStmt:
   gd,ok:=x.Decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR{problem="unsupported checked local statement declaration";return false}
  case *ast.GenDecl:
   if x.Tok!=token.VAR{problem="unsupported checked local declaration";return false}
  case *ast.ValueSpec:
  case *ast.Ident:
   if v,ok:=info.Defs[x].(*types.Var);ok{
    if v==nil||v.Pkg()!=d.owner.Type||v.Parent()==d.owner.Type.Scope()||!typedIRArchiveFocusCrossValueType(v.Type(),false){
     problem="different checked lexical byte function slot";return false
    }
    b.localVars[v]=true
   }
  default:problem="unsupported checked source node in finite byte function";return false
  }
  return true
 })
 if problem!=""{return fail(problem)}
 allowed:=map[*ast.Ident]types.Object{}
 seen:=map[[2]int]bool{}
 child:=r.declarations[1]
 std:=func(pkg *types.Package)bool{
  if pkg==nil||pkg.Path()!="encoding/binary"||entries[pkg.Path()]!=nil||!rows[pkg.Path()].Standard||!rows[pkg.Path()].Goroot{return false}
  actual,e:=l.check(pkg.Path());if e!=nil||actual!=pkg||!pkg.Complete(){return false}
  r.program.StockPaths[pkg.Path()]=true
  return true
 }
 mark:=func(id *ast.Ident,obj types.Object)bool{
  if id==nil||obj==nil||info.Uses[id]!=obj{return false}
  if old:=allowed[id];old!=nil&&old!=obj{return false}
  allowed[id]=obj;return true
 }
 qualified:=func(sel *ast.SelectorExpr,pkg *types.Package,obj types.Object)bool{
  if sel==nil||pkg==nil||obj==nil||info.Selections[sel]!=nil{return false}
  qualifier,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return false}
  name,ok:=info.Uses[qualifier].(*types.PkgName)
  return ok&&name.Imported()==pkg&&mark(qualifier,name)&&mark(sel.Sel,obj)
 }
 compatible:=func(call *ast.CallExpr,signature *types.Signature)bool{
  if call==nil||signature==nil||signature.Variadic()||call.Ellipsis.IsValid()||len(call.Args)!=signature.Params().Len(){return false}
  for j,expr:=range call.Args{actual:=info.TypeOf(expr);if actual==nil||!types.AssignableTo(actual,signature.Params().At(j).Type()){return false}}
  return true
 }
 ast.Inspect(d.decl.Body,func(n ast.Node)bool{
  if problem!=""||n==nil{return false}
  call,ok:=n.(*ast.CallExpr);if !ok{return true}
  if l.c.fs.File(call.Pos())!=tf||l.c.fs.File(call.End())!=tf{problem="different actual call source file";return false}
  key:=[2]int{tf.Offset(call.Pos()),tf.Offset(call.End())}
  edge,ok:=b.sites[key]
  if !ok||seen[key]{problem="different actual checked source call inventory";return false}
  seen[key]=true;b.calls[call]=edge
  row:=edge.Site
  switch row.Kind{
  case "direct_function":
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
   cs,err:=typedIRArchiveFocusCrossSignature(child)
   if !ok||err!=nil||d!=r.root||b.direct!=nil||edge.Boundary!=""||row.Target!=child.row.ID||
      row.Package!=child.owner.Type.Path()||row.Name!=child.origin.Name()||row.Receiver!=""||len(row.Selection)!=0||row.Indirect||
      !qualified(sel,child.owner.Type,child.origin)||!types.Identical(info.TypeOf(call.Fun),cs)||!compatible(call,cs)||
      !typedIRArchiveFocusCrossByteSlice(info.TypeOf(call)){
    problem="different exact checked direct cross-owner function";return false
   }
   b.direct=call
  case "opaque_callable":
   // Only checked canonical stock value-receiver endian writes.
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{problem="unsupported actual opaque byte call";return false}
   recv,ok:=ast.Unparen(sel.X).(*ast.SelectorExpr)
   if !ok{problem="stock value must be canonical qualified owner";return false}
   v,ok:=info.Uses[recv.Sel].(*types.Var)
   selected:=info.Selections[sel]
   if !ok||v==nil||!std(v.Pkg())||!qualified(recv,v.Pkg(),v)||selected==nil||selected.Kind()!=types.MethodVal||
      selected.Indirect()||len(selected.Index())!=1{problem="different canonical direct endian owner/selection";return false}
   owner,err:=typedIREndianVariable(r.program,v)
   method,ok:=selected.Obj().(*types.Func)
   if err!=nil||owner==nil||!ok||method==nil||!mark(sel.Sel,method)||
      !types.Identical(selected.Recv(),owner.receiver){problem="different actual checked endian value object";return false}
   plan,err:=typedIREndianMethodPlan(r.program,method)
   bound,ok:=info.TypeOf(call.Fun).(*types.Signature)
   recvText,e:=budget.typeText(owner.receiver);if e!=nil{problem=e.Error();return false}
   if err!=nil||plan==nil||!plan.put||plan.owner.variable!=v||plan.method.Origin()!=method.Origin()||
      !ok||!typedIRStockBoundSignatureMatches(bound,plan.signature)||!compatible(call,bound)||
      edge.Boundary!="opaque_package"||row.Target!=""||row.Package!=v.Pkg().Path()||row.Name!=method.Name()||
      !slices.Equal(row.Selection,selected.Index())||row.Indirect||row.Receiver!=recvText||len(b.stocks)>=4{
    problem="different actual checked canonical endian put signature/site";return false
   }
   b.stocks[call]=&typedIRArchiveFocusCrossStock{call:call,selector:sel,receiver:recv,owner:owner,method:plan}
  case "builtin":
   id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
   if !ok||edge.Boundary!=""||row.Target!=""||row.Package!=""||row.Receiver!=""||len(row.Selection)!=0||row.Indirect||
      !mark(id,types.Universe.Lookup(row.Name)){problem="different canonical checked builtin source";return false}
   result:=info.TypeOf(call)
   switch row.Name{
   case "len","cap":
    if call.Ellipsis.IsValid()||len(call.Args)!=1||!types.Identical(result,types.Typ[types.Int]){
     problem="different checked byte len/cap";return false
    }
    operand:=info.TypeOf(call.Args[0])
    if !typedIRArchiveFocusCrossByteSlice(operand)&&(row.Name!="len"||!types.Identical(operand,types.Typ[types.String])){
     problem="different checked byte len/cap operand";return false
    }
   case "make":
    if call.Ellipsis.IsValid()||(len(call.Args)!=2&&len(call.Args)!=3)||!info.Types[call.Args[0]].IsType()||
       !typedIRArchiveFocusCrossByteSlice(info.TypeOf(call.Args[0]))||!typedIRArchiveFocusCrossByteSlice(result){
     problem="different checked byte slice make";return false
    }
    for _,expr:=range call.Args[1:]{if !typedIRArchiveFocusCrossInteger(info.TypeOf(expr)){problem="different checked byte make length/cap";return false}}
   case "copy":
    if call.Ellipsis.IsValid()||len(call.Args)!=2||!typedIRArchiveFocusCrossByteSlice(info.TypeOf(call.Args[0]))||
       !typedIRArchiveFocusCrossByteSlice(info.TypeOf(call.Args[1]))||!types.Identical(result,types.Typ[types.Int]){
     problem="different checked byte slice copy";return false
    }
   case "append":
    if !call.Ellipsis.IsValid()||len(call.Args)!=2||!typedIRArchiveFocusCrossByteSlice(info.TypeOf(call.Args[0]))||
       !typedIRArchiveFocusCrossByteSlice(result){problem="different checked byte slice spread append";return false}
    tail:=info.TypeOf(call.Args[1])
    if !typedIRArchiveFocusCrossByteSlice(tail){
     if tail==nil{problem="missing checked byte append spread source";return false}
     basic,ok:=types.Unalias(tail).(*types.Basic)
     if !ok||(basic.Kind()!=types.String&&basic.Kind()!=types.UntypedString){problem="different checked byte append spread source";return false}
     if use,ok:=ast.Unparen(call.Args[1]).(*ast.Ident);ok{
      if obj,ok:=info.Uses[use].(*types.Const);ok&&obj.Pkg()!=nil{
       c,e:=typedIRArchiveFocusCrossStringConstant(l,d,use,budget);if e!=nil{problem=e.Error();return false}
       b.constants[use]=c
      }
     }
    }
   default:problem="unsupported actual canonical builtin in finite byte function";return false
   }
  case "conversion":
   if edge.Boundary!=""||row.Target!=""||row.Package!=""||row.Name!=""||row.Receiver!=""||len(row.Selection)!=0||row.Indirect||
      call.Ellipsis.IsValid()||len(call.Args)!=1||!info.Types[call.Fun].IsType()||
      !typedIRArchiveFocusCrossValueType(info.TypeOf(call),false)||!typedIRArchiveFocusCrossValueType(info.TypeOf(call.Args[0]),true){
    problem="unsupported checked byte function conversion";return false
   }
  default:problem="unsupported nonordinary checked function call boundary";return false
  }
  return true
 })
 if problem!=""{return fail(problem)}
 if len(seen)!=len(b.sites)||(d==r.root)!=(b.direct!=nil){return fail("different exact direct function/stock source call census")}
 // Refuse all unregistered object uses, even if the ordinary lowerer
 // itself could build an IR symbol for such a global or callable.
 ast.Inspect(d.decl.Body,func(n ast.Node)bool{
  if problem!=""||n==nil{return false}
  id,ok:=n.(*ast.Ident);if !ok{return true}
  obj:=info.Uses[id]
  if obj==nil{return true}
  if allowed[id]==obj{return true}
  switch x:=obj.(type){
  case *types.Var:
   if !b.localVars[x]{problem="unregistered global or foreign value in finite byte function";return false}
  case *types.Const:
   c:=b.constants[id]
   if c==nil||c.object!=x{
    if x.Pkg()!=nil||types.Universe.Lookup(x.Name())!=x{problem="unregistered package constant in finite byte function";return false}
   }
  case *types.TypeName:
   if x.Pkg()!=nil||types.Universe.Lookup(x.Name())!=x||!typedIRArchiveFocusCrossValueType(x.Type(),false){
    problem="unregistered type name in finite byte function";return false
   }
  case *types.Nil:
   if types.Universe.Lookup("nil")!=x{problem="different checked nil object";return false}
  default:problem="unregistered checked callable/import object in finite byte function";return false
  }
  return true
 })
 if problem!=""{return fail(problem)}
 return b,nil
}
type typedIRArchiveCrossFunctionFrame struct{
 typedIRArchiveLocalClosureBody
 Entry IRBlockID `json:"entry"`
 Operations map[string]int `json:"operations"`
 FormalRows []typedIRArchiveLocalIRFormal `json:"formal_rows"`
 ValueRows []typedIRArchiveLocalIRValue `json:"value_rows"`
 PlaceRows []typedIRArchiveLocalIRPlace `json:"place_rows"`
 InstructionRows []typedIRArchiveLocalIRInstruction `json:"instruction_rows"`
 Returns []typedIRArchiveLocalIRReturn `json:"returns"`
 Branches []typedIRArchiveLocalIRBranch `json:"branches"`
 Jumps []typedIRArchiveLocalIRJump `json:"jumps"`
}
type typedIRArchiveCrossFunctionStockReceipt struct{
 Site typedIRArchiveDiagnosticSourceCall `json:"site"`
 Frame IRInstanceID `json:"frame"`
 ReceiverPlace IRPlaceID `json:"receiver_place"`
 ReceiverValue IRValueID `json:"receiver_value"`
 ReceiverSymbol IRSymbolID `json:"receiver_symbol"`
 Callable IRValueID `json:"callable"`
 Symbol IRSymbolID `json:"symbol"`
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Index int `json:"index"`
 Inputs []IRValueID `json:"inputs"`
 Width int `json:"width"`
 Little bool `json:"little"`
}
type typedIRArchiveCrossFunctionConstantReceipt struct{
 Owner, Name, SHA256, Value string
 Start, End int
 Use typedIRArchiveLocalIRSpan
}
type typedIRArchiveCrossFunctionArgumentReceipt struct{
 Frame IRInstanceID `json:"frame"`
 Block IRBlockID `json:"block"`
 Index int `json:"index"`
 Values []IRValueID `json:"values"`
 Sources []typedIRArchiveLocalIRSpan `json:"sources"`
}
type typedIRArchiveLocalFunctionClosureReport struct{
 Schema string `json:"schema"`
 Bodies []typedIRArchiveCrossFunctionFrame `json:"bodies"`
 DirectCall typedIRArchiveLocalClosureCall `json:"direct_call"`
 StockCalls []typedIRArchiveCrossFunctionStockReceipt `json:"stock_calls"`
 Constants []typedIRArchiveCrossFunctionConstantReceipt `json:"constants"`
 ArgumentSources []typedIRArchiveCrossFunctionArgumentReceipt `json:"argument_sources"`
 StartupAuthority bool `json:"startup_authority"`
 EmissionAuthority bool `json:"emission_authority"`
}
func typedIRArchiveDiagnosticLocalFunctionClosure(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,
 entries map[string]*typedIRArchiveDiagnosticSourcePackage,root *typedIRArchiveFocusDecl,indexes map[string]*typedIRArchiveFocusIndex,
 focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget,main string,fragment bool,fragmentProfile *typedIRStockProfile,appendProfile ...string)(out *typedIRArchiveDiagnosticLocalBodyReport){
 makeReport:=func(status,reason string)*typedIRArchiveDiagnosticLocalBodyReport{
  report:=&typedIRArchiveDiagnosticLocalBodyReport{Schema:"go2rust-archive-diagnostic-focused-local-ir/v1",Status:status,Failure:reason,
   Operations:map[string]int{},Calls:[]typedIRArchiveDiagnosticLocalBodyCall{},FormalRows:[]typedIRArchiveLocalIRFormal{},
   ValueRows:[]typedIRArchiveLocalIRValue{},PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
  if root!=nil{report.Root=root.row.ID;decl:=root.row;report.Declaration=&decl}
  if fragment{report.Fragment=&typedIRArchiveLocalFragmentObservation{Status:"blocked_by_local_ir"}}
  return report
 }
 fail:=func(reason string)*typedIRArchiveDiagnosticLocalBodyReport{return makeReport("refused",reason)}
 active:=""
 defer func(){if x:=recover();x!=nil{
  if f,ok:=x.(irLowerFailure);ok&&active!=""{out=fail("two-owner local lower "+active+": "+f.Error())}else{
   out=fail("independent focused two-owner local proof did not complete")
  }
 }}()
 emitRequested:=fragment&&len(appendProfile)==1&&appendProfile[0]==heapMode&&fragmentProfile!=nil&&main!=""
 if !emitRequested&&(fragment||len(appendProfile)>1||len(appendProfile)==1&&appendProfile[0]!=""){return fail("finite two-owner local body is source-only without explicit validated heap profile")}
 reg,e:=newTypedIRArchiveFocusOwnerRegistry(l,root,indexes,focus);if e!=nil{return fail(e.Error())}
 p:=reg.program
 source:=map[*types.Func]*typedIRArchiveFocusCrossBody{}
 external:=map[*types.Func]*typedIREndianMethod{}
 for _,d:=range reg.declarations{
  body,err:=typedIRArchiveFocusCrossBodySource(l,rows,entries,reg,d,focus,budget);if err!=nil{return fail(err.Error())}
  source[d.origin]=body
  for _,stock:=range body.stocks{external[stock.method.method]=stock.method}
 }
 scope:=&typedIRArchiveFocusLocalScope{program:p,root:root,ownerRegistry:reg}
 graph,e:=buildTypedIRInstanceGraphWithFocusedLocal(reg.order,[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
 if e!=nil{return fail("finite two-owner checked instance graph: "+e.Error())}
 if graph==nil||graph.expanded!=len(graph.instances)||len(graph.instances)!=2+len(external)||len(graph.initOwners)!=0||
    len(graph.closures)!=0||len(graph.decls)!=2{return fail("different exact finite non-startup graph")}
 seen:=map[*types.Func]bool{}
 for _,inst:=range graph.Instances(){
  if inst==nil||inst.Origin==nil||seen[inst.Origin]||inst.InitOwner||inst.Manual!=nil||len(inst.Args)!=0||
     !types.Identical(inst.Signature,inst.Origin.Type()){return fail("different finite graph instance identity")}
  seen[inst.Origin]=true
  if inst.External{
   if plan:=external[inst.Origin];plan==nil||!types.Identical(plan.signature,inst.Signature){return fail("unregistered opaque stock instance")}
  }else{
   d:=source[inst.Origin];if d==nil||inst.Decl!=d.decl.decl||inst.Package!=d.decl.owner{return fail("unregistered local owner/body instance")}
  }
 }
 b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{return fail(e.Error())}
 if e=b.AddConcreteBodies();e!=nil{return fail(e.Error())}
 if len(p.Functions)!=2||p.Entry!=0||len(p.InitPackages)!=0||len(p.Packages)!=3||len(p.Files)!=3{return fail("different finite two-owner shell")}
 for _,pkg:=range p.Packages[1:]{if pkg.InitFunction!=0||len(pkg.InitFuncs)!=0||len(pkg.Globals)!=0{return fail("new private initializer/global source authority")}}
 frames:=map[*types.Func]*IRFunction{}
 for _,f:=range p.Functions{
  if f==nil||!typedIRDiagnosticPristine(f)||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Receiver!=0||
     f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f{return fail("different pristine finite checked frame")}
  inst:=graph.Instance(f.Instance)
  if inst==nil||inst.Origin==nil||p.Symbols[f.Symbol].Object!=inst.Origin||frames[inst.Origin]!=nil{return fail("different private frame origin")}
  d:=source[inst.Origin];if d==nil||f.Decl!=d.decl.decl||f.Body!=f.Decl.Body||
     f.Package!=p.packageIDs[d.decl.owner.Type]||f.File!=p.fileIDs[d.decl.file]{return fail("different private frame owner/file")}
  frames[inst.Origin]=f
 }
 totals:=[4]int{}
 for _,d:=range reg.declarations{
  f:=frames[d.origin];if f==nil{return fail("missing exact checked private frame")}
  active=d.row.ID
  if e=lowerIRFunction(p,b,f);e!=nil{return fail("finite two-owner body lower: "+e.Error())}
  active=""
  if e=typedIRFocusedLocalExtent(f);e!=nil{return fail(e.Error())}
  x:=typedIRArchiveClosureBodyReceipt(f,d.row)
  totals[0]+=x.Blocks;totals[1]+=x.Instructions;totals[2]+=x.Values;totals[3]+=x.Places
  if totals[0]>256||totals[1]>8192||totals[2]>8192||totals[3]>8192{return fail("finite aggregate local IR extent exceeds bound")}
 }
 for _,f:=range frames{if e=verifyTypedIRFunction(p,f);e!=nil{return fail("finite two-owner ordinary local verifier: "+e.Error())}}
 result:=&typedIRArchiveLocalFunctionClosureReport{Schema:"go2rust-archive-diagnostic-focused-two-owner-functions/v1",Bodies:[]typedIRArchiveCrossFunctionFrame{},
  StockCalls:[]typedIRArchiveCrossFunctionStockReceipt{},Constants:[]typedIRArchiveCrossFunctionConstantReceipt{},ArgumentSources:[]typedIRArchiveCrossFunctionArgumentReceipt{}}
 for _,d:=range reg.declarations{
  body,err:=typedIRArchiveCrossFunctionFrameReceipt(p,b,frames[d.origin],frames[reg.declarations[1].origin],source[d.origin],result,budget)
  if err!=nil{return fail(err.Error())}
  result.Bodies=append(result.Bodies,*body)
 }
 if result.DirectCall.Target==0||len(result.Bodies)!=2{return fail("incomplete actual finite direct call receipt")}
 out=makeReport("local_function_closure_checked","")
 out.FunctionClosure=result
 if emitRequested{out.Fragment=typedIRObserveFocusedLocalFunctionClosureFragment(l,reg,b,frames,source,result,fragmentProfile,appendProfile[0],main,budget)}
 return out
}
func typedIRArchiveCrossFunctionFrameReceipt(p *IRProgram,b *typedIRInstanceBindings,f,target *IRFunction,source *typedIRArchiveFocusCrossBody,
 result *typedIRArchiveLocalFunctionClosureReport,budget *typedIRArchiveFocusBudget)(*typedIRArchiveCrossFunctionFrame,error){
 fail:=func(reason string)(*typedIRArchiveCrossFunctionFrame,error){return nil,fmt.Errorf("finite private byte body physical proof: %s",reason)}
 if p==nil||b==nil||b.Program!=p||f==nil||target==nil||source==nil||result==nil||f.Entry==0||
    f.Receiver!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0{return fail("different verified private frame")}
 d:=source.decl
 actualType:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
  return p.Types[id].Go
 }
 valueType:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
  return actualType(f.Values[id].Type)
 }
 typeName:=func(id IRTypeID)(string,error){
  t:=actualType(id);if t==nil{return "",fmt.Errorf("different actual physical IR type")}
  if !typedIRArchiveFocusCrossValueType(t,true){
   allowed:=false
   for _,stock:=range source.stocks{
    if types.Identical(t,stock.owner.receiver)||types.Identical(t,stock.method.signature)||types.Identical(t,d.owner.Info.TypeOf(stock.call.Fun)){allowed=true;break}
   }
   if !allowed&&source.direct!=nil&&types.Identical(t,d.owner.Info.TypeOf(source.direct.Fun)){allowed=true}
   if !allowed{return "",fmt.Errorf("unregistered actual physical byte function type")}
  }
  return budget.typeText(t)
 }
 spanRow:=func(s IRSpan)(typedIRArchiveLocalIRSpan,error){
  if s.File==0{return typedIRArchiveLocalIRSpan{},nil}
  if s.File!=f.File||s.Start<d.row.Start||s.End<s.Start||s.End>d.row.End{return typedIRArchiveLocalIRSpan{},fmt.Errorf("different verified finite source span")}
  return typedIRArchiveLocalIRSpan{Known:true,Start:s.Start,End:s.End},nil
 }
 out:=&typedIRArchiveCrossFunctionFrame{typedIRArchiveLocalClosureBody:typedIRArchiveClosureBodyReceipt(f,d.row),Entry:f.Entry,
  Operations:map[string]int{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
  PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},
  Returns:[]typedIRArchiveLocalIRReturn{},Branches:[]typedIRArchiveLocalIRBranch{},Jumps:[]typedIRArchiveLocalIRJump{}}
 slots:=map[IRSymbolID]bool{}
 for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{
  for _,id:=range ids{
   if id==0||int(id)>=len(p.Symbols){return fail("different actual finite local symbol")}
   sym:=p.Symbols[id]
   if sym.ID!=id||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||
      !typedIRArchiveFocusCrossValueType(actualType(sym.Type),true){return fail("unregistered actual finite local storage")}
   if sym.Object!=nil{
    v,ok:=sym.Object.(*types.Var)
    if !ok||(!source.localVars[v]&&!(source.sig.Results().Len()==1&&v==source.sig.Results().At(0))){return fail("different original lexical local object")}
   }
   slots[id]=true
  }
 }
 if len(f.Params)!=source.sig.Params().Len()||len(f.Results)!=1{return fail("different actual checked byte signature slot roster")}
 for j,id:=range f.Params{
  formal:=source.sig.Params().At(j);sym:=p.Symbols[id]
  if sym.Object!=formal||sym.Name!=formal.Name()||!types.Identical(actualType(sym.Type),formal.Type()){return fail("different actual checked formal object/type")}
  var n *ast.Ident
  for _,field:=range d.decl.Type.Params.List{for _,name:=range field.Names{if d.owner.Info.Defs[name]==formal{if n!=nil{return fail("duplicate formal source")};n=name}}}
  if n==nil||n.Pos()!=formal.Pos(){return fail("different checked formal source")}
  display,e:=typeName(sym.Type);if e!=nil{return nil,e}
  span,e:=spanRow(p.SpanNode(n));if e!=nil||!span.Known{return fail("different checked formal source span")}
  if e=budget.spendReceipt(0,display,sym.Name);e!=nil{return nil,e}
  out.FormalRows=append(out.FormalRows,typedIRArchiveLocalIRFormal{Index:j,Symbol:id,Name:sym.Name,Type:display,Span:span})
 }
 for _,v:=range f.Values[1:]{
  name,e:=typeName(v.Type);if e!=nil{return nil,e};span,e:=spanRow(v.Span);if e!=nil{return nil,e}
  if e=budget.spendReceipt(0,name);e!=nil{return nil,e}
  out.ValueRows=append(out.ValueRows,typedIRArchiveLocalIRValue{ID:v.ID,Type:name,Span:span})
 }
 globals:=map[IRPlaceID]*types.Var{}
 for _,place:=range f.Places[1:]{
  name:=""
  if place.Parent!=0||len(place.Field)!=0{return fail("unregistered projected storage")}
  switch place.Kind{
  case IRPlaceSymbol:
   if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Base!=0||place.Index!=0{return fail("different actual symbol place")}
   sym:=p.Symbols[place.Symbol];name=sym.Name
   if place.Type!=sym.Type{return fail("different actual symbol place type")}
   if !slots[place.Symbol]{
    v,ok:=sym.Object.(*types.Var);found:=false
    if ok&&sym.External&&sym.Global{for _,stock:=range source.stocks{
     if stock.owner.variable==v&&place.Span==p.SpanNode(stock.receiver){found=true;break}
    }}
    if !found{return fail("unregistered physical global storage")}
    globals[place.ID]=v
   }
  case IRPlaceIndex:
   if place.Symbol!=0||!typedIRArchiveFocusCrossByteSlice(valueType(place.Base))||
      !typedIRArchiveFocusCrossInteger(valueType(place.Index))||!types.Identical(actualType(place.Type),types.Typ[types.Uint8]){
    return fail("different actual checked byte slice index place")
   }
  default:return fail("unregistered actual finite place kind")
  }
  display,e:=typeName(place.Type);if e!=nil{return nil,e};span,e:=spanRow(place.Span);if e!=nil{return nil,e}
  kind:=typedIRArchiveLocalPlaceName(place.Kind)
  if e=budget.spendReceipt(0,name,display,kind);e!=nil{return nil,e}
  out.PlaceRows=append(out.PlaceRows,typedIRArchiveLocalIRPlace{ID:place.ID,Kind:kind,Type:display,Symbol:place.Symbol,Name:name,Base:place.Base,Index:place.Index,Span:span})
 }
 ops:=map[IROp][]typedIRArchiveClosureOp{}
 producers:=map[IRValueID]typedIRArchiveClosureOp{}
 globalUsed:=map[IRPlaceID]bool{}
 for i:=1;i<len(f.Blocks);i++{
  block:=&f.Blocks[i]
  for j:=range block.Instrs{
   op:=&block.Instrs[j];point:=typedIRArchiveClosureOp{block:block.ID,index:j,row:op}
   kind:=typedIRArchiveLocalOpName(op.Op)
   switch op.Op{
   case IRDeclare,IRZero,IRLoad,IRStore,IRLen,IRCap,IRConst,IRBinary,IRUnary,IRConvert,IRSliceView,IRCall:
   case IRAppend:kind="append"
   case IRCopy:kind="copy"
   case IRMake:kind="make"
   case IRMethodRef:kind="method_ref"
   default:return fail("unregistered actual finite byte operation "+kind)
   }
   if op.Closure!=0||len(op.SelectCases)!=0||len(op.FieldPath)!=0||len(op.CompositeKeys)!=0{return fail("unregistered actual operation metadata")}
   for _,id:=range op.Results{if producers[id].row!=nil{return fail("duplicate actual SSA producer")};producers[id]=point}
   for _,id:=range op.Places{if globals[id]!=nil{
    if op.Op!=IRLoad||globalUsed[id]{return fail("non-load or repeated canonical receiver place")};globalUsed[id]=true
   }}
   ops[op.Op]=append(ops[op.Op],point);out.Operations[kind]++
   display,name,scalar,tok:="","","",""
   var e error
   if op.Type!=0{display,e=typeName(op.Type);if e!=nil{return nil,e}}
   if op.Symbol!=0{if int(op.Symbol)>=len(p.Symbols){return fail("invalid operation symbol")};name=p.Symbols[op.Symbol].Name
    if op.Op!=IRMethodRef&&op.Op!=IRCall&&!slots[op.Symbol]{
     switch obj:=p.Symbols[op.Symbol].Object.(type){case *types.Builtin:if types.Universe.Lookup(obj.Name())!=obj{return fail("different builtin operation object")};default:return fail("unregistered operation symbol")}
    }
   }
   if op.Constant!=nil{if op.Constant.Kind()==constant.String{v:=constant.StringVal(op.Constant);if len(v)>1024{return fail("physical string constant exceeds bound")};scalar=strconv.Quote(v)}else if op.Constant.Kind()==constant.Int{if constant.BitLen(op.Constant)>128{return fail("physical integer constant exceeds bound")};scalar=op.Constant.ExactString()}else if op.Constant.Kind()==constant.Bool{scalar=op.Constant.ExactString()}else{return fail("unregistered physical constant kind")}}
   if op.Token!=token.ILLEGAL{tok=op.Token.String()}
   span,e:=spanRow(op.Span);if e!=nil{return nil,e}
   if e=budget.spendReceipt(len(op.Inputs)+len(op.Results)+len(op.Places),kind,display,name,scalar,tok);e!=nil{return nil,e}
   out.InstructionRows=append(out.InstructionRows,typedIRArchiveLocalIRInstruction{Block:block.ID,Index:j,Op:kind,Type:display,Symbol:op.Symbol,Name:name,
    Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),Places:append([]IRPlaceID{},op.Places...),BoundMask:op.BoundMask,
    Token:tok,ScalarConstant:scalar,Instance:op.Instance,Callee:op.Callee,Spread:op.Spread,Span:span})
  }
  term:=block.Term;span,e:=spanRow(term.Span);if e!=nil{return nil,e}
  if e=budget.spendReceipt(len(term.Inputs)+len(term.Targets));e!=nil{return nil,e}
  switch term.Kind{
  case IRReturn:
   if term.UseResultSlots||len(term.Inputs)!=1||!typedIRArchiveFocusCrossByteSlice(valueType(term.Inputs[0])){return fail("different actual returned byte descriptor")}
   out.Returns=append(out.Returns,typedIRArchiveLocalIRReturn{Block:block.ID,Inputs:append([]IRValueID{},term.Inputs...),Span:span})
  case IRBranch:out.Branches=append(out.Branches,typedIRArchiveLocalIRBranch{Block:block.ID,Inputs:append([]IRValueID{},term.Inputs...),Targets:append([]IRBlockID{},term.Targets...),Span:span})
  case IRJump:out.Jumps=append(out.Jumps,typedIRArchiveLocalIRJump{Block:block.ID,Target:term.Targets[0],Span:span})
  case IRUnreachable:
  default:return fail("unregistered actual terminator")
  }
 }
 if len(globalUsed)!=len(globals)||len(out.Returns)==0{return fail("incomplete actual receiver/return physical census")}
 resultID:=func(point typedIRArchiveClosureOp)IRValueID{if point.row!=nil&&len(point.row.Results)==1{return point.row.Results[0]};return 0}
 before:=func(a,z typedIRArchiveClosureOp)bool{return a.row!=nil&&z.row!=nil&&a.block==z.block&&a.index<z.index}
 find:=func(kind IROp,span IRSpan)(typedIRArchiveClosureOp,bool){
  var found typedIRArchiveClosureOp
  for _,point:=range ops[kind]{if point.row.Span==span{if found.row!=nil{return typedIRArchiveClosureOp{},false};found=point}}
  return found,found.row!=nil
 }
 matchedCalls,matchedMethods,matchedGlobals:=0,0,0
 // Source-site order comes from the actual checked AST, never Go map order.
 ordered:=[]*ast.CallExpr{}
 ast.Inspect(d.decl.Body,func(n ast.Node)bool{if call,ok:=n.(*ast.CallExpr);ok{ordered=append(ordered,call)};return true})
 addArguments:=func(call *ast.CallExpr,point typedIRArchiveClosureOp)error{
  spans,e:=typedIRArchiveCrossVerifyArguments(p,b,f,d.owner,call,point,producers)
  if e!=nil{return e}
  if e=budget.spendReceipt(len(spans)+len(point.row.Inputs));e!=nil{return e}
  result.ArgumentSources=append(result.ArgumentSources,typedIRArchiveCrossFunctionArgumentReceipt{Frame:f.Instance,Block:point.block,Index:point.index,
   Values:append([]IRValueID{},point.row.Inputs...),Sources:spans})
  return nil
 }
 for _,call:=range ordered{
  edge,ok:=source.calls[call];if !ok{return fail("missing original checked call")}
  s:=p.SpanNode(call)
  if call==source.direct{
   point,ok:=find(IRCall,s)
   if !ok||point.row.Instance!=target.Instance||point.row.Symbol!=target.Symbol||point.row.Callee!=0||
      point.row.Receiver!=IRReceiverNone||point.row.Ellipsis||len(point.row.Inputs)!=len(target.Params)||
      !typedIRArchiveFocusCrossByteSlice(valueType(resultID(point)))||result.DirectCall.Target!=0{return fail("different actual direct local call")}
   for j,id:=range point.row.Inputs{if !types.Identical(valueType(id),actualType(p.Symbols[target.Params[j]].Type)){return fail("different actual direct local operand type")}}
   if e:=addArguments(call,point);e!=nil{return nil,e}
   signature,e:=budget.typeText(d.owner.Info.TypeOf(call.Fun));if e!=nil{return nil,e};span,e:=spanRow(s);if e!=nil{return nil,e}
   if e=budget.spendReceipt(len(point.row.Inputs),signature);e!=nil{return nil,e}
   result.DirectCall=typedIRArchiveLocalClosureCall{Source:span,Block:point.block,Index:point.index,Inputs:append([]IRValueID{},point.row.Inputs...),Result:resultID(point),
    Target:target.Instance,TargetSymbol:target.Symbol,Signature:signature};matchedCalls++
  }else if stock:=source.stocks[call];stock!=nil{
   point,ok:=find(IRCall,s);method,ok2:=find(IRMethodRef,p.SpanNode(call.Fun));global,ok3:=find(IRLoad,p.SpanNode(call.Fun))
   if !ok||!ok2||!ok3||!before(global,method)||!before(method,point)||method.row.Receiver!=IRReceiverCopy||
      len(method.row.Inputs)!=1||method.row.Inputs[0]!=resultID(global)||method.row.DeclaringReceiver!=0||
      point.row.Symbol!=0||point.row.Instance!=0||point.row.Receiver!=IRReceiverNone||point.row.Callee!=resultID(method)||
      point.row.Ellipsis||len(point.row.Inputs)!=2||len(point.row.Results)!=0||len(global.row.Places)!=1{return fail("different actual sampled canonical endian invocation")}
   loadSite,e:=typedIREndianPlanSite(p,b,f,*global.row);if e!=nil{return nil,e}
   methodSite,e:=typedIREndianPlanSite(p,b,f,*method.row);if e!=nil{return nil,e}
   inst:=b.Graph.Instance(method.row.Instance);place:=global.row.Places[0]
   if loadSite==nil||loadSite.global==nil||loadSite.global.variable!=stock.owner.variable||globals[place]!=stock.owner.variable||
      f.Places[place].Span!=p.SpanNode(stock.receiver)||methodSite==nil||methodSite.method==nil||methodSite.method.method!=stock.method.method||
      inst==nil||!inst.External||inst.Origin!=stock.method.method||b.functions[method.row.Instance]!=method.row.Symbol||
      !types.Identical(inst.Signature,stock.method.signature){return fail("different actual canonical stock place/method/instance identity")}
   for j,id:=range point.row.Inputs{if !types.Identical(valueType(id),stock.method.signature.Params().At(j).Type()){return fail("different canonical endian operand type")}}
   if e:=addArguments(call,point);e!=nil{return nil,e}
   fs:=edge.Site
   if e=budget.spendReceipt(len(point.row.Inputs)+len(fs.Selection),fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256,fs.Receiver);e!=nil{return nil,e}
   result.StockCalls=append(result.StockCalls,typedIRArchiveCrossFunctionStockReceipt{Site:fs,Frame:f.Instance,ReceiverPlace:place,ReceiverValue:resultID(global),ReceiverSymbol:loadSite.symbol,
    Callable:resultID(method),Symbol:method.row.Symbol,Instance:method.row.Instance,Block:point.block,Index:point.index,Inputs:append([]IRValueID{},point.row.Inputs...),Width:stock.method.width,Little:stock.owner.little})
   matchedCalls++;matchedMethods++;matchedGlobals++
  }else if edge.Site.Kind=="builtin"{
   // The actual checker can fold len(typed constant string) before
   // ordinary builtin lowering. Authenticate the exact checked byte
   // length and physical IRConst rather than inventing a dynamic IRLen.
   tv:=d.owner.Info.Types[call]
   if edge.Site.Name=="len"&&tv.Value!=nil{
    if len(call.Args)!=1{return fail("different checked folded string length")}
    point,ok:=find(IRConst,s)
    if !ok||!typedIRArchiveCrossFoldedStringLength(tv,d.owner.Info.Types[call.Args[0]],s,*point.row,valueType(resultID(point))){
     return fail("different exact checked/physical folded string length constant")
    }
    continue
   }
   kind,ok:=map[string]IROp{"len":IRLen,"cap":IRCap,"make":IRMake,"copy":IRCopy,"append":IRAppend}[edge.Site.Name];if !ok{return fail("unregistered source builtin")}
   point,ok:=find(kind,s)
   if !ok||point.row.Symbol==0||int(point.row.Symbol)>=len(p.Symbols)||p.Symbols[point.row.Symbol].Object!=types.Universe.Lookup(edge.Site.Name){return fail("different actual canonical source builtin operation")}
  }else if edge.Site.Kind!="conversion"{return fail("unregistered actual source call kind")}
 }
 if matchedCalls!=len(ops[IRCall])||matchedMethods!=len(ops[IRMethodRef])||matchedGlobals!=len(globals){return fail("incomplete exact actual call/stock physical census")}
 // Rejoin immutable string uses with actual constant SSA and sampled append.
 for _,call:=range ordered{
  if len(call.Args)!=2{continue};id,ok:=ast.Unparen(call.Args[1]).(*ast.Ident);if !ok{continue}
  c:=source.constants[id];if c==nil{continue}
  point,ok:=find(IRConst,p.SpanNode(id));app,ok2:=find(IRAppend,p.SpanNode(call))
  if !ok||!ok2||point.row.Constant==nil||point.row.Constant.Kind()!=constant.String||!bytes.Equal(c.value,[]byte(constant.StringVal(point.row.Constant)))||
     len(app.row.Inputs)!=2||app.row.Inputs[1]!=resultID(point)||!app.row.Spread||!before(point,app){return fail("different exact immutable string append SSA")}
  span,e:=spanRow(p.SpanNode(id));if e!=nil{return nil,e};value:=strconv.Quote(string(c.value))
  if e=budget.spendReceipt(0,d.row.ID,c.object.Name(),c.sha,value);e!=nil{return nil,e}
  result.Constants=append(result.Constants,typedIRArchiveCrossFunctionConstantReceipt{Owner:d.row.ID,Name:c.object.Name(),SHA256:c.sha,Value:value,Start:c.start,End:c.end,Use:span})
 }
 return out,nil
}

// Source-only adjacent extensions are recognized by exact checked
// source objects. The private fragment renderer uses this same
// classification as a fail-closed fence: source proof is not emission.
func typedIRArchiveCrossArgumentExtensions(owner *Package,call *ast.CallExpr)(directNil,nestedEffect bool){
 if owner==nil||owner.Info==nil||call==nil{return false,false}
 for _,arg:=range call.Args{
  if ident,ok:=ast.Unparen(arg).(*ast.Ident);ok&&owner.Info.Uses[ident]==types.Universe.Lookup("nil"){directNil=true}
  ast.Inspect(arg,func(n ast.Node)bool{
   if nested,ok:=n.(*ast.CallExpr);ok{
    if ident,ok:=ast.Unparen(nested.Fun).(*ast.Ident);ok&&owner.Info.Uses[ident]==types.Universe.Lookup(ident.Name){
     switch ident.Name{case "make","copy","append":nestedEffect=true}
    }
   };return true
  })
 }
 return directNil,nestedEffect
}

// Exact actual checked argument expressions are rejoined with the
// already verified ordinary frame's physical producers. This is a
// bounded source receipt, not a renderer/provider/startup grant.
func typedIRArchiveCrossVerifyArguments(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,owner *Package,
 call *ast.CallExpr,point typedIRArchiveClosureOp,producers map[IRValueID]typedIRArchiveClosureOp)([]typedIRArchiveLocalIRSpan,error){
 fail:=func(reason string)([]typedIRArchiveLocalIRSpan,error){return nil,fmt.Errorf("finite checked argument source: %s",reason)}
 if p==nil||b==nil||b.Program!=p||f==nil||owner==nil||owner.Info==nil||call==nil||point.row==nil||
    point.row.Op!=IRCall||point.row.Span!=p.SpanNode(call)||call.Ellipsis.IsValid()||
    len(call.Args)!=len(point.row.Inputs)||len(call.Args)>8||f.Instance==0||p.SourcePackage(f.Package)!=owner{
  return fail("different actual checked source/physical call")
 }
 expectedType:=func(expr ast.Expr)types.Type{return owner.Info.TypeOf(expr)}
 physicalType:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
  t:=f.Values[id].Type;if t==0||int(t)>=len(p.Types)||p.Types[t].ID!=t{return nil};return p.Types[t].Go
 }
 exactSpan:=func(s IRSpan,expr ast.Expr)bool{return s.File==f.File&&(s==p.SpanNode(expr)||s==p.SpanNode(ast.Unparen(expr)))}
 before:=func(a,z typedIRArchiveClosureOp)bool{return a.row!=nil&&z.row!=nil&&a.block==z.block&&a.index<z.index}
 // New nested allocation/copy/spread calls can have effects. The
 // old pure profile keeps its existing producer-order checks; when
 // an actual canonical effectful nested builtin occurs, require each
 // recursively visited producer to be after the preceding sibling's
 // result, including hidden descriptor loads and bound operands.
 _,strictNested:=typedIRArchiveCrossArgumentExtensions(owner,call)
 work:=0
 var visit func(ast.Expr,IRValueID,typedIRArchiveClosureOp,int,int)error
 visit=func(original ast.Expr,id IRValueID,consumer typedIRArchiveClosureOp,depth,lowerBound int)error{
  work++;if work>1024||depth>64{return fmt.Errorf("bounded actual checked argument operand extent")}
  expr:=ast.Unparen(original);if expr==nil{return fmt.Errorf("missing checked argument expression")}
  want,got:=expectedType(expr),physicalType(id)
  op:=producers[id]
  if want==nil||got==nil||op.row==nil||len(op.row.Results)!=1||op.row.Results[0]!=id||!before(op,consumer)||
     !exactSpan(op.row.Span,original){return fmt.Errorf("different original argument physical producer/source order")}
  if strictNested&&lowerBound>=0&&op.index<=lowerBound{return fmt.Errorf("different checked nested argument subtree evaluation order")}
  // Only a direct contextual literal of the actual predeclared nil
  // object can acquire the byte-slice zero receipt. The checked outer
  // call signature supplies the exact context; no nested nil or
  // nil-comparison/short-circuit semantics are enabled here.
  if ident,ok:=expr.(*ast.Ident);ok&&owner.Info.Uses[ident]==types.Universe.Lookup("nil"){
   if depth!=0||!types.Identical(want,types.Typ[types.UntypedNil])||!typedIRArchiveFocusCrossByteSlice(got){
    return fmt.Errorf("different exact direct contextual byte slice nil")
   }
   slot:=-1
   for j,arg:=range call.Args{if original==arg{if slot!=-1{return fmt.Errorf("duplicate direct nil argument source")};slot=j}}
   sig,ok:=owner.Info.TypeOf(call.Fun).(*types.Signature)
   if !ok||sig.Variadic()||slot<0||sig.Params()==nil||sig.Params().Len()!=len(call.Args)||
      !types.Identical(sig.Params().At(slot).Type(),got)||!types.AssignableTo(want,got)||
      op.row.Op!=IRZero||op.row.Type!=f.Values[id].Type||len(op.row.Inputs)!=0||len(op.row.Places)!=0||op.row.Constant!=nil||
      op.row.Symbol!=0||op.row.Callee!=0||op.row.Instance!=0||op.row.Closure!=0||op.row.Receiver!=IRReceiverNone||op.row.DeclaringReceiver!=0||
      len(op.row.FieldPath)!=0||len(op.row.CompositeKeys)!=0||len(op.row.SelectCases)!=0||op.row.Spread||op.row.Ellipsis{
    return fmt.Errorf("different exact checked contextual nil zero producer")
   }
   return nil
  }
  // A defaulted or contextually typed primitive constant is permitted
  // only with its actual exact checker value and actual physical type.
  tv:=owner.Info.Types[expr]
  if tv.Value!=nil{
   if !types.Identical(want,got)&&!types.AssignableTo(want,got){return fmt.Errorf("different original constant operand type")}
   if op.row.Op!=IRConst||op.row.Constant==nil||op.row.Constant.Kind()!=tv.Value.Kind()||
      len(op.row.Inputs)!=0||len(op.row.Places)!=0||!constant.Compare(op.row.Constant,token.EQL,tv.Value){
    return fmt.Errorf("different actual original checked constant producer")
   }
   return nil
  }
  if !types.Identical(want,got){return fmt.Errorf("different exact checked argument operand type")}
  noProjection:=func(place IRPlace)bool{return place.Parent==0&&len(place.Field)==0}
  visitInputs:=func(args []ast.Expr)error{
   if len(args)!=len(op.row.Inputs)||len(op.row.Places)!=0{return fmt.Errorf("different actual checked argument input arity")}
   var previous typedIRArchiveClosureOp
   bound:=lowerBound
   for j,arg:=range args{
    if j>0&&!before(previous,producers[op.row.Inputs[j]]){return fmt.Errorf("different original checked operand evaluation order")}
    if err:=visit(arg,op.row.Inputs[j],op,depth+1,bound);err!=nil{return err}
    previous=producers[op.row.Inputs[j]];bound=previous.index
   }
   return nil
  }
  switch expr:=expr.(type){
  case *ast.Ident:
   variable,ok:=owner.Info.Uses[expr].(*types.Var)
   if !ok||variable==nil||op.row.Op!=IRLoad||len(op.row.Places)!=1||len(op.row.Inputs)!=0{return fmt.Errorf("different actual checked lexical argument load")}
   slot:=b.locals[f.Instance][variable]
   pl:=op.row.Places[0]
   if slot==0||int(slot)>=len(p.Symbols)||pl==0||int(pl)>=len(f.Places){return fmt.Errorf("missing exact existing lexical argument slot")}
   symbol,place:=p.Symbols[slot],f.Places[pl]
   if symbol.Object!=variable||symbol.Kind!=IRSymbolVar||symbol.Global||symbol.External||symbol.Package!=f.Package||
      place.Symbol!=slot||place.Kind!=IRPlaceSymbol||place.Type!=symbol.Type||!noProjection(place)||place.Base!=0||place.Index!=0||
      !exactSpan(place.Span,original){return fmt.Errorf("different original checked lexical slot/source identity")}
  case *ast.BinaryExpr:
   if op.row.Op!=IRBinary||op.row.Token!=expr.Op||expr.Op==token.LAND||expr.Op==token.LOR{return fmt.Errorf("different supported checked binary argument operator")}
   return visitInputs([]ast.Expr{expr.X,expr.Y})
  case *ast.UnaryExpr:
   if op.row.Op!=IRUnary||op.row.Token!=expr.Op{return fmt.Errorf("different supported checked unary argument operator")}
   return visitInputs([]ast.Expr{expr.X})
  case *ast.SliceExpr:
   if op.row.Op!=IRSliceView||!typedIRArchiveFocusCrossByteSlice(want){return fmt.Errorf("different actual checked argument slice descriptor")}
   args:=[]ast.Expr{expr.X}
   mask:=uint8(0)
   for j,bound:=range []ast.Expr{expr.Low,expr.High,expr.Max}{if bound!=nil{mask|=1<<uint(j);args=append(args,bound)}}
   if op.row.BoundMask!=mask||expr.Slice3!=(mask&4!=0){return fmt.Errorf("different exact checked argument slice bounds")}
   return visitInputs(args)
  case *ast.IndexExpr:
   if op.row.Op!=IRLoad||len(op.row.Places)!=1||len(op.row.Inputs)!=0{return fmt.Errorf("different checked slice argument element load")}
   pl:=op.row.Places[0];if pl==0||int(pl)>=len(f.Places){return fmt.Errorf("missing checked argument index place")}
   place:=f.Places[pl]
   if place.Kind!=IRPlaceIndex||place.Symbol!=0||!noProjection(place)||!exactSpan(place.Span,original)||
      !before(producers[place.Base],producers[place.Index]){return fmt.Errorf("different actual checked argument slice index place")}
   if e:=visit(expr.X,place.Base,op,depth+1,lowerBound);e!=nil{return e}
   return visit(expr.Index,place.Index,op,depth+1,producers[place.Base].index)
  case *ast.CallExpr:
   if owner.Info.Types[expr.Fun].IsType(){
    if expr.Ellipsis.IsValid(){return fmt.Errorf("unsupported checked spread inside source argument")}
    if op.row.Op!=IRConvert||len(expr.Args)!=1{return fmt.Errorf("different exact checked argument conversion")}
    return visitInputs(expr.Args)
   }
   ident,ok:=ast.Unparen(expr.Fun).(*ast.Ident);if !ok{return fmt.Errorf("unsupported checked nested source argument callable")}
   actual:=owner.Info.Uses[ident]
   // The actual canonical nested byte operations use their ordinary
   // checked physical op. No calls through aliases, non-byte/string
   // spread, unproved receiver or unrelated aggregate are admitted.
   if kind,ok:=map[string]IROp{"make":IRMake,"copy":IRCopy,"append":IRAppend}[ident.Name];ok{
    if actual!=types.Universe.Lookup(ident.Name)||op.row.Op!=kind||op.row.Symbol==0||
       int(op.row.Symbol)>=len(p.Symbols)||p.Symbols[op.row.Symbol].Object!=actual||
       op.row.Type!=f.Values[id].Type||len(op.row.Places)!=0||op.row.Constant!=nil||
       op.row.Callee!=0||op.row.Instance!=0||op.row.Closure!=0||op.row.Receiver!=IRReceiverNone||op.row.DeclaringReceiver!=0||
       len(op.row.FieldPath)!=0||len(op.row.CompositeKeys)!=0||len(op.row.SelectCases)!=0||op.row.Ellipsis||
       op.row.Spread!=expr.Ellipsis.IsValid(){return fmt.Errorf("different canonical checked nested byte builtin credential")}
    switch kind{
    case IRMake:
     if op.row.Spread||!typedIRArchiveFocusCrossByteSlice(got)||len(expr.Args)<2||len(expr.Args)>3||
        !owner.Info.Types[expr.Args[0]].IsType()||!types.Identical(expectedType(expr.Args[0]),got){
      return fmt.Errorf("different exact nested byte allocation type/arity")
     }
     for _,arg:=range expr.Args[1:]{
      t:=expectedType(arg);tv:=owner.Info.Types[ast.Unparen(arg)]
      if !types.Identical(t,types.Typ[types.Int])&&!(types.Identical(t,types.Typ[types.UntypedInt])&&tv.Value!=nil&&tv.Value.Kind()==constant.Int){
       return fmt.Errorf("different exact nested byte allocation length type")
      }
     }
     return visitInputs(expr.Args[1:])
    case IRCopy:
     if op.row.Spread||!types.Identical(got,types.Typ[types.Int])||len(expr.Args)!=2||
        !typedIRArchiveFocusCrossByteSlice(expectedType(expr.Args[0]))||!typedIRArchiveFocusCrossByteSlice(expectedType(expr.Args[1])){
      return fmt.Errorf("different exact nested byte copy source/result")
     }
     return visitInputs(expr.Args)
    case IRAppend:
     if !op.row.Spread||!typedIRArchiveFocusCrossByteSlice(got)||len(expr.Args)!=2||
        !typedIRArchiveFocusCrossByteSlice(expectedType(expr.Args[0]))||!typedIRArchiveFocusCrossByteSlice(expectedType(expr.Args[1])){
      return fmt.Errorf("different exact nested byte slice spread source/result")
     }
     return visitInputs(expr.Args)
    }
   }
   if expr.Ellipsis.IsValid(){return fmt.Errorf("unsupported checked spread inside source argument")}
   kind,ok:=map[string]IROp{"len":IRLen,"cap":IRCap}[ident.Name]
   if !ok||actual!=types.Universe.Lookup(ident.Name)||op.row.Op!=kind||op.row.Symbol==0||
      int(op.row.Symbol)>=len(p.Symbols)||p.Symbols[op.row.Symbol].Object!=actual{return fmt.Errorf("different canonical checked nested length argument")}
   return visitInputs(expr.Args)
  default:return fmt.Errorf("unsupported checked source argument expression")
  }
  return nil
 }
 spans:=[]typedIRArchiveLocalIRSpan{}
 var previous typedIRArchiveClosureOp
 for j,arg:=range call.Args{
  id:=point.row.Inputs[j]
  if j>0&&!before(previous,producers[id]){return fail("different checked source argument evaluation order")}
  bound:=-1;if j>0{bound=previous.index}
  if err:=visit(arg,id,point,0,bound);err!=nil{return fail(err.Error())}
  previous=producers[id]
  s:=p.SpanNode(arg);if s.File!=f.File{return fail("different actual argument owner file")}
  spans=append(spans,typedIRArchiveLocalIRSpan{Known:true,Start:s.Start,End:s.End})
 }
 return spans,nil
}

// Only the already source-identified canonical len of an actual checked
// typed constant string may use this receipt. The ordinary dynamic len
// path still needs the original Universe builtin and IRLen.
func typedIRArchiveCrossFoldedStringLength(tv,arg types.TypeAndValue,span IRSpan,op IRInstr,result types.Type)bool{
 if tv.Type==nil||tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(tv.Type,types.Typ[types.Int])||
    arg.Type==nil||arg.Value==nil||arg.Value.Kind()!=constant.String||!types.Identical(arg.Type,types.Typ[types.String])||
    result==nil||!types.Identical(result,types.Typ[types.Int])||span.File==0||span.End<=span.Start||op.Span!=span||
    op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.Int||len(op.Results)!=1||op.Results[0]==0||
    len(op.Inputs)!=0||len(op.Places)!=0||op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||
    len(op.FieldPath)!=0||len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.Spread||op.Ellipsis{
  return false
 }
 raw:=constant.StringVal(arg.Value)
 n,ok:=constant.Int64Val(tv.Value)
 return ok&&len(raw)<=1024&&n==int64(len(raw))&&constant.Compare(op.Constant,token.EQL,tv.Value)
}
