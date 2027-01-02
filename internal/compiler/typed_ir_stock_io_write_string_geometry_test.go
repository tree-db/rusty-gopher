package compiler

// Private source-only observation of the selected canonical operation and
// ordinary generated local Writer/StringWriter method geometry. No provider,
// source emission, native execution, linked runtime, or external I/O.
import (
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

const typedIRPrivateIOWriteStringFixture = `package main
import "io"
type fast struct { calls, bytes int }
func (w *fast) Write(p []byte)(int,error){ w.calls+=10; w.bytes+=len(p); return len(p),nil }
func (w *fast) WriteString(s string)(int,error){ w.calls++; w.bytes+=len(s); return len(s),nil }
type plain struct { calls, bytes int }
func (w *plain) Write(p []byte)(int,error){ w.calls++; w.bytes+=len(p); return len(p),nil }
func dispatch(w io.Writer, s string)(int,error){ return io.WriteString(w,s) }
func main(){
 var a fast; var b plain
 n,e:=dispatch(&a,"λ 世界"); m,f:=dispatch(&b,"λ 世界")
 println(n,m,e==nil,f==nil,a.calls,a.bytes,b.calls,b.bytes)
}
`

func TestTypedIRPrivateCanonicalIOWriteStringGeometry(t *testing.T) {
 typedIRFlagOrdinaryRequireProfile(t)
 dir:=t.TempDir()
 inputs:=map[string]string{"go.mod":"module example.test/ordinary_io_write_string\n\ngo 1.26.3\n","main.go":typedIRPrivateIOWriteStringFixture}
 for n,raw:=range inputs{if err:=os.WriteFile(filepath.Join(dir,n),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
 before:=typedIRFlagOrdinaryTree(t,dir)
 defer func(){if !reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different untouched actual source")}}()
 p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
 var user *Package
 for _,row:=range p.Packages[1:]{if row.Source!=nil&&row.Source.Type!=nil&&row.Source.Type.Path()=="example.test/ordinary_io_write_string"{user=row.Source}}
 if user==nil||len(user.Type.Imports())!=1{t.Fatal("missing actual ordinary checked source import")}
 io:=user.Type.Imports()[0]
 actual,e:=typedIRFlagBoundaryCanonicalStock(p,"io")
 if e!=nil||io==nil||io!=actual||io.Path()!="io"||!io.Complete(){t.Fatal("different actual canonical io owner",e)}
 writer,_:=io.Scope().Lookup("Writer").(*types.TypeName);stringWriter,_:=io.Scope().Lookup("StringWriter").(*types.TypeName)
 op,_:=io.Scope().Lookup("WriteString").(*types.Func)
 if writer==nil||stringWriter==nil||op==nil||op.Origin()!=op||op.Pkg()!=io{t.Fatal("missing actual checked canonical writer operations")}
 wi,ok:=writer.Type().Underlying().(*types.Interface);si,ok2:=stringWriter.Type().Underlying().(*types.Interface)
 sig,ok3:=op.Type().(*types.Signature)
 if !ok||!ok2||!ok3||wi.NumMethods()!=1||si.NumMethods()!=1||sig.Params().Len()!=2||sig.Results().Len()!=2||!types.Identical(sig.Params().At(0).Type(),writer.Type())||!types.Identical(sig.Params().At(1).Type(),types.Typ[types.String]){t.Fatal("different actual canonical writer ABI")}
 for _,r:=range []struct{name string;special bool}{{"fast",true},{"plain",false}}{
  n,_:=user.Type.Scope().Lookup(r.name).(*types.TypeName)
  if n==nil||!types.Implements(types.NewPointer(n.Type()),wi)||types.Implements(types.NewPointer(n.Type()),si)!=r.special{t.Fatal("different actual checked dynamic writer branch",r.name)}
 }
 spec:=typedIRStockInventorySpec{path:"io",name:"io",selected:[]string{"io.go","multi.go","pipe.go"},sources:map[string]string{
 "io.go":"3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
 "multi.go":"acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
 "pipe.go":"75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233",
 }}
 inventory,e:=authenticateTypedIRStockInventory(p.StockProfile,spec);if e!=nil{t.Fatal(e)}
 meta:=p.StockProfile.packages["io"]
 if !typedIRStockInventorySameSet(meta.Imports,[]string{"errors","sync"})||len(meta.ImportMap)!=0{t.Fatal("different actual selected io direct imports",meta.Imports)}
 fs,files,e:=typedIRPrivateInitParseSelected(p.StockProfile,spec,inventory);if e!=nil||len(files)!=3{t.Fatal("missing actual selected io source members",e)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
 cfg:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
 checked,e:=cfg.Check("io",fs,files,info);if e!=nil||checked==nil||checked==io||!checked.Complete(){t.Fatal("different independently checked selected io source",e)}
 localWriter,_:=checked.Scope().Lookup("Writer").(*types.TypeName);localStringWriter,_:=checked.Scope().Lookup("StringWriter").(*types.TypeName)
 localOp,_:=checked.Scope().Lookup("WriteString").(*types.Func)
 if localWriter==nil||localStringWriter==nil||localOp==nil{t.Fatal("missing actual selected writer symbols")}
 localSig:=localOp.Type().(*types.Signature)
 localWI:=localWriter.Type().Underlying().(*types.Interface);localSI:=localStringWriter.Type().Underlying().(*types.Interface)
 if !types.Identical(localWI.Method(0).Type(),wi.Method(0).Type())||!types.Identical(localSI.Method(0).Type(),si.Method(0).Type())||!types.Identical(localSig.Params().At(1).Type(),sig.Params().At(1).Type())||!types.Identical(localSig.Results(),sig.Results()){t.Fatal("different actual selected/export primitive ABI")}
 var decl *ast.FuncDecl
 for _,f:=range files{for _,n:=range f.Decls{d,ok:=n.(*ast.FuncDecl);if ok&&info.Defs[d.Name]==localOp{if decl!=nil{t.Fatal("duplicate actual selected WriteString declaration")};decl=d}}}
 if decl==nil||decl.Body==nil||len(decl.Body.List)!=2{t.Fatal("different actual selected WriteString statements")}
 branch,ok:=decl.Body.List[0].(*ast.IfStmt);fallback,ok2:=decl.Body.List[1].(*ast.ReturnStmt)
 if !ok||!ok2||branch.Else!=nil||len(branch.Body.List)!=1{t.Fatal("different actual selected dynamic branch")}
 binding,ok:=branch.Init.(*ast.AssignStmt);cond,ok2:=branch.Cond.(*ast.Ident)
 if !ok||!ok2||binding.Tok!=token.DEFINE||len(binding.Lhs)!=2||len(binding.Rhs)!=1{t.Fatal("different actual selected dynamic assertion assignment")}
 sw,ok:=binding.Lhs[0].(*ast.Ident);success,ok2:=binding.Lhs[1].(*ast.Ident);a,ok3:=binding.Rhs[0].(*ast.TypeAssertExpr)
 idIs:=func(expr ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(expr).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
 if !ok||!ok2||!ok3||!idIs(a.X,localSig.Params().At(0))||!types.Identical(info.Types[a.Type].Type,localStringWriter.Type())||info.Uses[cond]!=info.Defs[success]{t.Fatal("different actual selected checked dynamic assertion/boolean")}
 fast,ok:=branch.Body.List[0].(*ast.ReturnStmt);if !ok||len(fast.Results)!=1||len(fallback.Results)!=1{t.Fatal("different actual selected return values")}
 method:=func(r *ast.ReturnStmt,recv types.Object,callee *types.Func)*ast.CallExpr{
  c,ok:=ast.Unparen(r.Results[0]).(*ast.CallExpr);if !ok||len(c.Args)!=1{t.Fatal("different actual selected writer call")}
  sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok||!idIs(sel.X,recv){t.Fatal("different actual selected writer receiver")}
  selection:=info.Selections[sel];if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=callee{t.Fatal("different checked selected method owner")}
  return c
 }
 fc:=method(fast,info.Defs[sw],localSI.Method(0));bc:=method(fallback,localSig.Params().At(0),localWI.Method(0))
 conv,ok:=ast.Unparen(bc.Args[0]).(*ast.CallExpr)
 if !idIs(fc.Args[0],localSig.Params().At(1))||!ok||len(conv.Args)!=1||!idIs(conv.Args[0],localSig.Params().At(1))||!info.Types[conv.Fun].IsType()||!types.Identical(info.Types[conv.Fun].Type,types.NewSlice(types.Typ[types.Byte])){t.Fatal("different actual selected string argument or byte conversion")}
 t.Logf("ACTUAL_SELECTED_IO_WRITESTRING imports=2 files=3 dynamic_assertion=1 string_method=1 byte_conversion=1 fallback_method=1 no authority")
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{t.Fatal("missing actual local reachable graph",e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary local writer graph lowering stop",e)}
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("missing actual entry")}
 var target *IRFunction
 for _,f:=range p.Functions{if f!=nil&&f.Decl!=nil&&f.Decl.Name!=nil&&user.Info.Defs[f.Decl.Name]==user.Type.Scope().Lookup("dispatch"){if target!=nil{t.Fatal("duplicate actual dispatch frame")};target=f}}
 if target==nil{t.Fatal("missing actual dispatch frame")}
 var selectedCalls,localCalls,boxes int
 for _,f:=range []*IRFunction{target,entry}{for _,blk:=range f.Blocks[1:]{for _,in:=range blk.Instrs{
  if in.Op==IRBox{boxes++;t.Logf("ACTUAL_LOCAL_WRITER_BOX frame=%d inputs=%v results=%v type=%d",f.Symbol,in.Inputs,in.Results,in.Type)}
  if in.Op!=IRCall||in.Symbol==0||int(in.Symbol)>=len(p.Symbols){continue}
  obj:=p.Symbols[in.Symbol].Object
  switch {case f==target&&obj==op:selectedCalls++;t.Logf("ACTUAL_IO_WRITESTRING_PHYSICAL frame=%d block=%d inputs=%v results=%v type=%d",f.Symbol,blk.ID,in.Inputs,in.Results,in.Type)
  case f==entry&&obj==user.Type.Scope().Lookup("dispatch"):localCalls++;t.Logf("ACTUAL_LOCAL_WRITER_DISPATCH frame=%d block=%d inputs=%v results=%v",f.Symbol,blk.ID,in.Inputs,in.Results)}
 }}}
 if selectedCalls!=1||localCalls!=2||boxes!=2{t.Fatalf("different actual local writer graph call/box counts selected=%d local=%d boxes=%d",selectedCalls,localCalls,boxes)}
 if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("unexpected source-only output")}
 fresh,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
 _,_,e=typedIRErrorsJoinPrepareOrdinary(fresh)
 if len(fresh.Compiler.files)!=0||len(fresh.Compiler.manifest)!=0{t.Fatal("unexpected ordinary preparation output")}
 t.Logf("ACTUAL_ORDINARY_IO_WRITESTRING_PREPARE result=%v",e)
 t.Log("ACTUAL_TYPED_LOCAL_IO_WRITESTRING_GEOMETRY selected=1 local=2 boxes=2 no provider/emission/runtime")
}
