package compiler

import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/constant"
 "go/importer"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

// Whole untouched official recover3.go checked source frontier. This
// measures every actual original callback/capture/trap demand before
// attempting its one ordinary checked compiler route. No Go or Rust
// application is built/run and no new recovery authority is granted.
func TestTypedIRUntouchedOfficialRecover3SourceFrontier(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_RECOVER3_SOURCE_REQUIRED")=="1")
 root,err:=filepath.EvalSymlinks(runtime.GOROOT())
 if err!=nil||!filepath.IsAbs(root){t.Fatal("actual physical SDK root",err)}
 filename:=filepath.Join(root,"test","recover3.go")
 info,err:=os.Lstat(filename)
 if os.IsNotExist(err)&&os.Getenv("RG_RECOVER3_SOURCE_REQUIRED")!="1"{t.Skip("optional pinned recover3 source absent")}
 physical,errPath:=filepath.EvalSymlinks(filename)
 if err!=nil||errPath!=nil||!info.Mode().IsRegular()||physical!=filename{t.Fatal("actual pinned regular original source",err,errPath)}
 source,err:=typedIRReadableOfficialSourceRead(filename,"1b26cb36367dcdd206b8b30dd5aad3e371fb9137")
 if err!=nil||len(source)!=1679||fmt.Sprintf("%x",sha256.Sum256(source))!="308d6aa4638d0ab5ae5ac7f6a2b52b24a9a5600549675f4da7b1fdbd9a8baa19"{t.Fatal("different untouched original SDK source",err)}
 fs:=token.NewFileSet()
 file,err:=parser.ParseFile(fs,filename,source,parser.AllErrors)
 if err!=nil{t.Fatal("actual untouched original source parse",err)}
 checked:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
 config:=types.Config{Importer:importer.ForCompiler(fs,"source",nil),Sizes:types.SizesFor("gc","amd64"),GoVersion:"go1.23"}
 pkg,err:=config.Check("main",fs,[]*ast.File{file},checked)
 if err!=nil||pkg==nil||!pkg.Complete(){t.Fatal("actual independent full original checked source",err)}
 imports:=map[string]*types.Package{}
 for _,imp:=range pkg.Imports(){imports[imp.Path()]=imp}
 if len(pkg.Imports())!=2||imports["runtime"]==nil||imports["strings"]==nil{t.Fatal("different original checked import roster")}
 runtimeError,ok:=imports["runtime"].Scope().Lookup("Error").(*types.TypeName)
 if !ok||runtimeError.Pkg()!=imports["runtime"]{t.Fatal("different actual canonical runtime.Error identity")}
 runtimeIface,ok:=runtimeError.Type().Underlying().(*types.Interface)
 if !ok||runtimeIface.Complete().NumMethods()!=2{t.Fatal("different actual runtime.Error checked method set")}
 methodNames:=map[string]bool{}
 for j:=0;j<runtimeIface.NumMethods();j++{
  fn:=runtimeIface.Method(j);sig,ok:=fn.Type().(*types.Signature)
  if !ok||sig.Params().Len()!=0{t.Fatal("different runtime.Error method signature")}
  switch fn.Name(){
  case "Error":
   if sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){t.Fatal("different Error method result")}
  case "RuntimeError":
   if sig.Results().Len()!=0{t.Fatal("different RuntimeError marker method")}
  default:t.Fatal("different runtime.Error method",fn.Name())
  }
  methodNames[fn.Name()]=true
 }
 frames:=map[string]*ast.FuncDecl{}
 for _,decl:=range file.Decls{if f,ok:=decl.(*ast.FuncDecl);ok{
  obj,yes:=checked.Defs[f.Name].(*types.Func)
  if !yes||obj.Pkg()!=pkg||obj.Parent()!=pkg.Scope()||f.Body==nil||f.Recv!=nil||frames[f.Name.Name]!=nil{t.Fatal("different original checked function owner")}
  frames[f.Name.Name]=f
 }}
 checkFn,mainFn:=frames["check"],frames["main"]
 if len(frames)!=3||checkFn==nil||mainFn==nil||frames["bug"]==nil{t.Fatal("different exact original declared function roster")}
 checkObject:=checked.Defs[checkFn.Name]
 sig,ok:=checkObject.Type().(*types.Signature)
 if !ok||sig.Variadic()||sig.Recv()!=nil||sig.Params().Len()!=3||sig.Results().Len()!=0||
    !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||!types.Identical(sig.Params().At(2).Type(),types.Typ[types.String]){t.Fatal("different actual callback helper signature")}
 callback,ok:=sig.Params().At(1).Type().(*types.Signature)
 if !ok||callback.Recv()!=nil||callback.Variadic()||callback.Params().Len()!=0||callback.Results().Len()!=0{t.Fatal("different actual checked zero-argument callback formal")}
 if len(checkFn.Body.List)!=2{t.Fatal("different actual helper call/defer source order")}
 reg,ok:=checkFn.Body.List[0].(*ast.DeferStmt)
 if !ok||len(reg.Call.Args)!=0||reg.Call.Ellipsis.IsValid(){t.Fatal("different actual deferred literal registration")}
 literal,ok:=ast.Unparen(reg.Call.Fun).(*ast.FuncLit)
 if !ok{t.Fatal("different actual deferred literal")}
 callStatement,ok:=checkFn.Body.List[1].(*ast.ExprStmt);if !ok{t.Fatal("different actual direct formal invocation")}
 call,ok:=callStatement.X.(*ast.CallExpr);if !ok||len(call.Args)!=0{t.Fatal("different actual zero-arg helper invocation")}
 formal,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||checked.Uses[formal]!=sig.Params().At(1){t.Fatal("different exact original callback formal object")}
 formalUses:=0
 ast.Inspect(checkFn.Body,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&checked.Uses[id]==sig.Params().At(1){formalUses++};return true})
 if formalUses!=1{t.Fatal("different actual sole synchronous formal source use")}
 builtin:=func(call *ast.CallExpr,name string)bool{id,ok:=ast.Unparen(call.Fun).(*ast.Ident);return ok&&checked.Uses[id]==types.Universe.Lookup(name)}
 constText:=func(expr ast.Expr,want string)bool{tv:=checked.Types[expr];return tv.Value!=nil&&tv.Value.Kind()==constant.String&&constant.StringVal(tv.Value)==want}
 constInt:=func(expr ast.Expr,want int64)bool{tv:=checked.Types[expr];if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false};n,ok:=constant.Int64Val(tv.Value);return ok&&n==want}
 var recovered *types.Var
 captures:=map[types.Object]bool{}
 observations,assertions,errorCalls,indexCalls:=0,0,0,0
 ast.Inspect(literal.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.Ident:
   for _,p:=range []*types.Var{sig.Params().At(0),sig.Params().At(2)}{if checked.Uses[x]==p{captures[p]=true}}
  case *ast.AssignStmt:
   if x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1{
    if c,ok:=x.Rhs[0].(*ast.CallExpr);ok&&builtin(c,"recover"){
     id,ok:=x.Lhs[0].(*ast.Ident);if !ok{t.Fatal("different actual recover binding")}
     recovered,_=checked.Defs[id].(*types.Var)
    }
   }
   if x.Tok==token.DEFINE&&len(x.Lhs)==2&&len(x.Rhs)==1{if a,ok:=x.Rhs[0].(*ast.TypeAssertExpr);ok{
    one,ok1:=x.Lhs[0].(*ast.Ident);two,ok2:=x.Lhs[1].(*ast.Ident)
    if !ok1||!ok2||a.Type==nil||checked.Defs[one]==nil||checked.Defs[two]==nil||!types.Identical(checked.TypeOf(a.Type),runtimeError.Type())||
       !types.Identical(checked.Defs[one].Type(),runtimeError.Type())||!types.Identical(checked.Defs[two].Type(),types.Typ[types.Bool]){t.Fatal("different actual runtime.Error comma-ok binding")}
   }}
  case *ast.TypeAssertExpr:
   id,ok:=ast.Unparen(x.X).(*ast.Ident)
   if !ok||recovered==nil||checked.Uses[id]!=recovered||x.Type==nil||
      !types.Identical(checked.TypeOf(x.Type),runtimeError.Type())||!checked.Types[x].HasOk(){t.Fatal("different actual checked recovered runtime.Error assertion")}
   assertions++
  case *ast.CallExpr:
   if builtin(x,"recover"){
    if len(x.Args)!=0||!types.Identical(checked.TypeOf(x),types.Universe.Lookup("any").Type()){t.Fatal("different actual recover source")}
    observations++
   }
   if sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);ok{
    if selection:=checked.Selections[sel];selection!=nil{
     obj,ok:=selection.Obj().(*types.Func)
     if !ok||obj.Name()!="Error"||selection.Kind()!=types.MethodVal||!types.Identical(selection.Recv(),runtimeError.Type())||
        len(x.Args)!=0||!types.Identical(checked.TypeOf(x),types.Typ[types.String]){t.Fatal("different actual runtime.Error dynamic method")}
     errorCalls++
    }else{
     obj,ok:=checked.Uses[sel.Sel].(*types.Func)
     if !ok||obj.Pkg()!=imports["strings"]||obj.Name()!="Index"||len(x.Args)!=2||!types.Identical(checked.TypeOf(x),types.Typ[types.Int]){t.Fatal("different actual checked stock strings.Index")}
     indexCalls++
    }
   }
  }
  return true
 })
 if recovered==nil||len(captures)!=2||observations!=1||assertions!=1||errorCalls!=1||indexCalls!=1{t.Fatal("different actual deferred runtime.Error/source capture roster")}
 // The original global failure flag is a checked package object;
 // its helper and final main guard remain distinct from trap payloads.
 didbug,ok:=pkg.Scope().Lookup("didbug").(*types.Var)
 if !ok||!types.Identical(didbug.Type(),types.Typ[types.Bool]){t.Fatal("different actual original failure flag")}
 bugReads,bugWrites,bugPrints:=0,0,0
 ast.Inspect(frames["bug"].Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.IfStmt:
   if id,ok:=ast.Unparen(x.Cond).(*ast.Ident);ok&&checked.Uses[id]==didbug{bugReads++}
  case *ast.AssignStmt:
   if x.Tok==token.ASSIGN&&len(x.Lhs)==1&&len(x.Rhs)==1{if id,ok:=x.Lhs[0].(*ast.Ident);ok&&checked.Uses[id]==didbug{
    tv:=checked.Types[x.Rhs[0]];if tv.Value==nil||tv.Value.Kind()!=constant.Bool||!constant.BoolVal(tv.Value){t.Fatal("different actual failure flag assignment")};bugWrites++
   }}
  case *ast.CallExpr:if builtin(x,"println")&&len(x.Args)==1&&constText(x.Args[0],"BUG"){bugPrints++}
  }
  return true
 })
 finalGuard,ok:=mainFn.Body.List[len(mainFn.Body.List)-1].(*ast.IfStmt)
 if !ok||bugReads!=1||bugWrites!=1||bugPrints!=1{t.Fatal("different actual failure helper/main guard")}
 flag,ok:=ast.Unparen(finalGuard.Cond).(*ast.Ident);if !ok||checked.Uses[flag]!=didbug||len(finalGuard.Body.List)!=1{t.Fatal("different checked original final failure condition")}
 finalStatement,ok:=finalGuard.Body.List[0].(*ast.ExprStmt);if !ok{t.Fatal("different checked final guard panic")}
 finalPanic,ok:=finalStatement.X.(*ast.CallExpr);if !ok||!builtin(finalPanic,"panic")||len(finalPanic.Args)!=1||!constText(finalPanic.Args[0],"recover3"){t.Fatal("different original failure marker")}
 // Independent original main storage and callback source demands.
 locals:=map[string]types.Object{}
 zeros:=map[types.Object]bool{}
 writes:=map[types.Object]ast.Expr{}
 writeAt:=map[types.Object]int{}
 for at,stmt:=range mainFn.Body.List{switch x:=stmt.(type){
 case *ast.DeclStmt:
  g,ok:=x.Decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
  for _,spec:=range g.Specs{v,ok:=spec.(*ast.ValueSpec);if !ok{continue};for _,id:=range v.Names{
   obj:=checked.Defs[id];if obj==nil{t.Fatal("missing original local object")}
   locals[id.Name]=obj;if len(v.Values)==0{zeros[obj]=true}
  }}
 case *ast.AssignStmt:
  if len(x.Lhs)!=len(x.Rhs){continue}
  for j,expr:=range x.Lhs{if id,ok:=expr.(*ast.Ident);ok{
   obj:=checked.Uses[id];if x.Tok==token.DEFINE{obj=checked.Defs[id];locals[id.Name]=obj}
   if obj==nil||writes[obj]!=nil{t.Fatal("different actual original local assignment")}
   writes[obj]=x.Rhs[j];writeAt[obj]=at
  }}
 }}
 labels:=[]string{"int-div-zero","int64-div-zero","nil-deref","nil-deref-1","nil-deref-big","array-bounds","slice-bounds","type-concrete","type-interface"}
 expected:=[]string{"integer divide by zero","integer divide by zero","nil pointer dereference","nil pointer dereference","nil pointer dereference","index out of range","index out of range","int, not string","missing method m"}
 kinds:=[]string{"int_divide","int64_divide","nil_pointer_array_index","nil_pointer_array_index","nil_pointer_array_index","pointer_array_bounds","local_nil_slice_bounds","concrete_interface_assertion","missing_interface_method"}
 wantCaptures:=[][]string{{"x"},{"x64"},{"p"},{"p"},{"q"},{"p1","i"},{"sl","i"},{"inter"},{"inter"}}
 identObject:=func(expr ast.Expr)types.Object{id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil};return checked.Uses[id]}
 var demands []map[string]any
 for at,stmt:=range mainFn.Body.List{
  expr,ok:=stmt.(*ast.ExprStmt);if !ok{continue}
  call,ok:=expr.X.(*ast.CallExpr);if !ok||identObject(call.Fun)!=checkObject{continue}
  j:=len(demands);if j>=len(labels)||len(call.Args)!=3||!constText(call.Args[0],labels[j])||!constText(call.Args[2],expected[j]){t.Fatal("different actual ordered original trap invocation",j)}
  lit,ok:=ast.Unparen(call.Args[1]).(*ast.FuncLit)
  if !ok||len(lit.Body.List)!=1{t.Fatal("different actual callback literal",labels[j])}
  cb,ok:=checked.TypeOf(lit).(*types.Signature)
  if !ok||cb.Recv()!=nil||cb.Variadic()||cb.Params().Len()!=0||cb.Results().Len()!=0{t.Fatal("different original checked callback ABI")}
  captured:=map[types.Object]bool{}
  ast.Inspect(lit.Body,func(n ast.Node)bool{
   if id,ok:=n.(*ast.Ident);ok{for _,obj:=range locals{if obj!=nil&&checked.Uses[id]==obj{captured[obj]=true}}}
   return true
  })
  if len(captured)!=len(wantCaptures[j]){t.Fatal("different actual original literal captures",labels[j])}
  for _,name:=range wantCaptures[j]{if locals[name]==nil||!captured[locals[name]]{t.Fatal("different exact original captured object",labels[j],name)}}
  statement,ok:=lit.Body.List[0].(*ast.ExprStmt);if !ok{t.Fatal("different callback source expression")}
  printCall,ok:=statement.X.(*ast.CallExpr)
  if !ok||!builtin(printCall,"println")||len(printCall.Args)!=1{t.Fatal("different actual checked trap consumer")}
  operand:=ast.Unparen(printCall.Args[0])
  switch {
  case j<2:
   binary,ok:=operand.(*ast.BinaryExpr);want:=types.Typ[types.Int];if j==1{want=types.Typ[types.Int64]}
   obj:=locals[wantCaptures[j][0]]
   if !ok||binary.Op!=token.QUO||!constInt(binary.X,1)||identObject(binary.Y)!=obj||!zeros[obj]||
      !types.Identical(checked.TypeOf(binary),want){t.Fatal("different actual zero divisor source",labels[j])}
  case j<=6:
   index,ok:=operand.(*ast.IndexExpr)
   if !ok||!types.Identical(checked.TypeOf(index),types.Typ[types.Int]){t.Fatal("different actual checked index expression")}
   obj:=locals[wantCaptures[j][0]]
   if identObject(index.X)!=obj{t.Fatal("different original indexed object")}
   if j<=5{
    ptr,ok:=checked.TypeOf(index.X).Underlying().(*types.Pointer)
    if !ok{t.Fatal("different original pointer array source")}
    array,ok:=ptr.Elem().Underlying().(*types.Array)
    size:=int64(10);if j==4{size=10000}
    if !ok||array.Len()!=size||!types.Identical(array.Elem(),types.Typ[types.Int]){t.Fatal("different original actual array type")}
    if j<=4{
     n:=int64(0);if j==3{n=1};if j==4{n=5000}
     if !zeros[obj]||!constInt(index.Index,n){t.Fatal("different original nil pointer and in-range index source")}
    }else{
     init,ok:=writes[obj].(*ast.CallExpr)
     if !ok||!builtin(init,"new")||writeAt[obj]>=at||len(init.Args)!=1||!checked.Types[init.Args[0]].IsType()||!types.Identical(checked.TypeOf(init),obj.Type()){
      t.Fatal("different original source pointer allocation")}
    }
   }else{
    slice,ok:=checked.TypeOf(index.X).Underlying().(*types.Slice)
    if !ok||!types.Identical(slice.Elem(),types.Typ[types.Int])||!zeros[obj]{t.Fatal("different original local nil slice")}
   }
   if j>=5{integer:=locals["i"];if identObject(index.Index)!=integer||!constInt(writes[integer],99999)||writeAt[integer]>=at{t.Fatal("different original later assigned index source")}}
  default:
   assertion,ok:=operand.(*ast.TypeAssertExpr);inter:=locals["inter"]
   if !ok||assertion.Type==nil||inter==nil||identObject(assertion.X)!=inter||!zeros[inter]||!constInt(writes[inter],1)||
      !types.Identical(types.Default(checked.TypeOf(writes[inter])),types.Typ[types.Int])||writeAt[inter]>=at{t.Fatal("different checked original concrete interface value")}
   empty,ok:=inter.Type().Underlying().(*types.Interface);if !ok||empty.Complete().NumMethods()!=0{t.Fatal("different original checked empty interface")}
   target:=checked.TypeOf(assertion.Type)
   if j==7{if !types.Identical(target,types.Typ[types.String]){t.Fatal("different exact concrete assertion target")}}else{
    named:=pkg.Scope().Lookup("m");iface,ok:=target.Underlying().(*types.Interface)
    if named==nil||!types.Identical(target,named.Type())||!ok||iface.Complete().NumMethods()!=1||iface.Method(0).Name()!="m"||
       types.Implements(types.Typ[types.Int],iface){t.Fatal("different original checked missing method target")}
   }
  }
  demands=append(demands,map[string]any{"label":labels[j],"kind":kinds[j],"captures":wantCaptures[j],"expected_substring":expected[j]})
 }
 if len(demands)!=9{t.Fatal("different complete original nine trap source demands",len(demands))}
 receipt:=func(tag string,v any){encoded,err:=json.Marshal(v);if err!=nil{t.Fatal(err)};t.Logf("%s %s",tag,encoded)}
 receipt("OFFICIAL_RECOVER3_SOURCE_FRONTIER",map[string]any{"source_git_blob":"1b26cb36367dcdd206b8b30dd5aad3e371fb9137","source_sha256":fmt.Sprintf("%x",sha256.Sum256(source)),
  "source_bytes":len(source),"checked_functions":len(frames),"direct_named_callback_helpers":1,
  "direct_formal_calls":formalUses,"deferred_literal_capture_objects":len(captures),"runtime_error_methods":methodNames,
  "recovered_error_assertions":assertions,"dynamic_error_calls":errorCalls,"stock_index_calls":indexCalls,
  "case_demands":demands,"original_executed":false,"rust_executed":false})
 // Attempt exactly one ordinary complete compiler source route after
 // the independent whole checked-source census. An early refusal is
 // recorded, never replaced with inferred IR or application output.
 dir:=t.TempDir()
 copyPath:=filepath.Join(dir,"main.go")
 if err=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/official-recover3\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
 if err=os.WriteFile(copyPath,source,0600);err!=nil{t.Fatal(err)}
 defer func(){for _,path:=range []string{filename,copyPath}{current,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(current,source){t.Fatal("actual pinned original source custody changed",path,e)}}}()
 result:=map[string]any{"original_executed":false,"rust_executed":false}
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil{result["stage"]="ordinary_source_load_refused";result["reason"]=err.Error();receipt("OFFICIAL_RECOVER3_ORDINARY_FRONTIER",result);return}
 if p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{t.Fatal("different actual ordinary source transaction")}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 // Rejoin the actual already lowered source program's distinct new
 // type-only import receipt, independently of later ordinary graph
 // admission. This is not a grant for the following dynamic operation.
 typeReceipt,typeErr:=prepareTypedIRRuntimeTargetProvider(p,p.StockProfile)
 if typeErr!=nil||typeReceipt==nil||typeReceipt.errorType==nil||typeReceipt.errorSource==nil||
    len(typeReceipt.errorTypeSites)!=1||len(typeReceipt.owners)!=1||typeReceipt.scheduler!=nil{
    typedIRRuntimeErrorTypeDiagnostic(t,p)
    t.Fatal("actual original canonical runtime.Error type-only receipt missing",typeErr)
 }
 for owner,uses:=range typeReceipt.owners{
  if uses.imports!=1||uses.errorTypes!=1||uses.goos+uses.goarch+uses.gosched!=0||
     !typeReceipt.ownsStandardImport(owner,typeReceipt.stock)||typeReceipt.ownsConcurrencyLeaf(p,owner,typeReceipt.stock){
    t.Fatal("different exact original runtime.Error source-only import custody",uses)
  }
 }
 typeCount,assertionCount:=0,0
 var runtimeType IRTypeID
 for index,typ:=range p.Types[1:]{if typ.Go==typeReceipt.errorType{
  if !typeReceipt.runtimeErrorTypeMetadata(IRTypeID(index+1)){t.Fatal("different original actual runtime.Error IR metadata")}
  typeCount++;runtimeType=IRTypeID(index+1)
 }}
 if typeCount!=1||runtimeType==0{t.Fatal("missing original actual typed runtime.Error")}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if typeReceipt.runtimeObject(op.Symbol)!=nil{t.Fatal("runtime import type-only receipt acquired actual runtime operation")}
  if op.Op==IRTypeAssert&&op.Type==runtimeType&&len(op.Results)==2{assertionCount++}
 }}}
 if assertionCount!=1{t.Fatal("different actual original typed runtime.Error comma-ok assertion",assertionCount)}
 result["runtime_error_type_only_receipt"]=true
 result["runtime_error_type_sites"]=len(typeReceipt.errorTypeSites)
 result["runtime_error_type_assertions"]=assertionCount
 rows:=[]map[string]any{}
 for _,f:=range p.Functions{
  name:="<synthetic>";if f.Decl!=nil{name=f.Decl.Name.Name}
  counts:=map[string]int{"blocks":len(f.Blocks)-1,"values":len(f.Values)-1,"places":len(f.Places)-1,"captures":len(f.Captures),"captured_cells":len(f.CapturedCells)}
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   counts["operations"]++
   switch op.Op{
   case IRMakeClosure:counts["make_closure"]++
   case IRDefer:counts["defer"]++;if op.Callee!=0{counts["indirect_defer"]++}
   case IRCall:counts["call"]++;if op.Callee!=0{counts["indirect_call"]++}
   case IRTypeAssert:counts["assertion"]++;if len(op.Results)==2{counts["comma_ok_assertion"]++}
   case IRCallInterface:counts["dynamic_method"]++
   case IRBinary:if op.Token==token.QUO{counts["divide"]++}
   case IRLoad:for _,id:=range op.Places{if f.Places[id].Kind==IRPlaceIndex{counts["indexed_load"]++}}
   }
  }}
  rows=append(rows,map[string]any{"name":name,"symbol":f.Symbol,"closure":f.Closure,"counts":counts})
 }
 result["physical_frame_census"]=rows
 if err!=nil{
  result["stage"]="ordinary_graph_or_stock_refused";result["reason"]=err.Error()
  if physicalErr:=verifyTypedIR(p);physicalErr!=nil{result["pre_finish_physical_verification_error"]=physicalErr.Error()
  }else{result["pre_finish_verified_frames"]=len(p.Functions)}
  receipt("OFFICIAL_RECOVER3_ORDINARY_FRONTIER",result);return
 }
 if q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different actual independently verified ordinary graph")}
 result["verified_frames"]=len(p.Functions)
 var stage string
 result["bounded_recover_plan_present"]=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})!=nil
 result["bounded_recover_plan_diagnostic"]=stage
 if err=emitTypedIR(p,q);err!=nil{result["stage"]="ordinary_emitter_refused";result["reason"]=err.Error();receipt("OFFICIAL_RECOVER3_ORDINARY_FRONTIER",result);return}
 rust:=p.Compiler.files["src/go/main.rs"];if len(rust)==0{t.Fatal("actual admitted source missing generated counterpart")}
 result["stage"]="ordinary_source_emitted";result["rust_sha256"]=fmt.Sprintf("%x",sha256.Sum256(rust));result["rust_bytes"]=len(rust)
 receipt("OFFICIAL_RECOVER3_ORDINARY_FRONTIER",result)
}
