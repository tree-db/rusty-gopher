package compiler

import (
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

// Full untouched official Go1.26.3 recover2.go source frontier.
// The source census is separately checked before attempting the ordinary
// compiler graph, so an early refusal cannot hide adjacent source demands.
// This is not a native or Rust execution qualification.
func TestTypedIRUntouchedOfficialRecover2SourceFrontier(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_RECOVER2_SOURCE_REQUIRED")=="1")
 root,e:=filepath.EvalSymlinks(runtime.GOROOT())
 if e!=nil||!filepath.IsAbs(root){t.Fatal("actual physical pinned SDK root",e)}
 filename:=filepath.Join(root,"test","recover2.go")
 info,e:=os.Lstat(filename)
 if os.IsNotExist(e)&&os.Getenv("RG_RECOVER2_SOURCE_REQUIRED")!="1"{t.Skip("optional official recover2.go fixture absent")}
 physical,pe:=filepath.EvalSymlinks(filename)
 if e!=nil||pe!=nil||!info.Mode().IsRegular()||physical!=filename{t.Fatal("actual regular pinned official source",e,pe)}
 source,e:=typedIRReadableOfficialSourceRead(filename,"31c06ba2dc1449a0dd51bef2b446461fcba93d67")
 if e!=nil||len(source)!=1251||!bytes.HasPrefix(source,[]byte("// run\n\n")){t.Fatal("different original official recover2.go",e)}
 sourceSHA:=fmt.Sprintf("%x",sha256.Sum256(source))
 // Independently parse/type-check the unchanged whole source, using the
 // actual SDK's source importer (no source executable is built or run).
 fs:=token.NewFileSet()
 file,e:=parser.ParseFile(fs,filename,source,parser.AllErrors)
 if e!=nil{t.Fatal("actual official source parse",e)}
 checked:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
 config:=types.Config{Importer:importer.ForCompiler(fs,"source",nil),Sizes:types.SizesFor("gc","amd64"),GoVersion:"go1.23"}
 pkg,e:=config.Check("main",fs,[]*ast.File{file},checked)
 if e!=nil||pkg==nil||!pkg.Complete(){t.Fatal("actual independent full official checked source",e)}
 if len(pkg.Imports())!=1||pkg.Imports()[0].Path()!="strings"{t.Fatal("different checked original import roster")}
 frames:=map[string]*ast.FuncDecl{}
 for _,decl:=range file.Decls{
  if f,ok:=decl.(*ast.FuncDecl);ok{
   obj,yes:=checked.Defs[f.Name].(*types.Func)
   if !yes||obj.Pkg()!=pkg||obj.Parent()!=pkg.Scope()||f.Body==nil||frames[f.Name.Name]!=nil{t.Fatal("different exact checked function roster")}
   frames[f.Name.Name]=f
  }
 }
 if len(frames)!=9||frames["main"]==nil||frames["mustRecover"]==nil{t.Fatal("different exact nine original functions")}
 constInt:=func(expr ast.Expr,want int64)bool{
  row,ok:=checked.Types[expr]
  if !ok||row.Value==nil||row.Value.Kind()!=constant.Int{return false}
  got,ok:=constant.Int64Val(row.Value);return ok&&got==want
 }
 constText:=func(expr ast.Expr,want string)bool{
  row,ok:=checked.Types[expr];return ok&&row.Value!=nil&&row.Value.Kind()==constant.String&&constant.StringVal(row.Value)==want
 }
 builtin:=func(call *ast.CallExpr,name string)bool{
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident);return ok&&checked.Uses[id]==types.Universe.Lookup(name)
 }
 isInterface:=func(typ types.Type)bool{if typ==nil{return false};_,ok:=typ.Underlying().(*types.Interface);return ok}
 isSlice:=func(typ types.Type)bool{if typ==nil{return false};s,ok:=typ.Underlying().(*types.Slice);return ok&&types.Identical(s.Elem(),types.Typ[types.Byte])}
 // The actual original global and uncomparable named record are source
 // identities. No inferred runtime representation or payload is granted.
 global,ok:=pkg.Scope().Lookup("x").(*types.Var)
 if !ok||!isSlice(global.Type()){t.Fatal("different original global slice")}
 makeCount:=0
 for _,decl:=range file.Decls{
  g,ok:=decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
  for _,spec:=range g.Specs{
   v,ok:=spec.(*ast.ValueSpec);if !ok||len(v.Names)!=1||checked.Defs[v.Names[0]]!=global{continue}
   if len(v.Values)!=1{t.Fatal("different global initializer")}
   call,ok:=v.Values[0].(*ast.CallExpr)
   if !ok||!builtin(call,"make")||len(call.Args)!=2||!constInt(call.Args[1],10)||!isSlice(checked.TypeOf(call)){t.Fatal("different checked global make")}
   makeCount++
  }
 }
 record,ok:=pkg.Scope().Lookup("T").(*types.TypeName)
 if !ok||types.Comparable(record.Type())||makeCount!=1{t.Fatal("different actual original uncomparable record/global definition")}
 fields,ok:=record.Type().Underlying().(*types.Struct)
 if !ok||fields.NumFields()!=3||!types.Identical(fields.Field(0).Type(),types.Typ[types.Int])||!types.Identical(fields.Field(1).Type(),types.Typ[types.Int]){t.Fatal("different original named record fields")}
 fieldSlice,ok:=fields.Field(2).Type().Underlying().(*types.Slice)
 if !ok||!types.Identical(fieldSlice.Elem(),types.Typ[types.Int]){t.Fatal("different original uncomparable slice field")}
 recoverFn:=checked.Defs[frames["mustRecover"].Name]
 recoverCount,errorAssertions,errorMethod,indexMethod:=0,0,0,0
 ast.Inspect(frames["mustRecover"].Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.TypeAssertExpr:
   if x.Type==nil||!isInterface(checked.TypeOf(x.X))||!types.Identical(checked.TypeOf(x),types.Universe.Lookup("error").Type()){t.Fatal("different actual recovered error assertion")}
   errorAssertions++
  case *ast.CallExpr:
   if builtin(x,"recover"){if len(x.Args)!=0||!isInterface(checked.TypeOf(x)){t.Fatal("different actual recover observation")};recoverCount++;return true}
   if sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);ok{
    if choose:=checked.Selections[sel];choose!=nil{
     obj,yes:=choose.Obj().(*types.Func)
     if !yes||obj.Name()!="Error"||choose.Kind()!=types.MethodVal||!types.Identical(choose.Recv(),types.Universe.Lookup("error").Type())||!types.Identical(checked.TypeOf(x),types.Typ[types.String])||len(x.Args)!=0{t.Fatal("different checked dynamic error method")}
     errorMethod++
    }else{
     obj,yes:=checked.Uses[sel.Sel].(*types.Func)
     if !yes||obj.Pkg()!=pkg.Imports()[0]||obj.Name()!="Index"||len(x.Args)!=2||!types.Identical(checked.TypeOf(x),types.Typ[types.Int]){t.Fatal("different actual checked strings.Index")}
     indexMethod++
    }
   }
  }
  return true
 })
 if recoverCount!=1||errorAssertions!=1||errorMethod!=1||indexMethod!=1{t.Fatal("different recovered error/interface/stock source census")}
 labels:=[]string{"index","slice","slice","interface","uncomparable","unhashable type main.T","divide by zero"}
 kinds:=[]string{"slice_index","slice_high_bound","slice_reversed_bounds","interface_assertion","interface_equality_uncomparable_record","interface_map_unhashable_record","integer_divide_zero"}
 if len(frames["main"].Body.List)!=len(labels){t.Fatal("different original seven-call main")}
 rowCounts:=map[string]int{}
 for j,label:=range labels{
  name:=fmt.Sprintf("test%d",j+1);f:=frames[name]
  if f==nil{t.Fatal("missing original test",name)}
  stmt,ok:=frames["main"].Body.List[j].(*ast.ExprStmt)
  if !ok{t.Fatal("different checked main call order")}
  direct,ok:=stmt.X.(*ast.CallExpr)
  if !ok||len(direct.Args)!=0{t.Fatal("different checked main direct call")}
  id,ok:=direct.Fun.(*ast.Ident)
  if !ok||checked.Uses[id]!=checked.Defs[f.Name]{t.Fatal("different checked main target",name)}
  var initialized=map[types.Object]ast.Expr{}
  var zero=map[types.Object]bool{}
  defers,trap:=0,0
  ast.Inspect(f.Body,func(n ast.Node)bool{
   switch x:=n.(type){
   case *ast.ValueSpec:
    for k,id:=range x.Names{
     obj:=checked.Defs[id]
     if obj==nil{t.Fatal("missing actual local declaration identity")}
     if len(x.Values)==len(x.Names){initialized[obj]=x.Values[k]}else if len(x.Values)==0{zero[obj]=true}
    }
   case *ast.DeferStmt:
    id,ok:=x.Call.Fun.(*ast.Ident)
    if !ok||checked.Uses[id]!=recoverFn||len(x.Call.Args)!=1||!constText(x.Call.Args[0],label){t.Fatal("different exact checked deferred observer",name)}
    defers++
   case *ast.IndexExpr:
    if j==0{
     id,ok:=x.X.(*ast.Ident)
     if !ok||checked.Uses[id]!=global||!constInt(x.Index,123)||!types.Identical(checked.TypeOf(x),types.Typ[types.Byte]){t.Fatal("different actual slice index source")}
     trap++
    }else if j==5{
     m,ok:=checked.TypeOf(x.X).Underlying().(*types.Map)
     z,ok2:=x.Index.(*ast.Ident)
     if !ok||!ok2||!isInterface(m.Key())||!types.Identical(m.Elem(),types.Typ[types.Int]){t.Fatal("different checked interface map source")}
     origin:=initialized[checked.Uses[z]]
     if origin==nil||!types.Identical(checked.TypeOf(origin),record.Type()){t.Fatal("different checked map key dynamic named record source")}
     trap++
    }
   case *ast.SliceExpr:
    if j!=1&&j!=2{t.Fatal("unexpected original slice view")}
    id,ok:=x.X.(*ast.Ident)
    if !ok||checked.Uses[id]!=global||x.Slice3||x.Low==nil||x.High==nil||!isSlice(checked.TypeOf(x)){t.Fatal("different checked two-index slice view")}
    if j==1{if !constInt(x.Low,5)||!constInt(x.High,15){t.Fatal("different checked high bound")}}else{
     a,ok:=x.Low.(*ast.Ident);b,ok2:=x.High.(*ast.Ident)
     if !ok||!ok2||!constInt(initialized[checked.Uses[a]],11)||!constInt(initialized[checked.Uses[b]],9){t.Fatal("different checked reversed bound sources")}
    };trap++
   case *ast.TypeAssertExpr:
    if j!=3||!isInterface(checked.TypeOf(x.X))||!types.Identical(checked.TypeOf(x),types.Typ[types.Float32]){t.Fatal("different actual assertion source")}
    id,ok:=x.X.(*ast.Ident)
    if !ok||initialized[checked.Uses[id]]==nil||!constInt(initialized[checked.Uses[id]],1){t.Fatal("different original typed int payload")}
    trap++
   case *ast.BinaryExpr:
    if j==4&&x.Op==token.NEQ{
     a,ok:=x.X.(*ast.Ident);b,ok2:=x.Y.(*ast.Ident)
     if !ok||!ok2||checked.Uses[a]!=checked.Uses[b]||!isInterface(checked.TypeOf(a))||!types.Identical(checked.TypeOf(x),types.Typ[types.Bool]){t.Fatal("different actual interface equality source")}
     origin:=initialized[checked.Uses[a]]
     if origin==nil||!types.Identical(checked.TypeOf(origin),record.Type()){t.Fatal("different actual interface dynamic record source")}
     trap++
    }
    if j==6&&x.Op==token.QUO{
     a,ok:=x.X.(*ast.Ident);b,ok2:=x.Y.(*ast.Ident)
     if !ok||!ok2||!zero[checked.Uses[a]]||!zero[checked.Uses[b]]||!types.Identical(checked.TypeOf(x),types.Typ[types.Int]){t.Fatal("different actual zero integer division source")}
     trap++
    }
   }
   return true
  })
  if trap!=1||defers!=1{t.Fatal("different full original case census",name,trap,defers)}
  rowCounts[kinds[j]]=trap
 }
 // Record the independently checked whole-source demands first.
 grouped:=map[string]any{"source_git_blob":"31c06ba2dc1449a0dd51bef2b446461fcba93d67","source_sha256":sourceSHA,"source_bytes":len(source),"checked_functions":len(frames),"case_demands":rowCounts,"deferred_observer_sites":len(labels),"recovered_error_assertion":errorAssertions,"dynamic_error_method":errorMethod,"stock_strings_index":indexMethod,"global_slice_make":makeCount,"ordinary_original_executed":false,"generated_rust_executed":false}
 printReceipt:=func(v any){raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};t.Logf("OFFICIAL_RECOVER2_SOURCE_FRONTIER %s",raw)}
 printReceipt(grouped)
 dir:=t.TempDir()
 if e=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/official-recover2\n\ngo 1.23\n"),0600);e!=nil{t.Fatal(e)}
 copyFile:=filepath.Join(dir,"main.go")
 if e=os.WriteFile(copyFile,source,0600);e!=nil{t.Fatal(e)}
 defer func(){
  for _,name:=range []string{filename,copyFile}{after,e:=os.ReadFile(name);if e!=nil||!bytes.Equal(after,source){t.Fatal("original official source custody changed",name,e)}}
 }()
 // One actual whole-program ordinary route. Do not fabricate a graph
 // or suppress refusal. A subsequent runtime witness requires a
 // separate admitted source candidate.
 result:=map[string]any{"source_sha256":sourceSHA,"ordinary_original_executed":false,"generated_rust_executed":false}
 p,e:=loadTypedIR(dir,".","omit")
 if e!=nil{result["stage"]="ordinary_source_load_refused";result["reason"]=e.Error();printReceipt(result);return}
 if p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{t.Fatal("different ordinary source transaction")}
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil{result["stage"]="ordinary_graph_or_stock_refused";result["reason"]=e.Error();printReceipt(result);return}
 if q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different actual verified ordinary graph")}
 result["verified_functions"]=len(p.Functions)
 result["recover_plan_admitted"]=prepareTypedIRRecover(p,q)!=nil
 if e=emitTypedIR(p,q);e!=nil{result["stage"]="ordinary_emitter_refused";result["reason"]=e.Error();printReceipt(result);return}
 rust:=p.Compiler.files["src/go/main.rs"]
 if len(rust)==0{t.Fatal("actual admitted ordinary source emitted no Rust counterpart")}
 result["stage"]="ordinary_source_emitted"
 result["rust_sha256"]=fmt.Sprintf("%x",sha256.Sum256(rust))
 result["rust_bytes"]=len(rust)
 printReceipt(result)
}
